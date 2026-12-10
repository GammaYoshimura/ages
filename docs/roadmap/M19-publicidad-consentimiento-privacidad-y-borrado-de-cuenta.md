# M19 — Publicidad, consentimiento, privacidad y borrado de cuenta

> Anuncios mínimos, consentimiento UMP, política de privacidad y borrado desde la app.

- Posición en el orden de ejecución: 20 de 23 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 12 (M19.01 – M19.12).

## Micromilestones

### M19.01 — Política de privacidad (borrador)
- Descripción: Redactar la política incluyendo el uso de movimientos anonimizados para bots
- Archivos/módulos: docs/privacidad.md
- Dependencias: M18.25
- Criterios de aceptación:
  - cubre datos recogidos, bots y borrado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: M

### M19.02 — Consentimiento UMP
- Descripción: Integrar el mensaje de consentimiento
- Archivos/módulos: client-flutter/lib/ads/consent.dart
- Dependencias: M19.01
- Criterios de aceptación:
  - el mensaje aparece en el EEE antes de pedir anuncios
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del flujo de consentimiento
- Esfuerzo: M

### M19.03 — Inicialización de AdMob
- Descripción: Inicializar solo con consentimiento
- Archivos/módulos: client-flutter/lib/ads/ads.dart
- Dependencias: M19.02
- Criterios de aceptación:
  - sin consentimiento no se piden anuncios
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSinConsentimiento
- Esfuerzo: S

### M19.04 — Banner en menús y lobby
- Descripción: Banner discreto fuera de partida
- Archivos/módulos: client-flutter/lib/ads/banner.dart
- Dependencias: M19.03
- Criterios de aceptación:
  - el banner aparece en menús y lobby
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de ubicación
- Esfuerzo: S

### M19.05 — Vídeo con recompensa opcional
- Descripción: Vídeo a cambio de una recompensa menor
- Archivos/módulos: client-flutter/lib/ads/rewarded.dart
- Dependencias: M19.04
- Criterios de aceptación:
  - solo se ofrece de forma voluntaria
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del flujo
- Esfuerzo: M

### M19.06 — Nunca durante una partida con reloj
- Descripción: Bloquear anuncios mientras corre el reloj
- Archivos/módulos: client-flutter/lib/ads/policy.dart
- Dependencias: M19.05
- Criterios de aceptación:
  - ningún anuncio con una partida activa
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSinAnunciosEnPartida
- Esfuerzo: S

### M19.07 — Banner web discreto
- Descripción: Banner en la versión web si existe
- Archivos/módulos: client-flutter/lib/ads/web.dart
- Dependencias: M19.06
- Criterios de aceptación:
  - ubicación fuera de la partida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test de ubicación
- Esfuerzo: S

### M19.08 — Eliminación de cuenta desde la app
- Descripción: Pantalla y llamada al servidor
- Archivos/módulos: client-flutter/lib/ui/delete_account.dart
- Dependencias: M19.07
- Criterios de aceptación:
  - la cuenta se elimina tras confirmar
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del flujo
- Esfuerzo: S

### M19.09 — Borrado en servidor
- Descripción: Eliminar o anonimizar datos personales
- Archivos/módulos: server/internal/lobby/delete.go
- Dependencias: M19.08
- Criterios de aceptación:
  - tras el borrado no quedan datos personales
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestBorradoCuenta
- Esfuerzo: M

### M19.10 — Sign in with Apple
- Descripción: Ofrecerlo si hay inicio de sesión de terceros en iOS
- Archivos/módulos: server/internal/lobby/external.go, client-flutter/lib/auth/apple.dart
- Dependencias: M19.09
- Criterios de aceptación:
  - se inicia sesión en iOS
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: test del flujo
- Esfuerzo: M

### M19.11 — Diseño preparado para quitar anuncios
- Descripción: Bandera de configuración sin compra implementada
- Archivos/módulos: client-flutter/lib/ads/policy.dart
- Dependencias: M19.10
- Criterios de aceptación:
  - con la bandera activa no hay anuncios
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestBanderaSinAnuncios
- Esfuerzo: S

### M19.12 — Cierre de M19
- Descripción: Lista de comprobación de M19, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M19-publicidad-consentimiento-privacidad-y-borrado-de-cuenta.md (sección «Abierto al cierre»)
- Dependencias: M19.11
- Criterios de aceptación:
  - Cada micromilestone anterior de M19 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - revisión de la política de privacidad con el comportamiento real
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); pruebas de consentimiento y de borrado
- Esfuerzo: S

## Abierto al cierre

_(se rellena al ejecutar el micromilestone de cierre)_
