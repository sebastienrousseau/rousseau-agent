package reliability

// DecisionCalibration holds Brier score and Expected Calibration Error
// (ECE) for one named decision type (Metadata["decision_type"]).
type DecisionCalibration struct {
	DecisionType string
	Count        int
	Brier        float64
	ECE          float64
}

// DecisionCalibrationByType groups predictability (confidence, outcome)
// pairs by Metadata["decision_type"] and reports Brier and ECE per type.
// Samples without a decision_type metadata label are grouped under "default".
func DecisionCalibrationByType(samples []Sample) map[string]DecisionCalibration {
	grouped := map[string][]pair{}
	for _, s := range samples {
		if s.Dimension != DimPredictability || s.SubMetric != "pair" {
			continue
		}
		dt := s.Metadata["decision_type"]
		if dt == "" {
			dt = "default"
		}
		y := 0.0
		if s.Metadata["outcome"] == "1" {
			y = 1.0
		}
		grouped[dt] = append(grouped[dt], pair{c: clamp01(s.Value), y: y})
	}
	out := make(map[string]DecisionCalibration, len(grouped))
	for dt, pairs := range grouped {
		out[dt] = DecisionCalibration{
			DecisionType: dt,
			Count:        len(pairs),
			Brier:        brier(pairs),
			ECE:          ece(pairs, 10),
		}
	}
	return out
}
