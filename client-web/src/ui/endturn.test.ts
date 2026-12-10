import { describe, expect, it, vi } from "vitest";
import type { ProtocolClient } from "../net/client";
import { createEndTurnButton, endTurnCommand, sendEndTurnCommand } from "./endturn";

describe("finalizar día", () => {
  it("construye y envía el comando al servidor", () => {
    const command = endTurnCommand("c-25", 5);
    expect(command).toEqual({
      v: 0,
      tipo: "comando",
      cuerpo: { idComando: "c-25", seq: 5, comando: "FINALIZAR_DIA" },
    });

    const send = vi.fn(() => true);
    expect(sendEndTurnCommand({ send } as unknown as ProtocolClient, "c-25", 5)).toBe(true);
    expect(send).toHaveBeenCalledWith(JSON.stringify(command));
  });

  it("expone un botón accesible por teclado que envía el comando al activarse", () => {
    const send = vi.fn();
    let click: EventListener | undefined;
    const button = {
      type: "",
      textContent: "",
      setAttribute: vi.fn(),
      addEventListener: vi.fn((_type: string, listener: EventListener) => { click = listener; }),
    } as unknown as HTMLButtonElement;
    const document = { createElement: vi.fn(() => button) } as unknown as Document;
    const result = createEndTurnButton(document, send);

    expect(result).toBe(button);
    expect(button.type).toBe("button");
    expect(button.textContent).toBe("Finalizar día");
    expect(button.setAttribute).toHaveBeenCalledWith("aria-keyshortcuts", "Enter Space");
    click?.(new Event("click"));
    expect(send).toHaveBeenCalledOnce();
  });
});
