package main

import (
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
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: bmi --kg 70 --cm 175")
		fmt.Fprintln(stderr, "   or: bmi --lb 154 --in 69")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected arguments:", fs.Args())
		return 2
	}

	input, err := NewInput(*kg, *cm, *lb, *in)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	result := Compute(input)
	fmt.Fprintf(stdout, "BMI %.2f (%s)\n", result.Value, result.Label)
	return 0
}
