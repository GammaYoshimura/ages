import type { ClientMessage, Position, QueryResponse } from "../net/types";
import type { ProtocolClient } from "../net/client";
import { projectCell, type GridLayout } from "../render/grid";

export interface DamageEstimate {
  minimum: number;
  maximum: number;
}

export function attackTargetsQuery(queryID: string, unitID: number): ClientMessage {
  return { v: 0, tipo: "consulta", cuerpo: { idConsulta: queryID, consulta: "objetivos_unidad", idUnidad: unitID } };
}

export function requestAttackTargets(client: ProtocolClient, queryID: string, unitID: number): boolean {
  return client.send(JSON.stringify(attackTargetsQuery(queryID, unitID)));
}

export function targetIDs(response: QueryResponse): number[] {
  return "objetivos" in response ? [...response.objetivos] : [];
}

export function damageEstimateQuery(queryID: string, unitID: number, targetID: number): ClientMessage {
  return {
    v: 0,
    tipo: "consulta",
    cuerpo: { idConsulta: queryID, consulta: "estimar_daño", idUnidad: unitID, idObjetivo: targetID },
  };
}

export function requestDamageEstimate(client: ProtocolClient, queryID: string, unitID: number, targetID: number): boolean {
  return client.send(JSON.stringify(damageEstimateQuery(queryID, unitID, targetID)));
}

export function parseDamageEstimate(response: QueryResponse): DamageEstimate | null {
  return "dañoMinimo" in response && "dañoMaximo" in response
    ? { minimum: response.dañoMinimo, maximum: response.dañoMaximo }
    : null;
}

export function attackCommand(commandID: string, sequence: number, unitID: number, targetID: number): ClientMessage {
  return {
    v: 0,
    tipo: "comando",
    cuerpo: { idComando: commandID, seq: sequence, comando: "ATACAR", idUnidad: unitID, idObjetivo: targetID },
  };
}

export function sendAttackCommand(
  client: ProtocolClient,
  commandID: string,
  sequence: number,
  unitID: number,
  targetID: number,
): boolean {
  return client.send(JSON.stringify(attackCommand(commandID, sequence, unitID, targetID)));
}

export function drawAttackTargets(
  context: CanvasRenderingContext2D,
  positions: readonly Position[],
  layout: GridLayout,
): void {
  context.fillStyle = "rgba(218, 48, 42, 0.42)";
  context.strokeStyle = "#ff6961";
  context.lineWidth = 3;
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
