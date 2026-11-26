package routers

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"openwrt-diskio-api/backend/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAPISpecExposure(t *testing.T) {
	t.Run("enabled exposes 3.1 openapi.json only", func(t *testing.T) {
		mux := http.NewServeMux()
		RegisterAPIRoutes(mux, true)

		req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		var spec map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &spec))
		assert.Equal(t, "3.1.0", spec["openapi"])

		paths, ok := spec["paths"].(map[string]any)
		require.True(t, ok)
		assert.Contains(t, paths, "/metric/dynamic")
		assert.Contains(t, paths, "/metric/static")
		assert.Contains(t, paths, "/metric/network_connection")
		assert.Contains(t, paths, "/metric/aggregation_traffic")
		assert.Contains(t, paths, "/dns/query")

		for _, disabledPath := range []string{"/docs", "/openapi.yaml"} {
			r := httptest.NewRequest(http.MethodGet, disabledPath, nil)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			assert.Equal(t, http.StatusNotFound, w.Code)
		}
	})

	t.Run("disabled hides openapi.json", func(t *testing.T) {
		mux := http.NewServeMux()
		RegisterAPIRoutes(mux, false)

		req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestMetricEndpointsReturnTypedSnapshots(t *testing.T) {
	Background.SetSnapshot(model.JsonCacheKeyDynamicMetric, time.Minute, &model.DynamicMetric{
		System: model.SystemMetric{Uptime: "1h 2m"},
		Cpu: model.CpuMetric{
			Total: model.CpuUsageMetric{Usage: model.MetricUnit{Value: 12.5, Unit: model.Percent}},
			Cores: []model.CpuCoreMetric{},
		},
		Storage: model.StorageMetric{Devices: []model.StorageDeviceMetric{}},
		Network: model.NetworkMetric{Interfaces: []model.NetworkInterfaceIoMetric{}},
	})
	Background.SetSnapshot(model.JsonCacheKeyStaticMetric, time.Minute, &model.StaticMetric{
		System: model.StaticSystemMetric{Hostname: "openwrt-test"},
		Network: model.StaticNetworkMetric{
			Global: model.StaticGlobalNetworkMetric{
				Dns:           []string{"223.5.5.5"},
				WanInterfaces: []string{"pppoe-wan"},
				LanInterfaces: []string{"br-lan"},
			},
			Interfaces: []model.StaticNetworkInterfaceMetric{},
		},
	})

	mux := http.NewServeMux()
	RegisterAPIRoutes(mux, true)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metric/dynamic", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var dyn model.DynamicMetric
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &dyn))
	assert.Equal(t, "1h 2m", dyn.System.Uptime)
	assert.Equal(t, 12.5, dyn.Cpu.Total.Usage.Value)

	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/metric/static", nil))
	require.Equal(t, http.StatusOK, rec2.Code)
	var st model.StaticMetric
	require.NoError(t, json.Unmarshal(rec2.Body.Bytes(), &st))
	assert.Equal(t, "openwrt-test", st.System.Hostname)
	assert.Equal(t, []string{"pppoe-wan"}, st.Network.Global.WanInterfaces)
}

func TestDnsQueryValidation(t *testing.T) {
	InitDnsQueryService("127.0.0.1", 100*time.Millisecond)
	mux := http.NewServeMux()
	RegisterAPIRoutes(mux, false)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dns/query", nil))
	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

	recEmpty := httptest.NewRecorder()
	mux.ServeHTTP(recEmpty, httptest.NewRequest(http.MethodGet, "/dns/query?ip=,%20", nil))
	assert.Equal(t, http.StatusBadRequest, recEmpty.Code)
}

func TestGzipMiddleware(t *testing.T) {
	largePayload := strings.Repeat("a", model.GzipThreshold+100)
	smallPayload := "small"

	mux := http.NewServeMux()
	mux.HandleFunc("GET /large", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(largePayload))
	})
	mux.HandleFunc("GET /small", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(smallPayload))
	})
	mux.HandleFunc("GET /precompressed", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write([]byte(largePayload))
	})

	handler := GzipMiddleware(mux, model.GzipThreshold)

	t.Run("compresses large payload when accepted", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/large", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
		zr, err := gzip.NewReader(rec.Body)
		require.NoError(t, err)
		body, err := io.ReadAll(zr)
		require.NoError(t, err)
		require.NoError(t, zr.Close())
		assert.Equal(t, largePayload, string(body))
	})

	t.Run("skips small payload below threshold", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/small", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Empty(t, rec.Header().Get("Content-Encoding"))
		assert.Equal(t, smallPayload, rec.Body.String())
	})

	t.Run("skips already encoded payload", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/precompressed", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
		assert.Equal(t, largePayload, rec.Body.String())
	})
}
