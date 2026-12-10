# 01 — Visión y principios

## Visión

Juego de estrategia **por turnos sobre grid**, idéntico en mecánicas al Age of Empires de Nintendo DS, con modo online, partidas contra la CPU y versiones para web, escritorio y móvil. Gratuito, con publicidad mínima y no invasiva (ver [08](08-monetizacion-privacidad-y-cuentas.md)).

## 1. Principios de diseño

1. **Simulación pura separada del render y de la red.** Toda la lógica vive en un módulo sin dependencias de interfaz gráfica, red, base de datos ni reloj del sistema. Entrada: estado + comando. Salida: nuevo estado + eventos. (Redacción actualizada, ver [D-14](decisiones.md#d-14).)
2. **Servidor autoritativo.** El cliente propone comandos; el servidor valida con las mismas reglas y es la única fuente de verdad.
3. **Determinismo.** Todo el azar sale de un generador con semilla guardada en el estado. Mismo estado + mismos comandos = mismo resultado.
4. **Los comandos se procesan uno a uno**, en orden. No hay movimiento simultáneo.
5. **El reloj es un tope, no una duración.** El jugador puede terminar antes con "Finalizar día". Detalle en [03 §Reloj](03-reglas-del-juego.md#51-reloj).
6. **Cliente sin reglas.** Detalle de la decisión en [02 §Cliente fino](02-arquitectura.md#23-cliente-fino-y-núcleo-solo-en-el-servidor).
7. **Preparado para escalar sin reescribir**: mono-instancia primero, multi-servidor después, con las mismas interfaces ([05](05-servidor-lobby-y-partidas.md)).

## 13. Ambientación propia y propiedad intelectual

- Se copian **las mecánicas y la estructura de juego**, no el nombre, el arte, la música, los textos ni los diseños concretos.
- Nombre del juego, facciones, unidades y edificios con **nombres y ambientación propios**. Las referencias históricas generales son libres.
- Todo el arte y el audio deben ser **propios, generados con licencia verificada o con licencia libre compatible**. Registrar el origen y la licencia de cada recurso en [licencias-assets.md](licencias-assets.md).
- Los datos de `/data` usan identificadores internos neutros; los nombres visibles viven en archivos de localización.
