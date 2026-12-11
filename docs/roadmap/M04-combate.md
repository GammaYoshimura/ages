# M4 — Combate

> Tabla de ventajas, factor aleatorio, ataque, muerte de unidades.

- Posición en el orden de ejecución: 7 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 15 (M4.01 – M4.15).

## Micromilestones

### M4.01 — Carga de la tabla de ventajas
- Descripción: Leer `ventajas.json` como matriz atacante-defensor
- Archivos/módulos: core/data/ventajas.go
- Dependencias: M10.23 (despliegue inicial del prototipo)
- Criterios de aceptación:
  - el fixture carga y un tipo desconocido da error
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestVentajasCarga
- Esfuerzo: S

### M4.02 — Fórmula de daño base
- Descripción: Daño base por ventaja y terreno del defensor, con datos ficticios
- Archivos/módulos: core/rules/damage.go
- Dependencias: M4.01
- Criterios de aceptación:
  - casos de daño fijos del fixture
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestDanoBase
- Esfuerzo: M

### M4.03 — Factor aleatorio
- Descripción: Rango del factor leído de datos (P-03) y sorteado con el RNG del estado
- Archivos/módulos: core/data/combat.go, core/rules/damage_factor.go, data/combate.json
- Dependencias: M4.02
- Criterios de aceptación:
  - el factor se sortea uniformemente en `[mínimo, máximo)` y avanza el RNG del estado
  - `/data/combate.json` conserva el rango original como pendiente y el fixture usa valores claramente ficticios
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestFactorAleatorioRango
- Esfuerzo: S

### M4.04 — Rango de ataque
- Descripción: Comprobar el alcance con la métrica configurable y los límites de datos (P-04)
- Archivos/módulos: core/data/combat.go, core/rules/range.go, data/combate.json
- Dependencias: M4.03
- Criterios de aceptación:
  - un objetivo fuera de rango se rechaza
  - configuración faltante o métrica desconocida devuelve error
  - la métrica y los límites originales permanecen pendientes; los tests usan rangos sintéticos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRango
- Esfuerzo: S

### M4.05 — Objetivos atacables
- Descripción: `Targets(state, attackerID, attackRange)` devuelve los IDs de enemigos vivos al alcance, de forma determinista
- Archivos/módulos: core/rules/targets.go
- Dependencias: M4.04
- Criterios de aceptación:
  - no incluye aliados ni objetivos fuera de rango
  - el resultado está ordenado por ID y no muta el estado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestObjetivos
- Esfuerzo: S

### M4.06 — Comando ATACAR
- Descripción: Aplicar el daño calculado por el servidor y consumir una acción al ejecutar `ATACAR`
- Archivos/módulos: core/rules/apply.go, core/rules/attack.go
- Dependencias: M4.05
- Criterios de aceptación:
  - baja la vida del objetivo y la unidad pierde la acción
  - rechaza objetivo aliado, muerto, fuera de rango o atacante sin acciones y no muta el estado al fallar
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAtacar
- Esfuerzo: M

### M4.07 — Evento DAÑO
- Descripción: Emitir el evento con atacante, objetivo y daño
- Archivos/módulos: core/events/events.go, core/rules/apply.go, core/rules/mover.go
- Dependencias: M4.06
- Criterios de aceptación:
  - el evento trae los valores aplicados
  - el JSON del evento no incluye campos irrelevantes de movimiento o turno
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAtacarEventos
- Esfuerzo: S

### M4.08 — Muerte de unidad
- Descripción: Eliminar la unidad sin vida, liberar la casilla y emitir UNIDAD_MUERTA
- Archivos/módulos: core/rules/death.go, core/rules/attack.go, core/events/events.go
- Dependencias: M4.07
- Criterios de aceptación:
  - la casilla queda libre y la unidad desaparece
  - el ataque letal emite DAÑO antes que UNIDAD_MUERTA
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMuerte
- Esfuerzo: S

