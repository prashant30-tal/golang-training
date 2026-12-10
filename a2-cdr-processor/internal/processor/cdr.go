package processor

import "fmt"

// CDR represents one Call Detail Record.
type CDR struct {
    Line            int
    CustomerID      string
    Caller          string
    Receiver        string
    DurationSeconds int
}

// Result represents the outcome of processing a CDR.
type Result struct {
    Line            int
    CustomerID      string
    Caller          string
    Receiver        string
    DurationSeconds int
    BilledMinutes   int
    ChargePaise     int64
    Error           string
}

// Stats contains processing statistics.
type Stats struct {
    Processed int
    Successful int
    Failed     int
}

// ProcessCDR validates and calculates the charge for one CDR.
func ProcessCDR(cdr CDR) Result {

    result := Result{
        Line:            cdr.Line,
        CustomerID:      cdr.CustomerID,
        Caller:          cdr.Caller,
        Receiver:        cdr.Receiver,
        DurationSeconds: cdr.DurationSeconds,
    }

    if cdr.CustomerID == "" {
        result.Error = "customer ID is required"
        return result
    }

    if cdr.Caller == "" || cdr.Receiver == "" {
        result.Error = "caller and receiver are required"
        return result
    }

    if cdr.DurationSeconds <= 0 {
        result.Error = "duration must be positive"
        return result
    }

    // Round up partial minutes.
    result.BilledMinutes = (cdr.DurationSeconds + 59) / 60

    // ₹1 = 100 paise.
    result.ChargePaise = int64(result.BilledMinutes) * 100

    return result
}

func (r Result) IsSuccessful() bool {
    return r.Error == ""
}

func (r Result) String() string {
    if !r.IsSuccessful() {
        return fmt.Sprintf(
            "CDR line %d failed: %s",
            r.Line,
            r.Error,
        )
    }

    return fmt.Sprintf(
        "Customer %s: %d minutes, charge %d paise",
        r.CustomerID,
        r.BilledMinutes,
        r.ChargePaise,
    )
}