# M22 — Pulido y lanzamiento

> Tutorial, sonido, animaciones, repeticiones, fichas de tienda y página del juego.

- Posición en el orden de ejecución: 24 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 15 (M22.01 – M22.15).

## Micromilestones

### M22.01 — Guion del tutorial
- Descripción: Escribir los pasos del tutorial
- Archivos/módulos: docs/tutorial.md
- Dependencias: M21.16
- Criterios de aceptación:
  - cubre mover, atacar, recolectar, construir y finalizar
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M22.02 — Tutorial interactivo
- Descripción: Partida guiada contra la CPU
- Archivos/módulos: client-flutter/lib/ui/tutorial.dart
- Dependencias: M22.01
- Criterios de aceptación:
  - se completa de principio a fin
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del flujo
- Esfuerzo: M

### M22.03 — Efectos de sonido
- Descripción: Sonidos propios o con licencia registrada
- Archivos/módulos: client-flutter/assets/audio/, docs/licencias-assets.md
- Dependencias: M22.02
- Criterios de aceptación:
  - cada sonido está registrado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de carga de assets
- Esfuerzo: M

### M22.04 — Música
- Descripción: Música propia o con licencia registrada
- Archivos/módulos: client-flutter/assets/audio/, docs/licencias-assets.md
- Dependencias: M22.03
- Criterios de aceptación:
  - cada pieza está registrada
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de carga de assets
- Esfuerzo: S

### M22.05 — Animaciones
- Descripción: Pulir animaciones de combate y construcción
- Archivos/módulos: client-flutter/lib/render/anim.dart
- Dependencias: M22.04
- Criterios de aceptación:
  - se animan los eventos principales
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de animación
- Esfuerzo: M

### M22.06 — Repeticiones
- Descripción: Reproducir una partida desde sus comandos
- Archivos/módulos: server/internal/match/replay.go, client-flutter/lib/ui/replay.dart
- Dependencias: M22.05
- Criterios de aceptación:
  - la repetición coincide con la partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRepeticion
- Esfuerzo: M

### M22.07 — Auditoría del registro de licencias
- Descripción: Comprobar que todo el arte y audio está registrado
- Archivos/módulos: docs/licencias-assets.md, scripts/check-assets.sh
- Dependencias: M22.06
- Criterios de aceptación:
  - el script falla si falta un registro
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: check-assets
- Esfuerzo: S

### M22.08 — Ficha de Google Play
- Descripción: Textos, capturas y clasificación de contenido
- Archivos/módulos: docs/tiendas/google-play.md
- Dependencias: M22.07
- Criterios de aceptación:
  - ficha completa
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: M

### M22.09 — Ficha de App Store
- Descripción: Textos, capturas y cuenta de Apple Developer
- Archivos/módulos: docs/tiendas/app-store.md
- Dependencias: M22.08
- Criterios de aceptación:
  - ficha completa
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: M

### M22.10 — Página del juego
- Descripción: Página con descarga y política de privacidad
- Archivos/módulos: deploy/web/
- Dependencias: M22.09
- Criterios de aceptación:
  - la página sirve con HTTPS
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: M

### M22.11 — Revisión de transparencia del jugador simulado
- Descripción: Revisión legal del parámetro `mostrarEtiquetaBot` antes de lanzar en el EEE (D-18)
- Archivos/módulos: docs/decisiones.md
- Dependencias: M22.10
- Criterios de aceptación:
  - conclusión registrada y confirmada por el propietario
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M22.12 — Beta cerrada
- Descripción: Probar con un grupo reducido
- Archivos/módulos: docs/beta.md
- Dependencias: M22.11
- Criterios de aceptación:
  - informe de incidencias
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: M

### M22.13 — Corrección de incidencias de la beta
- Descripción: Arreglar lo bloqueante
- Archivos/módulos: según el informe
- Dependencias: M22.12
- Criterios de aceptación:
  - no quedan incidencias bloqueantes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: regresión completa
- Esfuerzo: M

### M22.14 — Lista de comprobación de lanzamiento
- Descripción: Revisar datos de `/data` completos, privacidad, copias y alertas
- Archivos/módulos: docs/lanzamiento.md
- Dependencias: M22.13
- Criterios de aceptación:
  - `Load` en modo release pasa sin pendientes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: validador en modo release
- Esfuerzo: S

### M22.15 — Cierre de M22
- Descripción: Lista de comprobación de M22, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M22-pulido-y-lanzamiento.md (sección «Abierto al cierre»)
- Dependencias: M22.14
- Criterios de aceptación:
  - Cada micromilestone anterior de M22 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - lanzamiento publicado y plan de operación vigente
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); regresión completa
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
