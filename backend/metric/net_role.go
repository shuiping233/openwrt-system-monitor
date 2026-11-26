//go:build linux

package metric

import (
	"encoding/json"
	"net/netip"
	"openwrt-diskio-api/backend/model"
	"slices"
	"sort"
	"strings"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

const (
	firewallConfigPath = "/etc/config/firewall"
	primaryLanBridge   = "br-lan"
)

type InterfaceRoleInfo struct {
	Role           model.InterfaceRole
	IsDefaultRoute bool
	IsBridge       bool
}

type NetworkRolesResult struct {
	Roles         map[string]InterfaceRoleInfo
	WanInterfaces []string
	LanInterfaces []string
}

type NetlinkLinkInfo struct {
	Index           int
	Name            string
	Type            string
	HasPrivateOrUla bool
}

type NetlinkProvider interface {
	Links() ([]NetlinkLinkInfo, error)
	DefaultRouteLinkIndices() ([]int, error)
}

type SystemNetlinkProvider struct{}

func (SystemNetlinkProvider) Links() ([]NetlinkLinkInfo, error) {
	links, err := netlink.LinkList()
	if err != nil {
		return nil, err
	}
	res := make([]NetlinkLinkInfo, 0, len(links))
	for _, link := range links {
		attrs := link.Attrs()
		hasPriv := false
		if addrs, err := netlink.AddrList(link, netlink.FAMILY_ALL); err == nil {
			for _, a := range addrs {
				ip, ok := netip.AddrFromSlice(a.IP)
				if !ok {
					continue
				}
				ip = ip.Unmap()
				if ip.IsPrivate() {
					hasPriv = true
					break
				}
			}
		}
		res = append(res, NetlinkLinkInfo{
			Index:           attrs.Index,
			Name:            attrs.Name,
			Type:            link.Type(),
			HasPrivateOrUla: hasPriv,
		})
	}
	return res, nil
}

func (SystemNetlinkProvider) DefaultRouteLinkIndices() ([]int, error) {
	routes, err := netlink.RouteListFiltered(
		netlink.FAMILY_ALL,
		&netlink.Route{Table: unix.RT_TABLE_UNSPEC},
		netlink.RT_FILTER_TABLE,
	)
	if err != nil {
		return nil, err
	}

	seen := make(map[int]struct{})
	indices := make([]int, 0)
	addIdx := func(idx int) {
		if idx <= 0 {
			return
		}
		if _, ok := seen[idx]; !ok {
			seen[idx] = struct{}{}
			indices = append(indices, idx)
		}
	}

	for _, r := range routes {
		if !isDefaultRouteDst(r) {
			continue
		}
		addIdx(r.LinkIndex)
		for _, nh := range r.MultiPath {
			addIdx(nh.LinkIndex)
		}
	}
	return indices, nil
}

func isDefaultRouteDst(r netlink.Route) bool {
	if r.Dst == nil {
		return true
	}
	ones, _ := r.Dst.Mask.Size()
	return ones == 0
}

type ubusNetworkDump struct {
	Interface []ubusNetworkInterface `json:"interface"`
}

type ubusNetworkInterface struct {
	Interface string           `json:"interface"`
	Up        bool             `json:"up"`
	Device    string           `json:"device"`
	L3Device  string           `json:"l3_device"`
	Route     []ubusRouteEntry `json:"route"`
}

type ubusRouteEntry struct {
	Target string `json:"target"`
	Mask   int    `json:"mask"`
}

type ubusUciFirewall struct {
	Values map[string]ubusFirewallSection `json:"values"`
}

type ubusFirewallSection struct {
	Type    string `json:".type"`
	Name    string `json:"name"`
	Masq    string `json:"masq"`
	Network any    `json:"network"`
}

func DetectNetworkRoles(
	reader FsReaderInterface,
	runner CommandRunnerInterface,
	nl NetlinkProvider,
	knownNames []string,
) NetworkRolesResult {
	if nl == nil {
		nl = SystemNetlinkProvider{}
	}

	roles := make(map[string]InterfaceRoleInfo)
	ensureInfo := func(name string) InterfaceRoleInfo {
		if info, ok := roles[name]; ok {
			return info
		}
		return InterfaceRoleInfo{Role: model.InterfaceRoleOther}
	}

	// 1. 先采集 Netlink 拓扑与默认路由（包含策略路由表和多路径 ECMP）
	indexToName := make(map[int]string)
	linkTypes := make(map[string]string)
	linkHasPrivate := make(map[string]bool)

	if links, err := nl.Links(); err == nil {
		for _, l := range links {
			indexToName[l.Index] = l.Name
			linkTypes[l.Name] = l.Type
			linkHasPrivate[l.Name] = l.HasPrivateOrUla

			info := ensureInfo(l.Name)
			info.IsBridge = l.Type == "bridge"
			if IsVirtualInterface(l.Name, l.Type) {
				info.Role = model.InterfaceRoleVirtual
			}
			roles[l.Name] = info
		}
	}

	for _, name := range knownNames {
		if _, ok := roles[name]; !ok {
			role := model.InterfaceRoleOther
			if IsVirtualInterface(name, linkTypes[name]) {
				role = model.InterfaceRoleVirtual
			}
			roles[name] = InterfaceRoleInfo{Role: role}
		}
	}

	if defaultIndices, err := nl.DefaultRouteLinkIndices(); err == nil {
		for _, idx := range defaultIndices {
			name, ok := indexToName[idx]
			if !ok || name == "" {
				continue
			}
			info := ensureInfo(name)
			info.IsDefaultRoute = true
			if info.Role != model.InterfaceRoleVirtual {
				info.Role = model.InterfaceRoleWan
			}
			roles[name] = info
		}
	}

	// 2. OpenWrt 原生机制（ubus / UCI firewall zone）优先校准逻辑接口与物理/三层设备映射
	openWrtLogicalRoles := detectOpenWrtZoneRoles(reader, runner)
	if runner != nil {
		if rawDump, err := runner.Run("ubus", "call", "network.interface", "dump"); err == nil && rawDump != "" {
			var dump ubusNetworkDump
			if json.Unmarshal([]byte(rawDump), &dump) == nil {
				for _, iface := range dump.Interface {
					dev := iface.L3Device
					if dev == "" {
						dev = iface.Device
					}
					if dev == "" {
						continue
					}

					info := ensureInfo(dev)
					for _, rt := range iface.Route {
						if (rt.Target == "0.0.0.0" || rt.Target == "::") && rt.Mask == 0 {
							info.IsDefaultRoute = true
							break
						}
					}

					if info.Role == model.InterfaceRoleVirtual || IsVirtualInterface(dev, linkTypes[dev]) {
						info.Role = model.InterfaceRoleVirtual
						roles[dev] = info
						continue
					}

					if zoneRole, ok := openWrtLogicalRoles[iface.Interface]; ok {
						info.Role = zoneRole
					} else if info.IsDefaultRoute {
						info.Role = model.InterfaceRoleWan
					}
					roles[dev] = info
				}
			}
		}
	}

	// 3. 对尚未归类的接口做 Netlink 启发式兜底（支持非 OpenWrt / 旁路由 / 多 LAN 网桥）
	for name, info := range roles {
		if info.Role == model.InterfaceRoleVirtual || info.Role == model.InterfaceRoleWan || info.Role == model.InterfaceRoleLan {
			continue
		}
		if IsVirtualInterface(name, linkTypes[name]) {
			info.Role = model.InterfaceRoleVirtual
		} else if info.IsBridge || linkHasPrivate[name] || name == primaryLanBridge {
			info.Role = model.InterfaceRoleLan
		}
		roles[name] = info
	}

	var wanList []string
	var lanList []string
	for name, info := range roles {
		switch info.Role {
		case model.InterfaceRoleWan:
			wanList = append(wanList, name)
		case model.InterfaceRoleLan:
			lanList = append(lanList, name)
		}
	}

	sort.Slice(wanList, func(i, j int) bool {
		a, b := wanList[i], wanList[j]
		ia, ib := roles[a], roles[b]
		if ia.IsDefaultRoute != ib.IsDefaultRoute {
			return ia.IsDefaultRoute
		}
		ap := strings.HasPrefix(a, "pppoe")
		bp := strings.HasPrefix(b, "pppoe")
		if ap != bp {
			return ap
		}
		return a < b
	})

	sort.Slice(lanList, func(i, j int) bool {
		a, b := lanList[i], lanList[j]
		if a == primaryLanBridge || b == primaryLanBridge {
			return a == primaryLanBridge
		}
		ia, ib := roles[a], roles[b]
		if ia.IsBridge != ib.IsBridge {
			return ia.IsBridge
		}
		return a < b
	})

	return NetworkRolesResult{
		Roles:         roles,
		WanInterfaces: wanList,
		LanInterfaces: lanList,
	}
}

func SelectPrimaryLanInterface(roles NetworkRolesResult) string {
	if len(roles.LanInterfaces) > 0 {
		return roles.LanInterfaces[0]
	}
	return primaryLanBridge
}

func IsVirtualInterface(name, linkType string) bool {
	if name == "" {
		return false
	}
	lower := strings.ToLower(name)
	if lower == "lo" || lower == "loopback" {
		return true
	}

	virtualTypes := []string{"tun", "tap", "wireguard", "veth", "dummy", "gre", "gretap", "ipip", "sit", "vti", "vxlan", "macvlan", "ifb"}
	if slices.Contains(virtualTypes, strings.ToLower(linkType)) {
		return true
	}

	virtualPrefixes := []string{"docker", "veth", "tun", "tap", "wg", "tailscale", "zt", "virbr", "ifb", "mihomo", "singbox"}
	for _, p := range virtualPrefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}

	// Docker 自定义网桥通常为 br-<12位hex>
	if strings.HasPrefix(lower, "br-") && len(lower) == 15 && isHexString(lower[3:]) {
		return true
	}

	return false
}

