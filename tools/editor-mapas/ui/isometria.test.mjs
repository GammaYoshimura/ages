import assert from "node:assert/strict";
import test from "node:test";
import {
  casillaEnPunto,
  centroCasilla,
  HistorialTerreno,
  pintarCasilla,
  redimensionarCuadricula,
  rellenarRegion,
} from "./isometria.mjs";

test("convierte coordenadas del grid a rombos isométricos y vuelve", () => {
  const centro = centroCasilla(3, 2, 200, 30, 64, 32);
  assert.deepEqual(centro, { x: 232, y: 110 });
  assert.deepEqual(casillaEnPunto(centro.x, centro.y, 200, 30, 64, 32), { x: 3, y: 2 });
  assert.equal(casillaEnPunto(0, 0, 200, 30, 64, 32), null);
});

test("pintar una casilla y redimensionar conserva la zona que se solapa", () => {
  const terrenos = [[null, "pradera"], ["bosque", null]];
  assert.equal(pintarCasilla(terrenos, 0, 0, "agua"), true);
  assert.equal(pintarCasilla(terrenos, 4, 0, "agua"), false);
  assert.deepEqual(redimensionarCuadricula(terrenos, 3, 1), [["agua", "pradera", null]]);
});

test("rellenar cambia la región contigua sin cruzar terrenos distintos", () => {
  const terrenos = [[null, null, "roca"], [null, "roca", "roca"]];
  assert.equal(rellenarRegion(terrenos, 0, 0, "pradera"), true);
  assert.deepEqual(terrenos, [["pradera", "pradera", "roca"], ["pradera", "roca", "roca"]]);
});

test("deshacer y rehacer recuperan las ediciones de terreno y recursos", () => {
  const mapa = { terrenos: [[null]], recursos: [[null]] };
  const historial = new HistorialTerreno();
  historial.registrar(mapa);
  mapa.terrenos[0][0] = "pradera";
  assert.equal(historial.deshacer(mapa), true);
  assert.equal(mapa.terrenos[0][0], null);
  assert.equal(historial.rehacer(mapa), true);
  assert.equal(mapa.terrenos[0][0], "pradera");
});
