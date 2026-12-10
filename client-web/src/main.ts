import { appContent } from "./app";

const root = document.querySelector<HTMLElement>("#app");
if (root) {
  const content = appContent();
  const title = document.createElement("h1");
  title.textContent = content.title;
  const status = document.createElement("p");
  status.textContent = content.status;
  root.append(title, status);
}
