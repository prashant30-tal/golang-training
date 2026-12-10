package processor

import (
    "encoding/csv"
    "fmt"
    "io"
    "strconv"
    "strings"
)

// ReadCDRs reads CDR records from a CSV reader.
func ReadCDRs(r io.Reader) ([]CDR, error) {

    reader := csv.NewReader(r)

    // Read header.
    header, err := reader.Read()
    if err != nil {
        return nil, fmt.Errorf("reading CSV header: %w", err)
    }

    expected := []string{
        "customer_id",
        "caller",
        "receiver",
        "duration_seconds",
    }

    if len(header) != len(expected) {
        return nil, fmt.Errorf("invalid CSV header")
    }

    for i := range expected {
        if strings.TrimSpace(header[i]) != expected[i] {
            return nil, fmt.Errorf("invalid CSV header")
        }
    }

    var records []CDR

    line := 1

    for {
        row, err := reader.Read()

        if err == io.EOF {
            break
        }

        line++

        if err != nil {
            return nil, fmt.Errorf(
                "reading CSV line %d: %w",
                line,
                err,
            )
        }

        if len(row) != 4 {
            return nil, fmt.Errorf(
                "invalid number of columns at line %d",
                line,
            )
        }

        duration, parseErr := strconv.Atoi(
            strings.TrimSpace(row[3]),
        )

        // Invalid duration is represented as zero.
        // The worker will mark this record as failed.
        if parseErr != nil {
            duration = 0
        }

        records = append(records, CDR{
            Line:            line,
            CustomerID:      strings.TrimSpace(row[0]),
            Caller:          strings.TrimSpace(row[1]),
            Receiver:        strings.TrimSpace(row[2]),
            DurationSeconds: duration,
        })
    }

    return records, nil
}