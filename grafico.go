package main

import (
	"fmt"
	"math"
	"strings"
)

// ChartSVG draws a deterministic top-down map of the Milky Way: four
// logarithmic spiral arms, the central bar, the Sun and the demo points.
// Coordinates: galactic centre at the middle, Sun below it (0, -R0),
// scale in kpc. Byte-for-byte deterministic for the same input.
func ChartSVG(m MapResult) string {
	const (
		w, h  = 880, 880
		cx    = w / 2.0
		cy    = h / 2.0
		scale = 27.0 // px per kpc; 15 kpc radius fits
	)
	px := func(x float64) float64 { return cx + x*scale }
	py := func(y float64) float64 { return cy - y*scale }

	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="880" height="880" viewBox="0 0 880 880">` + "\n")
	b.WriteString(`<rect width="880" height="880" fill="#0d0716"/>` + "\n")
	// Radius rings every 4 kpc.
	for _, r := range []float64{4, 8, 12} {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="none" stroke="#c084fc" stroke-opacity="0.14" stroke-dasharray="3 6"/>`+"\n",
			cx, cy, r*scale)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#9d8fc7" font-family="monospace" font-size="13">%.0f kpc</text>`+"\n",
			cx+r*scale*0.7071+4, cy-r*scale*0.7071, r)
	}
	// Four logarithmic spiral arms: r = a * exp(k*theta), trailing.
	armColors := []string{"#c084fc", "#a78bfa", "#e879f9", "#818cf8"}
	for arm := 0; arm < 4; arm++ {
		offset := float64(arm) * math.Pi / 2
		var pts []string
		for i := 0; i <= 90; i++ {
			theta := float64(i) / 90 * 3.6 // radians swept
			r := 1.6 * math.Exp(0.32*theta)
			if r > 15 {
				break
			}
			a := offset + theta
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", px(r*math.Cos(a)), py(r*math.Sin(a))))
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-opacity="0.55" stroke-width="13" stroke-linecap="round"/>`+"\n",
			strings.Join(pts, " "), armColors[arm])
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-opacity="0.9" stroke-width="2.5" stroke-linecap="round"/>`+"\n",
			strings.Join(pts, " "), armColors[arm])
	}
	// Central bar, tilted.
	fmt.Fprintf(&b, `<ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="#f5d0fe" fill-opacity="0.85" transform="rotate(-25 %.1f %.1f)"/>`+"\n",
		cx, cy, 2.4*scale, 0.75*scale, cx, cy)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5" fill="#ffffff"/>`+"\n", cx, cy)
	// Sun.
	sunX, sunY := px(0), py(-R0Kpc)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="16" fill="#facc15" fill-opacity="0.22"/>`+"\n", sunX, sunY)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="6" fill="#facc15"/>`+"\n", sunX, sunY)
	fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#fde68a" font-family="sans-serif" font-size="15" font-weight="bold">Sun · R0 8.2 kpc</text>`+"\n",
		sunX+14, sunY+5)
	// Demo points (Sun and centre already drawn).
	for _, r := range m.Results {
		if r.Name == "Sun" || r.Name == "Sagittarius A*" {
			continue
		}
		x, y := px(r.XKpc), py(r.YKpc)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5" fill="#ffffff" stroke="#c084fc" stroke-width="2"/>`+"\n", x, y)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#e9d5ff" font-family="sans-serif" font-size="13">%s</text>`+"\n",
			x+9, y+4, xmlEscape(r.Name))
	}
	b.WriteString(`<text x="36" y="52" fill="#f3e8ff" font-family="sans-serif" font-size="26" font-weight="bold">Milky Way, top-down — ARA 1476</text>` + "\n")
	b.WriteString(`<text x="36" y="80" fill="#9d8fc7" font-family="sans-serif" font-size="14">Simplified radial model · bar + spiral arms · not an astrometric map</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
