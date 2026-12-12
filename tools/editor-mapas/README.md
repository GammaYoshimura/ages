# Editor local de mapas

En la raíz del proyecto, inicia el servicio de desarrollo:

```sh
go run ./tools/editor-mapas
```

Abre [http://127.0.0.1:8091](http://127.0.0.1:8091) en el navegador. Escucha solo en `127.0.0.1:8091` y solo lee/escribe mapas JSON dentro de `data/mapas/`. Para probar otra biblioteca local se puede usar `-directorio /ruta/a/mapas`; el servicio nunca acepta una dirección de escucha no local.

La biblioteca permite crear mapas vacíos con dimensiones elegidas, abrirlos, guardar cambios de metadatos, duplicarlos y renombrarlos. Un conflicto o error se muestra sin cerrar ni descartar el borrador. El contrato de mapas se guarda como JSON v1. La pintura de casillas se incorpora en M23.05. El servicio no contiene reglas de partida y no se despliega en el servidor público.
