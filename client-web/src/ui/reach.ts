import type { ClientMessage, Position, QueryResponse } from "../net/types";
import type { ProtocolClient } from "../net/client";
import { projectCell, type GridLayout } from "../render/grid";

export function reachQuery(queryID: string, unitID: number): ClientMessage {
  return {
    v: 0,
    tipo: "consulta",
    cuerpo: { idConsulta: queryID, consulta: "alcance_unidad", idUnidad: unitID },
  };
}

export function requestReach(client: ProtocolClient, queryID: string, unitID: number): boolean {
  return client.send(JSON.stringify(reachQuery(queryID, unitID)));
}

export function reachablePositions(response: QueryResponse): Position[] {
  if (!("casillas" in response)) return [];
  return response.casillas.map(({ x, y }) => ({ x, y }));
}

export function drawReachableCells(
  context: CanvasRenderingContext2D,
  positions: readonly Position[],
  layout: GridLayout,
): void {
  context.fillStyle = "rgba(54, 144, 255, 0.32)";
  context.strokeStyle = "#65b4ff";
  context.lineWidth = 2;
  for (const position of positions) {
    const { vertices } = projectCell(position.x, position.y, layout);
    context.beginPath();
    context.moveTo(vertices[0].x, vertices[0].y);
    for (const vertex of vertices.slice(1)) context.lineTo(vertex.x, vertex.y);
    context.closePath();
    context.fill();
    context.stroke();
  }
}
