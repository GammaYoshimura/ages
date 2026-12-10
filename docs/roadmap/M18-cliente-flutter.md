# M18 — Cliente Flutter

> Reescritura del cliente sobre el protocolo ya estable, Android primero, después iOS y escritorio.

- Posición en el orden de ejecución: 19 de 23 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 25 (M18.01 – M18.25).

## Micromilestones

### M18.01 — Proyecto Flutter base
- Descripción: Crear `client-flutter` con estructura y tests de humo
- Archivos/módulos: client-flutter/pubspec.yaml, lib/main.dart
- Dependencias: M17.10
- Criterios de aceptación:
  - `flutter test` pasa
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de humo
- Esfuerzo: S

### M18.02 — Cliente de protocolo en Dart
- Descripción: WebSocket con reconexión
- Archivos/módulos: client-flutter/lib/net/client.dart
- Dependencias: M18.01
- Criterios de aceptación:
  - reconecta tras cortar el servidor
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test con servidor falso
- Esfuerzo: M

### M18.03 — Modelos del protocolo
- Descripción: Clases Dart de `protocolo.md`
- Archivos/módulos: client-flutter/lib/net/models.dart
- Dependencias: M18.02
- Criterios de aceptación:
  - parsean todos los ejemplos del protocolo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de parseo
- Esfuerzo: S

### M18.04 — Conformidad con el protocolo
- Descripción: Ejecutar los fixtures compartidos del protocolo
- Archivos/módulos: client-flutter/test/conformance_test.dart
- Dependencias: M18.03
- Criterios de aceptación:
  - todos los fixtures pasan
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de conformidad
- Esfuerzo: M

### M18.05 — Decisión CustomPainter o Flame
- Descripción: Spike comparando rendimiento en un móvil modesto y registrar la decisión
- Archivos/módulos: docs/decisiones.md
- Dependencias: M18.04
- Criterios de aceptación:
  - decisión registrada con medidas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: M

### M18.06 — Estado local de solo vista
- Descripción: Almacén que aplica eventos sin reglas
- Archivos/módulos: client-flutter/lib/state/store.dart
- Dependencias: M18.05
- Criterios de aceptación:
  - aplica `eventos` y `estado_completo`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del almacén
- Esfuerzo: S

### M18.07 — Render del grid
- Descripción: Dibujar el mapa con la opción elegida
- Archivos/módulos: client-flutter/lib/render/grid.dart
- Dependencias: M18.06
- Criterios de aceptación:
  - se ve el mapa del servidor
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de golden
- Esfuerzo: M

### M18.08 — Unidades y edificios
- Descripción: Dibujar entidades con arte provisional
- Archivos/módulos: client-flutter/lib/render/entities.dart
- Dependencias: M18.07
- Criterios de aceptación:
  - se ven las unidades
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de golden
- Esfuerzo: S

### M18.09 — Cámara con gestos
- Descripción: Arrastre y pellizco
- Archivos/módulos: client-flutter/lib/render/camera.dart
- Dependencias: M18.08
- Criterios de aceptación:
  - los gestos mueven y escalan la vista
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de gestos
- Esfuerzo: M

### M18.10 — Selección y panel de unidad
- Descripción: Toque para seleccionar y panel con vida, movimiento y acciones
- Archivos/módulos: client-flutter/lib/ui/unitpanel.dart
- Dependencias: M18.09
- Criterios de aceptación:
  - el panel refleja el estado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del panel
- Esfuerzo: S

### M18.11 — Previsualizaciones
- Descripción: Casillas alcanzables, objetivos y daño estimado
- Archivos/módulos: client-flutter/lib/ui/preview.dart
- Dependencias: M18.10
- Criterios de aceptación:
  - las casillas se pintan en azul y rojo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de mapeo
- Esfuerzo: M

### M18.12 — Mover, atacar y construir
- Descripción: Comandos de acción desde la UI
- Archivos/módulos: client-flutter/lib/ui/actions.dart
- Dependencias: M18.11
- Criterios de aceptación:
  - se pueden ejecutar los comandos del protocolo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de mensajes
- Esfuerzo: M

