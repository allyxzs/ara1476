# ARA 1476 — Milky Way Mapper

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> **Our galaxy seen from above** — spiral arms, central bar, and exactly where the Sun sits in it.

ARA 1476 maps points given in galactic coordinates (longitude `l`, latitude
`b`, heliocentric distance in kpc) onto a simplified top-down model of the
Milky Way. For each point it computes the galactocentric radius `R` (law of
cosines with the Sun at R0 = 8.2 kpc from the centre), the height `z` above
the galactic plane, an approximate rotation speed from a flat ~220 km/s
curve, the orbital period in million years, and the nearest spiral
structure: central bar, Norma, Scutum–Centaurus, Sagittarius, the local
Orion spur, Perseus or the outer fringe.

![print](assets/print.png)

![chart](assets/grafico.svg)

## Demo

```
$ ./bin/ara1476 demo
ARA 1476 — Milky Way Mapper (demo, 2026-12-18)
R0 = 8.2 kpc · flat rotation 220 km/s · Sun period 230.9 Myr
- Sagittarius A*           l=   0.0 b=  0.0 d= 8.20 kpc  R=  0.00 kpc  z= +0.00  v=   0.0 km/s  T=   0.0 Myr  Central bar
- Norma arm point          l=  20.0 b=  0.0 d= 5.00 kpc  R=  3.90 kpc  z= +0.00  v= 189.5 km/s  T= 126.3 Myr  Norma arm
- Sagittarius arm point    l=  50.0 b=  0.0 d= 2.50 kpc  R=  6.87 kpc  z= +0.00  v= 215.5 km/s  T= 195.7 Myr  Sagittarius arm
- Cygnus X                 l=  80.0 b=  0.0 d= 1.40 kpc  R=  8.07 kpc  z= +0.00  v= 218.0 km/s  T= 227.6 Myr  Orion spur (local)
- Sun                      l=   0.0 b=  0.0 d= 0.00 kpc  R=  8.20 kpc  z= +0.00  v= 218.1 km/s  T= 230.9 Myr  Orion spur (local)
- Orion Nebula             l= 209.0 b=-19.0 d= 0.41 kpc  R=  8.54 kpc  z= -0.13  v= 218.5 km/s  T= 240.1 Myr  Orion spur (local)
- Perseus arm point        l= 135.0 b= 0.0 d= 2.00 kpc  R= 9.72 kpc  z= +0.00  v= 219.3 km/s  T= 272.2 Myr  Perseus arm
- Outer fringe point       l= 180.0 b=  0.0 d= 6.00 kpc  R= 14.20 kpc  z= +0.00  v= 220.0 km/s  T= 396.6 Myr  Outer arm / fringe
8 points · R from 0.00 to 14.20 kpc · mean R 7.44 kpc
```

The demo is deterministic and offline: eight fixed reference points (Sun,
Sagittarius A*, Orion Nebula, Cygnus X and one point in each major arm),
reference date 2026-12-18.

## Run

Requires Go 1.22+. No external dependencies — standard library only.

```sh
./bin/ara1476 demo                          # fixed demo points
./bin/ara1476 map exemplo/points.json       # map your own points
./bin/ara1476 grafico assets/grafico.svg    # regenerate the top-down chart
./bin/ara1476 serve                         # web UI + API on 127.0.0.1:14760
./bin/ara1476 --version
make check                                  # vet + tests + chart diff + demo + example
```

Input format (`exemplo/points.json`):

```json
{"points": [{"name": "Orion Nebula", "l_deg": 209, "b_deg": -19, "dist_kpc": 0.41}]}
```

The web interface is fully trilingual — English (default), Portuguese and
Spanish, with a visible EN/PT/ES selector and the preference saved in
`localStorage`. The CLI accepts `--lang en|pt|es` for its title line.

## API (local only)

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1476","porta":14760}` |
| `GET /api/demo` | The eight demo points, mapped |
| `POST /api/map` | `{"points":[...]}` → mapped results + summary |

## How it computes

- In-plane distance `d·cos(b)`, height `z = d·sin(b)`.
- `R² = R0² + (d·cos b)² − 2·R0·(d·cos b)·cos(l)`, with R0 = 8.2 kpc.
- Rotation curve `v(R) = 220·tanh(R/3 kpc)` km/s — inner rise, flat disc.
- Orbital period `T = 2πR/v` in Myr (the Sun: ≈ 231 Myr, one galactic year).
- Nearest structure by galactocentric radius bands: bar < 2.5 kpc, Norma
  2.5–4.5, Scutum–Centaurus 4.5–6.5, Sagittarius 6.5–7.8, Orion spur
  7.8–9.0, Perseus 9.0–11.5, outer arm beyond.

## Privacy

Local and private by design: the server binds only to `127.0.0.1:14760`,
there is no telemetry, no CDN and no external network call. Your points
never leave this machine.

## Honest limits

This is a **simplified radial model, not an astrometric map**. Real spiral
arms are azimuthal structures; here the nearest arm is estimated from
galactocentric radius alone, so a point can be assigned to an arm it is not
physically inside. The rotation curve is a smooth approximation (no bar
resonances, no spiral streaming), distances are taken exactly as given (no
parallax or extinction correction), and the demo coordinates are rounded
reference values. Use it to build intuition about our place in the galaxy,
not for research-grade positions.

## Tests

```sh
make test   # go vet + go test ./...
```

Tests cover the geometry (Sun at R0, centre at R=0, anticentre, height),
the rotation curve and solar period, arm bands, validation, the API
(health/demo/map), trilingual key parity (EN/PT/ES dictionaries share the
same keys) and that the three READMEs exist and link to each other.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
