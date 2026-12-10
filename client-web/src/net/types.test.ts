import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { parseProtocolMessage, type ProtocolMessage } from "./types";

describe("tipos del protocolo v0", () => {
  it("parsea todos los ejemplos JSON del contrato", () => {
    const markdown = readFileSync(new URL("../../../docs/protocolo.md", import.meta.url), "utf8");
    const examples = [...markdown.matchAll(/```json\s*([\s\S]*?)```/g)].map((match) =>
      JSON.parse(match[1]),
    );
    const messages: ProtocolMessage[] = examples.map(parseProtocolMessage);

    expect(messages.length).toBeGreaterThan(0);
    expect(messages.map((message) => message.tipo)).toContain("comando");
    expect(messages.map((message) => message.tipo)).toContain("estado_completo");
    expect(messages.map((message) => message.tipo)).toContain("resincronizar");
  });

  it("rechaza una versión incompatible y sobres incompletos", () => {
    expect(() => parseProtocolMessage({ v: 1, tipo: "ping", cuerpo: {} })).toThrow();
    expect(() => parseProtocolMessage({ v: 0, tipo: "ping" })).toThrow();
  });
});
