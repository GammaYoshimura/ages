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

  it("aplica daño y elimina una unidad derrotada y libera su casilla", () => {
    const state: GameState = {
      ...initialState,
      mapa: [[
        { terreno: { tipo: "t", costeMovimiento: 1, transitable: true, bonusDefensa: 0 }, ocupante: { tipo: "unidad", id: 8 } },
      ]],
      unidades: {
        ...initialState.unidades,
        "8": { ...initialState.unidades!["7"], id: 8, tipo: "rival", dueno: 2, posicion: { x: 0, y: 0 }, vida: 3 },
      },
    };
    const store = new GameStore();
    store.apply({ v: 0, tipo: "estado_completo", cuerpo: { partidaId: "p", seqEstado: 1, estado: state } });
    store.apply({
      v: 0,
      tipo: "eventos",
      cuerpo: {
        seqEstado: 2,
        eventos: [
          { evento: "DAÑO", idAtacante: 7, idObjetivo: 8, daño: 3, accionConsumida: true },
          { evento: "UNIDAD_MUERTA", idUnidad: 8 },
        ],
      },
    });
    expect(store.getSnapshot().state?.unidades?.["8"]).toBeUndefined();
    expect(store.getSnapshot().state?.unidades?.["7"].accionesRestantes).toBe(0);
    expect(store.getSnapshot().state?.mapa?.[0][0].ocupante).toBeUndefined();
  });
});
