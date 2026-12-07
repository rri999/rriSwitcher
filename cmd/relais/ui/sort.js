// Tri par glisser-déposer (clic long) : les autres éléments s'écartent pour faire place.
let sortDragged = false, sortPress = null;
document.addEventListener("click",event=>{
  if (sortDragged) { sortDragged = false; event.preventDefault(); event.stopPropagation(); }
},true);
export function moveItem(list,from,to) { list.splice(to,0,...list.splice(from,1)); }
export function beginSort(event,node,{container,items,delay = 380,onDrop},env) {
  sortDragged = false;
  if (event.button !== 0 || sortPress || env.busy()) return;
  const press = sortPress = {id:event.pointerId,startX:event.clientX,startY:event.clientY,drag:null,timer:0};
  press.timer = setTimeout(()=>{
    const list = items(), index = list.indexOf(node);
    if (index < 0) { sortPress = null; return; }
    const tops = list.map(item=>item.offsetTop), heights = list.map(item=>item.offsetHeight);
    const gap = list.length > 1 ? Math.max(0,tops[1] - tops[0] - heights[0]) : 0;
    press.drag = {list,index,target:index,tops,heights,gap};
    sortDragged = true;
    container.classList.add("sorting"); node.classList.add("dragging");
    try { node.setPointerCapture(press.id); } catch { /* le suivi se fait sur la fenêtre */ }
  },delay);
  const move = e=>{
    if (e.pointerId !== press.id) return;
    if (!press.drag) {
      if (Math.hypot(e.clientX-press.startX,e.clientY-press.startY) > 8) end(false);
      return;
    }
    // Les hauteurs peuvent différer d'une ligne à l'autre : tout se calcule sur la géométrie réelle.
    const drag = press.drag, {tops,heights,gap,index} = drag, last = tops.length - 1;
    const low = tops[0]-tops[index], high = tops[last]+heights[last]-tops[index]-heights[index];
    const clamped = Math.max(low,Math.min(high,e.clientY - press.startY));
    node.style.transform = `translateY(${clamped}px)`;
    const center = tops[index] + heights[index]/2 + clamped;
    const target = clamped === high ? last : clamped === low ? 0 : tops.reduce((count,top,i)=>count + (i !== index && top + heights[i]/2 < center ? 1 : 0),0);
    if (target === drag.target) return;
    drag.target = target;
    const shiftBy = heights[index] + gap;
    drag.list.forEach((item,i)=>{
      if (i === index) return;
      const shift = index < target && i > index && i <= target ? -shiftBy
        : target < index && i >= target && i < index ? shiftBy : 0;
      item.style.transform = shift ? `translateY(${shift}px)` : "";
    });
  };
  const up = e=>{ if (e.pointerId === press.id) end(e.type !== "pointercancel"); };
  const key = e=>{ if (e.key === "Escape" && press.drag) end(false); };
  function end(commit) {
    clearTimeout(press.timer);
    removeEventListener("pointermove",move); removeEventListener("pointerup",up);
    removeEventListener("pointercancel",up); removeEventListener("keydown",key);
    const drag = press.drag;
    if (!drag) { sortPress = null; return; }
    const target = commit ? drag.target : drag.index;
    node.style.transition = "transform .2s cubic-bezier(.2,.8,.2,1)";
    let travel = 0;
    for (let i = drag.index + 1; i <= target; i++) travel += drag.heights[i] + drag.gap;
    for (let i = target; i < drag.index; i++) travel -= drag.heights[i] + drag.gap;
    node.style.transform = `translateY(${travel}px)`;
    if (!commit) drag.list.forEach(item=>{ if (item !== node) item.style.transform = ""; });
    setTimeout(()=>{
      for (const item of drag.list) { item.style.transform = ""; item.style.transition = ""; item.classList.remove("dragging"); }
      container.classList.remove("sorting");
      sortPress = null;
      if (target !== drag.index) onDrop(drag.index,target);
    },env.reduceMotion() || matchMedia("(prefers-reduced-motion: reduce)").matches ? 0 : 200);
  }
  addEventListener("pointermove",move); addEventListener("pointerup",up);
  addEventListener("pointercancel",up); addEventListener("keydown",key);
}
