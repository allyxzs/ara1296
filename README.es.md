<p align="center"><img src="assets/demo.gif" alt="Demo de ARA 1296" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1296" width="120"></p>

# ARA 1296 — Consultor de Pequeñas Tiendas

**Diagnóstico del mostrador para pequeñas tiendas: cuellos de botella ordenados, soluciones sugeridas, ganancia estimada — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1296/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1296 diagnostica pequeñas tiendas a partir de un mes de números que aportas (facturación, margen bruto, costos fijos, visitantes, conversión, ticket medio, días de stock, faltantes, espera en caja, personal, devoluciones, clientes recurrentes). Califica seis áreas de 0–100 — embudo de ventas, margen bruto, costos fijos, stock, atención en caja y fidelidad — contra metas de referencia de pequeñas tiendas, ordena cada cuello de botella (nota < 60) por severidad con una solución concreta y una estimación aproximada de ganancia bruta mensual, y calcula resultado/margen operativo, clientes, facturación por empleado y por visitante.

- Panel oscuro coral de diagnóstico del mostrador: toldo a rayas, estantes, mostrador y fila de caja; haz clic en una tienda para inspeccionarla
- Barras por área, tarjetas de cuellos de botella con prioridad y ganancia estimada por mes
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1296](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1296 demo
./bin/ara1296 diagnose exemplo/lojas.json
./bin/ara1296 grafico assets/grafico.svg
./bin/ara1296 serve   # http://127.0.0.1:12960
make check
```

La CLI acepta `--lang en|pt|es` (ej.: `./bin/ara1296 demo --lang es`).

## Demo determinista

```text
ARA 1296 — Small Shop Consultant (demo, 2026-12-17)
- Papelaria Central  health  46.3  strained  worst stock    op.margin  -15.1%  est. gain/mo 1863.84
    stock→trim_slow_stock
- Atelier Flor       health  53.5  strained  worst stock    op.margin  -16.8%  est. gain/mo 1797.62
    stock→trim_slow_stock
- Loja do Porto      health  64.6  watch     worst service  op.margin   -7.2%  est. gain/mo 262.86
    service→speed_checkout
- Mercado Bairro     health  74.0  watch     worst service  op.margin   -4.0%  est. gain/mo 2537.95
    service→speed_checkout
- Corner Bakery      health  94.4  healthy   worst costs    op.margin   +9.2%  est. gain/mo 0.00
    -
avg health 66.6 · top bottleneck: stock · 11 bottlenecks · total est. gain/mo 6462.27
```

Las estimaciones de ganancia son heurísticas documentadas: embudo +2 p.p. de conversión, margen +2 p.p., costos fijos −5%, mitad de las ventas perdidas por faltantes, atención +3% de facturación, fidelidad +5% de facturación (ganancias de facturación contadas al margen bruto).

## Ejemplo de entrada

Mira [`exemplo/lojas.json`](exemplo/lojas.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1296","porta":12960}` |
| GET | `/api/demo` | diagnóstico de la demo determinista |
| POST | `/api/diagnose` | diagnostica `{"shops":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:12960`, sin conexión, sin telemetría, sin CDN y sin nube. Los números de tu tienda nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es un diagnóstico local a partir de los números que aportas, con metas de referencia ilustrativas y estimaciones aproximadas de ganancia. **No** sustituye a un contador ni a un consultor de negocios, y no es asesoramiento financiero; valida las decisiones con un profesional calificado.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
