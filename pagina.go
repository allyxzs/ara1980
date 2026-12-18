package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Grape Harvest Notebook · ara1980</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#f59e0b33,transparent),#120d14;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(26px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#f59e0b}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#f59e0b;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero svg{max-width:100%;height:auto}.hero p{color:#f59e0b;font-weight:700;margin:8px 0 0}
.form{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
input[type=checkbox]{width:26px;height:26px;accent-color:#f59e0b}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#f59e0b;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#f59e0b;border:1.5px solid #f59e0b;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#f59e0b14;border:1px solid #f59e0b55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:24px;color:#f59e0b;word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:1fr;gap:18px}.hero{text-align:left}.hero svg{width:100%}.form{grid-template-columns:repeat(auto-fit,minmax(160px,1fr))!important}
</style></head><body>
<header><div><h1><span class="num">ara1980</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="640" height="200" role="img" aria-label="hero"><path d="M10 70 L310 22" stroke="#3a4a63" stroke-width="3"/><circle cx="34" cy="64" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="26" cy="73" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="42" cy="73" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="34" cy="81" r="7" fill="#f59e0b" opacity="0.55"/><path d="M34 52 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="82" cy="56" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="74" cy="65" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="90" cy="65" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="82" cy="73" r="7" fill="#f59e0b" opacity="0.65"/><path d="M82 44 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="130" cy="48" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="122" cy="57" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="138" cy="57" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="130" cy="65" r="7" fill="#f59e0b" opacity="0.75"/><path d="M130 36 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="178" cy="40" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="170" cy="49" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="186" cy="49" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="178" cy="57" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><path d="M178 28 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="226" cy="32" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="218" cy="41" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="234" cy="41" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="226" cy="49" r="7" fill="#f59e0b" opacity="0.55"/><path d="M226 20 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="274" cy="24" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="266" cy="33" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="282" cy="33" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="274" cy="41" r="7" fill="#f59e0b" opacity="0.65"/><path d="M274 12 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><path d="M10 112 L310 64" stroke="#3a4a63" stroke-width="3"/><circle cx="34" cy="106" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="26" cy="115" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="42" cy="115" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="34" cy="123" r="7" fill="#f59e0b" opacity="0.65"/><path d="M34 94 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="82" cy="98" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="74" cy="107" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="90" cy="107" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="82" cy="115" r="7" fill="#f59e0b" opacity="0.75"/><path d="M82 86 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="130" cy="90" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="122" cy="99" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="138" cy="99" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="130" cy="107" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><path d="M130 78 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="178" cy="82" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="170" cy="91" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="186" cy="91" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="178" cy="99" r="7" fill="#f59e0b" opacity="0.55"/><path d="M178 70 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="226" cy="74" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="218" cy="83" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="234" cy="83" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="226" cy="91" r="7" fill="#f59e0b" opacity="0.65"/><path d="M226 62 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="274" cy="66" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="266" cy="75" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="282" cy="75" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="274" cy="83" r="7" fill="#f59e0b" opacity="0.75"/><path d="M274 54 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><path d="M10 154 L310 106" stroke="#3a4a63" stroke-width="3"/><circle cx="34" cy="148" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="26" cy="157" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="42" cy="157" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="34" cy="165" r="7" fill="#f59e0b" opacity="0.75"/><path d="M34 136 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="82" cy="140" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="74" cy="149" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="90" cy="149" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="82" cy="157" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><path d="M82 128 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="130" cy="132" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="122" cy="141" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="138" cy="141" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="130" cy="149" r="7" fill="#f59e0b" opacity="0.55"/><path d="M130 120 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="178" cy="124" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="170" cy="133" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="186" cy="133" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="178" cy="141" r="7" fill="#f59e0b" opacity="0.65"/><path d="M178 112 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="226" cy="116" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="218" cy="125" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="234" cy="125" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="226" cy="133" r="7" fill="#f59e0b" opacity="0.75"/><path d="M226 104 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="274" cy="108" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="266" cy="117" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="282" cy="117" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="274" cy="125" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><path d="M274 96 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><path d="M10 196 L310 148" stroke="#3a4a63" stroke-width="3"/><circle cx="34" cy="190" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="26" cy="199" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="42" cy="199" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="34" cy="207" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><path d="M34 178 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="82" cy="182" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="74" cy="191" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="90" cy="191" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="82" cy="199" r="7" fill="#f59e0b" opacity="0.55"/><path d="M82 170 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="130" cy="174" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="122" cy="183" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="138" cy="183" r="7" fill="#f59e0b" opacity="0.65"/><circle cx="130" cy="191" r="7" fill="#f59e0b" opacity="0.65"/><path d="M130 162 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="178" cy="166" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="170" cy="175" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="186" cy="175" r="7" fill="#f59e0b" opacity="0.75"/><circle cx="178" cy="183" r="7" fill="#f59e0b" opacity="0.75"/><path d="M178 154 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="226" cy="158" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="218" cy="167" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="234" cy="167" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><circle cx="226" cy="175" r="7" fill="#f59e0b" opacity="0.8500000000000001"/><path d="M226 146 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/><circle cx="274" cy="150" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="266" cy="159" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="282" cy="159" r="7" fill="#f59e0b" opacity="0.55"/><circle cx="274" cy="167" r="7" fill="#f59e0b" opacity="0.55"/><path d="M274 138 q6-8 14-6 q-3 8-14 6" fill="#4ade80" opacity="0.8"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Grape Harvest Notebook", "subtitle": "Varieties, ripeness and harvest notebook", "hero": "Rows of clusters waiting for the pick", "run": "Read the rows", "demo": "Load demo", "result": "Harvest notebook", "note": "Field notebook only — not professional enological guidance.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "v_yes": "Yes", "v_no": "No", "f_variety": "Variety", "f_brix": "Brix (°Bx)", "f_ph": "pH", "f_ta_g_l": "Acidity TA (g/L)", "f_vines": "Vines", "f_kg_per_vine": "Crop (kg/vine)", "opt_cabernet_sauvignon": "Cabernet Sauvignon", "opt_merlot": "Merlot", "opt_chardonnay": "Chardonnay", "opt_pinot_noir": "Pinot Noir", "opt_syrah": "Syrah", "opt_sauvignon_blanc": "Sauvignon Blanc", "opt_riesling": "Riesling", "opt_malbec": "Malbec", "r_variety": "Variety", "r_status": "Ripeness", "r_target_brix": "Target Brix", "r_days_to_window": "Days to window", "r_window_days_left": "Window days left", "r_sugar_g_l": "Sugar (g/L)", "r_potential_alcohol_pct": "Potential alcohol (%)", "r_brix_acid_ratio": "Brix/acid ratio", "r_yield_kg": "Yield (kg)", "r_crates_20kg": "Crates (20 kg)", "r_juice_l": "Juice (L)", "r_warnings": "Warnings", "v_underripe": "Underripe", "v_in_window": "In the window", "v_overripe": "Overripe", "w_high_ph": "High pH: watch stability and freshness.", "w_low_acid": "Low acidity: flat palate risk.", "w_sharp_acid": "Sharp acidity: green, tart edge.", "w_underripe_pick": "Picking now would be early; wait and re-sample.", "w_overripe_pick": "Past the window: pick soon or lose freshness.", "w_heavy_crop": "Heavy crop per vine can delay ripening."}, "pt": {"title": "Grape Harvest Notebook", "subtitle": "Variedades, maturação e caderno de vindima", "hero": "Fileiras de cachos esperando a colheita", "run": "Ler as fileiras", "demo": "Carregar demo", "result": "Caderno de vindima", "note": "Só caderno de campo — não é orientação enológica profissional.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "v_yes": "Sim", "v_no": "Não", "f_variety": "Variedade", "f_brix": "Brix (°Bx)", "f_ph": "pH", "f_ta_g_l": "Acidez total (g/L)", "f_vines": "Videiras", "f_kg_per_vine": "Carga (kg/videira)", "opt_cabernet_sauvignon": "Cabernet Sauvignon", "opt_merlot": "Merlot", "opt_chardonnay": "Chardonnay", "opt_pinot_noir": "Pinot Noir", "opt_syrah": "Syrah", "opt_sauvignon_blanc": "Sauvignon Blanc", "opt_riesling": "Riesling", "opt_malbec": "Malbec", "r_variety": "Variedade", "r_status": "Maturação", "r_target_brix": "Brix alvo", "r_days_to_window": "Dias até a janela", "r_window_days_left": "Dias restantes da janela", "r_sugar_g_l": "Açúcar (g/L)", "r_potential_alcohol_pct": "Álcool potencial (%)", "r_brix_acid_ratio": "Relação Brix/acidez", "r_yield_kg": "Produção (kg)", "r_crates_20kg": "Caixas (20 kg)", "r_juice_l": "Suco (L)", "r_warnings": "Alertas", "v_underripe": "Verde / imatura", "v_in_window": "Na janela", "v_overripe": "Passada", "w_high_ph": "pH alto: atenção à estabilidade e ao frescor.", "w_low_acid": "Acidez baixa: risco de paladar sem vida.", "w_sharp_acid": "Acidez cortante: toque verde e azedo.", "w_underripe_pick": "Colher agora seria cedo; espere e reamostre.", "w_overripe_pick": "Passou da janela: colha logo ou perca frescor.", "w_heavy_crop": "Carga pesada por videira pode atrasar a maturação."}, "es": {"title": "Grape Harvest Notebook", "subtitle": "Variedades, madurez y cuaderno de vendimia", "hero": "Hileras de racimos esperando la cosecha", "run": "Leer las hileras", "demo": "Cargar demo", "result": "Cuaderno de vendimia", "note": "Solo cuaderno de campo — no es orientación enológica profesional.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "v_yes": "Sí", "v_no": "No", "f_variety": "Variedad", "f_brix": "Brix (°Bx)", "f_ph": "pH", "f_ta_g_l": "Acidez total (g/L)", "f_vines": "Cepas", "f_kg_per_vine": "Carga (kg/cepa)", "opt_cabernet_sauvignon": "Cabernet Sauvignon", "opt_merlot": "Merlot", "opt_chardonnay": "Chardonnay", "opt_pinot_noir": "Pinot Noir", "opt_syrah": "Syrah", "opt_sauvignon_blanc": "Sauvignon Blanc", "opt_riesling": "Riesling", "opt_malbec": "Malbec", "r_variety": "Variedad", "r_status": "Madurez", "r_target_brix": "Brix objetivo", "r_days_to_window": "Días hasta la ventana", "r_window_days_left": "Días restantes de la ventana", "r_sugar_g_l": "Azúcar (g/L)", "r_potential_alcohol_pct": "Alcohol potencial (%)", "r_brix_acid_ratio": "Relación Brix/acidez", "r_yield_kg": "Producción (kg)", "r_crates_20kg": "Cajas (20 kg)", "r_juice_l": "Jugo (L)", "r_warnings": "Avisos", "v_underripe": "Verde / inmadura", "v_in_window": "En la ventana", "v_overripe": "Pasada", "w_high_ph": "pH alto: vigila estabilidad y frescura.", "w_low_acid": "Acidez baja: riesgo de paladar plano.", "w_sharp_acid": "Acidez cortante: toque verde y ácido.", "w_underripe_pick": "Cosechar ahora sería pronto; espera y vuelve a muestrear.", "w_overripe_pick": "Pasó la ventana: cosecha pronto o pierde frescura.", "w_heavy_crop": "Carga pesada por cepa puede retrasar la madurez."}};
var FIELDS=[{"id": "variety", "type": "select", "options": ["cabernet_sauvignon", "merlot", "chardonnay", "pinot_noir", "syrah", "sauvignon_blanc", "riesling", "malbec"], "default": "merlot"}, {"id": "brix", "type": "number", "options": null, "default": 23.4}, {"id": "ph", "type": "number", "options": null, "default": 3.55}, {"id": "ta_g_l", "type": "number", "options": null, "default": 6.2}, {"id": "vines", "type": "number", "options": null, "default": 420}, {"id": "kg_per_vine", "type": "number", "options": null, "default": 2.8}];
var lang=localStorage.getItem("ara1980-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type=fd.type==="checkbox"?"checkbox":"number";inp.step="any";}
    inp.id="in-"+fd.id;
    if(fd.type==="checkbox")inp.checked=!!fd.default;else inp.value=fd.default;
    lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);
    if(el)vals[fd.id]=fd.type==="checkbox"?el.checked:el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined){
    var el=document.getElementById("in-"+fd.id);
    if(fd.type==="checkbox")el.checked=vals[fd.id];else el.value=vals[fd.id];}});
}
function trCode(x){
  var prefs=["w_","s_","v_","opt_","f_"];
  for(var i=0;i<prefs.length;i++){var k=prefs[i]+x;if(t(k)!==k)return t(k);}
  return String(x).replace(/_/g," ");
}
function fmt(v){
  if(Array.isArray(v))return v.map(trCode).join(" · ");
  if(typeof v==="boolean")return v?t("v_yes"):t("v_no");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  if(typeof v==="string")return trCode(v);
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  if(data.error){var e=document.createElement("div");e.className="warn";e.textContent=data.error;out.appendChild(e);return;}
  Object.keys(data).forEach(function(k){
    if((k==="warnings"||k==="suggestions")&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"||k==="suggestions"){d.className="warn";
      d.textContent=(t("r_"+k)!=="r_"+k?t("r_"+k):k)+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!=="r_"+k?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);
    p[fd.id]=fd.type==="select"?el.value:(fd.type==="checkbox"?el.checked:Number(el.value));});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/harvest",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1980-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
