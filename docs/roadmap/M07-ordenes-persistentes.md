# M7 — Órdenes persistentes

> Recolectar y depositar, construir hasta terminar, mantener posición.

- Posición en el orden de ejecución: 10 de 23 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 10 (M7.01 – M7.10).

## Micromilestones

### M7.01 — Órdenes permitidas por tipo
- Descripción: Campo `ordenesPermitidas` en `unidades.json`
- Archivos/módulos: data/schemas/unidades.schema.json
- Dependencias: M6.10
- Criterios de aceptación:
  - una orden no permitida se rechaza
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenesPermitidas
- Esfuerzo: S

### M7.02 — Comando ORDEN_PERSISTENTE
- Descripción: Validar y guardar la orden en la unidad
- Archivos/módulos: core/rules/orden.go
- Dependencias: M7.01
- Criterios de aceptación:
  - la unidad guarda la orden
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenPersistente
- Esfuerzo: S

### M7.03 — Orden mantener posición
- Descripción: La unidad no se mueve y conserva la acción
- Archivos/módulos: core/rules/orders/hold.go
- Dependencias: M7.02
- Criterios de aceptación:
  - no se genera movimiento
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenMantener
- Esfuerzo: S

### M7.04 — Orden recolectar y depositar
- Descripción: Ciclo de recolectar, ir al depósito y volver
- Archivos/módulos: core/rules/orders/gather.go
- Dependencias: M7.03
- Criterios de aceptación:
  - tras varios turnos sube el recurso
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenRecolectar
- Esfuerzo: M

### M7.05 — Orden construir hasta terminar
- Descripción: Construye cada turno hasta completar el edificio
- Archivos/módulos: core/rules/orders/build.go
- Dependencias: M7.04
- Criterios de aceptación:
  - el edificio se completa y la orden termina
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenConstruir
- Esfuerzo: M

### M7.06 — Ejecución al inicio del turno
- Descripción: Ganchos que ejecutan las órdenes del dueño antes de que corra el reloj
- Archivos/módulos: core/rules/orders/run.go
- Dependencias: M7.05
- Criterios de aceptación:
  - orden estable por id de unidad
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenesEjecucion
- Esfuerzo: M

### M7.07 — Cancelación automática
- Descripción: La orden se cancela cuando deja de ser posible
- Archivos/módulos: core/rules/orders/cancel.go
- Dependencias: M7.06
- Criterios de aceptación:
  - se emite ORDEN_CANCELADA con el motivo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenCancelada
- Esfuerzo: S

### M7.08 — Eventos de órdenes
- Descripción: Eventos para animar lo que hizo cada orden
- Archivos/módulos: core/events/events.go
- Dependencias: M7.07
- Criterios de aceptación:
  - cada paso de una orden emite su evento
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenEventos
- Esfuerzo: S

### M7.09 — Protocolo y cliente: asignar órdenes
- Descripción: Registrar el comando y añadir el menú de órdenes
- Archivos/módulos: server/internal/match/commands.go, client-web/src/ui/orders.ts
- Dependencias: M7.08
- Criterios de aceptación:
  - se asigna una orden desde el navegador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloOrden
- Esfuerzo: M

### M7.10 — Cierre de M7
- Descripción: Lista de comprobación de M7, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M07-ordenes-persistentes.md (sección «Abierto al cierre»)
- Dependencias: M7.09
- Criterios de aceptación:
  - Cada micromilestone anterior de M7 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - partida con órdenes sin intervención del jugador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); regresión de determinismo con órdenes
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
