# Editor local de mapas

En la raíz del proyecto, inicia el servicio de desarrollo:

```sh
go run ./tools/editor-mapas
```

Escucha solo en `127.0.0.1:8091` y solo lee/escribe mapas JSON dentro de `data/mapas/`. Para probar otra biblioteca local se puede usar `-directorio /ruta/a/mapas`; el servicio nunca acepta una dirección de escucha no local.

La interfaz visual se incorpora en M23.04. El servicio no contiene reglas de partida y no se despliega en el servidor público.
