import assert from "node:assert/strict";
import test from "node:test";
import { crearColocacion, eliminarColocacion, moverColocacion, validarColocaciones } from "./colocaciones.mjs";

const unidad = (x, y) => ({ jugador: 1, tipo: "unidad", idCatalogo: "soldado", posicion: { x, y } });

test("mueve y elimina colocaciones seleccionadas sin cambiar las demás", () => {
  const original = [unidad(0, 0), unidad(1, 0)];
  const moved = moverColocacion(original, 1, 2, 1);
  assert.deepEqual(moved[1].posicion, { x: 2, y: 1 });
  assert.deepEqual(original[1].posicion, { x: 1, y: 0 });
  assert.deepEqual(eliminarColocacion(moved, 0), [moved[1]]);
});

test("crea colocaciones solo con ID de catálogo, jugador y coordenadas válidos", () => {
  assert.deepEqual(crearColocacion("unidad", "soldado", 2, 1, 0), { jugador: 2, tipo: "unidad", idCatalogo: "soldado", posicion: { x: 1, y: 0 } });
  assert.equal(crearColocacion("unidad", "", 1, 0, 0), null);
  assert.equal(crearColocacion("unidad", "soldado", 0, 0, 0), null);
  assert.equal(crearColocacion("mago", "soldado", 1, 0, 0), null);
});

test("señala colocaciones fuera del grid y huellas que se solapan", () => {
  const placements = [
    { jugador: 1, tipo: "edificio", idCatalogo: "casa", posicion: { x: 0, y: 0 } },
    unidad(1, 0),
    unidad(7, 0),
  ];
  const errors = validarColocaciones(placements, 4, 3, [{ id: "casa", huella: [{ x: 1, y: 0 }] }]);
  assert.deepEqual(errors.map(({ codigo, indice }) => [codigo, indice]), [["colision", 1], ["fuera-del-mapa", 2]]);
});

test("la huella conocida no puede salir del grid aunque su ancla quepa", () => {
  const placements = [{ jugador: 1, tipo: "edificio", idCatalogo: "casa", posicion: { x: 2, y: 0 } }];
  const errors = validarColocaciones(placements, 3, 2, [{ id: "casa", huella: [{ x: 1, y: 0 }] }]);
  assert.equal(errors[0]?.codigo, "fuera-del-mapa");
});
