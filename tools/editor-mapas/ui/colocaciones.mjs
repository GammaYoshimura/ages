export function crearColocacion(tipo, idCatalogo, jugador, x, y) {
  if (!(["unidad", "edificio"].includes(tipo)) || !idCatalogo || !Number.isInteger(jugador) || jugador < 1 || !Number.isInteger(x) || !Number.isInteger(y) || x < 0 || y < 0) return null;
  return { jugador, tipo, idCatalogo, posicion: { x, y } };
}

export function moverColocacion(colocaciones, indice, x, y) {
  if (!colocaciones[indice] || !Number.isInteger(x) || !Number.isInteger(y) || x < 0 || y < 0) return colocaciones;
  return colocaciones.map((colocacion, i) => i === indice
    ? { ...colocacion, posicion: { x, y } }
    : colocacion);
}

export function eliminarColocacion(colocaciones, indice) {
  return colocaciones.filter((_, i) => i !== indice);
}

export function validarColocaciones(colocaciones, ancho, alto, edificios = []) {
  const errores = [];
  const ocupadas = new Map();
  for (let indice = 0; indice < colocaciones.length; indice++) {
    const colocacion = colocaciones[indice];
    const { x, y } = colocacion.posicion;
    if (!Number.isInteger(x) || !Number.isInteger(y) || x < 0 || y < 0 || x >= ancho || y >= alto) {
      errores.push({ indice, codigo: "fuera-del-mapa", mensaje: `La colocación ${indice + 1} está fuera del mapa.` });
      continue;
    }
    const huella = colocacion.tipo === "edificio"
      ? edificios.find((edificio) => edificio.id === colocacion.idCatalogo)?.huella
      : null;
    const celdas = [{ x: 0, y: 0 }, ...(Array.isArray(huella) ? huella : [])];
    const unicas = new Set(celdas.map((celda) => `${celda.x},${celda.y}`));
    for (const coord of unicas) {
      const [dx, dy] = coord.split(",").map(Number);
      const cx = x + dx;
      const cy = y + dy;
      if (cx < 0 || cy < 0 || cx >= ancho || cy >= alto) {
        errores.push({ indice, codigo: "fuera-del-mapa", mensaje: `La huella de la colocación ${indice + 1} sale del mapa.` });
        continue;
      }
      const anterior = ocupadas.get(coordKey(cx, cy));
      if (anterior !== undefined && anterior !== indice) {
        errores.push({ indice, codigo: "colision", mensaje: `La colocación ${indice + 1} se superpone con la colocación ${anterior + 1}.` });
      } else {
        ocupadas.set(coordKey(cx, cy), indice);
      }
    }
  }
  return errores;
}

function coordKey(x, y) {
  return `${x},${y}`;
}
