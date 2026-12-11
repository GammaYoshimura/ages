# M21 — Observabilidad, copias de seguridad, despliegue y endurecimiento

> Operación en el entorno ARM de 2 GB.

- Posición en el orden de ejecución: 23 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 16 (M21.01 – M21.16).

## Micromilestones

### M21.01 — Métricas
- Descripción: Exponer partidas activas, conexiones, duración de turnos, latencia y colas
- Archivos/módulos: server/internal/obs/metrics.go
- Dependencias: M20.16
- Criterios de aceptación:
  - `/metricas` devuelve las métricas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestMetricas
- Esfuerzo: M

### M21.02 — Registros estructurados
- Descripción: Registros con `log/slog` y niveles
- Archivos/módulos: server/internal/obs/log.go
- Dependencias: M21.01
- Criterios de aceptación:
  - cada línea es JSON
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestLogsEstructurados
- Esfuerzo: S

### M21.03 — Alertas por umbral
- Descripción: Avisos por correo o mensajería según 02 §2.2
- Archivos/módulos: server/internal/obs/alerts.go
- Dependencias: M21.02
- Criterios de aceptación:
  - un umbral superado envía el aviso
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestAlertas
- Esfuerzo: S

### M21.04 — Servicio systemd
- Descripción: Unidad con `MemoryMax`, `Restart=always`, `GOMEMLIMIT` y `GOMAXPROCS` (D-19)
- Archivos/módulos: deploy/edades.service
- Dependencias: M21.03
- Criterios de aceptación:
  - `systemd-analyze verify` sin errores
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M21.05 — Caddyfile
- Descripción: HTTPS y WebSocket
- Archivos/módulos: deploy/Caddyfile
- Dependencias: M21.04
- Criterios de aceptación:
  - `caddy validate` sin errores
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M21.06 — Swapfile y swappiness
- Descripción: Script para crear el swap de 4 GB con `vm.swappiness=10`
- Archivos/módulos: deploy/swap.sh
- Dependencias: M21.05
- Criterios de aceptación:
  - `swapon --show` y `sysctl vm.swappiness` correctos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M21.07 — Cortafuegos
- Descripción: Solo 80/443 al exterior
- Archivos/módulos: deploy/firewall.sh
- Dependencias: M21.06
- Criterios de aceptación:
  - el escaneo de puertos solo muestra 80 y 443
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M21.08 — Ajustes de PostgreSQL
- Descripción: Valores de partida de 02 §2.2
- Archivos/módulos: deploy/postgresql.conf
- Dependencias: M21.07
- Criterios de aceptación:
  - los parámetros están aplicados
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M21.09 — Migraciones con vuelta atrás
- Descripción: Integrar migraciones en el despliegue
- Archivos/módulos: deploy/deploy.sh
- Dependencias: M21.08
- Criterios de aceptación:
  - un fallo revierte la migración
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: prueba de despliegue
- Esfuerzo: M

### M21.10 — Script de despliegue
- Descripción: Copiar el binario `linux/arm64` y reiniciar con cierre ordenado
- Archivos/módulos: deploy/deploy.sh
- Dependencias: M21.09
- Criterios de aceptación:
  - el despliegue no pierde partidas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: prueba de despliegue
- Esfuerzo: M

### M21.11 — Copia de seguridad diaria
- Descripción: Volcado de PostgreSQL fuera del servidor con retención rotativa
- Archivos/módulos: deploy/backup.sh
- Dependencias: M21.10
- Criterios de aceptación:
  - el volcado aparece en el almacenamiento externo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: M

### M21.12 — Prueba de restauración
- Descripción: Restaurar la copia en una base vacía
- Archivos/módulos: deploy/restore-test.sh
- Dependencias: M21.11
- Criterios de aceptación:
  - la base restaurada pasa las comprobaciones
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: M

### M21.13 — Rotación de registros
- Descripción: Rotar y limitar el tamaño
- Archivos/módulos: deploy/logrotate.conf
- Dependencias: M21.12
- Criterios de aceptación:
  - los registros no superan el límite
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M21.14 — Prueba de carga
- Descripción: Clientes simulados hasta 2-3 veces el pico previsto
- Archivos/módulos: tools/carga/main.go
- Dependencias: M21.13
- Criterios de aceptación:
  - informe de memoria y CPU
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCarga
- Esfuerzo: M

### M21.15 — Medición frente al presupuesto
- Descripción: Comparar con 02 §2.2 y ajustar valores
- Archivos/módulos: docs/decisiones.md
- Dependencias: M21.14
- Criterios de aceptación:
  - cifras medidas registradas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M21.16 — Cierre de M21
- Descripción: Lista de comprobación de M21, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M21-observabilidad-copias-de-seguridad-despliegue-y-endurecimiento.md (sección «Abierto al cierre»)
- Dependencias: M21.15
- Criterios de aceptación:
  - Cada micromilestone anterior de M21 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - despliegue completo desde cero en una máquina limpia
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); prueba de restauración y de carga repetidas
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
