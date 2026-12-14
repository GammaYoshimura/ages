import {
  casillaEnPunto,
  centroCasilla,
  HistorialTerreno,
  pintarCasilla,
  redimensionarCuadricula,
  rellenarRegion,
} from "/ui/isometria.mjs";
import { crearColocacion, eliminarColocacion, moverColocacion, validarColocaciones } from "/ui/colocaciones.mjs";

const list = document.querySelector("#map-list");
const form = document.querySelector("#map-form");
const emptyState = document.querySelector("#empty-state");
const notice = document.querySelector("#notice");
const fields = {
  id: document.querySelector("#map-id"),
  name: document.querySelector("#map-name"),
  type: document.querySelector("#map-type"),
  description: document.querySelector("#map-description"),
};
const canvas = document.querySelector("#map-canvas");
const terrainSelect = document.querySelector("#terrain-select");
const placementKind = document.querySelector("#placement-kind");
const placementItem = document.querySelector("#placement-item");
const history = new HistorialTerreno();
const tileWidth = 64;
const tileHeight = 32;
let current = null;
let exists = false;
let dirty = false;
let noticeTimer;
let terrainIDs = [];
let catalogs = { unidad: { completo: false, items: [] }, edificio: { completo: false, items: [] }, recurso: { completo: false, items: [] } };
let paintTool = "paint";
let isPainting = false;
let placementMode = "";
let selectedPlacement = null;
let placementMessage = "";

function showNotice(message, isError = false) {
  clearTimeout(noticeTimer);
  notice.textContent = message;
  notice.className = isError ? "error" : "success";
  noticeTimer = setTimeout(() => { notice.textContent = ""; notice.className = ""; }, 5000);
}

async function api(url, options = {}) {
  const response = await fetch(url, { ...options, headers: { "Content-Type": "application/json", ...options.headers } });
  if (!response.ok) {
    const detail = (await response.text()).trim();
    throw new Error(detail || `Error HTTP ${response.status}`);
  }
  return response.status === 204 ? null : response.json();
}

async function refreshList() {
  try {
    const ids = await api("/api/mapas");
    list.replaceChildren();
    if (!ids.length) {
      const item = document.createElement("li");
      item.className = "list-empty";
      item.textContent = "Aún no hay mapas guardados.";
      list.append(item);
      return;
    }
    for (const id of ids) {
      const item = document.createElement("li");
      const button = document.createElement("button");
      button.className = "map-link";
      button.textContent = id;
      button.addEventListener("click", () => openMap(id));
      item.append(button);
      list.append(item);
    }
  } catch (error) {
    showNotice(`No se pudo cargar la biblioteca: ${error.message}`, true);
  }
}

async function loadTerrainCatalog() {
  const status = document.querySelector("#catalog-status");
  const pending = document.querySelector("#catalog-pending");
  try {
    const catalog = await api("/api/terrenos");
    terrainIDs = Array.isArray(catalog.ids) ? catalog.ids.filter((id) => typeof id === "string" && id.trim()) : [];
    const complete = catalog.completo === true && terrainIDs.length > 0;
    status.textContent = complete ? `${terrainIDs.length} terrenos disponibles` : "Catálogo pendiente";
    pending.hidden = complete;
    pending.textContent = complete
      ? ""
      : "El catálogo /data/terrenos.json está incompleto o vacío. No hay terrenos para pintar; rellena el catálogo del proyecto para habilitar esta herramienta.";
  } catch {
    terrainIDs = [];
    status.textContent = "Catálogo pendiente";
    pending.hidden = false;
    pending.textContent = "No se encontró /data/terrenos.json junto a la biblioteca. Añade el catálogo del proyecto para habilitar la pintura; no se ofrecen terrenos ficticios.";
  }
  renderTerrainOptions();
}

async function loadPlacementCatalogs() {
  const names = { unidad: "unidades", edificio: "edificios", recurso: "recursos" };
  await Promise.all(Object.entries(names).map(async ([kind, name]) => {
    try {
      const catalog = await api(`/api/catalogos/${name}`);
      catalogs[kind] = {
        completo: catalog.completo === true,
        items: Array.isArray(catalog.items) ? catalog.items.filter((item) => typeof item.id === "string" && item.id.trim()) : [],
      };
    } catch {
      catalogs[kind] = { completo: false, items: [] };
    }
  }));
  const pending = Object.entries(names).filter(([kind]) => !catalogs[kind].completo || catalogs[kind].items.length === 0).map(([, name]) => name);
  document.querySelector("#placement-catalog-status").textContent = pending.length
    ? `Catálogos pendientes: ${pending.join(", ")}`
    : "Catálogos disponibles";
  renderPlacementControls();
  if (current) render();
}

