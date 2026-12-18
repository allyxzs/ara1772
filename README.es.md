# ARA 1772 — Billiards and Snooker Notebook

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="ARA 1772 logo">

> Ángulos de corte, porcentajes de embocada, breaks y el ejercicio de tu próxima hora.

## Qué hace

Cue sports angles, breaks and practice notebook. Edita el JSON de práctica: ejercicios con aciertos/total y ángulo de corte, más tus breaks.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (determinista, sin conexión)

```text
straight reds      pot 90.0% | cut difficulty 0.09 | expected 89.3% | gap +0.8
long blues         pot 45.0% | cut difficulty 0.31 | expected 74.3% | gap -29.3
black off spot     pot 65.0% | cut difficulty 0.53 | expected 58.2% | gap +6.8
cushion escapes    pot 73.3% | cut difficulty 0.71 | expected 43.3% | gap +30.1
overall pot 68.0% | focus drill: long blues
breaks 8 | average 37.5 | best 74 | 30+ breaks 5
```

## Cómo ejecutarlo

```sh
./bin/ara1772 serve
# open http://127.0.0.1:17720
./bin/ara1772 demo
./bin/ara1772 analyze exemplo/practice.json
./bin/ara1772 grafico assets/grafico.svg
```

Go, standard library only, zero dependencies. Interface in English (default), Portuguese and Spanish — switch with the EN/PT/ES pills; the choice is saved in localStorage.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1772","porta":17720}` · `GET /api/demo` · `POST /api/analyze` con el JSON de `exemplo/practice.json`.

## Pruebas

```sh
go test ./... -count=1
make check
```

## Privacidad

Local primero: el servidor escucha solo en `127.0.0.1:17720`, sin telemetría, sin CDN y sin llamadas externas. Tus datos quedan en tu máquina; el único almacenamiento del navegador es la preferencia de idioma.

## Límites honestos

La dificultad del ángulo es una heurística de práctica, no una simulación física de paño, efecto o desvío.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
