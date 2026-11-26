//go:build linux
// +build linux

package metric

import (
	"openwrt-diskio-api/backend/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockNetlinkProvider struct {
	links         []NetlinkLinkInfo
	defaultRoutes []int
}

func (m mockNetlinkProvider) Links() ([]NetlinkLinkInfo, error) {
	return m.links, nil
}

func (m mockNetlinkProvider) DefaultRouteLinkIndices() ([]int, error) {
	return m.defaultRoutes, nil
}

func TestDetectNetworkRoles_OpenWrtMultiWanAndMultiLan(t *testing.T) {
	reader := &TestReader{}
	runner := &TestCommandRunner{}

	uciFirewall := `{
		"values": {
			"cfg01": { ".type": "zone", "name": "lan", "network": ["lan", "lan_iot"] },
			"cfg02": { ".type": "zone", "name": "wan", "masq": "1", "network": ["wan", "wan2"] }
		}
	}`
	ubusDump := `{
		"interface": [
			{ "interface": "lan", "up": true, "device": "br-lan", "l3_device": "br-lan" },
			{ "interface": "lan_iot", "up": true, "device": "br-iot", "l3_device": "br-iot" },
			{ "interface": "wan", "up": true, "device": "eth1", "l3_device": "pppoe-wan", "route": [{"target": "0.0.0.0", "mask": 0}] },
			{ "interface": "wan2", "up": true, "device": "eth2", "l3_device": "eth2" }
		]
	}`

	runner.On("Run", "ubus", []string{"call", "uci", "get", `{"config":"firewall"}`}).Return(uciFirewall, nil)
	runner.On("Run", "ubus", []string{"call", "network.interface", "dump"}).Return(ubusDump, nil)

	nl := mockNetlinkProvider{
		links: []NetlinkLinkInfo{
			{Index: 1, Name: "lo", Type: "device"},
			{Index: 2, Name: "br-lan", Type: "bridge", HasPrivateOrUla: true},
			{Index: 3, Name: "br-iot", Type: "bridge", HasPrivateOrUla: true},
			{Index: 4, Name: "pppoe-wan", Type: "ppp"},
			{Index: 5, Name: "eth2", Type: "device"},
			{Index: 6, Name: "tun0", Type: "tun", HasPrivateOrUla: true},
			{Index: 7, Name: "br-a1b2c3d4e5f6", Type: "bridge", HasPrivateOrUla: true},
		},
		defaultRoutes: []int{4, 5, 6},
	}

	res := DetectNetworkRoles(reader, runner, nl, nil)

	assert.Equal(t, []string{"pppoe-wan", "eth2"}, res.WanInterfaces)
	assert.Equal(t, []string{"br-lan", "br-iot"}, res.LanInterfaces)
	assert.Equal(t, model.InterfaceRoleVirtual, res.Roles["tun0"].Role)
	assert.Equal(t, model.InterfaceRoleVirtual, res.Roles["br-a1b2c3d4e5f6"].Role)
	assert.Equal(t, "br-lan", SelectPrimaryLanInterface(res))
}

func TestDetectNetworkRoles_NetlinkFallbackAndFirewallFile(t *testing.T) {
	reader := &TestReader{}
	runner := &TestCommandRunner{}

	runner.On("Run", mock.Anything, mock.Anything).Return("", assert.AnError)
	reader.On("ReadFile", firewallConfigPath).Return(`
config zone
	option name 'lan'
	list network 'lan'
config zone
	option name 'wan'
	option masq '1'
	option network 'wan wan6'
`, nil)

	nl := mockNetlinkProvider{
		links: []NetlinkLinkInfo{
			{Index: 2, Name: "eth0", Type: "device", HasPrivateOrUla: true},
			{Index: 3, Name: "eth1", Type: "device"},
			{Index: 4, Name: "wg0", Type: "wireguard", HasPrivateOrUla: true},
		},
		defaultRoutes: []int{3, 4},
	}

	res := DetectNetworkRoles(reader, runner, nl, nil)
	assert.Equal(t, []string{"eth1"}, res.WanInterfaces)
	assert.Equal(t, []string{"eth0"}, res.LanInterfaces)
	assert.Equal(t, model.InterfaceRoleVirtual, res.Roles["wg0"].Role)
	assert.Equal(t, "eth0", SelectPrimaryLanInterface(res))
}
