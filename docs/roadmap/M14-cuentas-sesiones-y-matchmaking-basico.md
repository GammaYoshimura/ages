# M14 — Cuentas, sesiones y matchmaking básico

> Invitado, ranking, colas por modo, enlaces de invitación.

- Posición en el orden de ejecución: 16 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 17 (M14.01 – M14.17).

## Micromilestones

### M14.01 — Tablas de cuentas
- Descripción: Completar `usuarios` y crear `credenciales_externas`
- Archivos/módulos: server/migrations/0003_cuentas.sql
- Dependencias: M13.19
- Criterios de aceptación:
  - la migración aplica y revierte
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMigracion0003
- Esfuerzo: S

### M14.02 — Invitado por dispositivo
- Descripción: Crear un invitado a partir de un identificador de dispositivo
- Archivos/módulos: server/internal/lobby/guest.go
- Dependencias: M14.01
- Criterios de aceptación:
  - el mismo dispositivo recupera su invitado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestInvitado
- Esfuerzo: S

### M14.03 — Tokens de sesión firmados
- Descripción: Emitir y verificar tokens con caducidad
- Archivos/módulos: server/internal/lobby/session.go
- Dependencias: M14.02
- Criterios de aceptación:
  - un token manipulado o caducado se rechaza
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSesionTokens
- Esfuerzo: M

### M14.04 — Límite de intentos
- Descripción: Limitar intentos de acceso por origen
- Archivos/módulos: server/internal/lobby/ratelimit.go
- Dependencias: M14.03
- Criterios de aceptación:
  - superar el límite devuelve error
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestLimiteIntentos
- Esfuerzo: S

### M14.05 — Conversión a cuenta con correo
- Descripción: Convertir un invitado conservando su historial
- Archivos/módulos: server/internal/lobby/account.go
- Dependencias: M14.04
- Criterios de aceptación:
  - el historial se mantiene
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestConversionCuenta
- Esfuerzo: M

### M14.06 — Credenciales externas
- Descripción: Estructura para Google y Apple
- Archivos/módulos: server/internal/lobby/external.go
- Dependencias: M14.05
- Criterios de aceptación:
  - se vincula una credencial a un usuario
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCredencialesExternas
- Esfuerzo: S

### M14.07 — Ranking tipo Elo
- Descripción: Tabla `ranking` y actualización por resultado
- Archivos/módulos: server/internal/lobby/ranking.go
- Dependencias: M14.06
- Criterios de aceptación:
  - casos de actualización fijos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRanking
- Esfuerzo: M

### M14.08 — Cola por modo
- Descripción: Colas de normal, relámpago y asíncrona
- Archivos/módulos: server/internal/lobby/queue.go
- Dependencias: M14.07
- Criterios de aceptación:
  - cada modo tiene su cola
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestColaPorModo
- Esfuerzo: S

### M14.09 — Emparejamiento por ranking
- Descripción: Ventana de ranking que crece con la espera
- Archivos/módulos: server/internal/lobby/matchmaker.go
- Dependencias: M14.08
- Criterios de aceptación:
  - dos jugadores cercanos se emparejan
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEmparejamiento
- Esfuerzo: M

### M14.10 — Espera máxima y relleno provisional
- Descripción: Pasado el plazo el asiento lo ocupa la CPU declarada hasta M16
- Archivos/módulos: server/internal/lobby/matchmaker.go
- Dependencias: M14.09
- Criterios de aceptación:
  - tras la espera se crea la partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEsperaMaxima
- Esfuerzo: S

### M14.11 — Enlaces de invitación
- Descripción: Crear y canjear un enlace compartible
- Archivos/módulos: server/internal/lobby/invite.go
- Dependencias: M14.10
- Criterios de aceptación:
  - el enlace une a dos amigos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestInvitacion
- Esfuerzo: M

### M14.12 — Parámetros de los modos
- Descripción: Límite del reloj por modo (60 s, relámpago, plazo asíncrono)
- Archivos/módulos: data/modos.json, server/internal/lobby/modes.go
- Dependencias: M14.11
- Criterios de aceptación:
  - cada modo fija `limiteTurnoMs`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestModos
- Esfuerzo: S

### M14.13 — API REST del lobby
- Descripción: Endpoints de sesión, cola e invitación
- Archivos/módulos: server/internal/lobby/api.go, docs/lobby-api.md
- Dependencias: M14.12
- Criterios de aceptación:
  - los endpoints responden según el documento
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAPILobby
- Esfuerzo: M

### M14.14 — Protección contra reconexiones masivas
- Descripción: Limitar reconexiones por origen y por cuenta
- Archivos/módulos: server/internal/lobby/ratelimit.go
- Dependencias: M14.13
- Criterios de aceptación:
  - una ráfaga se frena
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestReconexionMasiva
- Esfuerzo: S

### M14.15 — Reportes y bloqueos
- Descripción: Tablas y endpoints básicos
- Archivos/módulos: server/migrations/0004_reportes.sql, server/internal/lobby/reports.go
- Dependencias: M14.14
- Criterios de aceptación:
  - un bloqueo impide emparejar con ese jugador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestBloqueos
- Esfuerzo: M

### M14.16 — Cliente web: invitado y cola
- Descripción: Entrar como invitado y pedir partida
- Archivos/módulos: client-web/src/ui/lobby.ts
- Dependencias: M14.15
- Criterios de aceptación:
  - dos navegadores se emparejan
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del flujo
- Esfuerzo: M

### M14.17 — Cierre de M14
- Descripción: Lista de comprobación de M14, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M14-cuentas-sesiones-y-matchmaking-basico.md (sección «Abierto al cierre»)
- Dependencias: M14.16
- Criterios de aceptación:
  - Cada micromilestone anterior de M14 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - emparejamiento entre dos personas sin pasos manuales
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); pruebas del lobby en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
