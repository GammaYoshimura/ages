# M8 — Visibilidad y niebla de guerra

> Si el original tiene niebla de guerra, el servidor solo envía lo que el jugador ve (condicional).

- Posición en el orden de ejecución: 11 de 23 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 11 (M8.01 – M8.11).

## Micromilestones

### M8.01 — Decidir si existe niebla
- Descripción: Confirmar con el propietario si el original la tiene y registrar la respuesta (P-08)
- Archivos/módulos: docs/decisiones.md, docs/pendientes-del-original.md
- Dependencias: M7.10
- Criterios de aceptación:
  - decisión registrada
  - si no aplica, el resto de M8 se marca como omitido
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M8.02 — Radio de visión en datos
- Descripción: Campo de visión por tipo de unidad y edificio (omitir si no aplica)
- Archivos/módulos: data/schemas/unidades.schema.json
- Dependencias: M8.01
- Criterios de aceptación:
  - el fixture valida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestVisionDatos
- Esfuerzo: S

### M8.03 — Mapa de visibilidad por jugador
- Descripción: `Visible(state, player)` calcula las casillas vistas
- Archivos/módulos: core/rules/vision.go
- Dependencias: M8.02
- Criterios de aceptación:
  - casos de visión fijos del fixture
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestVisible
- Esfuerzo: M

### M8.04 — Casillas exploradas
- Descripción: Memoria de lo ya visto por jugador
- Archivos/módulos: core/model/player.go
- Dependencias: M8.03
- Criterios de aceptación:
  - una casilla explorada permanece marcada
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestExploradas
- Esfuerzo: S

### M8.05 — Vista filtrada por jugador
- Descripción: Sustituir la identidad de `View(state, player)`
- Archivos/módulos: core/rules/view.go
- Dependencias: M8.04
- Criterios de aceptación:
  - la vista omite entidades no visibles
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestViewFiltra
- Esfuerzo: M

### M8.06 — Eventos filtrados
- Descripción: Cada jugador recibe solo los eventos que puede ver
- Archivos/módulos: core/rules/view.go
- Dependencias: M8.05
- Criterios de aceptación:
  - un evento fuera de visión no se envía
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEventosFiltrados
- Esfuerzo: S

### M8.07 — Consultas sin fugas
- Descripción: `alcance_unidad` y `objetivos_unidad` no revelan lo invisible
- Archivos/módulos: server/internal/match/queries.go
- Dependencias: M8.06
- Criterios de aceptación:
  - el objetivo oculto no aparece
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestConsultasSinFuga
- Esfuerzo: S

### M8.08 — Protocolo: estado filtrado
- Descripción: `estado_completo` y `eventos` usan la vista del jugador
- Archivos/módulos: server/internal/match/view.go, docs/protocolo.md
- Dependencias: M8.07
- Criterios de aceptación:
  - cada asiento recibe su vista
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloVista
- Esfuerzo: S

### M8.09 — Cliente web: niebla
- Descripción: Dibujar casillas ocultas y exploradas
- Archivos/módulos: client-web/src/render/fog.ts
- Dependencias: M8.08
- Criterios de aceptación:
  - la niebla se ve en el navegador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del render
- Esfuerzo: M

### M8.10 — Prueba contra fugas
- Descripción: Ningún mensaje al jugador contiene entidades no visibles
- Archivos/módulos: server/internal/match/leak_test.go
- Dependencias: M8.09
- Criterios de aceptación:
  - 100 partidas simuladas sin fugas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAntiFuga
- Esfuerzo: M

### M8.11 — Cierre de M8
- Descripción: Lista de comprobación de M8, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M08-visibilidad-y-niebla-de-guerra.md (sección «Abierto al cierre»)
- Dependencias: M8.10
- Criterios de aceptación:
  - Cada micromilestone anterior de M8 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - decisión de niebla confirmada o M8 marcado como omitido
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); prueba anti-fuga en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
