# M17 — Simulador IA contra IA y ajuste de balance

> Herramienta fuera de línea para medir y ajustar el balance con datos.

- Posición en el orden de ejecución: 19 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 10 (M17.01 – M17.10).

## Micromilestones

### M17.01 — Ejecutar N partidas con semillas
- Descripción: Lanzar partidas en paralelo con semillas distintas
- Archivos/módulos: tools/simulador-ia/runner.go
- Dependencias: M16.15
- Criterios de aceptación:
  - N partidas terminan con semillas reproducibles
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRunnerSemillas
- Esfuerzo: M

### M17.02 — Estadísticas por partida
- Descripción: Duración, ganador, unidades producidas y bajas
- Archivos/módulos: tools/simulador-ia/stats.go
- Dependencias: M17.01
- Criterios de aceptación:
  - un CSV por ejecución
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEstadisticasPartida
- Esfuerzo: S

### M17.03 — Informe de resultados
- Descripción: Informe en Markdown y CSV
- Archivos/módulos: tools/simulador-ia/report.go
- Dependencias: M17.02
- Criterios de aceptación:
  - el informe incluye tasa de victoria por jugador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestInforme
- Esfuerzo: S

### M17.04 — Detección de partidas atascadas
- Descripción: Detectar bucles y partidas que no terminan
- Archivos/módulos: tools/simulador-ia/stuck.go
- Dependencias: M17.03
- Criterios de aceptación:
  - una partida sin progreso se aborta y se informa
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAtasco
- Esfuerzo: S

### M17.05 — Métricas de balance
- Descripción: Tasa de victoria por unidad y composición
- Archivos/módulos: tools/simulador-ia/balance.go
- Dependencias: M17.04
- Criterios de aceptación:
  - las métricas salen del informe
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMetricasBalance
- Esfuerzo: M

### M17.06 — Barrido de parámetros
- Descripción: Variar valores de `/data` y comparar resultados
- Archivos/módulos: tools/simulador-ia/sweep.go
- Dependencias: M17.05
- Criterios de aceptación:
  - el barrido cambia una sola variable por ejecución
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestBarrido
- Esfuerzo: M

### M17.07 — Informe de composiciones
- Descripción: Qué composiciones ganan más
- Archivos/módulos: tools/simulador-ia/report.go
- Dependencias: M17.06
- Criterios de aceptación:
  - el informe lista las composiciones
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestInformeComposiciones
- Esfuerzo: S

### M17.08 — Límites de recursos
- Descripción: La herramienta nunca se ejecuta en producción y limita CPU y memoria
- Archivos/módulos: tools/simulador-ia/main.go
- Dependencias: M17.07
- Criterios de aceptación:
  - rechaza ejecutarse con el modo producción
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSimuladorNoProd
- Esfuerzo: S

### M17.09 — Humo en cada cambio de reglas
- Descripción: Lanzar una tanda corta en CI
- Archivos/módulos: scripts/ci.sh
- Dependencias: M17.08
- Criterios de aceptación:
  - la CI falla si una partida no termina
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M17.10 — Cierre de M17
- Descripción: Lista de comprobación de M17, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M17-simulador-ia-contra-ia-y-ajuste-de-balance.md (sección «Abierto al cierre»)
- Dependencias: M17.09
- Criterios de aceptación:
  - Cada micromilestone anterior de M17 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - informe de balance de referencia guardado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); humo en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
