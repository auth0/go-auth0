package management

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func metricStreamJSON(destType string) string {
	return `{
		"id": "mst_123",
		"name": "stream",
		"status": "enabled",
		"destination": {
			"type": "` + destType + `",
			"configuration": {"api_key": "key"}
		}
	}`
}

// The union decoders must pick the variant from destination.type rather than
// the first variant that happens to decode without error.
func TestMetricStreamUnionDecodeByDestinationType(t *testing.T) {
	tests := []struct {
		destType string
		check    func(t *testing.T, ds, otlp, cw bool)
	}{
		{"datadog", func(t *testing.T, ds, otlp, cw bool) { assert.True(t, ds); assert.False(t, otlp); assert.False(t, cw) }},
		{"otlp", func(t *testing.T, ds, otlp, cw bool) { assert.False(t, ds); assert.True(t, otlp); assert.False(t, cw) }},
		{"cloudwatch", func(t *testing.T, ds, otlp, cw bool) { assert.False(t, ds); assert.False(t, otlp); assert.True(t, cw) }},
	}

	for _, tc := range tests {
		raw := []byte(metricStreamJSON(tc.destType))

		t.Run("Get/"+tc.destType, func(t *testing.T) {
			var v GetMetricStreamResponseContent
			require.NoError(t, json.Unmarshal(raw, &v))
			tc.check(t, v.DatadogMetricStream != nil, v.OtlpMetricStream != nil, v.CloudWatchMetricStream != nil)
		})
		t.Run("Create/"+tc.destType, func(t *testing.T) {
			var v CreateMetricStreamResponseContent
			require.NoError(t, json.Unmarshal(raw, &v))
			tc.check(t, v.DatadogMetricStream != nil, v.OtlpMetricStream != nil, v.CloudWatchMetricStream != nil)
		})
		t.Run("Update/"+tc.destType, func(t *testing.T) {
			var v UpdateMetricStreamResponseContent
			require.NoError(t, json.Unmarshal(raw, &v))
			tc.check(t, v.DatadogMetricStream != nil, v.OtlpMetricStream != nil, v.CloudWatchMetricStream != nil)
		})
		t.Run("List/"+tc.destType, func(t *testing.T) {
			var v ListMetricStreamsResponseContent
			require.NoError(t, json.Unmarshal([]byte(`{"metric_streams":[`+string(raw)+`]}`), &v))
			require.Len(t, v.MetricStreams, 1)
			m := v.MetricStreams[0]
			tc.check(t, m.DatadogMetricStream != nil, m.OtlpMetricStream != nil, m.CloudWatchMetricStream != nil)
		})
	}
}
