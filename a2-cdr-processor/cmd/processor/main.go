package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"cdr-processor/internal/processor"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	// Read command-line arguments.
	inputPath := flag.String(
		"input",
		"testdata/input.csv",
		"Input CDR CSV file",
	)

	outputPath := flag.String(
		"output",
		"output.csv",
		"Output CSV file",
	)

	workers := flag.Int(
		"workers",
		4,
		"Number of workers",
	)

	timeout := flag.Duration(
		"timeout",
		30*time.Second,
		"Processing timeout",
	)

	flag.Parse()

	if *timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	// Open input file.
	inputFile, err := os.Open(*inputPath)
	if err != nil {
		return fmt.Errorf("opening input file: %w", err)
	}
	defer inputFile.Close()

	// Create output file.
	outputFile, err := os.Create(*outputPath)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer outputFile.Close()

	// Create context with timeout.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		*timeout,
	)
	defer cancel()

	// Start concurrent CDR processing.
	stats, err := processor.Process(
		ctx,
		inputFile,
		outputFile,
		*workers,
	)

	// Display processing statistics.
	fmt.Println("\nProcessing Summary")
	fmt.Println("------------------")
	fmt.Println("Total processed:", stats.Processed)
	fmt.Println("Successful:", stats.Successful)
	fmt.Println("Failed:", stats.Failed)

	if err != nil {
		return fmt.Errorf("processing failed: %w", err)
	}

	fmt.Println("\nProcessing completed successfully.")
	fmt.Println("Output file:", *outputPath)

	return nil
}