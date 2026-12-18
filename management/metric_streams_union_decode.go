package management

import "encoding/json"

// metricStreamVariants holds the result of decoding a metric stream payload as
// the variant selected by its destination.type discriminator.
type metricStreamVariants struct {
	typ        string
	datadog    *DatadogMetricStream
	otlp       *OtlpMetricStream
	cloudWatch *CloudWatchMetricStream
}

// decodeMetricStreamByDestinationType decodes data as the metric stream variant
// named by destination.type. The boolean is false when the discriminator is
// missing or unknown, so callers can fall back to their default behaviour.
func decodeMetricStreamByDestinationType(data []byte) (metricStreamVariants, bool, error) {
	var probe struct {
		Destination struct {
			Type string `json:"type"`
		} `json:"destination"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return metricStreamVariants{}, false, nil
	}

	var v metricStreamVariants
	switch probe.Destination.Type {
	case string(DatadogDestinationTypeEnumDatadog):
		v.typ, v.datadog = "DatadogMetricStream", new(DatadogMetricStream)
		return v, true, json.Unmarshal(data, v.datadog)
	case string(OtlpDestinationTypeEnumOtlp):
		v.typ, v.otlp = "OtlpMetricStream", new(OtlpMetricStream)
		return v, true, json.Unmarshal(data, v.otlp)
	case string(CloudWatchDestinationTypeEnumCloudwatch):
		v.typ, v.cloudWatch = "CloudWatchMetricStream", new(CloudWatchMetricStream)
		return v, true, json.Unmarshal(data, v.cloudWatch)
	}
	return metricStreamVariants{}, false, nil
}
