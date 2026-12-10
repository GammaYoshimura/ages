# 07 — Cliente, interfaz y plataformas

Los clientes no contienen reglas: ver [02 §2.3](02-arquitectura.md#23-cliente-fino-y-núcleo-solo-en-el-servidor). El contrato es [protocolo.md](protocolo.md).

## 11.1 Interfaz
- Cuenta atrás del turno bien visible, con cambio de color al final.
- Botón **"Finalizar día"** siempre accesible.
- Seleccionar la **siguiente unidad con acciones pendientes** (tecla y botón).
- Panel de unidad seleccionada: vida, movimiento restante, acciones.
- Casillas alcanzables en azul, objetivos atacables en rojo, daño estimado al pasar el cursor.
- Minimapa, cámara con arrastre y zoom, registro de eventos.
- Aviso opcional al terminar el turno si quedan unidades sin mover.

## 11.2 Móvil y táctil
- Gestos: toque para seleccionar, arrastre para cámara, pellizco para zoom, pulsación larga para información.
- Objetivos táctiles grandes; interfaz usable con una mano.
- Soporte de pantallas pequeñas y áreas seguras (notch).

## 11.3 Clientes y plataformas
- **Prototipo web (desechable):** para probar mecánicas y sensaciones con gente de forma rápida. Sin reglas de juego; solo dibujo, entrada y protocolo.
- **Cliente Flutter (definitivo):** Android, iOS, Windows, macOS y Linux desde una sola base. Render del grid con `CustomPainter` o con el motor Flame (a decidir en el milestone). Paquetes previstos: notificaciones push (`firebase_messaging`), anuncios y consentimiento (`google_mobile_ads` con UMP), Sign in with Apple y compras si se añaden.
- Al ser una app nativa con contenido empaquetado y notificaciones, cumple lo que pide Apple (no es una web envuelta).
- Orden recomendado: prototipo web → Flutter en Android → iOS → escritorio.
- Modo sin conexión: no incluido de momento (ver [02 §2.3](02-arquitectura.md#23-cliente-fino-y-núcleo-solo-en-el-servidor)).
