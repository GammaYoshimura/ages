# M15 — Partidas asíncronas y notificaciones push

> Partidas con plazo largo, cola de avisos y envío de push.

- Posición en el orden de ejecución: 17 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 13 (M15.01 – M15.13).

## Micromilestones

### M15.01 — Partidas asíncronas solo en base de datos
- Descripción: Cargarlas bajo demanda al recibir un movimiento (D-08)
- Archivos/módulos: server/internal/match/async.go
- Dependencias: M14.17
- Criterios de aceptación:
  - tras un movimiento la partida se descarga de memoria
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAsincronaBajoDemanda
- Esfuerzo: M

### M15.02 — Plazo largo por turno
- Descripción: Configurable, por ejemplo 24 h
- Archivos/módulos: server/internal/match/async.go, data/modos.json
- Dependencias: M15.01
- Criterios de aceptación:
  - el plazo se aplica a `limite_turno_utc`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPlazoAsincrono
- Esfuerzo: S

### M15.03 — Búsqueda de vencimientos
- Descripción: Localizar turnos vencidos por `(estado, limite_turno_utc)`
- Archivos/módulos: server/internal/store/matches.go
- Dependencias: M15.02
- Criterios de aceptación:
  - devuelve solo los vencidos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestBuscarVencidos
- Esfuerzo: S

### M15.04 — Procesar un vencimiento
- Descripción: Finalizar el turno vencido de una partida dormida
- Archivos/módulos: server/internal/match/async.go
- Dependencias: M15.03
- Criterios de aceptación:
  - el turno avanza sin que el jugador esté conectado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestVencimientoAsincrono
- Esfuerzo: M

### M15.05 — Tabla de dispositivos
- Descripción: Registrar plataforma y token de push
- Archivos/módulos: server/migrations/0005_dispositivos.sql
- Dependencias: M15.04
- Criterios de aceptación:
  - un dispositivo se registra y se desactiva
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestDispositivos
- Esfuerzo: S

### M15.06 — Cola de notificaciones
- Descripción: Tabla `notificaciones_cola` y su repositorio
- Archivos/módulos: server/migrations/0006_notificaciones.sql, server/internal/push/queue.go
- Dependencias: M15.05
- Criterios de aceptación:
  - se encola y se marca como enviada
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestColaNotificaciones
- Esfuerzo: S

### M15.07 — Trabajador de envío
- Descripción: Proceso en segundo plano con límite de envíos por segundo
- Archivos/módulos: server/internal/push/worker.go
- Dependencias: M15.06
- Criterios de aceptación:
  - el ritmo no supera el límite
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestWorkerLimite
- Esfuerzo: M

### M15.08 — Adaptador FCM
- Descripción: Enviar a Android con una interfaz sustituible
- Archivos/módulos: server/internal/push/fcm.go
- Dependencias: M15.07
- Criterios de aceptación:
  - un envío falso y uno real de prueba
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAdaptadorFCM
- Esfuerzo: M

### M15.09 — Adaptador APNs
- Descripción: Enviar a iOS con la misma interfaz
- Archivos/módulos: server/internal/push/apns.go
- Dependencias: M15.08
- Criterios de aceptación:
  - un envío falso de prueba
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAdaptadorAPNs
- Esfuerzo: M

### M15.10 — Preferencias por tipo
- Descripción: El jugador desactiva tipos de aviso
- Archivos/módulos: server/internal/push/prefs.go
- Dependencias: M15.09
- Criterios de aceptación:
  - un tipo desactivado no se envía
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPreferenciasPush
- Esfuerzo: S

### M15.11 — Sin avisos repetitivos
- Descripción: Agrupar y espaciar avisos
- Archivos/módulos: server/internal/push/dedupe.go
- Dependencias: M15.10
- Criterios de aceptación:
  - dos avisos iguales seguidos se reducen a uno
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAntiRepeticion
- Esfuerzo: S

### M15.12 — Tipos de aviso
- Descripción: Es tu turno, partida encontrada e invitación
- Archivos/módulos: server/internal/push/types.go
- Dependencias: M15.11
- Criterios de aceptación:
  - cada evento genera su aviso
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestTiposAviso
- Esfuerzo: S

### M15.13 — Cierre de M15
- Descripción: Lista de comprobación de M15, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M15-partidas-asincronas-y-notificaciones-push.md (sección «Abierto al cierre»)
- Dependencias: M15.12
- Criterios de aceptación:
  - Cada micromilestone anterior de M15 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - partida asíncrona de principio a fin con avisos de prueba
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); pruebas de push en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
