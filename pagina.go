package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1296 — Small Shop Consultant</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#5c1a14,transparent),radial-gradient(800px 520px at 112% 112%,#3d1020,transparent),#1a0b0e;color:#fff1ec}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,177,153,.3);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#ffd9cf;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ff6b57,#ff8a75);color:#2b0a06}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#f0bda9;max-width:760px;line-height:1.55}
.chips{display:flex;flex-wrap:wrap;gap:10px;margin:20px 0 4px}
.chip{border:1px solid rgba(255,177,153,.35);background:rgba(255,255,255,.06);color:#ffe4da;border-radius:999px;padding:10px 18px;font-weight:700;cursor:pointer}
.chip.on{background:linear-gradient(90deg,#ff6b57,#e11d48);color:#fff;border-color:transparent}
.chip small{opacity:.85;font-weight:600}
.grid{display:grid;grid-template-columns:minmax(300px,1.15fr) 1fr;gap:18px;margin-top:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,177,153,.22);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.awning{height:44px;border-radius:14px 14px 22px 22px;background:repeating-linear-gradient(90deg,#ff6b57 0 46px,#ffe4da 46px 92px);box-shadow:0 10px 24px rgba(0,0,0,.35)}
.window{margin-top:14px;border:1px solid rgba(255,255,255,.18);border-radius:18px;padding:16px;background:linear-gradient(160deg,rgba(255,138,117,.16),rgba(255,255,255,.03))}
.shelves{display:grid;grid-template-columns:repeat(auto-fit,minmax(64px,1fr));gap:10px}
.shelf{height:52px;border-radius:12px;background:rgba(255,255,255,.08);border-bottom:6px solid #ff8a75;display:flex;align-items:flex-end;justify-content:center;padding-bottom:6px;font-size:22px}
.counterbar{margin-top:16px;height:26px;border-radius:10px;background:linear-gradient(90deg,#7c2d12,#b45309,#7c2d12);box-shadow:0 8px 18px rgba(0,0,0,.4)}
.queue{display:flex;flex-wrap:wrap;gap:12px;align-items:center;margin-top:16px;min-height:34px}
.dot{width:26px;height:26px;border-radius:50%;background:radial-gradient(circle at 35% 30%,#ffd9cf,#ff6b57);animation:bob 1.6s ease-in-out infinite}
.dot:nth-child(2n){animation-delay:.25s}.dot:nth-child(3n){animation-delay:.5s}
@keyframes bob{0%,100%{transform:translateY(0)}50%{transform:translateY(-7px)}}
.bigrow{display:flex;flex-wrap:wrap;gap:18px;align-items:baseline;margin-top:14px}
.big{font-size:72px;font-weight:800;line-height:1;color:#ffb199}.unit{color:#ff8a75;font-size:22px;font-weight:700}
.badge{display:inline-block;border-radius:999px;padding:6px 14px;font-weight:800;background:rgba(255,107,87,.2);border:1px solid #ff6b57}
.bar-row{display:grid;grid-template-columns:minmax(96px,150px) 1fr 52px;gap:12px;align-items:center;margin-top:11px}
.bar{height:16px;border-radius:999px;background:rgba(255,255,255,.1);overflow:hidden}
.bar i{display:block;height:100%;border-radius:999px;background:linear-gradient(90deg,#e11d48,#ff6b57,#ffb199);transition:width .6s}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,177,153,.2);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block;color:#ffb199}.kpi span{color:#f0bda9;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.fix{padding:14px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #ffb199}
.fix.high{border-color:#e11d48}.fix.medium{border-color:#ff6b57}
.fix p{margin:6px 0;color:#ffd9cf;line-height:1.5}.fix .gain{color:#2dd4bf;font-weight:800}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,177,153,.3);background:#140709;color:#fff1ec;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#ff6b57,#e11d48);color:#fff;cursor:pointer;margin-top:12px}
.note{color:#e8a68f;font-size:14px;line-height:1.55;margin-top:18px}
.meta{display:flex;flex-wrap:wrap;gap:16px;color:#ffd9cf;margin-top:8px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1296</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<p class="note" data-i18n="selectshop" style="margin-top:14px"></p>
<div class="chips" id="chips"></div>
<div class="grid">
<section class="card"><h2 data-i18n="counter"></h2>
<div class="awning"></div>
<div class="window"><div class="shelves"><div class="shelf">▦</div><div class="shelf">▤</div><div class="shelf">▥</div><div class="shelf">▦</div><div class="shelf">▤</div></div>
<div class="counterbar"></div><div class="queue" id="queue"></div></div>
<div class="bigrow"><div><span class="big" id="health">–</span><span class="unit"> /100</span></div>
<div><span class="badge" id="status">–</span>
<p><span data-i18n="worstarea"></span>: <strong id="worst">–</strong></p></div></div>
<div class="meta"><span><span data-i18n="opmargin"></span>: <strong id="opmargin">–</strong></span>
<span><span data-i18n="conversion"></span>: <strong id="conversion">–</strong></span>
<span><span data-i18n="wait"></span>: <strong id="wait">–</strong></span>
<span><span data-i18n="stockdays"></span>: <strong id="stockdays">–</strong></span></div>
<h3 data-i18n="dimensions"></h3><div id="dims"></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="shops"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="avghealth"></span><b id="k-avg">–</b></div>
<div class="kpi"><span data-i18n="bottleneckcount"></span><b id="k-bottlenecks">–</b></div>
<div class="kpi"><span data-i18n="totalgain"></span><b id="k-gain">–</b></div></div>
<h2 data-i18n="bottlenecks"></h2><div id="fixes"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="diagnose"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Small Shop Consultant",subtitle:"Counter diagnosis for small shops: funnel, margin, fixed costs, stock, checkout service and loyalty graded 0–100, with bottlenecks ranked and a rough monthly gain estimate — local and private.",counter:"Counter diagnosis",selectshop:"Pick a shop to inspect its counter:",health:"Health",worstarea:"Weakest area",dimensions:"Area scores",indicators:"Indicators",shops:"Shops",avghealth:"Avg health",bottleneckcount:"Bottlenecks",totalgain:"Est. gain / month",bottlenecks:"Bottlenecks & fixes",estgain:"est. gain/month",try:"Diagnose your shops",tryhint:"Paste JSON like the example ({\"shops\":[...]}) with one month of numbers per shop and diagnose locally.",diagnose:"Diagnose",limits:"Honest limits: a local diagnostic from numbers you supply, with illustrative targets and rough gain estimates. It does not replace an accountant or a business consultant, and it is not financial advice.",healthy:"healthy",watch:"watch",strained:"strained",critical:"critical",funnel:"Sales funnel",margin:"Gross margin",costs:"Fixed costs",stock:"Stock",service:"Checkout service",loyalty:"Loyalty",raise_conversion:"Raise conversion: window offer, clearer prices, staff greeting in the first minute (+2pp conversion).",renegotiate_suppliers:"Renegotiate suppliers and reprice slow lines to lift gross margin by about 2 points.",cut_fixed_costs:"Cut fixed costs by ~5%: renegotiate rent/services, review shifts against footfall.",trim_slow_stock:"Trim slow stock, reorder best-sellers sooner and halve stockout lost sales.",speed_checkout:"Speed the checkout: second till at peak, card-first payment, queue triage.",build_loyalty:"Build loyalty: repeat-customer list, simple points or stamp card, win-back messages.",high:"high priority",medium:"medium priority",low:"low priority",ok:"Diagnosis updated.",err:"Invalid JSON or shop numbers.",opmargin:"Operating margin",conversion:"Conversion",wait:"Checkout wait",stockdays:"Stock days",priority:"priority"},
pt:{title:"Consultor de Pequenas Lojas",subtitle:"Diagnóstico do balcão para pequenas lojas: funil, margem, custos fixos, estoque, atendimento no caixa e fidelidade avaliados de 0–100, com gargalos ranqueados e estimativa aproximada de ganho mensal — local e privado.",counter:"Diagnóstico do balcão",selectshop:"Escolha uma loja para inspecionar o balcão:",health:"Saúde",worstarea:"Área mais fraca",dimensions:"Notas por área",indicators:"Indicadores",shops:"Lojas",avghealth:"Saúde média",bottleneckcount:"Gargalos",totalgain:"Ganho est. / mês",bottlenecks:"Gargalos e correções",estgain:"ganho est./mês",try:"Diagnostique suas lojas",tryhint:"Cole JSON como o exemplo ({\"shops\":[...]}) com um mês de números por loja e diagnostique localmente.",diagnose:"Diagnosticar",limits:"Limites honestos: diagnóstico local a partir dos números que você fornece, com metas ilustrativas e estimativas aproximadas de ganho. Não substitui contador nem consultor de negócios, e não é recomendação financeira.",healthy:"saudável",watch:"atenção",strained:"pressionada",critical:"crítica",funnel:"Funil de vendas",margin:"Margem bruta",costs:"Custos fixos",stock:"Estoque",service:"Atendimento no caixa",loyalty:"Fidelidade",raise_conversion:"Eleve a conversão: oferta na vitrine, preços claros, abordagem no primeiro minuto (+2 p.p. de conversão).",renegotiate_suppliers:"Renegocie fornecedores e reajuste linhas lentas para subir a margem bruta em cerca de 2 pontos.",cut_fixed_costs:"Corte ~5% dos custos fixos: renegocie aluguel/serviços e revise escalas pelo movimento.",trim_slow_stock:"Reduza estoque parado, reponha os campeões mais cedo e corte pela metade as vendas perdidas por falta.",speed_checkout:"Acelere o caixa: segundo caixa no pico, pagamento por cartão primeiro, triagem da fila.",build_loyalty:"Construa fidelidade: lista de clientes recorrentes, pontos ou cartão fidelidade simples, mensagens de retorno.",high:"prioridade alta",medium:"prioridade média",low:"prioridade baixa",ok:"Diagnóstico atualizado.",err:"JSON ou números da loja inválidos.",opmargin:"Margem operacional",conversion:"Conversão",wait:"Espera no caixa",stockdays:"Dias de estoque",priority:"prioridade"},
es:{title:"Consultor de Pequeñas Tiendas",subtitle:"Diagnóstico del mostrador para pequeñas tiendas: embudo, margen, costos fijos, stock, atención en caja y fidelidad calificados de 0–100, con cuellos de botella ordenados y una estimación aproximada de ganancia mensual — local y privado.",counter:"Diagnóstico del mostrador",selectshop:"Elige una tienda para inspeccionar su mostrador:",health:"Salud",worstarea:"Área más débil",dimensions:"Notas por área",indicators:"Indicadores",shops:"Tiendas",avghealth:"Salud media",bottleneckcount:"Cuellos de botella",totalgain:"Ganancia est. / mes",bottlenecks:"Cuellos de botella y soluciones",estgain:"ganancia est./mes",try:"Diagnostica tus tiendas",tryhint:"Pega JSON como el ejemplo ({\"shops\":[...]}) con un mes de números por tienda y diagnostica localmente.",diagnose:"Diagnosticar",limits:"Límites honestos: diagnóstico local a partir de los números que aportas, con metas ilustrativas y estimaciones aproximadas de ganancia. No sustituye a un contador ni a un consultor de negocios, y no es asesoramiento financiero.",healthy:"saludable",watch:"atención",strained:"presionada",critical:"crítica",funnel:"Embudo de ventas",margin:"Margen bruto",costs:"Costos fijos",stock:"Stock",service:"Atención en caja",loyalty:"Fidelidad",raise_conversion:"Sube la conversión: oferta en el escaparate, precios claros, saludo en el primer minuto (+2 p.p. de conversión).",renegotiate_suppliers:"Renegocia con proveedores y reajusta las líneas lentas para subir el margen bruto unos 2 puntos.",cut_fixed_costs:"Recorta ~5% de los costos fijos: renegocia alquiler/servicios y revisa turnos según el flujo.",trim_slow_stock:"Reduce el stock parado, repón los más vendidos antes y reduce a la mitad las ventas perdidas por faltantes.",speed_checkout:"Acelera la caja: segunda caja en hora punta, pago con tarjeta primero, triaje de la fila.",build_loyalty:"Construye fidelidad: lista de clientes recurrentes, puntos o tarjeta simple, mensajes de regreso.",high:"prioridad alta",medium:"prioridad media",low:"prioridad baja",ok:"Diagnóstico actualizado.",err:"JSON o números de la tienda no válidos.",opmargin:"Margen operativo",conversion:"Conversión",wait:"Espera en caja",stockdays:"Días de stock",priority:"prioridad"}};
let lang=localStorage.getItem("ara1296-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, sel=0;
const DIMS=["funnel","margin","costs","stock","service","loyalty"];
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang]; if(sel>=d.reports.length)sel=0;
 const r=d.reports[sel];
 document.getElementById("chips").innerHTML=d.reports.map((s,i)=>'<button class="chip'+(i===sel?" on":"")+'" data-shop="'+i+'">'+esc(s.name)+' <small>'+s.health.toFixed(1)+'</small></button>').join("");
 document.querySelectorAll("[data-shop]").forEach(b=>b.onclick=()=>{sel=+b.dataset.shop;render();});
 document.getElementById("health").textContent=r.health.toFixed(1);
 document.getElementById("status").textContent=t[r.status];
 document.getElementById("worst").textContent=t[r.worst_dimension];
 document.getElementById("opmargin").textContent=r.operating_margin_pct.toFixed(1)+"%";
 document.getElementById("conversion").textContent=r.conversion_pct+"%";
 document.getElementById("wait").textContent=r.checkout_wait_min+" min";
 document.getElementById("stockdays").textContent=r.stock_days;
 const q=Math.max(1,Math.min(9,Math.round(r.checkout_wait_min)));
 document.getElementById("queue").innerHTML=Array.from({length:q},()=>'<span class="dot"></span>').join("");
 document.getElementById("dims").innerHTML=DIMS.map(k=>'<div class="bar-row"><span>'+t[k]+'</span><div class="bar"><i style="width:'+r.dimensions[k]+'%"></i></div><strong>'+r.dimensions[k].toFixed(1)+'</strong></div>').join("");
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-avg").textContent=d.avg_health.toFixed(1);
 document.getElementById("k-bottlenecks").textContent=d.bottleneck_total;
 document.getElementById("k-gain").textContent=d.total_estimated_gain_month.toFixed(0);
 document.getElementById("fixes").innerHTML=r.bottlenecks.length?r.bottlenecks.map(b=>'<div class="fix '+b.priority+'"><strong>'+t[b.dimension]+' · '+b.score.toFixed(1)+' · '+t[b.priority]+'</strong><p>'+t[b.suggestion]+'</p><span class="gain">+'+b.estimated_gain_month.toFixed(2)+' '+t.estgain+'</span></div>').join(""):'<div class="fix"><strong>'+t.healthy+'</strong></div>';}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1296-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/diagnose",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({shops:[{name:"Corner Bakery",monthly_revenue:48200,gross_margin_pct:38,fixed_costs:13900,visitors_month:9200,conversion_pct:34,avg_ticket:15.4,stock_days:18,stockout_pct:2,checkout_wait_min:4,staff:6,return_pct:1,repeat_pct:46}]},null,2);
apply();
</script></body></html>`
