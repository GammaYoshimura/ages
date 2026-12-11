# 03 — Reglas del juego

Todo valor concreto del juego original (costes, estadísticas, edades, unidades, reglas de casillas) vive en `/data` y está pendiente: ver [pendientes-del-original.md](pendientes-del-original.md). Estas reglas viven **solo en el servidor** ([02 §2.3](02-arquitectura.md#23-cliente-fino-y-núcleo-solo-en-el-servidor)).

## 5. Ciclo de turno ("día")

1. Empieza el día del jugador activo: se restauran puntos de movimiento y acciones, avanzan producción y construcción, se ejecutan las órdenes persistentes.
2. El jugador emite comandos en el orden que quiera.
3. El turno termina cuando ocurre **una** de estas cosas:
   - el jugador pulsa **"Finalizar día"**,
   - se agota el **límite de 60 segundos**,
   - el jugador **abandona** (se rinde, mensaje `rendirse`). La desconexión no termina el turno: ver [05 §Desconexiones](05-servidor-lobby-y-partidas.md#86-desconexiones) y [D-06](decisiones.md#d-06).
4. Se comprueban las condiciones de victoria y pasa el turno al siguiente jugador.

### 5.1 Reloj
- **Máximo 60 s por turno** (decisión del propietario).
- **"Finalizar día" siempre visible** y termina el turno al instante. Confirmación solo si quedan unidades con acciones disponibles (opción configurable).
- El temporizador solo corre durante el turno propio.
- Al llegar a 0 se ejecuta "Finalizar día" automáticamente con lo ya movido; los comandos posteriores se rechazan.
- El **servidor** es dueño del tiempo. El cliente solo muestra una cuenta atrás, resincronizada con cada mensaje.
- El núcleo recibe la hora actual del servidor como entrada; no consulta el reloj del sistema.
- El límite del turno se guarda como **marca de tiempo UTC** (`limite_turno_utc`) también en la base de datos, para poder reconstruir el reloj tras un reinicio.
- `limiteTurnoMs` es configurable por partida (modo relámpago u otras variantes).
- Modo **asíncrono**: plazo largo por turno (por ejemplo 24 h, configurable); el jugador no necesita estar conectado.

## 6. Comandos

Cada comando lleva `idJugador`, `idComando` y un número de secuencia para ignorar duplicados. En el cable, `idJugador` lo fija el servidor a partir de la sesión ([D-04](decisiones.md#d-04)).

| Comando | Parámetros | Validaciones principales |
|---|---|---|
| `MOVER` | idUnidad, destino | turno del jugador; unidad propia; destino en el conjunto alcanzable |
| `ATACAR` | idUnidad, idObjetivo | rango válido; acción disponible; objetivo enemigo |
| `RECOLECTAR` | idUnidad, posRecurso | adyacente al recurso; acción disponible |
| `CONSTRUIR` | idUnidad, tipoEdificio, posición | recursos; casillas libres; edad requerida |
| `PRODUCIR` | idEdificio, tipoUnidad | recursos y población; edad; cola no llena |
| `INVESTIGAR` | idEdificio, idTecnología | recursos; requisitos |
| `ORDEN_PERSISTENTE` | idUnidad, orden | orden permitida para ese tipo |
| `FINALIZAR_DIA` | — | turno del jugador |

Reglas generales:
- Los comandos se aplican uno a uno sobre el estado actual (que ya incluye lo ocurrido antes en el mismo turno).
- Un comando inválido no cambia el estado y devuelve un motivo.
- Todo cambio de estado genera **eventos** (`UNIDAD_MOVIDA`, `DAÑO`, `UNIDAD_MUERTA`, ...) que el cliente usa para animar.

## 7. Reglas del juego

### 7.1 Movimiento en grid
- Cada unidad tiene `puntosMovimiento` por turno.
- Casillas alcanzables mediante **Dijkstra / flood fill** limitado por los puntos restantes, con coste por terreno.
- No son alcanzables casillas intransitables ni ocupadas por edificios. Reglas sobre unidades (atravesar aliados, zonas de control, casillas compartidas) **[COMPLETAR]**.
- El camino se reconstruye al elegir destino y mover descuenta el coste real.
- La interfaz pinta las casillas alcanzables al seleccionar la unidad.

### 7.2 Combate
- Daño base: `floor(dañoBase × ventajaAtacanteDefensor × (1 − bonusDefensaTerreno))`. La tabla de ventajas aporta el multiplicador atacante vs. defensor. La elección queda registrada en [D-29](decisiones.md#d-29).
- **Factor aleatorio** con el RNG con semilla; se aplica al daño base calculado y el resultado final se redondea hacia abajo ([D-33](decisiones.md#d-33)). Rango exacto **[COMPLETAR]**.
- Rango y métrica de distancia, contraataque y flanqueo **[COMPLETAR]**; la métrica se configura en `/data/combate.json` y no se presume la del original ([P-04](pendientes-del-original.md#marcados-en-el-original)).
- La unidad sin vida se elimina, se libera su casilla y se emite el evento.
- Tabla de ventajas en el campo `ventajas` de `/data/ventajas.json`: `{ atacante: { defensor: multiplicador } }`.

### 7.3 Órdenes persistentes
Una unidad puede recibir una orden que se repite cada turno hasta cambiarla o hasta que deje de ser posible: recolectar y depositar, construir hasta terminar, mantener posición. Se ejecutan al inicio del turno del dueño, antes de que corra el reloj, y generan eventos.

### 7.4 Economía, edificios y edades
Recursos, costes, tiempos, población, edades, árbol tecnológico y condiciones de victoria: **[COMPLETAR]**.

### 7.5 Visibilidad
Si el original tiene niebla de guerra, el servidor solo envía al cliente lo que su jugador puede ver. **[COMPLETAR]**. Para no cambiar el protocolo después, el servidor usa desde el principio una función de vista por jugador, que es la identidad hasta que se decida ([D-17](decisiones.md#d-17)).
