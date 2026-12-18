package main

import (
	"math"
	"testing"
)

func approx(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.4f, want %.4f ± %.4f", name, got, want, tol)
	}
}

func TestSunAtR0(t *testing.T) {
	r, err := MapPoint(Point{Name: "Sun", LDeg: 0, BDeg: 0, DistKpc: 0})
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "R", r.RKpc, 8.2, 0.001)
	approx(t, "z", r.ZKpc, 0, 0.001)
	approx(t, "x", r.XKpc, 0, 0.001)
	approx(t, "y", r.YKpc, -8.2, 0.001)
	if r.ArmKey != "orion" {
		t.Errorf("Sun arm = %q, want orion spur", r.ArmKey)
	}
}

func TestGalacticCentre(t *testing.T) {
	r, err := MapPoint(Point{Name: "Sgr A*", LDeg: 0, BDeg: 0, DistKpc: 8.2})
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "R", r.RKpc, 0, 0.001)
	if !r.InsideBar || r.ArmKey != "bar" {
		t.Errorf("centre should be inside bar, got arm %q inside %v", r.ArmKey, r.InsideBar)
	}
	if r.PeriodMyr != 0 {
		t.Errorf("period at centre = %v, want 0", r.PeriodMyr)
	}
}

func TestAnticentreAddsRadii(t *testing.T) {
	// Looking away from the centre (l=180), R = R0 + d.
	r, err := MapPoint(Point{Name: "Outer", LDeg: 180, BDeg: 0, DistKpc: 6})
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "R", r.RKpc, 14.2, 0.001)
	if r.ArmKey != "outer" {
		t.Errorf("arm = %q, want outer", r.ArmKey)
	}
}

func TestHeightAbovePlane(t *testing.T) {
	// Orion Nebula: b=-19°, d=0.41 kpc → z = 0.41*sin(-19°) ≈ -0.133 kpc.
	r, err := MapPoint(Point{Name: "Orion", LDeg: 209, BDeg: -19, DistKpc: 0.41})
	if err != nil {
		t.Fatal(err)
	}
	approx(t, "z", r.ZKpc, -0.133, 0.002)
	approx(t, "R", r.RKpc, 8.54, 0.05)
}

func TestRotationCurve(t *testing.T) {
	approx(t, "v(8.2)", RotationSpeed(8.2), 218, 3) // near-flat at the Sun
	approx(t, "v(15)", RotationSpeed(15), 220, 1)   // flat disc
	if RotationSpeed(1) >= RotationSpeed(4) {
		t.Error("inner curve should rise with radius")
	}
	if RotationSpeed(0) != 0 {
		t.Error("v(0) should be 0")
	}
}

func TestSunOrbitalPeriod(t *testing.T) {
	// 2π·8.2 kpc at ~218 km/s ≈ 230 Myr (a galactic year).
	approx(t, "T sun", OrbitalPeriodMyr(R0Kpc), 230, 8)
	if OrbitalPeriodMyr(0) != 0 {
		t.Error("period at centre should be 0")
	}
	// Outer points take longer despite the flat curve.
	if OrbitalPeriodMyr(14) <= OrbitalPeriodMyr(8.2) {
		t.Error("period should grow with radius on a flat curve")
	}
}

func TestArmBands(t *testing.T) {
	cases := []struct {
		r   float64
		key string
	}{
		{0.5, "bar"}, {3.9, "norma"}, {5.5, "scutum"}, {6.9, "sagittarius"},
		{8.2, "orion"}, {9.7, "perseus"}, {14.2, "outer"},
	}
	for _, c := range cases {
		if key, _ := ArmForRadius(c.r); key != c.key {
			t.Errorf("ArmForRadius(%.1f) = %q, want %q", c.r, key, c.key)
		}
	}
}

func TestLongitudeNormalization(t *testing.T) {
	approx(t, "norm(-10)", NormalizeLongitude(-10), 350, 1e-9)
	approx(t, "norm(370)", NormalizeLongitude(370), 10, 1e-9)
	a, _ := MapPoint(Point{Name: "A", LDeg: -90, BDeg: 0, DistKpc: 1})
	b, _ := MapPoint(Point{Name: "B", LDeg: 270, BDeg: 0, DistKpc: 1})
	approx(t, "R equal", a.RKpc, b.RKpc, 0.001)
}

func TestValidation(t *testing.T) {
	bad := []Point{
		{Name: "", LDeg: 0, BDeg: 0, DistKpc: 1},
		{Name: "X", LDeg: 0, BDeg: 91, DistKpc: 1},
		{Name: "X", LDeg: 0, BDeg: -91, DistKpc: 1},
		{Name: "X", LDeg: 0, BDeg: 0, DistKpc: -1},
		{Name: "X", LDeg: 0, BDeg: 0, DistKpc: 51},
	}
	for _, p := range bad {
		if _, err := MapPoint(p); err == nil {
			t.Errorf("MapPoint(%+v) should fail", p)
		}
	}
	if _, err := MapPoints(nil); err == nil {
		t.Error("MapPoints(nil) should fail")
	}
}

func TestDemoSummary(t *testing.T) {
	m, err := MapPoints(DemoPoints())
	if err != nil {
		t.Fatal(err)
	}
	if m.Summary.Count != 8 {
		t.Errorf("count = %d, want 8", m.Summary.Count)
	}
	approx(t, "min R", m.Summary.MinRKpc, 0, 0.001)
	approx(t, "max R", m.Summary.MaxRKpc, 14.2, 0.001)
	approx(t, "sun period", m.Summary.SunPeriodMyr, 230, 8)
	total := 0
	for _, n := range m.Summary.ArmCounts {
		total += n
	}
	if total != 8 {
		t.Errorf("arm counts sum = %d, want 8", total)
	}
	// Every named structure of the model appears in the demo.
	for _, key := range []string{"bar", "norma", "sagittarius", "orion", "perseus", "outer"} {
		if m.Summary.ArmCounts[key] == 0 {
			t.Errorf("demo misses structure %q", key)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	m, _ := MapPoints(DemoPoints())
	a, b := ChartSVG(m), ChartSVG(m)
	if a != b {
		t.Error("ChartSVG is not deterministic")
	}
	for _, want := range []string{"#c084fc", "Sun", "Cygnus X", "880"} {
		found := false
		for i := 0; i+len(want) <= len(a); i++ {
			if a[i:i+len(want)] == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("chart missing %q", want)
		}
	}
}