function renderPlacementControls() {
  const kind = placementKind.value;
  const catalog = catalogs[kind];
  const oldValue = placementItem.value;
  placementItem.replaceChildren();
  const empty = document.createElement("option");
  empty.value = "";
  empty.textContent = catalog.items.length ? "Selecciona un ID…" : `Catálogo ${kind} pendiente`;
  placementItem.append(empty);
  for (const item of catalog.items) {
    const option = document.createElement("option");
    option.value = item.id;
    option.textContent = item.id;
    placementItem.append(option);
  }
  placementItem.value = catalog.items.some((item) => item.id === oldValue) ? oldValue : "";
  document.querySelector("#placement-player-wrap").hidden = kind === "recurso";
  document.querySelector("#placement-quantity-wrap").hidden = kind !== "recurso";
  const quantity = Number(document.querySelector("#placement-quantity").value);
  const player = Number(document.querySelector("#placement-player").value);
  const validInput = kind === "recurso" ? Number.isInteger(quantity) && quantity > 0 : Number.isInteger(player) && player > 0;
  document.querySelector("#place-mode").disabled = !catalog.items.length || !placementItem.value || !validInput || !current;
  document.querySelector("#place-mode").textContent = placementMode === "add" ? "Haz clic en el mapa…" : "Colocar en mapa";
  const selected = getSelectedPlacement();
  document.querySelector("#move-placement").disabled = !selected || placementMode === "add";
  document.querySelector("#move-placement").textContent = placementMode === "move" ? "Haz clic en destino…" : "Mover seleccionado";
  document.querySelector("#delete-placement").disabled = !selected || Boolean(placementMode);
  document.querySelector("#placement-status").textContent = placementMessage;
}

function renderTerrainOptions() {
  const selected = terrainSelect.value;
  terrainSelect.replaceChildren();
  const blank = document.createElement("option");
  blank.value = "";
  blank.textContent = "Vacío · borrar";
  terrainSelect.append(blank);
  for (const id of terrainIDs) {
    const option = document.createElement("option");
    option.value = id;
    option.textContent = id;
    terrainSelect.append(option);
  }
  terrainSelect.value = terrainIDs.includes(selected) ? selected : "";
  terrainSelect.disabled = terrainIDs.length === 0;
}

function updateDocumentFromFields() {
  current.metadatos.id = fields.id.value.trim();
  current.metadatos.nombre = fields.name.value.trim();
  current.metadatos.tipo = fields.type.value;
  if (fields.description.value.trim()) current.metadatos.descripcion = fields.description.value.trim();
  else delete current.metadatos.descripcion;
  dirty = true;
  render();
}

function render() {
  emptyState.hidden = !!current;
  form.hidden = !current;
  if (!current) return;
  fields.id.value = current.metadatos.id;
  fields.id.disabled = exists;
  fields.name.value = current.metadatos.nombre;
  fields.type.value = current.metadatos.tipo;
  fields.description.value = current.metadatos.descripcion || "";
  document.querySelector("#editor-title").textContent = current.metadatos.nombre || "Mapa nuevo";
  document.querySelector("#save-state").textContent = !exists ? "Borrador nuevo" : dirty ? "Cambios sin guardar" : "Guardado";
  document.querySelector("#save-state").className = exists && !dirty ? "save-state is-saved" : "save-state";
  const rows = current.terrenos.length;
  const columns = rows ? current.terrenos[0].length : 0;
  document.querySelector("#grid-summary").textContent = `${columns} columnas × ${rows} filas en vista isométrica. Arrastra para pintar; usa Rellenar región para aplicar el terreno contiguo.`;
  document.querySelector("#json-preview").textContent = JSON.stringify(current, null, 2);
  document.querySelector("#duplicate").disabled = !exists || dirty;
  document.querySelector("#rename").disabled = !exists || dirty;
  document.querySelector("#export-map").disabled = !exists || dirty;
  document.querySelector("#undo-terrain").disabled = history.pasado.length === 0;
  document.querySelector("#redo-terrain").disabled = history.futuro.length === 0;
  drawMap();
  renderPlacementList();
  renderPlacementControls();
  const errors = mapValidationErrors();
  const status = document.querySelector("#placement-status");
  if (errors.length) {
    status.textContent = [...new Set(errors.map((error) => error.mensaje))].join(" ");
    status.classList.add("invalid");
  } else {
    status.textContent = placementMessage;
    status.classList.remove("invalid");
  }
}

