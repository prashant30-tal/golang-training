package billing

import "errors"

// Plan is one monthly catalog entry.
// Money fields are paise (1 rupee = 100 paise).
type Plan struct {
	ID                 string
	MonthlyFee         Paise
	IncludedDataMB     int
	IncludedVoiceMin   int
	DataOveragePerMB   Paise
	VoiceOveragePerMin Paise
	UnlimitedData      bool
	UnlimitedVoice     bool
}

// ErrUnknownPlan is returned when a plan id is not in the catalog.
var ErrUnknownPlan = errors.New("unknown plan")

// plans is the fixed catalog approved for this assignment.
// Keys are the ids the command accepts.
var plans = map[string]Plan{
	"basic": {
		ID:                 "basic",
		MonthlyFee:         29900,
		IncludedDataMB:     1024,
		IncludedVoiceMin:   100,
		DataOveragePerMB:   10,
		VoiceOveragePerMin: 100,
	},
	"standard": {
		ID:                 "standard",
		MonthlyFee:         59900,
		IncludedDataMB:     10240,
		IncludedVoiceMin:   500,
		DataOveragePerMB:   5,
		VoiceOveragePerMin: 50,
	},
	"unlimited": {
		ID:             "unlimited",
		MonthlyFee:     99900,
		UnlimitedData:  true,
		UnlimitedVoice: true,
	},
}

// lookup returns the catalog plan for id.
// It is unexported because callers outside this package price a bill
// through Calculate rather than reading the catalog themselves.
func lookup(id string) (Plan, error) {
	plan, ok := plans[id]
	if !ok {
		return Plan{}, ErrUnknownPlan
	}
	return plan, nil
}
