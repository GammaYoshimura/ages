# Protocolo cliente-servidor (WebSocket, JSON)

**Versión del protocolo: 0 (borrador).** Este documento es el contrato entre el servidor y los dos clientes (prototipo web y Flutter). Debe ser estable y versionado; se concreta y se ejecuta contra el servidor en el milestone [M9](roadmap/M09-servidor-minimo-y-protocolo-v0.md). Contexto: [05](05-servidor-lobby-y-partidas.md), [02 §2.3](02-arquitectura.md#23-cliente-fino-y-núcleo-solo-en-el-servidor).

## Mensajes (del original, sección 8.3)

Cliente → servidor: `unirse`, `comando`, `consulta` (previsualizaciones), `rendirse`, `ping`.

Servidor → cliente: `estado_completo`, `eventos`, `error_comando`, `respuesta_consulta`, `cambio_turno` (con inicio y límite), `fin_partida`, `pong`.

Consultas de previsualización (no cambian el estado): `alcance_unidad` (casillas alcanzables y coste), `objetivos_unidad` (objetivos atacables), `estimar_daño` (rango de daño esperado), `validar_colocacion` (edificios). Con límite de frecuencia propio.

Reglas generales:
- Mensajes con **versión de protocolo**.
- Ante cualquier discrepancia, el servidor reenvía `estado_completo`.
- Límite de mensajes por segundo y tamaño máximo por conexión.
- El servidor no confía en el cliente: el jugador se deduce de la sesión ([D-04](decisiones.md#d-04)).

## Sobre y ejemplos (propuesta v0, a validar en M9)

Todo mensaje es un objeto JSON con sobre común:

```json
{ "v": 0, "tipo": "comando", "cuerpo": { } }
```

`comando` (cliente → servidor). `idComando` identifica la intención; `seq` es creciente por jugador y se usa para ignorar duplicados:

```json
{ "v": 0, "tipo": "comando",
  "cuerpo": { "idComando": "c-0001", "seq": 12, "comando": "MOVER",
              "idUnidad": 7, "destino": { "x": 4, "y": 3 } } }
```

`consulta` y `respuesta_consulta`:

```json
{ "v": 0, "tipo": "consulta", "cuerpo": { "idConsulta": "q-9", "consulta": "alcance_unidad", "idUnidad": 7 } }
{ "v": 0, "tipo": "respuesta_consulta",
  "cuerpo": { "idConsulta": "q-9", "casillas": [ { "x": 4, "y": 3, "coste": 2 } ] } }
```

`eventos` (servidor → cliente) y `cambio_turno`:

```json
{ "v": 0, "tipo": "eventos",
  "cuerpo": { "seqEstado": 41, "eventos": [ { "evento": "UNIDAD_MOVIDA", "idUnidad": 7, "camino": [ { "x": 3, "y": 3 }, { "x": 4, "y": 3 } ] } ] } }
{ "v": 0, "tipo": "cambio_turno",
  "cuerpo": { "jugadorActivo": 1, "inicioUtc": "2026-12-10T10:00:00Z", "limiteUtc": "2026-12-10T10:01:00Z", "ahoraUtc": "2026-12-10T10:00:00Z" } }
```

`error_comando`:

```json
{ "v": 0, "tipo": "error_comando", "cuerpo": { "idComando": "c-0001", "codigo": "FUERA_DE_TURNO", "motivo": "No es tu turno" } }
```

Códigos de error previstos (lista abierta): `FUERA_DE_TURNO`, `TIEMPO_AGOTADO`, `COMANDO_DUPLICADO`, `NO_ALCANZABLE`, `UNIDAD_AJENA`, `RECURSOS_INSUFICIENTES`, `VERSION_NO_SOPORTADA`, `LIMITE_DE_FRECUENCIA`.

Los nombres de campos y mensajes van en español; los valores concretos de juego (tipos de unidad, etc.) son ids neutros de `/data` ([01 §13](01-vision-y-principios.md#13-ambientación-propia-y-propiedad-intelectual)).

## Versionado

- Cambios compatibles (campos opcionales nuevos): sin subir versión mayor.
- Cambios incompatibles: sube `v`; el servidor responde `VERSION_NO_SOPORTADA` y cierra con el rango soportado.
- Los ejemplos de este archivo se guardan como fixtures JSON y se ejecutan contra el servidor en cada cambio; los dos clientes los reutilizan como pruebas de conformidad.
