# ARA 1772 — Billiards and Snooker Notebook

[Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="ARA 1772 logo">

> Cut angles, pot percentages, breaks and the drill that needs your next hour.

## What it does

Cue sports angles, breaks and practice notebook. Edit the practice JSON: drills with made/total and cut angle, plus your break list.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (deterministic, offline)

```text
straight reds      pot 90.0% | cut difficulty 0.09 | expected 89.3% | gap +0.8
long blues         pot 45.0% | cut difficulty 0.31 | expected 74.3% | gap -29.3
black off spot     pot 65.0% | cut difficulty 0.53 | expected 58.2% | gap +6.8
cushion escapes    pot 73.3% | cut difficulty 0.71 | expected 43.3% | gap +30.1
overall pot 68.0% | focus drill: long blues
breaks 8 | average 37.5 | best 74 | 30+ breaks 5
```

## Run it

```sh
./bin/ara1772 serve
# open http://127.0.0.1:17720
./bin/ara1772 demo
./bin/ara1772 analyze exemplo/practice.json
./bin/ara1772 grafico assets/grafico.svg
```

Go, standard library only, zero dependencies. Interface in English (default), Portuguese and Spanish — switch with the EN/PT/ES pills; the choice is saved in localStorage.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1772","porta":17720}` · `GET /api/demo` · `POST /api/analyze` with the JSON shown in `exemplo/practice.json`.

## Tests

```sh
go test ./... -count=1
make check
```

## Privacy

Local-first: the server binds only to `127.0.0.1:17720`, there is no telemetry, no CDN and no external network call. Your notebook data stays on your machine; the only browser storage is the language preference.

## Honest limits

Angle difficulty is a practice heuristic, not a physics simulation of cloth, spin or throw.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