func isHexString(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')
		if !isHex {
			return false
		}
	}
	return len(s) > 0
}

func detectOpenWrtZoneRoles(reader FsReaderInterface, runner CommandRunnerInterface) map[string]model.InterfaceRole {
	result := make(map[string]model.InterfaceRole)

	if runner != nil {
		if raw, err := runner.Run("ubus", "call", "uci", "get", `{"config":"firewall"}`); err == nil && raw != "" {
			var parsed ubusUciFirewall
			if json.Unmarshal([]byte(raw), &parsed) == nil && len(parsed.Values) > 0 {
				for _, sec := range parsed.Values {
					if sec.Type != "zone" {
						continue
					}
					role := classifyFirewallZone(sec.Name, sec.Masq == "1")
					if role == "" {
						continue
					}
					for _, netName := range extractNetworkNames(sec.Network) {
						result[netName] = role
					}
				}
				return result
			}
		}
	}

	if reader != nil {
		if raw, err := reader.ReadFile(firewallConfigPath); err == nil && raw != "" {
			parseFirewallConfigText(raw, result)
		}
	}

	return result
}

func classifyFirewallZone(zoneName string, masq bool) model.InterfaceRole {
	lower := strings.ToLower(zoneName)
	if masq || strings.HasPrefix(lower, "wan") {
		return model.InterfaceRoleWan
	}
	if strings.HasPrefix(lower, "lan") || strings.HasPrefix(lower, "guest") || strings.HasPrefix(lower, "iot") {
		return model.InterfaceRoleLan
	}
	return ""
}

