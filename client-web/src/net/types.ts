export const protocolVersion = 0 as const;

export type Envelope<Type extends string, Body> = {
  v: typeof protocolVersion;
  tipo: Type;
  cuerpo: Body;
};

export interface Position {
  x: number;
  y: number;
}

export interface CommandRequest {
  idComando: string;
  seq: number;
  comando: string;
  idUnidad?: number;
  idObjetivo?: number;
  destino?: Position;
}

export interface QueryRequest {
  idConsulta: string;
  consulta: string;
  idUnidad?: number;
  idObjetivo?: number;
  tipoEdificio?: string;
  posicion?: Position;
}

export interface GameState {
  semilla?: number;
  turno?: number;
  jugadorActivo?: number;
  config?: {
    limiteTurnoMs?: number;
    direccionesMovimiento?: 4 | 8;
    modoContadorTurnos?: string;
  };
  limiteTurnoUTC?: string;
  fase?: "turno" | "fin" | string;
  ganador?: number;
  mapa?: Tile[][];
  unidades?: Record<string, Unit>;
  edificios?: Record<string, Building>;
  jugadores?: Player[];
  [field: string]: unknown;
}

export interface Tile {
  terreno: Terrain;
  recurso?: { tipo: string; cantidad: number };
  ocupante?: { tipo: string; id: number };
}

export interface Terrain {
  tipo: string;
  costeMovimiento: number;
  transitable: boolean;
  bonusDefensa: number;
}

export interface Unit {
  id: number;
  tipo: string;
  dueno: number;
  posicion: Position;
  vida: number;
  vidaMaxima: number;
  puntosMovimiento: number;
  movimientoRestante: number;
  accionesPorTurno: number;
  accionesRestantes: number;
  inventario: Record<string, number>;
}

export interface Building {
  id: number;
  tipo: string;
  dueno: number;
  posicion: Position;
  huella: Position[];
  vida: number;
  completo: boolean;
}

export interface Player {
  id: number;
  ultimaSecuencia?: number;
  recursos: Record<string, number>;
  edad: string;
  tecnologias: string[];
  vision: boolean[][];
}

export interface GameEvent {
  evento: string;
  idUnidad?: number;
  idAtacante?: number;
  idObjetivo?: number;
  daño?: number;
  accionConsumida?: boolean;
  jugadorActivo?: number;
  ganador?: number;
  origen?: Position;
  destino?: Position;
  camino?: Position[];
}

export type ClientMessage =
  | Envelope<"unirse", { partidaId: string; token: string }>
  | Envelope<"comando", CommandRequest>
  | Envelope<"consulta", QueryRequest>
  | Envelope<"rendirse", { idComando: string; seq: number }>
  | Envelope<"ping", { marca: string }>
  | Envelope<"resincronizar", { partidaId: string; seqEstado: number }>;

export type ServerMessage =
  | Envelope<"estado_completo", { partidaId: string; seqEstado: number; estado: GameState }>
  | Envelope<"eventos", { seqEstado: number; eventos: GameEvent[] }>
  | Envelope<"error_comando", { idComando: string; codigo: string; motivo: string }>
  | Envelope<"respuesta_consulta", QueryResponse>
  | Envelope<"error_consulta", { idConsulta: string; codigo: string; motivo: string }>
  | Envelope<"cambio_turno", { jugadorActivo: number; inicioUtc: string; limiteUtc: string; ahoraUtc: string }>
  | Envelope<"fin_partida", { ganador: number; motivo: string }>
  | Envelope<"pong", { marca: string }>;

export type QueryResponse =
  | { idConsulta: string; casillas: Array<Position & { coste: number }> }
  | { idConsulta: string; objetivos: number[] }
  | { idConsulta: string; dañoMinimo: number; dañoMaximo: number }
  | { idConsulta: string; valido: boolean; motivo: string };

export type ProtocolMessage = ClientMessage | ServerMessage;

const protocolTypes = new Set([
  "unirse",
  "comando",
  "consulta",
  "rendirse",
  "ping",
  "resincronizar",
  "estado_completo",
  "eventos",
  "error_comando",
  "respuesta_consulta",
  "error_consulta",
  "cambio_turno",
  "fin_partida",
  "pong",
]);

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function parseProtocolMessage(value: unknown): ProtocolMessage {
  if (
    !isRecord(value) ||
    value.v !== protocolVersion ||
    typeof value.tipo !== "string" ||
    !protocolTypes.has(value.tipo) ||
    !isRecord(value.cuerpo)
  ) {
    throw new Error("mensaje inválido para el protocolo v0");
  }
  return value as ProtocolMessage;
}
