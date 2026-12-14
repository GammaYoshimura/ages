export function centroCasilla(x, y, origenX, origenY, ancho, alto) {
  return {
    x: origenX + (x - y) * ancho / 2,
    y: origenY + (x + y) * alto / 2,
  };
}

export function casillaEnPunto(px, py, origenX, origenY, ancho, alto) {
  const u = (px - origenX) / (ancho / 2);
  const v = (py - origenY) / (alto / 2);
  const x = Math.round((u + v) / 2);
  const y = Math.round((v - u) / 2);
  const centro = centroCasilla(x, y, origenX, origenY, ancho, alto);
  const dentroDelDiamante = Math.abs(px - centro.x) / (ancho / 2) + Math.abs(py - centro.y) / (alto / 2) <= 1;
  return dentroDelDiamante && x >= 0 && y >= 0 ? { x, y } : null;
}

export function pintarCasilla(terrenos, x, y, terreno) {
  if (!terrenos[y] || x < 0 || x >= terrenos[y].length || terrenos[y][x] === terreno) return false;
  terrenos[y][x] = terreno;
  return true;
}

export function rellenarRegion(terrenos, x, y, terreno) {
  if (!terrenos[y] || x < 0 || x >= terrenos[y].length) return false;
  const anterior = terrenos[y][x];
  if (anterior === terreno) return false;
  const queue = [[x, y]];
  let head = 0;
  while (head < queue.length) {
    const [cx, cy] = queue[head++];
    if (!terrenos[cy] || terrenos[cy][cx] !== anterior) continue;
    terrenos[cy][cx] = terreno;
    queue.push([cx + 1, cy], [cx - 1, cy], [cx, cy + 1], [cx, cy - 1]);
  }
  return true;
}

export function redimensionarCuadricula(grid, ancho, alto) {
  return Array.from({ length: alto }, (_, y) =>
    Array.from({ length: ancho }, (_, x) => grid[y]?.[x] ?? null));
}

function copiarCuadriculas(mapa) {
  return {
    terrenos: structuredClone(mapa.terrenos),
    recursos: structuredClone(mapa.recursos ?? []),
  };
}

export class HistorialTerreno {
  pasado = [];
  futuro = [];

  registrar(mapa) {
    this.pasado.push(copiarCuadriculas(mapa));
    this.futuro = [];
  }

  deshacer(mapa) {
    if (!this.pasado.length) return false;
    this.futuro.push(copiarCuadriculas(mapa));
    aplicarCuadriculas(mapa, this.pasado.pop());
    return true;
  }

  rehacer(mapa) {
    if (!this.futuro.length) return false;
    this.pasado.push(copiarCuadriculas(mapa));
    aplicarCuadriculas(mapa, this.futuro.pop());
    return true;
  }

  limpiar() {
    this.pasado = [];
    this.futuro = [];
  }
}

function aplicarCuadriculas(mapa, snapshot) {
  mapa.terrenos = snapshot.terrenos;
  mapa.recursos = snapshot.recursos;
}
