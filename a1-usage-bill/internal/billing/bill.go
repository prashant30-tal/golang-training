// Package billing prices one mobile bill from a catalog plan and usage.
//
// Money stays in paise inside this package. The command formats rupees when
// it prints. Calculate does not apply the fee, overage, or GST rules yet.
package billing

import "errors"

// Paise is an amount of money in Indian paise.
type Paise int64

// Usage is data and voice consumed in one billing period.
type Usage struct {
	DataMB   int
	VoiceMin int
}

// Bill is the charge breakdown for one period.
// Money fields are paise.
type Bill struct {
	PlanID      string
	Usage       Usage
	Base        Paise
	DataCharge  Paise
	VoiceCharge Paise
	Subtotal    Paise
	GST         Paise
	Total       Paise
}

// errNotImplemented marks the pricing formula as not written yet.
// Calculate is the only caller. The command prints the error text and exits.
var errNotImplemented = errors.New("billing calculation is not implemented")

// Calculate will price usage against a catalog plan.
func Calculate(planID string, usage Usage) (Bill, error) {
	plan, exists := plans[planID]
	if !exists {
		return Bill{}, errors.New("invalid plan ID")
	}

	if usage.DataMB < 0 || usage.VoiceMin < 0 {
		return Bill{}, errors.New("usage cannot be negative")
	}

	if plan.MonthlyFee < 0 ||
		plan.IncludedDataMB < 0 ||
		plan.IncludedVoiceMin < 0 ||
		plan.DataOveragePerMB < 0 ||
		plan.VoiceOveragePerMin < 0 {
		return Bill{}, errors.New("invalid plan configuration")
	}

	var dataCharge Paise
	var voiceCharge Paise

	// Calculate additional data charges.
	if !plan.UnlimitedData && usage.DataMB > plan.IncludedDataMB {
		extraData := usage.DataMB - plan.IncludedDataMB
		dataCharge = Paise(extraData) * plan.DataOveragePerMB
	}

	// Calculate additional voice charges.
	if !plan.UnlimitedVoice && usage.VoiceMin > plan.IncludedVoiceMin {
		extraVoice := usage.VoiceMin - plan.IncludedVoiceMin
		voiceCharge = Paise(extraVoice) * plan.VoiceOveragePerMin
	}

	base := plan.MonthlyFee
	subtotal := base + dataCharge + voiceCharge

	gst := subtotal * 18 / 100
	total := subtotal + gst

	return Bill{
		PlanID:      plan.ID,
		Usage:       usage,
		Base:        base,
		DataCharge:  dataCharge,
		VoiceCharge: voiceCharge,
		Subtotal:    subtotal,
		GST:         gst,
		Total:       total,
	}, nil
}
