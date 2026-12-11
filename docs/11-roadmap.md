# 11 — Roadmap

Los milestones M0-M22 son el esqueleto de la sección 14 del original; M23 añade la herramienta de desarrollo solicitada por el propietario. Cada uno se desglosa en micromilestones en [roadmap/](roadmap/). **Total: 368 micromilestones.**

## Formato de cada micromilestone

```
### M3.07 — Título corto y concreto
- Descripción: una sola cosa verificable.
- Archivos/módulos: rutas que se tocan o crean.
- Dependencias: IDs de micromilestones previos.
- Criterios de aceptación: lista comprobable (comando a ejecutar, test que pasa, comportamiento visible).
- Tests: qué test se añade o se actualiza.
- Esfuerzo: S (≤1 h) / M (≤3 h).
```

Reglas: cada micromilestone es pequeño, deja el proyecto compilando y con los tests en verde (`scripts/ci.sh`), y cada milestone termina con un micromilestone de **cierre**. Reglas completas en [00-indice.md](00-indice.md#reglas-de-trabajo-obligatorias-para-quien-continúe).

## Orden de ejecución <a id="orden-de-ejecucion"></a>

Los números de milestone no cambian, pero se ejecutan en este orden para tener algo jugable cuanto antes ([D-12](decisiones.md#d-12)):

**M0 → M1 → M2 → M3 → M9 → M10 → M4 → M5.01–M5.02 → M23 → M5.03–M5.21 → M6 → M7 → M8 → M11 → M12 → M13 → M14 → M15 → M16 → M17 → M18 → M19 → M20 → M21 → M22**

- Hasta M3 hay núcleo ejecutable y visible en terminal (visor ASCII, M2).
- M9 y M10 (servidor mínimo y cliente web) se hacen justo después de M3 con un registro de comandos genérico; el primer punto jugable para probar con gente llega al cerrar M10.
- M4-M8 añaden cada uno su parte de núcleo, protocolo y cliente web.
- M23 se ejecuta tras el combate inicial del prototipo y antes de continuar con el resto de la UI y los sistemas secundarios. Es una herramienta visual local para el propietario, no una función del juego ni un servicio del dominio público; su salida son mapas y escenarios versionables en `/data/mapas` ([D-31](decisiones.md#d-31)).

## Tramo prioritario del prototipo web <a id="tramo-prioritario-del-prototipo-web"></a>

Se conserva el orden de milestones M0 → M1 → M2 → M3 → M9 → M10. Para habilitar una partida de movimiento en el dominio y añadir combate pronto, ejecutar los micromilestones en este orden:

**M10.01–M10.07 → M10.10 → M10.12 → M10.13 → M10.16 → M10.21 → M10.23 → M4.01–M4.15 → M5.01–M5.02 → M23.01–M23.08 → M5.03–M5.21 → M10.08–M10.09 → M10.11 → M10.14–M10.15 → M10.17–M10.20 → M10.22 → M10.24 → M10.25**

M10.23 publica el prototipo inicial de movimiento: crear y compartir una partida entre dos pestañas, ver el grid isométrico y mover las unidades por las casillas que ofrece el servidor. Para incorporar combate cuanto antes, ejecutar M4 inmediatamente después del despliegue usando solo fixtures sintéticas señaladas como ficticias; no completar `/data` ni afirmar que esos valores pertenecen al original. Después se adelantan M5.01–M5.02, necesarios para colocar recursos, y M23 proporciona al propietario una herramienta local para producir mapas de partidas y escenarios de historia; luego se retoman los micros pendientes de M5 y M10. Todos los micros y cierres siguen siendo obligatorios ([D-25](decisiones.md#d-25), [D-26](decisiones.md#d-26), [D-31](decisiones.md#d-31)).

## Milestones

| Orden | Milestone | Micromilestones | Rango | Archivo |
|---|---|---|---|---|
| 1 | M0 — Base del proyecto | 12 | M0.01 – M0.12 | [M00-base-del-proyecto.md](roadmap/M00-base-del-proyecto.md) |
| 2 | M1 — Núcleo de datos | 17 | M1.01 – M1.17 | [M01-nucleo-de-datos.md](roadmap/M01-nucleo-de-datos.md) |
| 3 | M2 — Mapa y movimiento | 18 | M2.01 – M2.18 | [M02-mapa-y-movimiento.md](roadmap/M02-mapa-y-movimiento.md) |
| 4 | M3 — Ciclo de turno y reloj en el núcleo | 12 | M3.01 – M3.12 | [M03-ciclo-de-turno-y-reloj-en-el-nucleo.md](roadmap/M03-ciclo-de-turno-y-reloj-en-el-nucleo.md) |
| 5 | M9 — Servidor mínimo y protocolo v0 | 26 | M9.01 – M9.26 | [M09-servidor-minimo-y-protocolo-v0.md](roadmap/M09-servidor-minimo-y-protocolo-v0.md) |
| 6 | M10 — Cliente web prototipo (desechable) | 25 | M10.01 – M10.25 | [M10-cliente-web-prototipo-desechable.md](roadmap/M10-cliente-web-prototipo-desechable.md) |
| 7 | M4 — Combate | 15 | M4.01 – M4.15 | [M04-combate.md](roadmap/M04-combate.md) |
| 8 | M5 — Economía y edificios | 21 | M5.01 – M5.21 | [M05-economia-y-edificios.md](roadmap/M05-economia-y-edificios.md) |
| 9 | M23 — Herramientas de autoría de mapas y escenarios | 8 | M23.01 – M23.08 | [M23-herramientas-de-autoria-de-mapas.md](roadmap/M23-herramientas-de-autoria-de-mapas.md) |
| 10 | M6 — Edades y tecnologías | 10 | M6.01 – M6.10 | [M06-edades-y-tecnologias.md](roadmap/M06-edades-y-tecnologias.md) |
| 11 | M7 — Órdenes persistentes | 10 | M7.01 – M7.10 | [M07-ordenes-persistentes.md](roadmap/M07-ordenes-persistentes.md) |
| 12 | M8 — Visibilidad y niebla de guerra | 11 | M8.01 – M8.11 | [M08-visibilidad-y-niebla-de-guerra.md](roadmap/M08-visibilidad-y-niebla-de-guerra.md) |
| 13 | M11 — IA táctica y partida contra la CPU en el servidor | 13 | M11.01 – M11.13 | [M11-ia-tactica-y-partida-contra-la-cpu-en-el-servidor.md](roadmap/M11-ia-tactica-y-partida-contra-la-cpu-en-el-servidor.md) |
| 14 | M12 — IA estratégica y dificultades | 12 | M12.01 – M12.12 | [M12-ia-estrategica-y-dificultades.md](roadmap/M12-ia-estrategica-y-dificultades.md) |
| 15 | M13 — Persistencia en PostgreSQL | 19 | M13.01 – M13.19 | [M13-persistencia-en-postgresql.md](roadmap/M13-persistencia-en-postgresql.md) |
| 16 | M14 — Cuentas, sesiones y matchmaking básico | 17 | M14.01 – M14.17 | [M14-cuentas-sesiones-y-matchmaking-basico.md](roadmap/M14-cuentas-sesiones-y-matchmaking-basico.md) |
| 17 | M15 — Partidas asíncronas y notificaciones push | 13 | M15.01 – M15.13 | [M15-partidas-asincronas-y-notificaciones-push.md](roadmap/M15-partidas-asincronas-y-notificaciones-push.md) |
| 18 | M16 — Jugador simulado | 15 | M16.01 – M16.15 | [M16-jugador-simulado.md](roadmap/M16-jugador-simulado.md) |
| 19 | M17 — Simulador IA contra IA y ajuste de balance | 10 | M17.01 – M17.10 | [M17-simulador-ia-contra-ia-y-ajuste-de-balance.md](roadmap/M17-simulador-ia-contra-ia-y-ajuste-de-balance.md) |
| 20 | M18 — Cliente Flutter | 25 | M18.01 – M18.25 | [M18-cliente-flutter.md](roadmap/M18-cliente-flutter.md) |
| 21 | M19 — Publicidad, consentimiento, privacidad y borrado de cuenta | 12 | M19.01 – M19.12 | [M19-publicidad-consentimiento-privacidad-y-borrado-de-cuenta.md](roadmap/M19-publicidad-consentimiento-privacidad-y-borrado-de-cuenta.md) |
| 22 | M20 — Multi-servidor | 16 | M20.01 – M20.16 | [M20-multi-servidor.md](roadmap/M20-multi-servidor.md) |
| 23 | M21 — Observabilidad, copias de seguridad, despliegue y endurecimiento | 16 | M21.01 – M21.16 | [M21-observabilidad-copias-de-seguridad-despliegue-y-endurecimiento.md](roadmap/M21-observabilidad-copias-de-seguridad-despliegue-y-endurecimiento.md) |
| 24 | M22 — Pulido y lanzamiento | 15 | M22.01 – M22.15 | [M22-pulido-y-lanzamiento.md](roadmap/M22-pulido-y-lanzamiento.md) |
| | **Total** | **368** | | |
