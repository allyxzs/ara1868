# ARA 1868 — Railway Stations Atlas

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1868 logo" width="420">

> Grandes estações, grandes relógios — as catedrais da era ferroviária.

## O que faz

Um atlas local de grandes estações ferroviárias: passageiros por ano, número de plataformas, anos de abertura, intensidade de passageiros por plataforma e filtro de ranking por tamanho e região.

**Passageiros (milhões/ano)** · **Plataformas** · Passageiros por plataforma na maior estação (M): **22.81**

## Dados da demo (determinística, offline)

| Railway Stations Atlas | Cidade / país | Passageiros (milhões/ano) | Plataformas | Ano |
|---|---|---:|---:|---:|
| Shinjuku | Tokyo, Japan | 365 | 16 | 1885 |
| Shibuya | Tokyo, Japan | 292 | 10 | 1885 |
| Ikebukuro | Tokyo, Japan | 283 | 10 | 1903 |
| Osaka / Umeda | Osaka, Japan | 234 | 21 | 1874 |
| Gare du Nord | Paris, France | 214 | 32 | 1846 |

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Como rodar

```sh
make serve        # or: ./bin/ara1868 serve
./bin/ara1868 demo
./bin/ara1868 rank exemplo/dados.json
```

Depois abra http://127.0.0.1:18680 — inglês por padrão, com seletor PT/ES salvo no navegador.

## API

`GET /api/health`, `GET /api/demo`, `POST /api/rank` com `{"threshold": número, "kind": "all"}`. CLI: `demo`, `rank exemplo/dados.json`, `grafico`, `serve`, `--version`.

## Testes

```sh
make check
```

`make check` roda os testes (incluindo paridade de chaves i18n EN/PT/ES e links dos READMEs), regenera o gráfico e compara byte a byte, e executa a demo e o exemplo.

## Privacidade

Local primeiro: o servidor escuta só em `127.0.0.1:18680`, usa só a biblioteca padrão, zero dependências, sem CDN e sem telemetria. Nada sai da sua máquina.

## Limites honestos

Passageiros são valores públicos recentes arredondados e plataformas seguem listagens comuns; ambos mudam com reformas. Consulte as operadoras para dados operacionais atuais.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
