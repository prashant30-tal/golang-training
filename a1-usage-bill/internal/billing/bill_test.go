package billing

import (
	"errors"
	"testing"
)

func TestLookup(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		want    Plan
		wantErr error
	}{
		{
			name: "basic",
			id:   "basic",
			want: Plan{
				ID:                 "basic",
				MonthlyFee:         29900,
				IncludedDataMB:     1024,
				IncludedVoiceMin:   100,
				DataOveragePerMB:   10,
				VoiceOveragePerMin: 100,
			},
		},
		{
			name: "standard",
			id:   "standard",
			want: Plan{
				ID:                 "standard",
				MonthlyFee:         59900,
				IncludedDataMB:     10240,
				IncludedVoiceMin:   500,
				DataOveragePerMB:   5,
				VoiceOveragePerMin: 50,
			},
		},
		{
			name: "unlimited",
			id:   "unlimited",
			want: Plan{
				ID:             "unlimited",
				MonthlyFee:     99900,
				UnlimitedData:  true,
				UnlimitedVoice: true,
			},
		},
		{
			name:    "unknown id",
			id:      "premium",
			wantErr: ErrUnknownPlan,
		},
		{
			name:    "empty id",
			id:      "",
			wantErr: ErrUnknownPlan,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := lookup(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("plan = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCalculateNotImplemented(t *testing.T) {
	_, err := Calculate("basic", Usage{})
	if err == nil {
		t.Fatal("Calculate returned a nil error before the pricing rules exist")
	}
}
