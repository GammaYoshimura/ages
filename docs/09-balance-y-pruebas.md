# 09 — Balance y pruebas

## 15. Pruebas

- Tests unitarios del núcleo: movimiento, combate, economía, validación de comandos.
- **Test de determinismo:** misma semilla y mismos comandos dan el mismo estado final.
- **Pruebas de protocolo:** mensajes de ejemplo de [protocolo.md](protocolo.md) ejecutados contra el servidor, reutilizables por los dos clientes.
- Partidas IA vs IA como prueba de humo en cada cambio de reglas.
- Tests del servidor: comandos fuera de turno, tras agotar el tiempo, duplicados, reconexión, reinicio con temporizadores pendientes y pérdida de un servidor de partida (Fase 2).
- Prueba de carga con clientes simulados hasta superar 2-3 veces el pico previsto, midiendo memoria y CPU frente al presupuesto de [02 §2.2](02-arquitectura.md#22-entorno-y-presupuesto-de-recursos-restricción-dura).
- Prueba periódica de restauración de la copia de seguridad.

## Balance

Esta sección resume lo que el original solo menciona en el roadmap (M17); se amplía allí.

- El balance se ajusta con el **simulador IA vs IA** (`/tools/simulador-ia`), que se ejecuta fuera del servidor de producción ([02 §2.2](02-arquitectura.md#22-entorno-y-presupuesto-de-recursos-restricción-dura)).
- Los datos de balance viven en `/data` (JSON); ajustarlos no requiere tocar código.
- Los valores del juego original no se inventan ([pendientes-del-original.md](pendientes-del-original.md)); los tests usan datos ficticios en `core/testdata` ([D-13](decisiones.md#d-13)).
