import { describe, expect, it, vi } from "vitest";
import { createDemoMatch, inviteURL, joinMessage } from "./lobby";

describe("lobby de prueba", () => {
  it("crea partidas y prepara el mensaje de unión del protocolo", async () => {
    const fetcher = vi.fn(async () => new Response(JSON.stringify({ partidaId: "p-1", tokenJugador: "a", tokenInvitacion: "b", jugador: 1 }), { status: 201 }));
    await expect(createDemoMatch(fetcher)).resolves.toMatchObject({ partidaId: "p-1", jugador: 1 });
    expect(fetcher).toHaveBeenCalledWith("/api/partidas", { method: "POST" });
    expect(joinMessage("p-1", "a")).toEqual({ v: 0, tipo: "unirse", cuerpo: { partidaId: "p-1", token: "a" } });
  });

  it("genera un enlace para el segundo jugador", () => {
    const location = { href: "https://ages.example/?otra=cosa" } as Location;
    const link = new URL(inviteURL(location, { partidaId: "p-1", tokenJugador: "a", tokenInvitacion: "b", jugador: 1 }));
    expect(link.searchParams.get("partidaId")).toBe("p-1");
    expect(link.searchParams.get("token")).toBe("b");
    expect(link.searchParams.get("jugador")).toBe("2");
    expect(link.searchParams.has("otra")).toBe(false);
  });
});
