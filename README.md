[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2080 · Asteroid Mining Scenarios

<img src="assets/logo.svg" width="96" alt="logo">

**Weigh the rock before you chase the ore.**

## What it does

Local scenarios for asteroid resources, missions and economics: mass, recoverable metal and water, gross value, a transparent mission-cost model, net result, ROI and a 0-100 score per target.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (deterministic, offline, fictional data)

```text
Asteroid Mining Scenarios — demo (fictional targets, fixed reference 2026-12-18)
Cistern Rock (fictional C-type)    score  63.2  marginal   metal 7.9e+08 kg  water 5.8e+09 kg  net $8.27e+08  ROI 0.85
Vein-9 (fictional M-type)          score  55.4  promising  metal 1.55e+09 kg  water 3.76e+07 kg  net $1.04e+09  ROI 1.36
Pebble Claim (fictional)           score  53.8  marginal   metal 7.42e+05 kg  water 3.3e+05 kg  net $8.62e+07  ROI 0.15
Far Nickel (fictional)             score  31.1  unviable   metal 3.71e+08 kg  water 0 kg  net $-5.03e+07  ROI -0.03
Speculative economics: illustrative prices/costs, composition unknown until visited.
```

## Run it

Zero dependencies, standard library only. The web UI opens in English and offers EN/PT/ES with the choice saved in localStorage.

```sh
./bin/ara2080 demo
./bin/ara2080 scenario exemplo/asteroids.json
./bin/ara2080 grafico assets/grafico.svg   # TypeScript build prints the SVG to stdout instead
./bin/ara2080 serve                       # http://127.0.0.1:20800
./bin/ara2080 --version
make check
```

## Local API

- `GET /api/health` → `{"ok":true,"agente":"ara2080","porta":20800}`
- `GET /api/demo` → deterministic demo results
- `POST /api/scenario` → one scenario object (or a list under the example file key) as JSON

## Tests

Tests cover the core math, validation, the trilingual UI dictionaries (same keys in EN/PT/ES), the language selector, the three linked READMEs and the HTTP API.

```sh
make test
```

## Privacy

Local-first: the server binds only to 127.0.0.1, makes no external requests, has no CDN, telemetry or accounts. Your inputs never leave this machine.

## Honest limits

Speculative economics: prices, recovery rates and mission costs are illustrative assumptions, not market quotes or mission design. Real asteroid composition is mostly unknown until visited.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
