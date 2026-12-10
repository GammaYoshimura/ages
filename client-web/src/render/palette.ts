export type TerrainPalette = ReadonlyMap<string, string>;

export function createTerrainPalette(terrainTypes: readonly string[]): TerrainPalette {
  const uniqueTypes = [...new Set(terrainTypes)].sort((left, right) => left.localeCompare(right));
  const palette = new Map<string, string>();
  uniqueTypes.forEach((terrainType, index) => {
    const hue = (index * 360) / uniqueTypes.length;
    palette.set(terrainType, `hsl(${hue} 42% 42%)`);
  });
  return palette;
}

export function terrainColor(terrainType: string, palette: TerrainPalette): string {
  return palette.get(terrainType) ?? "#526858";
}
