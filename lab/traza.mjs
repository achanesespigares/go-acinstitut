// traza.mjs · de lo que escribe el programa a una traza del libro (AC Institut)
//
// El laboratorio ejecuta el programa del lector con un aviso antes de cada instrucción
// (lab/instrumenta). Cada aviso escribe, entre los bytes 0x1E y 0x1F, una foto de las goroutines:
//   id,estado,función@línea;función@línea|id,estado,…   (la primera, la que está en marcha)
// Lo escrito llega en eventos {Message, Kind, Delay}, con el reloj de mentira (Delay, en
// nanosegundos, desde el evento anterior que adelantó el reloj): la forma del /compile del Go
// Playground, que es la que da lab/navegador/obrador.mjs.
// Aquí se convierte todo en lo mismo que escribe herramientas/trazar.py: codigo, compilacion,
// ejecucion, fin y pasos (cada uno con g, linea, reloj, goroutines y escribe). Sin variables: los
// avisos no miran dentro de la memoria.

const ESPERAS = [
  [/^chan receive/, "recibir"], [/^chan send/, "entregar"], [/^select/, "select"], [/^sleep$/, "duerme"],
  [/WaitGroup\.Wait$/, "grupo"], [/Mutex\.(R?Lock)$/, "candado"], [/Cond\.Wait$/, "aviso"],
];

