package reliability

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecisionCalibrationByType_ComputesBrierAndECEPerType(t *testing.T) {
	samples := []Sample{
		{Dimension: DimPredictability, SubMetric: "pair", Value: 1.0, Metadata: map[string]string{"decision_type": "yesno", "outcome": "1"}},
		{Dimension: DimPredictability, SubMetric: "pair", Value: 0.0, Metadata: map[string]string{"decision_type": "yesno", "outcome": "0"}},
		{Dimension: DimPredictability, SubMetric: "pair", Value: 1.0, Metadata: map[string]string{"decision_type": "score", "outcome": "0"}},
		{Dimension: DimPredictability, SubMetric: "pair", Value: 0.5, Metadata: map[string]string{"outcome": "1"}},
		{Dimension: DimSafety, SubMetric: "violation", Value: 1.0},
	}

	got := DecisionCalibrationByType(samples)
	require.Len(t, got, 3)

	assert.Equal(t, 2, got["yesno"].Count)
	assert.InDelta(t, 1.0, got["yesno"].Brier, 1e-9)
	assert.InDelta(t, 0.0, got["yesno"].ECE, 1e-9)

	assert.Equal(t, 1, got["score"].Count)
	assert.InDelta(t, 0.0, got["score"].Brier, 1e-9)
	assert.InDelta(t, 1.0, got["score"].ECE, 1e-9)

	assert.Equal(t, 1, got["default"].Count)
	assert.InDelta(t, 0.75, got["default"].Brier, 1e-9)
}

func TestAggregator_DecisionCalibration_WindowFilteringAndNil(t *testing.T) {
	var nilAgg *Aggregator
	assert.Nil(t, nilAgg.DecisionCalibration(time.Hour))

	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	agg := NewAggregator(0)
	agg.now = func() time.Time { return now }

	agg.Record(Sample{
		At:        now.Add(-2 * time.Hour),
		Dimension: DimPredictability,
		SubMetric: "pair",
		Value:     0.2,
		Metadata:  map[string]string{"decision_type": "old", "outcome": "1"},
	})
	agg.Record(Sample{
		At:        now.Add(-10 * time.Minute),
		Dimension: DimPredictability,
		SubMetric: "pair",
		Value:     0.9,
		Metadata:  map[string]string{"decision_type": "choice", "outcome": "1"},
	})

	recent := agg.DecisionCalibration(time.Hour)
	require.Contains(t, recent, "choice")
	assert.NotContains(t, recent, "old")

	all := agg.DecisionCalibration(0)
	require.Contains(t, all, "choice")
	require.Contains(t, all, "old")
}