### M4.09 — Gancho de contraataque
- Descripción: Interfaz `CounterPolicy`, desactivada por defecto (P-04)
- Archivos/módulos: core/rules/counter.go, core/rules/apply.go
- Dependencias: M4.08
- Criterios de aceptación:
  - con la política activa el defensor responde
  - sin política configurada no hay contraataque
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestContraataqueGancho
- Esfuerzo: S

### M4.10 — Gancho de flanqueo
- Descripción: Interfaz `FlankPolicy`, desactivada por defecto (P-04)
- Archivos/módulos: core/rules/flank.go, core/rules/apply.go
- Dependencias: M4.09
- Criterios de aceptación:
  - con la política activa cambia el daño
  - sin política configurada el daño calculado no cambia
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestFlanqueoGancho
- Esfuerzo: S

### M4.11 — Estimación de daño
- Descripción: `EstimateDamage` devuelve el rango mínimo-máximo sin usar el RNG
- Archivos/módulos: core/rules/estimate.go, core/rules/damage_factor.go
- Dependencias: M4.10
- Criterios de aceptación:
  - el daño real siempre cae en el rango estimado en 1000 ataques
  - el estimador no recibe estado ni consume RNG
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEstimacionContenida
- Esfuerzo: M

### M4.12 — Protocolo: consultas de combate
- Descripción: Registrar `objetivos_unidad` y `estimar_daño` en el servidor
- Archivos/módulos: server/internal/match/queries.go, server/internal/lobby/manager.go, server/internal/match/combat_queries_test.go, docs/protocolo.md
- Dependencias: M4.11
- Criterios de aceptación:
  - ambas consultas WebSocket devuelven sus campos e `idConsulta` contra el servidor
  - los datos de demostración están marcados como sintéticos; `/data` mantiene los valores originales pendientes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloObjetivos
- Esfuerzo: M

### M4.13 — Protocolo: comando ATACAR
- Descripción: Registrar `ATACAR` y sus eventos en el registro de comandos
- Archivos/módulos: server/internal/match/commands.go
- Dependencias: M4.12
- Criterios de aceptación:
  - un ATACAR por WebSocket produce DAÑO
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloAtacar
- Esfuerzo: S

### M4.14 — Cliente web: atacar
- Descripción: Pintar objetivos en rojo y mostrar el daño estimado al pasar el cursor
- Archivos/módulos: client-web/src/ui/attack.ts
- Dependencias: M4.13
- Criterios de aceptación:
  - se puede atacar desde el navegador con el servidor local
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del parseo de `respuesta_consulta`
- Esfuerzo: M

### M4.15 — Cierre de M4
- Descripción: Lista de comprobación de M4, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M04-combate.md (sección «Abierto al cierre»)
- Dependencias: M4.14
- Criterios de aceptación:
  - Cada micromilestone anterior de M4 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - partida de prueba atacando desde el navegador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); regresión de determinismo con combate
- Esfuerzo: S

## Abierto al cierre

- M4.01–M4.14 completados en orden; `scripts/ci.sh` quedó en verde tras cada micromilestone.
- M4.13 comprueba el comando `ATACAR` por WebSocket: el servidor calcula el daño, consume el RNG y la acción, ignora el daño aportado por el cliente y emite `DAÑO`/`UNIDAD_MUERTA`.
- M4.14 conecta las consultas y el comando desde el cliente web. El cliente resalta objetivos, muestra la estimación al pasar el cursor y comunica el daño aplicado cuando recibe el evento. El propietario confirma que la selección del objetivo funciona; la animación visual del golpe queda pendiente.
- Los datos de combate del prototipo y sus fixtures son sintéticos. No se han añadido valores originales a `/data`.
- Siguen pendientes P-01, P-03, P-04 y P-09: catálogo de unidades/terrenos, factor aleatorio, métrica y alcance, contraataque, flanqueo y tabla de ventajas. Se mantienen vacíos o `null` en `/data` conforme a [pendientes-del-original.md](../pendientes-del-original.md).
- Contraataque y flanqueo tienen ganchos desactivados hasta disponer de las reglas originales; no se ha supuesto su comportamiento.
- La interfaz muestra el resultado del combate como texto; la animación y los efectos visuales del golpe quedan para un hito de presentación.
