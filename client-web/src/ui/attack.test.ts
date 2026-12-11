import { describe, expect, it, vi } from "vitest";
import type { ProtocolClient } from "../net/client";
import type { QueryResponse } from "../net/types";
import {
  attackCommand,
  attackTargetsQuery,
  damageEstimateQuery,
  parseDamageEstimate,
  requestAttackTargets,
  requestDamageEstimate,
  sendAttackCommand,
  targetIDs,
} from "./attack";

describe("protocolo de ataque del cliente", () => {
  it("solicita objetivos y estimaciones al servidor", () => {
    expect(attackTargetsQuery("q-1", 7)).toEqual({
      v: 0,
      tipo: "consulta",
      cuerpo: { idConsulta: "q-1", consulta: "objetivos_unidad", idUnidad: 7 },
    });
    expect(targetIDs({ idConsulta: "q-1", objetivos: [8, 9] })).toEqual([8, 9]);
    expect(damageEstimateQuery("q-2", 7, 8).cuerpo).toEqual({
      idConsulta: "q-2",
      consulta: "estimar_daño",
      idUnidad: 7,
      idObjetivo: 8,
    });
    const response: QueryResponse = { idConsulta: "q-2", dañoMinimo: 3, dañoMaximo: 5 };
    expect(parseDamageEstimate(response)).toEqual({ minimum: 3, maximum: 5 });
    expect(parseDamageEstimate({ idConsulta: "q-3", objetivos: [8] })).toBeNull();
  });

  it("envía ATACAR con la unidad propia y el objetivo, sin calcular daño", () => {
    const command = attackCommand("c-4", 4, 7, 8);
    expect(command).toEqual({
      v: 0,
      tipo: "comando",
      cuerpo: { idComando: "c-4", seq: 4, comando: "ATACAR", idUnidad: 7, idObjetivo: 8 },
    });
    const send = vi.fn(() => true);
    const client = { send } as unknown as ProtocolClient;
    expect(requestAttackTargets(client, "q-1", 7)).toBe(true);
    expect(requestDamageEstimate(client, "q-2", 7, 8)).toBe(true);
    expect(sendAttackCommand(client, "c-4", 4, 7, 8)).toBe(true);
    expect(send).toHaveBeenNthCalledWith(3, JSON.stringify(command));
  });
});
