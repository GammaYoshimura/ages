import type { ClientMessage, Position } from "../net/types";
import type { ProtocolClient } from "../net/client";

export function moveCommand(commandID: string, sequence: number, unitID: number, destination: Position): ClientMessage {
  return {
    v: 0,
    tipo: "comando",
    cuerpo: {
      idComando: commandID,
      seq: sequence,
      comando: "MOVER",
      idUnidad: unitID,
      destino: destination,
    },
  };
}

export function sendMoveCommand(
  client: ProtocolClient,
  commandID: string,
  sequence: number,
  unitID: number,
  destination: Position,
): boolean {
  return client.send(JSON.stringify(moveCommand(commandID, sequence, unitID, destination)));
}
