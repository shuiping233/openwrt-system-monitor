package routers

import (
	"context"
	"openwrt-diskio-api/backend/metric"
	"time"

	"github.com/spf13/afero"
)

const workerNumber = 3

var (
	reader     = metric.FsReader{Fs: afero.NewOsFs()}
	runner     = metric.CommandRunner{}
	Background = metric.BackgroundService{
		Reader:          reader,
		Runner:          runner,
		UpdateEventChan: make(chan string, workerNumber),
	}
)

func InitAllMetricService(
	staticMetricInterval uint,
	dynamicMetricInterval uint,
	networkConnectionInterval uint,
	trafficCaptureInterfaceName string,
	trafficKeyExpiredTime time.Duration,
) {
	Background.SetConfig(
		staticMetricInterval,
		dynamicMetricInterval,
		networkConnectionInterval,
		trafficCaptureInterfaceName,
		trafficKeyExpiredTime,
	)
	Background.UpdateStaticMetric()
	Background.UpdateNetworkConnectionDetails()
}

func RunAllMetricService(ctx context.Context) {
	go Background.RunDynamicMetricService(ctx)
	go Background.RunAggregationTrafficService(ctx)
	for index := range workerNumber {
		go Background.Worker(index)
	}
}
