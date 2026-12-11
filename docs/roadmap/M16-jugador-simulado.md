# M16 — Jugador simulado

> Modelo de tiempos, modelo de errores, perfiles, entrenador fuera de línea.

- Posición en el orden de ejecución: 18 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 15 (M16.01 – M16.15).

## Micromilestones

### M16.01 — Tabla bot_perfiles
- Descripción: Migración y repositorio
- Archivos/módulos: server/migrations/0007_bots.sql, server/internal/bots/profiles.go
- Dependencias: M15.13, M12.12
- Criterios de aceptación:
  - se crea y se lee un perfil
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestBotPerfiles
- Esfuerzo: S

### M16.02 — Identidad del bot
- Descripción: Nombre, avatar y nivel coherentes con su fuerza
- Archivos/módulos: server/internal/bots/identity.go
- Dependencias: M16.01
- Criterios de aceptación:
  - el nivel coincide con la dificultad de IA
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestIdentidadBot
- Esfuerzo: S

### M16.03 — Ranking del bot
- Descripción: Ajuste del ranking como el de un jugador
- Archivos/módulos: server/internal/lobby/ranking.go
- Dependencias: M16.02
- Criterios de aceptación:
  - el ranking del bot cambia con los resultados
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRankingBot
- Esfuerzo: S

### M16.04 — Parámetro mostrarEtiquetaBot
- Descripción: Parámetro por defecto `false` (decisión del propietario)
- Archivos/módulos: server/internal/config/config.go
- Dependencias: M16.03
- Criterios de aceptación:
  - el valor por defecto es `false`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEtiquetaBotPorDefecto
- Esfuerzo: S

### M16.05 — Distribuciones de tiempos
- Descripción: Cargar distribuciones de retardo desde datos
- Archivos/módulos: server/internal/bots/timing.go
- Dependencias: M16.04
- Criterios de aceptación:
  - el muestreo respeta la distribución
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMuestreoTiempos
- Esfuerzo: M

### M16.06 — Planificador de retardos
- Descripción: Repartir acciones a lo largo del turno, sin ráfagas
- Archivos/módulos: server/internal/bots/scheduler.go
- Dependencias: M16.05
- Criterios de aceptación:
  - la acción nunca supera el límite del turno
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRetardosRepartidos
- Esfuerzo: M

### M16.07 — Aceleración al final del reloj
- Descripción: Acelerar las acciones al acercarse el límite
- Archivos/módulos: server/internal/bots/scheduler.go
- Dependencias: M16.06
- Criterios de aceptación:
  - quedan menos de N segundos y el ritmo sube
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAceleracionFinal
- Esfuerzo: S

### M16.08 — Modelo de errores
- Descripción: Elegir la 2.ª o 3.ª mejor jugada u olvidar una unidad
- Archivos/módulos: server/internal/bots/errors.go
- Dependencias: M16.07
- Criterios de aceptación:
  - la tasa de errores iguala la del nivel
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestModeloErrores
- Esfuerzo: M

### M16.09 — Estilos de juego
- Descripción: Agresivo, económico y defensivo con parámetros distintos
- Archivos/módulos: data/bots.json, server/internal/bots/styles.go
- Dependencias: M16.08
- Criterios de aceptación:
  - cada estilo cambia las decisiones
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEstilos
- Esfuerzo: S

### M16.10 — Integración con el matchmaking
- Descripción: Sustituye el relleno provisional de M14
- Archivos/módulos: server/internal/lobby/matchmaker.go
- Dependencias: M16.09
- Criterios de aceptación:
  - tras la espera entra un bot con perfil
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRellenoConBot
- Esfuerzo: S

### M16.11 — Registro anonimizado de comandos
- Descripción: Guardar estadísticas sin datos personales en `perfil_humano_agregado`
- Archivos/módulos: server/internal/store/agregado.go
- Dependencias: M16.10
- Criterios de aceptación:
  - la tabla no contiene identificadores de usuario
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAnonimizacion
- Esfuerzo: M

### M16.12 — Entrenador fuera de línea
- Descripción: Extraer aperturas, composición, tiempos y errores
- Archivos/módulos: tools/entrenador-perfiles/main.go
- Dependencias: M16.11
- Criterios de aceptación:
  - genera `perfiles-bot.json` desde un volcado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEntrenador
- Esfuerzo: M

### M16.13 — Cargar perfiles al arrancar
- Descripción: El servidor carga `perfiles-bot.json`
- Archivos/módulos: server/internal/bots/load.go
- Dependencias: M16.12
- Criterios de aceptación:
  - un archivo mal formado impide arrancar con error claro
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCargaPerfiles
- Esfuerzo: S

### M16.14 — Prueba estadística de tiempos
- Descripción: Los tiempos simulados siguen la distribución
- Archivos/módulos: server/internal/bots/stats_test.go
- Dependencias: M16.13
- Criterios de aceptación:
  - pasa una prueba de ajuste con 10000 muestras
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAjusteTiempos
- Esfuerzo: M

### M16.15 — Cierre de M16
- Descripción: Lista de comprobación de M16, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M16-jugador-simulado.md (sección «Abierto al cierre»)
- Dependencias: M16.14
- Criterios de aceptación:
  - Cada micromilestone anterior de M16 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - un bot juega una partida completa con tiempos humanos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); revisión legal pendiente registrada en D-18
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
