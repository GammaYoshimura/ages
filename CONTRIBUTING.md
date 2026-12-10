# Contribuir a edades

## Flujo de trabajo

Sigue las [reglas de trabajo](docs/00-indice.md#reglas-de-trabajo-obligatorias-para-quien-continúe) y el [orden del roadmap](docs/11-roadmap.md#orden-de-ejecucion). Completa un micromilestone cada vez, verifica sus criterios y ejecuta la CI antes de publicar el commit. Al cerrar un milestone, registra lo que queda abierto en su archivo del roadmap.

## Verificación local

Ten en el `PATH` Go 1.26, Bash, GNU Make, `file` y una versión de `golangci-lint` compatible con Go 1.26 y con la configuración v2. En Windows, se puede usar Git Bash con un GNU Make nativo para Windows.

- `make fmt` aplica el formato de Go.
- `make test` ejecuta las pruebas Go.
- `./scripts/ci.sh` ejecuta todas las comprobaciones, incluida la compilación Linux ARM64.
- `make hooks` activa el hook opcional que ejecuta la CI en el árbol de trabajo antes de un push.

## Convenciones

- Aplica la [convención de nombres D-03](docs/decisiones.md#d-03) al código y a los formatos que cruza el protocolo.
- Para rechazar un comando, usa el mensaje y los códigos definidos en el [protocolo](docs/protocolo.md). Conserva el motivo que el cliente necesita para explicar el rechazo.
- En Go, añade contexto a los errores al propagarlos y conserva la causa con `%w` cuando el llamador necesite inspeccionarla.
- Registra los fallos operativos en el servidor con campos que identifiquen la operación y la causa. La [documentación de operación](docs/10-despliegue-y-operacion.md#810-observabilidad) define el uso de registros estructurados y métricas.
