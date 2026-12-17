# ARA 1240 · Gestor de Compras

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1240 Gestor de Compras demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1240 logo" width="96" align="left">

**Mesa de compras azul-marinho: pedidos totalizados, economia contra preços de referência, alçadas de aprovação, risco de prazo e concentração de fornecedores — privado e offline.**

<br clear="left">

![Página trilíngue](assets/print.png)

## O que faz

- **Totais e economia** por pedido contra preços de referência, com uso do orçamento.
- **Alçadas e risco de prazo** — automática / gerente / diretor por valor; urgência × prazo sinaliza pedidos arriscados.
- **UI livro azul-marinho** — linhas de mesa de compras, concentração de fornecedores e interface trilíngue (EN padrão, PT, ES).

![Gráfico gerado pelo agente](assets/grafico.svg)

## Exemplo real (demo determinística)

```console
$ ./bin/ara1240 demo
ARA 1240 · Purchasing Manager — demo (fictional requests, 2026-12-17)
Requests: 7 · Total spend: $28380 · Savings vs ref: $3860 · Budget used: 56.76% · High risk: 3 · Top supplier: VoltEdge (40.2%)
  PLC module             VoltEdge     total $   11400  savings $   1400  lead 28d  director  risk high
  Hydraulic hose set     NordParts    total $    5120  savings $    640  lead 24d  manager  risk high
  Cutting inserts        ToolWorks    total $    3600  savings $    800  lead 7d  manager  risk low
  Bearing kit 6205       NordParts    total $    3400  savings $   1000  lead 12d  manager  risk medium
  Torque wrench          ToolWorks    total $    2520  savings $   -180  lead 15d  manager  risk high
  Safety gloves (box)    SafeSupply   total $    1440  savings $      0  lead 5d  manager  risk low
  Office paper A4        PaperCo      total $     900  savings $    200  lead 3d  auto  risk low
```

## Entrada

`{"budget":50000,"requests":[...]}`; cada pedido: `item`, `supplier`, `quantity`, `unitPrice`, `referencePrice`, `leadDays`, `urgency` (1–5), `category`.

```console
$ ./bin/ara1240 review exemplo/requests.json
$ ./bin/ara1240 review exemplo/requests.json --json
```

## Como rodar

Requer Go 1.22+. Zero dependências, só biblioteca padrão.

```console
$ make check
$ ./bin/ara1240 serve
```

Depois abra http://127.0.0.1:12400 — inglês por padrão, seletor EN/PT/ES, preferência salva em `localStorage`.

## API (só local)

- `GET /api/health` → `{"ok":true,"agente":"ara1240","porta":12400}`
- `GET /api/demo` → demo input + result
- `POST /api/review` → JSON input as above, returns `{summary, items}`

## Testes

```console
$ make check
```

Tests cover the core math/rules, the API, deterministic chart output, and
the trilingual contract: EN/PT/ES dictionaries share the exact same keys,
the selector defaults to English and persists in `localStorage`, and the
three READMEs link to each other.

## Privacidade

Tudo roda na sua máquina, só em `127.0.0.1:12400`: sem conta, sem telemetria, sem rede externa, sem CDN. Sua entrada nunca sai do computador.

## Limites honestos

Limites honestos: aritmética e triagem dos pedidos que você fornece; não faz pedidos, não negocia e não é aconselhamento financeiro. Aprovações e pagamentos seguem a política e os controles da sua organização.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (12xx — Trabalho, Negócios & Produção).
