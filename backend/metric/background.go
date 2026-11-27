//go:build linux

package metric

import (
	"context"
	"log"
	"sync"
	"time"

	"openwrt-diskio-api/backend/model"
	"openwrt-diskio-api/backend/utils"
)

type snapshotEntry struct {
	UpdateAt time.Time
	ExpireAt time.Time
	Data     any
}

type BackgroundService struct {
	Reader                                 FsReaderInterface
	Runner                                 CommandRunnerInterface
	snapshotCache                          sync.Map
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

	b.setSnapshot(
		model.JsonCacheKeyStaticMetric,
		utils.SecondsToDuration(updateInterval),
		&model.StaticMetric{
			Network: staticNetworkMetric,
			System:  staticSystemMetric,
		},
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
	if b.dynamicMetricService != nil {
		b.dynamicMetricService.ActiveSignal()
	}
}

func (b *BackgroundService) UpdateDynamicMetric() {
	dynamicMetric := b.dynamicMetricService.GetDynamicMetric()
	b.setSnapshot(
		model.JsonCacheKeyDynamicMetric,
		utils.SecondsToDuration(b.UpdateDynamicMetricInterval),
		dynamicMetric,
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
	if b.ebpfService != nil {
		b.ebpfService.ActiveSignal()
	}
}

func (b *BackgroundService) UpdateAggregationTrafficMetric() {
	aggregationTrafficMetric := b.ebpfService.GetAggregationTrafficMetric()
	b.setSnapshot(
		model.JsonCacheKeyAggregationTraffic,
		time.Second,
		aggregationTrafficMetric,
	)
}

func (b *BackgroundService) UpdateNetworkConnectionDetails() {
	privateCidr := ReadPrivateIpv4Addresses(b.Runner)

	networkConnectionMetric := &model.NetworkConnectionMetric{
		Details: []model.NetworkConnection{},
	}
	ReadConnectionMetric(b.Reader, networkConnectionMetric, privateCidr)

	b.setSnapshot(
		model.JsonCacheKeyNetworkConnectionMetric,
		utils.SecondsToDuration(b.UpdateNetworkConnectionDetailsInterval),
		networkConnectionMetric,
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

func (b *BackgroundService) setSnapshot(key string, updateInterval time.Duration, value any) {
	now := time.Now().UTC()
	b.snapshotCache.Store(key, snapshotEntry{
		UpdateAt: now,
		ExpireAt: now.Add(updateInterval),
		Data:     value,
	})
}

func (b *BackgroundService) SetSnapshot(key string, updateInterval time.Duration, value any) {
	b.setSnapshot(key, updateInterval, value)
}

func (b *BackgroundService) getSnapshot(key string) any {
	rawCache, ok := b.snapshotCache.Load(key)
	if !ok {
		return nil
	}
	entry, ok := rawCache.(snapshotEntry)
	if !ok {
		return nil
	}

	if time.Now().UTC().After(entry.ExpireAt) && b.UpdateEventChan != nil {
		if _, loading := b.updatingStatusMap.LoadOrStore(key, true); !loading {
			select {
			case b.UpdateEventChan <- key:
			default:
				b.updatingStatusMap.Delete(key)
			}
		}
	}
	return entry.Data
}

func newEmptyDynamicMetric() *model.DynamicMetric {
	return &model.DynamicMetric{
		Storage: model.StorageMetric{Devices: []model.StorageDeviceMetric{}},
		Cpu:     model.CpuMetric{Cores: []model.CpuCoreMetric{}},
		Network: model.NetworkMetric{Interfaces: []model.NetworkInterfaceIoMetric{}},
	}
}

func (b *BackgroundService) GetDynamicMetric() *model.DynamicMetric {
	if v, ok := b.getSnapshot(model.JsonCacheKeyDynamicMetric).(*model.DynamicMetric); ok && v != nil {
		return v
	}
	return newEmptyDynamicMetric()
}

func (b *BackgroundService) GetStaticMetric() *model.StaticMetric {
	if v, ok := b.getSnapshot(model.JsonCacheKeyStaticMetric).(*model.StaticMetric); ok && v != nil {
		return v
	}
	return &model.StaticMetric{
		Network: model.StaticNetworkMetric{
			Global: model.StaticGlobalNetworkMetric{
				Dns:           []string{},
				WanInterfaces: []string{},
				LanInterfaces: []string{},
			},
			Interfaces: []model.StaticNetworkInterfaceMetric{},
		},
	}
}

func (b *BackgroundService) GetNetworkConnectionMetric() *model.NetworkConnectionMetric {
	if v, ok := b.getSnapshot(model.JsonCacheKeyNetworkConnectionMetric).(*model.NetworkConnectionMetric); ok && v != nil {
		return v
	}
	return &model.NetworkConnectionMetric{
		Details: []model.NetworkConnection{},
	}
}

func (b *BackgroundService) GetAggregationTrafficMetric() *model.AggregationTrafficMetric {
	if v, ok := b.getSnapshot(model.JsonCacheKeyAggregationTraffic).(*model.AggregationTrafficMetric); ok && v != nil {
		return v
	}
	return &model.AggregationTrafficMetric{
		Details: []model.AggregationTrafficDetails{},
	}
}

func (b *BackgroundService) Close() {
	if b.UpdateEventChan != nil {
		close(b.UpdateEventChan)
	}
	if b.ebpfService != nil {
		b.ebpfService.Close()
	}
	b.wg.Wait()
}