function colorForTerrain(id) {
  let hash = 0;
  for (const character of id) hash = (hash * 31 + character.codePointAt(0)) >>> 0;
  return `hsl(${hash % 360} 32% 42%)`;
}

function drawMap() {
  const context = canvas.getContext("2d");
  if (!context || !current) return;
  const rows = current.terrenos.length;
  const columns = rows ? Math.max(...current.terrenos.map((row) => row.length)) : 0;
  const margin = 30;
  canvas.width = Math.max(220, (columns + rows) * tileWidth / 2 + margin * 2);
  canvas.height = Math.max(160, (columns + rows) * tileHeight / 2 + margin * 2);
  context.clearRect(0, 0, canvas.width, canvas.height);
  context.lineWidth = 1;
  const originX = margin + rows * tileWidth / 2;
  const originY = margin + tileHeight / 2;
  for (let y = 0; y < rows; y++) {
    for (let x = 0; x < current.terrenos[y].length; x++) {
      const center = centroCasilla(x, y, originX, originY, tileWidth, tileHeight);
      const terrain = current.terrenos[y][x];
      context.beginPath();
      context.moveTo(center.x, center.y - tileHeight / 2);
      context.lineTo(center.x + tileWidth / 2, center.y);
      context.lineTo(center.x, center.y + tileHeight / 2);
      context.lineTo(center.x - tileWidth / 2, center.y);
      context.closePath();
      context.fillStyle = terrain === null ? "#d9dfd0" : colorForTerrain(terrain);
      context.fill();
      context.strokeStyle = "#687965";
      context.stroke();
      if (terrain !== null) {
        context.fillStyle = "#fff";
        context.font = "10px system-ui, sans-serif";
        context.textAlign = "center";
        context.textBaseline = "middle";
        context.fillText(terrain, center.x, center.y, tileWidth - 8);
      }
    }
  }
  for (const [index, placement] of (current.colocacionesIniciales ?? []).entries()) {
    const { x, y } = placement.posicion;
    if (!current.terrenos[y] || x < 0 || x >= current.terrenos[y].length) continue;
    const center = centroCasilla(x, y, originX, originY, tileWidth, tileHeight);
    context.beginPath();
    context.arc(center.x, center.y, 13, 0, Math.PI * 2);
    context.fillStyle = placement.tipo === "unidad" ? "#315d82" : "#8a6930";
    context.fill();
    context.strokeStyle = selectedPlacement?.kind === "inicial" && selectedPlacement.index === index ? "#e39b2c" : "#fff";
    context.lineWidth = 2;
    context.stroke();
    context.fillStyle = "#fff";
    context.font = "bold 10px system-ui, sans-serif";
    context.textAlign = "center";
    context.textBaseline = "middle";
    context.fillText(placement.tipo === "unidad" ? "U" : "E", center.x, center.y - 1);
    context.font = "8px system-ui, sans-serif";
    context.fillText(String(placement.jugador), center.x, center.y + 8);
  }
  for (let y = 0; y < (current.recursos ?? []).length; y++) {
    for (let x = 0; x < (current.recursos[y] ?? []).length; x++) {
      const resource = current.recursos[y][x];
      if (!resource) continue;
      const center = centroCasilla(x, y, originX, originY, tileWidth, tileHeight);
      context.fillStyle = "#725d2f";
      context.fillRect(center.x - 15, center.y + 8, 30, 13);
      context.fillStyle = "#fff4d6";
      context.font = "8px system-ui, sans-serif";
      context.textAlign = "center";
      context.textBaseline = "middle";
      context.fillText(`${resource.tipo} ${resource.cantidad}`, center.x, center.y + 14, 29);
      if (selectedPlacement?.kind === "recurso" && selectedPlacement.x === x && selectedPlacement.y === y) {
        context.strokeStyle = "#e39b2c";
        context.lineWidth = 2;
        context.strokeRect(center.x - 16, center.y + 7, 32, 15);
      }
    }
  }
}

