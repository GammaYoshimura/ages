import { describe, expect, it } from "vitest";
import type { Tile } from "../net/types";
import { pickCell, pointerToCanvasPoint, selectUnitAtPoint, unitAt } from "./select";

const layout = { originX: 100, originY: 80, cellWidth: 64, cellHeight: 32 };
const map: Tile[][] = [
  [
    { terreno: { tipo: "terreno-ficticio", costeMovimiento: 1, transitable: true, bonusDefensa: 0 }, ocupante: { tipo: "unidad", id: 7 } },
    { terreno: { tipo: "terreno-ficticio", costeMovimiento: 1, transitable: true, bonusDefensa: 0 }, ocupante: { tipo: "", id: 0 } },
  ],
  [{ terreno: { tipo: "terreno-ficticio", costeMovimiento: 1, transitable: true, bonusDefensa: 0 }, ocupante: { tipo: "", id: 0 } }],
];

describe("selección sobre el grid isométrico", () => {
  it("convierte el centro de un rombo a la celda del servidor", () => {
    expect(pickCell({ x: 100, y: 80 }, map, layout)).toEqual({ x: 0, y: 0 });
    expect(pickCell({ x: 132, y: 96 }, map, layout)).toEqual({ x: 1, y: 0 });
    expect(pickCell({ x: 68, y: 96 }, map, layout)).toEqual({ x: 0, y: 1 });
    expect(pickCell({ x: 10, y: 10 }, map, layout)).toBeNull();
  });

  it("selecciona solo la unidad que ocupa la casilla pulsada", () => {
    const position = pickCell({ x: 100, y: 80 }, map, layout);
    expect(unitAt(position, map)).toBe(7);
    expect(selectUnitAtPoint({ x: 132, y: 96 }, map, layout)).toBeNull();
    expect(selectUnitAtPoint({ x: 100, y: 80 }, map, layout)).toEqual({ x: 0, y: 0 });
  });

  it("escala las coordenadas del puntero al tamaño interno del canvas", () => {
    expect(pointerToCanvasPoint(60, 45, { left: 10, top: 5, width: 100, height: 80 }, 200, 160)).toEqual({ x: 100, y: 80 });
  });
});
