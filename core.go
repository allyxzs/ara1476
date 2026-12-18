// ARA 1476 — Milky Way Mapper.
//
// Maps points given in galactic coordinates (longitude l, latitude b,
// heliocentric distance in kpc) onto a simplified top-down model of the
// Milky Way: galactocentric radius, height above the plane, approximate
// rotation speed, orbital period and the nearest spiral structure.
//
// Honest limits: this is a simplified radial model, not an astrometric map.
// The arm assignment uses galactocentric radius bands only (it ignores
// azimuth), the rotation curve is a smooth flat-curve approximation and
// distances are taken as given — no parallax or extinction correction.
package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

const (
	// R0Kpc is the Sun's distance from the Galactic centre, in kpc.
	R0Kpc = 8.2
	// VFlatKmS is the flat part of the adopted rotation curve, in km/s.
	VFlatKmS = 220.0
	// KpcKm is one kiloparsec in kilometres.
	KpcKm = 3.085677581e16
	// SecondsPerMyr is one million Julian years in seconds.
	SecondsPerMyr = 365.25 * 86400 * 1e6
)

// Point is an input position in galactic coordinates.
type Point struct {
	Name    string  `json:"name"`
	LDeg    float64 `json:"l_deg"`
	BDeg    float64 `json:"b_deg"`
	DistKpc float64 `json:"dist_kpc"`
}

// Result is a mapped point in the simplified galactic model.
type Result struct {
	Name      string  `json:"name"`
	LDeg      float64 `json:"l_deg"`
	BDeg      float64 `json:"b_deg"`
	DistKpc   float64 `json:"dist_kpc"`
	RKpc      float64 `json:"r_kpc"`      // galactocentric radius
	ZKpc      float64 `json:"z_kpc"`      // height above the galactic plane
	XKpc      float64 `json:"x_kpc"`      // top-down map coords, centre at origin
	YKpc      float64 `json:"y_kpc"`      // Sun at (0, -R0)
	VRotKmS   float64 `json:"v_rot_km_s"` // approximate rotation speed
	PeriodMyr float64 `json:"period_myr"` // approximate orbital period (0 at centre)
	Arm       string  `json:"arm"`        // nearest structure (radial model)
	ArmKey    string  `json:"arm_key"`    // stable key for i18n
	InsideBar bool    `json:"inside_bar"` // R within the central bar region
}

// Summary aggregates a set of mapped points.
type Summary struct {
	Count        int            `json:"count"`
	MinRKpc      float64        `json:"min_r_kpc"`
	MaxRKpc      float64        `json:"max_r_kpc"`
	MeanRKpc     float64        `json:"mean_r_kpc"`
	SunPeriodMyr float64        `json:"sun_period_myr"`
	ArmCounts    map[string]int `json:"arm_counts"`
}

// MapResult is the full answer for a set of points.
type MapResult struct {
	Results []Result `json:"results"`
	Summary Summary  `json:"summary"`
	R0Kpc   float64  `json:"r0_kpc"`
	VFlat   float64  `json:"v_flat_km_s"`
}

// armBand is one radial band of the simplified structure model.
type armBand struct {
	maxR float64
	key  string
	name string
}

// armBands, ordered by radius. Declared simplification: real arms are
// azimuthal spirals; this model only asks "which structure lives at
// roughly this galactocentric radius?".
var armBands = []armBand{
	{2.5, "bar", "Central bar"},
	{4.5, "norma", "Norma arm"},
	{6.5, "scutum", "Scutum–Centaurus arm"},
	{7.8, "sagittarius", "Sagittarius arm"},
	{9.0, "orion", "Orion spur (local)"},
	{11.5, "perseus", "Perseus arm"},
	{math.Inf(1), "outer", "Outer arm / fringe"},
}

// ArmForRadius returns the structure key and English name for radius R.
func ArmForRadius(r float64) (key, name string) {
	for _, b := range armBands {
		if r < b.maxR {
			return b.key, b.name
		}
	}
	last := armBands[len(armBands)-1]
	return last.key, last.name
}

// RotationSpeed is the adopted smooth rotation curve: a flat 220 km/s
// disc with an inner rise, v(R) = Vflat * tanh(R / 3 kpc).
func RotationSpeed(rKpc float64) float64 {
	if rKpc <= 0 {
		return 0
	}
	return VFlatKmS * math.Tanh(rKpc/3.0)
}

// OrbitalPeriodMyr returns 2πR/v in million years (0 at the centre).
func OrbitalPeriodMyr(rKpc float64) float64 {
	v := RotationSpeed(rKpc)
	if rKpc <= 0 || v <= 0 {
		return 0
	}
	return 2 * math.Pi * rKpc * KpcKm / v / SecondsPerMyr
}

// NormalizeLongitude folds l into [0, 360).
func NormalizeLongitude(l float64) float64 {
	l = math.Mod(l, 360)
	if l < 0 {
		l += 360
	}
	return l
}

