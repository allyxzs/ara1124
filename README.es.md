<p align="center"><img src="assets/demo.gif" alt="ARA 1124 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1124 logo" width="120"></p>

# ARA 1124 — Plan de Ansiedad

**Un puente gradual para pasos que escribes tú — del más ligero al más difícil, saltos grandes señalados, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1124/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1124 · Plano de Ansiedade (familia ARA 11xx) organiza un plan gradual que defines **tú**: cada paso tiene tu título, dificultad percibida (1–10), apoyo disponible, frecuencia semanal prevista, hecho o no y una nota. El agente ordena del más ligero al más difícil, señala saltos grandes (diferencia de 3+ puntos de dificultad entre pasos consecutivos) y calcula progreso, siguiente paso, sesiones semanales totales/restantes y cobertura de apoyo.

- Puente gradual como héroe: arco con tablones crecientes (rosa = hecho, azul = por hacer, ámbar = salto grande)
- Lista de pasos en escalera, desplazada por dificultad, tarjetas de indicadores con números grandes
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1124](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Go, solo biblioteca estándar. Los pasos de la demo son datos ficticios fijos (fecha de referencia 2026-12-17): una ilustración, no un plan recomendado.

```bash
./bin/ara1124 demo              # --lang en|pt|es
./bin/ara1124 plan exemplo/plano.json
./bin/ara1124 grafico assets/grafico.svg
./bin/ara1124 serve   # http://127.0.0.1:11240
make check
```

## Demo determinista

```text
ARA 1124 — Plan de Ansiedad (demo, 2026-12-17)
1. [ 2/10] Look at the bus route map at home      hecho   3x/week · Sister by phone
2. [ 3/10] Walk to the corner shop alone          hecho   3x/week · Neighbour knows
3. [ 4/10] Wait at the stop for five minutes      por hacer 2x/week · Friend Ana
4. [ 5/10] Ride one bus stop with a friend        por hacer 2x/week · Friend Ana
5. [ 8/10] Take a longer ride across town         por hacer 1x/week · —  ⚠ salto grande +3
progress 40.0% (2/5 done) · next: Wait at the stop for five minutes (difficulty 4) · weekly sessions 11 total / 5 remaining · support on 80.0% of steps · 1 salto grande(s)
```

## Ejemplo de entrada

Consulta [`exemplo/plano.json`](exemplo/plano.json): datos ficticios fijos, totalmente sin conexión. Cada paso: `title`, `difficulty` (1–10), `support`, `weekly_frequency`, `done`, `note`.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1124","porta":11240}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/plan` | organiza `{"steps":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Se ejecuta solo en `127.0.0.1:11240`, sin conexión, sin telemetría, sin CDN y sin nube. Tus pasos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos — léelo, por favor

Esto es **solo organización personal de pasos definidos por ti**. **No** es una prescripción clínica de exposición, **no** diagnostica nada y **no** sustituye a un profesional de salud mental. Los pasos de exposición/afrontamiento deben definirse con orientación profesional. No se promete ningún resultado, y un «salto grande» señalado es solo aritmética sobre tus propias notas de dificultad, no consejo clínico.

Puedes pausar o ajustar tu plan en cualquier momento. **En crisis, o si podrías dañarte o dañar a otros, busca ayuda profesional, una persona de confianza y el servicio de emergencia local de inmediato — en Brasil, CVV 188 es gratuito, 24 horas.**

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
