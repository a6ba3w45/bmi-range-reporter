package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestCalculateBMICategories(t *testing.T) {
	tests := []struct {
		name    string
		kg      float64
		cm      float64
		wantBMI float64
		wantCat string
	}{
		{name: "underweight", kg: 45, cm: 170, wantBMI: 15.6, wantCat: "underweight"},
		{name: "normal", kg: 70, cm: 175, wantBMI: 22.9, wantCat: "normal weight"},
		{name: "overweight", kg: 85, cm: 175, wantBMI: 27.8, wantCat: "overweight"},
		{name: "obese", kg: 110, cm: 175, wantBMI: 35.9, wantCat: "obese"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBMI, err := CalculateBMI(tt.kg, tt.cm)
			if err != nil {
				t.Fatalf("CalculateBMI() error = %v", err)
			}
			if gotBMI != tt.wantBMI {
				t.Fatalf("BMI = %v, want %v", gotBMI, tt.wantBMI)
			}
			if gotCat := Category(gotBMI); gotCat != tt.wantCat {
				t.Fatalf("Category() = %q, want %q", gotCat, tt.wantCat)
			}
		})
	}
}

func TestConversions(t *testing.T) {
	if got := PoundsToKilograms(154); math.Abs(got-69.85322498) > 0.0001 {
		t.Fatalf("PoundsToKilograms(154) = %v", got)
	}
	if got := InchesToCentimeters(69); math.Abs(got-175.26) > 0.0001 {
		t.Fatalf("InchesToCentimeters(69) = %v", got)
	}
}

func TestCalculateBMIValidation(t *testing.T) {
	tests := []struct {
		name string
		kg   float64
		cm   float64
		err  error
	}{
		{name: "low weight", kg: 0, cm: 175, err: ErrWeightRange},
		{name: "high weight", kg: 1001, cm: 175, err: ErrWeightRange},
		{name: "low height", kg: 70, cm: 29, err: ErrHeightRange},
		{name: "high height", kg: 70, cm: 301, err: ErrHeightRange},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CalculateBMI(tt.kg, tt.cm)
			if !errors.Is(err, tt.err) {
				t.Fatalf("CalculateBMI() error = %v, want %v", err, tt.err)
			}
		})
	}
}

func TestRunJSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--kg", "70", "--cm", "175", "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
	}

	var result Result
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if result.Category != "normal weight" {
		t.Fatalf("category = %q", result.Category)
	}
	if result.BMI != 22.9 {
		t.Fatalf("bmi = %v", result.BMI)
	}
}

func TestRunRejectsMixedUnits(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--kg", "70", "--cm", "175", "--lb", "154"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run() code = %d", code)
	}
	if !strings.Contains(stderr.String(), "not both") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
