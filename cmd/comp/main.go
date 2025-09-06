package main

import (
	"fmt"
	"math"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

func main() {
	// A = P(1 + r/n)^nt
	//
	// A = montant final
	// P = capital de départ
	// r = taux d'intérêt
	// n = nombre d'applications de l'intérêt par période
	// t = nombre de périodes écoulées
	// C = contribution par periode

	var (
		P    float64 = 2000
		r    float64 = 0.0373
		n    int     = 5
		maxT int     = 1
		C    float64 = 2000
	)
	// t := 12

	p := plot.New()

	p.Title.Text = "compound"
	p.X.Label.Text = "t"
	p.Y.Label.Text = "A"

	ptsStatic := make(plotter.XYs, int(maxT+1))
	ptsContrib := make(plotter.XYs, int(maxT+1))
	for t := range maxT + 1 {
		ft := float64(t)
		ptsStatic[t].X = ft
		ptsStatic[t].Y = compoundWithStaticAmount(P, r, n, ft)
		ptsContrib[t].X = ft
		ptsContrib[t].Y = compoundWithContributions(P, C, r, n, ft)
		fmt.Printf("static: start=%f, num of period=%d, compounded times=%d, amount=%f, gain=%f\n", P, t, n, ptsStatic[t].Y, ptsStatic[t].Y-P)
		fmt.Printf("contrib: start=%f, contrib=%f, total contrib=%f, num of period=%d, compounded times=%d, amount=%f, gain=%f\n", P, C, C*float64(n*t), t, n, ptsContrib[t].Y, ptsContrib[t].Y-P-(C*float64(n*t)))
	}
	err := plotutil.AddLinePoints(p, ptsStatic, ptsContrib)
	if err != nil {
		panic(err)
	}

	// Save the plot to a PNG file.
	if err := p.Save(4*vg.Inch, 4*vg.Inch, "points.png"); err != nil {
		panic(err)
	}
}

func compoundWithStaticAmount(P, r float64, n int, t float64) float64 {
	nf := float64(n)
	return P * math.Pow((1+(r/nf)), nf*t)
}

func compoundWithContributions(P, C, r float64, n int, t float64) float64 {
	nf := float64(n)
	// compound growth of regular contributions
	contributionsGrowth := C * (math.Pow(1+(r/nf), nf*t) - 1) / (r / nf)

	return compoundWithStaticAmount(P, r, n, t) + contributionsGrowth
}
