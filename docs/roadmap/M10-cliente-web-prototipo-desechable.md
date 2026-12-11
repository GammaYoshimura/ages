# M10 — Cliente web prototipo (desechable)

> Render del mapa, cámara, selección, panel, UI de turno y reloj, conectado al servidor y sin reglas. Primer punto jugable.

- Posición en el orden de ejecución: 6 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 25 (M10.01 – M10.25).

## Micromilestones

### M10.01 — Proyecto Vite y TypeScript
- Descripción: Crear `client-web` con scripts de build y test
- Archivos/módulos: client-web/package.json, vite.config.ts
- Dependencias: M9.26
- Criterios de aceptación:
  - `npm run build` genera la salida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de humo
- Esfuerzo: S

### M10.02 — Cliente de protocolo
- Descripción: Conexión WebSocket con reconexión automática
- Archivos/módulos: client-web/src/net/client.ts
- Dependencias: M10.01
- Criterios de aceptación:
  - reconecta tras cortar el servidor
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest con servidor falso
- Esfuerzo: M

### M10.03 — Tipos del protocolo
- Descripción: Tipos TypeScript de `protocolo.md`
- Archivos/módulos: client-web/src/net/types.ts
- Dependencias: M10.02
- Criterios de aceptación:
  - compila contra los ejemplos JSON
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de parseo de fixtures
- Esfuerzo: S

### M10.04 — Estado local de solo vista
- Descripción: Almacén que guarda lo recibido y no calcula reglas
- Archivos/módulos: client-web/src/state/store.ts
- Dependencias: M10.03
- Criterios de aceptación:
  - aplica `eventos` y `estado_completo`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del almacén
- Esfuerzo: S

