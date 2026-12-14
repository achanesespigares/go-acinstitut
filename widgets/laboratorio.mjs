// laboratorio.mjs · el laboratorio de Go (AC Institut · anywidget)
// El lector escribe un programa (o elige uno del libro) y pulsa Ejecutar. Todo pasa en su navegador,
// en un Web Worker (lab/navegador/trabajador.mjs): el instrumentador le pone un aviso antes de cada
// instrucción, el compilador y el enlazador de Go (en WebAssembly) lo compilan, y se ejecuta con un
// reloj de mentira. Con lo que escribe se monta una traza como las del libro (lab/traza.mjs) y se
// dibuja con el mismo visualizador de los capítulos (traza-go.mjs). Si no compila, se compila sin
// los avisos, para que los errores sean los de Go.
// Todo lo que carga está en /lab/ (el despliegue lo copia ahí: MyST publica los widgets con otro nombre).
// Al Go Playground solo se va si el lector pulsa «Ábrelo en el Go Playground».
const PLAY = "https://play.golang.org";
const LAB = "/lab/";
const LIMITE = 10000;   // ms que puede tardar un programa en ejecutarse, de verdad
const ESTILOS = `
.lab{ --acento:#7A1F36; --fila:#D4D4D4; --fondo:#F4F4F4; --banda:#6B6B6B; --tinta:#111;
  --titulo:"Montserrat","Helvetica Neue",Arial,sans-serif; --texto:"Arimo","Liberation Sans",Arial,sans-serif;
  --mono:"IBM Plex Mono",ui-monospace,Menlo,monospace; font:400 15px/1.55 var(--texto); color:var(--tinta);
  display:flex; flex-direction:column; gap:12px; margin:1.25rem 0; }
.lab *{ box-sizing:border-box; min-width:0; }
.lab-caja{ border:2px solid var(--tinta); background:#fff; }
.lab-barra{ background:var(--tinta); color:#fff; padding:6px 12px; font:600 10.5px/1.2 var(--titulo); letter-spacing:.12em;
  text-transform:uppercase; display:flex; justify-content:space-between; gap:4px 8px; flex-wrap:wrap; align-items:center; }
.lab-barra select{ font:500 12.5px/1.2 var(--texto); letter-spacing:0; text-transform:none; max-width:100%; padding:3px 4px; border-radius:4px; border:0; }
.lab-ed{ display:flex; background:var(--fondo); font:400 14px/1.6 var(--mono); }
.lab-num{ margin:0; padding:8px 10px 8px 6px; text-align:right; color:#9A9A9A; user-select:none; white-space:pre; border-right:1px solid var(--fila); }
.lab-ed textarea{ flex:1; border:0; outline:0; resize:none; background:transparent; font:inherit; color:inherit; padding:8px 12px;
  white-space:pre; overflow-x:auto; overflow-y:hidden; tab-size:4; -moz-tab-size:4; min-height:12em; }
.lab-ed:focus-within{ box-shadow:inset 0 0 0 2px var(--acento); }
.lab-mandos{ display:flex; flex-wrap:wrap; gap:8px; align-items:center; }
.lab-mandos button{ font:600 13px/1 var(--titulo); padding:9px 14px; border-radius:6px; border:1.5px solid var(--acento); background:#fff; color:var(--acento); cursor:pointer; }
.lab-mandos button.pri{ background:var(--acento); color:#fff; }
.lab-mandos button:disabled{ opacity:.45; cursor:default; }
.lab-mandos a{ font:500 13px/1.3 var(--texto); color:var(--acento); }
.lab-estado{ margin:0; color:var(--banda); font-size:14px; min-height:1.4em; }
.lab-estado.mal{ color:var(--acento); }
.lab-nota{ margin:0; font-size:13.5px; color:var(--banda); border-left:3px solid var(--fila); padding-left:10px; }
pre.lab-term{ margin:0; padding:10px 12px; font:400 13px/1.4 var(--mono); background:#1B1B1B; color:#EDEDED; overflow-x:auto; white-space:pre; }
`;
const esc = s => String(s).replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
const NUEVO = 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("Hola, laboratorio")\n}\n';

