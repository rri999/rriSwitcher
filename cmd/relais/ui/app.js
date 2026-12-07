import {Call, Window} from "/wails/runtime.js";
import {$, el, button} from "./dom.js";
import {t, setCatalog, dateLabel} from "./i18n.js";
import {lastUsedText as lastUsedAt} from "./time.js";
import {paintBanner} from "./banner.js";
import {moveItem, beginSort as sortBegin} from "./sort.js";
const sortEnv = {busy:()=>busy,reduceMotion:()=>preferences.view.reduceMotion};
const beginSort = (event,node,options) => sortBegin(event,node,options,sortEnv);
const lastUsedText = iso => lastUsedAt(iso,language,t);
const call = (method,...args) => Call.ByName("TcNo-Acc-Switcher/internal/relaisui.Service." + method,...args);
const epic = "Epic Games";
const classicEpic="Epic Games (Legacy)";
const initial = ["Steam",epic,"Riot Games"];
const catalog = {"Steam":"steam-mark.png","Epic Games":"epic-mark.png","Riot Games":"riot-mark.png","Battle.net":"BattleNet.svg","EA app":"EA Desktop.svg","Ubisoft Connect":"Ubisoft.svg","GOG Galaxy":"GOG Galaxy.svg"};
const fallbackPortraitCount = 3;
function stored(key,fallback) {
  try { return JSON.parse(localStorage.getItem(key)) ?? fallback; } catch { return fallback; }
}
const launchers=[...initial,classicEpic];
const railKey=key=>key===classicEpic ? epic : key;
const launcherLabel=key=>key===classicEpic ? t("Epic Games · Classique") : key===epic ? t("Epic Games · Aperçu") : key;
const platforms = [...initial];
const avatarIds = new Map();
let selected = epic, accounts = [], locked = false, busy = false, mode = "", repairTarget, toastTimer;
function visibleAccounts(rows,platform){
  if(railKey(platform)!==epic) return rows.filter(a=>a.platform===platform);
  const merged=new Map();
  for(const a of rows){
    if(railKey(a.platform)!==epic)continue;
    const id=a.id.toLowerCase();
    if(!merged.has(id) || a.platform===platform)merged.set(id,a);
  }
  return [...merged.values()];
}
const here=()=>visibleAccounts(accounts,selected);
const isActiveHere=a=>a.platform===selected && a.active && !a.broken;
const launcherErrors=new Map();
let loaded = false, language = "en", sortMode = "alpha";
const releaseId = "3.7.4";
let preferencesReady = false, writes = Promise.resolve();
const preferences = {theme:"dark",language:"en",size:"normal",view:{expanded:false,platforms:[],readNotes:"",avatars:{},sort:"alpha"}};
function persistPreferences(onFailure) {
  if (!preferencesReady) return;
  const snapshot = structuredClone(preferences);
  writes = writes.then(()=>call("SavePreferences",snapshot)).catch(error=>{
    onFailure?.();
    if ($("dialog").open) prefError(error); else notice(error?.message || String(error),true);
  });
  return writes;
}
let detected = null, dismissed = "", savingDetected = "", checking = false, accountGeneration = 0;
function detectionBanner() {
  $("detected").hidden = !detected || locked || selected!==epic || !!$("search").value.trim() ||
    detected.id === dismissed || accounts.some(a=>a.platform===epic && a.id.toLowerCase() === detected.id.toLowerCase());
  $("detected-name").textContent = detected?.name || "";
}
async function detect() {
  if (selected!==epic || checking || !loaded || busy || locked || document.hidden || document.querySelector("dialog[open]")) return;
  checking = true;
  const generation = accountGeneration;
  try {
    const current = await call("ConnectedAccount");
    if (busy || locked || generation !== accountGeneration) return;
    if (current?.id !== detected?.id) {
      dismissed = "";
      await list();
      if (busy || locked) return;
    }
    detected = current || null;
  } catch { detected = null; }
  finally { checking = false; detectionBanner(); }
}
// La détection ne tourne que fenêtre visible : réduite dans la zone de notification, aucune lecture disque.
let detectTimer = 0;
function syncDetectTimer() {
  clearInterval(detectTimer); detectTimer = 0;
  if (document.hidden) return;
  detectTimer = setInterval(detect,8000); detect();
}
// Capture the static labels once. Account names and typed values are never translated.
const staticText = [];
const walker = document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);
while (walker.nextNode()) {
  const node = walker.currentNode, source = node.textContent.trim();
  if (source && !node.parentElement.closest("script,svg,.glyph")) staticText.push([node,source]);
}
const staticAttributes = [...document.querySelectorAll("[aria-label],[title],[placeholder]")].flatMap(node=>
  ["aria-label","title","placeholder"].filter(attr=>node.hasAttribute(attr)).map(attr=>[node,attr,node.getAttribute(attr)]));