### M10.05 — Render del grid
- Descripción: Dibujar el grid del servidor como rombos isométricos de proporción 2:1 en Canvas 2D ([D-26](../decisiones.md#d-26))
- Archivos/módulos: client-web/src/render/grid.ts
- Dependencias: M10.04
- Criterios de aceptación:
  - se ve el mapa del servidor en vista isométrica
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del cálculo de celdas
- Esfuerzo: M

### M10.06 — Colores de terreno provisionales
- Descripción: Paleta de marcadores sin arte final
- Archivos/módulos: client-web/src/render/palette.ts
- Dependencias: M10.05
- Criterios de aceptación:
  - cada tipo de terreno tiene un color distinto
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M10.07 — Unidades y edificios
- Descripción: Dibujar marcadores de unidades y edificios
- Archivos/módulos: client-web/src/render/entities.ts
- Dependencias: M10.06
- Criterios de aceptación:
  - se ven las unidades del estado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de posiciones
- Esfuerzo: S

### M10.08 — Cámara con arrastre
- Descripción: Mover la vista arrastrando
- Archivos/módulos: client-web/src/render/camera.ts
- Dependencias: M10.07
- Criterios de aceptación:
  - arrastrar desplaza el mapa
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de la transformación
- Esfuerzo: S

### M10.09 — Zoom
- Descripción: Zoom con rueda y límites
- Archivos/módulos: client-web/src/render/camera.ts
- Dependencias: M10.08
- Criterios de aceptación:
  - el zoom respeta mínimos y máximos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de límites
- Esfuerzo: S

### M10.10 — Selección de unidad
- Descripción: Seleccionar con clic sobre una casilla isométrica y convertirla a coordenadas del grid del servidor
- Archivos/módulos: client-web/src/ui/select.ts
- Dependencias: M10.07
- Criterios de aceptación:
  - la unidad se resalta
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de picking
- Esfuerzo: S

### M10.11 — Panel de unidad
- Descripción: Mostrar vida, movimiento restante y acciones recibidos
- Archivos/módulos: client-web/src/ui/unitpanel.ts
- Dependencias: M10.10
- Criterios de aceptación:
  - el panel refleja el estado del servidor
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del panel
- Esfuerzo: S

### M10.12 — Casillas alcanzables en azul
- Descripción: Pedir `alcance_unidad` y pintar la respuesta sobre el grid isométrico
- Archivos/módulos: client-web/src/ui/reach.ts
- Dependencias: M10.10
- Criterios de aceptación:
  - al seleccionar se pintan las casillas en azul
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del mapeo de respuesta
- Esfuerzo: M

### M10.13 — Mover con clic
- Descripción: Enviar `MOVER` al elegir destino
- Archivos/módulos: client-web/src/ui/move.ts
- Dependencias: M10.12
- Criterios de aceptación:
  - la unidad se mueve y el servidor confirma
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del mensaje
- Esfuerzo: S

### M10.14 — Animación de movimiento
- Descripción: Animar `UNIDAD_MOVIDA`
- Archivos/módulos: client-web/src/render/anim.ts
- Dependencias: M10.13
- Criterios de aceptación:
  - la unidad recorre el camino
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del interpolador
- Esfuerzo: M

### M10.15 — Cuenta atrás de turno
- Descripción: Mostrar el tiempo restante resincronizado en cada mensaje, con color al final
- Archivos/módulos: client-web/src/ui/clock.ts
- Dependencias: M10.14
- Criterios de aceptación:
  - la cuenta atrás se corrige con `cambio_turno`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de la resincronización
- Esfuerzo: M

### M10.16 — Botón y tecla Finalizar día
- Descripción: Enviar `FINALIZAR_DIA`, siempre visible
- Archivos/módulos: client-web/src/ui/endturn.ts
- Dependencias: M10.13
- Criterios de aceptación:
  - el turno pasa al rival
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del mensaje
- Esfuerzo: S

### M10.17 — Confirmación al finalizar
- Descripción: Pedir confirmación si el estado indica unidades con acciones pendientes (opción)
- Archivos/módulos: client-web/src/ui/endturn.ts
- Dependencias: M10.16
- Criterios de aceptación:
  - la confirmación aparece solo con unidades pendientes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de la opción
- Esfuerzo: S

### M10.18 — Siguiente unidad con acciones pendientes
- Descripción: Tecla y botón que usan los indicadores del estado (D-05)
- Archivos/módulos: client-web/src/ui/nextunit.ts
- Dependencias: M10.17
- Criterios de aceptación:
  - recorre las unidades con acciones
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de la selección
- Esfuerzo: S

### M10.19 — Registro de eventos
- Descripción: Lista de eventos recientes
- Archivos/módulos: client-web/src/ui/log.ts
- Dependencias: M10.18
- Criterios de aceptación:
  - los eventos se muestran en orden
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del formateo
- Esfuerzo: S

### M10.20 — Minimapa
- Descripción: Vista reducida con rectángulo de cámara
- Archivos/módulos: client-web/src/render/minimap.ts
- Dependencias: M10.19
- Criterios de aceptación:
  - clic en el minimapa mueve la cámara
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de coordenadas
- Esfuerzo: M

### M10.21 — Lobby mínimo
- Descripción: Crear y unirse a una partida de prueba
- Archivos/módulos: client-web/src/ui/lobby.ts
- Dependencias: M10.13
- Criterios de aceptación:
  - dos pestañas entran en la misma partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest del flujo
- Esfuerzo: M

### M10.22 — Reconexión
- Descripción: Recibir `estado_completo` y reponer la UI
- Archivos/módulos: client-web/src/net/client.ts
- Dependencias: M10.21
- Criterios de aceptación:
  - recargar la página recupera la partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Vitest de la reconexión
- Esfuerzo: S

### M10.23 — Despliegue estático
- Descripción: Caddy sirve `client-web/dist`
- Archivos/módulos: deploy/Caddyfile, Makefile
- Dependencias: M10.21
- Criterios de aceptación:
  - `make web` genera y sirve el cliente
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M10.24 — Sesión de prueba con personas
- Descripción: Checklist para probar con 2 jugadores y anotar problemas
- Archivos/módulos: docs/pruebas-de-juego.md
- Dependencias: M10.23
- Criterios de aceptación:
  - checklist ejecutada una vez con resultados anotados
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M10.25 — Cierre de M10
- Descripción: Lista de comprobación de M10, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M10-cliente-web-prototipo-desechable.md (sección «Abierto al cierre»)
- Dependencias: M10.24
- Criterios de aceptación:
  - Cada micromilestone anterior de M10 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - primer punto jugable verificado con dos personas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); pruebas de protocolo y del cliente en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
