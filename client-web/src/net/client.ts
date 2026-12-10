export type ConnectionStatus = "connecting" | "connected" | "disconnected" | "closed";
export type WebSocketFactory = () => WebSocket;

export interface ClientOptions {
  reconnectDelayMs: number;
  socketFactory?: WebSocketFactory;
}

export class ProtocolClient {
  private socket: WebSocket | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private active = false;
  private status: ConnectionStatus = "closed";
  private readonly messageListeners = new Set<(data: unknown) => void>();
  private readonly statusListeners = new Set<(status: ConnectionStatus) => void>();
  private readonly socketFactory: WebSocketFactory;

  constructor(
    private readonly url: string,
    private readonly options: ClientOptions,
  ) {
    if (!Number.isFinite(options.reconnectDelayMs) || options.reconnectDelayMs < 1) {
      throw new Error("reconnectDelayMs debe ser positivo");
    }
    this.socketFactory = options.socketFactory ?? (() => new WebSocket(this.url));
  }

  connect(): void {
    if (this.active) return;
    this.active = true;
    this.openSocket();
  }

  close(): void {
    this.active = false;
    if (this.reconnectTimer !== null) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    const socket = this.socket;
    this.socket = null;
    socket?.close();
    this.setStatus("closed");
  }

  send(message: string): boolean {
    if (this.socket?.readyState !== WebSocket.OPEN) return false;
    this.socket.send(message);
    return true;
  }

  subscribeMessages(listener: (data: unknown) => void): () => void {
    this.messageListeners.add(listener);
    return () => this.messageListeners.delete(listener);
  }

  subscribeStatus(listener: (status: ConnectionStatus) => void): () => void {
    this.statusListeners.add(listener);
    listener(this.status);
    return () => this.statusListeners.delete(listener);
  }

  private openSocket(): void {
    if (!this.active) return;
    this.setStatus("connecting");
    const socket = this.socketFactory();
    this.socket = socket;
    socket.addEventListener("open", () => {
      if (this.socket !== socket || !this.active) return;
      this.setStatus("connected");
    });
    socket.addEventListener("message", (event: MessageEvent) => {
      if (this.socket !== socket || !this.active) return;
      for (const listener of this.messageListeners) listener(event.data);
    });
    socket.addEventListener("close", () => {
      if (this.socket !== socket) return;
      this.socket = null;
      if (!this.active) return;
      this.setStatus("disconnected");
      this.reconnectTimer = setTimeout(() => {
        this.reconnectTimer = null;
        this.openSocket();
      }, this.options.reconnectDelayMs);
    });
  }

  private setStatus(status: ConnectionStatus): void {
    this.status = status;
    for (const listener of this.statusListeners) listener(status);
  }
}
