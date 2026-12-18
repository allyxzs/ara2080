[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2080 · Cenários de Mineração de Asteroides

<img src="assets/logo.svg" width="96" alt="logo">

**Pese a rocha antes de perseguir o minério.**

## O que faz

Cenários locais de recursos, missões e economia de asteroides: massa, metal e água recuperáveis, valor bruto, modelo transparente de custo de missão, resultado líquido, ROI e nota de 0 a 100 por alvo.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (determinística, offline, dados fictícios)

```text
Asteroid Mining Scenarios — demo (fictional targets, fixed reference 2026-12-18)
Cistern Rock (fictional C-type)    score  63.2  marginal   metal 7.9e+08 kg  water 5.8e+09 kg  net $8.27e+08  ROI 0.85
Vein-9 (fictional M-type)          score  55.4  promising  metal 1.55e+09 kg  water 3.76e+07 kg  net $1.04e+09  ROI 1.36
Pebble Claim (fictional)           score  53.8  marginal   metal 7.42e+05 kg  water 3.3e+05 kg  net $8.62e+07  ROI 0.15
Far Nickel (fictional)             score  31.1  unviable   metal 3.71e+08 kg  water 0 kg  net $-5.03e+07  ROI -0.03
Speculative economics: illustrative prices/costs, composition unknown until visited.
```

## Como rodar

Zero dependências, só biblioteca padrão. A interface web abre em inglês e oferece EN/PT/ES com a escolha salva em localStorage.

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

## Testes

Os testes cobrem a matemática do núcleo, validações, os dicionários trilíngues da interface (mesmas chaves em EN/PT/ES), o seletor de idioma, os três READMEs linkados e a API HTTP.

```sh
make test
```

## Privacidade

Local-first: o servidor escuta só em 127.0.0.1, não faz requisições externas, sem CDN, telemetria ou contas. Seus dados nunca saem desta máquina.

## Limites honestos

Economia especulativa: preços, taxas de recuperação e custos de missão são premissas ilustrativas, não cotações de mercado nem projeto de missão. A composição real de um asteroide é quase desconhecida até a visita.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
