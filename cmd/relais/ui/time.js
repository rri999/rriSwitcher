// "hier", "il y a 3 semaines"… depuis la dernière bascule enregistrée par le moteur.
export function lastUsedText(iso,language,t,now = Date.now()) {
  const then = Date.parse(iso || "");
  if (Number.isNaN(then)) return "";
  const minutes = Math.round((now - then) / 60000);
  const rtf = new Intl.RelativeTimeFormat(language,{numeric:"auto"});
  let when;
  if (minutes < 1) when = rtf.format(0,"second");
  else if (minutes < 60) when = rtf.format(-minutes,"minute");
  else if (minutes < 360) when = rtf.format(-Math.round(minutes / 60),"hour");
  else {
    const midnight = ms => { const d = new Date(ms); return new Date(d.getFullYear(),d.getMonth(),d.getDate()).getTime(); };
    const days = Math.max(0,Math.round((midnight(now) - midnight(then)) / 864e5));
    if (days === 0) when = t("aujourd’hui");
    else if (days < 7) when = rtf.format(-days,"day");
    else if (days < 30) when = rtf.format(-Math.floor(days / 7),"week");
    else if (days < 365) when = rtf.format(-Math.floor(days / 30),"month");
    else when = rtf.format(-Math.floor(days / 365),"year");
  }
  return t("Dernière utilisation : {when}",{when});
}
