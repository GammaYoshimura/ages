# M3 — Ciclo de turno y reloj en el núcleo

> Turnos, `FINALIZAR_DIA`, restauración de puntos, límite de tiempo simulado.

- Posición en el orden de ejecución: 4 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 12 (M3.01 – M3.12).

## Micromilestones

### M3.01 — Jugador activo y orden de turnos
- Descripción: `siguienteJugador` rota entre N jugadores
- Archivos/módulos: core/rules/turn.go
- Dependencias: M2.18
- Criterios de aceptación:
  - con 3 jugadores la rotación es 0, 1, 2, 0
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSiguienteJugador
- Esfuerzo: S

### M3.02 — Comando FINALIZAR_DIA
- Descripción: Termina el turno y pasa al siguiente jugador
- Archivos/módulos: core/rules/finalizar.go
- Dependencias: M3.01
- Criterios de aceptación:
  - cambia `jugadorActivo` y emite CAMBIO_TURNO
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestFinalizarDia
- Esfuerzo: S

### M3.03 — Contador de días
- Descripción: Incrementar `turno` según la regla de P-15 (parametrizada)
- Archivos/módulos: core/rules/turn.go
- Dependencias: M3.02
- Criterios de aceptación:
  - el contador sube cuando corresponde
  - soporta los modos parametrizados por jugador y por ronda sin elegir P-15
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestContadorDia
- Esfuerzo: S

### M3.04 — Restauración al inicio del turno
- Descripción: Restaurar movimiento y acciones del jugador entrante
- Archivos/módulos: core/rules/startturn.go
- Dependencias: M3.03
- Criterios de aceptación:
  - al comenzar el turno propio, movimiento y acciones vuelven a los máximos configurados
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRestauracion
- Esfuerzo: S

### M3.05 — Ganchos de inicio de turno
- Descripción: Lista ordenada de pasos (producción, construcción, órdenes), vacía por ahora
- Archivos/módulos: core/rules/hooks.go
- Dependencias: M3.04
- Criterios de aceptación:
  - el orden de ejecución es determinista
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestHooksOrden
- Esfuerzo: S

### M3.06 — Límite de turno en el estado
- Descripción: `limiteTurnoMs` en config y `limiteTurnoUTC` en el estado
- Archivos/módulos: core/model/state.go
- Dependencias: M3.05
- Criterios de aceptación:
  - el límite se fija al empezar el turno con la hora que recibe el núcleo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestLimiteTurno
- Esfuerzo: S

### M3.07 — Expiración por tiempo
- Descripción: `Tick(state, ahoraMs)` ejecuta FINALIZAR_DIA al vencer, sin leer el reloj del sistema
- Archivos/módulos: core/rules/tick.go
- Dependencias: M3.06
- Criterios de aceptación:
  - al llegar al límite se finaliza el turno solo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestExpiracion
- Esfuerzo: M

### M3.08 — Rechazo tras vencer
- Descripción: Los comandos con `ahoraMs` mayor o igual al límite se rechazan
- Archivos/módulos: core/rules/validate.go
- Dependencias: M3.07
- Criterios de aceptación:
  - devuelve el error `TIEMPO_AGOTADO`
  - al existir vencimiento en el estado, `Apply` exige el instante inyectado por el servidor
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRechazoTrasVencer
- Esfuerzo: S

### M3.09 — Fin de partida con gancho
- Descripción: `fase: fin` y evento FIN_PARTIDA con condición enchufable (P-07)
- Archivos/módulos: core/rules/victory.go
- Dependencias: M3.08
- Criterios de aceptación:
  - el gancho de prueba termina la partida
  - el núcleo no fija una condición concreta mientras P-07 siga pendiente
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestFinPartidaGancho
- Esfuerzo: S

### M3.10 — Comando RENDIRSE
- Descripción: El jugador se rinde y gana el rival
- Archivos/módulos: core/rules/rendirse.go
- Dependencias: M3.09
- Criterios de aceptación:
  - con un único rival, termina la partida y lo declara ganador; no decide resultados ambiguos con varios rivales
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRendirse
- Esfuerzo: S

### M3.11 — Test de determinismo base
- Descripción: Misma semilla y mismos comandos dan el mismo hash de estado
- Archivos/módulos: core/rules/determinism_test.go
- Dependencias: M3.10
- Criterios de aceptación:
  - 100 repeticiones del mismo escenario y comandos producen el mismo hash
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestDeterminismo
- Esfuerzo: S

### M3.12 — Cierre de M3
- Descripción: Lista de comprobación de M3, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M03-ciclo-de-turno-y-reloj-en-el-nucleo.md (sección «Abierto al cierre»)
- Dependencias: M3.11
- Criterios de aceptación:
  - Cada micromilestone anterior de M3 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - determinismo comprobado en CI
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`)
- Esfuerzo: S

## Abierto al cierre

M3.01–M3.11 completados. `make test` y `scripts/ci.sh` pasan. `TestDeterminismo` compara 100 hashes de instantáneas de la misma secuencia.

Pendiente para los milestones posteriores:

- **P-15:** sigue sin decidirse si el original cuenta días por jugador o por ronda. Ambos modos están implementados en la configuración.
- **P-07:** las condiciones originales de victoria siguen pendientes; M3 ofrece un gancho y no activa ninguna regla concreta por defecto.
- **P-12:** se desconoce el número original de jugadores. `RENDIRSE` resuelve partidas con un único rival y rechaza los casos ambiguos.
- El servidor de M9 debe inyectar la hora Unix en milisegundos en cada comando y fijar el primer vencimiento al iniciar la partida. El núcleo no lee el reloj del sistema.
- El límite por defecto documentado es 60 segundos; otras variantes, incluidos turnos asíncronos, requieren que la configuración del servidor indique su duración.
