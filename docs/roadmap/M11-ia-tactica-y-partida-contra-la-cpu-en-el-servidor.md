# M11 — IA táctica y partida contra la CPU en el servidor

> Capa táctica de la CPU y partida contra ella alojada en el servidor.

- Posición en el orden de ejecución: 12 de 23 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 13 (M11.01 – M11.13).

## Micromilestones

### M11.01 — Interfaz de jugador de IA
- Descripción: `Decide(view) []Command` sobre la vista del jugador
- Archivos/módulos: core/ai/ai.go
- Dependencias: M8.11
- Criterios de aceptación:
  - una IA de prueba termina su turno con FINALIZAR_DIA
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestIAInterfaz
- Esfuerzo: S

### M11.02 — Adaptador a comandos públicos
- Descripción: La IA usa solo comandos que también puede enviar un humano
- Archivos/módulos: core/ai/adapter.go
- Dependencias: M11.01
- Criterios de aceptación:
  - un comando ilegal de la IA se rechaza como el de un humano
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestIASoloComandosPublicos
- Esfuerzo: S

### M11.03 — Mapa de amenaza
- Descripción: Daño potencial que puede recibir cada casilla
- Archivos/módulos: core/ai/threat.go
- Dependencias: M11.02
- Criterios de aceptación:
  - casos de amenaza fijos del fixture
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMapaAmenaza
- Esfuerzo: M

### M11.04 — Puntuación de pares casilla-acción
- Descripción: Daño esperado, bono por matar, amenaza, terreno y cercanía
- Archivos/módulos: core/ai/score.go
- Dependencias: M11.03
- Criterios de aceptación:
  - la mejor acción de un caso conocido es la esperada
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPuntuacion
- Esfuerzo: M

### M11.05 — Pesos configurables
- Descripción: Pesos de la puntuación leídos de datos
- Archivos/módulos: data/ia.json, core/ai/weights.go
- Dependencias: M11.04
- Criterios de aceptación:
  - cambiar un peso cambia la decisión
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPesos
- Esfuerzo: S

### M11.06 — Orden de unidades
- Descripción: Primero las que pueden eliminar algo
- Archivos/módulos: core/ai/order.go
- Dependencias: M11.05
- Criterios de aceptación:
  - la unidad que mata va primero
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestOrdenUnidades
- Esfuerzo: S

### M11.07 — Bucle táctico
- Descripción: Ejecutar la mejor acción y pasar a la siguiente unidad
- Archivos/módulos: core/ai/tactical.go
- Dependencias: M11.06
- Criterios de aceptación:
  - todas las unidades se procesan una vez
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestBucleTactico
- Esfuerzo: M

### M11.08 — Presupuesto de cómputo
- Descripción: Tope por turno de IA y degradación a búsqueda simple
- Archivos/módulos: core/ai/budget.go
- Dependencias: M11.07
- Criterios de aceptación:
  - superar el tope degrada sin bloquear
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPresupuestoIA
- Esfuerzo: M

### M11.09 — Pool de workers con tope
- Descripción: Ejecutar la IA con 1-2 workers concurrentes
- Archivos/módulos: server/internal/bots/pool.go
- Dependencias: M11.08
- Criterios de aceptación:
  - no se superan los workers configurados
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPoolTope
- Esfuerzo: S

### M11.10 — Asiento de CPU en el servidor
- Descripción: Una partida contra la CPU declarada en una sala
- Archivos/módulos: server/internal/match/cpu.go
- Dependencias: M11.09
- Criterios de aceptación:
  - la CPU juega y termina turnos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPartidaCPU
- Esfuerzo: M

### M11.11 — Cliente web: partida contra CPU
- Descripción: Botón que crea una partida contra la CPU
- Archivos/módulos: client-web/src/ui/lobby.ts
- Dependencias: M11.10
- Criterios de aceptación:
  - se puede jugar contra la CPU desde el navegador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del flujo
- Esfuerzo: S

### M11.12 — Humo IA contra IA
- Descripción: Dos IA juegan una partida entera en CI
- Archivos/módulos: tools/simulador-ia/main.go, Makefile
- Dependencias: M11.11
- Criterios de aceptación:
  - la partida termina sin errores ni bloqueos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestHumoIAvsIA
- Esfuerzo: M

### M11.13 — Cierre de M11
- Descripción: Lista de comprobación de M11, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M11-ia-tactica-y-partida-contra-la-cpu-en-el-servidor.md (sección «Abierto al cierre»)
- Dependencias: M11.12
- Criterios de aceptación:
  - Cada micromilestone anterior de M11 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - tiempo de decisión de la IA por debajo del objetivo de 1 s
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); humo IA contra IA en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
