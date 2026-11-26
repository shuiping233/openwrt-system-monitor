package routers

import (
	"context"
	"encoding/json"
	"net/http"

	"openwrt-diskio-api/backend/model"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

const metricsTag = "Metrics"

type DynamicMetricOutput struct {
	Body *model.DynamicMetric
}

type NetworkConnectionMetricOutput struct {
	Body *model.NetworkConnectionMetric
}

type StaticMetricOutput struct {
	Body *model.StaticMetric
}

type AggregationTrafficOutput struct {
	Body *model.AggregationTrafficMetric
}

func NewHumaConfig() huma.Config {
	cfg := huma.DefaultConfig("OpenWrt DiskIO API", "1.0.0")
	// 仅暴露 /openapi.json（由外部按开关控制），禁用 /docs、/schemas 与 $schema 链接注入
	cfg.OpenAPIPath = ""
	cfg.DocsPath = ""
	cfg.SchemasPath = ""
	cfg.CreateHooks = nil
	cfg.Formats = map[string]huma.Format{
		"application/json": huma.DefaultJSONFormat,
		"json":             huma.DefaultJSONFormat,
	}
	cfg.DefaultFormat = "application/json"
	return cfg
}

func RegisterAPIRoutes(mux *http.ServeMux, enableOpenAPI bool) huma.API {
	api := humago.New(mux, NewHumaConfig())

	huma.Register(api, huma.Operation{
		OperationID: "get-dynamic-metric",
		Method:      http.MethodGet,
		Path:        "/metric/dynamic",
		Summary:     "Get dynamic system metrics",
		Tags:        []string{metricsTag},
	}, func(ctx context.Context, input *struct{}) (*DynamicMetricOutput, error) {
		res := Background.GetDynamicMetric()
		Background.DynamicMetricServiceActiveSignal()
		return &DynamicMetricOutput{Body: res}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-network-connection-metric",
		Method:      http.MethodGet,
		Path:        "/metric/network_connection",
		Summary:     "Get active network connections",
		Tags:        []string{metricsTag},
	}, func(ctx context.Context, input *struct{}) (*NetworkConnectionMetricOutput, error) {
		return &NetworkConnectionMetricOutput{Body: Background.GetNetworkConnectionMetric()}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-static-metric",
		Method:      http.MethodGet,
		Path:        "/metric/static",
		Summary:     "Get static system and network configuration",
		Tags:        []string{metricsTag},
	}, func(ctx context.Context, input *struct{}) (*StaticMetricOutput, error) {
		return &StaticMetricOutput{Body: Background.GetStaticMetric()}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-aggregation-traffic",
		Method:      http.MethodGet,
		Path:        "/metric/aggregation_traffic",
		Summary:     "Get eBPF aggregated per-IP traffic metrics",
		Tags:        []string{metricsTag},
	}, func(ctx context.Context, input *struct{}) (*AggregationTrafficOutput, error) {
		res := Background.GetAggregationTrafficMetric()
		Background.AggregationTrafficServiceActiveSignal()
		return &AggregationTrafficOutput{Body: res}, nil
	})

	RegisterDnsRoutes(api)

	if enableOpenAPI {
		specBytes, err := json.Marshal(api.OpenAPI())
		if err == nil {
			mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(specBytes)
			})
		}
	}

	return api
}
