# M5 — Economía y edificios

> Recursos, recolección, construcción, producción, población.

- Posición en el orden de ejecución: 8 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)). M5.01–M5.02 se ejecutan antes de M23; M5.03–M5.21, después.
- Micromilestones: 21 (M5.01 – M5.21).

## Micromilestones

### M5.01 — Recursos del jugador
- Descripción: `Player.Resources` con tipos leídos de `recursos.json` (P-05)
- Archivos/módulos: core/model/player.go, data/schemas/recursos.schema.json
- Dependencias: M4.15
- Criterios de aceptación:
  - sumar y restar recursos con comprobación de saldo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRecursos
- Esfuerzo: S

### M5.02 — Recursos en casillas
- Descripción: Tipo y cantidad de recurso en un Tile
- Archivos/módulos: core/model/tile.go, core/world/loadmap.go, core/testdata/mapas/escenario-ficticio.json
- Dependencias: M5.01
- Criterios de aceptación:
  - cargar un mapa con recursos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestTileRecurso
- Esfuerzo: S

### M5.03 — Comando RECOLECTAR
- Descripción: Unidad adyacente al recurso recoge y consume la acción
- Archivos/módulos: core/rules/recolectar.go
- Dependencias: M5.02, M23.08
- Criterios de aceptación:
  - la unidad recibe el recurso y baja la cantidad de la casilla
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRecolectar
- Esfuerzo: M

### M5.04 — Inventario y depósito
- Descripción: La unidad deposita en un edificio aceptador (P-13)
- Archivos/módulos: core/rules/deposito.go
- Dependencias: M5.03
- Criterios de aceptación:
  - al depositar sube el recurso del jugador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestDeposito
- Esfuerzo: M

### M5.05 — Agotamiento de recursos
- Descripción: La casilla agotada queda vacía y emite RECURSO_AGOTADO
- Archivos/módulos: core/rules/recolectar.go
- Dependencias: M5.04
- Criterios de aceptación:
  - el evento se emite una sola vez
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRecursoAgotado
- Esfuerzo: S

### M5.06 — Datos de edificios
- Descripción: Esquema y fixture de `edificios.json`: huella, vida, coste y tiempo
- Archivos/módulos: data/schemas/edificios.schema.json, core/testdata/edificios.json
- Dependencias: M5.05
- Criterios de aceptación:
  - el fixture valida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEdificiosFixture
- Esfuerzo: S

### M5.07 — Huella de edificios
- Descripción: Un edificio ocupa varias casillas
- Archivos/módulos: core/world/footprint.go
- Dependencias: M5.06
- Criterios de aceptación:
  - las casillas de la huella quedan ocupadas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestHuella
- Esfuerzo: S

### M5.08 — Validar colocación
- Descripción: Casillas libres, edad requerida y recursos suficientes
- Archivos/módulos: core/rules/placement.go
- Dependencias: M5.07
- Criterios de aceptación:
  - devuelve el motivo exacto del rechazo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestValidarColocacion
- Esfuerzo: M

### M5.09 — Comando CONSTRUIR
- Descripción: Cobra el coste y crea el edificio en construcción
- Archivos/módulos: core/rules/construir.go
- Dependencias: M5.08
- Criterios de aceptación:
  - el edificio aparece en construcción y los recursos bajan
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestConstruir
- Esfuerzo: M

### M5.10 — Progreso de construcción
- Descripción: Avanza en el gancho de inicio de turno con regla parametrizada
- Archivos/módulos: core/rules/build_progress.go
- Dependencias: M5.09
- Criterios de aceptación:
  - el edificio pasa a completo en el turno indicado por los datos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProgresoConstruccion
- Esfuerzo: S

### M5.11 — Población
- Descripción: Tope y uso de población
- Archivos/módulos: core/rules/population.go
- Dependencias: M5.10
- Criterios de aceptación:
  - no se produce por encima del tope
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPoblacion
- Esfuerzo: S

### M5.12 — Cola de producción
- Descripción: Encolar sin superar el máximo
- Archivos/módulos: core/rules/queue.go
- Dependencias: M5.11
- Criterios de aceptación:
  - una cola llena rechaza
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCola
- Esfuerzo: S

### M5.13 — Comando PRODUCIR
- Descripción: Cobra y encola la unidad
- Archivos/módulos: core/rules/producir.go
- Dependencias: M5.12
- Criterios de aceptación:
  - los recursos bajan y la cola crece
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProducir
- Esfuerzo: M

### M5.14 — Avance de producción
- Descripción: La unidad aparece en una casilla libre adyacente al terminar
- Archivos/módulos: core/rules/production_progress.go
- Dependencias: M5.13
- Criterios de aceptación:
  - aparece la unidad con sus estadísticas del dato
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProduccionAvanza
- Esfuerzo: M

### M5.15 — Salida bloqueada
- Descripción: Sin casilla libre la unidad espera en la cola
- Archivos/módulos: core/rules/production_progress.go
- Dependencias: M5.14
- Criterios de aceptación:
  - la unidad sale cuando se libera una casilla
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSalidaBloqueada
- Esfuerzo: S

### M5.16 — Destrucción de edificios
- Descripción: Con vida 0 el edificio se destruye y libera su huella
- Archivos/módulos: core/rules/death.go
- Dependencias: M5.15
- Criterios de aceptación:
  - la huella queda libre y se emite EDIFICIO_DESTRUIDO
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestDestruirEdificio
- Esfuerzo: S

### M5.17 — Protocolo: validar colocación
- Descripción: Registrar la consulta `validar_colocacion`
- Archivos/módulos: server/internal/match/queries.go, docs/protocolo.md
- Dependencias: M5.16
- Criterios de aceptación:
  - los ejemplos del protocolo pasan
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloColocacion
- Esfuerzo: S

### M5.18 — Protocolo: comandos de economía
- Descripción: Registrar RECOLECTAR, CONSTRUIR y PRODUCIR
- Archivos/módulos: server/internal/match/commands.go
- Dependencias: M5.17
- Criterios de aceptación:
  - los tres comandos funcionan por WebSocket
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloEconomia
- Esfuerzo: M

### M5.19 — Cliente web: recursos y panel de edificio
- Descripción: Mostrar recursos del jugador y el panel de un edificio
- Archivos/módulos: client-web/src/ui/economy.ts
- Dependencias: M5.18
- Criterios de aceptación:
  - se ven los recursos y la cola de producción
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del panel
- Esfuerzo: M

### M5.20 — Cliente web: construir y producir
- Descripción: Colocar edificios con previsualización y encolar unidades
- Archivos/módulos: client-web/src/ui/build.ts
- Dependencias: M5.19
- Criterios de aceptación:
  - se puede construir y producir desde el navegador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de la colocación
- Esfuerzo: M

### M5.21 — Cierre de M5
- Descripción: Lista de comprobación de M5, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M05-economia-y-edificios.md (sección «Abierto al cierre»)
- Dependencias: M5.20
- Criterios de aceptación:
  - Cada micromilestone anterior de M5 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - partida de prueba recolectando, construyendo y produciendo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); regresión de determinismo con economía
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