### M18.13 — Cuenta atrás y Finalizar día
- Descripción: Reloj resincronizado y botón siempre accesible
- Archivos/módulos: client-flutter/lib/ui/clock.dart
- Dependencias: M18.12
- Criterios de aceptación:
  - la cuenta atrás se corrige con `cambio_turno`
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del reloj
- Esfuerzo: S

### M18.14 — Registro de eventos y animaciones
- Descripción: Animar eventos del servidor
- Archivos/módulos: client-flutter/lib/ui/log.dart
- Dependencias: M18.13
- Criterios de aceptación:
  - los eventos animan en orden
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de animación
- Esfuerzo: M

### M18.15 — Minimapa
- Descripción: Vista reducida con la cámara
- Archivos/módulos: client-flutter/lib/render/minimap.dart
- Dependencias: M18.14
- Criterios de aceptación:
  - el toque en el minimapa mueve la cámara
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de coordenadas
- Esfuerzo: S

### M18.16 — Menús, lobby y cuentas
- Descripción: Pantallas de menú, cola e inicio de sesión
- Archivos/módulos: client-flutter/lib/ui/menus.dart
- Dependencias: M18.15
- Criterios de aceptación:
  - se entra en una partida desde el menú
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del flujo
- Esfuerzo: M

### M18.17 — Pantallas pequeñas y áreas seguras
- Descripción: Respetar muescas y tamaños pequeños
- Archivos/módulos: client-flutter/lib/ui/layout.dart
- Dependencias: M18.16
- Criterios de aceptación:
  - sin recortes en el emulador pequeño
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de golden
- Esfuerzo: S

### M18.18 — Uso con una mano
- Descripción: Objetivos táctiles grandes y controles al alcance del pulgar
- Archivos/módulos: client-flutter/lib/ui/layout.dart
- Dependencias: M18.17
- Criterios de aceptación:
  - los controles cumplen el tamaño mínimo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de tamaños
- Esfuerzo: S

### M18.19 — Compilación y firma en Android
- Descripción: Generar el paquete firmado
- Archivos/módulos: client-flutter/android/, deploy/android.md
- Dependencias: M18.18
- Criterios de aceptación:
  - el paquete instala en un móvil
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: prueba manual guiada
- Esfuerzo: M

### M18.20 — Notificaciones push
- Descripción: Integrar `firebase_messaging` con el servidor
- Archivos/módulos: client-flutter/lib/push/push.dart
- Dependencias: M18.19
- Criterios de aceptación:
  - llega un aviso de prueba
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del registro de token
- Esfuerzo: M

### M18.21 — Compilación para iOS
- Descripción: Compilar con la cuenta de Apple Developer cuando exista
- Archivos/módulos: client-flutter/ios/, deploy/ios.md
- Dependencias: M18.20
- Criterios de aceptación:
  - la app arranca en un iPhone o simulador
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: prueba manual guiada
- Esfuerzo: M

### M18.22 — Escritorio
- Descripción: Windows, macOS y Linux
- Archivos/módulos: client-flutter/windows/, macos/, linux/
- Dependencias: M18.21
- Criterios de aceptación:
  - arranca en los tres
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: prueba manual guiada
- Esfuerzo: M

### M18.23 — Localización
- Descripción: Textos en archivos de localización
- Archivos/módulos: client-flutter/lib/l10n/
- Dependencias: M18.22
- Criterios de aceptación:
  - cambiar el idioma cambia los textos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de localización
- Esfuerzo: S

### M18.24 — Retirada del prototipo web
- Descripción: Archivar `client-web` tras comprobar equivalencia
- Archivos/módulos: client-web/README.md, docs/decisiones.md
- Dependencias: M18.23
- Criterios de aceptación:
  - decisión registrada
  - el servidor no depende del prototipo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M18.25 — Cierre de M18
- Descripción: Lista de comprobación de M18, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M18-cliente-flutter.md (sección «Abierto al cierre»)
- Dependencias: M18.24
- Criterios de aceptación:
  - Cada micromilestone anterior de M18 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - partida completa en Android contra una persona y contra la CPU
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); conformidad del protocolo en CI
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
