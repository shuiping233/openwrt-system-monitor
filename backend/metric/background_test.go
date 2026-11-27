package metric

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDynamicMetricService_NonNilSlices(t *testing.T) {
	dms := NewDynamicMetricService(&TestReader{}, 2)
	got := dms.GetDynamicMetric()
	require.NotNil(t, got)
	assert.NotNil(t, got.Cpu.Cores)
	assert.NotNil(t, got.Storage.Devices)
	assert.NotNil(t, got.Network.Interfaces)

	bg := &BackgroundService{dynamicMetricService: dms}
	bg.UpdateDynamicMetric()
	cached := bg.GetDynamicMetric()

	raw, err := json.Marshal(cached)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"cores":[]`)
	assert.Contains(t, string(raw), `"devices":[]`)
	assert.Contains(t, string(raw), `"interfaces":[]`)
}
