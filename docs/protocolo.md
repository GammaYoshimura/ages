# Protocolo cliente-servidor (WebSocket, JSON)

**Versión: 0 (borrador ejecutable en M9).** Este documento es el contrato entre el servidor y los clientes. Contexto: [05](05-servidor-lobby-y-partidas.md), [02 §2.3](02-arquitectura.md#23-cliente-fino-y-núcleo-solo-en-el-servidor).

El servidor admite actualmente `v: 0`; una versión distinta recibe `VERSION_NO_SOPORTADA` y el rango admitido (`0`–`0`).

## Sobre común

Todo mensaje incluye versión, tipo y cuerpo:

```json
{ "v": 0, "tipo": "ping", "cuerpo": {} }
```

El jugador se obtiene de la sesión. El servidor fija `idJugador` y la marca temporal que usa el núcleo; no confía en valores enviados por el cliente ([D-04](decisiones.md#d-04), [03 §5.1](03-reglas-del-juego.md#51-reloj)). Ante una secuencia desfasada solicitada por `resincronizar`, reenvía `estado_completo` (D-28). Cada conexión tiene límites de tamaño y frecuencia.

## Cliente → servidor

### `unirse`

```json
{ "v": 0, "tipo": "unirse", "cuerpo": { "partidaId": "p-demo", "token": "token-de-prueba" } }
```

### `comando`

`idComando` identifica la intención y `seq` crece por jugador. El servidor añade `idJugador` a la orden interna:

```json
{ "v": 0, "tipo": "comando", "cuerpo": { "idComando": "c-0001", "seq": 1, "comando": "MOVER", "idUnidad": 7, "destino": { "x": 4, "y": 3 } } }
```

Para atacar, el cliente identifica a la unidad propia y al objetivo. El servidor calcula el daño y avanza el RNG; cualquier valor de daño incluido por el cliente se ignora.

```json
{ "v": 0, "tipo": "comando", "cuerpo": { "idComando": "c-0002", "seq": 2, "comando": "ATACAR", "idUnidad": 7, "idObjetivo": 8 } }
```

### `consulta`

Las consultas no cambian el estado y tienen un límite de frecuencia propio.

```json
{ "v": 0, "tipo": "consulta", "cuerpo": { "idConsulta": "q-1", "consulta": "alcance_unidad", "idUnidad": 7 } }
```

```json
{ "v": 0, "tipo": "consulta", "cuerpo": { "idConsulta": "q-2", "consulta": "objetivos_unidad", "idUnidad": 7 } }
```

```json
{ "v": 0, "tipo": "consulta", "cuerpo": { "idConsulta": "q-3", "consulta": "estimar_daño", "idUnidad": 7, "idObjetivo": 8 } }
```

```json
{ "v": 0, "tipo": "consulta", "cuerpo": { "idConsulta": "q-4", "consulta": "validar_colocacion", "tipoEdificio": "edificio-ficticio", "posicion": { "x": 4, "y": 3 } } }
```

### `rendirse`

```json
{ "v": 0, "tipo": "rendirse", "cuerpo": { "idComando": "c-0002", "seq": 2 } }
```

### `ping`

```json
{ "v": 0, "tipo": "ping", "cuerpo": { "marca": "latido-1" } }
```

### `resincronizar`

El cliente comunica la última secuencia de estado que aplicó. Si no coincide con la secuencia del servidor, este devuelve `estado_completo`.

```json
{ "v": 0, "tipo": "resincronizar", "cuerpo": { "partidaId": "p-demo", "seqEstado": 40 } }
```

## Servidor → cliente

### `estado_completo`

```json
{ "v": 0, "tipo": "estado_completo", "cuerpo": { "partidaId": "p-demo", "seqEstado": 0, "estado": { "turno": 0, "jugadorActivo": 1, "fase": "turno" } } }
```

### `eventos`

```json
{ "v": 0, "tipo": "eventos", "cuerpo": { "seqEstado": 41, "eventos": [ { "evento": "UNIDAD_MOVIDA", "idUnidad": 7, "origen": { "x": 3, "y": 3 }, "destino": { "x": 4, "y": 3 }, "camino": [ { "x": 3, "y": 3 }, { "x": 4, "y": 3 } ] } ] } }
```

Un ataque emite `DAÑO` con el daño realmente aplicado y `accionConsumida: true` para sincronizar la acción del atacante. Si el objetivo queda derrotado, después se emite `UNIDAD_MUERTA`.

```json
{ "v": 0, "tipo": "eventos", "cuerpo": { "seqEstado": 42, "eventos": [ { "evento": "DAÑO", "idAtacante": 7, "idObjetivo": 8, "daño": 5, "accionConsumida": true } ] } }
```

### `error_comando`

```json
{ "v": 0, "tipo": "error_comando", "cuerpo": { "idComando": "c-0001", "codigo": "FUERA_DE_TURNO", "motivo": "No es tu turno" } }
```

### `respuesta_consulta`

```json
{ "v": 0, "tipo": "respuesta_consulta", "cuerpo": { "idConsulta": "q-1", "casillas": [ { "x": 4, "y": 3, "coste": 2 } ] } }
```

```json
{ "v": 0, "tipo": "respuesta_consulta", "cuerpo": { "idConsulta": "q-2", "objetivos": [ 8 ] } }
```

```json
{ "v": 0, "tipo": "respuesta_consulta", "cuerpo": { "idConsulta": "q-3", "dañoMinimo": 0, "dañoMaximo": 0 } }
```

`objetivos_unidad` devuelve IDs de unidades enemigas vivas al alcance, ordenados por ID. `estimar_daño` requiere una unidad propia y un objetivo enemigo al alcance; calcula usando los catálogos del servidor sin consumir RNG. Sus valores son pendientes en `/data`, y los ejemplos no representan valores originales.

```json
{ "v": 0, "tipo": "respuesta_consulta", "cuerpo": { "idConsulta": "q-4", "valido": false, "motivo": "casilla no disponible" } }
```

Si una consulta supera su límite de frecuencia, el servidor responde con `error_consulta` y conserva `idConsulta` para asociar el error ([D-27](decisiones.md#d-27)):

```json
{ "v": 0, "tipo": "error_consulta", "cuerpo": { "idConsulta": "q-5", "codigo": "LIMITE_DE_FRECUENCIA", "motivo": "límite de consultas por segundo excedido" } }
```

Los resultados son ejemplos de forma del mensaje, no valores del juego. En particular, los valores de combate y colocación siguen pendientes en `/data`.

### `cambio_turno`

Las marcas de tiempo de este evento las calcula el servidor en UTC.

```json
{ "v": 0, "tipo": "cambio_turno", "cuerpo": { "jugadorActivo": 1, "inicioUtc": "2026-12-10T10:00:00Z", "limiteUtc": "2026-12-10T10:01:00Z", "ahoraUtc": "2026-12-10T10:00:00Z" } }
```

### `fin_partida`

```json
{ "v": 0, "tipo": "fin_partida", "cuerpo": { "ganador": 2, "motivo": "rendirse" } }
```

### `pong`

```json
{ "v": 0, "tipo": "pong", "cuerpo": { "marca": "latido-1" } }
```

## Códigos de error previstos

Lista abierta: `FUERA_DE_TURNO`, `TIEMPO_AGOTADO`, `COMANDO_DUPLICADO`, `NO_ALCANZABLE`, `UNIDAD_AJENA`, `RECURSOS_INSUFICIENTES`, `VERSION_NO_SOPORTADA`, `LIMITE_DE_FRECUENCIA`.

Los nombres del protocolo van en español; los valores concretos del juego son ids neutros y viven en `/data` ([01 §13](01-vision-y-principios.md#13-ambientación-propia-y-propiedad-intelectual)).

## Versionado

- Cambios compatibles (campos opcionales nuevos): sin subir versión mayor.
- Cambios incompatibles: sube `v`; el servidor responde `VERSION_NO_SOPORTADA` y cierra con el rango soportado.
- Los ejemplos se ejecutan como fixtures del sobre v0 en M9.20; las consultas se ejercitan contra el servidor en M9.21.
