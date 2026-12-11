# M0 — Base del proyecto

> Repositorio, módulo Go, estructura de carpetas, Makefile, compilación `arm64`, linters, CI local. |

- Posición en el orden de ejecución: 1 de 24 (ver [11-roadmap.md](../11-roadmap.md#orden-de-ejecucion)).
- Micromilestones: 12 (M0.01 – M0.12).

## Micromilestones

### M0.01 — Inicializar repositorio y módulo Go
- Descripción: Crear el repositorio git y `go.mod` (módulo `edades`) con `.gitignore` y README mínimo
- Archivos/módulos: go.mod, .gitignore, README.md, .gitattributes, scripts/ci.sh
- Dependencias: ninguna
- Criterios de aceptación:
  - `go build ./...` termina sin errores
  - `scripts/ci.sh` compila desde el primer commit y ejecuta vet y tests cuando hay paquetes Go. M0.09 amplía el script con el resto de las comprobaciones.
- Tests: ninguno (sin código aún). La CI activa `go vet ./...` cuando se añade el primer paquete en M0.03.
- Esfuerzo: S

### M0.02 — Estructura de carpetas
- Descripción: Crear los directorios de la estructura inicial de [02 §3](../02-arquitectura.md#3-estructura-del-repositorio) y conservar los directorios vacíos con un `.gitkeep`
- Archivos/módulos: core/, server/, client-web/, data/, tools/, deploy/, docs/, scripts/check-layout.sh
- Dependencias: M0.01
- Criterios de aceptación:
  - `scripts/check-layout.sh` confirma que existen todas las carpetas
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: script `check-layout.sh` ejecutado en CI
- Esfuerzo: S

### M0.03 — Paquete core con test de humo
- Descripción: Añadir `core/doc.go` y un test trivial
- Archivos/módulos: core/doc.go, core/smoke_test.go
- Dependencias: M0.02
- Criterios de aceptación:
  - `go test ./...` pasa
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestSmoke
- Esfuerzo: S

### M0.04 — Makefile básico
- Descripción: Targets `build`, `test`, `vet`, `fmt` y `clean`
- Archivos/módulos: Makefile
- Dependencias: M0.03
- Criterios de aceptación:
  - `make test` ejecuta los tests
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M0.05 — Binario servidor mínimo
- Descripción: `main` que imprime la versión con `-version` y sale
- Archivos/módulos: server/cmd/edades-server/main.go, server/internal/version/version.go
- Dependencias: M0.04
- Criterios de aceptación:
  - `go run ./server/cmd/edades-server -version` imprime la versión
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestVersion
- Esfuerzo: S

### M0.06 — Compilación cruzada linux/arm64
- Descripción: Target `make build-arm64` con `CGO_ENABLED=0`
- Archivos/módulos: Makefile, scripts/check-arm64.sh
- Dependencias: M0.05
- Criterios de aceptación:
  - `file` sobre el binario indica ARM aarch64 y enlazado estático
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: `check-arm64.sh`
- Esfuerzo: S

### M0.07 — Configuración de linters
- Descripción: `golangci-lint` con govet, staticcheck, errcheck y gofmt
- Archivos/módulos: .golangci.yml, Makefile
- Dependencias: M0.06
- Criterios de aceptación:
  - `make lint` sin avisos
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M0.08 — Comprobación de pureza del núcleo
- Descripción: Test que falla si `core` importa net, database/sql, os o time.Now
- Archivos/módulos: core/purity_test.go, Makefile
- Dependencias: M0.07
- Criterios de aceptación:
  - `make check-core-pure` pasa
  - añadir `import "net"` en core lo hace fallar
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: TestCorePurity
- Esfuerzo: M

### M0.09 — CI local
- Descripción: Script que ejecuta fmt, vet, lint, test, pureza y build-arm64
- Archivos/módulos: scripts/ci.sh
- Dependencias: M0.08
- Criterios de aceptación:
  - `./scripts/ci.sh` termina con código 0
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M0.10 — Hook pre-push opcional
- Descripción: `make hooks` instala un hook que lanza `ci.sh`
- Archivos/módulos: scripts/hooks/pre-push, Makefile
- Dependencias: M0.09
- Criterios de aceptación:
  - un push con la CI rota queda bloqueado
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M0.11 — Guía de contribución y convenciones
- Descripción: Documentar nombres (D-03), errores y logs en CONTRIBUTING.md
- Archivos/módulos: CONTRIBUTING.md
- Dependencias: M0.10
- Criterios de aceptación:
  - el archivo enlaza a docs/decisiones.md y a 00-indice.md
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: ninguno nuevo
- Esfuerzo: S

### M0.12 — Cierre de M0
- Descripción: Lista de comprobación de M0, tests de regresión y nota de lo que queda abierto.
- Archivos/módulos: docs/roadmap/M00-base-del-proyecto.md (sección «Abierto al cierre»)
- Dependencias: M0.11
- Criterios de aceptación:
  - Cada micromilestone anterior de M0 cumplido
  - Sección «Abierto al cierre» de este archivo rellenada
  - `ci.sh` completo verde en limpio
  - `scripts/ci.sh` en verde (el proyecto compila y los tests pasan)
- Tests: Suite completa de regresión (`make test`); CI completa
- Esfuerzo: S

## Abierto al cierre

### Lista de comprobación

- [x] Repositorio `edades`, módulo Go y estructura inicial verificados (M0.01–M0.03).
- [x] Objetivos básicos de Make, versión del ejecutable y compilación cruzada verificados (M0.04–M0.06). El binario estático ejecutó `-version` en el servidor ARM64.
- [x] Linters, pureza del núcleo y CI completa en verde (M0.07–M0.09). La prueba de pureza rechazó una importación de `net` y una referencia a `time.Now` introducidas temporalmente.
- [x] Hook opcional y guía de contribución verificados (M0.10–M0.11). El hook bloqueó un push con la CI rota y lo permitió tras corregirlo.
- [x] Regresión de cierre con `make test` y `./scripts/ci.sh` en una copia limpia (M0.12).

### Pendientes

- El modelo de juego y la carga de datos corresponden a [M1](M01-nucleo-de-datos.md).
- `ages.albertosolar.me` tiene Caddy y un certificado de origen de Let's Encrypt. La respuesta provisional es HTTP 503 hasta que se despliegue el servidor HTTP de [M9](M09-servidor-minimo-y-protocolo-v0.md). El servidor tiene 4 GiB de swap y `vm.swappiness=10`.
