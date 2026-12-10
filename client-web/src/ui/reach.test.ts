import { describe, expect, it, vi } from "vitest";
import type { QueryResponse } from "../net/types";
import { reachQuery, reachablePositions, requestReach } from "./reach";
import type { ProtocolClient } from "../net/client";

describe("previsualización de alcance recibida del servidor", () => {
  it("construye una consulta alcance_unidad sin calcular casillas", () => {
    expect(reachQuery("q-23", 7)).toEqual({
      v: 0,
      tipo: "consulta",
      cuerpo: { idConsulta: "q-23", consulta: "alcance_unidad", idUnidad: 7 },
    });
    const send = vi.fn(() => true);
    expect(requestReach({ send } as unknown as ProtocolClient, "q-23", 7)).toBe(true);
    expect(send).toHaveBeenCalledWith(JSON.stringify(reachQuery("q-23", 7)));
  });

  it("mapea las casillas de la respuesta en coordenadas del servidor", () => {
    const response: QueryResponse = {
      idConsulta: "q-23",
      casillas: [{ x: 2, y: 1, coste: 3 }, { x: 3, y: 1, coste: 1 }],
    };

    expect(reachablePositions(response)).toEqual([{ x: 2, y: 1 }, { x: 3, y: 1 }]);
    expect(reachablePositions({ idConsulta: "q-24", objetivos: [8] })).toEqual([]);
  });
});
