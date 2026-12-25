package reliability

import (
	"testing"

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
