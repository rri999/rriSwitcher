// Raccourcis DOM partagés par les modules de l'interface.
export const $ = id => document.getElementById(id);
export function el(tag,cls,text) {
  const node = document.createElement(tag);
  if (cls) node.className = cls;
  if (text !== undefined) node.textContent = text;
  return node;
}
export function button(text,cls,handler,label = text) {
  const node = el("button",cls,text);
  node.type = "button"; node.ariaLabel = label; node.onclick = handler;
  return node;
}
