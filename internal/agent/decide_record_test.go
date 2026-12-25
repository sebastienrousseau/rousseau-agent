package agent

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sebastienrousseau/rousseau-agent/internal/reliability"
)

func TestDecideWithRecorder_RecordsPerTypeCalibration(t *testing.T) {
	prov := &capturingStructured{
		out: []byte(`{"answer":"yes","confidence":0.9,"reason":"clear match"}`),
	}
	agg := reliability.NewAggregator(0)
	ok := true
	res, err := DecideWithRecorder(context.Background(), prov, DecisionRequest{
		Kind:     DecisionYesNo,
		Question: "Approve read-only query?",
	}, agg, &ok)
	require.NoError(t, err)
	assert.Equal(t, "yes", res.Answer)

	cal := agg.DecisionCalibration(time.Hour)
	require.Contains(t, cal, "yesno")
	assert.Equal(t, 1, cal["yesno"].Count)
	assert.InDelta(t, 0.99, cal["yesno"].Brier, 1e-9)
	assert.InDelta(t, 0.10, cal["yesno"].ECE, 1e-9)

	// Nil recorder and nil outcome are safe no-ops.
	RecordDecisionOutcome(nil, DecisionYesNo, res, false)
	_, err = DecideWithRecorder(context.Background(), prov, DecisionRequest{
		Kind:     DecisionYesNo,
		Question: "Still ok?",
	}, agg, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, agg.DecisionCalibration(time.Hour)["yesno"].Count)
}
