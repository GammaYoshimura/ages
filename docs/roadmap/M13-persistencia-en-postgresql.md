# M13 — Persistencia en PostgreSQL

> Esquema, comandos más instantáneas, reconexión, reinicio seguro con temporizadores recuperados.

- Posición en el orden de ejecución: 15 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 19 (M13.01 – M13.19).

## Micromilestones

### M13.01 — Sistema de migraciones
- Descripción: Ejecutor de migraciones SQL embebidas, con vuelta atrás
- Archivos/módulos: server/migrations/, server/internal/store/migrate.go
- Dependencias: M12.12
- Criterios de aceptación:
  - `up` y `down` funcionan en una base vacía
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMigraciones
- Esfuerzo: M

### M13.02 — Migración de partidas
- Descripción: Tablas `usuarios` (mínima), `partidas`, `partida_jugadores`, `comandos` e `instantaneas`
- Archivos/módulos: server/migrations/0001_partidas.sql
- Dependencias: M13.01
- Criterios de aceptación:
  - la migración aplica y revierte
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMigracion0001
- Esfuerzo: M

### M13.03 — Conexión y pool
- Descripción: `pgxpool` de 10-15 conexiones
- Archivos/módulos: server/internal/store/pool.go
- Dependencias: M13.02
- Criterios de aceptación:
  - el pool respeta el tope configurado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPool
- Esfuerzo: S

### M13.04 — Repositorio de partidas
- Descripción: Crear, leer y actualizar partidas
- Archivos/módulos: server/internal/store/matches.go
- Dependencias: M13.03
- Criterios de aceptación:
  - roundtrip de una partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRepoPartidas
- Esfuerzo: M

### M13.05 — Registro de comandos por lotes
- Descripción: Escribir los comandos al final de cada turno, nunca por comando
- Archivos/módulos: server/internal/store/commands.go
- Dependencias: M13.04
- Criterios de aceptación:
  - un turno de 30 comandos es una sola transacción
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestLoteComandos
- Esfuerzo: M

### M13.06 — Instantáneas comprimidas
- Descripción: Guardar el estado comprimido con una librería pura en Go
- Archivos/módulos: server/internal/store/snapshots.go
- Dependencias: M13.05
- Criterios de aceptación:
  - el roundtrip da un estado igual
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestInstantanea
- Esfuerzo: M

### M13.07 — Política de instantáneas
- Descripción: Cada N turnos y al final del turno en partidas largas
- Archivos/módulos: server/internal/match/snapshotpolicy.go
- Dependencias: M13.06
- Criterios de aceptación:
  - se crean según la política
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPoliticaInstantaneas
- Esfuerzo: S

### M13.08 — Recuperación de una partida
- Descripción: Cargar la última instantánea y reproducir los comandos
- Archivos/módulos: server/internal/match/recover.go
- Dependencias: M13.07
- Criterios de aceptación:
  - el estado recuperado tiene el mismo hash
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRecuperacion
- Esfuerzo: M

### M13.09 — Equivalencia con partida real
- Descripción: Una partida larga recuperada coincide con la original
- Archivos/módulos: server/internal/match/recover_test.go
- Dependencias: M13.08
- Criterios de aceptación:
  - 50 partidas aleatorias coinciden
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEquivalencia
- Esfuerzo: M

### M13.10 — Guardar el límite de turno
- Descripción: Persistir `limite_turno_utc` en cada turno
- Archivos/módulos: server/internal/store/matches.go
- Dependencias: M13.09
- Criterios de aceptación:
  - el valor se lee tras reiniciar
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestLimitePersistido
- Esfuerzo: S

### M13.11 — Reconstruir temporizadores
- Descripción: Al arrancar crear los temporizadores desde la base
- Archivos/módulos: server/internal/match/boot.go
- Dependencias: M13.10
- Criterios de aceptación:
  - una partida con turno pendiente vuelve a contar
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestTemporizadoresRecuperados
- Esfuerzo: M

### M13.12 — Turno a medias tras caída
- Descripción: Implementar la decisión D-07 (propuesta pendiente de confirmar)
- Archivos/módulos: server/internal/match/recover.go
- Dependencias: M13.11
- Criterios de aceptación:
  - tras reiniciar se restaura el inicio del turno con plazo de gracia
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestTurnoAMedias
- Esfuerzo: M

### M13.13 — Cierre ordenado
- Descripción: Con SIGTERM dejar de aceptar partidas y persistir las activas
- Archivos/módulos: server/cmd/edades-server/main.go
- Dependencias: M13.12
- Criterios de aceptación:
  - tras `kill -TERM` no se pierde ninguna partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCierreOrdenado
- Esfuerzo: M

### M13.14 — Reconexión del jugador
- Descripción: Enviar `estado_completo` y el reloj al reconectar
- Archivos/módulos: server/internal/match/reconnect.go
- Dependencias: M13.13
- Criterios de aceptación:
  - el cliente recupera su partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestReconexion
- Esfuerzo: S

### M13.15 — Desconexión durante el turno
- Descripción: El reloj sigue corriendo; tras X turnos ausente pierde o pasa a la CPU (D-16)
- Archivos/módulos: server/internal/match/absence.go
- Dependencias: M13.14
- Criterios de aceptación:
  - tras X turnos se aplica la política
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAusencia
- Esfuerzo: M

### M13.16 — Índices
- Descripción: Índices por `(estado, limite_turno_utc)`, `(servidor_id, estado)` y `(partida_id, seq)`
- Archivos/módulos: server/migrations/0002_indices.sql
- Dependencias: M13.15
- Criterios de aceptación:
  - `EXPLAIN` usa los índices en las consultas clave
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestIndices
- Esfuerzo: S

### M13.17 — Retención
- Descripción: Purgar comandos tras X días y conservar el resumen
- Archivos/módulos: server/internal/store/retention.go
- Dependencias: M13.16
- Criterios de aceptación:
  - la purga deja el resumen
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRetencion
- Esfuerzo: S

### M13.18 — Prueba de caos
- Descripción: `kill -9` durante un turno y recuperación
- Archivos/módulos: server/internal/match/chaos_test.go
- Dependencias: M13.17
- Criterios de aceptación:
  - ninguna partida queda corrupta
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCaosKill9
- Esfuerzo: M

### M13.19 — Cierre de M13
- Descripción: Lista de comprobación de M13, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M13-persistencia-en-postgresql.md (sección «Abierto al cierre»)
- Dependencias: M13.18
- Criterios de aceptación:
  - Cada micromilestone anterior de M13 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - reinicio del servidor sin perder partidas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); pruebas de recuperación en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
