package processor

import "context"

// Worker continuously receives jobs and processes them.
func Worker(
    ctx context.Context,
    id int,
    jobs <-chan CDR,
    results chan<- Result,
) {

    for {

        select {

        // Stop if context is cancelled.
        case <-ctx.Done():
            return

        // Receive a job.
        case cdr, ok := <-jobs:

            // Jobs channel has been closed.
            if !ok {
                return
            }

            // Process the CDR.
            result := ProcessCDR(cdr)

            // Send result to results channel.
            select {

            case results <- result:

            // Stop if context is cancelled.
            case <-ctx.Done():
                return
            }
        }
    }
}