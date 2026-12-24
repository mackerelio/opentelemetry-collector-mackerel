package zerocfgprovider

import (
	"net"
	"slices"

	"github.com/caarlos0/env/v11"
)

type configGenerator struct {
	*cfgEnvs
	receivers                   map[string]any
	processors                  map[string]any
	connectors                  map[string]any
	exporters                   map[string]any
	additionalPipelines         map[string]any
	metricsPipelineReceiverIDs  []string
	metricsPipelineProcessorIDs *processorIDs
	tracesPipelineReceiverIDs   []string
	tracesPipelineProcessorIDs  *processorIDs
	logsPipelineReceiverIDs     []string
	logsPipelineProcessorIDs    *processorIDs
}

type cfgEnvs struct {
	Host               string   `env:"OTELCOL_MACKEREL_HOST" envDefault:"localhost"`
	SamplingPercentage *float64 `env:"OTELCOL_MACKEREL_SAMPLING_PERCENTAGE"`
	EnableSpanMetrics  bool     `env:"OTELCOL_MACKEREL_SPAN_METRICS" envDefault:"false"`
}

func newConfigGenerator() *configGenerator {
	return &configGenerator{
		cfgEnvs:                     nil,
		receivers:                   map[string]any{},
		processors:                  map[string]any{},
		connectors:                  map[string]any{},
		exporters:                   map[string]any{},
		additionalPipelines:         map[string]any{},
		metricsPipelineReceiverIDs:  []string{},
		metricsPipelineProcessorIDs: &processorIDs{},
		tracesPipelineReceiverIDs:   []string{},
		tracesPipelineProcessorIDs:  &processorIDs{},
		logsPipelineReceiverIDs:     []string{},
		logsPipelineProcessorIDs:    &processorIDs{},
	}
}

func (g *configGenerator) Generate() (map[string]any, error) {
	envs, err := env.ParseAs[cfgEnvs]()
	if err != nil {
		return nil, err
	}
	g.cfgEnvs = &envs

	g.exporters["mackerel_otlp"] = nil

	g.addOTLPReceiver()
	g.addResourceDetectionProcessor()
	if g.SamplingPercentage != nil {
		g.addProbabilisticSamplingProcessor()
	}
	if g.EnableSpanMetrics {
		g.addSpanMetricsConnector()
	}

	pipelines := map[string]any{
		"metrics": map[string]any{
			"receivers":  g.metricsPipelineReceiverIDs,
			"processors": g.metricsPipelineProcessorIDs.GeneratePipeline(),
			"exporters":  []string{"mackerel_otlp"},
		},
		"traces": map[string]any{
			"receivers":  g.tracesPipelineReceiverIDs,
			"processors": g.tracesPipelineProcessorIDs.GeneratePipeline(),
			"exporters":  []string{"mackerel_otlp"},
		},
		"logs": map[string]any{
			"receivers":  g.logsPipelineReceiverIDs,
			"processors": g.logsPipelineProcessorIDs.GeneratePipeline(),
			"exporters":  []string{"mackerel_otlp"},
		},
	}
	for k, v := range g.additionalPipelines {
		pipelines[k] = v
	}

	cfg := map[string]any{
		"receivers":  g.receivers,
		"processors": g.processors,
		"exporters":  g.exporters,
		"service": map[string]any{
			"pipelines": pipelines,
		},
	}
	if len(g.connectors) > 0 {
		cfg["connectors"] = g.connectors
	}
	return cfg, nil
}

func (g *configGenerator) addOTLPReceiver() {
	const id = "otlp"
	g.receivers[id] = map[string]any{
		"protocols": map[string]any{
			"grpc": map[string]any{
				"endpoint": net.JoinHostPort(g.Host, "4317"),
			},
			"http": map[string]any{
				"endpoint": net.JoinHostPort(g.Host, "4318"),
			},
		},
	}
	g.metricsPipelineReceiverIDs = append(g.metricsPipelineReceiverIDs, id)
	g.tracesPipelineReceiverIDs = append(g.tracesPipelineReceiverIDs, id)
	g.logsPipelineReceiverIDs = append(g.logsPipelineReceiverIDs, id)
}

func (g *configGenerator) addResourceDetectionProcessor() {
	const id = "resource_detection"
	g.processors[id] = map[string]any{
		// TODO: adapt settings for specific environments such as cloud and container environments
		"detectors": []string{"env", "system"},
		"system": map[string]any{
			"hostname_sources": []string{"os"},
		},
	}
	g.metricsPipelineProcessorIDs.sendingSourceProcessorIDs = append(g.metricsPipelineProcessorIDs.sendingSourceProcessorIDs, id)
	g.tracesPipelineProcessorIDs.sendingSourceProcessorIDs = append(g.tracesPipelineProcessorIDs.sendingSourceProcessorIDs, id)
	g.logsPipelineProcessorIDs.sendingSourceProcessorIDs = append(g.logsPipelineProcessorIDs.sendingSourceProcessorIDs, id)
}

func (g *configGenerator) addProbabilisticSamplingProcessor() {
	const id = "probabilistic_sampler"
	g.processors[id] = map[string]any{
		"sampling_percentage": g.SamplingPercentage,
	}
	g.tracesPipelineProcessorIDs.samplingProcessorIDs = append(g.tracesPipelineProcessorIDs.samplingProcessorIDs, id)
}

func (g *configGenerator) addSpanMetricsConnector() {
	g.connectors["span_metrics"] = map[string]any{
		"aggregation_temporality":       "AGGREGATION_TEMPORALITY_DELTA",
		"aggregation_cardinality_limit": 80,
		"histogram": map[string]any{
			"exponential": map[string]any{
				"max_size": 160,
			},
		},
		"dimensions": []map[string]any{
			{"name": "http.route"},
			{"name": "http.request.method"},
		},
		"exclude_dimensions": []string{
			"collector.instance.id",
			"span.name",
			"span.kind",
		},
	}

	g.processors["filter/span_metrics"] = map[string]any{
		"error_mode": "ignore",
		"traces": map[string]any{
			"span": []string{"kind != SPAN_KIND_SERVER"},
		},
	}

	g.additionalPipelines["traces/span_metrics"] = map[string]any{
		"receivers":  []string{"otlp"},
		"processors": []string{"filter/span_metrics"},
		"exporters":  []string{"span_metrics"},
	}

	g.additionalPipelines["metrics/span_metrics"] = map[string]any{
		"receivers":  []string{"span_metrics"},
		"processors": g.metricsPipelineProcessorIDs.GeneratePipeline(),
		"exporters":  []string{"mackerel_otlp"},
	}
}

type processorIDs struct {
	memoryLimiterProcessorIDs []string
	samplingProcessorIDs      []string
	sendingSourceProcessorIDs []string
	otherProcessorIDs         []string
}

func (p *processorIDs) GeneratePipeline() []string {
	// best practices are provided for the execution order of processors
	// cf.) https://github.com/open-telemetry/opentelemetry-collector/tree/main/processor#recommended-processors
	return slices.Concat(
		p.memoryLimiterProcessorIDs,
		p.samplingProcessorIDs,
		p.sendingSourceProcessorIDs,
		p.otherProcessorIDs,
	)
}
