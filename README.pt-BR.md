<p align="center"><img src="assets/demo.gif" alt="ARA 1124 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1124 logo" width="120"></p>

# ARA 1124 — Plano de Ansiedade

**Uma ponte gradual para passos que você mesmo escreve — do mais leve ao mais difícil, saltos grandes sinalizados, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1124/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 1124 · Plano de Ansiedade (família ARA 11xx) organiza um plano gradual que **você** define: cada passo tem seu título, dificuldade percebida (1–10), apoio disponível, frequência semanal pretendida, feito ou não e uma nota. O agente ordena do mais leve ao mais difícil, sinaliza saltos grandes (diferença de 3+ pontos de dificuldade entre passos consecutivos) e calcula progresso, próximo passo, sessões semanais totais/restantes e cobertura de apoio.

- Ponte gradual como herói: arco com tábuas crescentes (rosa = feito, azul = a fazer, âmbar = salto grande)
- Lista de passos em escada, deslocada pela dificuldade, cartões de indicadores com números grandes
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1124](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão. Os passos da demo são dados fictícios fixos (data de referência 2026-12-17) — ilustração, não plano recomendado.

```bash
./bin/ara1124 demo              # --lang en|pt|es
./bin/ara1124 plan exemplo/plano.json
./bin/ara1124 grafico assets/grafico.svg
./bin/ara1124 serve   # http://127.0.0.1:11240
make check
```

## Demo determinística

```text
ARA 1124 — Plano de Ansiedade (demo, 2026-12-17)
1. [ 2/10] Look at the bus route map at home      feito   3x/week · Sister by phone
2. [ 3/10] Walk to the corner shop alone          feito   3x/week · Neighbour knows
3. [ 4/10] Wait at the stop for five minutes      a fazer 2x/week · Friend Ana
4. [ 5/10] Ride one bus stop with a friend        a fazer 2x/week · Friend Ana
5. [ 8/10] Take a longer ride across town         a fazer 1x/week · —  ⚠ salto grande +3
progress 40.0% (2/5 done) · next: Wait at the stop for five minutes (difficulty 4) · weekly sessions 11 total / 5 remaining · support on 80.0% of steps · 1 salto grande(s)
```

## Exemplo de entrada

Veja [`exemplo/plano.json`](exemplo/plano.json) — dados fictícios fixos, totalmente offline. Cada passo: `title`, `difficulty` (1–10), `support`, `weekly_frequency`, `done`, `note`.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1124","porta":11240}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/plan` | organiza `{"steps":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1:11240`, offline, sem telemetria, sem CDN e sem nuvem. Seus passos nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com preferência salva em `localStorage`.

## Limites honestos — leia, por favor

Isto é **só organização pessoal de passos definidos por você**. **Não** é prescrição clínica de exposição, **não** diagnostica nada e **não** substitui profissional de saúde mental. Passos de exposição/enfrentamento devem ser definidos com orientação profissional. Nenhum resultado é prometido, e um "salto grande" sinalizado é só aritmética sobre as suas próprias notas de dificuldade, não conselho clínico.

Você pode pausar ou ajustar o plano a qualquer momento. **Em crise, ou com risco de se machucar ou machucar outros, procure ajuda profissional, uma pessoa de confiança e o serviço de emergência local imediatamente — no Brasil, o CVV 188 é gratuito, 24 horas.**

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
