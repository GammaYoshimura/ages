import { appContent } from "./app";
import { ProtocolClient } from "./net/client";
import { parseProtocolMessage, type GameState, type ServerMessage } from "./net/types";
import { GameStore } from "./state/store";
import { centeredLayout, drawGrid } from "./render/grid";
import { drawEntities } from "./render/entities";
import { drawReachableCells, reachablePositions, requestReach } from "./ui/reach";
import { pickCell, pointerToCanvasPoint, unitAt, drawSelectedCell } from "./ui/select";
import { sendMoveCommand } from "./ui/move";
import {
  drawAttackTargets,
  parseDamageEstimate,
  requestAttackTargets,
  requestDamageEstimate,
  sendAttackCommand,
  targetIDs,
} from "./ui/attack";
import type { DamageEstimate } from "./ui/attack";
import { createEndTurnButton, sendEndTurnCommand } from "./ui/endturn";
import { createDemoMatch, inviteURL, joinMessage, type CreatedMatch } from "./ui/lobby";
import "./style.css";

const root = document.querySelector<HTMLElement>("#app");
if (root) mount(root);

function mount(root: HTMLElement): void {
  const content = appContent();
  const header = document.createElement("header");
  const title = document.createElement("h1");
  title.textContent = content.title;
  const badge = document.createElement("span");
  badge.className = "badge";
  badge.textContent = "Prototipo jugable · datos ficticios";
  header.append(title, badge);

  const notice = document.createElement("p");
  notice.className = "notice";
  notice.textContent = "Escenario de prueba sintético. Los datos del juego original siguen pendientes.";
  const status = document.createElement("p");
  status.className = "status";
  status.setAttribute("role", "status");
  const controls = document.createElement("section");
  controls.className = "controls";
  const board = document.createElement("section");
  board.className = "board hidden";
  const canvas = document.createElement("canvas");
  canvas.className = "game-board";
  canvas.setAttribute("aria-label", "Mapa isométrico de la partida");
  board.append(canvas);
  const hoverHint = document.createElement("p");
  hoverHint.className = "attack-hint";
  hoverHint.setAttribute("aria-live", "polite");
  board.append(hoverHint);
  root.replaceChildren(header, notice, controls, status, board);

  const params = new URLSearchParams(location.search);
  const matchID = params.get("partidaId");
  const token = params.get("token");
  const playerID = Number(params.get("jugador") ?? "1");
  if (matchID && token && (playerID === 1 || playerID === 2)) {
    beginMatch({ partidaId: matchID, tokenJugador: token, tokenInvitacion: "", jugador: playerID }, false);
    return;
  }

  const create = document.createElement("button");
  create.className = "primary";
  create.textContent = "Crear partida de prueba";
  create.addEventListener("click", async () => {
    create.disabled = true;
    status.textContent = "Creando partida…";
    try {
      const match = await createDemoMatch();
      const url = new URL(location.href);
      url.search = "";
      url.searchParams.set("partidaId", match.partidaId);
      url.searchParams.set("token", match.tokenJugador);
      url.searchParams.set("jugador", String(match.jugador));
      history.replaceState(null, "", url);
      beginMatch(match, true);
    } catch (error) {
      status.textContent = error instanceof Error ? error.message : "No se pudo crear la partida.";
      create.disabled = false;
    }
  });
  controls.append(create);
  status.textContent = "Crea una partida y abre el enlace de invitación en otra pestaña.";

  function beginMatch(match: CreatedMatch, host: boolean): void {
    controls.replaceChildren();
    const identity = document.createElement("strong");
    identity.textContent = `Partida ${match.partidaId} · Jugador ${match.jugador}`;
    controls.append(identity);
    if (host && match.tokenInvitacion) {
      const invite = document.createElement("a");
      invite.className = "invite";
      invite.href = inviteURL(location, match);
      invite.target = "_blank";
      invite.rel = "noreferrer";
      invite.textContent = "Abrir invitación para el jugador 2 ↗";
      controls.append(invite);
    }

    const store = new GameStore();
    const protocol = location.protocol === "https:" ? "wss:" : "ws:";
    const client = new ProtocolClient(`${protocol}//${location.host}/ws`, { reconnectDelayMs: 1200 });
    let commandSequence = 0;
    let querySequence = 0;
    let pendingQuery = "";
    const combatQueries = new Map<string, { kind: "targets"; unitID: number } | { kind: "estimate"; targetID: number }>();
    let selectedUnit: number | null = null;
    let reachable: Array<{ x: number; y: number }> = [];
    let attackMode = false;
    let attackTargets: number[] = [];
    const damageEstimates = new Map<number, DamageEstimate>();
    const context = canvas.getContext("2d");
    const endTurn = createEndTurnButton(document, () => {
      commandSequence++;
      sendEndTurnCommand(client, commandID(match.jugador, commandSequence), commandSequence);
    });
    const attackButton = document.createElement("button");
    attackButton.textContent = "Atacar";
    attackButton.disabled = true;
    attackButton.addEventListener("click", () => {
      const state = store.getSnapshot().state;
      if (!state || selectedUnit === null || state.jugadorActivo !== match.jugador) return;
      attackMode = !attackMode;
      attackButton.textContent = attackMode ? "Cancelar ataque" : "Atacar";
      reachable = [];
      attackTargets = [];
      damageEstimates.clear();
      hoverHint.textContent = attackMode ? "Consultando objetivos atacables…" : "";
      draw(state);
      if (attackMode) {
        const queryID = `q-${++querySequence}`;
        combatQueries.set(queryID, { kind: "targets", unitID: selectedUnit });
        requestAttackTargets(client, queryID, selectedUnit);
      }
    });
    endTurn.disabled = true;
    controls.append(attackButton, endTurn);

    const draw = (state: GameState | null): void => {
      if (!context || !state?.mapa || !state.mapa.length) return;
      canvas.width = Math.max(640, canvas.clientWidth);
      canvas.height = Math.max(360, Math.floor(canvas.clientWidth * 0.62));
      const map = state.mapa;
      const width = Math.max(0, ...map.map((row) => row.length));
      const layout = centeredLayout(width, map.length, canvas.width, canvas.height, 112, 56);
      drawGrid(context, map, canvas.width, canvas.height, 112, 56);
      drawReachableCells(context, reachable, layout);
      if (attackMode) {
        const positions = attackTargets.flatMap((id) => {
          const unit = state.unidades?.[String(id)];
          return unit ? [unit.posicion] : [];
        });
        drawAttackTargets(context, positions, layout);
      }
      drawEntities(context, state.unidades, state.edificios, layout);
      const selected = Object.values(state.unidades ?? {}).find((unit) => unit.id === selectedUnit);
      if (selected) drawSelectedCell(context, selected.posicion, layout);
    };

    store.subscribe(({ state }) => {
      const ready = (state?.jugadores?.length ?? 0) >= 2;
      const hasMap = (state?.mapa?.length ?? 0) > 0;
      board.classList.toggle("hidden", !hasMap);
      endTurn.disabled = !ready || state?.jugadorActivo !== match.jugador;
      const selectedForAttack = selectedUnit === null ? undefined : state?.unidades?.[String(selectedUnit)];
      attackButton.disabled = !ready || state?.jugadorActivo !== match.jugador || !selectedForAttack || selectedForAttack.accionesRestantes <= 0;
      if (!state) {
        status.textContent = "Conectando con el servidor…";
      } else if (!ready) {
        status.textContent = "Mapa de prueba. Esperando a que el segundo jugador abra la invitación…";
      } else {
        status.textContent = state.jugadorActivo === match.jugador
          ? "Tu turno. Selecciona tu unidad y pulsa una casilla azul para moverla."
          : "Partida conectada. Esperando el turno del rival.";
      }
      draw(state);
    });

    client.subscribeMessages((data) => {
      try {
        const message = parseProtocolMessage(typeof data === "string" ? JSON.parse(data) : data) as ServerMessage;
        store.apply(message);
        if (message.tipo === "eventos") {
          const damageEvents = message.cuerpo.eventos.filter((event) => event.evento === "DAÑO");
          const deaths = message.cuerpo.eventos.filter((event) => event.evento === "UNIDAD_MUERTA");
          if (damageEvents.length) {
            const applied = damageEvents.map((event) => event.daño ?? 0).join(" y ");
            status.textContent = deaths.length ? `Ataque aplicado: daño ${applied}. Unidad derrotada.` : `Ataque aplicado: daño ${applied}.`;
            hoverHint.textContent = status.textContent;
          }
        }
        if (message.tipo === "respuesta_consulta" && message.cuerpo.idConsulta === pendingQuery) {
          reachable = reachablePositions(message.cuerpo);
          draw(store.getSnapshot().state);
        }
        if (message.tipo === "respuesta_consulta") {
          const pending = combatQueries.get(message.cuerpo.idConsulta);
          if (pending) {
            combatQueries.delete(message.cuerpo.idConsulta);
            if (pending.kind === "targets") {
              attackTargets = targetIDs(message.cuerpo);
              for (const targetID of attackTargets) {
                const queryID = `q-${++querySequence}`;
                combatQueries.set(queryID, { kind: "estimate", targetID });
                requestDamageEstimate(client, queryID, pending.unitID, targetID);
              }
              hoverHint.textContent = attackTargets.length ? "Enemigos en rojo: apunta para ver el daño estimado y pulsa para atacar." : "No hay enemigos en alcance.";
            } else {
              const estimate = parseDamageEstimate(message.cuerpo);
              if (estimate) damageEstimates.set(pending.targetID, estimate);
            }
            draw(store.getSnapshot().state);
          }
        }
        if (message.tipo === "error_comando") status.textContent = message.cuerpo.motivo;
        if (message.tipo === "error_consulta") status.textContent = message.cuerpo.motivo;
      } catch {
        status.textContent = "El servidor envió un mensaje no válido.";
      }
    });
    client.subscribeStatus((connection) => {
      if (connection === "connected") {
        client.send(JSON.stringify(joinMessage(match.partidaId, match.tokenJugador)));
      } else if (connection === "disconnected") {
        status.textContent = "Conexión perdida. Intentando reconectar…";
      }
    });
    client.connect();

    const sync = window.setInterval(async () => {
      try {
        const response = await fetch(`/api/partidas/${encodeURIComponent(match.partidaId)}/estado`, {
          headers: { Authorization: `Bearer ${match.tokenJugador}` },
        });
        if (!response.ok) return;
        const body = await response.json() as { listo?: boolean };
        if (body.listo === false) return;
        store.apply(parseProtocolMessage(body) as ServerMessage);
        if ((store.getSnapshot().state?.jugadores?.length ?? 0) >= 2) window.clearInterval(sync);
      } catch {
        // El sondeo solo descubre que se unió el segundo jugador.
      }
    }, 1000);

    canvas.addEventListener("click", (event) => {
      const state = store.getSnapshot().state;
      if (!context || !state?.mapa || (state.jugadores?.length ?? 0) < 2 || state.jugadorActivo !== match.jugador) return;
      const rect = canvas.getBoundingClientRect();
      const point = pointerToCanvasPoint(event.clientX, event.clientY, rect, canvas.width, canvas.height);
      const map = state.mapa;
      const width = Math.max(0, ...map.map((row) => row.length));
      const layout = centeredLayout(width, map.length, canvas.width, canvas.height, 112, 56);
      const cell = pickCell(point, map, layout);
      if (!cell) return;
      const unitID = unitAt(cell, map);
      const unit = unitID === null ? undefined : state.unidades?.[String(unitID)];
      if (unit && unit.dueno === match.jugador) {
        selectedUnit = unit.id;
        attackButton.disabled = (state.jugadores?.length ?? 0) < 2 || state.jugadorActivo !== match.jugador || unit.accionesRestantes <= 0;
        attackMode = false;
        attackButton.textContent = "Atacar";
        attackTargets = [];
        damageEstimates.clear();
        hoverHint.textContent = "";
        reachable = [];
        pendingQuery = `q-${++querySequence}`;
        requestReach(client, pendingQuery, unit.id);
        status.textContent = "Consultando alcance de movimiento…";
        draw(state);
        return;
      }
      if (attackMode && selectedUnit !== null && unitID !== null && attackTargets.includes(unitID)) {
        commandSequence++;
        sendAttackCommand(client, commandID(match.jugador, commandSequence), commandSequence, selectedUnit, unitID);
        attackMode = false;
        attackButton.textContent = "Atacar";
        attackTargets = [];
        reachable = [];
        hoverHint.textContent = "Ataque enviado; esperando confirmación del servidor…";
        status.textContent = "Ataque enviado; esperando confirmación del servidor…";
        draw(state);
        return;
      }
      if (attackMode) return;
      if (selectedUnit !== null && reachable.some((position) => position.x === cell.x && position.y === cell.y)) {
        commandSequence++;
        sendMoveCommand(client, commandID(match.jugador, commandSequence), commandSequence, selectedUnit, cell);
        reachable = [];
        status.textContent = "Movimiento enviado; esperando confirmación del servidor…";
        draw(state);
      }
    });

    canvas.addEventListener("pointermove", (event) => {
      const state = store.getSnapshot().state;
      if (!attackMode || !state?.mapa || !context) return;
      const rect = canvas.getBoundingClientRect();
      const point = pointerToCanvasPoint(event.clientX, event.clientY, rect, canvas.width, canvas.height);
      const map = state.mapa;
      const width = Math.max(0, ...map.map((row) => row.length));
      const layout = centeredLayout(width, map.length, canvas.width, canvas.height, 112, 56);
      const cell = pickCell(point, map, layout);
      const targetID = unitAt(cell, map);
      const estimate = targetID === null || !attackTargets.includes(targetID) ? undefined : damageEstimates.get(targetID);
      const label = estimate
        ? `Daño estimado: ${estimate.minimum}–${estimate.maximum}`
        : targetID !== null && attackTargets.includes(targetID) ? "Calculando daño estimado…" : "";
      hoverHint.textContent = label;
      canvas.title = label;
    });
    canvas.addEventListener("pointerleave", () => {
      hoverHint.textContent = attackMode ? "Enemigos en rojo: apunta para ver el daño estimado y pulsa para atacar." : "";
      canvas.title = "";
    });
  }
}

function commandID(playerID: number, sequence: number): string {
  return `web-${playerID}-${sequence}-${crypto.randomUUID()}`;
}