// MapPoint maps one galactic-coordinate point into the model.
//
// With d the heliocentric distance and b the latitude, the in-plane
// distance is d·cos(b) and the height is z = d·sin(b). The galactocentric
// radius follows from the law of cosines with R0 = 8.2 kpc:
//
//	R² = R0² + (d·cos b)² − 2·R0·(d·cos b)·cos(l)
func MapPoint(p Point) (Result, error) {
	if p.Name == "" {
		return Result{}, errors.New("point name must not be empty")
	}
	if math.IsNaN(p.LDeg) || math.IsNaN(p.BDeg) || math.IsNaN(p.DistKpc) {
		return Result{}, fmt.Errorf("point %q: coordinates must be numbers", p.Name)
	}
	if p.BDeg < -90 || p.BDeg > 90 {
		return Result{}, fmt.Errorf("point %q: latitude b must be within [-90, 90] degrees", p.Name)
	}
	if p.DistKpc < 0 || p.DistKpc > 50 {
		return Result{}, fmt.Errorf("point %q: distance must be within [0, 50] kpc", p.Name)
	}
	l := NormalizeLongitude(p.LDeg)
	lRad := l * math.Pi / 180
	bRad := p.BDeg * math.Pi / 180
	dPlane := p.DistKpc * math.Cos(bRad)
	z := p.DistKpc * math.Sin(bRad)
	r2 := R0Kpc*R0Kpc + dPlane*dPlane - 2*R0Kpc*dPlane*math.Cos(lRad)
	if r2 < 0 {
		r2 = 0 // floating-point guard near the centre
	}
	r := math.Sqrt(r2)
	key, arm := ArmForRadius(r)
	return Result{
		Name:      p.Name,
		LDeg:      round(l, 3),
		BDeg:      p.BDeg,
		DistKpc:   p.DistKpc,
		RKpc:      round(r, 3),
		ZKpc:      round(z, 3),
		XKpc:      round(dPlane*math.Sin(lRad), 3),
		YKpc:      round(-R0Kpc+dPlane*math.Cos(lRad), 3),
		VRotKmS:   round(RotationSpeed(r), 1),
		PeriodMyr: round(OrbitalPeriodMyr(r), 1),
		Arm:       arm,
		ArmKey:    key,
		InsideBar: r < 2.5,
	}, nil
}

// MapPoints maps a set of points, preserving input order.
func MapPoints(points []Point) (MapResult, error) {
	if len(points) == 0 {
		return MapResult{}, errors.New("at least one point is required")
	}
	if len(points) > 500 {
		return MapResult{}, errors.New("at most 500 points per request")
	}
	out := MapResult{R0Kpc: R0Kpc, VFlat: VFlatKmS}
	out.Summary.ArmCounts = map[string]int{}
	out.Summary.MinRKpc = math.Inf(1)
	sum := 0.0
	for _, p := range points {
		res, err := MapPoint(p)
		if err != nil {
			return MapResult{}, err
		}
		out.Results = append(out.Results, res)
		sum += res.RKpc
		if res.RKpc < out.Summary.MinRKpc {
			out.Summary.MinRKpc = res.RKpc
		}
		if res.RKpc > out.Summary.MaxRKpc {
			out.Summary.MaxRKpc = res.RKpc
		}
		out.Summary.ArmCounts[res.ArmKey]++
	}
	out.Summary.Count = len(out.Results)
	out.Summary.MeanRKpc = round(sum/float64(len(out.Results)), 3)
	out.Summary.MinRKpc = round(out.Summary.MinRKpc, 3)
	out.Summary.MaxRKpc = round(out.Summary.MaxRKpc, 3)
	out.Summary.SunPeriodMyr = round(OrbitalPeriodMyr(R0Kpc), 1)
	return out, nil
}

// SortedByRadius returns results sorted by galactocentric radius.
func SortedByRadius(results []Result) []Result {
	sorted := append([]Result(nil), results...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].RKpc < sorted[j].RKpc })
	return sorted
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

// DemoPoints are fixed, well-known reference points (approximate galactic
// coordinates and distances, declared as such). Deterministic and offline.
func DemoPoints() []Point {
	return []Point{
		{Name: "Sun", LDeg: 0, BDeg: 0, DistKpc: 0},
		{Name: "Sagittarius A*", LDeg: 0, BDeg: 0, DistKpc: 8.2},
		{Name: "Orion Nebula", LDeg: 209, BDeg: -19, DistKpc: 0.41},
		{Name: "Cygnus X", LDeg: 80, BDeg: 0, DistKpc: 1.4},
		{Name: "Sagittarius arm point", LDeg: 50, BDeg: 0, DistKpc: 2.5},
		{Name: "Norma arm point", LDeg: 20, BDeg: 0, DistKpc: 5.0},
		{Name: "Perseus arm point", LDeg: 135, BDeg: 0, DistKpc: 2.0},
		{Name: "Outer fringe point", LDeg: 180, BDeg: 0, DistKpc: 6.0},
	}
}
