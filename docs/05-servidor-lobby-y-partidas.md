# 05 — Servidor: lobby y partidas

Un único proyecto Go con **módulos** (lobby, partidas, bots, notificaciones) que se activan por configuración: `-modo=todo | lobby | partida`. En la Fase 1 corre todo en un proceso; en la Fase 2 se reparte sin cambiar el código de los módulos, solo la implementación de las interfaces que los comunican (`Directorio`, `Emparejador`, `AnfitrionDePartidas`).

El contrato de mensajes (antes 8.3) está en [protocolo.md](protocolo.md).

## 8.1 Fase 1: mono-instancia

Un solo servidor (el de 2 vCPU / 2 GB, ver [02 §2.2](02-arquitectura.md#22-entorno-y-presupuesto-de-recursos-restricción-dura)) con Caddy, PostgreSQL y el binario Go.

Dimensionado orientativo para **1.500 jugadores activos al día** (supuestos: sesiones de ~20 min, pico de tarde-noche de 5-8 veces la media; medir con tráfico real):
- ~100-170 jugadores conectados en el pico, ~50-85 partidas simultáneas.
- Del orden de decenas de mensajes por segundo y menos de 100 KB/s de red, contando las consultas de previsualización del cliente (baratas: un Dijkstra sobre un grid pequeño, que el servidor puede cachear por unidad y turno).
- Estado de una partida en memoria: menos de 1 MB (a medir); cientos de partidas caben de sobra.

## 8.2 Persistencia de partidas
- **Partidas activas en memoria.** Solo se escribe en la base de datos de forma agrupada (al final de cada turno), nunca en cada comando. Las partidas **asíncronas** viven solo en la base de datos y se cargan bajo demanda, en ambas fases ([D-08](decisiones.md#d-08)).
- Se guarda **semilla + configuración + registro de comandos** y **instantáneas** (estado serializado y comprimido) cada N turnos y al final de cada turno de partidas largas.
- Recuperación: cargar la última instantánea y reproducir los comandos posteriores.
- Se guarda `limite_turno_utc` de cada partida activa. Tras un reinicio se reconstruyen los temporizadores a partir de ahí.
- Un reinicio con un turno a medias pierde los comandos de ese turno: ver la propuesta [D-07](decisiones.md#d-07).
- Retención: tras terminar la partida se conservan resumen y registro de comandos X días (configurable), y luego solo el resumen, para controlar el espacio en disco.

## 8.4 Matchmaking y modos
- **Partida normal** (60 s por turno), **relámpago** (límite menor, solo un parámetro) y **asíncrona** (plazo largo).
- Cola por modo con ranking tipo Elo/Glicko sencillo.
- Espera máxima configurable (por ejemplo 10-15 s); pasado ese tiempo se asigna un **jugador simulado** ([06 §10.3](06-ia.md#103-jugador-simulado-relleno-del-online)).
- Invitación a amigos con **enlace compartible**.
- Modo contra la CPU: partida normal contra la IA, alojada en el servidor (sin modo sin conexión de momento).

## 8.5 Fase 2: multi-servidor (lobby + servidores de partida)

Roles:
- **Servidor de lobby (principal):** cuentas, sesiones, matchmaking, ranking, directorio de servidores de partida, notificaciones, API REST.
- **Servidores de partida (varios):** WebSocket de partida, simulación, reloj, bots. Sin estado propio fuera de las partidas que alojan.

Flujo:
1. El cliente se autentica en el lobby y pide partida.
2. El lobby elige un servidor de partida con capacidad, crea la partida en la base de datos asignándola a ese servidor y devuelve al cliente una **entrada firmada** (token de vida corta) con la dirección `wss://` del servidor elegido.
3. El cliente se conecta al servidor de partida con esa entrada, que el servidor valida.
4. El servidor de partida envía **latidos** (cada pocos segundos, con su carga) al directorio y escribe el resultado al terminar.

Fallos:
- Si un servidor de partida deja de enviar latidos, el lobby marca sus partidas como huérfanas y las **reasigna** a otro servidor, que las recupera desde instantánea + comandos.
- Las partidas asíncronas viven solo en la base de datos y se cargan en el servidor que reciba el siguiente movimiento.

Datos compartidos: PostgreSQL en el servidor de lobby (o en un servidor propio), accesible por red privada. Comunicación interna por HTTP/JSON (o gRPC) con autenticación mutua por clave compartida.

## 8.6 Desconexiones
- Si un jugador se desconecta en su turno, el reloj **sigue corriendo**; puede reconectar dentro del tiempo.
- Si se agota, el turno se finaliza automáticamente.
- Tras X turnos seguidos sin conectar (configurable), pierde la partida o pasa a manos de la IA (ver [D-16](decisiones.md#d-16)).
- Al reconectar recibe `estado_completo`.

## 8.7 Notificaciones
- Cola en base de datos (`notificaciones_cola`) y un trabajador en segundo plano con límite de envíos por segundo.
- Eventos: "es tu turno" (partidas asíncronas), partida encontrada, invitación.
- El jugador puede desactivarlas por tipo; sin avisos repetitivos.

## 8.8 Concurrencia y trabajo pesado
- Una goroutine por partida activa que procesa sus comandos en serie; los temporizadores se gestionan con un único planificador.
- La IA de los bots corre en un **pool de workers con tope de concurrencia** (1-2 en la Fase 1) para no bloquear los WebSockets.

Seguridad y cuentas (antes 8.9): [08](08-monetizacion-privacidad-y-cuentas.md). Observabilidad (antes 8.10): [10](10-despliegue-y-operacion.md).
