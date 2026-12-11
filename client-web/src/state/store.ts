import type { GameEvent, GameState, ServerMessage } from "../net/types";

export interface StoreSnapshot {
  readonly state: GameState | null;
  readonly sequence: number;
}

export type StoreListener = (snapshot: StoreSnapshot) => void;

export class GameStore {
  private current: StoreSnapshot = { state: null, sequence: 0 };
  private readonly listeners = new Set<StoreListener>();

  getSnapshot(): StoreSnapshot {
    return this.current;
  }

  subscribe(listener: StoreListener): () => void {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  }

  apply(message: ServerMessage): void {
    switch (message.tipo) {
      case "estado_completo":
        this.current = {
          state: message.cuerpo.estado,
          sequence: message.cuerpo.seqEstado,
        };
        this.notify();
        return;
      case "eventos":
        this.applyEvents(message.cuerpo.eventos, message.cuerpo.seqEstado);
        return;
      case "cambio_turno":
        if (this.current.state) {
          this.current = {
            ...this.current,
            state: {
              ...this.current.state,
              jugadorActivo: message.cuerpo.jugadorActivo,
              limiteTurnoUTC: message.cuerpo.limiteUtc,
            },
          };
          this.notify();
        }
        return;
      case "fin_partida":
        if (this.current.state) {
          this.current = {
            ...this.current,
            state: {
              ...this.current.state,
              fase: "fin",
              ganador: message.cuerpo.ganador,
            },
          };
          this.notify();
        }
        return;
      default:
        return;
    }
  }

  private applyEvents(events: GameEvent[], sequence: number): void {
    if (sequence <= this.current.sequence || !this.current.state) return;
    let nextState = this.current.state;
    let nextUnits = nextState.unidades;

    for (const event of events) {
      if (event.evento === "UNIDAD_MOVIDA" && event.idUnidad !== undefined && event.destino && nextUnits) {
        const key = String(event.idUnidad);
        const unit = nextUnits[key];
        if (unit) {
          nextUnits = { ...nextUnits, [key]: { ...unit, posicion: event.destino } };
        }
      }
      if (event.evento === "DAÑO" && event.idObjetivo !== undefined && event.daño !== undefined && nextUnits) {
        const key = String(event.idObjetivo);
        const unit = nextUnits[key];
        if (unit) nextUnits = { ...nextUnits, [key]: { ...unit, vida: Math.max(0, unit.vida - event.daño) } };
        if (event.accionConsumida && event.idAtacante !== undefined) {
          const attackerKey = String(event.idAtacante);
          const attacker = nextUnits[attackerKey];
          if (attacker && attacker.accionesRestantes > 0) {
            nextUnits = { ...nextUnits, [attackerKey]: { ...attacker, accionesRestantes: attacker.accionesRestantes - 1 } };
          }
        }
      }
      if (event.evento === "UNIDAD_MUERTA" && nextUnits) {
        const deadID = event.idUnidad;
        if (deadID !== undefined) {
          const deadKey = String(deadID);
          const dead = nextUnits[deadKey];
          if (dead) {
            nextUnits = { ...nextUnits };
            delete nextUnits[deadKey];
            nextState = {
              ...nextState,
              mapa: nextState.mapa?.map((row) => row.map((tile) =>
                tile.ocupante?.tipo === "unidad" && tile.ocupante.id === deadID
                  ? { ...tile, ocupante: undefined }
                  : tile,
              )),
            };
          }
        }
      }
      if (event.evento === "CAMBIO_TURNO" && event.jugadorActivo !== undefined) {
        nextState = { ...nextState, jugadorActivo: event.jugadorActivo };
      }
      if (event.evento === "FIN_PARTIDA" && event.ganador !== undefined) {
        nextState = { ...nextState, fase: "fin", ganador: event.ganador };
      }
    }

    if (nextUnits !== this.current.state.unidades) {
      nextState = { ...nextState, unidades: nextUnits };
    }
    this.current = { state: nextState, sequence };
    this.notify();
  }

  private notify(): void {
    for (const listener of this.listeners) listener(this.current);
  }
}
