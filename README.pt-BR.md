# ARA 1772 — Billiards and Snooker Notebook

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="ARA 1772 logo">

> Ângulos de corte, percentuais de encaçapamento, breaks e o treino da sua próxima hora.

## O que faz

Cue sports angles, breaks and practice notebook. Edite o JSON de treino: exercícios com acertos/total e ângulo de corte, mais a lista de breaks.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (determinística, offline)

```text
straight reds      pot 90.0% | cut difficulty 0.09 | expected 89.3% | gap +0.8
long blues         pot 45.0% | cut difficulty 0.31 | expected 74.3% | gap -29.3
black off spot     pot 65.0% | cut difficulty 0.53 | expected 58.2% | gap +6.8
cushion escapes    pot 73.3% | cut difficulty 0.71 | expected 43.3% | gap +30.1
overall pot 68.0% | focus drill: long blues
breaks 8 | average 37.5 | best 74 | 30+ breaks 5
```

## Como rodar

```sh
./bin/ara1772 serve
# open http://127.0.0.1:17720
./bin/ara1772 demo
./bin/ara1772 analyze exemplo/practice.json
./bin/ara1772 grafico assets/grafico.svg
```

Go, standard library only, zero dependencies. Interface in English (default), Portuguese and Spanish — switch with the EN/PT/ES pills; the choice is saved in localStorage.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1772","porta":17720}` · `GET /api/demo` · `POST /api/analyze` com o JSON de `exemplo/practice.json`.

## Testes

```sh
go test ./... -count=1
make check
```

## Privacidade

Local em primeiro lugar: o servidor escuta só em `127.0.0.1:17720`, sem telemetria, sem CDN e sem chamada externa. Seus dados ficam na sua máquina; o único armazenamento no navegador é a preferência de idioma.

## Limites honestos

A dificuldade do ângulo é uma heurística de treino, não simulação física de pano, efeito ou desvio.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
