import { describe, expect, it } from "vitest";
import { createTerrainPalette, terrainColor } from "./palette";

describe("paleta provisional de terreno", () => {
  it("asigna un color distinto a cada tipo y conserva el resultado al reordenar", () => {
    const terrainTypes = ["terreno-ficticio-b", "terreno-ficticio-a", "terreno-ficticio-c"];
    const palette = createTerrainPalette(terrainTypes);
    const reordered = createTerrainPalette([...terrainTypes].reverse());

    expect(new Set(palette.values()).size).toBe(terrainTypes.length);
    for (const terrainType of terrainTypes) {
      expect(reordered.get(terrainType)).toBe(palette.get(terrainType));
    }
    expect(terrainColor("terreno-no-listado", palette)).toBe("#526858");
  });
});
