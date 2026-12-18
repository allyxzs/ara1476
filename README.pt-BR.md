# ARA 1476 — Mapeador da Via Láctea

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> **Nossa galáxia vista de cima** — braços espirais, barra central e exatamente onde o Sol fica nela.

O ARA 1476 mapeia pontos dados em coordenadas galácticas (longitude `l`,
latitude `b`, distância heliocêntrica em kpc) num modelo simplificado da
Via Láctea visto de cima. Para cada ponto, calcula o raio galactocêntrico
`R` (lei dos cossenos, com o Sol a R0 = 8,2 kpc do centro), a altura `z`
acima do plano galáctico, uma velocidade de rotação aproximada a partir de
uma curva plana de ~220 km/s, o período orbital em milhões de anos e a
estrutura espiral mais próxima: barra central, Norma, Escudo–Centauro,
Sagitário, o esporão local de Órion, Perseu ou a franja externa.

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
- Cygnus X                 l=  80.0 b=  0.0 d= 1.40 kpc  R=  8.07 kpc  z= +0.00  v= 218.0 km/s  T= 227.6 Myr  Orion spur (local)
- Sun                      l=   0.0 b=  0.0 d= 0.00 kpc  R=  8.20 kpc  z= +0.00  v= 218.1 km/s  T= 230.9 Myr  Orion spur (local)
- Orion Nebula             l= 209.0 b=-19.0 d= 0.41 kpc  R= 8.54 kpc  z= -0.13  v= 218.5 km/s  T= 240.1 Myr  Orion spur (local)
- Perseus arm point        l= 135.0 b= 0.0 d= 2.00 kpc  R= 9.72 kpc  z= +0.00  v= 219.3 km/s  T= 272.2 Myr  Perseus arm
- Outer fringe point       l= 180.0 b=  0.0 d= 6.00 kpc  R= 14.20 kpc  z= +0.00  v= 220.0 km/s  T= 396.6 Myr  Outer arm / fringe
8 points · R from 0.00 to 14.20 kpc · mean R 7.44 kpc
```

A demo é determinística e offline: oito pontos de referência fixos (Sol,
Sagittarius A*, Nebulosa de Órion, Cygnus X e um ponto em cada braço
principal), data de referência 2026-12-18.

## Como rodar

Requer Go 1.22+. Sem dependências externas — só a biblioteca padrão.

```sh
./bin/ara1476 demo                          # pontos fixos da demo
./bin/ara1476 map exemplo/points.json       # mapear seus próprios pontos
./bin/ara1476 grafico assets/grafico.svg    # regenerar o mapa visto de cima
./bin/ara1476 serve                         # interface web + API em 127.0.0.1:14760
./bin/ara1476 --version
make check                                  # vet + testes + diff do gráfico + demo + exemplo
```

Formato de entrada (`exemplo/points.json`):

```json
{"points": [{"name": "Orion Nebula", "l_deg": 209, "b_deg": -19, "dist_kpc": 0.41}]}
```

A interface web é trilíngue completa — inglês (padrão), português e
espanhol, com seletor EN/PT/ES visível e preferência salva em
`localStorage`. A CLI aceita `--lang en|pt|es` no título.

## API (só local)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1476","porta":14760}` |
| `GET /api/demo` | Os oito pontos da demo, mapeados |
| `POST /api/map` | `{"points":[...]}` → resultados mapeados + resumo |

## Como calcula

- Distância no plano `d·cos(b)`, altura `z = d·sin(b)`.
- `R² = R0² + (d·cos b)² − 2·R0·(d·cos b)·cos(l)`, com R0 = 8,2 kpc.
- Curva de rotação `v(R) = 220·tanh(R/3 kpc)` km/s — subida interna, disco plano.
- Período orbital `T = 2πR/v` em Myr (o Sol: ≈ 231 Myr, um ano galáctico).
- Estrutura mais próxima por faixas de raio galactocêntrico: barra < 2,5 kpc,
  Norma 2,5–4,5, Escudo–Centauro 4,5–6,5, Sagitário 6,5–7,8, esporão de
  Órion 7,8–9,0, Perseu 9,0–11,5, braço externo além disso.

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1:14760`,
sem telemetria, sem CDN e sem nenhuma chamada de rede externa. Seus pontos
nunca saem desta máquina.

## Limites honestos

Isto é um **modelo radial simplificado, não um mapa astrométrico**. Os
braços espirais reais são estruturas azimutais; aqui o braço mais próximo é
estimado só pelo raio galactocêntrico, então um ponto pode ser atribuído a
um braço em que ele não está fisicamente. A curva de rotação é uma
aproximação suave (sem ressonâncias da barra, sem streaming espiral), as
distâncias são tomadas exatamente como dadas (sem correção de paralaxe ou
extinção) e as coordenadas da demo são valores de referência arredondados.
Use para construir intuição sobre o nosso lugar na galáxia, não para
posições de nível de pesquisa.

## Testes

```sh
make test   # go vet + go test ./...
```

Os testes cobrem a geometria (Sol em R0, centro em R=0, anticentro, altura),
a curva de rotação e o período solar, as faixas de braços, a validação, a
API (health/demo/map), a paridade de chaves trilíngue (dicionários EN/PT/ES
com as mesmas chaves) e que os três READMEs existem e se linkam.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
