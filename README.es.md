# ARA 1868 — Railway Stations Atlas

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1868 logo" width="420">

> Grandes estaciones, grandes relojes — las catedrales de la era ferroviaria.

## Qué hace

Un atlas local de grandes estaciones ferroviarias: pasajeros por año, número de andenes, años de apertura, intensidad de pasajeros por andén y filtro de ranking por tamaño y región.

**Pasajeros (millones/año)** · **Andenes** · Pasajeros por andén en la mayor estación (M): **22.81**

## Datos de la demo (determinista, sin conexión)

| Railway Stations Atlas | Ciudad / país | Pasajeros (millones/año) | Andenes | Año |
|---|---|---:|---:|---:|
| Shinjuku | Tokyo, Japan | 365 | 16 | 1885 |
| Shibuya | Tokyo, Japan | 292 | 10 | 1885 |
| Ikebukuro | Tokyo, Japan | 283 | 10 | 1903 |
| Osaka / Umeda | Osaka, Japan | 234 | 21 | 1874 |
| Gare du Nord | Paris, France | 214 | 32 | 1846 |

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make serve        # or: ./bin/ara1868 serve
./bin/ara1868 demo
./bin/ara1868 rank exemplo/dados.json
```

Luego abre http://127.0.0.1:18680 — inglés por defecto, con selector PT/ES guardado en el navegador.

## API

`GET /api/health`, `GET /api/demo`, `POST /api/rank` con `{"threshold": número, "kind": "all"}`. CLI: `demo`, `rank exemplo/dados.json`, `grafico`, `serve`, `--version`.

## Pruebas

```sh
make check
```

`make check` ejecuta las pruebas (incluida la paridad de claves i18n EN/PT/ES y enlaces de los README), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el ejemplo.

## Privacidad

Local primero: el servidor escucha solo en `127.0.0.1:18680`, usa solo la biblioteca estándar, cero dependencias, sin CDN y sin telemetría. Nada sale de tu máquina.

## Límites honestos

Los pasajeros son cifras públicas recientes redondeadas y los andenes siguen listados comunes; ambos cambian con reformas. Consulta a las operadoras para datos operativos actuales.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