// el trabajador: uno para toda la página; si un programa no acaba, se para y se crea otro
let trab = null, pide = 0;
const espera = new Map();
let alAviso = () => {};
function trabajador() {
  if (trab) return trab;
  trab = new Promise((bien, mal) => {
    const w = new Worker(LAB + "trabajador.mjs", { type: "module" });
    w.onmessage = ({ data: m }) => {
      if (m.tipo === "listo") bien(w);
      else if (m.tipo === "aviso") alAviso(m);
      else if (espera.has(m.id)) { const [ok, ko] = espera.get(m.id); espera.delete(m.id); m.tipo === "error" ? ko(new Error(m.mensaje)) : ok(m); }
    };
    w.onerror = e => { e.preventDefault(); mal(new Error(e.message || "el laboratorio no ha podido arrancar")); trab = null; };
  });
  return trab;
}
function para() {
  if (trab) trab.then(w => w.terminate()).catch(() => {});
  trab = null;
  for (const [, ko] of espera.values()) ko(new Error("parado"));
  espera.clear();
}
async function manda(tipo, codigo) {
  const w = await trabajador(), id = ++pide;
  return new Promise((ok, ko) => { espera.set(id, [ok, ko]); w.postMessage({ id, tipo, codigo }); });
}

async function render({ model, el }) {
  const C = model.get("config") || {};
  el.innerHTML = "<style>" + ESTILOS + `</style><div class="lab">
    <div class="lab-caja"><div class="lab-barra"><span>Tu programa · Go</span><select aria-label="Ejemplos del libro"></select></div>
      <div class="lab-ed"><pre class="lab-num" aria-hidden="true"></pre><textarea spellcheck="false" autocapitalize="off" autocomplete="off" aria-label="Programa de Go"></textarea></div></div>
    <div class="lab-mandos"><button class="pri ejecuta">Ejecutar ▶</button><button class="formatea">Formatear</button><button class="vuelve">Volver al ejemplo</button>
      <a class="abre" href="https://go.dev/play/" target="_blank" rel="noopener">Ábrelo en el Go Playground</a></div>
    <p class="lab-estado" aria-live="polite"></p>
    <div class="lab-sale"></div>
    <p class="lab-nota lab-conf"></p></div>`;
  const q = s => el.querySelector(s), ta = q("textarea"), sel = q("select"), estado = q(".lab-estado"), sale = q(".lab-sale");
  const [{ dibuja }, { traza, sinCompilar }, E, conf, ver] = await Promise.all([
    import(LAB + "traza-go.mjs"), import(LAB + "traza.mjs"),
    fetch(LAB + "ejemplos.json").then(r => r.json()), fetch(LAB + "conformidad.json").then(r => r.json()).catch(() => null),
    fetch(LAB + "version.json").then(r => r.json()).catch(() => ({}))]);
  const porId = new Map();
  sel.innerHTML = '<option value="">Un programa nuevo</option>' + E.capitulos.map(c => '<optgroup label="' + esc(+c.capitulo + " · " + c.titulo) + '">' +
    c.ejemplos.map((x, i) => { porId.set(x.id, x); return '<option value="' + x.id + '">' + esc((x.titulo || "Ejemplo " + (i + 1)) + (x.compila ? "" : " (no compila)")) + "</option>"; }).join("") + "</optgroup>").join("");
  if (conf) q(".lab-conf").innerHTML = "Comprobado con los " + conf.programas + " programas del libro que el laboratorio puede ejecutar: de los " + conf.ejecutan +
    " que compilan, la salida, cómo acaban y el reloj salen igual que en los capítulos en " + Math.min(conf.salidaIgual, conf.finIgual, conf.relojIgual) +
    ", y los pasos, idénticos en " + conf.pasosIguales + " (en los demás, sobre todo, las goroutines se turnan en otro orden; el capítulo 21 cuenta por qué). De los " +
    conf.noCompilan + " que no compilan, los errores salen igual en " + conf.erroresIguales + ".";

  const guarda = (k, v) => { try { localStorage.setItem(k, v); } catch (e) { /* sin almacenamiento */ } };
  const lee = k => { try { return localStorage.getItem(k); } catch (e) { return null; } };
  const ajusta = () => {
    const n = ta.value.split("\n").length;
    q(".lab-num").textContent = Array.from({ length: n }, (_, i) => i + 1).join("\n");
    ta.style.height = "auto"; ta.style.height = ta.scrollHeight + "px";
  };
  const pon = (codigo, id) => { ta.value = codigo; sel.value = id || ""; ajusta(); guarda("lab-go-codigo", codigo); guarda("lab-go-ejemplo", id || ""); };
  const inicial = C.ejemplo && porId.get(C.ejemplo);
  const guardado = lee("lab-go-codigo");
  if (guardado !== null) pon(guardado, porId.has(lee("lab-go-ejemplo")) ? lee("lab-go-ejemplo") : "");
  else pon(inicial ? inicial.codigo : NUEVO, inicial ? inicial.id : "");

  sel.addEventListener("change", () => { const x = porId.get(sel.value); pon(x ? x.codigo : NUEVO, sel.value); sale.innerHTML = ""; estado.textContent = ""; });
  q(".vuelve").addEventListener("click", () => { const x = porId.get(sel.value); pon(x ? x.codigo : NUEVO, sel.value); });
  ta.addEventListener("input", () => { ajusta(); guarda("lab-go-codigo", ta.value); });
  ta.addEventListener("keydown", ev => {
    if (ev.key !== "Tab" || ev.shiftKey || ev.ctrlKey || ev.metaKey || ev.altKey) return;
    ev.preventDefault();
    const a = ta.selectionStart, b = ta.selectionEnd;
    ta.value = ta.value.slice(0, a) + "\t" + ta.value.slice(b);
    ta.selectionStart = ta.selectionEnd = a + 1; ajusta(); guarda("lab-go-codigo", ta.value);
  });
  window.addEventListener("resize", ajusta);

  const mandos = [...el.querySelectorAll(".lab-mandos button")];
  const ocupado = si => mandos.forEach(b => { b.disabled = si; });
  const dice = (t, mal) => { estado.textContent = t; estado.classList.toggle("mal", !!mal); };
  const MB = n => (n / 1048576).toFixed(n < 10485760 ? 1 : 0).replace(".", ",");
  const FASES = { compilando: "Compilando…", enlazando: "Enlazando…", ejecutando: "Ejecutando…", preparando: "Preparando el compilador…" };
  let reloj = null;
  alAviso = m => {
    // (el total, de version.json: al principio el trabajador aún no sabe lo que pesa cada archivo)
    const total = ver.descarga || m.total;
    if (m.fase === "descargando") dice("Descargando Go a tu navegador (" + MB(Math.min(m.cargado, total)) + " de " + MB(total) + " MB). Solo la primera vez…");
    else if (FASES[m.fase]) dice(FASES[m.fase]);
    if (m.fase === "ejecutando" && !reloj) reloj = setTimeout(para, LIMITE);
  };
  const etiqueta = "Go " + (ver.go || "").replace(/^go/, "") + " · en tu navegador";

  q(".ejecuta").addEventListener("click", async () => {
    const codigo = ta.value, x = porId.get(sel.value);
    ocupado(true); sale.innerHTML = ""; dice("Preparando…");
    try {
      const { res, conAvisos } = await manda("ejecuta", codigo);
      const config = { titulo: x ? x.titulo : "Tu programa", etiqueta, traduce: E.traduce };
      if (res.Errors) { dice(""); dibuja(sale, config, sinCompilar(codigo, res.Errors)); return; }
      if (!conAvisos) {
        dice("El laboratorio no ha sabido ponerle los avisos a este programa, así que no hay pasos. Esto es lo que escribe:", true);
        sale.innerHTML = '<pre class="lab-term">' + esc((res.Events || []).map(e => e.Message).join("")) + "</pre>";
        return;
      }
      const D = traza(codigo, res);
      dice(D.cortado ? "Tiene más de 3000 pasos: se dibujan los 3000 primeros, y la salida entera." : res.Cortada ? "Escribe demasiado: se ha guardado el primer par de megas." : "");
      dibuja(sale, config, D);
    } catch (e) {
      if (e.message === "parado") dice("Lo he parado: llevaba más de " + LIMITE / 1000 + " segundos de verdad sin acabar. ¿Hay un bucle que no termina? Los avisos del laboratorio también lo hacen más lento: prueba con menos vueltas.", true);
      else dice("El laboratorio no ha podido ejecutarlo (" + e.message + "). Prueba a recargar la página, o ábrelo en el Go Playground con el enlace.", true);
    } finally { clearTimeout(reloj); reloj = null; ocupado(false); }
  });

  q(".formatea").addEventListener("click", async () => {
    ocupado(true); dice("Formateando…");
    try {
      const r = await manda("formatea", ta.value);
      if (r.error) dice("No se puede formatear: " + r.error.replace(/^(\d+):(\d+):/, "línea $1, columna $2:"), true);
      else { pon(r.codigo, sel.value); dice("Formateado, como lo deja gofmt."); }
    } catch (e) { dice("No se ha podido formatear (" + e.message + ").", true); }
    finally { ocupado(false); }
  });

  // el enlace guarda el programa en el Playground (/share) y lo abre allí
  q(".abre").addEventListener("click", async ev => {
    ev.preventDefault();
    const w = window.open("about:blank", "_blank");
    try {
      const id = (await (await fetch(PLAY + "/share", { method: "POST", body: ta.value })).text()).trim();
      if (!/^[\w-]+$/.test(id)) throw new Error(id);
      if (w) w.location = "https://go.dev/play/p/" + id; else location.href = "https://go.dev/play/p/" + id;
    } catch (e) { if (w) w.close(); dice("No se ha podido abrir en el Go Playground (" + e.message + ").", true); }
  });
}

export default { render };
