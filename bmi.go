package main

import "errors"

const poundsPerKilogram = 2.2046226218
const inchesPerCentimeter = 0.3937007874

type Input struct {
	Weight float64
	Height float64
}

type Result struct {
	Value float64
	Label string
}

func NewInput(kg, cm, lb, in float64) (Input, error) {
	metric := kg >= 0 || cm >= 0
	imperial := lb >= 0 || in >= 0

	switch {
	case metric && imperial:
		return Input{}, errors.New("use either metric (--kg, --cm) or imperial (--lb, --in) flags")
	case !metric && !imperial:
		return Input{}, errors.New("provide --kg and --cm or --lb and --in")
	case metric:
		if kg <= 0 || cm <= 0 {
			return Input{}, errors.New("metric input requires positive --kg and --cm")
		}
		return Input{Weight: kg, Height: cm / 100}, nil
	default:
		if lb <= 0 || in <= 0 {
			return Input{}, errors.New("imperial input requires positive --lb and --in")
		}
		heightCM := in / inchesPerCentimeter
		return Input{Weight: lb / poundsPerKilogram, Height: heightCM / 100}, nil
	}
}

func Compute(input Input) Result {
	bmi := input.Weight / (input.Height * input.Height)
	return Result{Value: bmi, Label: categoryFor(bmi)}
}

func categoryFor(bmi float64) string {
	switch {
	case bmi < 18.5:
		return "underweight"
	case bmi < 25:
		return "normal"
	case bmi < 30:
		return "overweight"
	default:
		return "obese"
	}
}
