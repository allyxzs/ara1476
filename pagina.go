package main

// pageHTML is the trilingual (EN default / PT / ES) top-down galactic map UI.
// All strings come from the i18n dictionary below; the three dictionaries
// share exactly the same key set (checked by tests).
const pageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1476 — Milky Way Mapper</title>
<style>
:root{--accent:#c084fc;--bg:#0d0716;--card:rgba(38,24,64,.55);--line:rgba(192,132,252,.28);--text:#f3e8ff;--muted:#b8a6d9}
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 600px at 80% -10%,#3b1d63 0,transparent 60%),radial-gradient(700px 500px at -10% 110%,#241040 0,transparent 55%),var(--bg);color:var(--text);min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{margin:0;font-size:clamp(24px,4vw,38px);letter-spacing:.2px}
h1 .ara{color:var(--accent)}
.sub{color:var(--muted);margin:4px 0 0;max-width:640px}
.langs{display:flex;gap:6px;background:var(--card);border:1px solid var(--line);border-radius:999px;padding:5px;backdrop-filter:blur(8px)}
.langs button{border:0;background:transparent;color:var(--muted);font-weight:700;padding:7px 16px;border-radius:999px;cursor:pointer;font-size:14px}
.langs button.on{background:var(--accent);color:#1c0b33}
main{display:grid;grid-template-columns:minmax(300px,1.15fr) minmax(300px,1fr);gap:18px;padding:18px clamp(16px,4vw,44px) 34px;align-items:start}
@media(max-width:900px){main{grid-template-columns:1fr}}
.card{background:var(--card);border:1px solid var(--line);border-radius:22px;padding:18px;backdrop-filter:blur(10px);box-shadow:0 18px 44px rgba(0,0,0,.45)}
.card h2{margin:0 0 12px;font-size:15px;text-transform:uppercase;letter-spacing:1.6px;color:var(--muted)}
#map{width:100%;height:auto;display:block;border-radius:16px;background:#0a0512}
.legend{display:flex;flex-wrap:wrap;gap:8px;margin-top:12px}
.pill{border:1px solid var(--line);border-radius:999px;padding:4px 12px;font-size:12.5px;color:var(--muted)}
.pill b{color:var(--text)}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(120px,1fr));gap:12px;margin-bottom:18px}
.stat{background:var(--card);border:1px solid var(--line);border-radius:18px;padding:14px;backdrop-filter:blur(10px)}
.stat .v{font-size:clamp(24px,3.4vw,34px);font-weight:800;color:var(--accent);line-height:1.05}
.stat .k{color:var(--muted);font-size:12.5px;margin-top:4px}
form{display:grid;grid-template-columns:repeat(auto-fit,minmax(110px,1fr));gap:10px}
label{font-size:12.5px;color:var(--muted);display:flex;flex-direction:column;gap:5px}
input{background:rgba(13,7,22,.75);border:1px solid var(--line);border-radius:12px;color:var(--text);padding:10px 12px;font-size:15px;width:100%}
input:focus{outline:2px solid var(--accent);outline-offset:1px}
.row{display:flex;flex-wrap:wrap;gap:10px;margin-top:14px}
button.act{border:0;border-radius:999px;padding:11px 22px;font-weight:800;font-size:15px;cursor:pointer;background:linear-gradient(120deg,#c084fc,#e879f9);color:#1c0b33}
button.ghost{background:transparent;border:1px solid var(--line);color:var(--text)}
.err{color:#fda4af;min-height:20px;margin-top:10px;font-size:14px}
table{width:100%;border-collapse:collapse;font-size:13.5px}
th,td{text-align:right;padding:7px 6px;border-bottom:1px solid rgba(192,132,252,.14);white-space:nowrap}
th{color:var(--muted);font-weight:600}
td:first-child,th:first-child{text-align:left;white-space:normal}
.arm{color:var(--accent);font-weight:700}
.scroll{overflow-x:auto}
.note{color:var(--muted);font-size:13px;line-height:1.55;margin-top:14px}
footer{padding:0 clamp(16px,4vw,44px) 28px;color:var(--muted);font-size:13px}
</style>
</head>
<body>
<header>
<div>
<h1><span class="ara">ARA 1476</span> · <span data-i18n="title"></span></h1>
<p class="sub" data-i18n="subtitle"></p>
</div>
<nav class="langs" aria-label="Language">
<button type="button" data-lang="en">EN</button>
<button type="button" data-lang="pt">PT</button>
<button type="button" data-lang="es">ES</button>
</nav>
</header>
<main>
<section class="card">
<h2 data-i18n="mapTitle"></h2>
<canvas id="map" width="760" height="760"></canvas>
<div class="legend">
<span class="pill"><b data-i18n="sun"></b> · R0 8.2 kpc</span>
<span class="pill" data-i18n="bar"></span>
<span class="pill" data-i18n="arms"></span>
<span class="pill" data-i18n="rings"></span>
</div>
<p class="note" data-i18n="limits"></p>
</section>
<div>
<div class="stats">
<div class="stat"><div class="v">8.2</div><div class="k" data-i18n="statR0"></div></div>
<div class="stat"><div class="v">220</div><div class="k" data-i18n="statV"></div></div>
<div class="stat"><div class="v" id="statPeriod">—</div><div class="k" data-i18n="statPeriod"></div></div>
<div class="stat"><div class="v" id="statCount">—</div><div class="k" data-i18n="statCount"></div></div>
</div>
<section class="card">
<h2 data-i18n="formTitle"></h2>
<form id="addForm">
<label><span data-i18n="fName"></span><input id="fName" required maxlength="60"></label>
<label><span data-i18n="fL"></span><input id="fL" type="number" step="any" required></label>
<label><span data-i18n="fB"></span><input id="fB" type="number" step="any" min="-90" max="90" required></label>
<label><span data-i18n="fD"></span><input id="fD" type="number" step="any" min="0" max="50" required></label>
</form>
<div class="row">
<button class="act" type="button" id="addBtn" data-i18n="add"></button>
<button class="act ghost" type="button" id="demoBtn" data-i18n="demo"></button>
</div>
<div class="err" id="err"></div>
</section>
<section class="card" style="margin-top:18px">
<h2 data-i18n="tableTitle"></h2>
<div class="scroll"><table>
<thead><tr>
<th data-i18n="cName"></th><th>R (kpc)</th><th>z (kpc)</th>
<th data-i18n="cV"></th><th data-i18n="cPeriod"></th><th data-i18n="cArm"></th>
</tr></thead>
<tbody id="rows"></tbody>
</table></div>
</section>
</div>
</main>
<footer data-i18n="footer"></footer>
<script>
const I18N = {
en:{title:"Milky Way Mapper",subtitle:"Our galaxy seen from above: spiral arms, central bar and where the Sun sits in it.",mapTitle:"Galactic map · top-down",sun:"Sun",bar:"Central bar",arms:"Perseus · Scutum–Centaurus · Sagittarius · Norma · Orion spur",rings:"Rings every 4 kpc",limits:"Simplified radial model, not an astrometric map: the nearest arm is estimated from galactocentric radius alone, rotation follows a smooth flat curve (~220 km/s) and distances are taken as given.",statR0:"kpc from Sun to centre",statV:"km/s flat rotation",statPeriod:"Myr per solar orbit",statCount:"points on the map",formTitle:"Add a point (galactic coordinates)",fName:"Name",fL:"Longitude l (°)",fB:"Latitude b (°)",fD:"Distance (kpc)",add:"Plot point",demo:"Reset demo points",tableTitle:"Mapped points, centre outwards",cName:"Point",cV:"v (km/s)",cPeriod:"Period (Myr)",cArm:"Nearest structure",footer:"ARA 1476 · runs only on 127.0.0.1:14760 · no data leaves this machine.",arm_bar:"Central bar",arm_norma:"Norma arm",arm_scutum:"Scutum–Centaurus arm",arm_sagittarius:"Sagittarius arm",arm_orion:"Orion spur (local)",arm_perseus:"Perseus arm",arm_outer:"Outer arm / fringe",errFill:"Fill in name, l, b and distance.",errApi:"The local API rejected this point: "},
pt:{title:"Mapeador da Via Láctea",subtitle:"Nossa galáxia vista de cima: braços espirais, barra central e onde o Sol fica nela.",mapTitle:"Mapa galáctico · vista de cima",sun:"Sol",bar:"Barra central",arms:"Perseu · Escudo–Centauro · Sagitário · Norma · esporão de Órion",rings:"Anéis a cada 4 kpc",limits:"Modelo radial simplificado, não é um mapa astrométrico: o braço mais próximo é estimado só pelo raio galactocêntrico, a rotação segue uma curva plana suave (~220 km/s) e as distâncias são tomadas como dadas.",statR0:"kpc do Sol ao centro",statV:"km/s de rotação plana",statPeriod:"Myr por órbita do Sol",statCount:"pontos no mapa",formTitle:"Adicionar um ponto (coordenadas galácticas)",fName:"Nome",fL:"Longitude l (°)",fB:"Latitude b (°)",fD:"Distância (kpc)",add:"Plotar ponto",demo:"Restaurar pontos da demo",tableTitle:"Pontos mapeados, do centro para fora",cName:"Ponto",cV:"v (km/s)",cPeriod:"Período (Myr)",cArm:"Estrutura mais próxima",footer:"ARA 1476 · roda só em 127.0.0.1:14760 · nenhum dado sai desta máquina.",arm_bar:"Barra central",arm_norma:"Braço de Norma",arm_scutum:"Braço Escudo–Centauro",arm_sagittarius:"Braço de Sagitário",arm_orion:"Esporão de Órion (local)",arm_perseus:"Braço de Perseu",arm_outer:"Braço externo / franja",errFill:"Preencha nome, l, b e distância.",errApi:"A API local recusou este ponto: "},
es:{title:"Cartógrafo de la Vía Láctea",subtitle:"Nuestra galaxia vista desde arriba: brazos espirales, barra central y dónde está el Sol en ella.",mapTitle:"Mapa galáctico · vista cenital",sun:"Sol",bar:"Barra central",arms:"Perseo · Escudo–Centauro · Sagitario · Norma · espolón de Orión",rings:"Anillos cada 4 kpc",limits:"Modelo radial simplificado, no es un mapa astrométrico: el brazo más cercano se estima solo por el radio galactocéntrico, la rotación sigue una curva plana suave (~220 km/s) y las distancias se toman tal cual.",statR0:"kpc del Sol al centro",statV:"km/s de rotación plana",statPeriod:"Myr por órbita del Sol",statCount:"puntos en el mapa",formTitle:"Añadir un punto (coordenadas galácticas)",fName:"Nombre",fL:"Longitud l (°)",fB:"Latitud b (°)",fD:"Distancia (kpc)",add:"Trazar punto",demo:"Restablecer puntos de la demo",tableTitle:"Puntos cartografiados, del centro hacia fuera",cName:"Punto",cV:"v (km/s)",cPeriod:"Período (Myr)",cArm:"Estructura más cercana",footer:"ARA 1476 · funciona solo en 127.0.0.1:14760 · ningún dato sale de esta máquina.",arm_bar:"Barra central",arm_norma:"Brazo de Norma",arm_scutum:"Brazo Escudo–Centauro",arm_sagittarius:"Brazo de Sagitario",arm_orion:"Espolón de Orión (local)",arm_perseus:"Brazo de Perseo",arm_outer:"Brazo externo / franja",errFill:"Completa nombre, l, b y distancia.",errApi:"La API local rechazó este punto: "}
};
let lang = localStorage.getItem("ara1476-lang") || "en";
if (!I18N[lang]) lang = "en";
let points = [];
let results = [];
let summary = null;
function t(k){ return I18N[lang][k] || k; }
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent = t(el.getAttribute("data-i18n")); });
  document.querySelectorAll(".langs button").forEach(function(b){ b.classList.toggle("on", b.getAttribute("data-lang") === lang); });
  renderTable();
  drawMap();
}
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click", function(){
    lang = b.getAttribute("data-lang");
    localStorage.setItem("ara1476-lang", lang);
    applyLang();
  });
});
function drawMap(){
  const cv = document.getElementById("map");
  const ctx = cv.getContext("2d");
  const W = cv.width, cx = W/2, cy = W/2, scale = W/2/16;
  ctx.clearRect(0,0,W,W);
  // starfield (deterministic pseudo-random)
  let seed = 1476;
  function rnd(){ seed = (seed*1103515245 + 12345) % 2147483648; return seed/2147483648; }
  ctx.fillStyle = "rgba(233,213,255,.5)";
  for (let i=0;i<260;i++){ const x=rnd()*W, y=rnd()*W, r=rnd()*1.4+.3; ctx.beginPath(); ctx.arc(x,y,r,0,7); ctx.fill(); }
  // radius rings
  ctx.strokeStyle = "rgba(192,132,252,.18)"; ctx.setLineDash([3,6]); ctx.fillStyle="#9d8fc7"; ctx.font="13px monospace";
  [4,8,12].forEach(function(r){
    ctx.beginPath(); ctx.arc(cx,cy,r*scale,0,7); ctx.stroke();
    ctx.fillText(r+" kpc", cx+r*scale*.7071+4, cy-r*scale*.7071);
  });
  ctx.setLineDash([]);
  // four logarithmic spiral arms
  const colors = ["#c084fc","#a78bfa","#e879f9","#818cf8"];
  for (let arm=0; arm<4; arm++){
    const off = arm*Math.PI/2;
    ctx.strokeStyle = colors[arm]; ctx.lineCap = "round";
    [13,.5].forEach(function(pair,idx){
      ctx.globalAlpha = idx===0 ? .16 : .85;
      ctx.lineWidth = idx===0 ? 15 : 2.5;
      ctx.beginPath();
      for (let i=0;i<=90;i++){
        const th = i/90*3.6, r = 1.6*Math.exp(.32*th);
        if (r>15) break;
        const a = off+th, x = cx+r*Math.cos(a)*scale, y = cy-r*Math.sin(a)*scale;
        if (i===0) ctx.moveTo(x,y); else ctx.lineTo(x,y);
      }
      ctx.stroke();
    });
  }
  ctx.globalAlpha = 1;
  // central bar
  ctx.save(); ctx.translate(cx,cy); ctx.rotate(-25*Math.PI/180);
  ctx.fillStyle = "rgba(245,208,254,.9)";
  ctx.beginPath(); ctx.ellipse(0,0,2.4*scale,.75*scale,0,0,7); ctx.fill(); ctx.restore();
  ctx.fillStyle = "#fff"; ctx.beginPath(); ctx.arc(cx,cy,5,0,7); ctx.fill();
  // Sun
  const sx = cx, sy = cy + 8.2*scale;
  ctx.fillStyle = "rgba(250,204,21,.22)"; ctx.beginPath(); ctx.arc(sx,sy,17,0,7); ctx.fill();
  ctx.fillStyle = "#facc15"; ctx.beginPath(); ctx.arc(sx,sy,6,0,7); ctx.fill();
  ctx.fillStyle = "#fde68a"; ctx.font = "bold 15px system-ui";
  ctx.fillText(t("sun")+" · R0 8.2 kpc", sx+15, sy+5);
  // points
  ctx.font = "13px system-ui";
  results.forEach(function(r){
    if (r.name === "Sun" || r.name === "Sagittarius A*") return;
    const x = cx + r.x_kpc*scale, y = cy - r.y_kpc*scale;
    ctx.fillStyle = "#fff"; ctx.strokeStyle = "#c084fc"; ctx.lineWidth = 2;
    ctx.beginPath(); ctx.arc(x,y,5,0,7); ctx.fill(); ctx.stroke();
    ctx.fillStyle = "#e9d5ff"; ctx.fillText(r.name, x+9, y+4);
  });
}
function renderTable(){
  const tb = document.getElementById("rows");
  tb.innerHTML = "";
  const sorted = results.slice().sort(function(a,b){ return a.r_kpc-b.r_kpc; });
  sorted.forEach(function(r){
    const tr = document.createElement("tr");
    const cells = [r.name, r.r_kpc.toFixed(2), (r.z_kpc>=0?"+":"")+r.z_kpc.toFixed(2), r.v_rot_km_s.toFixed(1), r.period_myr ? r.period_myr.toFixed(1) : "—"];
    cells.forEach(function(c){ const td=document.createElement("td"); td.textContent=c; tr.appendChild(td); });
    const td = document.createElement("td"); td.className="arm"; td.textContent = t("arm_"+r.arm_key); tr.appendChild(td);
    tb.appendChild(tr);
  });
  if (summary){
    document.getElementById("statPeriod").textContent = summary.sun_period_myr.toFixed(0);
    document.getElementById("statCount").textContent = summary.count;
  }
}
async function refresh(){
  const res = await fetch("/api/map", {method:"POST", headers:{"Content-Type":"application/json"}, body: JSON.stringify({points:points})});
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || res.status);
  results = data.results; summary = data.summary;
  renderTable(); drawMap();
}
async function loadDemo(){
  const res = await fetch("/api/demo");
  const data = await res.json();
  points = data.results.map(function(r){ return {name:r.name, l_deg:r.l_deg, b_deg:r.b_deg, dist_kpc:r.dist_kpc}; });
  results = data.results; summary = data.summary;
  renderTable(); drawMap();
}
document.getElementById("demoBtn").addEventListener("click", function(){ document.getElementById("err").textContent=""; loadDemo(); });
document.getElementById("addBtn").addEventListener("click", async function(){
  const err = document.getElementById("err"); err.textContent = "";
  const name = document.getElementById("fName").value.trim();
  const l = parseFloat(document.getElementById("fL").value);
  const b = parseFloat(document.getElementById("fB").value);
  const d = parseFloat(document.getElementById("fD").value);
  if (!name || isNaN(l) || isNaN(b) || isNaN(d)){ err.textContent = t("errFill"); return; }
  points.push({name:name, l_deg:l, b_deg:b, dist_kpc:d});
  try { await refresh(); } catch(e){ points.pop(); err.textContent = t("errApi") + e.message; }
});
applyLang();
loadDemo();
</script>
</body>
</html>
`
