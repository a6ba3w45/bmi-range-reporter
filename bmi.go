package main

import (
	"errors"
	"math"
)

const (
	poundToKilogram  = 0.45359237
	inchToCentimeter = 2.54
)

var (
	ErrWeightRange = errors.New("weight must be between 1 and 1000 kg")
	ErrHeightRange = errors.New("height must be between 30 and 300 cm")
)

type Result struct {
	BMI         float64 `json:"bmi"`
	Category    string  `json:"category"`
	Kilograms   float64 `json:"kg"`
	Centimeters float64 `json:"cm"`
}

func PoundsToKilograms(pounds float64) float64 {
	return pounds * poundToKilogram
}

func InchesToCentimeters(inches float64) float64 {
	return inches * inchToCentimeter
}

func CalculateBMI(kilograms, centimeters float64) (float64, error) {
	if kilograms < 1 || kilograms > 1000 {
		return 0, ErrWeightRange
	}
	if centimeters < 30 || centimeters > 300 {
		return 0, ErrHeightRange
	}

	meters := centimeters / 100
	bmi := kilograms / (meters * meters)
	return math.Round(bmi*10) / 10, nil
}

func Category(bmi float64) string {
	switch {
	case bmi < 18.5:
		return "underweight"
	case bmi < 25:
		return "normal weight"
	case bmi < 30:
		return "overweight"
	default:
		return "obese"
	}
}

func NewResult(kilograms, centimeters float64) (Result, error) {
	bmi, err := CalculateBMI(kilograms, centimeters)
	if err != nil {
		return Result{}, err
	}
	return Result{
		BMI:         bmi,
		Category:    Category(bmi),
		Kilograms:   kilograms,
		Centimeters: centimeters,
	}, nil
}