function updateMapAtPointer(event) {
  if (!current) return;
  const cell = pointerCell(event);
  if (!cell) return;
  const { x, y } = cell;
  const rows = current.terrenos.length;
  const columns = rows ? Math.max(...current.terrenos.map((row) => row.length)) : 0;
  if (x >= columns || y >= rows || x >= current.terrenos[y].length) return;
  const selected = terrainSelect.value || null;
  if (paintTool === "fill") {
    if (current.terrenos[y][x] === selected) return;
    history.registrar(current);
    rellenarRegion(current.terrenos, x, y, selected);
  } else {
    if (current.terrenos[y][x] === selected) return;
    history.registrar(current);
    pintarCasilla(current.terrenos, x, y, selected);
  }
  dirty = true;
  render();
}

function pointerCell(event) {
  if (!current) return null;
  const rect = canvas.getBoundingClientRect();
  const px = (event.clientX - rect.left) * canvas.width / rect.width;
  const py = (event.clientY - rect.top) * canvas.height / rect.height;
  const rows = current.terrenos.length;
  const columns = rows ? Math.max(...current.terrenos.map((row) => row.length)) : 0;
  const originX = 30 + rows * tileWidth / 2;
  const originY = 30 + tileHeight / 2;
  const cell = casillaEnPunto(px, py, originX, originY, tileWidth, tileHeight);
  return cell && cell.x < columns && cell.y < rows && cell.x < current.terrenos[cell.y].length ? cell : null;
}

function getSelectedPlacement() {
  if (!current || !selectedPlacement) return null;
  if (selectedPlacement.kind === "inicial") return current.colocacionesIniciales?.[selectedPlacement.index] ?? null;
  return current.recursos?.[selectedPlacement.y]?.[selectedPlacement.x] ?? null;
}

function renderPlacementList() {
  const container = document.querySelector("#placement-list");
  container.replaceChildren();
  if (!current) return;
  for (const [index, placement] of (current.colocacionesIniciales ?? []).entries()) {
    const item = document.createElement("li");
    const button = document.createElement("button");
    button.type = "button";
    button.setAttribute("aria-current", String(selectedPlacement?.kind === "inicial" && selectedPlacement.index === index));
    button.textContent = `Jugador ${placement.jugador} · ${placement.tipo} ${placement.idCatalogo} · (${placement.posicion.x}, ${placement.posicion.y})`;
    button.addEventListener("click", () => {
      selectedPlacement = { kind: "inicial", index };
      render();
    });
    item.append(button);
    container.append(item);
  }
  for (let y = 0; y < (current.recursos ?? []).length; y++) {
    for (let x = 0; x < (current.recursos[y] ?? []).length; x++) {
      const resource = current.recursos[y][x];
      if (!resource) continue;
      const item = document.createElement("li");
      const button = document.createElement("button");
      button.type = "button";
      button.setAttribute("aria-current", String(selectedPlacement?.kind === "recurso" && selectedPlacement.x === x && selectedPlacement.y === y));
      button.textContent = `Recurso ${resource.tipo} × ${resource.cantidad} · (${x}, ${y})`;
      button.addEventListener("click", () => {
        selectedPlacement = { kind: "recurso", x, y };
        render();
      });
      item.append(button);
      container.append(item);
    }
  }
}

function mapValidationErrors() {
  if (!current) return [];
  const height = current.terrenos.length;
  const width = height ? Math.max(...current.terrenos.map((row) => row.length)) : 0;
  const errors = validarColocaciones(current.colocacionesIniciales ?? [], width, height, catalogs.edificio.items);
  for (const [index, placement] of (current.colocacionesIniciales ?? []).entries()) {
    const catalog = catalogs[placement.tipo === "unidad" ? "unidad" : "edificio"];
    if (catalog.completo && !catalog.items.some((item) => item.id === placement.idCatalogo)) {
      errors.push({ indice: index, mensaje: `El ID ${placement.idCatalogo} ya no está en el catálogo.` });
    }
  }
  for (let y = 0; y < (current.recursos ?? []).length; y++) {
    for (let x = 0; x < (current.recursos[y] ?? []).length; x++) {
      const resource = current.recursos[y][x];
      if (resource && catalogs.recurso.completo && !catalogs.recurso.items.some((item) => item.id === resource.tipo)) {
        errors.push({ mensaje: `El recurso ${resource.tipo} en (${x}, ${y}) ya no está en el catálogo.` });
      }
    }
  }
  return errors;
}

