import type { Building, Unit } from "../net/types";
import { projectCell, type GridLayout, type Point } from "./grid";

export type EntityKind = "unit" | "building";

export interface ProjectedEntity {
  kind: EntityKind;
  id: number;
  owner: number;
  center: Point;
}

export function projectEntities(
  units: Record<string, Unit> | undefined,
  buildings: Record<string, Building> | undefined,
  layout: GridLayout,
): ProjectedEntity[] {
  const markers: ProjectedEntity[] = [];
  for (const unit of Object.values(units ?? {})) {
    markers.push({
      kind: "unit",
      id: unit.id,
      owner: unit.dueno,
      center: projectCell(unit.posicion.x, unit.posicion.y, layout).center,
    });
  }
  for (const building of Object.values(buildings ?? {})) {
    markers.push({
      kind: "building",
      id: building.id,
      owner: building.dueno,
      center: projectCell(building.posicion.x, building.posicion.y, layout).center,
    });
  }
  return markers.sort((left, right) => {
    const depth = left.center.y - right.center.y;
    if (depth !== 0) return depth;
    if (left.kind !== right.kind) return left.kind.localeCompare(right.kind);
    return left.id - right.id;
  });
}

export function drawEntities(
  context: CanvasRenderingContext2D,
  units: Record<string, Unit> | undefined,
  buildings: Record<string, Building> | undefined,
  layout: GridLayout,
): void {
  for (const entity of projectEntities(units, buildings, layout)) {
    if (entity.kind === "unit") drawUnit(context, entity.center);
    else drawBuilding(context, entity.center);
  }
}

function drawUnit(context: CanvasRenderingContext2D, center: Point): void {
  context.beginPath();
  context.ellipse(center.x, center.y + 2, 8, 5, 0, 0, Math.PI * 2);
  context.fillStyle = "#17251e";
  context.fill();
  context.beginPath();
  context.arc(center.x, center.y - 5, 6, 0, Math.PI * 2);
  context.fillStyle = "#f4c95d";
  context.strokeStyle = "#17251e";
  context.lineWidth = 2;
  context.fill();
  context.stroke();
}

function drawBuilding(context: CanvasRenderingContext2D, center: Point): void {
  context.beginPath();
  context.moveTo(center.x, center.y - 10);
  context.lineTo(center.x + 10, center.y - 4);
  context.lineTo(center.x, center.y + 2);
  context.lineTo(center.x - 10, center.y - 4);
  context.closePath();
  context.fillStyle = "#8ecae6";
  context.strokeStyle = "#17251e";
  context.lineWidth = 2;
  context.fill();
  context.stroke();
  context.fillRect(center.x - 7, center.y - 4, 14, 8);
  context.strokeRect(center.x - 7, center.y - 4, 14, 8);
}
