# 10 — Despliegue y operación

## 16. Despliegue y operación

- **Servicios `systemd`** para el binario Go (con `MemoryMax`, `Restart=always`, `GOMEMLIMIT` y `GOMAXPROCS`) y para PostgreSQL; Caddy como proxy inverso con HTTPS y WebSocket.
- **Cierre ordenado** al desplegar: dejar de aceptar partidas nuevas, esperar o persistir las activas y reiniciar; los clientes reconectan automáticamente.
- Despliegue por copia de un binario `linux/arm64` y migraciones de base de datos versionadas, con vuelta atrás.
- Swapfile de 4 GB con `vm.swappiness=10`, monitorizando que no se use de forma sostenida.
- Cortafuegos: solo 80/443 al exterior; PostgreSQL y comunicación interna solo por red privada o `localhost`.
- Copias de seguridad diarias fuera del servidor y registros rotados.
- En la Fase 2, cada servidor de partida con el mismo binario en modo `partida`, registro automático en el directorio y despliegue escalonado.

## Copias de seguridad

Volcado diario de PostgreSQL a un almacenamiento externo, con retención rotativa y **prueba de restauración periódica**.

## 8.10 Observabilidad

Métricas desde el primer día: partidas activas, conexiones, duración de turnos, latencia de comandos, tamaño de colas, errores y memoria/CPU. Registros estructurados. Alertas simples (correo o mensajería) por los umbrales de [02 §2.2](02-arquitectura.md#22-entorno-y-presupuesto-de-recursos-restricción-dura).
