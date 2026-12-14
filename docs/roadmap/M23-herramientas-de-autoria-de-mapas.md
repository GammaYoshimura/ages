# M23 — Herramientas de autoría de mapas y escenarios

> Herramienta visual local de desarrollo para crear contenido del juego sin editar JSON a mano. No forma parte del juego publicado ni se despliega en `ages.albertosolar.me`.

- Posición en el orden de ejecución: 9 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)). Se adelanta tras los dos primeros micromilestones de M5 para que el propietario pueda producir contenido mientras continúa el desarrollo de mecánicas y menús ([D-31](../decisiones.md#d-31)).
- Micromilestones: 8 (M23.01 – M23.08).
- Alcance: mapas para partidas y escenarios de historia; edición visual isométrica; salida versionable a `/data/mapas` y validación con los catálogos y esquemas. El editor solo modifica contenido. No ejecuta ni duplica reglas del juego.
- Restricción: los tipos de terreno, unidad y edificio salen de `/data`; si su catálogo sigue pendiente, el editor lo indica y no inventa valores.

## Micromilestones

### M23.01 — Contrato de mapas y escenarios editables
- Descripción: Definir el formato versionado de mapa, colocaciones iniciales y metadatos de escenario, manteniendo compatibilidad con `core/world.LoadMap`.
- Archivos/módulos: docs/04-datos-y-base-de-datos.md, data/schemas/mapa.schema.json, core/world/loadmap.go.
- Dependencias: M2.04, M4.15.
- Criterios de aceptación:
  - el esquema describe una cuadrícula rectangular, referencias a catálogos y metadatos que distinguen mapas de partida de escenarios de historia
  - un mapa existente sigue cargando y los campos desconocidos o inválidos se rechazan
  - no se añaden estadísticas ni reglas originales que estén pendientes
  - `scripts/ci.sh` en verde
- Tests: carga, compatibilidad y rechazo de mapas inválidos.
- Esfuerzo: M

Formato elegido: `version: 1`; `metadatos` con `id`, `tipo` (`partida` o `historia`), `nombre` y `descripcion` opcional; matrices `terrenos` y `recursos`; y `colocacionesIniciales` con referencias a catálogo y posición. El detalle normativo vive en [04 §4.2](../04-datos-y-base-de-datos.md#42-tile) y D-34/D-35.

### M23.02 — Validación de contenido de mapas
- Descripción: Validar dimensiones, referencias, posiciones y metadatos del formato de M23.01 desde el validador de datos.
- Archivos/módulos: tools/validador-datos, core/data/maps.go, data/schemas/mapa.schema.json.
- Dependencias: M23.01.
- Criterios de aceptación:
  - los errores indican el archivo y la posición afectada
  - los mapas correctos pasan y referencias o posiciones inválidas fallan
  - `scripts/ci.sh` en verde
- Tests: mapas válidos, terreno desconocido, filas irregulares y colocaciones fuera del grid.
- Esfuerzo: M

### M23.03 — Editor local de desarrollo
- Descripción: Crear el servicio de desarrollo local que sirve la herramienta y lee/escribe únicamente mapas bajo `/data/mapas`.
- Archivos/módulos: tools/editor-mapas/main.go, tools/editor-mapas/store.go, tools/editor-mapas/README.md.
- Dependencias: M23.02.
- Criterios de aceptación:
  - se inicia con un comando local documentado y no requiere desplegarlo en el servidor público
  - las rutas fuera de `/data/mapas` no se pueden leer ni modificar
  - la herramienta no expone operaciones de partida ni reglas de juego
  - `scripts/ci.sh` en verde
- Tests: rutas permitidas, traversal y endpoints de lectura/escritura.
- Esfuerzo: M

### M23.04 — Crear, abrir y guardar mapas
- Descripción: Interfaz de biblioteca para crear, abrir, duplicar, renombrar y guardar mapas en el proyecto.
- Archivos/módulos: tools/editor-mapas/ui, tools/editor-mapas/store.go, tools/editor-mapas/store_test.go, tools/editor-mapas/README.md.
- Dependencias: M23.03.
- Criterios de aceptación:
  - el usuario puede crear un mapa vacío, reabrirlo y conservar sus cambios
  - se evita sobrescribir otro mapa sin avisar
  - los errores de escritura se muestran sin perder el contenido sin guardar
  - `scripts/ci.sh` en verde
- Tests: interfaz servida localmente; crear, actualizar, listar, leer y renombrar JSON; conflicto de ID existente.
- Esfuerzo: M

### M23.05 — Pintura isométrica de terrenos
- Descripción: Dibujar la cuadrícula en isométrico, cambiar su tamaño y pintar casillas usando el catálogo disponible.
- Archivos/módulos: tools/editor-mapas/ui, tools/editor-mapas/store.go, scripts/ci.sh.
- Dependencias: M23.04.
- Criterios de aceptación:
  - pintar, arrastrar y rellenar casillas produce las coordenadas del grid correctas
  - el terreno se selecciona desde `/data/terrenos.json`; el editor muestra claramente si los datos están pendientes
  - deshacer y rehacer recuperan las ediciones de terreno
  - `scripts/ci.sh` en verde
- Tests: conversión de coordenadas, pintura, relleno, redimensionado, deshacer/rehacer y lectura del catálogo pendiente.
- Esfuerzo: M

### M23.06 — Colocación de elementos iniciales
- Descripción: Colocar posiciones iniciales de jugadores, unidades, edificios y recursos mediante referencias a sus catálogos.
- Archivos/módulos: tools/editor-mapas/ui, tools/editor-mapas/store.go, tools/editor-mapas/store_test.go, scripts/ci.sh.
- Dependencias: M23.05, M5.02.
- Criterios de aceptación:
  - los elementos usan IDs existentes en `/data` y el editor no inventa estadísticas
  - los catálogos incompletos no impiden guardar mapas de terreno; las opciones de colocación aparecen cuando haya datos disponibles
  - se pueden seleccionar, mover y eliminar colocaciones
  - colisiones y posiciones fuera del mapa se señalan antes de guardar
  - `scripts/ci.sh` en verde
- Tests: lectura de IDs de catálogos sin estadísticas, creación/movimiento/borrado y validación de huellas.
- Esfuerzo: M

### M23.07 — Escenarios de historia y exportación
- Descripción: Guardar metadatos de escenario de historia junto con el mapa y generar archivos listos para revisión e integración en el juego.
- Archivos/módulos: tools/editor-mapas/ui, tools/editor-mapas/store.go, core/data/maps.go, data/mapas, docs/04-datos-y-base-de-datos.md.
- Dependencias: M23.06.
- Criterios de aceptación:
  - el usuario puede etiquetar contenido para partida o historia y editar su nombre y descripción
  - guardar y exportar producen JSON validado y versionable bajo `/data/mapas`
  - no se simulan objetivos ni progresión de campaña hasta que las reglas de historia estén documentadas
  - `scripts/ci.sh` en verde
- Tests: round-trip de partida e historia; rechazo de esquema y referencias de catálogo inválidas.
- Esfuerzo: M

### M23.08 — Cierre de M23
- Descripción: Lista de comprobación del editor, regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M23-herramientas-de-autoria-de-mapas.md (sección «Abierto al cierre»).
- Dependencias: M23.07.
- Criterios de aceptación:
  - cada micromilestone anterior de M23 está cumplido
  - el propietario crea, guarda, reabre y valida un mapa isométrico y un escenario de historia
  - la herramienta funciona localmente y no se ha desplegado como parte del juego
  - sección «Abierto al cierre» rellenada
  - `scripts/ci.sh` en verde
- Tests: regresión del editor, validación y compatibilidad con `LoadMap`.
- Esfuerzo: S

## Abierto al cierre

- El propietario aún debe hacer la pasada visual en el navegador: crear, guardar, reabrir y exportar un mapa isométrico y un escenario de historia. Las pruebas automatizadas cubren la biblioteca HTTP, el JSON, la validación y las operaciones de grid/colocaciones; no sustituyen esa revisión visual.
- Los catálogos `/data/terrenos.json`, `/data/recursos.json`, `/data/unidades.json` y `/data/edificios.json` siguen incompletos y sin IDs. La herramienta los señala y mantiene deshabilitada la selección correspondiente hasta que se incorporen datos del original.
- No se definen objetivos ni progresión de campaña: faltan reglas documentadas para implementarlos.

## Cierre M23.08

- M23.01–M23.07 implementados y publicados en `main` en sus micromilestones.
- El editor se sirve solo en loopback con `go run ./tools/editor-mapas`; no se desplegó en el dominio público.
- Guardados y exportaciones pasan el esquema y las referencias de catálogo disponibles. Los escenarios de historia solo añaden metadatos documentados.
- `scripts/ci.sh` en verde; la interacción visual por parte del propietario queda anotada arriba como pendiente.
