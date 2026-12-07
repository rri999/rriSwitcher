// Catalogue de traduction : les libellés français sont les clés, l'anglais vient du moteur.
let language = "fr", messages = {};
export function setCatalog(next,catalog) { language = next; messages = catalog || {}; }
const frMonths = ["janvier","février","mars","avril","mai","juin","juillet","août","septembre","octobre","novembre","décembre"], enMonths = ["January","February","March","April","May","June","July","August","September","October","November","December"];
// "5 décembre 2026" / "novembre 2026" → English wording when the interface is in English
export const dateLabel = (text) => {
  if (!text || language !== "en") return text;
  const m = /^(?:(\d+|1er)\s+)?(\S+)\s+(\d{4})$/.exec(text), i = m ? frMonths.indexOf(m[2]) : -1;
  return i < 0 ? text : (m[1] ? enMonths[i]+" "+parseInt(m[1],10)+", "+m[3] : enMonths[i]+" "+m[3]);
};
export const t = (source,vars = {}) => (messages[source] || source).replace(/\{(\w+)\}/g,(token,key)=>Object.hasOwn(vars,key) ? vars[key] : token);
