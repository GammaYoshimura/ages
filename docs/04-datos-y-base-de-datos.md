# 04 — Datos y base de datos

## 4. Modelo de datos del juego

### 4.1 Estado de la partida

```
GameState {
  seed, rngState
  turno: número de día
  jugadorActivo
  mapa: Tile[][]
  unidades: Map<id, Unit>
  edificios: Map<id, Building>
  jugadores: Player[]       // recursos, edad, tecnologías, visión
  config: { limiteTurnoMs: 60000, direccionesMovimiento: 4 o 8, modoContadorTurnos: por_jugador o por_ronda, ... }
  limiteTurnoUTC: instante UTC o ausente antes del primer inicio de turno
  fase: "turno" | "fin"
}
```

Las instantáneas usan JSON determinista con un sobre que contiene `version` (inicialmente `1`) y `estado`. Un mismo estado produce los mismos bytes y las versiones desconocidas se rechazan. La compresión de las instantáneas persistidas se incorpora en [M13](roadmap/M13-persistencia-en-postgresql.md).

`direccionesMovimiento` debe configurarse como `4` u `8` para poder mover. La selección que corresponda al original sigue pendiente en [P-10](pendientes-del-original.md#derivados-no-marcados-pero-necesarios-para-implementar).

`modoContadorTurnos` debe configurarse como `por_jugador` o `por_ronda`; cuál corresponde al original sigue pendiente en [P-15](pendientes-del-original.md#derivados-no-marcados-pero-necesarios-para-implementar).

### 4.2 Tile
Terreno (tipo, coste de movimiento, transitable, bonus de defensa), recurso opcional (tipo, cantidad), ocupante (unidad, edificio o ninguno). En los archivos versionados de mapa (`version: 1`), `metadatos` identifica el mapa con `id`, `tipo` (`partida` o `historia`), `nombre` y descripción opcional. `terrenos` es una matriz rectangular de IDs de terreno o `null` para casillas sin pintar de un borrador; `LoadMap` rechaza casillas sin terreno antes de usarlas en una partida. `recursos`, si aparece, es una matriz paralela de objetos `{ "tipo": id, "cantidad": número }` o `null`; ambas matrices comparten dimensiones. `colocacionesIniciales`, si aparece, referencia jugador, categoría (`unidad` o `edificio`), ID de catálogo y posición, sin incluir estadísticas. Los mapas legados sin versión siguen cargando mediante `LoadMap`; el editor M23 valida cada guardado y exportación contra `data/schemas/mapa.schema.json` y las referencias de catálogo disponibles.

### 4.3 Unit
Id, tipo, dueño, posición, vida actual y máxima, daño base, puntos de movimiento por turno y restantes, acciones por turno y restantes, orden persistente opcional, inventario si aplica. Los valores se cargan de `/data/unidades.json` y siguen pendientes cuando el original no los proporciona.

### 4.4 Building
Id, tipo, dueño, posición y huella, vida, estado (en construcción o completo), cola de producción.

Valores de cada tipo en `/data` como JSON **[COMPLETAR con el juego original]**, validados contra un esquema.

### 4.5 Archivos de `/data` y política de pendientes

- Archivos previstos: `terrenos.json`, `recursos.json`, `unidades.json`, `edificios.json`, `edades.json`, `tecnologias.json`, `ventajas.json`, `combate.json` y `mapas/`, con sus esquemas en `data/schemas/`. Los nombres visibles viven en archivos de localización ([01 §13](01-vision-y-principios.md#13-ambientación-propia-y-propiedad-intelectual)).
- Cada catálogo lleva `completo` y un campo de contenido con el nombre del archivo sin la extensión. Los esquemas usan [JSON Schema 2020-12](https://json-schema.org/draft/2020-12).
- `core/data.Load` recibe del servidor o de la herramienta un `fs.FS` con los catálogos y su subdirectorio `schemas/`. La validación lee los esquemas de ese árbol.
- Mientras falten valores, los archivos llevan `"completo": false` y listas vacías o valores `null`. En **modo desarrollo**, `Load` devuelve esas rutas en `Definitions.Pending`. En **modo release**, `LoadRelease` rechaza ambos casos y enumera todas las rutas pendientes. Las pruebas de juego usan datos ficticios de `core/testdata` ([D-13](decisiones.md#d-13)).
- `make validate-data` muestra el resumen en modo desarrollo. Para exigir datos completos, ejecuta `go run ./tools/validador-datos -release`.

## 9. Base de datos (esquema inicial, PostgreSQL)

Tablas mínimas (las migraciones se versionan en `/server/migrations`):

- `usuarios` (id, tipo [invitado|cuenta], nombre, correo opcional, creado, ultimo_acceso, eliminado)
- `credenciales_externas` (usuario_id, proveedor, id_externo)
- `dispositivos` (usuario_id, plataforma, token_push, activo)
- `ranking` (usuario_id, modo, puntuacion, partidas, victorias)
- `partidas` (id, modo, estado, semilla, config jsonb, servidor_id, turno, jugador_activo, limite_turno_utc, creada, terminada, ganador)
- `partida_jugadores` (partida_id, usuario_id | bot_perfil_id, asiento, resultado)
- `comandos` (partida_id, seq, jugador, tipo, payload, ts)
- `instantaneas` (partida_id, turno, estado bytea comprimido)
- `servidores_partida` (id, direccion, capacidad, carga, ultimo_latido) — Fase 2
- `notificaciones_cola` (id, usuario_id, tipo, payload, programada, enviada, intentos)
- `bot_perfiles` (id, nombre, avatar, estilo, nivel, parametros jsonb) y `perfil_humano_agregado` (estadísticas anónimas para entrenar bots)

Índices por `(estado, limite_turno_utc)` para localizar turnos que vencen, por `(servidor_id, estado)` y por `(partida_id, seq)`.

Copia de seguridad: ver [10 §Copias de seguridad](10-despliegue-y-operacion.md#copias-de-seguridad).
