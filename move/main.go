package main

import (
	"image/color"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func movey(f func(float64) float64, move float64) func(x float64) float64 {
	return func(x float64) float64 {
		return f(x) + move
	}
}

func movex(f func(float64) float64, move float64) func(x float64) float64 {
	return func(x float64) float64 {
		return f(x - move)
	}
}

func main() {
	p := plot.New()

	p.Title.Text = "Functions"
	p.X.Label.Text = "X"
	p.Y.Label.Text = "Y"
	p.Add(plotter.NewGrid())

	// A quadratic function x^2
	f1 := func(x float64) float64 { return 2*x + 6 }
	quad := plotter.NewFunction(f1)
	quad.Color = color.RGBA{B: 255, A: 255}

	// An exponential function 2^x
	exp := plotter.NewFunction(movey(f1, 2))
	exp.Color = color.RGBA{G: 255, A: 255}

	// The sine function, shifted and scaled
	// to be nicely visible on the plot.
	sin := plotter.NewFunction(movex(f1, 3))
	sin.Color = color.RGBA{R: 255, A: 255}

	// Add the functions and their legend entries.
	p.Add(quad, exp, sin)
	p.Legend.Add("f1", quad)
	p.Legend.Add("movey", exp)
	p.Legend.Add("movex", sin)
	p.Legend.ThumbnailWidth = 0.5 * vg.Inch

	// Set the axis ranges.  Unlike other data sets,
	// functions don't set the axis ranges automatically
	// since functions don't necessarily have a
	// finite range of x and y values.
	p.X.Min = -10
	p.X.Max = 10
	p.Y.Min = -10
	p.Y.Max = 10

	// Save the plot to a PNG file.
	if err := p.Save(20*vg.Centimeter, 20*vg.Centimeter, "functions.png"); err != nil {
		panic(err)
	}
}