function setPlacementMessage(message = "") {
  placementMessage = message;
  renderPlacementControls();
  const errors = mapValidationErrors();
  const status = document.querySelector("#placement-status");
  if (errors.length) {
    status.textContent = [...new Set(errors.map((error) => error.mensaje))].join(" ");
    status.classList.add("invalid");
  } else {
    status.classList.remove("invalid");
  }
}

function handlePlacementAtCell(cell) {
  const { x, y } = cell;
  const kind = placementKind.value;
  if (placementMode === "move") {
    if (selectedPlacement?.kind === "inicial") {
      current.colocacionesIniciales = moverColocacion(current.colocacionesIniciales ?? [], selectedPlacement.index, x, y);
    } else if (selectedPlacement?.kind === "recurso") {
      const target = current.recursos[y]?.[x];
      if (target && (selectedPlacement.x !== x || selectedPlacement.y !== y)) {
        setPlacementMessage("La casilla destino ya tiene un recurso; elígela o elimínala antes de mover.");
        return;
      }
      const resource = current.recursos[selectedPlacement.y][selectedPlacement.x];
      current.recursos[selectedPlacement.y][selectedPlacement.x] = null;
      current.recursos[y][x] = resource;
      selectedPlacement = { kind: "recurso", x, y };
    }
    placementMode = "";
    dirty = true;
    placementMessage = "Colocación movida.";
  } else if (placementMode === "add" && kind === "recurso") {
    if (current.recursos[y]?.[x]) {
      setPlacementMessage("La casilla ya contiene un recurso. Selecciónalo y elimínalo antes de reemplazarlo.");
      return;
    }
    current.recursos[y][x] = { tipo: placementItem.value, cantidad: Number(document.querySelector("#placement-quantity").value) };
    selectedPlacement = { kind: "recurso", x, y };
    placementMode = "";
    dirty = true;
    placementMessage = "Recurso colocado.";
  } else if (placementMode === "add") {
    const player = Number(document.querySelector("#placement-player").value);
    current.colocacionesIniciales ??= [];
    const placement = crearColocacion(kind, placementItem.value, player, x, y);
    if (!placement) {
      setPlacementMessage("Elige un ID de catálogo y un número de jugador válido.");
      return;
    }
    current.colocacionesIniciales.push(placement);
    selectedPlacement = { kind: "inicial", index: current.colocacionesIniciales.length - 1 };
    placementMode = "";
    dirty = true;
    placementMessage = "Colocación añadida.";
  }
  render();
  setPlacementMessage(placementMessage);
}

function deleteSelectedPlacement() {
  if (!getSelectedPlacement()) return;
  if (selectedPlacement.kind === "inicial") {
    current.colocacionesIniciales = eliminarColocacion(current.colocacionesIniciales, selectedPlacement.index);
  } else {
    current.recursos[selectedPlacement.y][selectedPlacement.x] = null;
  }
  selectedPlacement = null;
  dirty = true;
  render();
  setPlacementMessage("Elemento eliminado.");
}

async function openMap(id) {
  if (current && (!exists || dirty) && !confirm("Hay cambios sin guardar. ¿Descartar el borrador y abrir otro mapa?")) return;
  try {
    const document = await api(`/api/mapas/${encodeURIComponent(id)}`);
    current = document;
    current.recursos ??= redimensionarCuadricula([], Math.max(0, ...current.terrenos.map((row) => row.length)), current.terrenos.length);
    exists = true;
    dirty = false;
    selectedPlacement = null;
    placementMode = "";
    history.limpiar();
    setSizeInputs();
    render();
  } catch (error) {
    showNotice(`No se pudo abrir ${id}: ${error.message}`, true);
  }
}

function setSizeInputs() {
  const rows = current?.terrenos.length ?? 0;
  document.querySelector("#map-width").value = rows ? String(Math.max(...current.terrenos.map((row) => row.length))) : "";
  document.querySelector("#map-height").value = rows ? String(rows) : "";
}

