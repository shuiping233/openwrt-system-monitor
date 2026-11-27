package metric

import (
	"context"
	"log"
	"maps"
	"openwrt-diskio-api/backend/model"
	"openwrt-diskio-api/backend/utils"
	"sync"
	"sync/atomic"
	"time"
)

type DynamicMetricService struct {
	UpdateInterval      uint
	activeChan          chan struct{}
	lastRequestTimeUnix int64
	reader              FsReaderInterface
	dynamicMetric       atomic.Pointer[model.DynamicMetric]
	rolesMu             sync.RWMutex
	networkRoles        map[string]InterfaceRoleInfo
}

func NewDynamicMetricService(reader FsReaderInterface, updateInterval uint) *DynamicMetricService {
	dms := &DynamicMetricService{
		UpdateInterval:      updateInterval,
		activeChan:          make(chan struct{}, 1),
		lastRequestTimeUnix: time.Now().UnixNano(),
		reader:              reader,
		networkRoles:        map[string]InterfaceRoleInfo{},
	}
	dms.dynamicMetric.Store(newEmptyDynamicMetric())
	return dms
}

func (dms *DynamicMetricService) SetNetworkRoles(roles map[string]InterfaceRoleInfo) {
	dms.rolesMu.Lock()
	defer dms.rolesMu.Unlock()
	copied := make(map[string]InterfaceRoleInfo, len(roles))
	maps.Copy(copied, roles)
	dms.networkRoles = copied
}

func (dms *DynamicMetricService) getNetworkRoles() map[string]InterfaceRoleInfo {
	dms.rolesMu.RLock()
	defer dms.rolesMu.RUnlock()
	return dms.networkRoles
}

func (dms *DynamicMetricService) ActiveSignal() {
	atomic.StoreInt64(&dms.lastRequestTimeUnix, time.Now().UnixNano())
	select {
	case dms.activeChan <- struct{}{}:
	default:
	}
}

func (dms *DynamicMetricService) Run(ctx context.Context) {
	diskSnap := model.DiskSnap{}
	cpuSnap := model.CpuSnap{}
	netSnap := model.NetSnap{
		Interfaces: map[string]model.NetSnapUnit{},
	}
	updateIntervalSecond := dms.UpdateInterval
	tickDuration := utils.SecondsToDuration(updateIntervalSecond)
	reader := dms.reader
	isRunning := true
	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()

	prevTime := time.Now()

	for {
		select {
		case <-ctx.Done():
			return
		case <-dms.activeChan:
			if !isRunning {
				log.Println("Enable dynamic system metric service")
				isRunning = true
				prevTime = time.Now()
			}
		case <-ticker.C:
			if !isRunning {
				continue
			}

			lastUnix := atomic.LoadInt64(&dms.lastRequestTimeUnix)
			lastRequestTime := time.Unix(0, lastUnix)
			if time.Since(lastRequestTime) > model.MinServiceRunDuration {
				log.Println("Disable dynamic system metric service")
				isRunning = false
				continue
			}

			currTime := time.Now()
			elapsed := currTime.Sub(prevTime).Seconds()
			if elapsed <= 0 {
				continue
			}
			networkMetric := ReadNetworkMetric(reader, &netSnap, updateIntervalSecond, dms.getNetworkRoles())
			cpuMetric := ReadCpuMetric(reader, &cpuSnap)
			storageMetric := ReadStorageMetric(reader, diskSnap, updateIntervalSecond)
			memoryMetric := ReadMemoryMetric(reader)
			systemMetric := ReadSystemMetric(reader)

			dms.dynamicMetric.Store(&model.DynamicMetric{
				Cpu:     cpuMetric,
				Memory:  memoryMetric,
				Network: networkMetric,
				Storage: storageMetric,
				System:  systemMetric,
			})
			prevTime = currTime
		}
	}
}

func (dms *DynamicMetricService) GetDynamicMetric() *model.DynamicMetric {
	if v := dms.dynamicMetric.Load(); v != nil {
		return v
	}
	return newEmptyDynamicMetric()
}
