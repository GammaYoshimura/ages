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
let current = null;
let exists = false;
let dirty = false;
let noticeTimer;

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
  document.querySelector("#grid-summary").textContent = `${columns} columnas × ${rows} filas. Las casillas están vacías y listas para pintar en el siguiente paso del editor.`;
  document.querySelector("#json-preview").textContent = JSON.stringify(current, null, 2);
  document.querySelector("#new-size").hidden = exists;
  document.querySelector("#duplicate").disabled = !exists || dirty;
  document.querySelector("#rename").disabled = !exists || dirty;
}

async function openMap(id) {
  if (current && (!exists || dirty) && !confirm("Hay cambios sin guardar. ¿Descartar el borrador y abrir otro mapa?")) return;
  try {
    const document = await api(`/api/mapas/${encodeURIComponent(id)}`);
    current = document;
    exists = true;
    dirty = false;
    render();
  } catch (error) {
    showNotice(`No se pudo abrir ${id}: ${error.message}`, true);
  }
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
  render();
  showNotice("Borrador creado. Define sus datos y guárdalo para añadirlo a la biblioteca.");
});

for (const input of Object.values(fields)) input.addEventListener("input", updateDocumentFromFields);
document.querySelector("#refresh").addEventListener("click", refreshList);

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!current) return;
  updateDocumentFromFields();
  const width = Number(document.querySelector("#map-width").value);
  const height = Number(document.querySelector("#map-height").value);
  if (!exists) {
    current.terrenos = Array.from({ length: height }, () => Array(width).fill(null));
    current.recursos = Array.from({ length: height }, () => Array(width).fill(null));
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

refreshList();
