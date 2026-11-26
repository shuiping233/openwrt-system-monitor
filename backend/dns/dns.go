package dns

import (
	"context"
	"log"
	"net"
	"openwrt-diskio-api/backend/model"
	"strings"
	"sync"
	"time"
)

const (
	DnsCacheExpireTime      = 5 * time.Minute
	NegativeCacheExpireTime = 30 * time.Second
	maxConcurrentLookups    = 16
)

type DnsQueryService struct {
	dnsCache        sync.Map
	resolver        *net.Resolver
	queryTimeout    time.Duration
	neighborService *NeighborService
	lookupHostFn    func(ctx context.Context, ip string) ([]string, error)
}

func NewDnsQueryService(dnsIp string, queryTimeout time.Duration) *DnsQueryService {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: queryTimeout,
			}
			return d.DialContext(ctx, "udp", net.JoinHostPort(dnsIp, "53"))
		},
	}

	return &DnsQueryService{
		dnsCache:        sync.Map{},
		resolver:        resolver,
		queryTimeout:    queryTimeout,
		neighborService: NewNeighborService(),
	}
}

func (dqs *DnsQueryService) Start(ctx context.Context) {
	if dqs == nil || dqs.neighborService == nil {
		return
	}
	go dqs.neighborService.Run(ctx)
}

// SetLookupHostFnForTest overrides PTR resolution in tests.
func (dqs *DnsQueryService) SetLookupHostFnForTest(fn func(ctx context.Context, ip string) ([]string, error)) {
	dqs.lookupHostFn = fn
}

func (dqs *DnsQueryService) LookupAddr(ips []string) (model.DnsResult, error) {
	return dqs.LookupAddrContext(context.Background(), ips)
}

func (dqs *DnsQueryService) LookupAddrContext(ctx context.Context, ips []string) (model.DnsResult, error) {
	result := make(model.DnsResult, len(ips))
	if len(ips) == 0 {
		return result, nil
	}

	seen := make(map[string]struct{}, len(ips))
	uncached := make([]string, 0, len(ips))
	now := time.Now()

	for _, ip := range ips {
		if _, ok := seen[ip]; ok {
			continue
		}
		seen[ip] = struct{}{}

		if rawCache, ok := dqs.dnsCache.Load(ip); ok {
			cache, valid := rawCache.(model.CacheDnsValue)
			if !valid {
				log.Printf("get dns cache %q failed : not valid %T ", ip, model.CacheDnsValue{})
			} else if cache.ExpireAt.After(now) {
				if len(cache.Data) > 0 {
					result[ip] = cache.Data
				} else {
					log.Printf("[dns-debug] ip=%s skipped_by=negative_cache remaining=%s", ip, cache.ExpireAt.Sub(now).Round(time.Millisecond))
				}
				continue
			}
		}
		uncached = append(uncached, ip)
	}

	if len(uncached) == 0 {
		return result, nil
	}

	workerCount := min(maxConcurrentLookups, len(uncached))
	jobs := make(chan string, len(uncached))
	for _, ip := range uncached {
		jobs <- ip
	}
	close(jobs)

	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(workerCount)
	for range workerCount {
		go func() {
			defer wg.Done()
			for ip := range jobs {
				if ctx.Err() != nil {
					return
				}
				hostnames := dqs.lookupSingle(ctx, ip)
				if len(hostnames) > 0 {
					mu.Lock()
					result[ip] = hostnames
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()

	return result, nil
}

func (dqs *DnsQueryService) lookupSingle(parentCtx context.Context, ip string) []string {
	ctx, cancel := context.WithTimeout(parentCtx, dqs.queryTimeout)
	defer cancel()

	start := time.Now()
	var names []string
	var err error
	if dqs.lookupHostFn != nil {
		names, err = dqs.lookupHostFn(ctx, ip)
	} else {
		names, err = dqs.resolver.LookupAddr(ctx, ip)
	}

	if err != nil || len(names) == 0 {
		log.Printf(
			"[dns-debug] ptr_failed ip=%s elapsed=%s err=%v names=%v",
			ip,
			time.Since(start).Round(time.Millisecond),
			err,
			names,
		)
		names = dqs.LookupIpv6ByNeighborService(ip)
	}

	if len(names) == 0 {
		// 仅在非外部上下文取消时做短时间负缓存，避免不可达公网 IP 频繁重试
		if parentCtx.Err() == nil {
			dqs.dnsCache.Store(ip, model.CacheDnsValue{
				ExpireAt: time.Now().Add(NegativeCacheExpireTime),
				Data:     nil,
			})
		}
		return nil
	}

	hostnameList := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.TrimSuffix(name, ".")
		if name != "" {
			hostnameList = append(hostnameList, name)
		}
	}
	if len(hostnameList) == 0 {
		return nil
	}

	dqs.dnsCache.Store(ip, model.CacheDnsValue{
		ExpireAt: time.Now().Add(DnsCacheExpireTime),
		Data:     hostnameList,
	})
	return hostnameList
}

func (dqs *DnsQueryService) LookupIpv6ByNeighborService(ip string) []string {
	result := make([]string, 0, 1)
	if dqs.neighborService == nil {
		log.Println("neighbor service is not init , skip Neighbor Service(Mac addr) lookup")
		return result
	}
	// 防止无限递归,也不查ipv4的arp
	if !strings.Contains(ip, ":") {
		return result
	}
	dqs.neighborService.ActiveSignal()

	mac := dqs.neighborService.GetMac(ip)
	if mac == "" {
		log.Printf("[dns-debug] neighbor_failed ip=%s reason=mac_not_found", ip)
		return result
	}
	v4 := dqs.neighborService.GetV4ByMac(mac)
	if v4 == "" {
		log.Printf("[dns-debug] neighbor_failed ip=%s mac=%s reason=ipv4_not_found_for_mac", ip, mac)
		return result
	}

	v4Res, _ := dqs.LookupAddr([]string{v4})
	if hostnameList, exists := v4Res[v4]; exists && len(hostnameList) > 0 {
		result = hostnameList
	} else {
		log.Printf("[dns-debug] neighbor_failed ip=%s mac=%s v4=%s reason=v4_ptr_empty", ip, mac, v4)
	}
	return result
}
