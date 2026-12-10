import type { Position, Tile } from "../net/types";
import { projectCell, type GridLayout, type Point } from "../render/grid";

export interface CanvasRect {
  left: number;
  top: number;
  width: number;
  height: number;
}

export function pointerToCanvasPoint(
  clientX: number,
  clientY: number,
  rect: CanvasRect,
  canvasWidth: number,
  canvasHeight: number,
): Point {
  return {
    x: ((clientX - rect.left) * canvasWidth) / rect.width,
    y: ((clientY - rect.top) * canvasHeight) / rect.height,
  };
}

export function pickCell(point: Point, map: Tile[][], layout: GridLayout): Position | null {
  const deltaX = (point.x - layout.originX) / layout.cellWidth;
  const deltaY = (point.y - layout.originY) / layout.cellHeight;
  const projectedX = deltaX + deltaY;
  const projectedY = deltaY - deltaX;
  const x = Math.floor(projectedX + 0.5);
  const y = Math.floor(projectedY + 0.5);

  if (
    Math.abs(projectedX - x) > 0.5 ||
    Math.abs(projectedY - y) > 0.5 ||
    y < 0 ||
    y >= map.length ||
    x < 0 ||
    x >= map[y].length
  ) {
    return null;
  }
  return { x, y };
}

export function unitAt(position: Position | null, map: Tile[][]): number | null {
  if (!position) return null;
  const occupant = map[position.y]?.[position.x]?.ocupante;
  return occupant?.tipo === "unidad" ? occupant.id : null;
}

export function selectUnitAtPoint(point: Point, map: Tile[][], layout: GridLayout): Position | null {
  const position = pickCell(point, map, layout);
  return unitAt(position, map) === null ? null : position;
}

export function drawSelectedCell(
  context: CanvasRenderingContext2D,
  position: Position | null,
  layout: GridLayout,
): void {
  if (!position) return;
  const { vertices } = projectCell(position.x, position.y, layout);
  context.beginPath();
  context.moveTo(vertices[0].x, vertices[0].y);
  for (const vertex of vertices.slice(1)) context.lineTo(vertex.x, vertex.y);
  context.closePath();
  context.fillStyle = "rgba(74, 163, 255, 0.3)";
  context.strokeStyle = "#83c5ff";
  context.lineWidth = 3;
  context.fill();
  context.stroke();
}
