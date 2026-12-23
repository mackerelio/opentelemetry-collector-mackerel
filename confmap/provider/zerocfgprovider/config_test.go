package zerocfgprovider

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestConfigGenerator_Generate(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
		g := newConfigGenerator()
		rawCfg, err := g.Generate()
		require.NoError(t, err)
		gotYAMLCfg, err := yaml.Marshal(rawCfg)
		require.NoError(t, err)
		wantYAMLCfg, err := os.ReadFile("./testdata/00_default_config.yaml")
		require.NoError(t, err)
		assert.YAMLEq(t, string(wantYAMLCfg), string(gotYAMLCfg))
	})

	t.Run("with OTELCOL_MACKEREL_HOST env", func(t *testing.T) {
		t.Setenv("OTELCOL_MACKEREL_HOST", "otel-collector.test")
		g := newConfigGenerator()
		rawCfg, err := g.Generate()
		require.NoError(t, err)
		gotYAMLCfg, err := yaml.Marshal(rawCfg)
		require.NoError(t, err)
		wantYAMLCfg, err := os.ReadFile("./testdata/01_with_otelcol_host_config.yaml")
		require.NoError(t, err)
		assert.YAMLEq(t, string(wantYAMLCfg), string(gotYAMLCfg))
	})

	t.Run("with numeric OTELCOL_MACKEREL_SAMPLING_PERCENTAGE env", func(t *testing.T) {
		t.Setenv("OTELCOL_MACKEREL_SAMPLING_PERCENTAGE", "12.33")
		g := newConfigGenerator()
		rawCfg, err := g.Generate()
		require.NoError(t, err)
		gotYAMLCfg, err := yaml.Marshal(rawCfg)
		require.NoError(t, err)
		wantYAMLCfg, err := os.ReadFile("./testdata/02_with_otelcol_sampling_config.yaml")
		require.NoError(t, err)
		assert.YAMLEq(t, string(wantYAMLCfg), string(gotYAMLCfg))
	})

	t.Run("with non-numeric OTELCOL_MACKEREL_SAMPLING_PERCENTAGE env", func(t *testing.T) {
		t.Setenv("OTELCOL_MACKEREL_SAMPLING_PERCENTAGE", "hello")
		g := newConfigGenerator()
		_, err := g.Generate()
		require.Error(t, err)
	})

	t.Run("with OTELCOL_MACKEREL_SPAN_METRICS=true env", func(t *testing.T) {
		t.Setenv("OTELCOL_MACKEREL_SPAN_METRICS", "true")
		g := newConfigGenerator()
		rawCfg, err := g.Generate()
		require.NoError(t, err)
		gotYAMLCfg, err := yaml.Marshal(rawCfg)
		require.NoError(t, err)
		wantYAMLCfg, err := os.ReadFile("./testdata/03_with_otelcol_span_metrics_config.yaml")
		require.NoError(t, err)
		assert.YAMLEq(t, string(wantYAMLCfg), string(gotYAMLCfg))
	})

	t.Run("with OTELCOL_MACKEREL_SPAN_METRICS=true and OTELCOL_MACKEREL_SAMPLING_PERCENTAGE env", func(t *testing.T) {
		t.Setenv("OTELCOL_MACKEREL_SPAN_METRICS", "true")
		t.Setenv("OTELCOL_MACKEREL_SAMPLING_PERCENTAGE", "12.33")
		g := newConfigGenerator()
		rawCfg, err := g.Generate()
		require.NoError(t, err)
		gotYAMLCfg, err := yaml.Marshal(rawCfg)
		require.NoError(t, err)
		wantYAMLCfg, err := os.ReadFile("./testdata/04_with_otelcol_span_metrics_and_sampling_config.yaml")
		require.NoError(t, err)
		assert.YAMLEq(t, string(wantYAMLCfg), string(gotYAMLCfg))
	})
}
