# M9 — Servidor mínimo y protocolo v0

> WebSocket, partida en memoria, comandos y eventos, consultas de previsualización, reloj en servidor (sin base de datos todavía) y `docs/protocolo.md`.

- Posición en el orden de ejecución: 5 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 26 (M9.01 – M9.26).

## Micromilestones

### M9.01 — Protocolo v0 documentado
- Descripción: Consolidar sobre, mensajes y ejemplos en `docs/protocolo.md`
- Archivos/módulos: docs/protocolo.md
- Dependencias: M3.12
- Criterios de aceptación:
  - cada mensaje de la sección 8.3 tiene un ejemplo JSON
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno (los ejemplos se ejecutan en M9.21)
- Esfuerzo: S

### M9.02 — Esqueleto del módulo de partidas
- Descripción: Paquete `match` con la interfaz `Match`
- Archivos/módulos: server/internal/match/match.go
- Dependencias: M9.01
- Criterios de aceptación:
  - compila y `Match` se puede instanciar con un estado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMatchNuevo
- Esfuerzo: S

### M9.03 — Servidor HTTP con endpoint de salud
- Descripción: `/salud` responde 200
- Archivos/módulos: server/cmd/edades-server/main.go, server/internal/httpapi/health.go
- Dependencias: M9.02
- Criterios de aceptación:
  - `curl localhost:8080/salud` devuelve 200
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSalud
- Esfuerzo: S

### M9.04 — Configuración por flags y entorno
- Descripción: `-modo`, `-addr` y lectura de `GOMEMLIMIT` y `GOMAXPROCS`
- Archivos/módulos: server/internal/config/config.go
- Dependencias: M9.03
- Criterios de aceptación:
  - un modo no válido termina con error claro
  - carga `GOMEMLIMIT` y `GOMAXPROCS` del entorno y permite elegir `-modo` y `-addr`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestConfig
- Esfuerzo: S

### M9.05 — Aceptar conexión WebSocket
- Descripción: Aceptar y cerrar conexiones con `coder/websocket`
- Archivos/módulos: server/internal/match/ws.go
- Dependencias: M9.04
- Criterios de aceptación:
  - un cliente de prueba conecta y se desconecta
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestWSConexion
- Esfuerzo: M

### M9.06 — Sobre y versión de protocolo
- Descripción: Decodificar el sobre y rechazar versiones desconocidas
- Archivos/módulos: server/internal/match/envelope.go
- Dependencias: M9.05
- Criterios de aceptación:
  - una versión no soportada devuelve `VERSION_NO_SOPORTADA`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEnvelope
- Esfuerzo: S

### M9.07 — Límites por conexión
- Descripción: Tamaño máximo de mensaje y mensajes por segundo
- Archivos/módulos: server/internal/match/limits.go
- Dependencias: M9.06
- Criterios de aceptación:
  - superar el límite cierra la conexión
  - tamaño y frecuencia son parámetros del handler; no se inventan umbrales de producción
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestLimites
- Esfuerzo: S

### M9.08 — Ping y pong
- Descripción: Responder `pong` a `ping`
- Archivos/módulos: server/internal/match/ws.go
- Dependencias: M9.07
- Criterios de aceptación:
  - el cliente recibe `pong`
  - conserva el cuerpo de `ping` para asociar la respuesta al latido
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPingPong
- Esfuerzo: S

### M9.09 — Partida en memoria
- Descripción: Crear una partida con N asientos y el estado inicial
- Archivos/módulos: server/internal/match/room.go
- Dependencias: M9.08
- Criterios de aceptación:
  - la sala guarda estado y asientos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSala
- Esfuerzo: S

### M9.10 — Una goroutine por partida
- Descripción: Cola de comandos procesada en serie
- Archivos/módulos: server/internal/match/loop.go
- Dependencias: M9.09
- Criterios de aceptación:
  - 100 comandos concurrentes se aplican en orden
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSerie
- Esfuerzo: M

### M9.11 — Mensaje unirse
- Descripción: Asignar asiento con un token de prueba, sin cuentas todavía
- Archivos/módulos: server/internal/match/join.go
- Dependencias: M9.10
- Criterios de aceptación:
  - el jugador recibe su asiento
  - los tokens de prueba se asocian explícitamente a asientos e IDs; no se crean cuentas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestUnirse
- Esfuerzo: S

### M9.12 — Estado completo
- Descripción: Enviar `estado_completo` con `View(state, jugador)`, identidad por ahora (D-17)
- Archivos/módulos: server/internal/match/view.go
- Dependencias: M9.11
- Criterios de aceptación:
  - el cliente recibe el estado serializado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEstadoCompleto
- Esfuerzo: S

### M9.13 — Registro de comandos
- Descripción: Tabla comando-manejador para añadir comandos sin tocar el servidor
- Archivos/módulos: server/internal/match/registry.go
- Dependencias: M9.12
- Criterios de aceptación:
  - registrar un comando nuevo no cambia el bucle
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRegistry
- Esfuerzo: S

### M9.14 — Mensaje comando y error_comando
- Descripción: Validar `seq` e idempotencia y devolver el error
- Archivos/módulos: server/internal/match/command.go
- Dependencias: M9.13
- Criterios de aceptación:
  - un duplicado devuelve `COMANDO_DUPLICADO`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestComandoDuplicado
- Esfuerzo: M

