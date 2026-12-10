import { describe, expect, it, vi } from "vitest";
import type { ProtocolClient } from "../net/client";
import { moveCommand, sendMoveCommand } from "./move";

describe("comando de movimiento", () => {
  it("envía la selección y el destino al servidor sin calcular reglas", () => {
    const command = moveCommand("c-24", 4, 7, { x: 3, y: 2 });
    expect(command).toEqual({
      v: 0,
      tipo: "comando",
      cuerpo: {
        idComando: "c-24",
        seq: 4,
        comando: "MOVER",
        idUnidad: 7,
        destino: { x: 3, y: 2 },
      },
    });

    const send = vi.fn(() => true);
    expect(sendMoveCommand({ send } as unknown as ProtocolClient, "c-24", 4, 7, { x: 3, y: 2 })).toBe(true);
    expect(send).toHaveBeenCalledWith(JSON.stringify(command));
  });
});
