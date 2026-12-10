import { describe, expect, it } from "vitest";
import { appContent } from "./app";

describe("cliente web", () => {
  it("expone el contenido inicial de la aplicación", () => {
    expect(appContent()).toEqual({
      title: "Edades",
      status: "Cliente web preparado",
    });
  });
});