### M9.15 — Comandos MOVER y FINALIZAR_DIA
- Descripción: Registrar los dos comandos del núcleo
- Archivos/módulos: server/internal/match/commands.go
- Dependencias: M9.14
- Criterios de aceptación:
  - mover por WebSocket cambia el estado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestProtocoloMover
- Esfuerzo: S

### M9.16 — Difusión de eventos
- Descripción: Enviar `eventos` a todos los asientos
- Archivos/módulos: server/internal/match/broadcast.go
- Dependencias: M9.15
- Criterios de aceptación:
  - ambos clientes reciben el mismo evento
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEventosDifusion
- Esfuerzo: S

### M9.17 — Mensaje cambio_turno
- Descripción: Enviar inicio y límite del turno
- Archivos/módulos: server/internal/match/turn.go
- Dependencias: M9.16
- Criterios de aceptación:
  - el mensaje trae `limiteUtc`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCambioTurno
- Esfuerzo: S

### M9.18 — Planificador de reloj único
- Descripción: Un solo planificador con montículo para todos los vencimientos
- Archivos/módulos: server/internal/match/scheduler.go
- Dependencias: M9.17
- Criterios de aceptación:
  - miles de temporizadores usan una goroutine
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPlanificador
- Esfuerzo: M

### M9.19 — Fin de turno por tiempo
- Descripción: Al vencer se ejecuta `Tick` y se emite `cambio_turno`
- Archivos/módulos: server/internal/match/clock.go
- Dependencias: M9.18
- Criterios de aceptación:
  - un turno sin actividad termina a los 60 s simulados
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestFinPorTiempo
- Esfuerzo: M

### M9.20 — Banco de pruebas del protocolo
- Descripción: Ejecutar los ejemplos de `protocolo.md` como fixtures contra el servidor
- Archivos/módulos: server/protocoltest/, docs/protocolo.md
- Dependencias: M9.19
- Criterios de aceptación:
  - todos los ejemplos pasan
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEjemplosProtocolo
- Esfuerzo: M

### M9.21 — Consulta alcance_unidad
- Descripción: Responder casillas alcanzables y coste
- Archivos/módulos: server/internal/match/queries.go
- Dependencias: M9.20
- Criterios de aceptación:
  - la respuesta coincide con `Reachable`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAlcance
- Esfuerzo: S

### M9.22 — Límite de frecuencia de consultas
- Descripción: Límite propio para consultas
- Archivos/módulos: server/internal/match/limits.go
- Dependencias: M9.21
- Criterios de aceptación:
  - superarlo devuelve `LIMITE_DE_FRECUENCIA`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRateConsultas
- Esfuerzo: S

### M9.23 — Caché de consultas
- Descripción: Cachear por unidad y turno e invalidar al cambiar el estado
- Archivos/módulos: server/internal/match/qcache.go
- Dependencias: M9.22
- Criterios de aceptación:
  - una segunda consulta no recalcula
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCacheConsulta
- Esfuerzo: S

### M9.24 — Resincronización
- Descripción: Ante una discrepancia reenviar `estado_completo`
- Archivos/módulos: server/internal/match/resync.go
- Dependencias: M9.23
- Criterios de aceptación:
  - un `seqEstado` desfasado provoca el reenvío
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestResync
- Esfuerzo: S

### M9.25 — Mensajes rendirse y fin_partida
- Descripción: Rendirse termina la partida y notifica
- Archivos/módulos: server/internal/match/end.go
- Dependencias: M9.24
- Criterios de aceptación:
  - ambos clientes reciben `fin_partida`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRendirseWS
- Esfuerzo: S

### M9.26 — Cierre de M9
- Descripción: Lista de comprobación de M9, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M09-servidor-minimo-y-protocolo-v0.md (sección «Abierto al cierre»)
- Dependencias: M9.25
- Criterios de aceptación:
  - Cada micromilestone anterior de M9 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - partida de dos clientes de prueba con reloj
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); ejemplos de protocolo en CI
- Esfuerzo: S

## Abierto al cierre

### Cierre M9.26

- [x] M9.01–M9.25 ejecutados en el orden establecido.
- [x] `TestPartidaDosClientesConReloj`: dos sesiones reciben los cambios de turno; el reloj se prueba con un turno vencido 60 segundos en el tiempo simulado.
- [x] `TestEjemplosProtocolo` valida los ejemplos v0 incluidos en `docs/protocolo.md`.
- [x] `make test` y `scripts/ci.sh` pasan.
- [x] Cada micromilestone se subió a `main`.

### Abierto al cierre

- El ejecutable HTTP todavía expone principalmente salud; M10 debe conectar las salas, el lobby mínimo y los handlers WebSocket al servidor web que se desplegará.
- `unirse` y la asignación de sesiones se prueban en la sala con tokens de prueba, pero aún no forman un flujo WebSocket de lobby completo.
- De las consultas del protocolo, solo `alcance_unidad` está implementada; `objetivos_unidad`, `estimar_daño` y `validar_colocacion` requieren sus reglas y datos correspondientes.
- Los límites de mensajes y consultas son configurables; sus valores operativos siguen pendientes de medición/configuración y no se fijan aquí.
- La vista del estado continúa siendo de identidad según D-17; la visibilidad y niebla de guerra se incorporarán en M8.
- `RENDIRSE` resuelve partidas con un único rival. El comportamiento para más jugadores sigue abierto (P-12).
- Las reglas y catálogos incompletos del original siguen en `/data` y en `docs/pendientes-del-original.md`; no se rellenaron valores del juego.
