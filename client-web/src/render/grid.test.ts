import { describe, expect, it } from "vitest";
import { centeredLayout, defaultCellHeight, defaultCellWidth, projectCell } from "./grid";

describe("proyección isométrica del grid", () => {
  it("proyecta celdas en rombos con proporción 2:1", () => {
    const layout = { originX: 100, originY: 80, cellWidth: defaultCellWidth, cellHeight: defaultCellHeight };

    expect(projectCell(0, 0, layout)).toEqual({
      center: { x: 100, y: 80 },
      vertices: [
        { x: 100, y: 64 },
        { x: 132, y: 80 },
        { x: 100, y: 96 },
        { x: 68, y: 80 },
      ],
    });
    expect(projectCell(1, 0, layout).center).toEqual({ x: 132, y: 96 });
    expect(projectCell(0, 1, layout).center).toEqual({ x: 68, y: 96 });
    expect(defaultCellWidth / defaultCellHeight).toBe(2);
  });

  it("centra el mapa en el área de dibujo", () => {
    const layout = centeredLayout(5, 3, 640, 480);
    const mapCenter = projectCell(2, 1, layout).center;

    expect(mapCenter).toEqual({ x: 320, y: 240 });
  });
});
