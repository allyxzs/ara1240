# ARA 1240 · Gestor de Compras

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1240 Gestor de Compras demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1240 logo" width="96" align="left">

**Mesa de compras azul marino: solicitudes totalizadas, ahorro frente a precios de referencia, niveles de aprobación, riesgo de plazo y concentración de proveedores — privado y sin conexión.**

<br clear="left">

![Página trilingüe](assets/print.png)

## Qué hace

- **Totales y ahorro** por solicitud frente a precios de referencia, con uso del presupuesto.
- **Niveles de aprobación y riesgo de plazo** — automática / gerente / director por valor; urgencia × plazo señala pedidos riesgosos.
- **UI libro azul marino** — filas de mesa de compras, concentración de proveedores e interfaz trilingüe (EN por defecto, PT, ES).

![Gráfico generado por el agente](assets/grafico.svg)

## Ejemplo real (demo determinista)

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

`{"budget":50000,"requests":[...]}`; cada solicitud: `item`, `supplier`, `quantity`, `unitPrice`, `referencePrice`, `leadDays`, `urgency` (1–5), `category`.

```console
$ ./bin/ara1240 review exemplo/requests.json
$ ./bin/ara1240 review exemplo/requests.json --json
```

## Cómo ejecutarlo

Requiere Go 1.22+. Cero dependencias, solo biblioteca estándar.

```console
$ make check
$ ./bin/ara1240 serve
```

Luego abre http://127.0.0.1:12400 — inglés por defecto, selector EN/PT/ES, preferencia guardada en `localStorage`.

## API (solo local)

- `GET /api/health` → `{"ok":true,"agente":"ara1240","porta":12400}`
- `GET /api/demo` → demo input + result
- `POST /api/review` → JSON input as above, returns `{summary, items}`

## Pruebas

```console
$ make check
```

Tests cover the core math/rules, the API, deterministic chart output, and
the trilingual contract: EN/PT/ES dictionaries share the exact same keys,
the selector defaults to English and persists in `localStorage`, and the
three READMEs link to each other.

## Privacidad

Todo corre en tu máquina, solo en `127.0.0.1:12400`: sin cuenta, sin telemetría, sin red externa, sin CDN. Tu entrada nunca sale del ordenador.

## Límites honestos

Límites honestos: aritmética y triaje de las solicitudes que aportas; no hace pedidos, no negocia y no es asesoramiento financiero. Las aprobaciones y pagos siguen la política y los controles de tu organización.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (12xx — Trabajo, Negocios & Producción).
