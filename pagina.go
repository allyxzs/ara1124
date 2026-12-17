package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1124 — Anxiety Plan</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 8% -12%,#123a6e,transparent),radial-gradient(860px 560px at 108% 112%,#5b1e46,transparent),#0a0f24;color:#f2f4ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbeafe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#38bdf8,#f472b6);color:#160a24}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;background:linear-gradient(90deg,#7dd3fc,#f9a8d4);-webkit-background-clip:text;background-clip:text;color:transparent}
.sub{color:#b9c4e8;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4);margin-top:18px}
#bridge{width:100%;height:auto;display:block}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:22px;padding:16px}
.kpi b{font-size:34px;display:block;background:linear-gradient(90deg,#7dd3fc,#f9a8d4);-webkit-background-clip:text;background-clip:text;color:transparent}
.kpi span{color:#aebbe4;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.step{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:18px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #38bdf8;max-width:100%}
.step.done{border-color:#f472b6;opacity:.85}.step.jump{border-color:#fbbf24}
.badge{border-radius:999px;padding:4px 12px;font-size:12px;font-weight:800;background:rgba(56,189,248,.2);color:#bae6fd;white-space:nowrap}
.badge.pink{background:rgba(244,114,182,.22);color:#fbcfe8}.badge.amber{background:rgba(251,191,36,.22);color:#fde68a}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#070b1c;color:#f2f4ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#38bdf8,#f472b6);color:#160a24;cursor:pointer;margin-top:12px}
.note{color:#aebbe4;font-size:14px;line-height:1.6}
.crisis{border:1px solid rgba(244,114,182,.65);background:rgba(244,114,182,.1)}
.crisis p{line-height:1.65;margin:8px 0}
@media(max-width:640px){.step{margin-left:0!important}}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1124</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="bridge"></h2><svg id="bridge" viewBox="0 0 920 380" role="img" aria-label="Gradual bridge"></svg>
<p class="note" data-i18n="bridgenote"></p>
<div class="kpis">
<div class="kpi"><span data-i18n="progress"></span><b id="k-progress">–</b></div>
<div class="kpi"><span data-i18n="nextstep"></span><b id="k-next" style="font-size:20px;line-height:1.25">–</b></div>
<div class="kpi"><span data-i18n="sessions"></span><b id="k-sessions">–</b></div>
<div class="kpi"><span data-i18n="support"></span><b id="k-support">–</b></div>
<div class="kpi"><span data-i18n="jumps"></span><b id="k-jumps">–</b></div></div></section>
<section class="card"><h2 data-i18n="steps"></h2><div id="steps"></div><p class="note" data-i18n="pause"></p></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="organize"></button>
<p id="msg" class="note"></p></section>
<section class="card crisis"><p data-i18n="limits"></p><p><strong data-i18n="crisis"></strong></p></section>
</div>
<script>
const I18N={
en:{title:"Anxiety Plan",subtitle:"A gradual bridge for steps you write yourself: ordered from lightest to hardest by your own perceived difficulty, with big jumps flagged — private and offline.",bridge:"Your gradual bridge",bridgenote:"Each plank is one of your steps; height = perceived difficulty (1–10). Pink = done, blue = to do, amber = big jump (gap of 3+ from the previous step).",progress:"Progress",nextstep:"Next step",sessions:"Weekly sessions (remaining)",support:"Steps with support",jumps:"Big jumps",steps:"Steps, lightest first",done:"done",todo:"to do",bigjump:"big jump",nosupport:"no support noted",perweek:"×/week",try:"Organize your own steps",tryhint:"Paste JSON like the example ({\"steps\":[...]}) with your own title, difficulty 1–10, support, weekly_frequency, done and note. Nothing leaves this machine.",organize:"Organize",limits:"Honest limits: this is only personal organization of steps defined by you. It is NOT a clinical exposure prescription, it does NOT diagnose, and it does NOT replace a mental-health professional. Exposure or facing steps should be defined with professional guidance. No outcome is promised.",crisis:"You may pause or adjust your plan at any time. In crisis, or if you might harm yourself or others, seek professional help, a trusted person and your local emergency service immediately — in Brazil, CVV 188 is free, 24 hours.",pause:"Pausing is allowed: adjust difficulty, frequency or support whenever you need, ideally talking it through with a professional.",ok:"Plan updated.",err:"Invalid JSON or steps (difficulty must be 1–10).",alldone:"All steps done"},
pt:{title:"Plano de Ansiedade",subtitle:"Uma ponte gradual para passos que você mesmo escreve: ordenados do mais leve ao mais difícil pela sua dificuldade percebida, com saltos grandes sinalizados — privado e offline.",bridge:"Sua ponte gradual",bridgenote:"Cada tábua é um passo seu; a altura é a dificuldade percebida (1–10). Rosa = feito, azul = a fazer, âmbar = salto grande (diferença de 3+ do passo anterior).",progress:"Progresso",nextstep:"Próximo passo",sessions:"Sessões semanais (restantes)",support:"Passos com apoio",jumps:"Saltos grandes",steps:"Passos, do mais leve ao mais difícil",done:"feito",todo:"a fazer",bigjump:"salto grande",nosupport:"sem apoio anotado",perweek:"×/semana",try:"Organize seus próprios passos",tryhint:"Cole JSON como o exemplo ({\"steps\":[...]}) com seu título, dificuldade 1–10, apoio, weekly_frequency, feito e nota. Nada sai desta máquina.",organize:"Organizar",limits:"Limites honestos: isto é só organização pessoal de passos definidos por você. NÃO é prescrição clínica de exposição, NÃO diagnostica e NÃO substitui profissional de saúde mental. Passos de exposição/enfrentamento devem ser definidos com orientação profissional. Nenhum resultado é prometido.",crisis:"Você pode pausar ou ajustar o plano a qualquer momento. Em crise, ou com risco de se machucar ou machucar outros, procure ajuda profissional, uma pessoa de confiança e o serviço de emergência local imediatamente — no Brasil, o CVV 188 é gratuito, 24 horas.",pause:"Pausar é permitido: ajuste dificuldade, frequência ou apoio quando precisar, de preferência conversando com um profissional.",ok:"Plano atualizado.",err:"JSON ou passos inválidos (dificuldade deve ser 1–10).",alldone:"Todos os passos feitos"},
es:{title:"Plan de Ansiedad",subtitle:"Un puente gradual para pasos que escribes tú: ordenados del más ligero al más difícil según tu dificultad percibida, con saltos grandes señalados — privado y sin conexión.",bridge:"Tu puente gradual",bridgenote:"Cada tablón es un paso tuyo; la altura es la dificultad percibida (1–10). Rosa = hecho, azul = por hacer, ámbar = salto grande (diferencia de 3+ respecto al paso anterior).",progress:"Progreso",nextstep:"Siguiente paso",sessions:"Sesiones semanales (restantes)",support:"Pasos con apoyo",jumps:"Saltos grandes",steps:"Pasos, del más ligero al más difícil",done:"hecho",todo:"por hacer",bigjump:"salto grande",nosupport:"sin apoyo anotado",perweek:"×/semana",try:"Organiza tus propios pasos",tryhint:"Pega JSON como el ejemplo ({\"steps\":[...]}) con tu título, dificultad 1–10, apoyo, weekly_frequency, hecho y nota. Nada sale de esta máquina.",organize:"Organizar",limits:"Límites honestos: esto es solo organización personal de pasos definidos por ti. NO es una prescripción clínica de exposición, NO diagnostica y NO sustituye a un profesional de salud mental. Los pasos de exposición/afrontamiento deben definirse con orientación profesional. No se promete ningún resultado.",crisis:"Puedes pausar o ajustar tu plan en cualquier momento. En crisis, o si podrías dañarte o dañar a otros, busca ayuda profesional, una persona de confianza y el servicio de emergencia local de inmediato — en Brasil, CVV 188 es gratuito, 24 horas.",pause:"Pausar está permitido: ajusta dificultad, frecuencia o apoyo cuando lo necesites, idealmente hablándolo con un profesional.",ok:"Plan actualizado.",err:"JSON o pasos no válidos (la dificultad debe ser 1–10).",alldone:"Todos los pasos hechos"}};
let lang=localStorage.getItem("ara1124-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const esc=s=>String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function bridge(d){const n=d.steps.length;let s='<defs><linearGradient id="bg" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="#38bdf8"/><stop offset="1" stop-color="#f472b6"/></linearGradient></defs>';
 s+='<path d="M60 320 Q460 10 860 320" fill="none" stroke="url(#bg)" stroke-width="9" stroke-linecap="round"/>';
 s+='<line x1="30" y1="348" x2="890" y2="348" stroke="#38bdf8" stroke-width="3" opacity="0.5"/>';
 d.steps.forEach((st,i)=>{const t=n>1?0.08+0.84*i/(n-1):0.5;
  const x=(1-t)*(1-t)*60+2*(1-t)*t*460+t*t*860, y=(1-t)*(1-t)*320+2*(1-t)*t*10+t*t*320;
  const h=22+st.difficulty*9, col=st.big_jump?"#fbbf24":(st.done?"#f472b6":"#38bdf8");
  s+='<line x1="'+x+'" y1="348" x2="'+x+'" y2="'+y+'" stroke="#93c5fd" stroke-width="2" opacity="0.4"/>';
  s+='<rect x="'+(x-32)+'" y="'+(y-h)+'" width="64" height="'+h+'" rx="9" fill="'+col+'"/>';
  s+='<text x="'+x+'" y="'+(y-h-10)+'" text-anchor="middle" font-family="monospace" font-size="19" font-weight="700" fill="#fff">'+st.difficulty+'</text>';});
 return s;}
function render(){const d=data,t=I18N[lang];
 document.getElementById("bridge").innerHTML=bridge(d);
 document.getElementById("k-progress").textContent=d.progress_percent+"%";
 document.getElementById("k-next").textContent=d.next_step?d.next_step+" ("+d.next_difficulty+"/10)":t.alldone;
 document.getElementById("k-sessions").textContent=d.weekly_sessions_remaining+" / "+d.weekly_sessions_total;
 document.getElementById("k-support").textContent=d.support_percent+"%";
 document.getElementById("k-jumps").textContent=d.big_jumps.length;
 document.getElementById("steps").innerHTML=d.steps.map(st=>
  '<div class="step '+(st.done?"done":"")+(st.big_jump?" jump":"")+'" style="margin-left:'+((st.difficulty-1)*3.2)+'%">'+
  '<strong>'+st.position+'. '+esc(st.title)+'</strong><span>'+
  '<span class="badge">'+st.difficulty+'/10</span> '+
  '<span class="badge '+(st.done?"pink":"")+'">'+(st.done?t.done:t.todo)+'</span> '+
  (st.big_jump?'<span class="badge amber">⚠ '+t.bigjump+' +'+st.gap_from_previous+'</span> ':'')+
  '<span class="badge">'+st.weekly_frequency+t.perweek+'</span> '+
  '<span class="badge">'+esc(st.support||t.nosupport)+'</span></span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1124-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({steps:[{title:"Look at the bus route map at home",difficulty:2,support:"Sister by phone",weekly_frequency:3,done:true,note:"Felt manageable"},{title:"Wait at the stop for five minutes",difficulty:4,support:"Friend Ana",weekly_frequency:2,done:false,note:"Can leave anytime"}]},null,2);
apply();
</script></body></html>`
