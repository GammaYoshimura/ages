# Documentación de `edades`

> Nombre en clave provisional: `edades` (repositorios, módulos y binarios). El nombre comercial, la ambientación y el arte son propios y se definen aparte.

Juego de estrategia **por turnos sobre grid**, idéntico en mecánicas al Age of Empires de Nintendo DS, con modo online, partidas contra la CPU y versiones para web, escritorio y móvil. Gratuito, con publicidad mínima y no invasiva.

Esta carpeta es el resultado de dividir la especificación original (`especificacion-juego-aoe-ds.md`) sin perder contenido. Cada decisión vive en **un solo lugar**; el resto de documentos la enlazan.

## Cómo leer la documentación

1. Empieza por [01-vision-y-principios.md](01-vision-y-principios.md) y [02-arquitectura.md](02-arquitectura.md).
2. Las reglas del juego están en [03-reglas-del-juego.md](03-reglas-del-juego.md). Todo lo que el original no fija está marcado **[COMPLETAR]** y listado en [pendientes-del-original.md](pendientes-del-original.md).
3. El contrato cliente-servidor es [protocolo.md](protocolo.md).
4. Para saber qué hacer ahora, mira [11-roadmap.md](11-roadmap.md) y el milestone correspondiente en [roadmap/](roadmap/).
5. Las incoherencias detectadas y cómo se resolvieron están en [decisiones.md](decisiones.md).

## Archivos

| Archivo | Contenido | Secciones del original |
|---|---|---|
| [00-indice.md](00-indice.md) | Este índice y las reglas de trabajo | 0, 0.3 |
| [01-vision-y-principios.md](01-vision-y-principios.md) | Principios de diseño; ambientación y propiedad intelectual | 1, 13 |
| [02-arquitectura.md](02-arquitectura.md) | Stack, entorno y presupuesto de recursos, cliente fino, estructura del repositorio | 2, 3 |
| [03-reglas-del-juego.md](03-reglas-del-juego.md) | Ciclo de turno, reloj, comandos, movimiento, combate, economía, edades, visibilidad | 5, 6, 7 |
| [04-datos-y-base-de-datos.md](04-datos-y-base-de-datos.md) | Modelo de datos del juego y esquema PostgreSQL | 4, 9 |
| [05-servidor-lobby-y-partidas.md](05-servidor-lobby-y-partidas.md) | Fase 1 mono-instancia, persistencia, matchmaking, Fase 2 multi-servidor, desconexiones, notificaciones, concurrencia | 8 (8.1, 8.2, 8.4-8.8) |
| [protocolo.md](protocolo.md) | Contrato cliente-servidor: mensajes, ejemplos, versionado | 8.3 |
| [06-ia.md](06-ia.md) | CPU, jugador simulado, perfiles aprendidos | 10 |
| [07-cliente-ui-y-plataformas.md](07-cliente-ui-y-plataformas.md) | Interfaz, móvil/táctil, clientes y plataformas | 11 |
| [08-monetizacion-privacidad-y-cuentas.md](08-monetizacion-privacidad-y-cuentas.md) | Publicidad, privacidad, seguridad y cuentas | 12, 8.9 |
| [09-balance-y-pruebas.md](09-balance-y-pruebas.md) | Estrategia de pruebas y balance | 15 |
| [10-despliegue-y-operacion.md](10-despliegue-y-operacion.md) | Despliegue, operación, observabilidad, copias | 16, 8.10 |
| [11-roadmap.md](11-roadmap.md) | Índice del roadmap, formato y orden de ejecución | 14, 0.2 |
| [roadmap/](roadmap/) | Un archivo por milestone con sus micromilestones | 14 |
| [pendientes-del-original.md](pendientes-del-original.md) | Todo lo marcado **[COMPLETAR]** | 4, 7 |
| [decisiones.md](decisiones.md) | Incoherencias resueltas (decisión, motivo, fecha) y preguntas abiertas | — |
| [licencias-assets.md](licencias-assets.md) | Registro de origen y licencia de arte y audio | 13 |

## Reglas de trabajo (obligatorias para quien continúe)

- Cada micromilestone es **pequeño** (una sola responsabilidad) y deja el proyecto **compilando y con los tests en verde**.
- El orden permite tener algo **ejecutable y visible lo antes posible** (primero núcleo + cliente mínimo, después red y persistencia). Ver el orden de ejecución en [11-roadmap.md](11-roadmap.md).
- **No inventes valores del juego original** (costes, estadísticas, edades, unidades, reglas de casillas). Déjalos como **[COMPLETAR]**, regístralos en [pendientes-del-original.md](pendientes-del-original.md) y haz que los datos vivan en JSON en `/data` para que se rellenen sin tocar código.
- Respeta las **restricciones de hardware** de [02-arquitectura.md](02-arquitectura.md#22-entorno-y-presupuesto-de-recursos-restricción-dura) en todas las decisiones.
- **Go solo en el backend** (decisión del propietario). Las reglas del juego viven únicamente en el servidor; ningún cliente (prototipo web ni Flutter) contiene lógica de reglas, solo dibujo, entrada y comunicación.
- Lo marcado como **decisión del propietario** no se cambia sin preguntar al usuario.
- Una decisión vive en un solo lugar; el resto de documentos la enlazan.
- Se escribe en **español**. Código, identificadores y nombres de archivo siguen la convención de [decisiones.md](decisiones.md#d-03).
- Cada milestone termina con un micromilestone de **cierre**: lista de comprobación, tests de regresión y nota de qué queda abierto.

## Estado de las tareas de la sección 0

| Tarea | Estado |
|---|---|
| Dividir el documento en `/docs` | Hecha |
| Ampliar el roadmap con micromilestones (300-600) | Hecha, ver [11-roadmap.md](11-roadmap.md) |
| Resolver incoherencias y anotarlas | Hecha, ver [decisiones.md](decisiones.md); hay propuestas pendientes de confirmar por el propietario |
