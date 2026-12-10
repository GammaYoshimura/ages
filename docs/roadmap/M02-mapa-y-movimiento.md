# M2 — Mapa y movimiento

> Tiles, terrenos, Dijkstra, casillas alcanzables, comando `MOVER`.

- Posición en el orden de ejecución: 3 de 23 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 18 (M2.01 – M2.18).

## Micromilestones

### M2.01 — Tipos de terreno desde datos
- Descripción: `TerrainType` cargado de `terrenos.json` con coste, transitable y defensa
- Archivos/módulos: core/model/terrain.go
- Dependencias: M1.17
- Criterios de aceptación:
  - carga el fixture de terrenos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestTerrenoFixture
- Esfuerzo: S

### M2.02 — Grid
- Descripción: Rejilla w×h con acceso por `Pos` y comprobación de límites
- Archivos/módulos: core/world/grid.go
- Dependencias: M2.01
- Criterios de aceptación:
  - `InBounds` y `At` correctos en los bordes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestGridLimites
- Esfuerzo: S

### M2.03 — Vecindad configurable
- Descripción: Vecinos en 4 u 8 direcciones según configuración (P-10)
- Archivos/módulos: core/world/neighbors.go
- Dependencias: M2.02
- Criterios de aceptación:
  - una esquina tiene 2 vecinos con 4 direcciones
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestVecinos
- Esfuerzo: S

### M2.04 — Carga de mapas
- Descripción: Leer un mapa de `/data/mapas` o de fixture a `Grid`
- Archivos/módulos: core/world/loadmap.go
- Dependencias: M2.03
- Criterios de aceptación:
  - el mapa de fixture carga con sus dimensiones y resuelve las casillas usando terrenos ficticios
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCargarMapa
- Esfuerzo: S

### M2.05 — Visor ASCII del mapa
- Descripción: CLI que pinta el mapa en terminal: primer resultado visible
- Archivos/módulos: tools/visor-ascii/main.go, Makefile
- Dependencias: M2.04
- Criterios de aceptación:
  - `make ascii` muestra el mapa de fixture
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRenderASCII (golden file)
- Esfuerzo: M

### M2.06 — Ocupación de casillas
- Descripción: Una casilla tiene un único ocupante: unidad, edificio o ninguno
- Archivos/módulos: core/world/occupancy.go
- Dependencias: M2.05
- Criterios de aceptación:
  - ocupar dos veces devuelve error
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOcupacion
- Esfuerzo: S

### M2.07 — Escenarios de prueba
- Descripción: Helpers para colocar unidades y edificios en un estado
- Archivos/módulos: core/model/scenario.go
- Dependencias: M2.06
- Criterios de aceptación:
  - la unidad aparece en `State.Units` y en su Tile
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAddUnit
- Esfuerzo: S

### M2.08 — Dijkstra con costes
- Descripción: Coste mínimo a las casillas dentro de un presupuesto
- Archivos/módulos: core/world/dijkstra.go
- Dependencias: M2.07
- Criterios de aceptación:
  - casos de coste fijos del fixture
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestDijkstraCostes
- Esfuerzo: M

### M2.09 — Política de paso por unidades
- Descripción: Interfaz `PassPolicy`; por defecto las unidades bloquean (provisional, P-02)
- Archivos/módulos: core/world/passpolicy.go
- Dependencias: M2.08
- Criterios de aceptación:
  - cambiar la política cambia el alcance sin tocar Dijkstra
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPassPolicy
- Esfuerzo: S

### M2.10 — Casillas alcanzables
- Descripción: `Reachable(state, unitID)` con movimiento restante, intransitables y edificios
- Archivos/módulos: core/world/reachable.go
- Dependencias: M2.09
- Criterios de aceptación:
  - excluye casillas bloqueadas y fuera de presupuesto
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestReachable
- Esfuerzo: M

### M2.11 — Reconstrucción de camino
- Descripción: Camino y coste real hasta un destino
- Archivos/módulos: core/world/path.go
- Dependencias: M2.10
- Criterios de aceptación:
  - camino de coste mínimo, con empates resueltos en orden fijo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPathEmpates
- Esfuerzo: S

### M2.12 — Interfaz de comando y Apply
- Descripción: `Apply(state, cmd) (State, []Event, error)` con códigos de error
- Archivos/módulos: core/rules/apply.go, core/events/events.go
- Dependencias: M2.11
- Criterios de aceptación:
  - un comando desconocido devuelve error
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestApplyDesconocido
- Esfuerzo: M

### M2.13 — Validación común de comandos
- Descripción: Turno del jugador, unidad propia y `seq` duplicado
- Archivos/módulos: core/rules/validate.go
- Dependencias: M2.12
- Criterios de aceptación:
  - rechaza con motivo y sin mutar el estado
  - valida turno activo, propiedad de unidad y duplicados de `seq`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestValidacionComun
- Esfuerzo: S

### M2.14 — Comando MOVER
- Descripción: Valida el destino, mueve y descuenta el coste real
- Archivos/módulos: core/rules/mover.go
- Dependencias: M2.13
- Criterios de aceptación:
  - tras mover, la posición y los puntos restantes son correctos
  - el coste usa las direcciones configuradas para la partida; sin configuración válida, se rechaza
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMover
- Esfuerzo: M

### M2.15 — Evento UNIDAD_MOVIDA
- Descripción: Emitir el evento con el camino recorrido
- Archivos/módulos: core/events/events.go, core/rules/mover.go
- Dependencias: M2.14
- Criterios de aceptación:
  - el evento trae origen, destino y camino
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMoverEmiteEvento
- Esfuerzo: S

### M2.16 — Movimiento inválido sin efectos
- Descripción: Un destino no alcanzable no cambia el estado
- Archivos/módulos: core/rules/mover_test.go
- Dependencias: M2.15
- Criterios de aceptación:
  - el hash del estado es idéntico tras el rechazo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMoverInvalido
- Esfuerzo: S

### M2.17 — Mover desde el visor ASCII
- Descripción: `visor-ascii -mover` aplica `MOVER` por consola
- Archivos/módulos: tools/visor-ascii/main.go
- Dependencias: M2.16
- Criterios de aceptación:
  - la demo mueve una unidad y muestra el resultado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestVisorMover
- Esfuerzo: S

### M2.18 — Cierre de M2
- Descripción: Lista de comprobación de M2, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M02-mapa-y-movimiento.md (sección «Abierto al cierre»)
- Dependencias: M2.17
- Criterios de aceptación:
  - Cada micromilestone anterior de M2 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - demo de movimiento en terminal funcionando
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); tests de movimiento sobre todos los fixtures
- Esfuerzo: S

## Abierto al cierre

M2.01–M2.17 completados. `make test` y `scripts/ci.sh` pasan; `make ascii` dibuja el mapa ficticio y `make ascii-mover` aplica `MOVER` y muestra la unidad en el destino.

Queda abierto para los milestones posteriores:

- **P-10:** el original todavía no confirma 4 u 8 direcciones. El núcleo admite ambas como configuración y rechaza mover si falta una válida; no se fijó un valor por defecto.
- **P-02:** el paso por otras unidades sigue con la política provisional que las bloquea.
- **P-01:** los valores originales de terreno y movimiento continúan pendientes en `/data`; los tests y la demo usan únicamente fixtures ficticios.
- El tablero isométrico y la partida web aún no están implementados. Siguen en M10 según el tramo prioritario de [11-roadmap.md](../11-roadmap.md#tramo-prioritario-del-prototipo-web).
