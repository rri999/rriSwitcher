// Bannière automatique : deux couleurs tirées du portrait, comme sur Discord.
const palettes = new Map();
export function hslOf(r,g,b) {
  r/=255; g/=255; b/=255;
  const max=Math.max(r,g,b), min=Math.min(r,g,b), l=(max+min)/2, d=max-min;
  let h=0, sat=0;
  if (d) {
    sat = d/(1-Math.abs(2*l-1));
    h = max===r ? ((g-b)/d+(g<b?6:0)) : max===g ? (b-r)/d+2 : (r-g)/d+4;
    h*=60;
  }
  return [h,sat,l];
}
export function hexOf(h,sat,l) {
  const a=sat*Math.min(l,1-l), f=n=>{const k=(n+h/30)%12; return l-a*Math.max(-1,Math.min(k-3,9-k,1));};
  return "#"+[f(0),f(8),f(4)].map(v=>Math.round(v*255).toString(16).padStart(2,"0")).join("");
}
// Foncé et lisible sous du texte blanc, sans perdre la teinte du portrait.
export function bannerTone([h,sat,l]) {
  return hexOf(h,sat < .08 ? sat : Math.max(.38,Math.min(.85,sat)),Math.max(.2,Math.min(.4,l)));
}
export function extractPalette(img) {
  const size=40, canvas=document.createElement("canvas"); canvas.width=canvas.height=size;
  const context=canvas.getContext("2d",{willReadFrequently:true});
  context.drawImage(img,0,0,size,size);
  const data=context.getImageData(0,0,size,size).data, buckets=new Map();
  for (let i=0;i<data.length;i+=4) {
    if (data[i+3]<128) continue;
    const r=data[i], g=data[i+1], b=data[i+2], key=(r>>5)<<6|(g>>5)<<3|(b>>5);
    const chroma=(Math.max(r,g,b)-Math.min(r,g,b))/255;
    const bucket=buckets.get(key) || {r:0,g:0,b:0,n:0,score:0};
    bucket.r+=r; bucket.g+=g; bucket.b+=b; bucket.n++; bucket.score+=.2+chroma;
    buckets.set(key,bucket);
  }
  const ranked=[...buckets.values()].sort((a,b)=>b.score-a.score).map(x=>({rgb:[x.r/x.n,x.g/x.n,x.b/x.n],score:x.score}));
  if (!ranked.length) return null;
  const distance=(p,q)=>Math.hypot(p[0]-q[0],p[1]-q[1],p[2]-q[2]);
  const first=ranked[0], second=ranked.find(x=>x!==first && x.score>=first.score*.12 && distance(x.rgb,first.rgb)>80);
  const hslFirst=hslOf(...first.rgb);
  const hslSecond=second ? hslOf(...second.rgb) : [(hslFirst[0]+45)%360,hslFirst[1],Math.min(.5,hslFirst[2]+.12)];
  return [bannerTone(hslFirst),bannerTone(hslSecond)];
}
function loadPalette(src) {
  return new Promise(resolve=>{
    const img=new Image();
    img.onload=()=>{try {resolve(extractPalette(img));} catch {resolve(null);}};
    img.onerror=()=>resolve(null);
    img.src=src;
  });
}
function applyPalette(card,colors) {
  card.dataset.banner="auto";
  card.style.setProperty("--custom-start",colors[0]);
  card.style.setProperty("--custom-end",colors[1]);
}
export function paintBanner(card,appearance={},sources=[]) {
  card.dataset.banner = appearance.banner || "";
  card.style.setProperty("--custom-start",appearance.start || "#34465a");
  card.style.setProperty("--custom-end",appearance.end || "#63516b");
  const token = card.bannerToken = (card.bannerToken || 0) + 1;
  if (appearance.banner) return;
  const queue = sources.filter(Boolean);
  const cached = queue.find(src=>palettes.get(src));
  if (cached) { applyPalette(card,palettes.get(cached)); return; }
  (async()=>{
    for (const src of queue) {
      const colors = await loadPalette(src);
      if (token !== card.bannerToken) return;
      if (!colors) continue;
      if (palettes.size >= 40) palettes.delete(palettes.keys().next().value);
      palettes.set(src,colors); applyPalette(card,colors); return;
    }
  })();
}
