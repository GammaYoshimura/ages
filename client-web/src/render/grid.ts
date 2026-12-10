import type { Tile } from "../net/types";
import { createTerrainPalette, terrainColor } from "./palette";

export interface Point {
  x: number;
  y: number;
}

export interface GridLayout {
  originX: number;
  originY: number;
  cellWidth: number;
  cellHeight: number;
}

export interface ProjectedCell {
  center: Point;
  vertices: [Point, Point, Point, Point];
}

export const defaultCellWidth = 64;
export const defaultCellHeight = 32;

export function projectCell(x: number, y: number, layout: GridLayout): ProjectedCell {
  const center = {
    x: layout.originX + ((x - y) * layout.cellWidth) / 2,
    y: layout.originY + ((x + y) * layout.cellHeight) / 2,
  };
  const halfWidth = layout.cellWidth / 2;
  const halfHeight = layout.cellHeight / 2;
  return {
    center,
    vertices: [
      { x: center.x, y: center.y - halfHeight },
      { x: center.x + halfWidth, y: center.y },
      { x: center.x, y: center.y + halfHeight },
      { x: center.x - halfWidth, y: center.y },
    ],
  };
}

export function centeredLayout(
  mapWidth: number,
  mapHeight: number,
  canvasWidth: number,
  canvasHeight: number,
  cellWidth = defaultCellWidth,
  cellHeight = defaultCellHeight,
): GridLayout {
  return {
    originX: canvasWidth / 2 - ((mapWidth - mapHeight) * cellWidth) / 4,
    originY: canvasHeight / 2 - ((mapWidth + mapHeight - 2) * cellHeight) / 4,
    cellWidth,
    cellHeight,
  };
}

export function drawGrid(
  context: CanvasRenderingContext2D,
  map: Tile[][],
  canvasWidth: number,
  canvasHeight: number,
  cellWidth = defaultCellWidth,
  cellHeight = defaultCellHeight,
): void {
  const mapHeight = map.length;
  const mapWidth = Math.max(0, ...map.map((row) => row.length));
  const layout = centeredLayout(mapWidth, mapHeight, canvasWidth, canvasHeight, cellWidth, cellHeight);
  const palette = createTerrainPalette(map.flatMap((row) => row.map((tile) => tile.terreno.tipo)));
  context.clearRect(0, 0, canvasWidth, canvasHeight);
  context.strokeStyle = "#182a23";
  context.lineWidth = 1;

  for (let y = 0; y < map.length; y++) {
    for (let x = 0; x < map[y].length; x++) {
      const { vertices } = projectCell(x, y, layout);
      context.beginPath();
      context.moveTo(vertices[0].x, vertices[0].y);
      for (const vertex of vertices.slice(1)) context.lineTo(vertex.x, vertex.y);
      context.closePath();
		context.fillStyle = terrainColor(map[y][x].terreno.tipo, palette);
      context.fill();
      context.stroke();
    }
  }
}