document.querySelector("#new-map").addEventListener("click", () => {
  if (current && (!exists || dirty) && !confirm("Hay cambios sin guardar. ¿Descartar el borrador y crear otro mapa?")) return;
  const id = `mapa-${new Date().toISOString().slice(0, 10)}`;
  current = {
    version: 1,
    metadatos: { id, tipo: "partida", nombre: "Mapa nuevo" },
    terrenos: [],
    recursos: [],
  };
  exists = false;
  dirty = false;
  selectedPlacement = null;
  placementMode = "";
  history.limpiar();
  setSizeInputs();
  render();
  showNotice("Borrador creado. Define las dimensiones y guarda para añadirlo a la biblioteca.");
});

for (const input of Object.values(fields)) input.addEventListener("input", updateDocumentFromFields);
document.querySelector("#refresh").addEventListener("click", refreshList);
document.querySelector("#resize-grid").addEventListener("click", () => {
  if (!current) return;
  const width = Number(document.querySelector("#map-width").value);
  const height = Number(document.querySelector("#map-height").value);
  if (!Number.isInteger(width) || !Number.isInteger(height) || width < 1 || height < 1 || width > 256 || height > 256) {
    showNotice("El ancho y el alto deben ser enteros entre 1 y 256.", true);
    return;
  }
  const currentHeight = current.terrenos.length;
  const currentWidth = currentHeight ? Math.max(...current.terrenos.map((row) => row.length)) : 0;
  if (width === currentWidth && height === currentHeight) return;
  const outOfBounds = (current.colocacionesIniciales ?? []).some(({ posicion }) => posicion.x >= width || posicion.y >= height);
  if (outOfBounds) {
    showNotice("El nuevo tamaño dejaría colocaciones iniciales fuera del mapa.", true);
    return;
  }
  const placementErrors = validarColocaciones(current.colocacionesIniciales ?? [], width, height, catalogs.edificio.items);
  if (placementErrors.length) {
    showNotice("El nuevo tamaño dejaría colocaciones o huellas fuera del mapa.", true);
    return;
  }
  const hasCroppedResources = (current.recursos ?? []).some((row, y) => row.some((resource, x) => resource && (x >= width || y >= height)));
  if (hasCroppedResources) {
    showNotice("Mueve o elimina los recursos que quedarían fuera antes de reducir el mapa.", true);
    return;
  }
  history.registrar(current);
  current.terrenos = redimensionarCuadricula(current.terrenos, width, height);
  current.recursos = redimensionarCuadricula(current.recursos ?? [], width, height);
  dirty = true;
  render();
});

document.querySelector("#placement-kind").addEventListener("change", () => {
  placementMode = "";
  renderPlacementControls();
});
placementItem.addEventListener("change", renderPlacementControls);
document.querySelector("#placement-player").addEventListener("input", renderPlacementControls);
document.querySelector("#placement-quantity").addEventListener("input", renderPlacementControls);
document.querySelector("#place-mode").addEventListener("click", () => {
  if (!current || document.querySelector("#place-mode").disabled) return;
  placementMode = placementMode === "add" ? "" : "add";
  setPlacementMessage(placementMode ? "Haz clic en una casilla para colocar el elemento." : "");
});
document.querySelector("#move-placement").addEventListener("click", () => {
  if (!getSelectedPlacement()) return;
  placementMode = placementMode === "move" ? "" : "move";
  setPlacementMessage(placementMode ? "Haz clic en una casilla destino para mover el elemento." : "");
});
document.querySelector("#delete-placement").addEventListener("click", deleteSelectedPlacement);
document.querySelector("#export-map").addEventListener("click", async () => {
  if (!current || !exists || dirty) return;
  try {
    const response = await fetch(`/api/mapas/${encodeURIComponent(current.metadatos.id)}/exportar`);
    if (!response.ok) throw new Error((await response.text()).trim() || `Error HTTP ${response.status}`);
    const url = URL.createObjectURL(await response.blob());
    const link = document.createElement("a");
    link.href = url;
    link.download = `${current.metadatos.id}.json`;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    showNotice("JSON validado exportado.");
  } catch (error) {
    showNotice(`No se pudo exportar: ${error.message}`, true);
  }
});

