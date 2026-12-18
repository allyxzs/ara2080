[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2080 · Escenarios de Minería de Asteroides

<img src="assets/logo.svg" width="96" alt="logo">

**Pesa la roca antes de perseguir el mineral.**

## Qué hace

Escenarios locales de recursos, misiones y economía de asteroides: masa, metal y agua recuperables, valor bruto, modelo transparente de coste de misión, resultado neto, ROI y nota de 0 a 100 por objetivo.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (determinista, sin conexión, datos ficticios)

```text
Asteroid Mining Scenarios — demo (fictional targets, fixed reference 2026-12-18)
Cistern Rock (fictional C-type)    score  63.2  marginal   metal 7.9e+08 kg  water 5.8e+09 kg  net $8.27e+08  ROI 0.85
Vein-9 (fictional M-type)          score  55.4  promising  metal 1.55e+09 kg  water 3.76e+07 kg  net $1.04e+09  ROI 1.36
Pebble Claim (fictional)           score  53.8  marginal   metal 7.42e+05 kg  water 3.3e+05 kg  net $8.62e+07  ROI 0.15
Far Nickel (fictional)             score  31.1  unviable   metal 3.71e+08 kg  water 0 kg  net $-5.03e+07  ROI -0.03
Speculative economics: illustrative prices/costs, composition unknown until visited.
```

## Cómo ejecutarlo

Cero dependencias, solo biblioteca estándar. La interfaz web abre en inglés y ofrece EN/PT/ES con la elección guardada en localStorage.

```sh
./bin/ara2080 demo
./bin/ara2080 scenario exemplo/asteroids.json
./bin/ara2080 grafico assets/grafico.svg   # TypeScript build prints the SVG to stdout instead
./bin/ara2080 serve                       # http://127.0.0.1:20800
./bin/ara2080 --version
make check
```

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara2080","porta":20800}`
- `GET /api/demo` → deterministic demo results
- `POST /api/scenario` → one scenario object (or a list under the example file key) as JSON

## Pruebas

Las pruebas cubren la matemática del núcleo, validaciones, los diccionarios trilingües de la interfaz (mismas claves en EN/PT/ES), el selector de idioma, los tres README enlazados y la API HTTP.

```sh
make test
```

## Privacidad

Local-first: el servidor escucha solo en 127.0.0.1, no hace peticiones externas, sin CDN, telemetría ni cuentas. Tus datos nunca salen de esta máquina.

## Límites honestos

Economía especulativa: precios, tasas de recuperación y costes de misión son supuestos ilustrativos, no cotizaciones de mercado ni diseño de misión. La composición real de un asteroide es casi desconocida hasta visitarlo.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
