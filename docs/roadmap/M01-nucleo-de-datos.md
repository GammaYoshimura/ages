# M1 — Núcleo de datos

> Tipos, RNG con semilla, carga y validación de `/data` contra esquema, generador de ids.

- Posición en el orden de ejecución: 2 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 17 (M1.01 – M1.17).

## Micromilestones

### M1.01 — Tipos de identificador y posición
- Descripción: `UnitID`, `BuildingID`, `PlayerID` como tipos distintos y `Pos{X,Y}`
- Archivos/módulos: core/model/ids.go
- Dependencias: M0.12
- Criterios de aceptación:
  - compila
  - un `UnitID` no se asigna a un `BuildingID` sin conversión
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestPosIgualdad
- Esfuerzo: S

### M1.02 — Generador de ids determinista
- Descripción: Contador guardado en el estado que entrega ids únicos y crecientes
- Archivos/módulos: core/model/idgen.go
- Dependencias: M1.01
- Criterios de aceptación:
  - dos generadores con el mismo estado producen la misma secuencia
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestIDGenDeterminista
- Esfuerzo: S

### M1.03 — RNG con semilla (implementación propia)
- Descripción: PCG propio, no `math/rand`, para que la secuencia no cambie entre versiones de Go
- Variante aprobada: PCG32 XSH-RR con estado de 64 bits, selector de flujo fijo `54` e inicialización de `pcg32_srandom_r`. La semilla `42` reproduce la salida publicada de [`pcg32-demo`](https://www.pcg-random.org/using-pcg-c-basic.html).
- Archivos/módulos: core/rng/rng.go
- Dependencias: M1.02
- Criterios de aceptación:
  - una semilla fija produce una secuencia conocida
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRNGVectores
- Esfuerzo: M

### M1.04 — Estado serializable del RNG
- Descripción: `State()` y `FromState()` para guardarlo en `GameState`
- Archivos/módulos: core/rng/state.go
- Dependencias: M1.03
- Criterios de aceptación:
  - guardar y restaurar continúa la misma secuencia
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRNGRoundtrip
- Esfuerzo: S

### M1.05 — Utilidades del RNG
- Descripción: `IntN` y `RangeInt(min,max)` sin sesgo
- Archivos/módulos: core/rng/util.go
- Dependencias: M1.04
- Criterios de aceptación:
  - los valores caen en rango en 1e6 muestras
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestRNGRangos
- Esfuerzo: S

### M1.06 — GameState mínimo
- Descripción: Campos de 04 §4.1: seed, rngState, turno, jugadorActivo, config, fase
- Archivos/módulos: core/model/state.go
- Dependencias: M1.05
- Criterios de aceptación:
  - `NewState(seed, cfg)` compila y devuelve el estado inicial
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestNewState
- Esfuerzo: S

### M1.07 — Tipos Tile, Unit, Building y Player
- Descripción: Structs con los campos de 04 §4.2-4.4, sin valores de juego
- Archivos/módulos: core/model/tile.go, unit.go, building.go, player.go
- Dependencias: M1.06
- Criterios de aceptación:
  - compilan
  - los valores cero son válidos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestZeroValues
- Esfuerzo: S

### M1.08 — Clonado profundo del estado
- Descripción: `State.Clone()` sin memoria compartida
- Archivos/módulos: core/model/clone.go
- Dependencias: M1.07
- Criterios de aceptación:
  - modificar el clon no altera el original
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCloneIndependiente
- Esfuerzo: M

### M1.09 — Serialización del estado
- Descripción: Codificación determinista con versión de formato
- Archivos/módulos: core/model/codec.go
- Dependencias: M1.08
- Criterios de aceptación:
  - el roundtrip da un estado igual y los mismos bytes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCodecRoundtrip, TestCodecBytesEstables
- Esfuerzo: M

### M1.10 — Esquemas JSON de /data
- Descripción: Esquemas de terrenos, recursos, unidades, edificios, edades, tecnologías y ventajas, con valores nulos permitidos
- Archivos/módulos: data/schemas/*.schema.json
- Dependencias: M1.09
- Criterios de aceptación:
  - cada esquema valida contra el metaesquema
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSchemasValidos
- Esfuerzo: M

### M1.11 — Archivos de datos esqueleto
- Descripción: JSON con listas vacías y `"completo": false`, sin inventar valores
- Archivos/módulos: data/*.json
- Dependencias: M1.10
- Criterios de aceptación:
  - validan contra su esquema en modo desarrollo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestEsqueletoValida
- Esfuerzo: S

### M1.12 — Datos ficticios de prueba
- Descripción: Fixtures sintéticos marcados como ficticios, solo para tests
- Archivos/módulos: core/testdata/*.json
- Dependencias: M1.11
- Criterios de aceptación:
  - los fixtures validan contra los esquemas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestFixturesValidan
- Esfuerzo: S

### M1.13 — Cargador de datos
- Descripción: `data.Load(dir)` devuelve estructuras tipadas
- Archivos/módulos: core/data/loader.go
- Dependencias: M1.12
- Criterios de aceptación:
  - carga los fixtures
  - falla si falta un archivo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestLoadFixtures
- Esfuerzo: M

### M1.14 — Validación contra esquema
- Descripción: Validador en Go puro integrado en `Load`
- Archivos/módulos: core/data/validate.go
- Dependencias: M1.13
- Criterios de aceptación:
  - un archivo mal formado da error con la ruta del campo
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestValidacionErrores
- Esfuerzo: M

### M1.15 — Modos desarrollo y release
- Descripción: En release, `null` o `completo:false` falla; en desarrollo avisa
- Archivos/módulos: core/data/mode.go
- Dependencias: M1.14
- Criterios de aceptación:
  - `Load` en release sobre el esqueleto falla y lista los pendientes
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestModoRelease
- Esfuerzo: S

### M1.16 — Validador de datos por línea de comandos
- Descripción: CLI que ejecuta `Load` y resume los pendientes
- Archivos/módulos: tools/validador-datos/main.go, Makefile
- Dependencias: M1.15
- Criterios de aceptación:
  - `make validate-data` imprime un resumen
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCLIValidador
- Esfuerzo: S

### M1.17 — Cierre de M1
- Descripción: Lista de comprobación de M1, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M01-nucleo-de-datos.md (sección «Abierto al cierre»)
- Dependencias: M1.16
- Criterios de aceptación:
  - Cada micromilestone anterior de M1 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - verificar que `/data` no contiene valores inventados
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); test de determinismo del RNG y del codec en CI
- Esfuerzo: S

## Abierto al cierre

### Lista de comprobación

- [x] Identificadores y posiciones tipados, contador de IDs determinista y RNG verificado contra los vectores de referencia (M1.01–M1.05).
- [x] Estado inicial, modelos de juego, clonado profundo e instantáneas reproducibles (M1.06–M1.09).
- [x] Siete esquemas válidos, catálogos de `/data` marcados como incompletos y catálogos ficticios separados para las pruebas (M1.10–M1.12).
- [x] Carga tipada, errores de validación que indican el archivo y el campo, y modos de desarrollo y release comprobados con el validador de línea de comandos (M1.13–M1.16).
- [x] Regresión de cierre en un clon limpio con `make test`, pruebas de determinismo del RNG y del codec, y `./scripts/ci.sh` completo (M1.17).

### Pendientes

- Los siete catálogos de `/data` tienen `completo: false` y contenido vacío. Los valores que faltan siguen en [pendientes-del-original.md](../pendientes-del-original.md).
- La rejilla, la carga de mapas y las primeras pruebas de movimiento corresponden a [M2](M02-mapa-y-movimiento.md).
