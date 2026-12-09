package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"learn-go/a1-usage-bill/internal/billing"
)

func main() {
	os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
}

// Run parses arguments, asks billing to price one period, and writes the result.
// It returns 0 on success, 1 when billing returns an error, and 2 when the
// flags themselves are invalid.
func Run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("billcalc", flag.ContinueOnError)
	fs.SetOutput(stderr)

	plan := fs.String("plan", "", "plan id: basic, standard, or unlimited")
	dataMB := fs.Int("data-mb", 0, "data used, in MB")
	voiceMin := fs.Int("voice-min", 0, "voice used, in minutes")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	bill, err := billing.Calculate(*plan, billing.Usage{
		DataMB:   *dataMB,
		VoiceMin: *voiceMin,
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	fmt.Fprintf(stdout, "Plan: %s\n", bill.PlanID)
	fmt.Fprintf(stdout, "Data: %d MB\n", bill.Usage.DataMB)
	fmt.Fprintf(stdout, "Voice: %d min\n", bill.Usage.VoiceMin)
	fmt.Fprintf(stdout, "Base: %s\n", formatRupees(bill.Base))
	fmt.Fprintf(stdout, "Data overage: %s\n", formatRupees(bill.DataCharge))
	fmt.Fprintf(stdout, "Voice overage: %s\n", formatRupees(bill.VoiceCharge))
	fmt.Fprintf(stdout, "Subtotal: %s\n", formatRupees(bill.Subtotal))
	fmt.Fprintf(stdout, "GST: %s\n", formatRupees(bill.GST))
	fmt.Fprintf(stdout, "Total: %s\n", formatRupees(bill.Total))
	return 0
}

// formatRupees prints paise as rupees with two decimal places.
func formatRupees(amount billing.Paise) string {
	rupees := int64(amount) / 100
	paise := int64(amount) % 100
	return fmt.Sprintf("₹%d.%02d", rupees, paise)
}