func extractNetworkNames(v any) []string {
	switch val := v.(type) {
	case string:
		return strings.Fields(val)
	case []any:
		out := make([]string, 0, len(val))
		for _, item := range val {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func parseFirewallConfigText(raw string, out map[string]model.InterfaceRole) {
	var inZone bool
	var zoneName string
	var masq bool
	var networks []string

	flush := func() {
		if !inZone {
			return
		}
		role := classifyFirewallZone(zoneName, masq)
		if role != "" {
			for _, n := range networks {
				out[n] = role
			}
		}
	}

	for line := range strings.SplitSeq(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "config ") {
			flush()
			fields := strings.Fields(line)
			inZone = len(fields) >= 2 && strings.Trim(fields[1], "'\"") == "zone"
			zoneName = ""
			masq = false
			networks = nil
			continue
		}
		if !inZone {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		directive := fields[0]
		key := strings.Trim(fields[1], "'\"")
		if directive == "option" {
			val := strings.Trim(strings.Join(fields[2:], " "), "'\"")
			switch key {
			case "name":
				zoneName = val
			case "masq":
				masq = val == "1"
			case "network":
				networks = append(networks, strings.Fields(val)...)
			}
		} else if directive == "list" && key == "network" {
			val := strings.Trim(fields[2], "'\"")
			if val != "" {
				networks = append(networks, val)
			}
		}
	}
	flush()
}
