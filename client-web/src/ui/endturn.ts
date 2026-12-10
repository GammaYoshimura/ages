import type { ProtocolClient } from "../net/client";
import type { ClientMessage } from "../net/types";

export function endTurnCommand(commandID: string, sequence: number): ClientMessage {
  return {
    v: 0,
    tipo: "comando",
    cuerpo: {
      idComando: commandID,
      seq: sequence,
      comando: "FINALIZAR_DIA",
    },
  };
}

export function sendEndTurnCommand(client: ProtocolClient, commandID: string, sequence: number): boolean {
  return client.send(JSON.stringify(endTurnCommand(commandID, sequence)));
}

export function createEndTurnButton(
  document: Document,
  send: () => void,
): HTMLButtonElement {
  const button = document.createElement("button");
  button.type = "button";
  button.textContent = "Finalizar día";
  button.setAttribute("aria-keyshortcuts", "Enter Space");
  button.addEventListener("click", send);
  return button;
}
