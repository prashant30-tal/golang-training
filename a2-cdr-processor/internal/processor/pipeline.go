package processor

import (
    "context"
    "encoding/csv"
    "fmt"
    "io"
    "strconv"
    "strings"
    "sync"
)

// Process reads CDRs, distributes them to workers,
// collects results, and writes the output CSV.
func Process(
    ctx context.Context,
    input io.Reader,
    output io.Writer,
    workerCount int,
) (Stats, error) {

    var stats Stats

    if workerCount <= 0 {
        return stats, fmt.Errorf("worker count must be positive")
    }

    // Buffered channel for incoming CDR jobs.
    jobs := make(chan CDR, workerCount*2)

    // Buffered channel for processed results.
    results := make(chan Result, workerCount*2)

    // Producer errors are communicated through this channel.
    producerErr := make(chan error, 1)

    // Signals that the producer has completely stopped.
    producerDone := make(chan struct{})

    // Create CSV writer.
    csvWriter := csv.NewWriter(output)

    writeErr := csvWriter.Write([]string{
        "line",
        "customer_id",
        "caller",
        "receiver",
        "duration_seconds",
        "billed_minutes",
        "charge_paise",
        "status",
        "error",
    })

    // ------------------------------------------------
    // 1. Start Producer
    // ------------------------------------------------

    go func() {
        defer close(jobs)
        defer close(producerDone)
		defer close(producerErr)

        err := produceCDRs(ctx, input, jobs)

        if err != nil {
            producerErr <- err
        }
    }()

    // ------------------------------------------------
    // 2. Start Worker Pool
    // ------------------------------------------------

    var wg sync.WaitGroup

    for i := 1; i <= workerCount; i++ {

        wg.Add(1)

        go func(workerID int) {
            defer wg.Done()

            Worker(ctx, workerID, jobs, results)

        }(i)
    }

    // ------------------------------------------------
    // 3. Close Results After All Workers Finish
    // ------------------------------------------------

    go func() {
        wg.Wait()
        close(results)
    }()

    // ------------------------------------------------
    // 4. Collect Results (Fan-in)
    // ------------------------------------------------

    for result := range results {

        stats.Processed++

        status := "SUCCESS"

        if result.IsSuccessful() {
            stats.Successful++
        } else {
            stats.Failed++
            status = "FAILED"
        }

        if writeErr != nil {
            continue
        }

        writeErr = csvWriter.Write([]string{
            strconv.Itoa(result.Line),
            result.CustomerID,
            result.Caller,
            result.Receiver,
            strconv.Itoa(result.DurationSeconds),
            strconv.Itoa(result.BilledMinutes),
            strconv.FormatInt(result.ChargePaise, 10),
            status,
            result.Error,
        })
    }

    // Ensure the producer has also stopped.
    <-producerDone

    // Flush buffered CSV output.
    csvWriter.Flush()

    if flushErr := csvWriter.Error(); flushErr != nil && writeErr == nil {
        writeErr = flushErr
    }

    // ------------------------------------------------
    // 5. Return Errors
    // ------------------------------------------------

    if err, ok := <-producerErr; ok {
        return stats, err
    }

    if err := ctx.Err(); err != nil {
        return stats, err
    }

    if writeErr != nil {
        return stats, fmt.Errorf("writing output: %w", writeErr)
    }

    return stats, nil
}

// produceCDRs reads CSV records incrementally and
// sends them to the jobs channel.
func produceCDRs(
    ctx context.Context,
    input io.Reader,
    jobs chan<- CDR,
) error {

    reader := csv.NewReader(input)

    // Read CSV header.
    header, err := reader.Read()

    if err != nil {
        return fmt.Errorf("reading CSV header: %w", err)
    }

    expected := []string{
        "customer_id",
        "caller",
        "receiver",
        "duration_seconds",
    }

    if len(header) != len(expected) {
        return fmt.Errorf("invalid CSV header")
    }

    for i := range expected {
        if strings.TrimSpace(header[i]) != expected[i] {
            return fmt.Errorf("invalid CSV header")
        }
    }

    line := 1

    for {

        // Check cancellation before reading another record.
        if err := ctx.Err(); err != nil {
            return err
        }

        row, err := reader.Read()

        if err == io.EOF {
            return nil
        }

        line++

        if err != nil {
            return fmt.Errorf(
                "reading CSV line %d: %w",
                line,
                err,
            )
        }

        if len(row) != 4 {
            return fmt.Errorf(
                "invalid columns at line %d",
                line,
            )
        }

        duration, parseErr := strconv.Atoi(
            strings.TrimSpace(row[3]),
        )

        if parseErr != nil {
            duration = 0
        }

        cdr := CDR{
            Line:            line,
            CustomerID:      strings.TrimSpace(row[0]),
            Caller:          strings.TrimSpace(row[1]),
            Receiver:        strings.TrimSpace(row[2]),
            DurationSeconds: duration,
        }

        // Send job to workers.
        select {

        case jobs <- cdr:

        case <-ctx.Done():
            return ctx.Err()
        }
    }
}

// ReadCDRs is intentionally not used by Process.
// This helper demonstrates that the pipeline streams records
// rather than loading the complete file into memory.
var _ = io.EOF