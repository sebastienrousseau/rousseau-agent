package agent

import (
	"context"
	"time"

	"github.com/sebastienrousseau/rousseau-agent/internal/reliability"
)

// DecideWithRecorder runs [Decide] and, when rec is non-nil and outcome
// is provided, logs a Predictability decision calibration sample keyed
// by req.Kind so [reliability.DecisionCalibrationByType] reports Brier
// and ECE per decision type.
func DecideWithRecorder(ctx context.Context, provider Provider, req DecisionRequest, rec reliability.Recorder, outcome *bool) (DecisionResult, error) {
	res, err := Decide(ctx, provider, req)
	if err != nil {
		return DecisionResult{}, err
	}
	if outcome != nil {
		RecordDecisionOutcome(rec, req.Kind, res, *outcome)
	}
	return res, nil
}

// RecordDecisionOutcome logs a completed [DecisionResult] paired with
// its ground-truth correctness into rec under DimPredictability.
func RecordDecisionOutcome(rec reliability.Recorder, kind DecisionKind, res DecisionResult, correct bool) {
	if rec == nil {
		return
	}
	outStr := "0"
	if correct {
		outStr = "1"
	}
	rec.Record(reliability.Sample{
		At:        time.Now().UTC(),
		Dimension: reliability.DimPredictability,
		SubMetric: "pair",
		Value:     res.Confidence,
		Metadata: map[string]string{
			"decision_type": string(kind),
			"answer":        res.Answer,
			"outcome":       outStr,
		},
	})
}
