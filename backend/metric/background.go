//go:build linux
// +build linux

package metric

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"openwrt-diskio-api/backend/model"
	"openwrt-diskio-api/backend/utils"
)

type BackgroundService struct {
	Reader                                 FsReaderInterface
	Runner                                 CommandRunnerInterface
	jsonCache                              sync.Map
	UpdateStaticMetricInterval             uint
	UpdateDynamicMetricInterval            uint
	UpdateNetworkConnectionDetailsInterval uint
	TrafficCaptureInterfaceName            string
	TrafficKeyExpiredTime                  time.Duration
	updatingStatusMap                      sync.Map
	UpdateEventChan                        chan string
	wg                                     sync.WaitGroup
	ebpfService                            *EbpfNetTrafficService
	dynamicMetricService                   *DynamicMetricService
}

func (b *BackgroundService) SetConfig(
	updateStaticMetricInterval uint,
	updateDynamicMetricInterval uint,
	updateNetworkConnectionDetailsInterval uint,
	trafficCaptureInterfaceName string,
	trafficKeyExpiredTime time.Duration,
) {
	b.UpdateStaticMetricInterval = updateStaticMetricInterval
	b.UpdateDynamicMetricInterval = updateDynamicMetricInterval
	b.UpdateNetworkConnectionDetailsInterval = updateNetworkConnectionDetailsInterval
	b.TrafficCaptureInterfaceName = trafficCaptureInterfaceName
	b.TrafficKeyExpiredTime = trafficKeyExpiredTime
}
func (b *BackgroundService) SetUpdateStaticMetricInterval(interval uint) {
	b.UpdateStaticMetricInterval = interval
}
func (b *BackgroundService) SetUpdateDynamicMetricInterval(interval uint) {
	b.UpdateDynamicMetricInterval = interval
}
func (b *BackgroundService) SetUpdateNetworkConnectionDetailsInterval(interval uint) {
	b.UpdateNetworkConnectionDetailsInterval = interval
}

func (b *BackgroundService) UpdateStaticMetric() {
	updateInterval := b.UpdateStaticMetricInterval

	staticSystemMetric := ReadStaticSystemMetric(b.Reader, b.Runner)
	staticNetworkMetric, roles := ReadStaticNetworkMetric(b.Reader, b.Runner, nil)
	if b.dynamicMetricService != nil {
		b.dynamicMetricService.SetNetworkRoles(roles.Roles)
	}
	if b.TrafficCaptureInterfaceName == "" || b.TrafficCaptureInterfaceName == "auto" {
		b.TrafficCaptureInterfaceName = SelectPrimaryLanInterface(roles)
	}

	jsonBytes, err := json.Marshal(&model.StaticMetric{
		Network: staticNetworkMetric,
		System:  staticSystemMetric,
	})
	if err != nil {
		log.Fatalf("StaticMetric json marshal error : %s", err)
	}

	isGzip := false
	if len(jsonBytes) > model.GzipThreshold {
		gzipBytes, err := utils.GzipBytes(jsonBytes)
		if err != nil {
			log.Printf("StaticMetric gzip error : %s", err)
		} else {
			isGzip = true
			jsonBytes = gzipBytes
		}
	}

	b.setJsonBytes(
		model.JsonCacheKeyStaticMetric,
		time.Duration(updateInterval)*time.Second,
		jsonBytes,
		isGzip,
	)
}

func (b *BackgroundService) RunDynamicMetricService(ctx context.Context) {
	if b.dynamicMetricService == nil {
		b.dynamicMetricService = NewDynamicMetricService(
			b.Reader,
			b.UpdateDynamicMetricInterval,
		)
	}
	_, roles := ReadStaticNetworkMetric(b.Reader, b.Runner, nil)
	b.dynamicMetricService.SetNetworkRoles(roles.Roles)

	go b.dynamicMetricService.Run(ctx)
	b.UpdateDynamicMetric()
}

func (b *BackgroundService) DynamicMetricServiceActiveSignal() {
	b.dynamicMetricService.ActiveSignal()
}

func (b *BackgroundService) UpdateDynamicMetric() {
	dynamicMetric := b.dynamicMetricService.GetDynamicMetric()
	updateInterval := b.UpdateDynamicMetricInterval
	jsonBytes, err := json.Marshal(dynamicMetric)
	if err != nil {
		log.Fatalf("dynamicMetric json marshal error : %s", err)
	}

	isGzip := false
	if len(jsonBytes) > model.GzipThreshold {
		gzipBytes, err := utils.GzipBytes(jsonBytes)
		if err != nil {
			log.Printf("StaticMetric gzip error : %s", err)
		} else {
			isGzip = true
			jsonBytes = gzipBytes
		}
	}

	b.setJsonBytes(
		model.JsonCacheKeyDynamicMetric,
		time.Duration(updateInterval)*time.Second,
		jsonBytes,
		isGzip,
	)
}

