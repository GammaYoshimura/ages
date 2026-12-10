# 08 — Monetización, privacidad y cuentas

## 12. Monetización y privacidad

- Publicidad **mínima y no invasiva**: banner discreto en menús y lobby, y vídeo opcional a cambio de una recompensa menor. **Nunca durante una partida con el reloj corriendo.**
- AdMob en móvil con el **mensaje de consentimiento UMP** (obligatorio en el EEE) y banner web discreto.
- Política de privacidad, aviso de datos usados para entrenar bots y mecanismo de borrado de cuenta.
- Compra opcional de "quitar anuncios" o cosméticos: **no incluida** por ahora (decisión del propietario); dejar el diseño preparado para añadirla. En consecuencia no hay tienda interna ([D-11](decisiones.md#d-11)).
- Costes de publicación: cuenta de Google Play ya disponible; cuenta de Apple Developer pendiente.

## 8.9 Seguridad y cuentas
- Invitado inicial (identificador de dispositivo) con conversión posterior a cuenta (correo, Google, Apple; si hay inicio de sesión de terceros en iOS, ofrecer también **Sign in with Apple**).
- **Eliminación de cuenta desde la aplicación** (obligatoria en las tiendas).
- Sesiones con tokens firmados, límite de intentos, protección contra reconexiones masivas.
- El servidor autoritativo ya impide trampas de estado; añadir detección de patrones de cliente modificado y sistema de reportes y bloqueos.
