package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Asteroid Mining Scenarios · ARA 2080</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#34d39933,transparent),#070b12;color:#e8eef7}
.wrap{max-width:1120px;margin:0 auto;padding:28px 18px 48px}header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
h1{font-size:clamp(28px,5vw,46px);margin:6px 0 4px;line-height:1.05}.sub{color:#9fb2c8;margin:0;max-width:620px}
.pill{display:inline-block;border:1px solid #34d39988;color:#34d399;border-radius:999px;padding:4px 12px;font-size:13px;font-weight:700;letter-spacing:.06em}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button{background:#101a29;color:#cbd8ea;border:1px solid #26374d;border-radius:999px;padding:8px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#34d399;color:#071018;border-color:#34d399}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(320px,100%),1fr));gap:18px;margin-top:22px}
.card{background:linear-gradient(160deg,#111c2ccc,#0b1320e6);border:1px solid #22344d;border-radius:22px;padding:20px;backdrop-filter:blur(8px);box-shadow:0 18px 40px #0008}
.card h2{margin:0 0 14px;font-size:19px}.hero-art{width:100%;height:auto;display:block}
.spin-slow{animation:spin 26s linear infinite;transform-origin:50% 50%}@keyframes spin{to{transform:rotate(360deg)}}
label{display:block;margin:0 0 12px;color:#b9c9de;font-size:14px}input{width:100%;margin-top:5px;background:#0a1220;border:1px solid #2a3f5c;color:#fff;border-radius:12px;padding:11px 12px;font-size:16px}
.btns{display:flex;gap:10px;flex-wrap:wrap;margin-top:6px}button.act{background:#34d399;color:#071018;border:0;border-radius:999px;padding:12px 20px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#34d399;border:1px solid #34d39999;border-radius:999px;padding:12px 20px;font-weight:700;cursor:pointer}
.big{font-size:64px;font-weight:900;color:#34d399;line-height:1}.rows{margin-top:14px;display:grid;gap:8px}
.row{display:flex;justify-content:space-between;gap:14px;flex-wrap:wrap;border-bottom:1px dashed #22344d;padding-bottom:7px}.row b{text-align:right}
.demo-card{border:1px solid #22344d;border-radius:16px;padding:13px 15px;margin-bottom:10px;background:#0c1626}.demo-card b{color:#34d399}
.note{color:#8fa4bd;font-size:13px;margin-top:18px;line-height:1.55}
</style></head><body><div class="wrap">
<header><div><span class="pill">ARA 2080 · asteroid ore veins</span><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="grid">
<section class="card"><svg viewBox="0 0 520 300" class="hero-art" role="img" aria-label="asteroid with glowing ore veins"><polygon points="110,70 250,25 410,60 465,160 400,260 220,285 95,225 60,130" fill="#12241d" stroke="#34d399" stroke-width="3"/><path d="M95 150 L200 120 L285 175 L420 130 M200 120 L240 235 L360 250 M285 175 L330 70" fill="none" stroke="#34d399" stroke-width="5" stroke-linecap="round" opacity=".9"/><path d="M130 205 L235 185 L320 225" fill="none" stroke="#a7f3d0" stroke-width="2.5" opacity=".8"/><circle cx="200" cy="120" r="9" fill="#ecfdf5"/><circle cx="285" cy="175" r="11" fill="#34d399"/><circle cx="420" cy="130" r="7" fill="#a7f3d0"/><circle cx="150" cy="95" r="26" fill="#0b1712" stroke="#1f3d31"/><circle cx="365" cy="215" r="34" fill="#0b1712" stroke="#1f3d31"/></svg><p class="note" data-i18n="local"></p><p class="note" data-i18n="limits"></p></section>
<section class="card"><h2 data-i18n="inputs"></h2><label><span data-i18n="f_diameter_m"></span><input id="f_diameter_m" type="number" step="1" value="120"></label><label><span data-i18n="f_density_kg_m3"></span><input id="f_density_kg_m3" type="number" step="10" value="2700"></label><label><span data-i18n="f_metal_fraction"></span><input id="f_metal_fraction" type="number" step="0.01" value="0.18"></label><label><span data-i18n="f_water_fraction"></span><input id="f_water_fraction" type="number" step="0.01" value="0.08"></label><label><span data-i18n="f_delta_v_km_s"></span><input id="f_delta_v_km_s" type="number" step="0.1" value="5.2"></label><label><span data-i18n="f_price_per_kg_usd"></span><input id="f_price_per_kg_usd" type="number" step="10" value="900"></label>
<div class="btns"><button class="act" id="calc" data-i18n="calc"></button><button class="ghost" id="demoBtn" data-i18n="demo"></button></div></section>
<section class="card"><h2 data-i18n="results"></h2><div class="big" id="bigScore">–</div><div class="rows" id="rows"></div></section>
<section class="card"><h2 data-i18n="demoTitle"></h2><div id="demoList"></div></section>
</div></div>
<script>
var I18N={"en": {"title": "Asteroid Mining Scenarios", "subtitle": "Resources, missions and economics of near-Earth rocks", "inputs": "Target asteroid", "calc": "Run scenario", "demo": "Load demo targets", "results": "Scenario result", "demoTitle": "Demo targets (fictional, fixed)", "local": "Local only · 127.0.0.1:20800 · nothing leaves this machine", "limits": "Honest limits: speculative prices and costs; composition unknown until visited.", "score": "Score", "f_diameter_m": "Diameter (m)", "f_density_kg_m3": "Density (kg/m³)", "f_metal_fraction": "Metal fraction (0–1)", "f_water_fraction": "Water fraction (0–1)", "f_delta_v_km_s": "Delta-v (km/s)", "f_price_per_kg_usd": "Metal price (USD/kg)", "r_mass_kg": "Mass (kg)", "r_metal_kg": "Recoverable metal (kg)", "r_returned_kg": "Metal returned/sold (kg, capped)", "r_water_kg": "Recoverable water (kg)", "r_gross_value_usd": "Gross value (USD)", "r_mission_cost_usd": "Mission cost model (USD)", "r_net_usd": "Net (USD)", "r_roi": "ROI (net/cost)", "r_score": "Score (0–100)", "r_verdict": "Verdict", "v_promising": "promising", "v_marginal": "marginal", "v_unviable": "unviable", "error": "Could not compute: check the inputs."}, "pt": {"title": "Cenários de Mineração de Asteroides", "subtitle": "Recursos, missões e economia das rochas próximas da Terra", "inputs": "Asteroide alvo", "calc": "Rodar cenário", "demo": "Carregar alvos da demo", "results": "Resultado do cenário", "demoTitle": "Alvos da demo (fictícios, fixos)", "local": "Só local · 127.0.0.1:20800 · nada sai desta máquina", "limits": "Limites honestos: preços e custos especulativos; composição desconhecida até a visita.", "score": "Nota", "f_diameter_m": "Diâmetro (m)", "f_density_kg_m3": "Densidade (kg/m³)", "f_metal_fraction": "Fração de metal (0–1)", "f_water_fraction": "Fração de água (0–1)", "f_delta_v_km_s": "Delta-v (km/s)", "f_price_per_kg_usd": "Preço do metal (USD/kg)", "r_mass_kg": "Massa (kg)", "r_metal_kg": "Metal recuperável (kg)", "r_returned_kg": "Metal trazido/vendido (kg, com teto)", "r_water_kg": "Água recuperável (kg)", "r_gross_value_usd": "Valor bruto (USD)", "r_mission_cost_usd": "Custo de missão modelo (USD)", "r_net_usd": "Líquido (USD)", "r_roi": "ROI (líquido/custo)", "r_score": "Nota (0–100)", "r_verdict": "Veredito", "v_promising": "promissor", "v_marginal": "marginal", "v_unviable": "inviável", "error": "Não deu para calcular: confira os dados."}, "es": {"title": "Escenarios de Minería de Asteroides", "subtitle": "Recursos, misiones y economía de las rocas cercanas a la Tierra", "inputs": "Asteroide objetivo", "calc": "Ejecutar escenario", "demo": "Cargar objetivos de la demo", "results": "Resultado del escenario", "demoTitle": "Objetivos de la demo (ficticios, fijos)", "local": "Solo local · 127.0.0.1:20800 · nada sale de esta máquina", "limits": "Límites honestos: precios y costes especulativos; composición desconocida hasta la visita.", "score": "Nota", "f_diameter_m": "Diámetro (m)", "f_density_kg_m3": "Densidad (kg/m³)", "f_metal_fraction": "Fracción de metal (0–1)", "f_water_fraction": "Fracción de agua (0–1)", "f_delta_v_km_s": "Delta-v (km/s)", "f_price_per_kg_usd": "Precio del metal (USD/kg)", "r_mass_kg": "Masa (kg)", "r_metal_kg": "Metal recuperable (kg)", "r_returned_kg": "Metal traído/vendido (kg, con techo)", "r_water_kg": "Agua recuperable (kg)", "r_gross_value_usd": "Valor bruto (USD)", "r_mission_cost_usd": "Coste de misión modelo (USD)", "r_net_usd": "Neto (USD)", "r_roi": "ROI (neto/coste)", "r_score": "Nota (0–100)", "r_verdict": "Veredicto", "v_promising": "prometedor", "v_marginal": "marginal", "v_unviable": "inviable", "error": "No se pudo calcular: revisa los datos."}};
var FIELDS=["diameter_m", "density_kg_m3", "metal_fraction", "water_fraction", "delta_v_km_s", "price_per_kg_usd"];
var lang=localStorage.getItem("ara2080-lang")||"en"; if(!I18N[lang])lang="en";
var lastResult=null,lastDemo=null;
function t(){return I18N[lang];}
function fmt(v){if(typeof v==="number"){if(Math.abs(v)>=1000)return v.toLocaleString("en-US",{maximumFractionDigits:0});return String(Math.round(v*100)/100);}return String(v);}
function renderResult(r){lastResult=r;var d=t();document.getElementById("bigScore").textContent=(r&&typeof r.score==="number")?fmt(r.score):"–";
 var html="";if(r){Object.keys(r).forEach(function(k){if(k==="name"||k==="score")return;var val=r[k];if(k==="verdict")val=d["v_"+val]||val;
  html+='<div class="row"><span>'+(d["r_"+k]||k)+'</span><b>'+fmt(val)+'</b></div>';});}
 document.getElementById("rows").innerHTML=html;}
function renderDemo(list){lastDemo=list;var d=t();var html="";
 (list||[]).forEach(function(r){html+='<div class="demo-card"><b>'+r.name+'</b> · '+d.score+' '+fmt(r.score)+' · '+(d["v_"+r.verdict]||r.verdict)+'</div>';});
 document.getElementById("demoList").innerHTML=html;}
function applyLang(l){lang=l;localStorage.setItem("ara2080-lang",l);document.documentElement.lang=(l==="pt"?"pt-BR":l);
 var d=t();document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=d[el.getAttribute("data-i18n")]||"";});
 document.querySelectorAll(".langs button").forEach(function(b){b.classList.toggle("on",b.getAttribute("data-lang")===l);});
 if(lastResult)renderResult(lastResult); if(lastDemo)renderDemo(lastDemo);}
document.querySelectorAll(".langs button").forEach(function(b){b.addEventListener("click",function(){applyLang(b.getAttribute("data-lang"));});});
function payload(){var o={name:"Custom"};FIELDS.forEach(function(f){o[f]=parseFloat(document.getElementById("f_"+f).value);});return o;}
function calc(){fetch("/api/scenario",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
 .then(function(r){if(!r.ok)throw new Error("bad");return r.json();}).then(renderResult)
 .catch(function(){document.getElementById("rows").innerHTML='<div class="row"><span>'+t().error+'</span></div>';});}
function loadDemo(){fetch("/api/demo").then(function(r){return r.json();}).then(function(j){renderDemo(j.results||j);}).catch(function(){});}
document.getElementById("calc").addEventListener("click",calc);
document.getElementById("demoBtn").addEventListener("click",loadDemo);
applyLang(lang);calc();loadDemo();
</script></body></html>
`