func (b *BackgroundService) RunAggregationTrafficService(ctx context.Context) {
	if b.ebpfService == nil {
		b.ebpfService = NewEbpfNetTrafficService(
			b.TrafficKeyExpiredTime,
		)
	}
	if err := b.ebpfService.InitEbpfInterfaceDevice(b.TrafficCaptureInterfaceName); err != nil {
		log.Fatalf("init ebpf interface device error : %s", err)
	}
	go b.ebpfService.Run(ctx)
	b.UpdateAggregationTrafficMetric()
}

func (b *BackgroundService) AggregationTrafficServiceActiveSignal() {
	b.ebpfService.ActiveSignal()
}

func (b *BackgroundService) UpdateAggregationTrafficMetric() {
	aggregationTrafficMetric := b.ebpfService.GetAggregationTrafficMetric()
	jsonBytes, err := json.Marshal(aggregationTrafficMetric)
	if err != nil {
		log.Fatalf("AggregationTrafficMetric json marshal error : %s", err)
	}

	isGzip := false
	if len(jsonBytes) > model.GzipThreshold {
		gzipBytes, err := utils.GzipBytes(jsonBytes)
		if err != nil {
			log.Printf("StaticMetric gzip error : %s", err)
		} else {
			isGzip = true
			jsonBytes = gzipBytes
		}
	}

	b.setJsonBytes(
		model.JsonCacheKeyAggregationTraffic,
		time.Duration(1)*time.Second,
		jsonBytes,
		isGzip,
	)
}

func (b *BackgroundService) UpdateNetworkConnectionDetails() {
	updateInterval := b.UpdateNetworkConnectionDetailsInterval

	privateCidr := ReadPrivateIpv4Addresses(b.Runner)

	networkConnectionMetric := &model.NetworkConnectionMetric{}
	ReadConnectionMetric(b.Reader, networkConnectionMetric, privateCidr)

	jsonBytes, err := json.Marshal(networkConnectionMetric)
	if err != nil {
		log.Fatalf("NetworkConnectionDetails json marshal error : %s", err)
	}

	isGzip := false
	if len(jsonBytes) > model.GzipThreshold {
		gzipBytes, err := utils.GzipBytes(jsonBytes)
		if err != nil {
			log.Printf("StaticMetric gzip error : %s", err)
		} else {
			isGzip = true
			jsonBytes = gzipBytes
		}
	}

	b.setJsonBytes(
		model.JsonCacheKeyNetworkConnectionMetric,
		time.Duration(updateInterval)*time.Second,
		jsonBytes,
		isGzip,
	)
}

func (b *BackgroundService) Worker(index int) {
	b.wg.Add(1)
	defer b.wg.Done()
	for key := range b.UpdateEventChan {
		switch key {
		case model.JsonCacheKeyDynamicMetric:
			b.UpdateDynamicMetric()
		case model.JsonCacheKeyStaticMetric:
			b.UpdateStaticMetric()
		case model.JsonCacheKeyNetworkConnectionMetric:
			b.UpdateNetworkConnectionDetails()
		case model.JsonCacheKeyAggregationTraffic:
			b.UpdateAggregationTrafficMetric()
		}

		b.updatingStatusMap.Delete(key)
	}
	log.Printf("worker %d exit", index)
}

func (b *BackgroundService) setJsonBytes(key string, updateInterval time.Duration, value []byte, isGzip bool) {
	now := time.Now().UTC()
	b.jsonCache.Store(key,
		model.CacheValue{
			UpdateAt: now,
			ExpireAt: now.Add(updateInterval),
			Data:     value,
			IsGzip:   isGzip,
		},
	)
}
func (b *BackgroundService) GetJsonBytes(key string) ([]byte, bool) {
	rawCache, ok := b.jsonCache.Load(key)
	if !ok {
		log.Printf("get json cache failed : %s not found", key)
		return []byte{}, false
	}
	cache, ok := rawCache.(model.CacheValue)
	if !ok {
		log.Fatalf("get json cache %q failed : not valid %T ", key, model.CacheValue{})
	}

	now := time.Now().UTC()
	if now.After(cache.ExpireAt) {
		if _, loading := b.updatingStatusMap.LoadOrStore(key, true); !loading {
			select {
			case b.UpdateEventChan <- key:
			default:
				b.updatingStatusMap.Delete(key)
			}
		}
	}
	return cache.Data, cache.IsGzip
}

func (b *BackgroundService) Close() {
	if b.UpdateEventChan != nil {
		close(b.UpdateEventChan)
	}
	b.ebpfService.Close()
	b.wg.Wait()
}
