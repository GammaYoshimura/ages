import {
  casillaEnPunto,
  centroCasilla,
  HistorialTerreno,
  pintarCasilla,
  redimensionarCuadricula,
  rellenarRegion,
} from "/ui/isometria.mjs";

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
const history = new HistorialTerreno();
const tileWidth = 64;
const tileHeight = 32;
let current = null;
let exists = false;
let dirty = false;
let noticeTimer;
let terrainIDs = [];
let paintTool = "paint";
let isPainting = false;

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
  document.querySelector("#undo-terrain").disabled = history.pasado.length === 0;
  document.querySelector("#redo-terrain").disabled = history.futuro.length === 0;
  drawMap();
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
}

function updateMapAtPointer(event) {
  if (!current) return;
  const rect = canvas.getBoundingClientRect();
  const px = (event.clientX - rect.left) * canvas.width / rect.width;
  const py = (event.clientY - rect.top) * canvas.height / rect.height;
  const rows = current.terrenos.length;
  const columns = rows ? Math.max(...current.terrenos.map((row) => row.length)) : 0;
  const originX = 30 + rows * tileWidth / 2;
  const originY = 30 + tileHeight / 2;
  const cell = casillaEnPunto(px, py, originX, originY, tileWidth, tileHeight);
  if (!cell || cell.x >= columns || cell.y >= rows || cell.x >= current.terrenos[cell.y].length) return;
  const selected = terrainSelect.value || null;
  if (paintTool === "fill") {
    if (current.terrenos[cell.y][cell.x] === selected) return;
    history.registrar(current);
    rellenarRegion(current.terrenos, cell.x, cell.y, selected);
  } else {
    if (current.terrenos[cell.y][cell.x] === selected) return;
    history.registrar(current);
    pintarCasilla(current.terrenos, cell.x, cell.y, selected);
  }
  dirty = true;
  render();
}

async function openMap(id) {
  if (current && (!exists || dirty) && !confirm("Hay cambios sin guardar. ¿Descartar el borrador y abrir otro mapa?")) return;
  try {
    const document = await api(`/api/mapas/${encodeURIComponent(id)}`);
    current = document;
    exists = true;
    dirty = false;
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
  history.registrar(current);
  current.terrenos = redimensionarCuadricula(current.terrenos, width, height);
  current.recursos = redimensionarCuadricula(current.recursos ?? [], width, height);
  dirty = true;
  render();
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
