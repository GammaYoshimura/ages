# M20 — Multi-servidor

> Separar lobby y servidores de partida, con directorio, latidos, entradas firmadas y reasignación.

- Posición en el orden de ejecución: 22 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 16 (M20.01 – M20.16).

## Micromilestones

### M20.01 — Interfaces del directorio
- Descripción: Extraer `Directorio`, `Emparejador` y `AnfitrionDePartidas`
- Archivos/módulos: server/internal/lobby/interfaces.go
- Dependencias: M19.12
- Criterios de aceptación:
  - el módulo de partidas solo depende de las interfaces
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestInterfaces
- Esfuerzo: M

### M20.02 — Implementaciones locales
- Descripción: Versiones en proceso de las tres interfaces
- Archivos/módulos: server/internal/lobby/local.go
- Dependencias: M20.01
- Criterios de aceptación:
  - `-modo=todo` funciona como antes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestModoTodo
- Esfuerzo: M

### M20.03 — Modo lobby y modo partida
- Descripción: Activar módulos por `-modo`
- Archivos/módulos: server/cmd/edades-server/main.go
- Dependencias: M20.02
- Criterios de aceptación:
  - cada modo arranca solo sus módulos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestModosServidor
- Esfuerzo: S

### M20.04 — Tabla servidores_partida
- Descripción: Migración y repositorio
- Archivos/módulos: server/migrations/0008_servidores.sql
- Dependencias: M20.03
- Criterios de aceptación:
  - un servidor se registra
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestServidoresPartida
- Esfuerzo: S

### M20.05 — Registro y latidos
- Descripción: El servidor de partida envía su carga cada pocos segundos
- Archivos/módulos: server/internal/match/heartbeat.go
- Dependencias: M20.04
- Criterios de aceptación:
  - el directorio ve la carga actualizada
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestLatidos
- Esfuerzo: M

### M20.06 — Elección de servidor con capacidad
- Descripción: Escoger el servidor con más capacidad libre
- Archivos/módulos: server/internal/lobby/directory.go
- Dependencias: M20.05
- Criterios de aceptación:
  - nunca elige un servidor lleno
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEleccionServidor
- Esfuerzo: S

### M20.07 — Entrada firmada
- Descripción: Token de vida corta con la dirección `wss://`
- Archivos/módulos: server/internal/lobby/ticket.go
- Dependencias: M20.06
- Criterios de aceptación:
  - un token caducado o manipulado se rechaza
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEntradaFirmada
- Esfuerzo: M

### M20.08 — Validación de la entrada
- Descripción: El servidor de partida valida el token al unirse
- Archivos/módulos: server/internal/match/join.go
- Dependencias: M20.07
- Criterios de aceptación:
  - sin token válido no se entra
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestValidarEntrada
- Esfuerzo: S

### M20.09 — Comunicación interna autenticada
- Descripción: HTTP/JSON con clave compartida
- Archivos/módulos: server/internal/lobby/internal_api.go
- Dependencias: M20.08
- Criterios de aceptación:
  - una petición sin clave se rechaza
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAPIInterna
- Esfuerzo: M

### M20.10 — Detección de latido perdido
- Descripción: Marcar partidas huérfanas
- Archivos/módulos: server/internal/lobby/orphans.go
- Dependencias: M20.09
- Criterios de aceptación:
  - un servidor sin latidos deja huérfanas sus partidas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestHuerfanas
- Esfuerzo: M

### M20.11 — Reasignación y recuperación
- Descripción: Otro servidor recupera la partida desde instantánea y comandos
- Archivos/módulos: server/internal/lobby/reassign.go
- Dependencias: M20.10
- Criterios de aceptación:
  - la partida continúa con el mismo estado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestReasignacion
- Esfuerzo: M

### M20.12 — Asíncronas en cualquier servidor
- Descripción: Cargar la partida donde llegue el movimiento
- Archivos/módulos: server/internal/match/async.go
- Dependencias: M20.11
- Criterios de aceptación:
  - dos servidores cargan la misma partida sin duplicarla
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAsincronaMultiservidor
- Esfuerzo: M

### M20.13 — Despliegue escalonado
- Descripción: Reiniciar los servidores de uno en uno
- Archivos/módulos: deploy/rolling.sh
- Dependencias: M20.12
- Criterios de aceptación:
  - durante el reinicio no se pierden partidas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: prueba de despliegue en entorno de prueba
- Esfuerzo: S

### M20.14 — Prueba de pérdida de servidor
- Descripción: Apagar un servidor con partidas en curso
- Archivos/módulos: server/internal/lobby/chaos_test.go
- Dependencias: M20.13
- Criterios de aceptación:
  - las partidas se reasignan en menos de N latidos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPerdidaServidor
- Esfuerzo: M

### M20.15 — Alerta del umbral de Fase 2
- Descripción: Aviso cuando se superan los umbrales de 02 §2.2
- Archivos/módulos: server/internal/obs/thresholds.go
- Dependencias: M20.14
- Criterios de aceptación:
  - el aviso salta en una prueba de carga simulada
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestUmbralFase2
- Esfuerzo: S

### M20.16 — Cierre de M20
- Descripción: Lista de comprobación de M20, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M20-multi-servidor.md (sección «Abierto al cierre»)
- Dependencias: M20.15
- Criterios de aceptación:
  - Cada micromilestone anterior de M20 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - dos servidores de partida y un lobby funcionando juntos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); pruebas de caos en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
