import { afterEach, describe, expect, it, vi } from "vitest";
import { ProtocolClient } from "./client";

class FakeServerSocket {
	readyState: number = 0;
  private readonly listeners = new Map<string, Set<EventListener>>();

  addEventListener(type: string, listener: EventListener): void {
    const listeners = this.listeners.get(type) ?? new Set<EventListener>();
    listeners.add(listener);
    this.listeners.set(type, listeners);
  }

  send(_message: string): void {}

  close(): void {
		this.readyState = 3;
    this.dispatch("close");
  }

  disconnectFromServer(): void {
		this.readyState = 3;
    this.dispatch("close");
  }

  private dispatch(type: string): void {
    const event = new Event(type);
    for (const listener of this.listeners.get(type) ?? []) listener(event);
  }
}

describe("cliente de protocolo", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("reconecta automáticamente cuando el servidor cierra el socket", async () => {
    vi.useFakeTimers();
    const sockets: FakeServerSocket[] = [];
    const client = new ProtocolClient("ws://localhost/partida", {
      reconnectDelayMs: 250,
      socketFactory: () => {
        const socket = new FakeServerSocket();
        sockets.push(socket);
        return socket as unknown as WebSocket;
      },
    });

    client.connect();
    expect(sockets).toHaveLength(1);
    sockets[0].disconnectFromServer();
    await vi.advanceTimersByTimeAsync(250);

    expect(sockets).toHaveLength(2);
    client.close();
  });
});
