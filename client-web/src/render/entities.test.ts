import { describe, expect, it } from "vitest";
import type { Building, Unit } from "../net/types";
import { projectEntities } from "./entities";

describe("posiciones de entidades isométricas", () => {
  it("proyecta unidades y edificios usando las posiciones del estado", () => {
    const units: Record<string, Unit> = {
      "7": {
        id: 7,
        tipo: "unidad-ficticia",
        dueno: 1,
        posicion: { x: 1, y: 0 },
        vida: 5,
        vidaMaxima: 5,
        puntosMovimiento: 2,
        movimientoRestante: 2,
        accionesPorTurno: 1,
        accionesRestantes: 1,
        inventario: {},
      },
    };
    const buildings: Record<string, Building> = {
      "3": {
        id: 3,
        tipo: "edificio-ficticio",
        dueno: 2,
        posicion: { x: 0, y: 1 },
        huella: [{ x: 0, y: 1 }],
        vida: 10,
        completo: true,
      },
    };
    const entities = projectEntities(units, buildings, {
      originX: 100,
      originY: 80,
      cellWidth: 64,
      cellHeight: 32,
    });

    expect(entities).toContainEqual({ kind: "unit", id: 7, owner: 1, center: { x: 132, y: 96 } });
    expect(entities).toContainEqual({ kind: "building", id: 3, owner: 2, center: { x: 68, y: 96 } });
  });
});