async function setLanguage(next) {
  const catalog = await call("Messages",next);
  language = next; setCatalog(next,catalog);
  document.documentElement.lang = next; document.title = t("rriSwitcher · Mes comptes");
  preferences.language = next; persistPreferences(); $("ui-lang").value = next;
  for (const [node,source] of staticText) node.textContent = t(source);
  for (const [node,attr,source] of staticAttributes) node.setAttribute(attr,t(source));
  renderNav(); expand(preferences.view.expanded); render();
  if ($("dialog").open && mode === "prefs") openDialog("prefs");
}
function notice(message = "",error = false,duration = 4200) {
  clearTimeout(toastTimer);
  $("status").setAttribute("role",error ? "alert" : "status"); $("status").setAttribute("aria-live",error ? "assertive" : "polite");
  $("status").textContent = message; $("status").classList.toggle("error",error);
  if (duration && !error) toastTimer = setTimeout(()=>{ $("status").textContent = ""; },duration);
}
async function perform(message,action) {
  if (busy) return;
  busy = true; $("shell").inert = true; $("shell").setAttribute("aria-busy","true");
  notice(); $("progress-label").textContent = t(message);
  const showProgress = setTimeout(()=>{ $("progress").hidden=false; },150);
  try { await action(); } catch (err) { notice(t(err?.message || String(err)),true); }
  finally { clearTimeout(showProgress); busy = false; $("progress").hidden = true; $("shell").inert = false; $("shell").removeAttribute("aria-busy"); }
}
function selectPlatform(name) {
  if(railKey(name)===epic) preferences.view.classicEpic=name===classicEpic;
  preferences.view.lastPlatform = name; persistPreferences(); filterTag = null; selected = name; $("search").value = ""; notice(); renderNav(); render();
  document.querySelector("main").scrollTop = 0;
}
const markUrl = name=>`url("/art/${encodeURIComponent(catalog[name] || "")}")`;
function renderNav() {
  $("platforms").replaceChildren(...platforms.map(name=>{
    const node = button("","rail-button",()=>selectPlatform(name===epic && preferences.view.classicEpic ? classicEpic : name),name);
    node.onpointerdown = event=>beginSort(event,node,{container:$("platforms"),items:()=>[...$("platforms").children],onDrop:(from,to)=>{moveNavItem(from,to); renderNav();}});
    node.onkeydown = event=>{
      if (!event.altKey || !["ArrowUp","ArrowDown"].includes(event.key)) return;
      event.preventDefault();
      const from = platforms.indexOf(name), to = from + (event.key === "ArrowUp" ? -1 : 1);
      if (to < 0 || to >= platforms.length) return;
      moveNavItem(from,to); renderNav(); [...$("platforms").children][to].focus();
    };
    node.classList.toggle("selected",name === railKey(selected));
    if (name === railKey(selected)) node.setAttribute("aria-current","page");
    node.title = name;
    const icon = el("span","platform-icon"); icon.ariaHidden = "true"; icon.style.setProperty("--mark",markUrl(name));
    node.append(icon,el("span","caption",name)); return node;
  }));
}
function moveNavItem(from,to) {
  moveItem(platforms,from,to);
  preferences.view.platforms = platforms.slice(); persistPreferences();
}
function expand(value) {
  $("shell").classList.toggle("expanded",value);
  $("toggle").setAttribute("aria-expanded",String(value));
  $("toggle").ariaLabel = $("toggle").title = t(value ? "Réduire le menu" : "Développer le menu");
  if (preferences.view.expanded !== value) { preferences.view.expanded = value; persistPreferences(); }
}
const nameOf = a => a.name || a.id;
function showAvatar(host,account,custom=account?.appearance?.portrait) {
  const name = account ? nameOf(account) : "";
  host.dataset.tone = String(avatarIds.get(account?.id) ?? 0);
  const initial = [...name.trim()][0]?.toLocaleUpperCase(language) || "–";
  const picture = el("img"); picture.alt = "";
  const sources = [custom,account?.image].filter(Boolean);
  function next() {
    const source = sources.shift();
    if (source) {picture.src=source; host.replaceChildren(picture);}
    else {host.textContent=initial;}
  }
  picture.onerror=()=>{if(host.firstChild===picture) next();};
  next();
}
const hexColor = /^#[0-9a-f]{6}$/i;
let filterTag = null;
const fold = value => String(value || "").normalize("NFD").replace(/\p{M}/gu,"").toLocaleLowerCase(language);
function tagChips(tags = [],platform = selected) {
  const group = el("span","tags");
  for (const tag of tags) {
    const chip = button(tag.name,"tag",()=>{filterTag={...tag,platform}; render(); $("reset-filter").focus();});
    if (hexColor.test(tag.color || "")) chip.style.setProperty("--tag",tag.color);
    group.append(chip);
  }
  return group;
}
function accountIdentity(a,search=false) {
  const label=t("Personnaliser {name}",{name:nameOf(a)});
  const who=button("","identity identity-edit",()=>openAppearance(a),label);
  who.title=label; who.dataset.accountId=a.id; who.dataset.accountPlatform=a.platform;
  const avatar=el("span","avatar"), copy=el("div");
  avatar.ariaHidden="true"; showAvatar(avatar,a);
  copy.append(el("strong","",nameOf(a)));
  if(search || railKey(a.platform)===epic) copy.append(el("small","",launcherLabel(a.platform)));

  if(a.note) { const note = el("small","account-note",a.note); note.title = a.note; copy.append(note); }
  const used = lastUsedText(a.lastUsed);
  if(used) { const small = el("small","last-used",used); small.title = new Date(a.lastUsed).toLocaleString(language); copy.append(small); }
  who.append(avatar,copy);
  if (!a.tags?.length) return who;
  const group=el("div","tagged-account"); group.append(who,tagChips(a.tags,a.platform)); return group;
}
const phases={prepare:"Vérification du compte…",close:"Fermeture du lanceur…",commit:"Changement de session…",launch:"Relance du lanceur…",cancel:"Annulation en cours…"};
async function followSwitch(operation){
  let active=true;
  const phase=$("switch-phase"),cancel=$("switch-cancel");
  phase.hidden=cancel.hidden=false; phase.textContent=t(phases.prepare); cancel.disabled=true;
  async function poll(){
    try {const value=await call("SwitchPhase");
      if(active && value){phase.textContent=t(phases[value]); cancel.disabled=!["prepare","close"].includes(value);}
    }catch{ /* the switch itself reports errors */ }
    if(active) setTimeout(poll,120);
  }
  cancel.onclick=async()=>{cancel.disabled=true;try{if(await call("CancelSwitch")) phase.textContent=t(phases.cancel);}catch(e){notice(e.message,true);}};
  try{const task=operation(); poll(); return await task;}
  finally{active=false; phase.hidden=cancel.hidden=true;cancel.onclick=null;}
}
let switchTarget = null;
function useAccount(a) {
  if (a.broken) { repairTarget = a; openDialog("repair"); return; }
  if (preferences.view.confirmSwitch) { switchTarget = a; openDialog("confirm"); return; }
  doSwitch(a);
}
function doSwitch(a) {
  perform(t("Passer sur « {name} »…",{name:nameOf(a)}),async()=>{
    const warning = await followSwitch(()=>a.platform===epic ? call("Switch",a.id) : call("LauncherAction",a.platform,"switch",a.id,""));
    selectPlatform(a.platform); await list(); notice(warning || t("Session « {name} » restaurée.",{name:nameOf(a)}),!!warning);
    requestAnimationFrame(()=>($("others").querySelector(".row-action") || $("save")).focus());
  });
}
function actionButton(a) {
  if(a.platform!==selected && railKey(selected)===epic && railKey(a.platform)===epic && !a.broken){
    const edition=t(a.platform===classicEpic ? "Classique":"Aperçu");
    const verb=t(a.active?"Voir dans {edition}":"Utiliser dans {edition}",{edition});
    return button(verb,"row-action",()=>a.active ? selectPlatform(a.platform) : useAccount(a));
  }
  const verb = t(a.broken ? "Reconnecter" : "Utiliser");
  return button(verb,"row-action",()=>useAccount(a),verb + " " + nameOf(a));
}
function sortedOthers() {
  const others = here().filter(a=>!isActiveHere(a) && !a.broken);
  const byName = (a,b)=>nameOf(a).localeCompare(nameOf(b),language,{numeric:true});
  if (sortMode === "custom"){
    if(railKey(selected)!==epic)return others;
    const rank=new Map((preferences.view.epicOrder || []).map((id,i)=>[id,i]));
    return others.sort((a,b)=>(rank.get(a.id.toLowerCase()) ?? Infinity)-(rank.get(b.id.toLowerCase()) ?? Infinity));
  }
  if (sortMode === "recent") {
    const time = a=>Date.parse(a.lastUsed || "") || 0;
    return others.sort((a,b)=>time(b)-time(a) || byName(a,b));
  }
  return others.sort(byName);
}
// L'ordre complet est celui du moteur : les comptes réordonnés reprennent les places des autres comptes.
async function commitCustomOrder(others,from,to) {
  if(railKey(selected)===epic){
    const order=others.map(a=>a.id.toLowerCase());moveItem(order,from,to);
    const previous=preferences.view.epicOrder || [];
    const visible=new Set(order);let slot=0;
    const full=previous.map(id=>visible.has(id)?order[slot++]:id);
    preferences.view.epicOrder=full.concat(order.slice(slot));
    persistPreferences(); render();return;
  }
  const ids = others.map(a=>a.id); moveItem(ids,from,to);
  const local=here(); const full = local.map(a=>a.id), slots = [];
  local.forEach((a,i)=>{ if (!a.active && !a.broken) slots.push(i); });
  slots.forEach((slot,i)=>{ full[slot] = ids[i]; });
  const byId = new Map(local.map(a=>[a.id,a]));
  accounts = [...accounts.filter(a=>a.platform!==selected),...full.map(id=>byId.get(id))]; render();
  try { await call("SaveLauncherOrder",selected,full); }
  catch (error) { notice(t(error?.message || String(error)),true); await list(); }
}
function table(host,rows,search = false,sortable = false) {
  if (!rows.length) { host.replaceChildren(el("p","empty",t(search ? "Aucun résultat" : "Aucun autre compte enregistré."))); return; }
  const grid = el("table","account-table"), head = grid.createTHead().insertRow();
  for (const title of ["Compte","Action"]) {const th = el("th","",t(title)); th.scope = "col"; head.append(th);}
  const body = grid.createTBody();
  for (const a of rows) {
    const row = body.insertRow(), first = row.insertCell(); let wrap = null;
    if (sortable) {
      const grip = el("span","grip"); grip.ariaHidden = "true"; wrap = el("div","row-wrap"); wrap.append(grip); first.append(wrap);
      row.onpointerdown = event=>{
        if (event.target.closest(".row-action,.tag")) return;
        beginSort(event,row,{container:grid,items:()=>[...body.rows],delay:event.target.closest(".grip") ? 120 : 380,onDrop:(from,to)=>commitCustomOrder(rows,from,to)});
      };
    }
    (wrap || first).append(accountIdentity(a,search));
    row.insertCell().append(a.active && !a.broken && (search || a.platform===selected) ? el("span","",t("Compte actif")) : actionButton(a));
  }
  grid.classList.toggle("sortable",sortable);
  host.replaceChildren(grid);
}
function render() {
  const terms = fold($("search").value.trim()).split(/\s+/).filter(Boolean);
  const query = terms.length || filterTag;
  $("tag-filter").hidden = !filterTag;
  if(filterTag){$("reset-filter").textContent=filterTag.name+" ×"; $("filter-color").value=filterTag.color;}
  $("epic-version-row").hidden=!!query || railKey(selected)!==epic;
  $("epic-version").value=selected===classicEpic ? "classic" : "preview";
  $("title-text").textContent = query ? t("Résultats de recherche") : railKey(selected);
  $("title-mark").hidden = !!query || !catalog[railKey(selected)]; $("title-mark").style.setProperty("--mark",markUrl(railKey(selected)));
  document.documentElement.dataset.platform = railKey(selected);
  renderUpdate();
  $("account-count").textContent = String(here().filter(a=>!isActiveHere(a) && !a.broken).length);
  detectionBanner();
  const welcome = loaded && !locked && !query && launchers.includes(selected) && !here().length;
  $("welcome").hidden = !welcome;
  $("welcome").querySelector("p").textContent=launcherErrors.get(selected) || (selected==="Steam" ? t("Connectez-vous dans Steam puis revenez ici. Les comptes mémorisés apparaissent automatiquement.") : t("Ajoutez votre premier compte Epic Games pour le retrouver ici.").replace("Epic Games",launcherLabel(selected)));
  $("first-save").hidden=$("save").hidden=selected==="Steam";
  $("locate").textContent=selected===epic || !launchers.includes(selected) ? t("Définir l’emplacement d’Epic Games Launcher…") : t("Définir l’emplacement de {platform}…",{platform:launcherLabel(selected)});
  $("results").hidden = !query; $("platform-view").hidden = !loaded || welcome || !!query || !launchers.includes(selected); $("upcoming").hidden = !!query || launchers.includes(selected);
  if (query) {
    const matches = a=>{const text=fold([nameOf(a),a.name,a.platform,a.note,...(a.tags || []).map(tag=>tag.name)].join(" ")); return terms.every(term=>text.includes(term)) && (!filterTag || a.platform===filterTag.platform && a.tags?.some(tag=>tag.id===filterTag.id));};
    table($("matches"),accounts.filter(matches),true); return;
  }
  if (!launchers.includes(selected)) { $("upcoming-text").textContent = t("La gestion des comptes {platform} sera disponible dans une prochaine version.",{platform:selected}); return; }
  const active = here().find(isActiveHere);
  $("active-name").textContent = active ? nameOf(active) : t(locked ? "Stockage verrouillé" : "Aucun compte actif");
  $("active-name").title = $("active-name").textContent; $("active-name").classList.toggle("inactive",!active);
  paintBanner($("active-card"),active?.appearance,[active?.appearance?.portrait,active?.image]);
  $("edit-active").dataset.accountId=active?.id || ""; $("edit-active").dataset.accountPlatform=selected;
  $("edit-active").hidden=!active;
  $("edit-active").onclick=active ? ()=>openAppearance(active) : null;
  showAvatar($("hero-avatar"),active);
  $("sort-hint").hidden = sortMode !== "custom";
  table($("others"),sortedOthers(),false,sortMode === "custom");
  $("active-tags").replaceChildren(...(active?.tags?.length ? [tagChips(active.tags,active.platform)] : []));
  $("active-note").textContent = active?.note || ""; $("active-note").title = active?.note || ""; $("active-note").hidden = !active?.note;
  const broken = here().filter(a=>a.broken), group = el("div","repair-list");
  $("repairs").hidden = !broken.length;
  for (const a of broken) {const row = el("div","repair-row"); row.append(accountIdentity(a),actionButton(a)); group.append(row);}
  $("broken").replaceChildren(group);
}
$("reset-filter").onclick=()=>{filterTag=null; render(); $("search").focus();};
$("filter-color").onchange=async e=>{
  const tag=filterTag,color=e.target.value;
  try {await call("SetTagColor",tag.platform,tag.id,color); tag.color=color; await list();}
  catch(error){notice(error.message || String(error),true); render();}
};
async function list() {
  const epoch=++accountGeneration;
  const results=await Promise.allSettled(launchers.map(key=>call("ListLauncher",key)));
  const rows=results.flatMap((r,i)=>r.status==="fulfilled" ? (r.value||[]).map(a=>({...a,platform:launchers[i]})) : []);
  if(epoch!==accountGeneration)return;
  launcherErrors.clear(); results.forEach((r,i)=>{if(r.status==="rejected")launcherErrors.set(launchers[i],r.reason?.message||String(r.reason));});
  accounts = (rows || []).map(a=>({...a,platform:a.platform || epic}));
  loaded = true;
  let changed = false;
  for (const a of accounts) if (!avatarIds.has(a.id)) { avatarIds.set(a.id,avatarIds.size % fallbackPortraitCount); changed = true; }
  if (changed) { preferences.view.avatars = Object.fromEntries(avatarIds); persistPreferences(); }
  render();
}
function reload(quiet = false) {
  return perform("Lecture des comptes…",async()=>{
    locked = await call("Locked");
    if (locked) { loaded = true; accounts = []; render(); openDialog("unlock"); notice(); return; }
    await call("RefreshAvatars");
    await list();
    notice(quiet && accounts.length ? "" : t(accounts.length || selected!==epic ? "Comptes actualisés." : "Prêt à enregistrer le compte ouvert dans Epic."));
  });
}
const dialogs = {
  save:["Enregistrer la session en cours","rriSwitcher sauvegarde la session ouverte dans Epic. Le lanceur peut redémarrer.","Nom du compte","Enregistrer"],
  add:["Ajouter un autre compte","rriSwitcher rouvre Epic pour la connexion. Enregistrez d’abord le compte actuel si vous souhaitez le retrouver.","","Continuer dans Epic"],
  unlock:["Déverrouiller mes comptes","Saisis le mot de passe du stockage.","Mot de passe du stockage","Déverrouiller"],
  repair:["Reconnecter le compte","","","Reconnecter"],
  prefs:["Réglages","","","Fermer"],
  restore:["Importer une sauvegarde","Les comptes enregistrés et les réglages de rriSwitcher seront remplacés par ceux de la sauvegarde. Une copie de l’état actuel est faite automatiquement.","Mot de passe (si la sauvegarde est chiffrée)","Choisir le fichier…"],
  confirm:["Changer de compte ?","","","Changer de compte"],
  platforms:["Ajouter une plateforme","Choisissez un lanceur à afficher dans la barre latérale.","","Fermer"],
  notes:["Nouveautés","","","Fermer"],
  about:["À propos de rriSwitcher","","","Fermer"],
  restart:["Mise à jour prête","","","Redémarrer maintenant"]
};
// [version, date, title, lines] — date empty string when unknown
const releases = [
  [releaseId,"7 décembre 2026","Couleurs et icône Windows",["Les pastilles de couleur et l’icône dans la barre des tâches ont été corrigées."]],
  ["3.7.3","7 décembre 2026","Navigation et animations",["Ouverture des réglages en haut de Général et animations discrètes sur les commandes."]],
  ["3.7.2","7 décembre 2026","Mode tray et interrupteurs",["Choisissez le comportement de fermeture dans Général. Les options activables utilisent des interrupteurs."]],
  ["3.7.1","7 décembre 2026","Présentation des comptes Epic",["Liste commune aux deux éditions, sélecteur repositionné et miniatures des thèmes."]],
  ["3.7.0","7 décembre 2026","Deux versions du lanceur Epic",["Sélectionnez Classique ou Aperçu sur la page Epic Games. Chaque version conserve ses propres comptes."]],
  ["3.6.2","7 décembre 2026","Compatibilité Epic Games",["rriSwitcher explique quel lanceur utiliser si la session Epic Preview est introuvable."]],
  ["3.6.1","6 décembre 2026","Enregistrement et fiches",["Aperçu du compte avant enregistrement et actualisation des sessions déjà enregistrées.","Retour à la ligne du compte après modification."]],
  ["3.6.0","6 décembre 2026","Comptes et préférences",["Filtre et couleurs des étiquettes, recherche étendue.","Suivi de la bascule, thème OLED et gestion du cache."]],
  ["3.5.0","5 décembre 2026","Mises à jour et couleurs",["Mise à jour automatique depuis GitHub : rriSwitcher propose la nouvelle version, la télécharge, l’installe et redémarre.","Une couleur propre à chaque plateforme et son logo à côté du titre.","Logos de la barre latérale parfaitement centrés."]],
  ["3.4.1","novembre 2026","Gestion des comptes",["Supprimer un compte depuis sa fiche."]],
  ["3.4.0","novembre 2026","Steam et Riot Games",["Connexion et bascule depuis les onglets Steam et Riot Games."]],
  ["3.3.0","novembre 2026","Personnalisation des comptes",["Portrait au choix et dégradé réglable pour chaque compte."]],
  ["3.2.0","novembre 2026","Interface et démarrage",["Nouvelle interface, en thèmes graphite et ivoire.","Préférences réunies dans le fichier du moteur et démarrage discret dans la zone de notification."]],
  ["3.1.0","novembre 2026","Comptes et préférences",["Bandeau de détection des nouveaux comptes Epic, avec enregistrement sur confirmation.","Préférences regroupées et accès aux sources de la version installée depuis À propos."]],
  ["2026.11.29","29 novembre 2026","Apparence et confort",[
    "Fond opaque et fenêtre ajustée à l’écran au lancement.",
    "Thème sombre, clair ou système synchronisé avec Windows.",
    "Accueil illustré, progression des opérations et portraits Epic disponibles localement.",
    "Réglages en français ou en anglais, trois tailles d’interface et démarrage avec Windows.",
    "Navigation entre comptes avec les flèches, Début et Fin."]],
  ["","","Interface précédente",["Barre latérale repliable, icônes centrées, recherche de comptes et croix de fermeture."]]
];
function showReleases() {
  const unread = preferences.view.readNotes !== releaseId;
  $("releases").replaceChildren(...releases.map(([version,date,title,lines])=>{
    const section = el("section","release");
    const label = version ? (date ? version+" · "+dateLabel(date)+" · " : version+" · ") + t(title) : t(title);
    const heading = el("h3","",label);
    if (unread && version === releaseId) heading.append(el("span","release-badge",t("Nouveau")));
    const ul = el("ul"); ul.append(...lines.map(line=>el("li","",t(line))));
    section.append(heading,ul); return section;
  }));
  // Toujours afficher les notes les plus récentes en haut
  requestAnimationFrame(()=>{
    $("releases").scrollTop = 0;
    if ($("dialog")) $("dialog").scrollTop = 0;
  });
}
function prefError(error) {
  const message = error?.message || String(error || "");
  $("pref-error").hidden = !message; $("pref-error").textContent = t(message);
}
async function readStartup() {
  $("startup").disabled = true;
  try { $("startup").checked = await call("Autostart"); $("startup").disabled = false;
    const warning = await call("StartupWarning"); if (warning) prefError(warning); }
  catch (error) { prefError(error); }
}
let savePreview=null, previewGeneration=0;
function openDialog(next,value = "") {
  ++previewGeneration; savePreview=null; $("save-preview").hidden=next!=="save"; $("accept").disabled=next==="save";
  mode = next;
  const [title,hint,label,action] = dialogs[next];
  $("heading").textContent = t(title); $("hint").textContent = next === "repair" ? t("Connectez-vous à « {name} » dans Epic, puis cliquez sur Reconnecter.",{name:nameOf(repairTarget)}) : t(hint);
  $("hint").hidden = !$("hint").textContent;
  $("label").textContent = t(label); $("label").hidden = $("field").hidden = !label;
  $("field").type = next === "unlock" || next === "restore" ? "password" : "text"; $("field").required = !!label && next !== "restore"; $("field").value = value; $("field").placeholder = "";
  $("prefs").hidden = next !== "prefs"; $("choices").hidden = next !== "platforms";
  $("back").hidden = ["notes","prefs","platforms"].includes(next); $("accept").textContent = t(action);
  $("releases").hidden = next !== "notes";
  prefError("");
  if (next === "notes") showReleases();
  if (next === "confirm") { $("hint").textContent = t("rriSwitcher va fermer puis relancer le lanceur pour passer sur « {name} ». Enregistrez votre progression dans les jeux ouverts avant de continuer.",{name:nameOf(switchTarget)}); $("hint").hidden = false; }
  if (next === "restart") { $("hint").textContent = t("rriSwitcher {version} est prêt. rriSwitcher va se fermer puis redémarrer ; vos comptes et réglages sont conservés.",{version:update?.version || ""}); $("hint").hidden = false; }
  if (next === "prefs") {
    $("tray-mode").checked=!preferences.view.trayDisabled;
    $("update-check").checked = !preferences.view.noUpdateCheck;
    $("confirm-switch").checked = !!preferences.view.confirmSwitch;
    $("auto-lock").value = String(preferences.view.autoLockMinutes || 0);
    $("auto-backup").checked = !!preferences.view.autoBackup;
    $("backup-password").value = "";
    readAutoBackup();
    prefError("");
    readStartup();
    loadHiddenSteam().catch(prefError);
    // Réinitialiser sur l’onglet Général et charger À propos
    switchPrefsTab("general");
    const aboutVersion = $("about-version"), aboutEngine = $("about-engine");
    if (aboutVersion) aboutVersion.textContent = "";
    if (aboutEngine) aboutEngine.textContent = "";
    call("Versions").then(v=>{
      $("contact").hidden = !v.discord; $("discord-name").textContent = v.discord || "";
      if (aboutVersion) aboutVersion.textContent = "rriSwitcher "+v.relais;
      if (aboutEngine) aboutEngine.textContent = t("Moteur TcNo Account Switcher {version}",{version:v.engine});
    }).catch(prefError);
  }
  if (next === "platforms") {
    const choices = Object.keys(catalog).filter(p=>!platforms.includes(p)).map(p=>button(p,"secondary",()=>{
      platforms.push(p); preferences.view.platforms = platforms.slice(); persistPreferences();
      $("dialog").close(); selectPlatform(p); $("platforms").lastElementChild.scrollIntoView({block:"nearest"});
    }));
    $("choices").replaceChildren(...(choices.length ? choices : [el("p","",t("Toutes les plateformes sont affichées."))]));
  }
  if (["add","save","repair"].includes(next)) {
    const key=next==="repair" ? repairTarget.platform : selected;
    if (key!==epic){
      $("hint").textContent=$("hint").textContent.replaceAll("Epic",launcherLabel(key));
      if(next==="add" && key!==classicEpic){
        $("accept").textContent=t("Continuer dans Epic").replace("Epic",key);
        $("hint").textContent=key==="Steam" ? t("Steam va redémarrer pour connecter un autre compte.") : t("Riot Client et les jeux Riot ouverts peuvent être fermés. Enregistrez le compte actuel avant de continuer.");
      }
    }
  }
  if (!$("dialog").open) $("dialog").showModal();
  if(next==="prefs"){
    $("prefs").querySelector('[data-tab="general"]').focus({preventScroll:true});
    $("dialog").scrollTop=0;
  }else{
    (label ? $("field") : $("accept")).focus();
  }
  if(next==="save") readSavePreview(selected,savingDetected,previewGeneration);
}
async function readSavePreview(platform,expected,generation){
  $("save-platform").textContent=launcherLabel(platform);
  $("save-identity").textContent=t("Identification du compte…");
  $("save-detail").textContent="";
  const current=()=>$("dialog").open && generation===previewGeneration;
  try{
    const preview=await call("PreviewSave",platform);
    if(!current())return;
    if(expected && expected.toLowerCase()!==preview.id.toLowerCase())throw Error(t("Le compte connecté a changé. Actualise la liste."));
    savePreview={...preview,platform};
    $("save-identity").textContent=preview.name || preview.savedName || (platform===classicEpic && preview.id ? t("Identifiant du compte")+" · "+preview.id : t("Pseudo indisponible"));
    $("save-detail").textContent=preview.savedName ? t("Déjà enregistré sous « {name} ».",{name:preview.savedName}) : t("Vérifiez le compte ouvert dans le lanceur.");
    if(preview.savedName){
      $("field").hidden=$("label").hidden=true; $("field").required=false;
      $("accept").textContent=t("Actualiser la session de ce compte");
    }else if(preview.name && !$("field").value){$("field").value=preview.name;}
    $("accept").disabled=false;
    if(preview.savedName)$("accept").focus();
  }catch(error){if(current()){$("save-identity").textContent=t("Identification impossible");$("save-detail").textContent=t(error.message || String(error));}}
}
$("dialog").querySelector("form").onsubmit = event=>{
  event.preventDefault(); const preview=savePreview; if(mode==="save" && !preview)return;
  const kind = mode, value = $("field").value || (kind === "save" ? $("field").placeholder : ""); $("dialog").close();
  if (["notes","prefs","platforms"].includes(kind)) return;
  if (kind === "confirm") { const target = switchTarget; switchTarget = null; if (target) doSwitch(target); return; }
  if (kind === "restart") {
    perform("Installation de la mise à jour…",async()=>{ await call("ApplyUpdate"); await new Promise(()=>{}); });
    return;
  }
  if (kind === "restore") {
    perform("Restauration en cours…",async()=>{
      const count = await call("ImportBackup",value);
      if (!count) return;
      try { sessionStorage.setItem("relais-notice",String(count)); } catch { /* l'actualisation suffit */ }
      location.reload();
    });
    return;
  }
  savingDetected = "";
  perform("Opération en cours…",async()=>{
    if (kind === "unlock") { await call("Unlock",value); locked = false; await list(); notice(t("Stockage déverrouillé.")); return; }
    const key=kind==="repair" ? repairTarget.platform : selected;
    const warning = kind==="save" ? await call("ConfirmSave",preview.platform,preview.id,value,!!preview.savedName) : key!==epic ? await call("LauncherAction",key,kind,kind==="repair" ? repairTarget.id : "",value) : kind === "add" ? await call("Add") : kind === "repair" ? await call("Repair",repairTarget.id) : "";
    await list();
    const message = kind==="save" && preview.savedName ? t("Session de « {name} » actualisée.",{name:preview.savedName}) : kind === "add" ? t("Connectez-vous dans Epic, puis revenez ici et enregistrez la session en cours.") : t("Compte « {name} » enregistré.",{name:kind === "repair" ? nameOf(repairTarget) : value.trim()});
    notice(warning || (kind==="add" && key==="Steam" ? t("Terminez la connexion dans Steam puis revenez dans rriSwitcher.") : (kind==="add" ? message.replace("Epic",key===epic?"Epic":launcherLabel(key)) : message)),!!warning);
  });
};
$("save").onclick = ()=>{
  savingDetected = "";
  if (locked) { openDialog("unlock"); return; }
  openDialog("save");
};
$("add").onclick = ()=>openDialog(locked ? "unlock" : "add");
$("first-connect").onclick = $("add").onclick;
$("first-save").onclick = $("save").onclick;
$("detected-later").onclick = ()=>{dismissed = detected?.id || ""; detectionBanner();};
$("detected-save").onclick = ()=>{
  if (!detected) return;
  savingDetected = detected.id; openDialog("save",detected.name);
};
// Onglets des réglages
let storageRead=0;
async function readStorage(clear){
 const serial=++storageRead, label=$("storage-info"),button=$("clear-cache");
 button.disabled=true; label.textContent=t("Calcul en cours…");
 try{
  const result=await call("Storage",clear);
  if(serial!==storageRead)return;
  const size=bytes=>new Intl.NumberFormat(language,{style:"unit",unit:"megabyte",maximumFractionDigits:2}).format(bytes/1000000);
  label.textContent=t("{count} compte(s) · Dossier {total} · Cache {cache}",{count:accounts.length,total:size(result.total),cache:size(result.cache)})+
    (clear ? " · "+t("{size} libérés",{size:size(result.freed)}) : "")+(result.partial ? " · "+t("Mesure partielle") : "");
  button.disabled=!result.cache;
 }catch(error){if(serial===storageRead){label.textContent=error.message || String(error);button.disabled=false;}}
}
$("clear-cache").onclick=()=>readStorage(true);
function switchPrefsTab(name) {
  if(name==="general") readStorage(false);
  document.querySelectorAll(".prefs-tab").forEach(tab=>{
    const active = tab.dataset.tab === name;
    tab.setAttribute("aria-selected", active ? "true" : "false");
    tab.classList.toggle("active", active);
  });
  document.querySelectorAll(".prefs-panel").forEach(panel=>{
    panel.hidden = panel.dataset.panel !== name;
  });
  if($("dialog").open) $("dialog").scrollTop=0;
}
document.querySelectorAll(".prefs-tab").forEach(tab=>{
  tab.addEventListener("click",()=>switchPrefsTab(tab.dataset.tab));
});
$("source-export").onclick = async ()=>{
  $("source-export").disabled=true;
  try {await call("ExportSources");}catch(error){prefError(error);}finally{$("source-export").disabled=false;}
};
$("engine-source").onclick = event=>{event.preventDefault();call("OpenEngineSources").catch(prefError);};
$("back").onclick = ()=>$("dialog").close();
$("dialog").onclose = ()=>{ $("field").value = ""; };
$("toggle").onclick = ()=>expand(!$("shell").classList.contains("expanded"));
// Mises à jour depuis GitHub : proposition, téléchargement vérifié, puis redémarrage sur confirmation.
let update = null, updateHidden = false;
function renderUpdate() {
  const show = !!update?.available && !updateHidden && !locked && !$("search").value.trim();
  $("update").hidden = !show;
  if (!update?.available) return;
  $("update-title").textContent = t("rriSwitcher {version} est disponible",{version:update.version});
  $("update-sub").textContent = update.staged ? t("Téléchargée : redémarre rriSwitcher pour l’installer.") : t("Version installée : {current}",{current:update.current});
  $("update-go").textContent = t(update.staged ? "Redémarrer pour installer" : "Mettre à jour maintenant");
}
async function checkUpdate(manual) {
  try {
    update = await call("CheckUpdate"); updateHidden = false; renderUpdate();
    if (!manual) return;
    if (!update.configured) notice(t("Les mises à jour automatiques ne sont pas configurées dans cette version."),true);
    else if (!update.available) notice(t("rriSwitcher est à jour (version {current}).",{current:update.current}));
  } catch (error) { if (manual) notice(t(error?.message || String(error)),true); }
}
$("update-go").onclick = ()=>{
  if (update?.staged) { openDialog("restart"); return; }
  perform("Téléchargement de la mise à jour…",async()=>{ await call("DownloadUpdate"); update.staged = true; renderUpdate(); })
    .then(()=>{ if (update?.staged) openDialog("restart"); });
};
$("update-later").onclick = ()=>{ updateHidden = true; renderUpdate(); };
$("update-check").onchange = ()=>{ preferences.view.noUpdateCheck = !$("update-check").checked; persistPreferences(); };
$("update-now").onclick = ()=>{ $("dialog").close(); checkUpdate(true); };
$("backup-export").onclick = ()=>{
  const password = $("backup-password").value; $("backup-password").value = "";
  $("dialog").close();
  perform("Sauvegarde en cours…",async()=>{ if (await call("ExportBackup",password)) notice(t(password ? "Sauvegarde chiffrée enregistrée." : "Sauvegarde enregistrée.")); });
};
$("auto-backup").onchange = ()=>{ preferences.view.autoBackup = $("auto-backup").checked; persistPreferences(); };
$("confirm-switch").onchange = ()=>{ preferences.view.confirmSwitch = $("confirm-switch").checked; persistPreferences(); };
$("auto-lock").onchange = ()=>{ preferences.view.autoLockMinutes = allowedLocks.includes(Number($("auto-lock").value)) ? Number($("auto-lock").value) : 0; persistPreferences(); lastActivity = Date.now(); };
async function copyText(text) {
  try { await navigator.clipboard.writeText(text); return; } catch { /* repli ci-dessous */ }
  const box = el("textarea"); box.value = text; box.style.cssText = "position:fixed;opacity:0"; document.body.append(box); box.select();
  const ok = document.execCommand("copy"); box.remove();
  if (!ok) throw Error("Copie impossible.");
}
$("copy-log").onclick = async ()=>{
  $("copy-log").disabled = true; prefError("");
  try { await copyText(await call("SupportLog")); notice(t("Journal copié dans le presse-papiers.")); }
  catch (error) { prefError(error); } finally { $("copy-log").disabled = false; }
};
async function readAutoBackup() {
  const hint = $("auto-backup-hint"), base = t("rriSwitcher garde les cinq dernières copies dans son dossier de données, sans mot de passe.");
  hint.textContent = base;
  try {
    const last = await call("AutoBackupStatus");
    if (last && !Number.isNaN(Date.parse(last))) hint.textContent = base + " " + t("Dernière copie : {when}.",{when:new Date(last).toLocaleDateString(language,{day:"numeric",month:"long",year:"numeric"})});
  } catch { /* l'indication est facultative */ }
}
// Verrouillage automatique : sans activité, rriSwitcher demande de verrouiller le stockage.
const allowedLocks = [0,5,15,30,60];
let lastActivity = Date.now();
for (const type of ["pointerdown","keydown","wheel"]) addEventListener(type,()=>{ lastActivity = Date.now(); },{passive:true,capture:true});
setInterval(async()=>{
  const minutes = preferences.view.autoLockMinutes || 0;
  if (!minutes || locked || busy || !loaded || Date.now() - lastActivity < minutes * 60000) return;
  lastActivity = Date.now();
  try { await call("Lock"); await reload(true); } catch { /* aucun mot de passe défini : rien à verrouiller */ }
},15000);
$("backup-import").onclick = ()=>openDialog("restore");
$("platform-add").onclick = ()=>openDialog("platforms");

