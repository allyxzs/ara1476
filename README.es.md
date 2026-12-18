# ARA 1476 — Cartógrafo de la Vía Láctea

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> **Nuestra galaxia vista desde arriba** — brazos espirales, barra central y exactamente dónde está el Sol en ella.

ARA 1476 cartografía puntos dados en coordenadas galácticas (longitud `l`,
latitud `b`, distancia heliocéntrica en kpc) sobre un modelo simplificado de
la Vía Láctea visto desde arriba. Para cada punto calcula el radio
galactocéntrico `R` (ley de los cosenos, con el Sol a R0 = 8,2 kpc del
centro), la altura `z` sobre el plano galáctico, una velocidad de rotación
aproximada a partir de una curva plana de ~220 km/s, el período orbital en
millones de años y la estructura espiral más cercana: barra central, Norma,
Escudo–Centauro, Sagitario, el espolón local de Orión, Perseo o la franja
externa.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo

```
$ ./bin/ara1476 demo
ARA 1476 — Milky Way Mapper (demo, 2026-12-18)
R0 = 8.2 kpc · flat rotation 220 km/s · Sun period 230.9 Myr
- Sagittarius A*           l=   0.0 b=  0.0 d= 8.20 kpc  R=  0.00 kpc  z= +0.00  v=   0.0 km/s  T=   0.0 Myr  Central bar
- Norma arm point          l=  20.0 b=  0.0 d= 5.00 kpc  R=  3.90 kpc  z= +0.00  v= 189.5 km/s  T= 126.3 Myr  Norma arm
- Sagittarius arm point    l=  50.0 b=  0.0 d= 2.50 kpc  R=  6.87 kpc  z= +0.00  v= 215.5 km/s  T= 195.7 Myr  Sagittarius arm
- Cygnus X                 l=  80.0 b= 0.0 d= 1.40 kpc  R=  8.07 kpc  z= +0.00  v= 218.0 km/s  T= 227.6 Myr  Orion spur (local)
- Sun                      l=   0.0 b=  0.0 d= 0.00 kpc  R=  8.20 kpc  z= +0.00  v= 218.1 km/s  T= 230.9 Myr  Orion spur (local)
- Orion Nebula             l=  209.0 b=-19.0 d= 0.41 kpc  R= 8.54 kpc  z= -0.13  v= 218.5 km/s  T= 240.1 Myr  Orion spur (local)
- Perseus arm point        l=  135.0 b= 0.0 d= 2.00 kpc  R= 9.72 kpc  z= +0.00  v= 219.3 km/s  T= 272.2 Myr  Perseus arm
- Outer fringe point       l= 180.0 b=  0.0 d= 6.00 kpc  R= 14.20 kpc  z= +0.00  v= 220.0 km/s  T= 396.6 Myr  Outer arm / fringe
8 points · R from 0.00 to 14.20 kpc · mean R 7.44 kpc
```

La demo es determinista y sin conexión: ocho puntos de referencia fijos
(Sol, Sagittarius A*, Nebulosa de Orión, Cygnus X y un punto en cada brazo
principal), fecha de referencia 2026-12-18.

## Cómo ejecutar

Requiere Go 1.22+. Sin dependencias externas — solo la biblioteca estándar.

```sh
./bin/ara1476 demo                          # puntos fijos de la demo
./bin/ara1476 map exemplo/points.json       # cartografiar tus propios puntos
./bin/ara1476 grafico assets/grafico.svg    # regenerar el mapa cenital
./bin/ara1476 serve                         # interfaz web + API en 127.0.0.1:14760
./bin/ara1476 --version
make check                                  # vet + pruebas + diff del gráfico + demo + ejemplo
```

Formato de entrada (`exemplo/points.json`):

```json
{"points": [{"name": "Orion Nebula", "l_deg": 209, "b_deg": -19, "dist_kpc": 0.41}]}
```

La interfaz web es trilingüe completa — inglés (predeterminado), portugués
y español, con selector EN/PT/ES visible y preferencia guardada en
`localStorage`. La CLI acepta `--lang en|pt|es` en el título.

## API (solo local)

| Ruta | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1476","porta":14760}` |
| `GET /api/demo` | Los ocho puntos de la demo, cartografiados |
| `POST /api/map` | `{"points":[...]}` → resultados cartografiados + resumen |

## Cómo calcula

- Distancia en el plano `d·cos(b)`, altura `z = d·sin(b)`.
- `R² = R0² + (d·cos b)² − 2·R0·(d·cos b)·cos(l)`, con R0 = 8,2 kpc.
- Curva de rotación `v(R) = 220·tanh(R/3 kpc)` km/s — subida interna, disco plano.
- Período orbital `T = 2πR/v` en Myr (el Sol: ≈ 231 Myr, un año galáctico).
- Estructura más cercana por bandas de radio galactocéntrico: barra < 2,5 kpc,
  Norma 2,5–4,5, Escudo–Centauro 4,5–6,5, Sagitario 6,5–7,8, espolón de
  Orión 7,8–9,0, Perseo 9,0–11,5, brazo externo más allá.

## Privacidad

Local y privado por diseño: el servidor escucha solo en `127.0.0.1:14760`,
sin telemetría, sin CDN y sin ninguna llamada de red externa. Tus puntos
nunca salen de esta máquina.

## Límites honestos

Esto es un **modelo radial simplificado, no un mapa astrométrico**. Los
brazos espirales reales son estructuras azimutales; aquí el brazo más
cercano se estima solo por el radio galactocéntrico, así que un punto puede
asignarse a un brazo en el que no está físicamente. La curva de rotación es
una aproximación suave (sin resonancias de la barra, sin streaming espiral),
las distancias se toman tal cual (sin corrección de paralaje ni extinción) y
las coordenadas de la demo son valores de referencia redondeados. Úsalo para
crear intuición sobre nuestro lugar en la galaxia, no para posiciones de
nivel de investigación.

## Pruebas

```sh
make test   # go vet + go test ./...
```

Las pruebas cubren la geometría (Sol en R0, centro en R=0, anticentro,
altura), la curva de rotación y el período solar, las bandas de brazos, la
validación, la API (health/demo/map), la paridad de claves trilingüe
(diccionarios EN/PT/ES con las mismas claves) y que los tres README existen
y se enlazan entre sí.

## Licencia

MIT © 2026 allyxzs — ver [LICENSE](LICENSE).
