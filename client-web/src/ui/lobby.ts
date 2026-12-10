import type { ClientMessage } from "../net/types";

export interface CreatedMatch {
  partidaId: string;
  tokenJugador: string;
  tokenInvitacion: string;
  jugador: number;
}

export function joinMessage(matchID: string, token: string): ClientMessage {
  return { v: 0, tipo: "unirse", cuerpo: { partidaId: matchID, token } };
}

export async function createDemoMatch(fetcher: typeof fetch = fetch): Promise<CreatedMatch> {
  const response = await fetcher("/api/partidas", { method: "POST" });
  if (!response.ok) throw new Error("No se pudo crear la partida de prueba");
  return await response.json() as CreatedMatch;
}

export function inviteURL(location: Location, match: CreatedMatch): string {
  const url = new URL(location.href);
  url.search = "";
  url.searchParams.set("partidaId", match.partidaId);
  url.searchParams.set("token", match.tokenInvitacion);
  url.searchParams.set("jugador", "2");
  return url.toString();
}
