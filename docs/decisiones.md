# Decisiones e incoherencias resueltas

Fecha de todas las entradas: 2026-12-10. Las decisiones del propietario del original **no se han cambiado**. Las filas marcadas **Propuesta** necesitan confirmación del propietario antes de darse por cerradas.

## Resueltas

| ID | Incoherencia | Decisión | Motivo |
|---|---|---|---|
| <a id="d-01"></a>D-01 | La tabla de tecnologías remitía la publicidad a la «sección 11», que es el cliente; la monetización es la 12 | Referencia corregida: ahora enlaza a [08](08-monetizacion-privacidad-y-cuentas.md) | Error de numeración |
| <a id="d-02"></a>D-02 | La sección 9 pone las migraciones en `/server/migrations`, pero esa carpeta no aparecía en la estructura de la sección 3 | Añadida a [02 §3](02-arquitectura.md#3-estructura-del-repositorio) | Estructura incompleta |
| <a id="d-03"></a>D-03 | Mezcla de español e inglés en nombres (`GameState` frente a `MOVER`, `estado_completo`, tablas en español) | **Cable, base de datos, datos JSON y comandos**: español, tal como en el original. **Código Go y TypeScript/Dart**: inglés (`GameState`, `Tile`, `Unit`, `Building`, `Command`), con etiquetas JSON que asignan los nombres en español. Carpetas como en la sección 3 (`/tools/entrenador-perfiles` ya estaba en español); herramientas nuevas con nombres en español | El original exige coherencia sin fijarla; esta regla respeta lo que ya estaba escrito |
| <a id="d-04"></a>D-04 | Cada comando lleva `idJugador`, pero el servidor es autoritativo y no debe fiarse del cliente | El servidor rellena `idJugador` desde la sesión; si el cliente lo envía y no coincide, se rechaza | Evita suplantación |
| <a id="d-05"></a>D-05 | «Cliente sin reglas» choca con la confirmación de «Finalizar día» con unidades pendientes y con «siguiente unidad con acciones pendientes» | El servidor envía en el estado los indicadores (acciones restantes, movimiento restante); el cliente solo los lee | Mantiene el cliente sin reglas |
| <a id="d-06"></a>D-06 | La sección 5 dice que el turno termina si el jugador «abandona (ver 8.6)», pero 8.6 trata la desconexión, que no termina el turno | «Abandona» = mensaje `rendirse`. La desconexión no termina el turno; el reloj sigue | Dos conceptos distintos con el mismo nombre |
| <a id="d-08"></a>D-08 | 8.2 dice «partidas activas en memoria», pero 8.5 dice que las asíncronas viven solo en la base de datos (solo en Fase 2) | Las asíncronas viven solo en la base de datos y se cargan bajo demanda **en ambas fases** | Ahorra memoria en 2 GB y evita dos caminos de código |
| <a id="d-09"></a>D-09 | La suma de topes de memoria (~1,29 GB) supera el umbral de aviso de 1,2 GB | Los topes de 2.2 son **techos**; el umbral mide memoria realmente usada sin caché de disco. Se mantiene 1,2 GB; revisar tras medir | Son magnitudes distintas |
| <a id="d-10"></a>D-10 | Las secciones 8.9, 8.10, 13 y 16 no tenían archivo destino en la lista de la sección 0.1 | 8.9 → 08; 8.10 y 16 → 10; 13 → 01; la copia de seguridad de la sección 9 → 10. Tabla de trazabilidad en [00-indice.md](00-indice.md) | Cubrir todo el contenido |
| <a id="d-11"></a>D-11 | M22 habla de «tienda», pero la sección 12 excluye compras | «Tienda» = fichas de Google Play y App Store. No hay tienda interna | Coherencia con la decisión del propietario |
| <a id="d-12"></a>D-12 | La sección 0.3 pide algo visible pronto (núcleo + cliente mínimo), pero M9 y M10 van tras M3-M8 | Los números de milestone no cambian. **Orden de ejecución**: M0-M3 → M9 → M10 → M4-M8 → M11… M9 y M10 se hacen genéricos (registro de comandos) y M4-M8 incluyen micromilestones de protocolo y cliente. Detalle en [11-roadmap.md](11-roadmap.md) | Primer punto jugable tras M10 |
| <a id="d-13"></a>D-13 | `/data` debe cargarse y validarse, pero sus valores son [COMPLETAR] y no se pueden inventar | `/data` lleva estructura con `completo: false` y valores `null`; modo desarrollo avisa, modo release falla. Los tests usan datos ficticios en `core/testdata` | Cumple «no inventes valores» |
| <a id="d-14"></a>D-14 | El principio 1 aún hablaba de «DOM», herencia de un núcleo en TypeScript | Reescrito: sin interfaz gráfica, red, base de datos ni reloj del sistema | El núcleo es Go solo en el servidor |
| <a id="d-15"></a>D-15 | Los principios 5 y 6 repetían decisiones de 5.1 y 2.3 | Los principios las enlazan; la decisión vive en 03 y 02 | «Una decisión vive en un solo lugar» |
| <a id="d-17"></a>D-17 | M8 (niebla) es condicional, pero cambiaría el protocolo | Desde M9 el servidor usa `View(estado, jugador)`, identidad hasta decidir M8 | Evita romper el protocolo después |
| <a id="d-19"></a>D-19 | `GOMEMLIMIT` es un límite blando; `MemoryMax` de systemd es duro | `MemoryMax` mayor que `GOMEMLIMIT`; valor concreto **[por medir]** en M21 | Evitar que systemd mate el proceso por un pico normal |
| <a id="d-20"></a>D-20 | M0.01 exige ejecutar la CI, pero el script completo llega en M0.09 | CI inicial en [M0.01](roadmap/M00-base-del-proyecto.md#m001--inicializar-repositorio-y-módulo-go) | Verificar cada micromilestone desde el primer commit |
| <a id="d-21"></a>D-21 | M0.02 incluía el directorio del cliente definitivo en la estructura inicial | Aplicar la decisión del propietario sobre el momento de incorporar esa estructura, en [02 §3](02-arquitectura.md#3-estructura-del-repositorio) | Completar el juego web primero |
| <a id="d-22"></a>D-22 | La familia PCG admite distintas secuencias para una misma semilla | Usar la variante y el flujo aprobados por el propietario en [M1.03](roadmap/M01-nucleo-de-datos.md#m103--rng-con-semilla-implementación-propia) | Fijar una secuencia reproducible y comprobable contra la referencia |
| <a id="d-23"></a>D-23 | El roadmap requiere instantáneas versionadas y no especifica la codificación | Usar el formato aprobado por el propietario en [04 §4.1](04-datos-y-base-de-datos.md#41-estado-de-la-partida) | Facilitar la inspección de partidas guardadas y su restauración determinista |
| <a id="d-24"></a>D-24 | La matriz de ventajas necesita convivir con el indicador de pendientes de los catálogos | Aplicar la estructura común de [04 §4.5](04-datos-y-base-de-datos.md#45-archivos-de-data-y-política-de-pendientes) y la matriz descrita en [03 §7.2](03-reglas-del-juego.md#72-combate) | Validar todos los catálogos con el mismo indicador y preservar la estructura atacante-defensor |
| <a id="d-25"></a>D-25 | El propietario solicita llegar cuanto antes a un prototipo web jugable y permite reorganizar el roadmap si se cumplen todos los micromilestones | Dentro de M10, adelantar selección, alcance de movimiento, mover, finalizar turno, lobby mínimo y despliegue. Posponer cámara, zoom, animación, reloj visual, confirmaciones, siguiente unidad, registro, minimapa y reconexión hasta después del primer despliegue. El orden de micromilestones queda en [11-roadmap.md](11-roadmap.md#tramo-prioritario-del-prototipo-web) | Habilitar la primera partida jugable en el dominio en cuanto exista movimiento autoritativo y dos jugadores puedan unirse |
| <a id="d-26"></a>D-26 | El prototipo web debe presentar el tablero con vista isométrica inspirada en los juegos de estrategia por turnos de Nintendo DS | Dibujar el grid del servidor con proyección isométrica de proporción 2:1 en M10.05. El cliente convierte sus clics a las coordenadas del grid. Los marcadores y los recursos visuales son propios | Dar al prototipo la vista solicitada y conservar el protocolo y las reglas de la partida en el servidor |
| <a id="d-27"></a>D-27 | El protocolo no especifica la respuesta a una consulta rechazada por frecuencia | Responder con `error_consulta` y los campos `idConsulta`, `codigo` y `motivo` | Mantener la correlación de la consulta sin presentar el rechazo como un comando fallido |

## Propuestas a confirmar por el propietario

| ID | Tema | Propuesta | Por qué |
|---|---|---|---|
| <a id="d-07"></a>D-07 | 8.2 solo escribe al final del turno, así que un fallo a mitad de turno pierde los comandos de ese turno | Tras reiniciar se restaura el estado al inicio del turno; si `limite_turno_utc` ya venció, se da un plazo de gracia configurable **[valor por decidir]** | Evita perjudicar al jugador sin escribir en cada comando |
| <a id="d-16"></a>D-16 | 8.6 dice que el jugador ausente «pasa a manos de la IA»; no dice cuál | Usa la CPU de [06 §10.1](06-ia.md#101-cpu-modo-solitario-declarada) (nivel normal), sin modelo de tiempos | Es un relevo, no un relleno |

## Preguntas abiertas

| ID | Pregunta |
|---|---|
| <a id="d-18"></a>D-18 | `mostrarEtiquetaBot=false` es decisión del propietario y no se ha tocado. Conviene una **revisión legal antes del lanzamiento en el EEE** (por ejemplo, las obligaciones de transparencia sobre sistemas de IA que interactúan con personas, y las políticas de Google Play y App Store). También hay que decidir si los bots aparecen en la clasificación pública, porque su ranking se ajusta como el de un jugador. Está previsto como micromilestone en M22 |
