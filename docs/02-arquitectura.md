# 02 — Arquitectura

## 2.1 Tecnologías

| Capa | Elección | Motivo |
|---|---|---|
| Servidor | **Go**, binario único `linux/arm64`, `CGO_ENABLED=0` | Poco consumo de memoria, concurrencia sencilla, despliegue trivial |
| Base de datos | **PostgreSQL** (versión de los repositorios de Ubuntu 26.04) con `pgx`/`pgxpool` | Necesaria compartida cuando haya varios servidores; JSONB/bytea para instantáneas; `LISTEN/NOTIFY`; robusta |
| Tiempo real | WebSocket (`github.com/coder/websocket` o equivalente), mensajes JSON | Suficiente para turnos; simple de depurar |
| Proxy y TLS | **Caddy** | HTTPS automático y WebSocket sin configuración compleja |
| Procesos | `systemd` | Reinicio automático, límites de recursos |
| Cliente de prototipo (web, desechable) | TypeScript + Canvas 2D o PixiJS + Vite | Prototipar rápido y probar con gente; sin reglas de juego, se puede tirar |
| Cliente definitivo | **Flutter** (Android, iOS, Windows, macOS, Linux; web opcional) | Una sola base de código para móvil y escritorio |
| Notificaciones | FCM (Android) y APNs (iOS) | Aviso de "es tu turno" |
| Publicidad | AdMob (móvil) + UMP para el consentimiento; banner discreto en web | Ver [08](08-monetizacion-privacidad-y-cuentas.md) (corregida la referencia, [D-01](decisiones.md#d-01)) |

Redis **no** se usa al principio (consume RAM y no hace falta). Se reevalúa solo si aparece un cuello de botella medido.

## 2.2 Entorno y presupuesto de recursos (restricción dura)

Servidor inicial: **Ubuntu 26.04 ARM64, 2 vCPU, 2 GB de RAM + 4 GB de swapfile.**

Presupuesto orientativo de memoria (a validar midiendo). Las cifras son **topes**, no consumo típico ([D-09](decisiones.md#d-09)):

| Componente | Memoria objetivo |
|---|---|
| Sistema y servicios | ~250 MB |
| PostgreSQL | ~400 MB |
| Caddy | ~40 MB |
| Servidor Go (todos los módulos) | ≤ 600 MB (`GOMEMLIMIT=600MiB`) |
| Libre para caché de disco | el resto |

Reglas:
- El **swap es una red de seguridad**, no memoria de trabajo. Ningún componente puede depender de él en funcionamiento normal. `vm.swappiness=10`.
- `GOMAXPROCS=2`. El trabajo pesado (IA, entrenamiento de perfiles, simulaciones de balance) **no se ejecuta en el servidor de producción**, salvo la IA de los turnos en curso con tope de concurrencia.
- Compilar con `GOOS=linux GOARCH=arm64`; usar solo librerías puras en Go (sin CGO) para poder cruzar-compilar desde cualquier máquina.
- Valores de partida para PostgreSQL (ajustar con mediciones): `shared_buffers=192MB`, `effective_cache_size=768MB`, `work_mem=4MB`, `maintenance_work_mem=64MB`, `max_connections=30`, pool de la aplicación de 10-15 conexiones, `wal_compression=on`.
- Umbral de aviso para pasar a la Fase 2 (multi-servidor): CPU sostenida > 60 %, o memoria total usada > 1,2 GB, o más de ~120 partidas simultáneas.

## 2.3 Cliente fino y núcleo solo en el servidor

Decisión (propietario): **Go solo en el backend.** El núcleo de simulación (`/core`) se usa únicamente en el servidor y en las herramientas (`/tools`, simulador IA vs IA).

- Los clientes **no contienen reglas**. Para pintar casillas alcanzables, objetivos atacables o daño estimado, **consultan al servidor** (mensajes de previsualización, ver [protocolo.md](protocolo.md)). En un juego por turnos esa latencia no se nota.
- La partida contra la CPU **se ejecuta en el servidor**, igual que una partida online.
- Como el cliente es solo una vista, el **prototipo web es desechable**: cuando llegue Flutter se reescribe el cliente sin tocar las reglas. El contrato entre ambos es el **protocolo** ([protocolo.md](protocolo.md)), que debe ser estable y versionado.
- Los indicadores que el cliente necesita para la interfaz (unidades con acciones pendientes, movimiento restante) **viajan en el estado** que envía el servidor; el cliente solo los lee ([D-05](decisiones.md#d-05)).
- Modo sin conexión: **fuera del alcance inicial**. Si más adelante se quiere, se evaluará entonces (por ejemplo, portar el núcleo a Dart con pruebas de conformidad).

## 3. Estructura del repositorio

```
/core        simulación pura, solo servidor y herramientas (estado, reglas, comandos, RNG, IA táctica y estratégica)
/server      binario único con módulos: lobby, partidas, bots, notificaciones
  /internal/lobby      cuentas, matchmaking, ranking, directorio de servidores
  /internal/match      sala de partida, reloj, WebSocket, persistencia
  /internal/bots       jugador simulado y planificador de retardos
  /internal/push       cola y envío de notificaciones
  /internal/store      acceso a PostgreSQL
  /migrations          migraciones SQL versionadas (añadido, ver D-02)
/client-web  prototipo web desechable (TypeScript), sin reglas de juego
/client-flutter  cliente definitivo para móvil y escritorio
/data        unidades, edificios, edades, tecnologías, mapas (JSON) y esquemas de validación
/tools       simulador IA vs IA, validador de datos, entrenador de perfiles de bots y editor local de mapas (solo desarrollo; ver M23)
/deploy      unidades systemd, Caddyfile, scripts de despliegue y copia de seguridad
/docs        documentación
```

Convenciones de nombres: ver [D-03](decisiones.md#d-03). El servidor tiene un único proyecto Go con módulos activables por configuración (`-modo=todo | lobby | partida`), descrito en [05](05-servidor-lobby-y-partidas.md).

La estructura de `client-flutter` se incorpora cuando el juego funcione correctamente en la web. Hasta entonces, el trabajo se limita al servidor y al cliente web.