$("notes").onclick = ()=>{ openDialog("notes"); preferences.view.readNotes = releaseId; persistPreferences(); $("notes").classList.remove("unread"); };
$("sort").onchange = ()=>{
  sortMode = ["alpha","recent","custom"].includes($("sort").value) ? $("sort").value : "alpha";
  preferences.view.sort = sortMode; persistPreferences(); render();
};
$("epic-version").onchange=e=>selectPlatform(e.target.value==="classic" ? classicEpic : epic);
$("search").oninput = render; $("options").onclick = ()=>openDialog("prefs");
$("reload").onclick = ()=>{ $("dialog").close(); reload(); };
$("locate").onclick = ()=>{ $("dialog").close(); perform("Choix du lanceur…",async()=>{if(selected===epic || !launchers.includes(selected)) await call("Locate",language); else await call("LocateLauncher",selected); await list(); notice(t("Réglages du lanceur pris en compte."));}); };
$("close").onclick = async ()=>{await writes; Window.Close();};

const systemLight = matchMedia("(prefers-color-scheme: light)");
const themeButtons=[...document.querySelectorAll(".theme-picks button")];
for(const btn of themeButtons)btn.prepend($("theme-miniature").content.cloneNode(true));
function previewThemes(){
  for(const btn of themeButtons)btn.querySelector("svg").dataset.preview=btn.dataset.theme==="system" ? (systemLight.matches?"light":"dark"):btn.dataset.theme;
}
previewThemes();
async function applyTheme(name) {
  const theme = ["dark","light","system","oled"].includes(name) ? name : "dark";
  document.documentElement.dataset.theme = theme === "system" ? (systemLight.matches ? "light" : "dark") : theme;
  if (preferences.theme!==theme) {preferences.theme=theme;persistPreferences();}
  for (const btn of document.querySelectorAll(".theme-picks [data-theme]")) {
    btn.setAttribute("aria-pressed", String(btn.dataset.theme === theme));
  }
  try { await call("ApplyTheme",theme); }
  catch (error) { if ($("dialog").open) prefError(error); else notice(t(error?.message || String(error)),true); }
}
document.querySelector(".theme-picks")?.addEventListener("click", event => {
  const btn = event.target.closest("[data-theme]");
  if (!btn) return;
  applyTheme(btn.dataset.theme);
});
systemLight.addEventListener("change",()=>{previewThemes();if(preferences.theme==="system") applyTheme("system");});
$("tray-mode").onchange=async event=>{
  const control=event.currentTarget,previous=preferences.view.trayDisabled;
  control.disabled=true;
  preferences.view.trayDisabled=!control.checked;
  try {await persistPreferences(()=>{preferences.view.trayDisabled=previous;control.checked=!previous;});}
  finally{control.disabled=false;}
};
$("startup").onchange = async ()=>{
  const box = $("startup"), enabled = box.checked; box.disabled = true; prefError("");
  try { await call("SetAutostart",enabled); }
  catch (error) { box.checked = !enabled; prefError(error); }
  finally { await readStartup(); }
};
function setMotion(value) {
  document.documentElement.dataset.reduceMotion = String(value); $("reduce-motion").checked = value;
}
$("reduce-motion").onchange = e=>{preferences.view.reduceMotion=e.target.checked; setMotion(e.target.checked); persistPreferences();};
const steps = [
  ["Choisir un lanceur","Sélectionnez Epic Games, Steam ou Riot Games dans la barre latérale."],
  ["Retrouver ses comptes","Connectez-vous dans le lanceur. Enregistrez le compte dans rriSwitcher si nécessaire, puis cliquez sur Utiliser pour y revenir."],
  ["Organiser ses comptes","Cliquez sur un portrait pour ajouter une note ou une étiquette. La recherche parcourt toutes les plateformes."]
];
let guidePage = 0;
function drawGuide(){
  $("guide-page").textContent=(guidePage+1)+" / "+steps.length;
  $("guide-title").textContent=t(steps[guidePage][0]); $("guide-body").textContent=t(steps[guidePage][1]);
  $("guide-next").textContent=t(guidePage===steps.length-1 ? "Terminer" : "Suivant");
}
function beginGuide(){guidePage=0; drawGuide(); $("guide").showModal();}
$("guide-next").onclick=()=>{if(++guidePage===steps.length) $("guide").close(); else drawGuide();};
$("guide-skip").onclick=()=>$("guide").close();
$("guide").onclose=()=>{preferences.view.tutorialDone=true; persistPreferences();};
$("replay-guide").onclick=beginGuide;
function applySize(value) {
  const size = ["small","normal","large"].includes(value) ? value : "normal";
  document.documentElement.dataset.size = size; $("ui-size").value = size; preferences.size=size; persistPreferences();
}
$("ui-size").onchange = ()=>applySize($("ui-size").value);
$("ui-lang").onchange = async ()=>{
  const control = $("ui-lang"); control.disabled = true;
  try { await setLanguage(control.value); control.focus(); } catch(error) { control.value=language; prefError(error); }
  finally { control.disabled=false; control.focus(); }
};
document.addEventListener("keydown",event=>{
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase()==="k" && !document.querySelector("dialog[open]") && !busy) {
    event.preventDefault(); $("search").focus(); $("search").select();
  }
});
document.querySelector("main").addEventListener("keydown",event=>{
  if (!event.target.matches(".row-action") || !["ArrowDown","ArrowUp","Home","End"].includes(event.key)) return;
  const actions = [...document.querySelectorAll("main .row-action")].filter(b=>b.getClientRects().length);
  const index = actions.indexOf(event.target);
  const to = {Home:0,End:actions.length-1,ArrowUp:Math.max(0,index-1),ArrowDown:Math.min(actions.length-1,index+1)};
  event.preventDefault(); actions[to[event.key]].focus();
});
let editing=null, importSequence=0, committing=false;
const appearanceDialog=$("appearance-dialog");
function appearanceError(message="") {
  $("appearance-error").textContent=t(message);
  $("appearance-error").hidden=!message;
}
function previewAppearance() {
  const {account,style}=editing;
  $("banner-colors").hidden=style.banner!=="gradient";
  $("auto-portrait").disabled=!style.portrait;
  showAvatar($("preview-avatar"),account,style.portrait);
  paintBanner($("appearance-preview"),style,[style.portrait,account.image]);
}
function visibleAccountControls(){
  return [...document.querySelectorAll("main [data-account-id]")].filter(node=>node.getClientRects().length);
}
function matchesAccount(node,account){
  return node.dataset.accountId===account.id && node.dataset.accountPlatform===account.platform;
}
function rememberRow(account){
  const main=document.querySelector("main"), controls=visibleAccountControls();
  const index=controls.findIndex(node=>matchesAccount(node,account));
  return {top:main.scrollTop,index,offset:index<0 ? null : controls[index].getBoundingClientRect().top-main.getBoundingClientRect().top};
}
function returnToRow(account,place,changed){
  const main=document.querySelector("main"),controls=visibleAccountControls();
  const match=controls.find(node=>matchesAccount(node,account));
  const target=match || controls[Math.min(Math.max(0,place.index),controls.length-1)];
  main.scrollTop=place.top;
  if(target && place.offset!==null){
    main.scrollTop+=target.getBoundingClientRect().top-main.getBoundingClientRect().top-place.offset;
  }
  (target || $("search")).focus({preventScroll:true});
  if(changed && match){
    const row=match.closest("tr,.repair-row,.hero") || match;
    row.classList.add("just-edited");setTimeout(()=>row.classList.remove("just-edited"),1500);
  }else if(changed && !match){notice(t("Modifications enregistrées. Ce compte ne correspond plus au filtre."));}
}
function openAppearance(account) {
  if(busy || locked) return;
  const saved=account.appearance || {};
  editing={account,place:rememberRow(account),tags:(account.tags || []).map(tag=>tag.name),style:{portrait:saved.portrait || "",banner:saved.banner || "",start:saved.start || "#34465a",end:saved.end || "#63516b"}};
  $("note-field").value=account.note || ""; $("tag-field").value=""; renderTagEditor();
  const {style}=editing;
  $("preview-name").textContent=nameOf(account);
  $("banner-type").value=style.banner;
  $("color-start").value=style.start; $("color-end").value=style.end;
  $("appearance-save").disabled=false;
  closeCrop(); appearanceError(); previewAppearance(); appearanceDialog.showModal();
}
function renderTagEditor() {
  const list=editing.tags;
  $("tag-list").replaceChildren(...list.map((name,i)=>{
    const chip=el("span","tag removable",name), remove=button("×","tag-remove",()=>{list.splice(i,1); renderTagEditor(); $("tag-field").focus();},t("Supprimer l’étiquette {name}",{name}));
    const known=accounts.flatMap(a=>a.tags || []).find(tag=>tag.name.toLowerCase()===name.toLowerCase());
    if(known && hexColor.test(known.color || "")) chip.style.setProperty("--tag",known.color);
    chip.append(remove); return chip;
  }));
  const used=new Set(list.map(name=>name.toLowerCase()));
  const names=[...new Set(accounts.flatMap(a=>(a.tags || []).map(tag=>tag.name)))].filter(name=>!used.has(name.toLowerCase()));
  $("tag-suggestions").replaceChildren(...names.map(name=>{const option=el("option"); option.value=name; return option;}));
  $("tag-field").disabled=list.length>=8;
}
function addTag() {
  const name=$("tag-field").value.trim().replace(/,$/,"").trim();
  $("tag-field").value="";
  if(!name || !editing || editing.tags.length>=8 || editing.tags.some(x=>x.toLowerCase()===name.toLowerCase())) return;
  editing.tags.push(name); renderTagEditor();
}
$("tag-field").onkeydown=event=>{
  if(event.key==="Enter" || event.key===",") { event.preventDefault(); addTag(); }
  else if(event.key==="Backspace" && !$("tag-field").value && editing?.tags.length) { editing.tags.pop(); renderTagEditor(); }
};
$("tag-field").onchange=addTag;
$("banner-type").onchange=()=>{
  editing.style.banner=$("banner-type").value; previewAppearance();
};
for(const side of ["start","end"]) {
  const input=$("color-"+side);
  input.oninput=()=>{editing.style[side]=input.value; previewAppearance();};
}
$("pick-portrait").onclick=()=>$("portrait-file").click();
$("auto-portrait").onclick=()=>{
  ++importSequence; closeCrop(); editing.style.portrait=""; $("appearance-save").disabled=false;
  appearanceError(); previewAppearance();
};
// Recadrage : l'image est posée sur un carré de 160 px, vu à travers un cercle.
let crop=null;
const cropCanvas=$("crop-canvas"), cropZoom=$("crop-zoom");
function drawCrop(context,size) {
  const k=size/160, scale=crop.base*crop.zoom*k, w=crop.bitmap.width*scale, h=crop.bitmap.height*scale;
  context.clearRect(0,0,size,size);
  context.imageSmoothingQuality="high";
  context.drawImage(crop.bitmap,size/2-w/2+crop.x*k,size/2-h/2+crop.y*k,w,h);
}
function renderCrop() {
  if(!crop || !editing) return;
  const size=cropCanvas.width, context=cropCanvas.getContext("2d");
  drawCrop(context,size);
  context.save(); context.fillStyle="rgba(0,0,0,.58)"; context.beginPath();
  context.rect(0,0,size,size); context.arc(size/2,size/2,size/2-1,0,Math.PI*2);
  context.fill("evenodd"); context.restore();
  context.strokeStyle="rgba(255,255,255,.85)"; context.lineWidth=2; context.beginPath();
  context.arc(size/2,size/2,size/2-1,0,Math.PI*2); context.stroke();
  const out=document.createElement("canvas"); out.width=out.height=160;
  drawCrop(out.getContext("2d"),160);
  editing.style.portrait=out.toDataURL("image/png"); previewAppearance();
}
function clampCrop() {
  const scale=crop.base*crop.zoom;
  crop.x=Math.max(-crop.bitmap.width*scale/2,Math.min(crop.bitmap.width*scale/2,crop.x));
  crop.y=Math.max(-crop.bitmap.height*scale/2,Math.min(crop.bitmap.height*scale/2,crop.y));
}
function setZoom(value) {
  const next=Math.max(1,Math.min(6,value)), ratio=next/crop.zoom;
  crop.zoom=next; crop.x*=ratio; crop.y*=ratio; cropZoom.value=String(next); clampCrop(); renderCrop();
}
function openCrop(bitmap) {
  closeCrop();
  const base=Math.min(160/bitmap.width,160/bitmap.height), cover=Math.max(160/bitmap.width,160/bitmap.height)/base;
  crop={bitmap,base,zoom:Math.min(6,cover),x:0,y:0};
  cropZoom.value=String(crop.zoom); $("crop").hidden=false; renderCrop();
}
function closeCrop() {
  crop?.bitmap.close(); crop=null; $("crop").hidden=true;
}
let drag=null;
cropCanvas.onpointerdown=event=>{
  if(!crop) return;
  cropCanvas.setPointerCapture(event.pointerId);
  drag={id:event.pointerId,x:event.clientX,y:event.clientY};
  cropCanvas.classList.add("dragging");
};
cropCanvas.onpointermove=event=>{
  if(!crop || !drag || drag.id!==event.pointerId) return;
  const unit=160/cropCanvas.clientWidth;
  crop.x+=(event.clientX-drag.x)*unit; crop.y+=(event.clientY-drag.y)*unit;
  drag.x=event.clientX; drag.y=event.clientY; clampCrop(); renderCrop();
};
cropCanvas.onpointerup=cropCanvas.onpointercancel=()=>{drag=null; cropCanvas.classList.remove("dragging");};
cropCanvas.onwheel=event=>{
  if(!crop) return;
  event.preventDefault(); setZoom(crop.zoom*(event.deltaY<0 ? 1.08 : 1/1.08));
};
cropCanvas.onkeydown=event=>{
  if(!crop) return;
  const step=event.shiftKey ? 12 : 4, moves={ArrowLeft:[-step,0],ArrowRight:[step,0],ArrowUp:[0,-step],ArrowDown:[0,step]};
  if(moves[event.key]) { event.preventDefault(); crop.x+=moves[event.key][0]; crop.y+=moves[event.key][1]; clampCrop(); renderCrop(); }
  else if(event.key==="+" || event.key==="=") { event.preventDefault(); setZoom(crop.zoom*1.1); }
  else if(event.key==="-") { event.preventDefault(); setZoom(crop.zoom/1.1); }
};
cropZoom.oninput=()=>{if(crop) setZoom(Number(cropZoom.value));};
$("portrait-file").onchange=async event=>{
  const file=event.target.files[0]; event.target.value="";
  if(!file || !editing) return;
  const sequence=++importSequence;
  appearanceError(); $("appearance-save").disabled=true;
  try {
    if(!["image/png","image/jpeg","image/webp"].includes(file.type) || file.size>10*1024*1024)
      throw Error("Choisissez un PNG, JPEG ou WebP de 10 Mo maximum.");
    const bitmap=await createImageBitmap(file);
    if(sequence!==importSequence || !editing) { bitmap.close(); return; }
    openCrop(bitmap);
  } catch(error) {
    if(sequence===importSequence) appearanceError(error.message.startsWith("Choisis") ? error.message : "Impossible de lire cette image.");
  } finally {if(sequence===importSequence) $("appearance-save").disabled=false;}
};
async function loadHiddenSteam(){
  $("hidden-steam").hidden=true;
  if(locked)return;
  const rows=Object.entries(await call("HiddenSteamAccounts") || {});
  $("hidden-list").replaceChildren(...rows.map(([id,name])=>{
    const row=el("div","repair-row");
    const restore=button(t("Réafficher"),"secondary",async()=>{
      restore.disabled=true;
      try{await call("ShowSteamAccount",id);await list();await loadHiddenSteam();}
      catch(e){restore.disabled=false;prefError(e);}
    });
    row.append(el("strong","",name),restore);return row;
  }));
  $("hidden-steam").hidden=!rows.length;
}
const removeDialog=$("remove-dialog");
$("remove-account").onclick=()=>{
  if(!editing || committing)return;
  const a=editing.account;
  $("remove-target").textContent=nameOf(a)+" · "+a.platform;
  $("remove-effect").textContent=t(a.platform==="Steam" ?
    "Le profil sera masqué dans rriSwitcher. Vous pourrez le réafficher dans les réglages. Steam conservera sa connexion." :
    "La session enregistrée dans rriSwitcher et sa personnalisation seront supprimées. Vous pourrez enregistrer ce compte à nouveau depuis le lanceur.");
  $("remove-error").hidden=true;removeDialog.showModal();$("remove-cancel").focus();
};
$("remove-cancel").onclick=()=>removeDialog.close();
removeDialog.oncancel=e=>{if(committing)e.preventDefault();};
$("remove-confirm").onclick=async()=>{
  if(!editing || committing)return;
  const a=editing.account;
  committing=true;$("remove-confirm").disabled=$("remove-cancel").disabled=true;
  try{
    await call("RemoveAccount",a.platform,a.id);
    if(a.platform===epic && detected?.id===a.id)dismissed=a.id;
    accounts=accounts.filter(row=>row.platform!==a.platform || row.id!==a.id);
    ++accountGeneration;
    editing.removed=true;removeDialog.close();appearanceDialog.close();render();await list();
    notice(t("Compte retiré de rriSwitcher."));
  }catch(e){if(removeDialog.open){$("remove-error").hidden=false;$("remove-error").textContent=t(e?.message||String(e));}else notice(e?.message||String(e),true);}
  finally{committing=false;$("remove-confirm").disabled=$("remove-cancel").disabled=false;}
};
$("appearance-cancel").onclick=()=>appearanceDialog.close();
appearanceDialog.oncancel=e=>{if(committing)e.preventDefault();};
appearanceDialog.onclose=()=>{const previous=editing; ++importSequence; closeCrop(); editing=null;
  if(previous && !previous.removed)returnToRow(previous.account,previous.place,previous.changed);
};
$("appearance-form").onsubmit=async event=>{
  event.preventDefault();
  if(!editing || committing || $("appearance-save").disabled) return;
  committing=true; $("appearance-form").inert=true; appearanceError();
  addTag();
  const {account,style}=editing, saved={...style};
  if(saved.banner!=="gradient"){saved.start="";saved.end="";}
  try {
    await call("SaveAppearance",account.platform,account.id,saved);
    await call("SaveLauncherDetails",account.platform,account.id,$("note-field").value,editing.tags);
    editing.changed=true;
    await list();
    appearanceDialog.close();
  } catch(error){appearanceError(error?.message || String(error));}
  finally{committing=false; $("appearance-form").inert=false;}
};
async function start() {
  const saved = await call("Preferences") || {};
  const oldAvatars = saved.view ? [] : stored("avatar-assignments",[]);
  const view = saved.view || {
    expanded: stored("rail-expanded",false),
    platforms: stored("extra-platforms",[]),
    avatars: Object.fromEntries(Array.isArray(oldAvatars) ? oldAvatars.filter(pair=>Array.isArray(pair) && pair.length===2) : []),
    readNotes: localStorage.getItem("read-notes") || ""
  };
  for (const [id,index] of Object.entries(view.avatars || {})) {
    if (Number.isInteger(index) && index>=0 && index<fallbackPortraitCount) avatarIds.set(id,index);
  }
  // Ancien format : seulement les plateformes ajoutées. Nouveau : l'ordre complet de la barre.
  const savedOrder = (Array.isArray(view.platforms) ? view.platforms : []).filter((p,i,all)=>Object.hasOwn(catalog,p) && all.indexOf(p)===i);
  const order = savedOrder.some(p=>initial.includes(p)) ? [...savedOrder,...initial.filter(p=>!savedOrder.includes(p))] : [...initial,...savedOrder];
  platforms.splice(0,platforms.length,...order);
  preferences.view = {expanded:view.expanded===true, platforms:platforms.slice(), readNotes:view.readNotes || "", avatars:Object.fromEntries(avatarIds), sort:["alpha","recent","custom"].includes(view.sort) ? view.sort : "alpha", classicEpic:view.classicEpic===true || view.lastPlatform===classicEpic, epicOrder:Array.isArray(view.epicOrder)?[...new Set(view.epicOrder)]:[], trayDisabled:view.trayDisabled===true, lastPlatform:view.lastPlatform, tutorialDone:view.tutorialDone===true || (!!saved.view && view.tutorialDone==null), reduceMotion:view.reduceMotion===true, noUpdateCheck:view.noUpdateCheck===true, autoBackup:view.autoBackup===true, confirmSwitch:view.confirmSwitch===true, autoLockMinutes:allowedLocks.includes(view.autoLockMinutes) ? view.autoLockMinutes : 0};
  selected = platforms.includes(railKey(view.lastPlatform)) ? view.lastPlatform : epic;
  setMotion(preferences.view.reduceMotion);
  sortMode = preferences.view.sort; $("sort").value = sortMode;
  $("notes").classList.toggle("unread",preferences.view.readNotes !== releaseId);
  const lang = saved.language || localStorage.getItem("relais-lang") || localStorage.getItem("ui-language");
  await setLanguage(lang==="fr" ? "fr" : "en");
  applySize(saved.size || localStorage.getItem("relais-scale") || localStorage.getItem("ui-size"));
  await applyTheme(saved.theme || localStorage.getItem("relais-theme"));
  preferencesReady=true;
  if (!saved.view) {persistPreferences(); await writes;}
  await reload(true);
  if (!preferences.view.tutorialDone && !locked && loaded) beginGuide();
  if (!preferences.view.noUpdateCheck) setTimeout(()=>checkUpdate(false),2500);
  try {
    const restored = sessionStorage.getItem("relais-notice"); sessionStorage.removeItem("relais-notice");
    if (restored) notice(t("Sauvegarde importée : {count} compte(s) restauré(s).",{count:restored}));
  } catch { /* sans stockage de session */ }
  await detect();
  syncDetectTimer();
  window.addEventListener("focus",()=>{if(selected!==epic && !busy && !locked && !document.querySelector("dialog[open]")) list().catch(e=>notice(e.message,true));else detect();});
  document.addEventListener("visibilitychange",syncDetectTimer);
}
start().catch(error=>notice(error?.message || String(error),true));