document.querySelector("#paint-tool").addEventListener("click", (event) => {
  paintTool = "paint";
  event.currentTarget.setAttribute("aria-pressed", "true");
  document.querySelector("#fill-tool").setAttribute("aria-pressed", "false");
});
document.querySelector("#fill-tool").addEventListener("click", (event) => {
  paintTool = "fill";
  event.currentTarget.setAttribute("aria-pressed", "true");
  document.querySelector("#paint-tool").setAttribute("aria-pressed", "false");
});
canvas.addEventListener("pointerdown", (event) => {
  if (!current || !current.terrenos.length) return;
  if (placementMode) {
    const cell = pointerCell(event);
    if (cell) handlePlacementAtCell(cell);
    return;
  }
  if (paintTool === "paint") {
    isPainting = true;
    canvas.setPointerCapture(event.pointerId);
  }
  updateMapAtPointer(event);
});
canvas.addEventListener("pointermove", (event) => {
  if (isPainting) updateMapAtPointer(event);
});
canvas.addEventListener("pointerup", () => { isPainting = false; });
canvas.addEventListener("pointercancel", () => { isPainting = false; });

document.querySelector("#undo-terrain").addEventListener("click", () => {
  if (current && history.deshacer(current)) {
    dirty = true;
    setSizeInputs();
    render();
  }
});
document.querySelector("#redo-terrain").addEventListener("click", () => {
  if (current && history.rehacer(current)) {
    dirty = true;
    setSizeInputs();
    render();
  }
});

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!current) return;
  updateDocumentFromFields();
  if (!current.terrenos.length || !current.terrenos[0]?.length) {
    showNotice("Define el tamaño de la cuadrícula antes de guardar.", true);
    return;
  }
  const errors = mapValidationErrors();
  if (errors.length) {
    setPlacementMessage([...new Set(errors.map((error) => error.mensaje))].join(" "));
    showNotice("Corrige las colocaciones señaladas antes de guardar.", true);
    return;
  }
  const currentWidth = Math.max(...current.terrenos.map((row) => row.length));
  if (Number(document.querySelector("#map-width").value) !== currentWidth || Number(document.querySelector("#map-height").value) !== current.terrenos.length) {
    showNotice("Pulsa «Aplicar tamaño» antes de guardar el nuevo tamaño.", true);
    return;
  }
  const isNew = !exists;
  try {
    await api(isNew ? "/api/mapas" : `/api/mapas/${encodeURIComponent(current.metadatos.id)}`, {
      method: isNew ? "POST" : "PUT",
      body: JSON.stringify(current),
    });
    exists = true;
    dirty = false;
    placementMode = "";
    render();
    await refreshList();
    showNotice("Mapa guardado en la biblioteca del proyecto.");
  } catch (error) {
    render();
    showNotice(`No se guardó; el borrador sigue abierto. ${error.message}`, true);
  }
});

document.querySelector("#duplicate").addEventListener("click", async () => {
  if (!current || !exists || dirty) return;
  const id = prompt("ID para la copia (minúsculas, números y guiones):", `${current.metadatos.id}-copia`);
  if (!id) return;
  const copy = structuredClone(current);
  copy.metadatos.id = id.trim();
  copy.metadatos.nombre = `${current.metadatos.nombre} (copia)`;
  try {
    await api("/api/mapas", { method: "POST", body: JSON.stringify(copy) });
    current = copy;
    exists = true;
    dirty = false;
    selectedPlacement = null;
    placementMode = "";
    history.limpiar();
    render();
    await refreshList();
    showNotice("Copia creada y abierta.");
  } catch (error) {
    showNotice(`No se creó la copia; el mapa actual sigue abierto. ${error.message}`, true);
  }
});

document.querySelector("#rename").addEventListener("click", async () => {
  if (!current || !exists || dirty) return;
  const id = prompt("Nuevo ID del archivo:", current.metadatos.id);
  if (!id) return;
  const name = prompt("Nuevo nombre visible:", current.metadatos.nombre);
  if (!name) return;
  const oldID = current.metadatos.id;
  try {
    await api(`/api/mapas/${encodeURIComponent(oldID)}/renombrar`, {
      method: "POST", body: JSON.stringify({ id: id.trim(), nombre: name.trim() }),
    });
    current.metadatos.id = id.trim();
    current.metadatos.nombre = name.trim();
    render();
    await refreshList();
    showNotice("Mapa renombrado.");
  } catch (error) {
    showNotice(`No se renombró; el mapa sigue abierto sin cambios. ${error.message}`, true);
  }
});

terrainSelect.addEventListener("change", () => render());
loadTerrainCatalog();
refreshList();