// los errores del compilador, con el nombre de archivo del libro (programa.go)
export function piezasDe(texto) {
  const piezas = [];
  const mensajes = texto.replace(/(^|\n|\s|\()(\.\/)?prog\.go:/g, "$1./programa.go:");
  for (const l of mensajes.split("\n")) {
    const m = l.match(/^\.\/programa\.go:(\d+):(\d+): (.*)$/);
    if (m) piezas.push({ linea: +m[1], col: +m[2], mensaje: m[3] });
  }
  return { mensajes, piezas };
}

export function sinCompilar(codigo, errores) {
  const { mensajes, piezas } = piezasDe(errores);
  return { codigo, compilacion: { orden: "go run programa.go", mensajes, piezas, ok: false } };
}

export function traza(codigo, respuesta) {
  const lineas = codigo.split("\n");
  const fotos = [];            // {reloj, escribe, gs}
  let salida = "", errores = "", reloj = 0, pend = "", cortado = false;
  for (const e of respuesta.Events || []) {
    reloj += (e.Delay || 0) / 1e6;
    if (e.Kind === "stderr") { errores += e.Message; continue; }
    const partes = e.Message.split(/\x1e|\x1f/);
    // partes: texto, foto, texto, foto, … (los avisos no se cortan: cada uno es una sola escritura)
    partes.forEach((t, i) => {
      if (i % 2 === 0) { pend += t; salida += t; return; }
      if (t === "!") { cortado = true; return; }
      const marca = /^[hrf]/.test(t) ? t[0] : "", gs = (marca ? t.slice(1) : t).split("|").map(leeG);
      fotos.push({ reloj, escribe: pend, gs, marca });
      pend = "";
    });
  }

  // los bucles «for … range» sobre un iterador (capítulo 13): su cuerpo es una función (main-range1).
  // Como en el libro, ahí no hay paso en la cabecera, sino en la llave de cierre del cuerpo; en los
  // demás bucles, al revés
  const deIterador = new Set(), rango = g => /-range\d+$/.test((g.marcos[0] || {}).fn || "");
  fotos.forEach(f => { if (f.marca === "h" && rango(f.gs[0])) deIterador.add(f.gs[0].marcos[0].linea); });
  for (let i = 0, guarda = ""; i < fotos.length; i++) {
    const f = fotos[i], yo = f.gs[0];
    f.escribe = guarda + f.escribe; guarda = "";
    const fuera = f.marca === "h" ? rango(yo) : f.marca === "r" ? !rango(yo) : f.marca === "f" ? deIterador.has(yo.marcos[0].linea) : false;
    if (fuera) { guarda = f.escribe; fotos.splice(i--, 1); if (i + 1 >= fotos.length) pend = guarda + pend; }
  }

  // los nombres, como en el libro: por la función con la que empieza cada goroutine
  // (main; cocinar, cocinar 2…; las funciones sin nombre, goroutine 1, goroutine 2…)
  const base = new Map(), visto = new Set();
  for (const f of fotos) {
    visto.add(f.gs[0].id);
    for (const g of f.gs) {
      if (g.id === 1) { base.set(1, "main"); continue; }
      if (/cleanup/i.test(g.creador || "")) { base.set(g.id, "limpiezas"); continue; }
      const fondo = g.marcos[g.marcos.length - 1];
      if (!fondo) continue;
      const nombre = /\.gowrap\d+$/.test(fondo.fn) ? llamada(lineas[fondo.linea - 1]) : fondo.fn;
      if (nombre && (!base.has(g.id) || /^\?/.test(base.get(g.id)))) base.set(g.id, nombre);
    }
  }
  const nombres = new Map(), cuenta = new Map();
  [...base.keys()].sort((a, b) => a - b).forEach(id => {
    let b = base.get(id);
    if (id === 1) { nombres.set(id, "main"); return; }
    if (/\.func\d+$/.test(b) || /^\?/.test(b)) b = "goroutine";
    if (b === "limpiezas") { nombres.set(id, b); return; }
    const n = (cuenta.get(b) || 0) + 1; cuenta.set(b, n);
    nombres.set(id, b === "goroutine" ? "goroutine " + n : n === 1 ? b : b + " " + n);
  });

  const arrancada = new Set();
  const pasos0 = fotos.map(f => {
    arrancada.add(f.gs[0].id);
    const gs = f.gs.slice().sort((a, b) => a.id - b.id).map(g => {
      const o = { id: g.id, nombre: nombres.get(g.id) || "goroutine", estado: "lista", pila: [] };
      if (g === f.gs[0]) o.estado = "marcha";
      else if (g.estado !== "runnable" && g.estado !== "running") {
        o.estado = "espera";
        const x = ESPERAS.find(([re]) => re.test(g.estado));
        if (x) o.espera = x[1];
      }
      if (arrancada.has(g.id) || o.estado === "espera")
        o.pila = g.marcos.filter(m => !/\.gowrap\d+$/.test(m.fn)).map(m => ({ funcion: m.fn, linea: m.linea, variables: [] }));
      return o;
    });
    const yo = f.gs[0], p = { g: yo.id, linea: yo.marcos[0].linea, goroutines: gs };
    if (f.reloj) p.reloj = Math.round(f.reloj);
    if (f.escribe) p.escribe = f.escribe;
    return p;
  });

  // la vuelta de una llamada: cuando una función acaba, Delve se para otra vez en la línea que la
  // llamó, antes de seguir («vuelve»). Aquí no hay aviso ahí: se añade el paso, con la pila de antes
  // sin los marcos que se han ido
  const pasos = [], antes = new Map();
  for (const p of pasos0) {
    const yo = p.goroutines.find(g => g.id === p.g), a = antes.get(p.g);
    if (a && yo.pila.length < a.length && yo.pila.length > 0) {
      const quedan = a.slice(a.length - yo.pila.length);
      const igual = quedan.every((m, i) => m.funcion === yo.pila[i].funcion);
      // (si la línea que llamó no tiene nada más que hacer, Delve ya no se para en ella)
      const corto = a[0].funcion.replace(/\[[^\]]*\]/g, "").split(".").pop().replace(/\W/g, ""), sola = new RegExp("^\\s*(?:[\\w.]+\\.)?" + corto + "\\(.*\\)\\s*$").test(lineas[quedan[0].linea - 1] || "");
      if (igual && !sola && quedan[0].linea !== yo.pila[0].linea && !/-range\d+$/.test(a[0].funcion)) {
        const v = { g: p.g, linea: quedan[0].linea, goroutines: p.goroutines.map(g => g.id === p.g ? { ...g, pila: quedan.map(m => ({ ...m })) } : g), vuelve: true };
        if (p.reloj) v.reloj = p.reloj;
        pasos.push(v);
      }
    }
    antes.set(p.g, yo.pila);
    pasos.push(p);
  }

  const status = respuesta.Status || 0;
  const motivo = /fatal error: all goroutines are asleep - deadlock!/.test(errores) ? "atasco"
    : status && /(^|\n)(panic: |fatal error: |\[signal )/.test(errores) ? "panico" : "acaba";
  const fin = { motivo, codigo: status };
  if (Math.round(reloj)) fin.reloj = Math.round(reloj);
  if (pend) fin.escribe = pend;
  // en el laboratorio el programa se llama prog.go; en el libro, programa.go
  errores = errores.replace(/\/tmp\/sandbox\d*\/prog\.go:/g, "/tmp/programa.go:").replace(/\S*\/prog\.go:/g, "programa.go:");
  return {
    codigo, compilacion: { orden: "go run programa.go", mensajes: "", piezas: [], ok: true },
    ejecucion: { salida: salida + errores, codigo_salida: status }, cortado, fin, pasos,
  };
}

function leeG(t) {
  const [id, estado, marcos, creador] = t.split(",");
  return {
    id: +id, estado, creador,
    marcos: (marcos || "").split(";").filter(Boolean).map(m => { const i = m.lastIndexOf("@"); return { fn: nombreFn(m.slice(0, i)), linea: +m.slice(i + 1) }; }),
  };
}

// como en las trazas del libro: lo que calcula las variables del paquete es main.init; las
// funciones init del programa (init.0, init.1…), init
const nombreFn = f => f === "init" ? "main.init" : /^init\.\d+$/.test(f) ? "init" : f;

// la función de un «go f(x)» (o «go s.f(x)»), para nombrar una goroutine que aún no ha empezado
function llamada(linea) {
  const m = (linea || "").match(/\bgo\s+(?:[\w.]*\.)?(\w+)\s*[(\[]/);
  if (m) return m[1];
  return /\bgo\s+func\b/.test(linea || "") ? "?func" : "?";
}
