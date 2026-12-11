# Pendientes del original (**[COMPLETAR]**)

Todo lo que el documento original marca **[COMPLETAR]** y lo que se deriva necesariamente de ello. No se inventan valores: el código lee estos datos de `/data` ([04 §4.5](04-datos-y-base-de-datos.md#45-archivos-de-data-y-política-de-pendientes)) y los tests usan datos ficticios.

## Marcados en el original

| ID | Qué falta | Dónde se usa | Dato / archivo | Estado |
|---|---|---|---|---|
| P-01 | Valores de cada tipo: terrenos, unidades, edificios, edades, tecnologías | [04 §4.4](04-datos-y-base-de-datos.md#44-building) y 7.x | `/data/*.json` | Pendiente |
| P-02 | Reglas sobre unidades en movimiento: atravesar aliados, zonas de control, casillas compartidas | [03 §7.1](03-reglas-del-juego.md#71-movimiento-en-grid) | política de paso en el núcleo | Pendiente |
| P-03 | Rango exacto del factor aleatorio de combate | [03 §7.2](03-reglas-del-juego.md#72-combate) | [`/data/combate.json#/combate/factorAleatorio`](../data/combate.json) | Pendiente |
| P-04 | Métrica y rango de ataque, contraataque y flanqueo | [03 §7.2](03-reglas-del-juego.md#72-combate) | `/data/combate.json#/combate/rangoAtaque` y políticas | Pendiente |
| P-05 | Recursos, costes, tiempos de construcción y producción, población | [03 §7.4](03-reglas-del-juego.md#74-economía-edificios-y-edades) | `recursos.json`, `edificios.json`, `unidades.json` | Pendiente |
| P-06 | Edades y árbol tecnológico | [03 §7.4](03-reglas-del-juego.md#74-economía-edificios-y-edades) | `edades.json`, `tecnologias.json` | Pendiente |
| P-07 | Condiciones de victoria | [03 §7.4](03-reglas-del-juego.md#74-economía-edificios-y-edades) | configuración de partida | Pendiente |
| P-08 | Niebla de guerra: si existe y con qué radios | [03 §7.5](03-reglas-del-juego.md#75-visibilidad) | `unidades.json`, `edificios.json` | Pendiente |

## Derivados (no marcados, pero necesarios para implementar)

| ID | Qué falta | Dónde se usa |
|---|---|---|
| P-09 | Valores de la tabla de ventajas (`ventajas.json`) | [03 §7.2](03-reglas-del-juego.md#72-combate) |
| P-10 | Vecindad del movimiento (4 u 8 direcciones) | movimiento, M2 |
| P-11 | Acciones por turno de cada unidad y qué acciones consumen | [04 §4.3](04-datos-y-base-de-datos.md#43-unit) |
| P-12 | Número de jugadores por partida, tamaños de mapa y colocación inicial | mapas, matchmaking |
| P-13 | Reglas de recolección y depósito (capacidad, edificio aceptador) | economía, órdenes |
| P-14 | Cómo se avanza de edad (coste, requisitos) y efectos de tecnologías | M6 |
| P-15 | Qué cuenta como "día" para el contador de turnos (por jugador o por ronda) | M3 |
