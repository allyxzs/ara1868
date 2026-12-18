# ARA 1868 — Railway Stations Atlas

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1868 logo" width="420">

> Great stations, great clocks — the cathedrals of the railway age.

## What it does

A local atlas of great railway stations: yearly passengers, platform counts, opening years, passengers-per-platform intensity and a ranking filter by size and region.

**Passengers (million/year)** · **Platforms** · Busiest station passengers per platform (M): **22.81**

## Demo data (deterministic, offline)

| Railway Stations Atlas | City / country | Passengers (million/year) | Platforms | Year |
|---|---|---:|---:|---:|
| Shinjuku | Tokyo, Japan | 365 | 16 | 1885 |
| Shibuya | Tokyo, Japan | 292 | 10 | 1885 |
| Ikebukuro | Tokyo, Japan | 283 | 10 | 1903 |
| Osaka / Umeda | Osaka, Japan | 234 | 21 | 1874 |
| Gare du Nord | Paris, France | 214 | 32 | 1846 |

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Run it

```sh
make serve        # or: ./bin/ara1868 serve
./bin/ara1868 demo
./bin/ara1868 rank exemplo/dados.json
```

Then open http://127.0.0.1:18680 — English by default, with PT/ES selector saved in your browser.

## API

`GET /api/health`, `GET /api/demo`, `POST /api/rank` with `{"threshold": number, "kind": "all"}`. CLI: `demo`, `rank exemplo/dados.json`, `grafico`, `serve`, `--version`.

## Tests

```sh
make check
```

`make check` runs the test suite (including EN/PT/ES i18n key parity and README links), regenerates the chart and diffs it byte-for-byte, and runs the demo and the example file.

## Privacy

Local-first: the server binds only to `127.0.0.1:18680`, uses only the standard library, has zero dependencies, no CDN and no telemetry. Nothing leaves your machine.

## Honest limits

Passenger figures are rounded recent-year public values and platform counts follow common listings; both change with rebuilds. Check station operators for current operational data.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
