package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("bmi", flag.ContinueOnError)
	fs.SetOutput(stderr)

	kg := fs.Float64("kg", -1, "weight in kilograms")
	cm := fs.Float64("cm", -1, "height in centimeters")
	lb := fs.Float64("lb", -1, "weight in pounds")
	in := fs.Float64("in", -1, "height in inches")
	asJSON := fs.Bool("json", false, "print a JSON result")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	kilograms, centimeters, err := resolveMeasurements(*kg, *cm, *lb, *in)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}

	result, err := NewResult(kilograms, centimeters)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}

	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(result); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		return 0
	}

	fmt.Fprintf(stdout, "BMI %.1f: %s\n", result.BMI, result.Category)
	return 0
}

func resolveMeasurements(kg, cm, lb, in float64) (float64, float64, error) {
	metricSet := kg >= 0 || cm >= 0
	imperialSet := lb >= 0 || in >= 0

	switch {
	case metricSet && imperialSet:
		return 0, 0, errors.New("use metric or imperial flags, not both")
	case metricSet:
		if kg < 0 || cm < 0 {
			return 0, 0, errors.New("metric input needs both --kg and --cm")
		}
		return kg, cm, nil
	case imperialSet:
		if lb < 0 || in < 0 {
			return 0, 0, errors.New("imperial input needs both --lb and --in")
		}
		return PoundsToKilograms(lb), InchesToCentimeters(in), nil
	default:
		return 0, 0, errors.New("provide --kg and --cm, or --lb and --in")
	}
}
