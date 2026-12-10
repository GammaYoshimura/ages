import { describe, expect, it, vi } from "vitest";
import { GameStore } from "./store";
import type { GameState, ServerMessage } from "../net/types";

const initialState: GameState = {
  turno: 1,
  jugadorActivo: 1,
  fase: "turno",
  unidades: {
    "7": {
      id: 7,
      tipo: "unidad-ficticia",
      dueno: 1,
      posicion: { x: 1, y: 1 },
      vida: 10,
      vidaMaxima: 10,
      puntosMovimiento: 3,
      movimientoRestante: 3,
      accionesPorTurno: 1,
      accionesRestantes: 1,
      inventario: {},
    },
  },
};

describe("almacén de estado de vista", () => {
  it("reemplaza el estado completo y aplica eventos recibidos", () => {
    const store = new GameStore();
    const listener = vi.fn();
    store.subscribe(listener);
    store.apply({
      v: 0,
      tipo: "estado_completo",
      cuerpo: { partidaId: "p-prueba", seqEstado: 4, estado: initialState },
    });
    store.apply({
      v: 0,
      tipo: "eventos",
      cuerpo: {
        seqEstado: 5,
        eventos: [
          {
            evento: "UNIDAD_MOVIDA",
            idUnidad: 7,
            origen: { x: 1, y: 1 },
            destino: { x: 2, y: 1 },
            camino: [{ x: 1, y: 1 }, { x: 2, y: 1 }],
          },
        ],
      },
    });

    expect(store.getSnapshot()).toEqual({
      state: { ...initialState, unidades: { "7": { ...initialState.unidades?.["7"], posicion: { x: 2, y: 1 } } } },
      sequence: 5,
    });
    expect(listener).toHaveBeenCalledTimes(2);
  });

  it("ignora eventos ya aplicados y aplica el estado completo más reciente", () => {
    const store = new GameStore();
    store.apply({ v: 0, tipo: "estado_completo", cuerpo: { partidaId: "p", seqEstado: 5, estado: initialState } });
    const duplicate: ServerMessage = {
      v: 0,
      tipo: "eventos",
      cuerpo: {
        seqEstado: 5,
        eventos: [{ evento: "UNIDAD_MOVIDA", idUnidad: 7, origen: { x: 1, y: 1 }, destino: { x: 9, y: 9 } }],
      },
    };
    store.apply(duplicate);
    expect(store.getSnapshot().state?.unidades?.["7"].posicion).toEqual({ x: 1, y: 1 });

    const replacement: GameState = { turno: 2, jugadorActivo: 2, fase: "turno", unidades: {} };
    store.apply({ v: 0, tipo: "estado_completo", cuerpo: { partidaId: "p", seqEstado: 8, estado: replacement } });
    expect(store.getSnapshot()).toEqual({ state: replacement, sequence: 8 });
  });
});
