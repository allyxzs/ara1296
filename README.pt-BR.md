<p align="center"><img src="assets/demo.gif" alt="Demo do ARA 1296" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1296" width="120"></p>

# ARA 1296 — Consultor de Pequenas Lojas

**Diagnóstico do balcão para pequenas lojas: gargalos ranqueados, correções sugeridas, ganho estimado — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1296/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1296 diagnostica pequenas lojas a partir de um mês de números que você fornece (faturamento, margem bruta, custos fixos, visitantes, conversão, ticket médio, dias de estoque, faltas, espera no caixa, equipe, devoluções, clientes recorrentes). Avalia seis áreas de 0–100 — funil de vendas, margem bruta, custos fixos, estoque, atendimento no caixa e fidelidade — contra metas de referência de pequenas lojas, ranqueia cada gargalo (nota < 60) por severidade com uma correção concreta e estimativa aproximada de ganho bruto mensal, e calcula resultado/margem operacional, clientes, faturamento por funcionário e por visitante.

- Painel escuro coral de diagnóstico do balcão: toldo listrado, prateleiras, balcão e fila do caixa; clique numa loja para inspecioná-la
- Barras por área, cartões de gargalo com prioridade e ganho estimado por mês
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1296](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1296 demo
./bin/ara1296 diagnose exemplo/lojas.json
./bin/ara1296 grafico assets/grafico.svg
./bin/ara1296 serve   # http://127.0.0.1:12960
make check
```

A CLI aceita `--lang en|pt|es` (ex.: `./bin/ara1296 demo --lang pt`).

## Demo determinística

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

As estimativas de ganho são heurísticas documentadas: funil +2 p.p. de conversão, margem +2 p.p., custos fixos −5%, metade das vendas perdidas por falta, atendimento +3% de faturamento, fidelidade +5% de faturamento (ganhos de faturamento contados na margem bruta).

## Exemplo de entrada

Veja [`exemplo/lojas.json`](exemplo/lojas.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1296","porta":12960}` |
| GET | `/api/demo` | diagnóstico da demo determinística |
| POST | `/api/diagnose` | diagnostica `{"shops":[...]}` |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:12960`, offline, sem telemetria, sem CDN e sem nuvem. Os números da sua loja nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um diagnóstico local a partir dos números que você fornece, com metas de referência ilustrativas e estimativas aproximadas de ganho. **Não** substitui contador nem consultor de negócios, e não é recomendação financeira; valide decisões com um profissional qualificado.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
