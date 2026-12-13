// traza-go.mjs · el visualizador de Go (AC Institut · anywidget)
// Enseña un programa de Go línea a línea, con la memoria a la vista. Si el programa hace varias cosas
// a la vez, cada goroutine tiene su carril: qué hace, qué guarda y a qué espera.
// Todo sale de datos/trazas/NOMBRE.json, que escribe herramientas/trazar.py con Go y Delve:
// el visualizador no calcula nada, solo lo cuenta.
const ESTILOS = `
.tc{ --acento:#7A1F36; --suave:#F6F0EE; --oscuro:#5A1628; --banda:#6B6B6B; --filete:#9A9A9A; --fila:#D4D4D4;
  --fondo:#F4F4F4; --sub:#333; --tinta:#111; --si:#2D5A48; --sisuave:#E6EFEA; --monton:#1E4A6B; --montonsuave:#E8EFF5;
  --titulo:"Montserrat","Helvetica Neue",Arial,sans-serif; --texto:"Arimo","Liberation Sans",Arial,sans-serif;
  --mono:"IBM Plex Mono",ui-monospace,Menlo,monospace;
  font:400 15px/1.55 var(--texto); color:var(--tinta); background:#fff; display:flex; flex-direction:column; gap:16px;
  padding:16px; border:1px solid var(--fila); border-radius:10px; margin:1.25rem 0; }
.tc *{ box-sizing:border-box; min-width:0; }
.tc p{ margin:0; }
.tc-cab{ display:flex; justify-content:space-between; align-items:baseline; gap:10px; flex-wrap:wrap; }
.tc-tit{ font:700 18px/1.2 var(--titulo); }
.tc-etq{ font:600 10.5px/1 var(--titulo); letter-spacing:.1em; text-transform:uppercase; color:var(--acento);
  border:1.5px solid var(--acento); border-radius:6px; padding:5px 8px; }
.tc-idea{ border-left:4px solid var(--acento); padding:2px 0 2px 12px; color:var(--sub); }
.tc-caja{ border:2px solid var(--tinta); background:#fff; }
.tc-barra{ background:var(--acento); color:#fff; padding:6px 12px; font:600 10.5px/1.2 var(--titulo); letter-spacing:.12em;
  text-transform:uppercase; display:flex; justify-content:space-between; gap:2px 8px; flex-wrap:wrap; }
.tc-barra.negro{ background:var(--tinta); }
.tc-barra.azul{ background:var(--monton); }
pre.tc-codigo{ margin:0; font:400 14px/1.85 var(--mono); overflow-x:auto; background:var(--fondo); padding:6px 0; border:0; }
.tc .ln{ display:flex; align-items:center; white-space:pre; padding-right:12px; border-left:4px solid transparent; min-width:max-content; }
.tc .ln .fl{ width:20px; flex:none; text-align:center; font-size:11px; color:transparent; }
.tc .ln .no{ width:2.4ch; flex:none; text-align:right; color:var(--filete); margin-right:12px; }
.tc .ln.activa{ border-left-color:var(--acento); background:#F2DDE2; }
.tc .ln.activa .fl{ color:var(--acento); }
.tc .ln.error{ background:#F3E3E6; border-left-color:var(--acento); }
.tc .ln.aviso{ background:#FBF0D5; border-left-color:#B8862B; }
.tc .kw{ color:var(--acento); font-weight:600; } .tc .ty{ color:var(--oscuro); } .tc .str{ color:#4A5A2A; }
.tc .num{ color:#1E4A6B; } .tc .com{ color:var(--filete); font-style:italic; } .tc .pp{ color:#7A5A1F; }
pre.tc-term{ margin:0; padding:10px 12px; font:400 13px/1.4 var(--mono); background:#1B1B1B; color:#EDEDED; overflow-x:auto; min-height:3em; white-space:pre; }
pre.tc-term .prompt{ color:#9A9A9A; } pre.tc-term .err{ color:#F2A7B6; } pre.tc-term .avi{ color:#F2D38A; }
pre.tc-term .fin{ color:#9A9A9A; font-style:italic; } pre.tc-term .nuevo{ background:#3A4A40; }
pre.tc-term .lee{ color:#F2D38A; }
.tc-mem{ display:flex; flex-direction:column; gap:12px; padding:12px; }
.tc-sec{ font:700 11px/1 var(--titulo); letter-spacing:.1em; text-transform:uppercase; color:var(--banda); }
.tc-marco{ border:2px solid var(--acento); border-radius:6px; overflow:hidden; }
.tc-marco.viejo{ border-color:var(--fila); }
.tc-marco-cab{ background:var(--acento); color:#fff; font:600 12.5px/1.2 var(--mono); padding:5px 10px; display:flex; justify-content:space-between; gap:8px; flex-wrap:wrap; }
.tc-marco.viejo .tc-marco-cab{ background:var(--fondo); color:var(--banda); }
.tc-var{ padding:7px 10px; border-top:1px solid var(--fila); display:flex; flex-direction:column; gap:2px; }
.tc-var:first-of-type{ border-top:0; }
.tc-var .l1{ display:flex; flex-wrap:wrap; gap:2px 10px; align-items:baseline; font:500 14px/1.35 var(--mono); }
.tc-var .ty{ color:var(--banda); font-weight:400; }
.tc-var .nm{ font-weight:700; }
.tc-var .vl{ font-weight:700; color:var(--tinta); }
.tc-var .l2{ font:400 12px/1.4 var(--mono); color:var(--banda); display:flex; flex-wrap:wrap; gap:2px 10px; }
.tc-var .exacto{ flex-basis:100%; color:var(--oscuro); }
.tc-var .bytes span{ display:inline-block; padding:0 2px; border:1px solid var(--fila); border-radius:2px; margin-right:2px; background:#fff; }
.tc .bytes span.nada{ border-style:dashed !important; color:var(--filete); }
.tc-elems{ display:flex; flex-direction:column; gap:1px; margin-top:4px; border-left:2px solid var(--fila); padding-left:8px; }
.tc-el{ display:flex; flex-wrap:wrap; gap:0 10px; align-items:baseline; font:400 12.5px/1.5 var(--mono); }
.tc-el .ix{ color:var(--banda); min-width:3ch; }
.tc-el .vl{ font-weight:700; min-width:3ch; }
.tc-el .dir{ color:var(--banda); font-size:11.5px; }
.tc-el .off{ color:var(--banda); font-size:11.5px; min-width:3.5ch; }
.tc-el.cambia{ background:var(--sisuave); }
.tc-ven{ margin-top:6px; }
.tc-ven .fila{ display:flex; flex-wrap:wrap; gap:3px; }
.tc-ven .cel{ min-width:34px; text-align:center; font:700 13px/1.2 var(--mono); border:2px solid var(--acento); border-radius:3px; padding:4px 3px 2px; background:#fff; }
.tc-ven .cel.fuera{ border:1.5px dashed var(--filete); color:var(--banda); font-weight:400; background:transparent; }
.tc-ven .cel.cambia{ background:var(--sisuave); color:var(--si); }
.tc-ven .cel i{ display:block; font:400 10px/1.2 var(--mono); color:var(--banda); font-style:normal; margin-top:2px; }
.tc-tira{ display:flex; flex-wrap:wrap; gap:4px; margin-top:6px; }
.tc-tira .le{ border:2px solid var(--acento); border-radius:3px; background:#fff; text-align:center; }
.tc-tira .le.mal{ border-style:dashed; }
.tc-tira .le b{ display:block; font:700 15px/1.2 var(--mono); padding:3px 4px 1px; }
.tc-tira .le .by{ display:flex; border-top:1px solid var(--fila); }
.tc-tira .le .by span{ flex:1; min-width:26px; padding:1px 3px; font:400 11px/1.25 var(--mono); color:var(--banda); }
.tc-tira .le .by span + span{ border-left:1px solid var(--fila); }
.tc-tira .le .by i{ display:block; font-style:normal; font-size:9.5px; }
.tc-mapa{ margin-top:6px; border:2px solid var(--acento); border-radius:4px; background:#fff; display:inline-grid; grid-template-columns:auto auto; min-width:60%; }
.tc-mapa > span{ padding:3px 10px; font:400 13px/1.35 var(--mono); border-top:1px solid var(--fila); }
.tc-mapa > span.k{ color:var(--banda); border-right:1px solid var(--fila); }
.tc-mapa > span.v{ font-weight:700; }
.tc-mapa > span.cab{ border-top:0; background:var(--fondo); font:600 10px/1.6 var(--titulo); letter-spacing:.06em; text-transform:uppercase; color:var(--banda); }
.tc-mapa > span.nueva{ background:var(--sisuave); color:var(--si); }
.tc-ficha{ margin-top:6px; border:2px solid var(--acento); border-radius:4px; background:#fff; }
.tc-ficha .cam{ display:flex; flex-wrap:wrap; gap:1px 10px; align-items:baseline; padding:3px 10px; border-top:1px solid var(--fila); font:400 13px/1.4 var(--mono); }
.tc-ficha .cam:first-child{ border-top:0; }
.tc-ficha .cam .nc{ color:var(--banda); min-width:7ch; }
.tc-ficha .cam .vc{ font-weight:700; }
.tc-ficha .cam .oc{ color:var(--banda); font-size:11.5px; margin-left:auto; }
.tc-ficha .cam .bytes{ flex-basis:100%; font-size:11.5px; color:var(--banda); }
.tc-ficha .cam .bytes span{ display:inline-block; padding:0 2px; border:1px solid var(--fila); border-radius:2px; margin-right:2px; background:#fff; }
.tc-ficha .cam.relleno{ background:var(--fondo); }
.tc-ficha .cam.relleno .nc{ font-style:italic; }
.tc-ficha .cam.relleno .bytes span{ border-style:dashed; color:var(--filete); background:transparent; }
.tc-ficha .cam.cambia{ background:var(--sisuave); }
.tc-ficha .cam.cambia .vc{ color:var(--si); }
.tc-flecha{ margin-top:5px; font:400 13px/1.4 var(--mono); color:var(--oscuro); }
.tc-flecha b{ color:var(--acento); }
.tc-ven .pie{ font:400 11.5px/1.5 var(--mono); color:var(--banda); margin-top:3px; }
.tc-el.cambia .vl{ color:var(--si); }
.tc-var.cambia{ background:var(--sisuave); }
.tc-var.cambia .vl{ color:var(--si); }
.tc-var.nueva{ background:var(--sisuave); }
.tc-var.sinvalor .vl{ color:var(--banda); font-weight:400; }
.tc-var.antes{ opacity:.45; }
.tc-var .nota{ font:600 10px/1 var(--titulo); letter-spacing:.06em; text-transform:uppercase; color:var(--banda); border:1px dashed var(--filete); border-radius:3px; padding:2px 4px; }
.tc .ptr{ color:var(--acento); font-weight:700; }
.tc .ptr.mon{ color:var(--monton); }
.tc .ptr.mal{ color:#8A5A00; }
.tc-pend{ border-top:1px dashed var(--filete); padding:6px 10px; font:400 12.5px/1.45 var(--mono); color:var(--banda); }
.tc-pend b{ display:block; font:600 10px/1.4 var(--titulo); letter-spacing:.06em; text-transform:uppercase; }
.tc-vacio{ font-size:14px; color:var(--banda); font-style:italic; }
.tc-narr{ min-height:4.4em; padding:10px 12px; background:var(--suave); border-left:4px solid var(--acento); }
.tc-narr code{ font:500 13px/1 var(--mono); background:#fff; padding:2px 5px; border-radius:4px; }
.tc-narr.error{ background:#F3E3E6; }
.tc-mandos{ display:flex; gap:8px; flex-wrap:wrap; align-items:center; }
.tc-mandos button{ font:600 14px/1 var(--titulo); min-height:40px; padding:0 14px; border:2px solid var(--tinta); background:#fff; color:var(--tinta); border-radius:6px; cursor:pointer; }
.tc-mandos button.pri{ background:var(--acento); border-color:var(--acento); color:#fff; }
.tc-mandos button:disabled{ opacity:.4; cursor:default; }
.tc-mandos button:focus-visible{ outline:3px solid var(--acento); outline-offset:2px; }
.tc-cuenta{ font:500 12.5px/1 var(--mono); color:var(--banda); margin-left:auto; }
.tc .ln.marca{ color:var(--banda); line-height:1.45; } .tc .ln.marca.pral{ color:var(--acento); font-weight:600; }
.tc .ln.marca .etq{ font-style:italic; } .tc .ln.marca.ahora{ background:#F9EEF0; }
.tc-gs{ display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,230px),1fr)); gap:12px; align-items:start; }
.tc-g{ border:2px solid var(--fila); border-radius:8px; overflow:hidden; }
.tc-fogon{ display:flex; flex-direction:column; gap:4px; margin-bottom:12px; padding:8px 10px; border:2px dashed var(--fila); border-radius:8px; font:13px/1.4 var(--texto, inherit); }
.tc-fogon b{ font-family:var(--titulo); }
.tc-turno{ display:inline-block; padding:1px 7px; margin:1px 0; border-radius:10px; background:var(--fondo); border:1px solid var(--fila); font-weight:600; }
.tc-turno.colado{ border-color:var(--si); color:var(--si); }
.tc-camara{ margin-bottom:12px; padding:8px 10px; border:2px dashed var(--fila); border-radius:8px; font-size:13px; line-height:1.45; }
.tc-camara b{ font-family:var(--titulo); }
.tc-paquete{ margin-bottom:12px; padding:8px 10px 2px; border:2px solid var(--fila); border-radius:8px; }
.tc-paquete > b{ display:block; margin-bottom:4px; font-family:var(--titulo); font-size:13px; }
.tc-obj{ display:flex; flex-wrap:wrap; gap:2px 8px; margin-top:5px; padding:4px 8px; border-radius:6px; border:1px solid var(--fila); background:var(--fondo); }
.tc-obj code{ font-weight:600; }
.tc-obj.basura{ border-color:var(--no); }
.tc-obj.basura .tc-obj-est{ color:var(--no); font-weight:600; }
.tc-obj.recogida{ opacity:.55; text-decoration:line-through; }
.tc-g.marcha{ border-color:var(--si); } .tc-g.espera{ border-color:#C9982F; } .tc-g.mal{ border-color:#A3152E; }
.tc-g-cab{ display:flex; justify-content:space-between; gap:8px; flex-wrap:wrap; padding:7px 10px; background:var(--fondo); font:700 14px/1.25 var(--titulo); }
.tc-g.marcha .tc-g-cab{ background:var(--sisuave); color:var(--si); } .tc-g.espera .tc-g-cab{ background:#FBF0D5; color:#6B4E00; } .tc-g.mal .tc-g-cab{ background:#F9E4E8; color:#A3152E; }
.tc-g-cab span:last-child{ font-weight:600; font-size:12px; }
.tc-g-den{ padding:8px; display:flex; flex-direction:column; gap:8px; }
.tc .ln .quien{ margin-left:14px; font:600 11px/1.5 var(--titulo); color:#6B4E00; background:#FBF0D5; border-radius:4px; padding:1px 7px; }
.tc-reloj{ font-variant-numeric:tabular-nums; }
`;
const PLANTILLA = `
<div class="tc-cab"><p class="tc-tit"></p><span class="tc-etq"></span></div>
<p class="tc-idea"></p>
<div class="tc-caja"><div class="tc-barra"><span>Programa</span><span class="tc-donde"></span></div><pre class="tc-codigo"></pre></div>
<div class="tc-caja tc-caja-mem"><div class="tc-barra negro"><span class="tc-mem-tit">Memoria</span><span class="tc-reloj"></span></div><div class="tc-mem"></div></div>
<p class="tc-narr" aria-live="polite"></p>
<div class="tc-caja"><div class="tc-barra negro"><span>Terminal</span><span>go y el programa</span></div><pre class="tc-term"></pre></div>
<div class="tc-mandos"><button class="atras" aria-label="Paso atrás">◀</button><button class="pri paso">Paso ▶</button>
  <button class="repro">Reproducir</button><button class="reini">Reiniciar</button><span class="tc-cuenta"></span></div>
`;

const PALABRAS = new Set("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var".split(" "));
const TIPOS = new Set("any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr".split(" "));
const ESTADOS = { recibir: "espera que le llegue algo", entregar: "espera a entregar", duerme: "duerme", select: "espera en el select", grupo: "espera a las demás", candado: "espera el candado", aviso: "espera un aviso" };
const POR_QUE = { recibir: "a que le llegue algo por el canal", entregar: "a que alguien recoja lo que ofrece por el canal", duerme: "", select: "a que algún canal del `select` esté listo", grupo: "a que acaben las demás", candado: "a que quede libre el candado", aviso: "a que la avisen" };
// los mensajes del compilador salen en inglés, como en el ordenador del lector; en la narración va
// su traducción. Lo que no está aquí se traduce en cada capítulo (config.traduce)
const TRADUCE = [
  [/^(".*") imported and not used$/, "el paquete `$1` está importado y no se usa"],
  [/^declared and not used: (\w+)$/, "la variable `$1` está declarada y no se usa"],
  [/^undefined: (\S+)$/, "nadie ha definido `$1`"],
  [/^syntax error: unexpected semicolon or newline before \{$/, "no esperaba un final de línea antes de la llave `{`"],
  [/^syntax error: unexpected (.+) at end of statement$/, "no esperaba $1 al final de la instrucción"],
  [/^missing return$/, "a esta función le falta un `return`"],
];
const esc = s => String(s).replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
const conCodigo = s => esc(s).replace(/`([^`]+)`/g, "<code>$1</code>");
const cod = s => "<code>" + esc(s) + "</code>";
// los valores de un case («2, 3, 4») dichos en voz alta: «2, 3 o 4»
const valores = s => s.includes('"') || s.includes("(") ? cod(s) : s.split(/,\s*/).map(cod).join(", ").replace(/, (?=[^,]*$)/, " o ");
const lista = xs => xs.length <= 1 ? xs.join("") : xs.slice(0, -1).join(", ") + " y " + xs[xs.length - 1];
// la misma variable en dos pasos: mismo nombre y misma línea (o, si falta la línea, misma dirección)
const igual = (u, v) => u.nombre === v.nombre && (u.linea === v.linea || ((!u.linea || !v.linea) && u.dir === v.dir));
const hex = n => "0x" + Number(n).toString(16);
const mayus = s => s.charAt(0).toUpperCase() + s.slice(1);

function colorea(linea) {
  const re = /(\/\/.*$)|("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)+'|`[^`]*`)|(\b0x[\da-fA-F_]+\b|\b\d[\d_]*(?:\.\d+)?(?:[eE][-+]?\d+)?\b)|([A-Za-zÀ-ÿ_][\wÀ-ÿ]*)/g;
  let out = "", ult = 0, m;
  while ((m = re.exec(linea))) {
    out += esc(linea.slice(ult, m.index));
    const t = m[0], c = m[1] ? "com" : m[2] ? "str" : m[3] ? "num" : PALABRAS.has(t) ? "kw" : TIPOS.has(t) ? "ty" : "";
    out += c ? '<span class="' + c + '">' + esc(t) + "</span>" : esc(t);
    ult = m.index + t.length;
  }
  return out + esc(linea.slice(ult));
}

// un sync.WaitGroup por dentro: state.v lleva arriba lo que falta y abajo cuántas goroutines esperan
const esWG = v => !!v && v.tipo === "sync.WaitGroup";
const wgEstado = v => { const st = (v.elementos || []).find(e => e.nombre === "state"), x = st && (st.atomico ? st : (st.elementos || []).find(e => e.nombre === "v"));
  if (!x) return { faltan: 0, esperan: 0 }; const n = BigInt(x.valor); return { faltan: Number(n >> 32n), esperan: Number(n & 0xffffffffn) }; };
// un sync.Mutex, ya leído al cargar la traza (convierte): «candado», cerrado o abierto, y cuántas esperan.
// DK: de quién es cada candado cerrado en el paso que se enseña (dirección → goroutine); SIN_CANDADO lo calla
let DK = new Map(), SIN_CANDADO = false;
const esCandado = v => !!v && v.clase === "candado";
let CTXN = new Map(), CANALN = null;
// con config.camara, los slices largos se escriben abreviados: [0 0 0 … ] (1000 en total)
let CORTO = false;
const textoCtx = v => v.fondo ? "de fondo: nunca se anula" : (v.anulado ? "anulado: " + v.motivo + (v.propio ? ", con su motivo" : "") : "vivo") + (v.plazo ? " · con plazo" : "") + (v.padre && CTXN.get(v.padre) ? " · hijo de " + CTXN.get(v.padre) : "");
// ── los valores, en palabras y en bytes ──
function texto(v) {
  if (!v) return "?";
  if (v.clase === "contexto") return textoCtx(v);
  if (v.clase === "prueba" && !v.valor) return "…";
  if (v.clase === "banco") { const [n, i, meta] = v.medida || [0, 0, 0]; return (v.valor || "") + " · b.N = " + n + (meta ? " · b.Loop: vuelta " + i + " de " + meta : ""); }
  if (v.clase === "prueba") return v.valor + (v.saltada ? " · saltada" : v.fallada ? " · ha fallado" : " · sin fallos");
  if (esCandado(v)) return SIN_CANDADO ? "…" : (v.cerrado ? "cerrado" + (DK.get(v.dir) ? " · lo tiene " + DK.get(v.dir) : "") : "abierto") + (v.esperan ? " · " + v.esperan + " esperando" : "");
  if (esWG(v)) { const e = wgEstado(v); return (e.faltan === 1 ? "falta 1" : "faltan " + e.faltan) + (e.esperan ? " · " + e.esperan + " esperando" : ""); }
  switch (v.clase) {
    case "string": return '"' + (v.texto || "") + '"';
    case "slice": return !v.ptr ? "nil" : CORTO && v.len > 8 ? "[" + (v.elementos || []).slice(0, 3).map(texto).join(" ") + " … ] (" + v.len + " en total)" : "[" + (v.elementos || []).map(texto).join(" ") + "]";
    case "array": return "[" + (v.elementos || []).map(texto).join(" ") + "]";
    case "mapa": return v.bytes && /^0+$/.test(v.bytes) ? "nil" : "{" + (v.pares || []).map(p => texto(p.clave) + ": " + texto(p.valor)).join(", ") + "}";
    case "struct": return "{" + (v.elementos || []).map(c => c.nombre + ": " + texto(c)).join(", ") + "}";
    case "puntero": return v.ptr ? hex(v.ptr) : "nil";
    case "interfaz": { const m = mensajeDe(v); return m !== null ? '"' + m + '"' : !v.dentro ? "nil" : v.dentro.clase === "puntero" && v.dentro.ptr ? "&" + (v.dentro.dentro ? texto(v.dentro.dentro) : "…") : texto(v.dentro); }
    case "tipado": return v.valor;
    case "canal": if (v.ptr && CANALN && CANALN.has(v.ptr)) return CANALN.get(v.ptr) + (v.cerrado ? " · cerrado" : "");
      return (!v.ptr ? "nil" : v.cap ? "canal con " + v.len + " de " + v.cap : "canal de mano en mano") + (v.cerrado ? " · cerrado" : "");
    case "funcion": return !v.valor ? "nil" : v.valor + (v.elementos && v.elementos.length ? " {" + v.elementos.map(e => e.nombre + ": " + texto(e)).join(", ") + "}" : "");
    case "puntero-a": return v.valor;
    case "entero": {   // una runa (int32) se enseña también como letra
      const n = Number(v.valor);
      return v.tipo === "int32" && n >= 32 && n < 0x110000 && !(n >= 0xd800 && n < 0xe000) && n !== 127 ? v.valor + " '" + String.fromCodePoint(n) + "'" : String(v.valor);
    }
    default: return String(v.valor);
  }
}
// el mensaje de un error de los de Go (errors.New, fmt.Errorf), que está en un campo de la ficha
const mensajeDe = v => { const d = v && v.dentro, f = d && (d.clase === "puntero" ? d.dentro : d);
  const c = f && f.clase === "struct" && (f.elementos || []).find(e => (e.nombre === "s" || e.nombre === "msg") && e.clase === "string");
  return c ? c.texto || "" : null; };
const bytesHtml = (b, max = 24) => { const p = (b || "").match(/../g) || []; return p.slice(0, max).map(x => "<span>" + x + "</span>").join("") + (p.length > max ? "…" : ""); };

function render({ model, el }) {
  const C = model.get("config") || {}, archivo = model.get("archivo");
  if (!archivo) { el.textContent = "Falta la traza: ejecuta herramientas/trazar.py sobre este programa."; return; }
  el.innerHTML = '<p style="font:500 13px/1.4 sans-serif;color:#6B6B6B;margin:0;padding:12px 0">Cargando el visualizador…</p>';
  return fetch(new URL("../" + archivo, import.meta.url))
    .then(r => { if (!r.ok) throw new Error(r.status); return r.json(); })
    .then(t => { el.innerHTML = ""; dibuja(el, C, t); })
    .catch(() => { el.textContent = "No se ha podido cargar el visualizador (" + archivo + ")."; });
}

const compilaYa = D => D.compilacion && D.compilacion.ok && D.pasos;
function dibuja(el, C, D) {
  el.innerHTML = "<style>" + ESTILOS + '</style><div class="tc">' + PLANTILLA + "</div>";
  const q = s => el.querySelector(s);
  const lineas = D.codigo.replace(/\n$/, "").split("\n");
  q(".tc-tit").textContent = C.titulo || "";
  q(".tc-etq").textContent = C.etiqueta || "";
  q(".tc-idea").innerHTML = conCodigo(C.idea || "");
  if (!C.idea) q(".tc-idea").style.display = "none";
  const notas = C.notas || {};
  // config.nombres: otro nombre para una goroutine («vender 2» → «Luis»), en los carriles y en la narración
  if (C.nombres && D.pasos) D.pasos.forEach(p => p.goroutines.forEach(g => { if (C.nombres[g.nombre]) g.nombre = C.nombres[g.nombre]; }));
  // un atomic.Int64 (y sus hermanos) se enseña como el número que guarda; un sync.Mutex, como candado.
  // El estado de un Mutex: el bit 0, cerrado; a partir del bit 3, cuántas goroutines esperan
  // un context.Context (cancelCtx, timerCtx o el de fondo) pasa a ser un «contexto»: vivo o anulado, y por qué;
  // ctxid es la dirección del contexto (dos variables con el mismo ctxid son el mismo), y padre, la de su padre
  const dataDe = x => x && (x.clase === "interfaz" ? x.dentro : (x.elementos || []).find(e => e.nombre === "data"));
  const contexto = v => { const d = dataDe(v), c = d && d.clase === "puntero" ? d.dentro : d;
    if (!c || !/^context\.(cancelCtx|timerCtx|backgroundCtx|todoCtx)$/.test(c.tipo)) return false;
    const cc = c.tipo === "context.timerCtx" ? (c.elementos || []).find(e => e.nombre === "cancelCtx") : c, campo = n => cc && (cc.elementos || []).find(e => e.nombre === n);
    const cause = dataDe(campo("cause")), ev = campo("err"), errd = ev && dataDe((ev.elementos || []).find(e => e.nombre === "v")), pa = dataDe(campo("Context"));
    Object.assign(v, { clase: "contexto", fondo: !/cancelCtx|timerCtx/.test(c.tipo), plazo: c.tipo === "context.timerCtx", anulado: !!cause,
      motivo: cause ? (/deadlineExceeded/.test((errd || cause).tipo) ? "context deadline exceeded" : "context canceled") : "",
      propio: !!(cause && errd && cause.ptr !== errd.ptr), ctxid: d.clase === "puntero" ? d.ptr : 0, padre: pa && pa.clase === "puntero" ? pa.ptr : 0 });
    delete v.elementos; delete v.dentro; return true; };
  const convierte = v => { if (!v || typeof v !== "object") return;
    if (v.tipo === "context.Context" && contexto(v)) return;
    // la función que anula un contexto: lo que se lleva por dentro no le dice nada al lector
    if (v.clase === "funcion" && /^context\.With\w+\.func\d+$/.test(v.valor || "")) { delete v.elementos; return; }
    const x = /^sync\/atomic\.(Int|Uint)(32|64)$/.test(v.tipo || "") && (v.elementos || []).find(e => e.nombre === "v");
    if (x) { v.tipo = v.tipo.replace("sync/atomic.", "atomic."); v.clase = x.clase; v.valor = x.valor; v.bytes = x.bytes; v.atomico = true; delete v.elementos; }
    else if (v.tipo === "sync.Mutex") { const m = (v.elementos || []).find(e => e.nombre === "mu"), st = m && (m.elementos || []).find(e => e.nombre === "state"), s = st ? Number(st.valor) : 0;
      v.clase = "candado"; v.cerrado = !!(s & 1); v.esperan = s >> 3; delete v.elementos; }
    (v.elementos || []).forEach(convierte); convierte(v.dentro); (v.pares || []).forEach(q => { convierte(q.clave); convierte(q.valor); }); };
  if (D.pasos) D.pasos.forEach(p => p.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(convierte))));
  // el nombre de cada contexto: el de la primera variable que lo guarda
  const corto = CORTO = !!C.camara;
  // desde el capítulo 27: cuando los canales viajan por canales o se guardan en un slice, cada canal se
  // nombra por la primera variable que lo tuvo (ana, luis)
  let canaln = CANALN = null;
  if (D.pasos && D.pasos.some(p => p.goroutines.some(g => g.pila.some(f => f.variables.some(v => /^(chan|<-chan|chan<-) chan |^\[\]chan /.test(v.tipo || "")))))) {
    canaln = CANALN = new Map(); D.pasos.forEach(p => p.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(v => { if (v.clase === "canal" && v.ptr && !CANALN.has(v.ptr)) CANALN.set(v.ptr, v.nombre); })))); }
  const ctxn = CTXN = new Map(); if (D.pasos) D.pasos.forEach(p => p.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(v => { if (v.clase === "contexto" && v.ctxid && !CTXN.has(v.ctxid)) CTXN.set(v.ctxid, v.nombre); }))));
  const compila = D.compilacion.ok, pasos = compila ? D.pasos : [], piezas = D.compilacion.piezas;
  const total = compila ? pasos.length + 1 : piezas.length + 1;
  const varias = pasos.some(p => p.goroutines.length > 1);
  // config.camara (capítulo 22): la cámara, el montón. Lo que se alcanza desde las variables (siguiendo
  // punteros y slices) está vivo; lo que se veía antes y ya no se alcanza es basura, y desaparece en el
  // paso que sigue a un runtime.GC(): lo ha recogido el recolector
  const CAM = [];
  let descObj = () => "?";
  if (C.camara) {
    descObj = v => !v ? "?" : v.clase === "struct" ? v.tipo + " {" + (v.elementos || []).filter(e => e.clase !== "puntero").map(e => e.nombre + ": " + texto(e)).join(", ") + "}" : v.tipo + " " + texto(v);
    let memo = new Map();
    pasos.forEach((p, k) => {
      const vars = new Set(), objs = new Map();
      p.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(v => vars.add(v.dir))));
      // desde el capítulo 25 las goroutines traen los límites de su pila: lo que está ahí no está en la cámara
      const zonas = p.goroutines.map(g => g.zona).filter(Boolean), enPila = dir => zonas.some(([lo, hi]) => dir >= lo && dir < hi);
      const pon = (dir, desc, quien) => { if (vars.has(dir) || enPila(dir)) return; const o = objs.get(dir) || { dir, desc, apuntan: [] }; o.apuntan.push(quien); objs.set(dir, o); };
      const mira = (v, quien, deObj) => { if (!v) return;
        if (v.clase === "puntero" && v.ptr) { const nuevo = !objs.has(v.ptr); pon(v.ptr, descObj(v.dentro), quien);
          if (nuevo && v.dentro && v.dentro.clase === "struct") (v.dentro.elementos || []).forEach(e => mira(e, cod(e.nombre) + " de la " + descObj(v.dentro), true)); }
        else if (v.clase === "slice" && v.ptr && v.cap) pon(v.ptr, "un array de " + v.cap + " " + v.tipo.replace(/^\[\]/, ""), quien + (v.len < v.cap ? " (que solo mira " + v.len + " de sus " + v.cap + ")" : ""));
        else if (v.clase === "struct" && !deObj) (v.elementos || []).forEach(e => mira(e, quien + "." + e.nombre, false)); };
      p.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(v => mira(v, cod(v.nombre), false))));
      const gc = k > 0 && /\bruntime\.GC\(\)/.test(lineas[pasos[k - 1].linea - 1]);
      const lista = [];
      objs.forEach(o => { memo.set(o.dir, o); lista.push({ ...o, estado: "viva" }); });
      memo.forEach((o, dir) => { if (!objs.has(dir)) lista.push({ ...o, estado: gc ? "recogida" : "basura" }); });
      CAM[k] = { lista, gc };
      if (gc) memo.forEach((o, dir) => { if (!objs.has(dir)) memo.delete(dir); });
    });
  }
  const conReloj = compila && (pasos.some(p => p.reloj) || D.fin.reloj);
  if (!compila) q(".tc-caja-mem").style.display = "none";
  q(".tc-mem-tit").textContent = varias ? "Las goroutines" : "Memoria · la pila";
  let k = 0, timer = null;
  const gDe = (p, id) => p.goroutines.find(g => g.id === id);
  // desde el capítulo 21, la traza trae las colas del planificador: la que se cuela (runnext), la cola
  // del fogón (el único P) y la general, la de toda la cocina
  const conColas = !!D.colas;
  // desde el capítulo 23: las variables del paquete, que viven fuera de toda función
  const conPaquete = pasos.some(p => p.paquete);
  // desde el capítulo 24: un archivo de pruebas, que se ejecuta con go test
  const conPrueba = !!D.prueba;
  const FATAL = /\bt\.(Fatal|Fatalf|FailNow|Skip|Skipf|SkipNow)\(/, RUN = /\bt\.Run\(/;
  const tDe = G => { const f = G && G.pila[G.pila.length - 1]; return f && f.variables.find(v => v.clase === "prueba" || v.clase === "banco"); };
  const resultado = G => { const t = tDe(G); return t && t.saltada ? "se ha saltado" : t && t.fallada ? "con fallos: " + cod("--- FAIL") : "sin fallar: " + cod("--- PASS"); };
  const nomG = (p, id, q) => cod(((gDe(p, id) || (q && gDe(q, id))) || {}).nombre || "?");
  const turnos = p => [...(p.siguiente ? [p.siguiente] : []), ...(p.cola || [])];
  const segundos = ms => (ms / 1000).toLocaleString("es-ES", { maximumFractionDigits: 3 }) + " s";
  // el candado que nombra una expresión (mu, l.mu, primero) en el marco de arriba de una goroutine: { dir, v }
  const candadoDe = (G, expr) => { const f = G && G.pila[0]; if (!f) return null; const ps = expr.split(".");
    let v = f.variables.find(w => w.nombre === ps[0]);
    for (const n of ps.slice(1)) { if (v && v.clase === "puntero") v = v.dentro; v = v && (v.elementos || []).find(e => e.nombre === n); }
    if (v && v.clase === "puntero") return v.dentro && esCandado(v.dentro) ? { dir: v.ptr, v: v.dentro } : null;
    return esCandado(v) ? { dir: v.dir, v } : null; };
  const LOCK = /([\w.]+)\.Lock\(\)/, UNLOCK = /^\s*(?:defer\s+)?([\w.]+)\.Unlock\(\)/;
  const esperaCandado = G => G && G.estado === "espera" && G.espera === "candado";
  // de quién es cada candado en cada paso: lo cierra quien pasa por su Lock() sin quedarse esperando, o quien
  // lo esperaba y deja de esperar; lo abre su Unlock(), también el que se hace al acabar, si estaba en un defer
  const DUENOS = [];
  if (compilaYa(D)) { const m = new Map(), ps = D.pasos;
    ps.forEach((b, j) => { if (j) { const a = ps[j - 1], G = gDe(a, a.g), H = gDe(b, a.g), l = lineas[a.linea - 1];
      const ul = l.match(UNLOCK); if (ul && !/^\s*defer\b/.test(l)) { const c = candadoDe(G, ul[1]); if (c) m.delete(c.dir); }
      const pend = G && G.pila[0] && G.pila[0].pendiente;
      if (pend && (!H || H.pila.length < G.pila.length)) pend.forEach(L => { const u = lineas[L - 1].match(UNLOCK); const c = u && candadoDe(G, u[1]); if (c) m.delete(c.dir); });
      const lk = l.match(LOCK); if (lk && H && !esperaCandado(H)) { const c = candadoDe(G, lk[1]); if (c) m.set(c.dir, H.nombre); }
      a.goroutines.forEach(X => { const Y = gDe(b, X.id); if (esperaCandado(X) && Y && !esperaCandado(Y)) { const w = lineas[X.pila[0].linea - 1].match(LOCK), c = w && candadoDe(X, w[1]); if (c) m.set(c.dir, Y.nombre); } }); }
      DUENOS[j] = new Map(m); }); }

  function pintaCodigo(linea, otras) {
    q(".tc-codigo").innerHTML = lineas.map((l, n) => {
      const act = n + 1 === linea, error = !compila && piezas.slice(0, k).some(p => p.linea === n + 1);
      const quien = (otras || []).filter(o => o.linea === n + 1).map(o => '<span class="quien">' + esc(o.texto) + "</span>").join("");
      let h = '<span class="ln' + (act ? " activa" : error ? " error" : "") + '"><span class="fl">' + (act ? "▶" : error ? "!" : "") + '</span><span class="no">' + (n + 1) + "</span><span>" +
        (colorea(l.replace(/\t/g, "    ")) || " ") + "</span>" + quien + "</span>";
      if (!compila) piezas.slice(0, k).forEach((p, i) => {
        if (p.linea !== n + 1) return;
        const antes = l.slice(0, p.col - 1).replace(/\t/g, "    ").length;
        h += '<span class="ln marca pral' + (i === k - 1 ? " ahora" : "") + '"><span class="fl"></span><span class="no"></span><span>' + " ".repeat(antes) + '^ <span class="etq">' + esc(p.mensaje) + "</span></span></span>";
      });
      return h;
    }).join("");
  }

  function pintaTerminal(hasta, fin) {
    let h = '<span class="prompt">$ </span>' + esc(D.compilacion.orden) + "\n";
    if (!compila) { q(".tc-term").innerHTML = h + D.compilacion.mensajes.split("\n").map(m => /^\.?\/?programa\.go:/.test(m) ? '<span class="err">' + esc(m) + "</span>" : esc(m)).join("\n") + '<span class="fin">(no se ha creado el programa)</span>'; return; }
    let escrito = "";
    for (let i = 0; i < hasta; i++) {
      const e = pasos[i].escribe || "";
      escrito += e;
      h += i === hasta - 1 && e && !fin ? '<span class="nuevo">' + esc(e) + "</span>" : esc(e);
    }
    if (fin) {
      const resto = D.ejecucion.salida.slice(escrito.length);
      h += D.fin.motivo === "acaba" && !D.fin.codigo ? esc(resto) : '<span class="err">' + esc(resto) + "</span>";
      if (!D.ejecucion.salida.endsWith("\n")) h += "\n";
      h += '<span class="fin">' + (D.fin.motivo === "acaba" ? "(el programa termina con el código " + D.fin.codigo + ")" : "(el programa se ha parado)") + "</span>";
    }
    q(".tc-term").innerHTML = h;
  }

  // ── la memoria: cada goroutine con su pila ──
  // un slice: la ventana (de 0 a len) sobre el array de debajo (hasta cap)
  const ventana = (v, ant, comparte) => '<div class="tc-ven"><div class="fila">' + v.debajo.map((x, i) =>
      '<span class="cel' + (i >= v.len ? " fuera" : "") + (ant && ant.debajo && ant.ptr === v.ptr && ant.debajo[i] !== x && i < v.len ? " cambia" : "") + '">' + esc(i < v.len ? x : "·") + "<i>" + i + "</i></span>").join("") + "</div>" +
    '<div class="pie">len ' + v.len + " · cap " + v.cap + " · array de debajo en " + hex(v.ptr) + (comparte ? "<br>" + comparte : "") + "</div></div>";
  // un texto: sus bytes, agrupados en las letras de UTF-8 (1 byte si es menor que 128; si no, 2, 3 o 4)
  const tira = (v, comparte) => {
    const b = v.debajo.map(Number), g = [];
    for (let i = 0; i < b.length;) {
      const n = b[i] < 0x80 ? 1 : b[i] >= 0xf0 ? 4 : b[i] >= 0xe0 ? 3 : b[i] >= 0xc0 ? 2 : 1, t = b.slice(i, i + n);
      let c = "?";
      try { c = new TextDecoder("utf-8", { fatal: true }).decode(new Uint8Array(t)); } catch (e) { c = "�"; }
      g.push({ i, t, c: c === " " ? "␣" : c, mal: c === "�" || t.length < n }); i += n;
    }
    return '<div class="tc-tira">' + g.map(x => '<span class="le' + (x.mal ? " mal" : "") + '"><b>' + esc(x.c) + '</b><span class="by">' +
      x.t.map((y, j) => "<span>" + y.toString(16).padStart(2, "0") + "<i>" + (x.i + j) + "</i></span>").join("") + "</span></span>").join("") + "</div>" +
      '<div class="tc-ven"><div class="pie">' + b.length + (b.length === 1 ? " byte" : " bytes") + " · " + g.length + (g.length === 1 ? " letra" : " letras") + " · en " + hex(v.ptr) + (comparte ? "<br>" + comparte : "") + "</div></div>";
  };
  // un mapa: su tabla de claves y valores (ordenada por clave, para leerla mejor)
  const dirDe = b => b && b.length === 16 ? BigInt("0x" + (b.match(/../g) || []).reverse().join("")) : 0n;
  const tabla = (v, ant) => {
    if (v.bytes && /^0+$/.test(v.bytes)) return '<div class="tc-ven"><div class="pie">nil: todavía no hay tabla</div></div>';
    const vieja = ant && ant.pares ? Object.fromEntries(ant.pares.map(p => [texto(p.clave), texto(p.valor)])) : null;
    return '<div class="tc-mapa"><span class="cab k">clave</span><span class="cab">valor</span>' + (v.pares || []).map(p => {
      const k = texto(p.clave), x = texto(p.valor), c = vieja && (vieja[k] === undefined || vieja[k] !== x) ? " nueva" : "";
      return '<span class="k' + c + '">' + esc(k) + '</span><span class="v' + c + '">' + esc(x) + "</span>"; }).join("") + "</div>" +
      '<div class="tc-ven"><div class="pie">' + v.len + (v.len === 1 ? " clave" : " claves") + " · la tabla está en 0x" + dirDe(v.bytes).toString(16) + "</div></div>";
  };
  const TAM = { "string": 1, "[]int": 8, "[]int64": 8, "[]uint64": 8, "[]int32": 4, "[]rune": 4, "[]uint32": 4, "[]int16": 2, "[]uint16": 2, "[]int8": 1, "[]uint8": 1, "[]byte": 1 };
  function comparten(vs, fuera) {   // qué slices miran el array de otro slice (de este marco o de los de debajo), y desde dónde
    const o = {};
    vs.forEach((v, j) => { if (!v.debajo) return; const t = TAM[v.tipo];
      const mira = (u, antes) => u !== v && u.debajo && TAM[u.tipo] === t && u.ptr <= v.ptr && v.ptr < u.ptr + (u.cap || u.len) * t && (u.ptr < v.ptr || antes);
      const u = vs.find((u, h) => mira(u, h < j)), w = !u && fuera.find(f => mira(f.v, true)), x = u || (w && w.v);
      if (x) o[j] = (v.clase === "string" ? "los mismos bytes que " : "el mismo array que ") + x.nombre + (w ? " de " + w.fn : "") + (v.ptr > x.ptr ? (v.clase === "string" ? ", desde su byte " : ", desde su posición ") + (v.ptr - x.ptr) / t : ""); });
    return o;
  }
  // un struct: la ficha, campo a campo, con los bytes de cada uno y el relleno que queda entre ellos
  const ficha = (v, ant) => {
    const B = v.bytes.match(/../g) || [], viejos = ant && ant.elementos ? Object.fromEntries(ant.elementos.map(e => [e.nombre, texto(e)])) : null;
    const fila = (n, x, de, a, cl) => '<div class="cam' + cl + '"><span class="nc">' + esc(n) + '</span><span class="vc">' + esc(x) + '</span><span class="oc">bytes ' + de + (a - de > 1 ? "–" + (a - 1) : "") + '</span><span class="bytes">' + (cl === " relleno" ? "<span>··</span>".repeat(a - de) : bytesHtml(B.slice(de, a).join(""), 16)) + "</span></div>";
    let pos = 0, h = "", rell = 0;
    v.elementos.forEach(e => { const de = e.dir - v.dir, a = de + (e.bytes || "").length / 2;
      if (de > pos) { h += fila("relleno", "", pos, de, " relleno"); rell += de - pos; }
      h += fila(e.nombre, texto(e), de, a, viejos && viejos[e.nombre] !== undefined && viejos[e.nombre] !== texto(e) ? " cambia" : ""); pos = Math.max(pos, a); });
    if (B.length > pos) { h += fila("relleno", "", pos, B.length, " relleno"); rell += B.length - pos; }
    rell += v.elementos.reduce((s, e) => s + rellenoDe(e), 0);
    return '<div class="tc-ficha">' + h + '</div><div class="tc-ven"><div class="pie">' + B.length + " bytes" + (rell ? ": " + (B.length - rell) + " de datos y " + rell + " de relleno" : ", sin relleno") + "</div></div>";
  };
  // el relleno de las fichas que van dentro de una ficha
  const rellenoDe = v => { if (v.clase !== "struct" || !v.bytes || !v.elementos) return 0;
    let pos = 0, r = 0; v.elementos.forEach(e => { const de = e.dir - v.dir; if (de > pos) r += de - pos; pos = Math.max(pos, de + (e.bytes || "").length / 2); r += rellenoDe(e); });
    return r + Math.max(0, v.bytes.length / 2 - pos); };
  // una interfaz: 16 bytes, el tipo de lo que hay dentro y dónde está
  const caja = v => {
    const B = (v.bytes || "").match(/../g) || [], d = v.dentro, vacia = !d && /^0*$/.test(v.bytes || "");
    const fila = (n, x, de, a, extra) => '<div class="cam"><span class="nc">' + n + '</span><span class="vc">' + esc(x) + "</span>" + (extra || "") + '<span class="oc">bytes ' + de + "–" + (a - 1) + '</span><span class="bytes">' + bytesHtml(B.slice(de, a).join(""), 8) + "</span></div>";
    const msg = mensajeDe(v), val = !d ? "nil" : d.clase === "puntero" ? (d.ptr ? "→ " + (d.dentro ? texto(d.dentro) : hex(d.ptr)) : "nil") : texto(d);
    return '<div class="tc-ficha">' + fila("tipo", d ? d.tipo : "ninguno", 0, 8) + fila("valor", val, 8, 16, d && d.dir && d.clase !== "puntero" ? '<span class="oc">está en ' + hex(d.dir) + "</span>" : "") +
      (msg !== null ? '<div class="cam"><span class="nc">mensaje</span><span class="vc">' + esc('"' + msg + '"') + "</span></div>" : "") + "</div>" +
      '<div class="tc-ven"><div class="pie">' + (vacia ? "nil: ni tipo ni valor" : "16 bytes: el tipo y dónde está el valor") + "</div></div>";
  };
  // una función guardada en una variable: 8 bytes con la dirección de la closure, y lo que se lleva de fuera
  const sinNombre = f => /\.func\d+$/.test(f || ""), cuerpoFor = f => /-range\d+$/.test(f || "");
  const closure = v => {
    const fila = (n, x, extra) => '<div class="cam"><span class="nc">' + n + '</span><span class="vc">' + esc(x) + "</span>" + (extra ? '<span class="oc">' + extra + "</span>" : "") + "</div>";
    return '<div class="tc-ficha">' + fila("función", v.valor, sinNombre(v.valor) ? "sin nombre" : cuerpoFor(v.valor) ? "el cuerpo de un for" : "") +
      v.elementos.map(e => fila(e.nombre, texto(e), e.escapa ? "la variable misma, que está en " + hex(e.dir) : "una copia, guardada dentro, en " + hex(e.dir))).join("") + "</div>" +
      '<div class="tc-ven"><div class="pie">8 bytes: dónde está la closure, en ' + hex(v.ptr) + ": la función y lo que se lleva de fuera</div></div>";
  };
  // una copia de una función genérica: aplicar[go.shape.int] es la de los tipos con la forma de int
  const generica = f => /\[go\.shape\./.test(f || ""), base = f => f.replace(/\[go\.shape\.[^\]]*\]/g, "");
  const formas = f => (f.match(/\[(go\.shape\.[^\]]*)\]/) || ["", ""])[1].split(/,\s*/).map(s => s.replace(/^go\.shape\./, "").replace(/_\d+$/, "")).map(s => s === "*uint8" ? "los punteros" : "los tipos con la forma de " + cod(s));
  // una función, dicha con palabras
  const funcion = f => sinNombre(f) ? "la función sin nombre " + cod(f) : cuerpoFor(f) ? "el cuerpo del " + cod("for") + ", " + cod(f) : "la función " + cod(f);
  const conTipo = e => e.clase === "interfaz" ? (e.dentro ? e.dentro.tipo + " " + texto(e.dentro) : "nil") : texto(e);
  // lo que guarda una interfaz, dicho con palabras
  const guarda = v => !v.dentro ? "nada" : v.tipo === "error" ? "un error de tipo " + cod(v.dentro.tipo) + (mensajeDe(v) !== null ? ", con el mensaje " + cod('"' + mensajeDe(v) + '"') : ": " + cod(texto(v))) : "un valor de tipo " + cod(v.dentro.tipo) + (v.dentro.clase === "puntero" && !v.dentro.ptr ? " que vale nil. Pero la interfaz no es nil: tiene tipo" : ", " + cod(texto(v.dentro)));
  // dónde está cada variable del programa, sus casillas y sus campos, para decir a quién apunta un puntero.
  // En una misma dirección puede haber varias cosas (una ficha y su primer campo): se elige por el tipo.
  let DIRS = new Map();
  const dirsDe = paso => { const m = new Map();
    const pon = (v, nombre, funcion) => { if (!v.dir) return; if (!m.has(v.dir)) m.set(v.dir, []); m.get(v.dir).push({ nombre, funcion, v });
      if (["slice", "array", "struct"].includes(v.clase) && v.elementos) v.elementos.forEach((e, i) => pon(e, v.clase === "struct" ? nombre + "." + e.nombre : nombre + "[" + i + "]", funcion)); };
    paso.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(v => pon(v, v.nombre, f.funcion)))); return m; };
  const en = (m, p) => { const xs = p && p.ptr && m.get(p.ptr); if (!xs) return undefined; const t = (p.tipo || "").replace(/^\*/, ""); return xs.find(d => d.v.tipo === t) || xs[0]; };
  // un puntero que apunta a lo que hay dentro de una interfaz (o de un error envuelto en otro)
  const dentroDe = ptr => { const busca = w => !w || typeof w !== "object" ? false : (w.clase === "puntero" && w.ptr === ptr) || busca(w.dentro) || (w.elementos || []).some(busca);
    const d = [...DIRS.values()].flat().find(d => d.v.clase === "interfaz" && busca(d.v.dentro)); return d ? d.nombre : null; };
  const aQuien = (p, aqui) => { const d = en(DIRS, p); if (!d && p && p.ptr && dentroDe(p.ptr)) return "lo que hay dentro de " + cod(dentroDe(p.ptr)); return d ? cod(d.nombre) + (d.funcion !== aqui ? " de " + cod(d.funcion) : "") : ""; };
  const flecha = (v, aqui) => !v.ptr ? '<div class="tc-flecha">nil: no apunta a nada</div>' :
    '<div class="tc-flecha">→ ' + (en(DIRS, v) || dentroDe(v.ptr) ? "apunta a " + aQuien(v, aqui).replace(/<code>(.*?)<\/code>/g, "<b>$1</b>") : "apunta a un " + esc(v.tipo.replace(/^\*/, "")) + " sin nombre" + (v.dentro ? ", que vale <b>" + esc(texto(v.dentro)) + "</b>" : "")) + "</div>";
  // qué ha cambiado dentro de una ficha, un array o un slice (que mira el mismo array): campo a campo y casilla a casilla
  const cambios = (u, v, n) => {
    if (!u || texto(u) === texto(v)) return [];
    const sub = v.clase === "struct" || v.clase === "array" || (v.clase === "slice" && u.ptr === v.ptr && u.len === v.len);
    if (!sub || !u.elementos || !v.elementos || u.elementos.length !== v.elementos.length) return [[n, v]];
    return v.elementos.flatMap((e, i) => cambios(u.elementos[i], e, v.clase === "struct" ? n + "." + e.nombre : n + "[" + i + "]"));
  };
  const apuntaDentro = (w, v) => w.clase === "puntero" && w.ptr && w.ptr >= v.dir && w.ptr < v.dir + Math.max(1, v.clase === "struct" && v.bytes ? v.bytes.length / 2 : 1);
  const dice = cs => lista(cs.map(([n]) => cod(n))) + (cs.length > 1 ? " pasan" : " pasa") + " a valer " + lista(cs.map(([, e]) => cod(texto(e))));
  // un canal: el pasaplatos. Con búfer, su repisa: lo que hay, en el orden en que va a salir, y los huecos
  const pasaplatos = (v, ant) => {
    if (!v.ptr) return '<div class="tc-ven"><div class="pie">nil: no hay canal; entregar y recoger esperan para siempre</div></div>';
    const els = v.elementos || [], entra = ant && ant.ptr === v.ptr && v.len > (ant.len || 0);
    const repisa = v.cap ? '<div class="fila">' + Array.from({ length: v.cap }, (_, i) => i < els.length ?
      '<span class="cel' + (entra && i === els.length - 1 ? " cambia" : "") + '">' + esc(texto(els[i])) + "<i>" + (i === 0 ? "sale" : i + 1 + "º") + "</i></span>" :
      '<span class="cel fuera">·<i>hueco</i></span>').join("") + "</div>" : "";
    return '<div class="tc-ven">' + repisa + '<div class="pie">' + (v.cap ? v.len + " de " + v.cap + (v.len > 1 ? " · sale primero el de la izquierda" : "") : "de mano en mano: no guarda nada") + (v.cerrado ? " · <b>cerrado</b>" : "") + "</div></div>";
  };
  const varHtml = (v, ant, tapada, comparte, aqui) => {
    const esFicha = v.clase === "struct" && v.bytes && (v.elementos || []).length && !esWG(v);
    const t = texto(v), cambia = ant === undefined ? "" : ant === null ? " nueva" : texto(ant) !== t && !esFicha ? " cambia" : "";
    const ls = v.clase === "canal" ? pasaplatos(v, ant) : v.clase === "interfaz" ? caja(v) : v.clase === "funcion" && v.valor && (v.elementos || []).length ? closure(v) : v.clase === "puntero" ? flecha(v, aqui) : v.clase === "mapa" ? tabla(v, ant) : v.debajo && v.clase === "string" ? tira(v, comparte) : v.debajo ? ventana(v, ant, comparte) : esFicha ? ficha(v, ant) : ["slice", "array", "struct"].includes(v.clase) && (v.elementos || []).length && !esWG(v) ? '<div class="tc-elems">' + v.elementos.map((e, i) =>
      '<div class="tc-el' + (ant && ant.elementos && ant.elementos[i] && texto(ant.elementos[i]) !== texto(e) && (v.clase !== "slice" || ant.ptr === v.ptr) ? " cambia" : "") + '"><span class="ix">' + esc(e.nombre || "[" + i + "]") + '</span><span class="vl">' + esc(conTipo(e)) + '</span><span class="dir">' + hex(e.dir) + "</span></div>").join("") + "</div>" : "";
    return '<div class="tc-var' + cambia + '"><div class="l1"><span class="nm">' + esc(v.nombre) + '</span><span class="ty">' + esc(v.tipo) + "</span>" + (esFicha || v.clase === "interfaz" ? "" : '<span class="vl">' + esc(v.clase === "funcion" ? v.valor || "nil" : t) + "</span>") + (tapada ? '<span class="nota">tapada</span>' : "") + (v.escapa ? '<span class="nota">en el montón</span>' : "") + "</div>" +
      '<div class="l2"><span>' + hex(v.dir) + "</span>" + (esFicha || v.clase === "interfaz" ? "" : '<span class="bytes">' + bytesHtml(v.bytes) + "</span>") + "</div>" + ls + "</div>";
  };
  function pilaHtml(g, ant) {
    return g.pila.map((m, i) => {
      const a = ant && ant.pila[ant.pila.length - (g.pila.length - i)], mismo = a && a.funcion === m.funcion;
      return '<div class="tc-marco' + (i ? " viejo" : "") + '"><div class="tc-marco-cab"><span>' + esc(m.funcion) + "</span><span>línea " + m.linea + "</span></div>" +
        (m.variables.length ? (cmp => m.variables.map((v, j) => varHtml(v, k === 0 ? undefined : mismo ? a.variables.find(x => igual(x, v)) || null : null, m.variables.some((u, h) => h > j && u.nombre === v.nombre), cmp[j], m.funcion)).join(""))(comparten(m.variables, g.pila.slice(i + 1).flatMap(f => f.variables.map(v => ({ v, fn: f.funcion }))))) : '<div class="tc-var"><span class="tc-vacio">sin variables</span></div>') +
        (m.pendiente ? '<div class="tc-pend"><b>Pendiente, para cuando acabe</b>' + m.pendiente.map(l => esc(pendiente(l))).join("<br>") + "</div>" : "") + "</div>";
    }).join("");
  }
  function camaraHtml() {
    const c = CAM[k]; if (!c) return "";
    return '<div class="tc-camara"><b>La cámara · el montón</b>' + (c.lista.length ? c.lista.map(o => '<div class="tc-obj ' + o.estado + '"><code>' + esc(o.desc) + '</code><span class="tc-obj-est">' +
      (o.estado === "viva" ? "la " + (o.apuntan.length > 1 ? "apuntan " : "apunta ") + lista(o.apuntan) : o.estado === "basura" ? "basura: no se llega desde ninguna variable" : "recogida") + "</span></div>").join("") : '<div class="tc-vacio">vacía</div>') + "</div>";
  }

  function paqueteHtml(paso, ant) {
    if (!conPaquete || !(paso.paquete || []).length) return "";
    return '<div class="tc-paquete"><b>El paquete main · sus variables</b>' + paso.paquete.map(v => varHtml(v, k === 0 || !ant ? undefined : (ant.paquete || []).find(u => u.nombre === v.nombre) || null, false, null, "")).join("") + "</div>";
  }
  function pintaMemoria(paso, ant, atasco) {
    DIRS = dirsDe(paso);
    if (!varias) { q(".tc-mem").innerHTML = paqueteHtml(paso, ant) + camaraHtml() + pilaHtml(paso.goroutines[0], ant && ant.goroutines[0]); return; }
    const T = conColas ? turnos(paso) : [], Gl = conColas ? paso.global || [] : [];
    const chip = (id, colado) => '<span class="tc-turno' + (colado ? " colado" : "") + '">' + esc((gDe(paso, id) || {}).nombre || "?") + (colado ? " · se ha colado" : "") + "</span>";
    const fogon = !conColas ? "" : '<div class="tc-fogon"><div><b>En el fogón:</b> ' + (atasco ? "nadie" : esc((gDe(paso, paso.g) || {}).nombre || "")) + "</div>" +
      "<div><b>Cola del fogón:</b> " + (T.length ? T.map((id, i) => chip(id, i === 0 && paso.siguiente)).join(" → ") : "vacía") + "</div>" +
      (Gl.length ? "<div><b>Cola general:</b> " + Gl.map(id => chip(id)).join(" → ") + "</div>" : "") + "</div>";
    q(".tc-mem").innerHTML = fogon + paqueteHtml(paso, ant) + camaraHtml() + '<div class="tc-gs">' + paso.goroutines.map(g => {
      const iT = T.indexOf(g.id), iG = Gl.indexOf(g.id);
      const est = atasco ? "atascada" : conPrueba && g.estado === "espera" && g.pila[0] && RUN.test(lineas[g.pila[0].linea - 1]) ? "espera a su subprueba" : g.estado === "marcha" ? "en marcha" : g.estado === "lista" ? (iT >= 0 ? "lista · turno " + (iT + 1) : iG >= 0 ? "lista · en la cola general" : "lista, a la espera de turno") : ESTADOS[g.espera] || "espera";
      return '<div class="tc-g ' + (atasco ? "mal" : g.estado) + '"><div class="tc-g-cab"><span>' + esc(g.nombre) + "</span><span>" + est + '</span></div><div class="tc-g-den">' +
        (g.pila.length ? pilaHtml(g, ant && gDe(ant, g.id)) : '<span class="tc-vacio">todavía no ha empezado</span>') + "</div></div>";
    }).join("") + "</div>";
  }

  const pendiente = l => lineas[l - 1].trim().replace(/^defer\s+/, "");
  const devuelto = vs => lista(vs.map(v => v.clase === "funcion" && v.valor ? funcion(v.valor) : cod(texto(v))));
  // lo que se lleva una closure de fuera: la variable misma (en el montón) o una copia
  const lleva = (v, aqui) => { const els = v.elementos || []; if (!els.length) return "";
    return ", que se lleva " + lista(els.map(e => { if (!e.escapa) return "una copia de " + cod(e.nombre) + ", que vale " + cod(texto(e));
      const d = (DIRS.get(e.dir) || []).find(d => d.nombre === e.nombre && d.v.clase !== "funcion");
      return cod(e.nombre) + (d ? (d.funcion !== aqui ? " de " + cod(d.funcion) : "") + ": la variable misma, no una copia" : ", que ya solo vive en el montón"); })); };
  const funcAparece = (v, aqui) => !v.valor ? cod(v.nombre + " = nil") + ", que todavía no guarda ninguna función" : cod(v.nombre) + ", que guarda " + funcion(v.valor) + lleva(v, aqui);

  // ── lo que ha decidido una línea con if, for, switch… ──
  const sangra = l => l.match(/^\s*/)[0].length;
  function fin(n) {   // la línea en la que se cierra el bloque que abre la línea n
    for (let j = n; j < lineas.length; j++) if (lineas[j].trim() && sangra(lineas[j]) <= sangra(lineas[n - 1])) return j + 1;
    return lineas.length;
  }
  // los select del programa: su línea, sus casos (línea, texto) y dónde acaba cada uno
  const SELECTS = (() => { const out = [];
    lineas.forEach((l, i) => { if (!/^\s*select\s*\{\s*$/.test(l)) return; const n = i + 1, s = sangra(l), casos = [];
      let f = lineas.length; for (let j = n; j < lineas.length; j++) if (lineas[j].trim() && sangra(lineas[j]) <= s && !/^\s*(case\b|default\s*:)/.test(lineas[j])) { f = j + 1; break; }
      for (let j = n + 1; j < f; j++) if (sangra(lineas[j - 1]) === s && /^\s*(case\b|default\s*:)/.test(lineas[j - 1])) casos.push({ linea: j, texto: lineas[j - 1].trim().replace(/^case\s+/, "").replace(/:\s*$/, "") });
      casos.forEach((c, k) => { c.hasta = k + 1 < casos.length ? casos[k + 1].linea : f; c.def = /^default\b/.test(c.texto); });
      out.push({ linea: n, fin: f, casos }); });
    return out; })();
  const selDe = n => SELECTS.find(s => s.linea === n || s.casos.some(c => c.linea === n));
  const casoCon = n => { for (const s of SELECTS) for (const c of s.casos) if (n > c.linea && n < c.hasta) return { s, c }; return null; };
  const canalDe = c => { const m = c.texto.match(/<-\s*([\w.]+(?:\([^)]*\))?)/), e = c.texto.match(/^([\w.]+)\s*<-/); return e ? { envia: true, ch: e[1] } : m ? { ch: m[1] } : null; };
  const describe = c => { if (c.def) return cod("default") + ", por si no hay nada listo"; const k = canalDe(c); if (!k) return cod(c.texto);
    if (/^time\.After\(/.test(k.ch)) return "el reloj, " + cod(k.ch) + ", que da la señal cuando pasa ese tiempo";
    const cx = k.ch.match(/^(\w+)\.Done\(\)$/);
    if (cx && !k.envia) return cod(k.ch) + ", el canal que se cierra cuando se anula " + cod(cx[1]);
    return k.envia ? "entregar por " + cod(k.ch) : "recoger de " + cod(k.ch); };
  const nombreCaso = c => c.def ? cod("default") : (k => k && /^time\.After\(/.test(k.ch) ? "el del reloj" : k ? cod((k.envia ? k.ch + " <-" : "<-" + k.ch)) : cod(c.texto))(canalDe(c));
  function decide(de, a, vars) {
    const l = lineas[de - 1], dentro = a > de && a < fin(de);
    if (selDe(de)) return "";
    let m;
    if ((m = l.match(/^\s*switch (?:(\w+) := )?(.+)\.\(type\) \{\s*$/))) {
      const x = (vars || []).find(v => v.nombre === m[2]) || (DIRS && [...DIRS.values()].flat().find(d => d.nombre === m[2]) || {}).v, t = x && x.dentro ? x.dentro.tipo : "nil", c = lineas[a - 1].match(/^\s*case (.+):\s*$/);
      return "Mira qué hay dentro de " + cod(m[2]) + ": un valor de tipo " + cod(t) + (c ? ". Salta a su " + cod("case") + "." : ", que no tiene " + cod("case") + ": va a " + cod("default") + ".");
    }
    const sw = (n => { const s = sangra(lineas[n - 1]); for (let j = n - 2; j >= 0; j--) { if (sangra(lineas[j]) < s) return null; if (sangra(lineas[j]) === s && /^\s*switch\b/.test(lineas[j])) return lineas[j].match(/^\s*switch (?:(\w+) := )?(.+)\.\(type\) \{\s*$/); } return null; })(de);
    if (sw && (m = l.match(/^\s*case (.+):\s*$/)) && dentro) return "Es de tipo " + cod(m[1]) + ": entra" + (sw[1] ? ", y aquí dentro " + cod(sw[1]) + " es ese " + cod(m[1]) + ", ya fuera de la interfaz." : ".");
    if ((m = l.match(/^\s*(?:\} else )?if (?:.+; )?(.+) \{\s*$/))) return dentro ? "Se cumple " + cod(m[1]) + ": entra." : "No se cumple " + cod(m[1]) + ": se lo salta.";
    if (/^\s*for\s*\{\s*$/.test(l)) return dentro ? "Este " + cod("for") + " no tiene condición: da una vuelta, sin preguntar nada." : "Sale del bucle.";
    if (/^\s*for .*\brange\b.*\{\s*$/.test(l)) return dentro ? "Da una vuelta." : "No quedan más vueltas.";
    if ((m = l.match(/^\s*for (?:[^;{]*; ?([^;]+);[^;]*|([^;]+)) \{\s*$/))) { if (!(m[1] || m[2]).trim()) return dentro ? "Este " + cod("for") + " no tiene condición: da otra vuelta, sin preguntar nada." : "Sale del bucle."; const t = cod((m[1] || m[2]).trim()); return dentro ? "Se cumple " + t + ": da una vuelta." : "Ya no se cumple " + t + ": se acaba el bucle."; }
    if ((m = l.match(/^\s*case (.+):\s*$/))) return a > de && a < fin(de) && !/^\s*(case|default)\b/.test(lineas[a - 1]) ? "Es " + valores(m[1]) + ": entra." : "No es " + valores(m[1]).replace(" o ", " ni ") + ".";
    if (/^\s*continue\s*$/.test(l)) return "Deja esta vuelta y pasa a la siguiente.";
    if (/^\s*break\s*$/.test(l)) return "Sale del bucle.";
    return "";
  }

  // ── la narración: qué ha cambiado desde el paso anterior ──
  const enseña = s => cod(s.replace(/\n$/, "").replace(/\n/g, " ↵ "));
  // lo que ha cambiado en las variables del paquete
  const cambiaPaquete = (ant, paso) => { if (!conPaquete || !paso) return []; const a = ant.paquete || [];
    const cs = (paso.paquete || []).filter(v => { const u = a.find(u => u.nombre === v.nombre); return u && texto(u) !== texto(v); });
    return cs.length ? ["En el paquete, " + dice(cs.map(v => [v.nombre, v])) + "."] : []; };
  function narra() {
    if (notas[k] !== undefined) return conCodigo(notas[k]);
    if (!compila) {
      if (k === 0) return "El compilador lee el programa entero antes de ejecutar nada.";
      const p = piezas[k - 1], propia = (C.traduce || {})[p.mensaje], par = TRADUCE.find(([re]) => re.test(p.mensaje));
      const t = propia || (par ? p.mensaje.replace(par[0], par[1]) : "");
      return "En la línea " + p.linea + ": " + (t ? conCodigo(t) : cod(p.mensaje)) + "." + (k === piezas.length ? " <b>No hay programa</b>: no se ha ejecutado ni una línea." : "");
    }
    const paso = pasos[k];
    if (paso) DIRS = dirsDe(paso);
    if (k === 0 && conPrueba && tDe(gDe(paso, paso.g)) && tDe(gDe(paso, paso.g)).clase === "banco") { const G = gDe(paso, paso.g), b = tDe(G);
      return cod("go test -bench") + " ha compilado el archivo y lo pone en marcha. El paquete " + cod("testing") + " busca las funciones que empiezan por " + cod("Benchmark") + " y llama a " + cod(G.nombre) + ", en una goroutine para ella sola, con " + cod(b.nombre) + ", un " + cod("*testing.B") + ": el cronómetro. De momento, " + cod("b.N = " + b.medida[0]) + ". Va a ejecutar la línea " + paso.linea + "."; }
    if (k === 0 && conPrueba) { const G = gDe(paso, paso.g);
      return cod("go test") + " ha compilado el archivo con sus pruebas, y lo pone en marcha. No hay " + cod("main") + " tuyo: el paquete " + cod("testing") + " busca las funciones que empiezan por " + cod("Test") + " y llama a la primera, " + cod(G.nombre) + ", en una goroutine para ella sola. Le da " + cod("t") + ", un " + cod("*testing.T") + ": por ahí se le cuenta si algo falla. Escribe " + enseña(paso.escribe || "") + ", y va a ejecutar la línea " + paso.linea + "."; }
    if (k === 0) { const f0 = paso.goroutines[0].pila.map(f => f.funcion), pq = conPaquete ? paso.paquete || [] : [], son = lista(pq.map(v => cod(v.nombre + " = " + texto(v))));
      const ya = pq.length ? " En el paquete, fuera de toda función, ya " + (pq.length > 1 ? "están " : "está ") + son + "." : "";
      if (f0.includes("main.init")) return "Go ha traducido el programa, sin una queja. Ahora lo pone en marcha, pero no empieza por " + cod("main") + ": antes prepara el paquete. Las variables cuyo valor ya se sabe al compilar llevan puesto ese valor; las demás valen cero, y se calculan ahora, en " + cod("main.init") + ", una función que Go ha escrito por ti. Va a ejecutar la línea " + paso.linea + "." + (pq.length ? " De momento, " + son + "." : "");
      if (f0.includes("init")) return "Go ha traducido el programa, sin una queja. Ahora lo pone en marcha, pero no empieza por " + cod("main") + ": antes llama a " + cod("init") + ", y va a ejecutar la línea " + paso.linea + "." + ya;
      return "Go ha traducido el programa, sin una queja. Ahora lo pone en marcha: empieza por " + cod("main") + ", y va a ejecutar la línea " + paso.linea + "." + ya; }
    const ant = pasos[k - 1], x = [], wgDichos = new Set();
    const quien = gDe(ant, ant.g), nombre = cod(quien.nombre), ahora = paso ? gDe(paso, ant.g) : null;
    const suj = varias ? nombre + " " : "";
    const escribe = paso ? paso.escribe : D.fin.escribe;
    const quedaban = quien.pila.length && quien.pila[0].pendiente, acaba = quedaban && (paso ? (gDe(paso, ant.g) || { pila: [] }).pila.length < quien.pila.length : D.fin.motivo !== "atasco" || !LOCK.test(lineas[ant.linea - 1]));
    const D0 = DUENOS[k - 1] || new Map();
    // cómo se nombra un candado: como lo escribe el programa y, si es otro nombre del de alguien, también ese
    const nomCandado = (expr, dir) => { const d = (DIRS.get(dir) || []).find(d => esCandado(d.v) && d.nombre !== expr);
      return "el candado " + cod(expr) + (d ? " (que es " + cod(d.nombre) + (d.funcion !== quien.pila[0].funcion ? " de " + cod(d.funcion) : "") + ")" : ""); };
    const abreAl = () => { const u = (quedaban || []).map(L => lineas[L - 1].match(UNLOCK)).find(Boolean), c = u && candadoDe(quien, u[1]); return c ? nomCandado(u[1], c.dir) : ""; };
    // quién esperaba un candado en ant y ya no espera en paso: le toca a él
    const despiertaDe = dir => paso && ant.goroutines.find(X => { const Y = gDe(paso, X.id), w = esperaCandado(X) && lineas[X.pila[0].linea - 1].match(LOCK), c = w && candadoDe(X, w[1]); return c && c.dir === dir && Y && !esperaCandado(Y); });
    let candadoDicho = false, paqueteDicho = false; const ctxDichos = new Set();
    if (paso) { const l = lineas[ant.linea - 1], lk = l.match(LOCK), ul = !/^\s*defer\b/.test(l) && l.match(UNLOCK);
      const c = lk ? candadoDe(quien, lk[1]) : ul ? candadoDe(quien, ul[1]) : null;
      if (c && lk) { const n = nomCandado(lk[1], c.dir);
        if (esperaCandado(ahora)) { const d = D0.get(c.dir); x.push(nombre + " quiere cerrar " + n + ", pero está cerrado" + (d ? ": lo tiene " + cod(d) : "") + ". Se queda esperando a que lo abran."); candadoDicho = true; }
        else x.push(nombre + " cierra " + n + ": ahora es suyo, y quien quiera cerrarlo tendrá que esperar a que lo abra."); }
      if (c && ul) { const w = despiertaDe(c.dir); x.push(nombre + " abre " + nomCandado(ul[1], c.dir) + "." + (w ? " " + cod(w.nombre) + ", que lo esperaba, ya puede cerrarlo." : "")); }
    }
    if (acaba) {
      if (!paso && D.fin.motivo === "panico") x.push("En la línea " + ant.linea + " el programa entra en <b>pánico</b>. Antes de pararse, " + cod(quien.pila[0].funcion) + " hace lo que tenía pendiente" + (escribe ? ": el programa escribe " + enseña(escribe) : "") + ". Y entonces se para.");
      else if (varias && quedaban.length === 1) x.push((quien.nombre === quien.pila[0].funcion ? nombre + " ha llegado al final" : nombre + " ha llegado al final de " + cod(quien.pila[0].funcion)) + ". Antes de irse, hace lo que tenía pendiente, " + cod(lineas[quedaban[0] - 1].trim().replace(/^defer\s+/, "")) + (escribe ? ", y el programa escribe " + enseña(escribe) : "") + (abreAl() ? ": así abre " + abreAl() : "") + ".");
      else x.push(cod(quien.pila[0].funcion) + " ha llegado al final. Antes de irse, hace lo que tenía pendiente, del último al primero" + (escribe ? ": el programa escribe " + enseña(escribe) : "") + ".");
      if (!paso) {
        if (D.fin.motivo === "acaba") x.push("Y con " + cod("main") + " se acaba el programa.");
        else if (D.fin.motivo === "atasco") { const w = ant.goroutines.flatMap(g => g.pila.map(f => ({ f: f.funcion, v: f.variables.find(v => esWG(v) && wgEstado(v).faltan) })).filter(o => o.v))[0];
          const resta = w && quedaban && quedaban.some(l => new RegExp("\\b\\w+\\.Done\\(\\)").test(lineas[l - 1])), f = w ? wgEstado(w.v).faltan - (resta ? 1 : 0) : 0;
          if (resta) x.push("Su " + cod("wg.Done()") + " resta uno en " + cod(w.v.nombre) + " de " + cod(w.f) + ": " + (f === 1 ? "falta 1." : "faltan " + f + "."));
          x.push("<b>Atasco.</b> " + (varias ? "Todas las goroutines que quedan esperan" : cod("main") + " espera en la línea " + ant.linea) + ", y ya no queda nadie en marcha que pueda desbloquear nada." + (w && f ? " Lo que falta en " + cod(w.v.nombre) + " no lo va a restar nadie." : "") + " Go se da cuenta y para el programa."); }
        if (D.fin.motivo === "panico" && varias && quien.nombre !== "main" && ant.goroutines.some(g => g.nombre === "main" && g.pila.some(f => f.pendiente && f.pendiente.length))) x.push("El " + cod("defer") + " de " + cod("main") + ", con su " + cod("recover") + ", no llega a hacerse: el pánico es de " + nombre + ", no de " + cod("main") + ", y un " + cod("recover") + " solo para los pánicos de su propia goroutine.");
        return x.join(" "); }
    } else if (escribe && conPrueba && !paso) { /* lo que se escribe al acabar lo cuenta el final de las pruebas */ }
    else if (escribe && conPrueba && /^goos: /.test(escribe)) { const n = (escribe.match(/^(Benchmark\S*)/m) || [])[1];
      x.push(cod("testing") + " escribe dónde se mide: el sistema (" + cod("goos") + "), el procesador (" + cod("goarch") + " y " + cod("cpu") + ")" + (n ? ", y el nombre, " + cod(n) + ". Las vueltas y el tiempo los escribirá en la misma línea, al acabar" : "") + "."); }
    else if (escribe && conPrueba && /^\s+\S+\.go:\d+: /.test(escribe)) x.push("Se escribe " + enseña(escribe.trim()) + ".");
    else if (escribe && (!D.fin.motivo || paso || D.fin.motivo === "acaba")) x.push(varias ? nombre + " escribe " + enseña(escribe) + "." : "El programa escribe " + enseña(escribe) + ".");
    if (conPrueba && FATAL.test(lineas[ant.linea - 1])) { const f = lineas[ant.linea - 1].trim().replace(/\(.*$/, ""), salta = /Skip/.test(f);
      x.push(cod(f) + (salta ? " apunta que la prueba se salta" : " apunta que la prueba ha fallado") + (/Now$/.test(f) ? "" : ", escribe el mensaje") + " y <b>la corta ahí</b>: llama a " + cod("runtime.Goexit") + ", que acaba la goroutine de la prueba sin dejar que siga. Lo que queda de " + cod(quien.pila[0].funcion) + " no se ejecuta; sus " + cod("defer") + ", sí."); }
    if (!paso && conPrueba && D.fin.motivo === "acaba" && tDe(quien) && tDe(quien).clase === "banco") {
      const b = tDe(quien), antes = /^goos: /.test(D.fin.escribe || ""), l0 = (D.pasos.map(p => p.escribe || "").join("") + (D.fin.escribe || "")).split("\n").find(l => /^Benchmark/.test(l)),
        linea = l0 && (/ns\/op/.test(l0) ? l0 : l0 + "\t… ns/op");
      return cod(quien.nombre) + " ha acabado, con " + cod("b.N = " + b.medida[0]) + ". " + cod("testing") + (antes ? " escribe dónde se ha medido y la línea de la medida" : " acaba la línea de la medida") + (linea ? ", " + cod(linea.replace(/\s+/g, " ")) : "") + ": el nombre, las vueltas y lo que tardó cada una, de media. Aquí no lo sabe: el reloj del visualizador no corre, y en tu ordenador saldría otro número cada vez. Las medidas de verdad están en el texto. Acaba con " + cod("PASS") + ", y " + cod("go test") + " añade la línea del paquete.";
    }
    if (!paso && conPrueba && D.fin.motivo === "acaba") {
      const ok = !D.fin.codigo;
      const lineasFin = (D.fin.escribe || "").split("\n").filter(l => /^\s*--- /.test(l)).map(l => l.trim());
      if (!quien.nombre.includes("/")) x.unshift("La prueba " + cod(quien.nombre) + " ha acabado, " + (tDe(quien) && tDe(quien).fallada ? "con fallos" : "sin fallar") + ".");
      x.push(cod("testing") + " escribe el resultado de cada una" + (lineasFin.length ? ", " + lista(lineasFin.map(cod)) : "") + ". Y como ya no quedan más pruebas, " + cod(ok ? "PASS" : "FAIL") + (ok ? ": todas han ido bien" : ": alguna ha fallado") + ". " + cod("go test") + " añade la línea del paquete, y acaba con el código " + D.fin.codigo + ".");
      return x.join(" ");
    }
    if (!paso) {
      if (D.fin.motivo === "panico") { x.push("En la línea " + ant.linea + " el programa entra en <b>pánico</b> y se para."); if (D.fin.motivo === "panico" && varias && quien.nombre !== "main" && ant.goroutines.some(g => g.nombre === "main" && g.pila.some(f => f.pendiente && f.pendiente.length))) x.push("El " + cod("defer") + " de " + cod("main") + ", con su " + cod("recover") + ", no llega a hacerse: el pánico es de " + nombre + ", no de " + cod("main") + ", y un " + cod("recover") + " solo para los pánicos de su propia goroutine."); }
      else if (D.fin.motivo === "atasco" && /^\s*select\s*\{\s*\}\s*$/.test(lineas[ant.linea - 1]) && !varias) x.push("<b>Atasco.</b> Un " + cod("select") + " sin casos no tiene nada que esperar: " + cod("main") + " se queda esperando para siempre, y ya no queda nadie en marcha. Go se da cuenta y para el programa.");
      else if (D.fin.motivo === "atasco") { const lk = lineas[ant.linea - 1].match(LOCK), c = lk && candadoDe(quien, lk[1]);
        if (c) { const d = D0.get(c.dir), O = d && ant.goroutines.find(g => g.nombre === d), wl = O && esperaCandado(O) && lineas[O.pila[0].linea - 1].match(LOCK), c2 = wl && candadoDe(O, wl[1]);
          x.push(nombre + " quiere cerrar " + nomCandado(lk[1], c.dir) + ", pero está cerrado" + (!d ? "." : !O ? ": lo cerró " + cod(d) + ", que ya ha acabado sin abrirlo. Nadie lo va a abrir." :
            c2 && D0.get(c2.dir) === quien.nombre ? ": lo tiene " + cod(d) + ", que a su vez espera " + nomCandado(wl[1], c2.dir) + ", que tiene " + nombre + ". Ninguno de los dos va a soltar el que tiene." : ": lo tiene " + cod(d) + "."));
          x.push("<b>Atasco.</b> Todas las goroutines esperan, y ya no queda nadie en marcha que pueda desbloquear nada. Go se da cuenta y para el programa."); }
        else x.push("<b>Atasco.</b> " + (varias ? "Todas las goroutines esperan" : cod("main") + " espera en la línea " + ant.linea) + ", y ya no queda nadie en marcha que pueda desbloquear nada. Go se da cuenta y para el programa."); }
      else {
        const quedan = ant.goroutines.filter(g => g.id !== 1 && g.id !== ant.g);
        x.push(quedan.length && ant.g === 1 ? cod("main") + " acaba, y con ella el programa entero. " + lista(quedan.map(g => cod(g.nombre))) + (quedan.length > 1 ? " se quedan" : " se queda") + " a medias." : "Se acaba " + cod("main") + ", y con ella el programa.");
      }
      return x.join(" ");
    }
    // una entrega por un canal: alguien que esperaba recibir deja de esperar
    const sueltan = ant.goroutines.filter(g => g.estado === "espera" && (g.espera === "recibir" || g.espera === "select") && gDe(paso, g.id) && gDe(paso, g.id).estado !== "espera");
    const env = lineas[ant.linea - 1].match(/^\s*[\w.]+\s*<-\s*(.+?)\s*$/), cierra = lineas[ant.linea - 1].match(/^\s*close\((.+)\)/);
    if (env && sueltan.length) {
      const v = quien.pila[0] && quien.pila[0].variables.find(v => v.nombre === env[1]);
      x.push(nombre + " entrega " + cod(v ? texto(v) : env[1]) + " por el canal, y " + lista(sueltan.map(g => cod(g.nombre))) + " ya puede seguir.");
    } else if (cierra) x.push(suj + (varias ? "cierra" : "Se cierra") + " el canal " + cod(cierra[1]) + (sueltan.length ? ", y " + lista(sueltan.map(g => cod(g.nombre))) + " deja de esperar" : "") + ".");
    // ── canales: la repisa (un canal con búfer), recoger, y el canal cerrado ──
    const canalesDe = p => { const m = new Map(); if (p) p.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(v => { if (v.clase === "canal" && v.ptr && !m.has(v.ptr)) m.set(v.ptr, v); }))); return m; };
    const CA = canalesDe(ant), CP = canalesDe(paso), callados = new Set();
    const varEn = (g, n) => g && g.pila[0] && g.pila[0].variables.find(v => v.nombre === n);
    const linCan = lineas[ant.linea - 1], envC = linCan.match(/^\s*([\w.]+)\s*<-\s*(.+?)\s*$/);
    const entregan = paso ? ant.goroutines.filter(g => g.estado === "espera" && g.espera === "entregar" && gDe(paso, g.id) && gDe(paso, g.id).estado !== "espera") : [];
    const ofrece = g => { const m = g.pila[0] && lineas[g.pila[0].linea - 1].match(/^\s*[\w.]+\s*<-\s*(.+?)\s*$/); if (!m) return null; const v = varEn(g, m[1]); return v ? texto(v) : m[1]; };
    let sinDecide = false;
    if (envC && !sueltan.length) { const c = varEn(quien, envC[1]), a = c && CA.get(c.ptr), b = c && CP.get(c.ptr);
      if (a && b && b.cap && b.len > a.len) x.push(suj + (varias ? "deja " : "Deja ") + cod(texto(b.elementos[b.elementos.length - 1])) + " en el canal " + cod(envC[1]) + ", sin esperar a nadie: " + (b.len === b.cap ? "ya está lleno, " + b.len + " de " + b.cap : "hay " + b.len + " de " + b.cap) + "."); }
    // ── select: mira sus casos y entra en el que esté listo ──
    const SL = selDe(ant.linea), mismoMarco = paso && paso.g === ant.g && gDe(paso, ant.g) && gDe(paso, ant.g).pila.length === quien.pila.length;
    const evalSel = SL && mismoMarco && ant.linea !== SL.linea && (paso.linea === SL.linea || SL.casos.some(c => c.linea === paso.linea));
    const ORD = ["primero", "segundo", "tercero", "cuarto", "quinto", "sexto"];
    const listo = (g, c) => { if (c.def) return false; const k = canalDe(c); if (!k || /^time\./.test(k.ch)) return false; const v = varEn(g, k.ch); if (!v) return false; if (!v.ptr) return false; const a = CA.get(v.ptr); if (!a) return false;
      if (k.envia) return (a.cap && a.len < a.cap) || ant.goroutines.some(h => h.estado === "espera" && (h.espera === "recibir" || h.espera === "select") && h.pila[0] && lineas[h.pila[0].linea - 1].includes("<-") && h.pila[0].variables.some(w => w.ptr === v.ptr));
      return a.len > 0 || a.cerrado || ant.goroutines.some(h => h.estado === "espera" && h.espera === "entregar" && h.pila[0] && (m => m && (varEn(h, m[1]) || {}).ptr === v.ptr)(lineas[h.pila[0].linea - 1].match(/^\s*([\w.]+)\s*<-/))); };
    const sacaDe = c => { const k = canalDe(c), v = k && !k.envia && varEn(quien, k.ch), a = v && CA.get(v.ptr), b = v && CP.get(v.ptr); return a && b && a.len > b.len ? " Saca " + cod(texto(a.elementos[0])) + " de " + cod(k.ch) + "." : ""; };
    if (evalSel) { const i = SL.casos.findIndex(c => c.linea === ant.linea);
      x.push(i === 0 ? "Llega a un " + cod("select") + " con " + SL.casos.length + " casos, y los prepara uno a uno. El primero: " + describe(SL.casos[0]) + "." : "El " + ORD[i] + ": " + describe(SL.casos[i]) + "."); }
    else if (SL && mismoMarco && ((casoCon(paso.linea) && casoCon(paso.linea).s === SL) || (ant.linea === SL.linea && (paso.linea >= SL.fin || paso.linea < SL.linea)))) {
      const baja = c => { const k = canalDe(c), v = k && !k.envia && varEn(quien, k.ch), a = v && CA.get(v.ptr), b = v && CP.get(v.ptr); return a && b && a.len > b.len; };
      const X = casoCon(paso.linea) && casoCon(paso.linea).s === SL ? casoCon(paso.linea).c : SL.casos.find(baja) || SL.casos.find(c => listo(quien, c)) || SL.casos[0];
      // si el caso elegido entrega por un canal: qué entrega, y quién lo recoge
      const entregaDe = c => { const k = canalDe(c), m = k && k.envia && c.texto.match(/<-\s*(.+?)\s*:?\s*$/); if (!m) return "";
        const val = varEn(quien, m[1].trim()), rec = ant.goroutines.find(h => h.id !== ant.g && h.estado === "espera" && (h.espera === "recibir" || h.espera === "select") && !((gDe(paso, h.id) || {}).estado === "espera"));
        return " Entrega " + cod(val ? texto(val) : m[1].trim()) + " por " + cod(k.ch) + (rec ? ", y " + cod(rec.nombre) + " ya puede seguir." : "."); };
      const cerrado = (k => { const v = k && !k.envia && varEn(quien, k.ch), a = v && CA.get(v.ptr); return a && a.cerrado && !a.len; })(canalDe(X));
      const yCerrado = cerrado ? " El canal " + cod(canalDe(X).ch) + " está cerrado y vacío: recoger no espera, y da el valor cero." : "";
      if (ant.linea === SL.linea) { const ls = SL.casos.filter(c => listo(quien, c));
        x.push(X.def ? "No hay nada listo. Como el " + cod("select") + " tiene " + cod("default") + ", no espera: va ahí." :
          ls.length > 1 ? "Están listos " + lista(ls.map(nombreCaso)) + ": el " + cod("select") + " elige uno al azar, y le toca a " + nombreCaso(X) + "." + sacaDe(X) :
          "Ya está listo " + nombreCaso(X) + ": entra en ese caso." + sacaDe(X) + entregaDe(X) + yCerrado); }
      else { const C = SL.casos.find(c => c.linea === ant.linea);
        if (X.def) x.push("Mira " + nombreCaso(C) + ": no hay nada listo. Como el " + cod("select") + " tiene " + cod("default") + ", no espera: va ahí.");
        else x.push("Mira " + nombreCaso(X) + ": ya está listo, y entra en ese caso."); }
    }
    const recM = !evalSel && !envC && paso && gDe(paso, ant.g) && (linCan.match(/^\s*for\s+(?:(\w+)\s*:?=\s*)?range\s+([\w.]+)\s*\{\s*$/) || linCan.match(/^\s*(?:(\w+)(?:\s*,\s*(\w+))?\s*:?=\s*)?.*?<-\s*([\w.]+)/));
    if (recM) {
      const esRange = /^\s*for\b/.test(linCan), cn = esRange ? recM[2] : recM[3], p = recM[1], ok = esRange ? null : recM[2];
      const c = varEn(quien, cn), a = c && CA.get(c.ptr), b = c && CP.get(c.ptr), aqui = gDe(paso, ant.g), nueva = n => n && varEn(aqui, n);
      if (a && b && aqui.pila.length === quien.pila.length) {
        if (a.len === 0 && a.cerrado && !entregan.length) {
          if (esRange && !(paso.linea > ant.linea && paso.linea < fin(ant.linea))) { x.push("El canal " + cod(cn) + " está cerrado y vacío: se acaba el " + cod("for") + "."); sinDecide = true; }
          else if (!esRange) { const pv = nueva(p), okv = nueva(ok);
            x.push("El canal " + cod(cn) + " está cerrado y vacío: recoger no espera" + (pv ? ". " + cod(p) + " se queda con el valor cero, " + cod(texto(pv)) + (okv ? ", y " + cod(ok + " = " + okv.valor) + " lo avisa." : ".") : ", y da el valor cero."));
            if (pv) callados.add(p); if (okv) callados.add(ok); }
        } else if (a.cap && a.len) {
          const g2 = entregan[0];
          const iE = x.findIndex(s => / escribe /.test(s)), sE = iE >= 0 ? x.splice(iE, 1)[0] : null;
          x.push(suj + (varias ? "saca " : "Saca ") + cod(texto(a.elementos[0])) + " del canal " + cod(cn) + ", el primero que entró" + (g2 ? ". En el hueco que deja entra " + cod(texto(b.elementos[b.elementos.length - 1])) + ", el que " + cod(g2.nombre) + " esperaba para dejar, y " + cod(g2.nombre) + " ya puede seguir." : ": " + (b.len ? "queda " + b.len + " de " + b.cap : "se queda vacío") + "."));
          if (sE) x.push(sE);
          if (p) callados.add(p);
        } else if (entregan.length) {
          const g2 = entregan[0], v = ofrece(g2);
          x.push(nombre + " recoge " + cod(v || "lo que hay") + ", que " + cod(g2.nombre) + " tenía en la mano, y " + cod(g2.nombre) + " ya puede seguir.");
          if (p) callados.add(p);
        }
      }
    }
    if (ahora && ahora.pila.length) {
      const pa = quien.pila, pn = ahora.pila;
      const args = pn[0].variables.filter(v => v.argumento), arg = v => v.clase === "funcion" && v.valor ? cod(v.nombre) + ", " + funcion(v.valor) : v.clase === "puntero" && en(DIRS, v) ? cod(v.nombre) + ", la dirección de " + aQuien(v) : v.clase === "interfaz" && v.dentro ? cod(v.nombre) + ", que guarda un valor de tipo " + cod(v.dentro.tipo) : cod(v.nombre + " = " + texto(v));
      const con = args.length ? " con " + (xs => xs.slice(0, -1).some(s => s.includes(",")) ? xs.slice(0, -1).join(", ") + ", y " + xs[xs.length - 1] : lista(xs))(args.map(arg)) : "";
      // un método: (*Plato).Subir recibe la dirección de la ficha; Plato.ParaCeliacos, una copia
      const met = pn[0].funcion.match(/^(?:\((\*)(\w+)(?:\[[^\]]*\])?\)|(\w+)(?:\[[^\]]*\])?)\.(\w+)$/), rec = met && args[0] && args[0].tipo.replace(/\[.*\]$/, "") === (met[1] ? "*" + met[2] : met[3]) ? args[0] : null;
      const finInit = conPaquete && pa.some(f => f.funcion === "main.init") && !pn.some(f => f.funcion === "main.init");
      const deInit = conPaquete && pa.length === 1 && pa[0].funcion === "init" && pn[0].funcion !== "init";
      const otroInit = conPaquete && pa.length === 1 && pn.length === 1 && pa[0].funcion === "init" && pn[0].funcion === "init" && /^\s*\}\s*$/.test(lineas[ant.linea - 1]) && paso.linea > ant.linea;
      if (finInit) {
        const d = ant.devuelve;
        if (pa[0].funcion !== "main.init") x.push(cod(pa[0].funcion) + (d && d.length ? " devuelve " + devuelto(d) : " acaba") + ", y se borra su marco.");
        x.push(...cambiaPaquete(ant, paso)); paqueteDicho = true;
        x.push("Con eso acaba " + cod("main.init") + ": todas las variables del paquete tienen ya su valor. " + (pn[0].funcion === "init" ? "Ahora Go llama a tu " + cod("init") + "." : "Ahora sí, Go llama a " + cod("main") + "."));
      } else if (otroInit) x.push("Ese " + cod("init") + " ha llegado al final: se borra su marco. Go llama al siguiente " + cod("init") + ", en el orden en que están escritos.");
      else if (deInit) x.push(cod("init") + " ha llegado al final: se borra su marco. Ahora sí, Go llama a " + cod("main") + ".");
      else if (pn.length > pa.length) {
        const mismas = pn.filter(m => m.funcion === pn[0].funcion).length;
        const lit = pn[0].funcion.match(/^(.+)\.func\d+$/);
        if (lit && pn[1] && pn[1].funcion === lit[1] && pa[0].funcion === lit[1] && pa[0].pendiente && pa[0].pendiente.includes(pn[0].linea)) {
          let panico = false;
          for (let j = k; j < pasos.length; j++) { const g = gDe(pasos[j], ant.g); if (!g || g.pila.length < pn.length) break;
            if (g.pila[0].variables.some(v => v.clase === "interfaz" && v.dentro && /\brecover\(\)/.test(lineas[v.linea - 1] || ""))) { panico = true; break; } }
          x.push((panico ? "En la línea " + ant.linea + " el programa entra en <b>pánico</b>. Antes de pararse, " + cod(lit[1]) + " hace" : cod(lit[1]) + " va a acabar. Antes, hace") + " lo que tenía pendiente: la función sin nombre del " + cod("defer") + ".");
          const vistas = pn[0].variables.filter(v => pn[1].variables.some(w => w.dir === v.dir && w.nombre === v.nombre));
          if (vistas.length) x.push("Dentro se ve " + lista(vistas.map(v => cod(v.nombre))) + ": " + (vistas.length > 1 ? "son las mismas variables" : "es la misma variable") + " de " + cod(lit[1]) + ", que la función de dentro ve desde fuera.");
        }
        else if (!varias && mismas > 1) x.push(cod(pa[0].funcion) + " se llama a sí misma" + con + ". Ya hay " + mismas + " marcos de " + cod(pn[0].funcion) + ", uno encima de otro, cada uno con sus variables.");
        else if (rec) {
          const otros = args.slice(1).map(arg), linea = lineas[ant.linea - 1];
          const via = linea.match(new RegExp("([\\w.]+(?:\\[\\d+\\])?)\\." + met[4] + "\\(")), iv = via && [...DIRS.values()].flat().find(d => d.nombre === via[1] && d.funcion !== pn[0].funcion && d.v.clase === "interfaz");
          let s = iv && iv.v.dentro ? cod(via[1]) + " guarda un valor de tipo " + cod(iv.v.dentro.tipo) + ", así que se llama al método " + cod(met[4]) + " de " + cod(iv.v.dentro.tipo) + ". " :
            met[4] === "String" && /\bfmt\.\w*(Print|print)/.test(linea) ? cod(linea.match(/fmt\.\w+/)[0]) + " ve que lo que recibe tiene un método " + cod("String() string") + ", y lo llama para saber qué escribir. " :
            met[4] === "Error" && /\bfmt\.\w*(Print|print|Errorf)/.test(linea) ? cod(linea.match(/fmt\.\w+/)[0]) + " ve que lo que recibe es un error, y llama a su método " + cod("Error()") + " para saber qué texto " + (/Errorf/.test(linea) ? "poner." : "escribir.") + " " :
            (varias ? nombre + " llama" : "Se llama") + " al método " + cod(met[4]) + ". ";
          if (met[1]) { const d = en(DIRS, rec); s += d ? "Su receptor, " + cod(rec.nombre) + ", es la dirección de " + aQuien(rec) + (linea.includes("&" + d.nombre.split(/[.[]/)[0]) ? "" : ": como el método la pide, Go la toma por ti") + "." :
            dentroDe(rec.ptr) ? "Su receptor, " + cod(rec.nombre) + ", es la dirección de " + aQuien(rec) + "." : "Su receptor, " + cod(rec.nombre) + ", es la dirección de un " + cod(met[2]) + " sin nombre" + (rec.dentro ? ", " + cod(texto(rec.dentro)) : "") + "."; }
          else { const de = iv ? null : [...DIRS.values()].flat().find(d => d.funcion !== pn[0].funcion && d.v.tipo === rec.tipo && texto(d.v) === texto(rec)); s += "Su receptor, " + cod(rec.nombre) + ", es " + (iv ? "una copia de lo que hay dentro de " + cod(via[1]) : de ? "una copia de " + cod(de.nombre) : "una copia de la ficha") + "."; }
          x.push(s + (otros.length ? " Y " + lista(otros) + "." : ""));
        }
        else {
          const lin = lineas[ant.linea - 1], fv = pa[0].variables.find(v => v.clase === "funcion" && v.valor === pn[0].funcion && new RegExp("\\b" + v.nombre + "\\(").test(lin));
          const y = args.find(v => v.clase === "funcion" && cuerpoFor(v.valor));
          if (y && /^\s*for .*\brange\b/.test(lin)) x.push("El " + cod("for") + " llama al iterador, " + funcion(pn[0].funcion) + ", y le pasa " + cod(y.nombre) + ": el cuerpo del bucle, que Go ha convertido en una función, " + cod(y.valor) + ".");
          else if (cuerpoFor(pn[0].funcion) && fv) { const vs = pn[0].variables.filter(v => !pn.slice(1).some(f => f.variables.some(w => w.dir === v.dir)));
            x.push("El iterador llama a " + cod(fv.nombre + "(" + vs.map(texto).join(", ") + ")") + ": se ejecuta una vuelta del " + cod("for") + (vs.length ? ", con " + lista(vs.map(v => cod(v.nombre + " = " + texto(v)))) : "") + "."); }
          else if (fv) x.push((varias ? nombre + " llama" : "Se llama") + " a " + cod(fv.nombre) + ", que guarda " + funcion(fv.valor) + (con ? "," + con : "") + ".");
          else x.push((varias ? nombre + " llama" : "Se llama") + " a " + cod(base(pn[0].funcion)) + con + ".");
          // dentro de una closure se ven las variables que se lleva de fuera
          if (sinNombre(pn[0].funcion)) {
            const vistas = pn[0].variables.filter(v => !v.argumento).map(v => { const f = pn.slice(1).find(f => f.variables.some(w => w.dir === v.dir && w.nombre === v.nombre)), e = fv && (fv.elementos || []).find(e => e.nombre === v.nombre);
              const de = pn[0].funcion.replace(/\.func\d+$/, ""), ini = (j => { for (; j > 0 && !/\bfunc\(/.test(lineas[j - 1]); j--); return j; })(paso.linea);
              if (!f && !e && v.linea && v.linea < ini) return cod(v.nombre + " = " + texto(v)) + ", que se lleva de " + cod(de);
              if (!f && !e) return null;
              return f ? cod(v.nombre) + ": es la misma variable de " + cod(f.funcion) : e && e.escapa ? cod(v.nombre) + ": la que se lleva " + cod(fv.nombre) + ", en el montón. Vale " + cod(texto(v)) : e ? cod(v.nombre) + ", la copia que lleva guardada " + cod(fv.nombre) + ": vale " + cod(texto(v)) : null; }).filter(Boolean);
            if (vistas.length) x.push("Dentro se ve " + vistas.join("; y ") + ".");
            const ini = (j => { for (; j > 0 && !/\bfunc\(/.test(lineas[j - 1]); j--); return j; })(paso.linea), propias = pn[0].variables.filter(v => !v.argumento && v.linea >= ini && !pn.slice(1).some(f => f.variables.some(w => w.dir === v.dir)) && !(fv && (fv.elementos || []).some(e => e.nombre === v.nombre)));
            if (propias.length) x.push((propias.length > 1 ? "Aparecen " : "Aparece ") + lista(propias.map(v => cod(v.nombre + " = " + texto(v)))) + ".");
          }
        }
        // una función genérica: ¿qué copia de las que hizo Go al compilar?
        if (generica(pn[0].funcion)) {
          const vista = pasos.slice(0, k).some(p => p.goroutines.some(g => g.pila.some(f => f.funcion === pn[0].funcion)));
          const antes = vista && pasos.slice(0, k).map(p => p.goroutines.map(g => g.pila.find(f => f.funcion === pn[0].funcion)).find(Boolean)).find(Boolean);
          const a0 = antes && antes.variables.find(v => v.argumento), b0 = pn[0].variables.find(v => v.argumento && a0 && v.nombre === a0.nombre);
          const otro = a0 && b0 && a0.tipo !== b0.tipo ? " Aunque ahora " + cod(b0.nombre) + " es un " + cod(b0.tipo) + ", y antes era un " + cod(a0.tipo) + ": para Go tienen la misma forma." : "";
          x.push(vista ? "Go usa otra vez la misma copia, " + cod(pn[0].funcion) + ", la de " + lista(formas(pn[0].funcion)) + "." + otro :
            "Va a la copia de " + cod(base(pn[0].funcion).replace(/^\(\*?(\w+)\)\./, "$1.")) + " que Go compiló para " + lista(formas(pn[0].funcion)) + ": " + cod(pn[0].funcion) + ".");
        }
      } else if (pn.length < pa.length) {
        const da = dirsDe(ant), d = ant.devuelve && ant.devuelve.map(v => v.clase === "puntero" && en(da, v) ? Object.assign({}, v, { clase: "puntero-a", valor: "la dirección de " + en(da, v).nombre }) : v), otra = pn[0].funcion === pa[0].funcion;
        const rompe = /^\s*break\s*$/.test(lineas[ant.linea - 1]);
        if (cuerpoFor(pa[0].funcion)) x.push((rompe ? "El " + cod("break") + " acaba esta vuelta y el bucle entero: " + cod("yield") + " devuelve " + cod("false") + " al iterador, que quiere decir «no quiero más»." :
          "Acaba la vuelta, y " + cod("yield") + " devuelve " + cod("true") + " al iterador: «quiero más».") + " Se borra el marco de " + cod(pa[0].funcion) + ", y se sigue en " + cod(pn[0].funcion) + ", por donde iba.");
        else if (pa[0].variables.some(v => v.argumento && v.clase === "funcion" && cuerpoFor(v.valor))) x.push("El iterador, " + cod(pa[0].funcion) + ", ha acabado, y con él el " + cod("for") + ". Se borra su marco.");
        else if (!(d && d.length) && /^\s*return func\(/.test(lineas[ant.linea - 1])) { const quedan = pa[0].variables.filter(v => v.escapa);
          x.push(cod(pa[0].funcion) + " devuelve la función sin nombre que acaba de escribir, y se borra su marco." + (quedan.length ? " Pero " + lista(quedan.map(v => cod(v.nombre))) + (quedan.length > 1 ? " no desaparecen: estaban" : " no desaparece: estaba") + " en el montón, y esa función " + (quedan.length > 1 ? "se las lleva." : "se la lleva.") : "") + " Se sigue en " + cod(pn[0].funcion) + "."); }
        else x.push((d && d.length ? cod(pa[0].funcion) + " devuelve " + devuelto(d) + ", y se borra" : acaba ? "Se borra" : cod(pa[0].funcion) + " ha acabado: se borra") + " su marco, con sus variables." +
          (otra ? " Se sigue en la llamada anterior a " + cod(pn[0].funcion) + (paso.devuelve && /^\s*return\b/.test(lineas[paso.linea - 1]) ? ", que devuelve eso mismo." : ".") :
            " Se sigue en " + cod(pn[0].funcion) + (paso.vuelve ? ", en la línea " + paso.linea + ", justo donde se llamó." : ".")));
      }
      // la función ha devuelto, y en la misma línea de quien la llamó se la llama otra vez: carne(), carne()
      const otraVez = pn.length === pa.length && pn.length > 1 && pa[0].funcion === pn[0].funcion && /^\s*return\b/.test(lineas[ant.linea - 1]) && paso.linea <= ant.linea;
      if (otraVez) {
        const d = ant.devuelve, lin = lineas[pn[1].linea - 1], fv = pn[1].variables.find(v => v.clase === "funcion" && v.valor === pn[0].funcion && new RegExp("\\b" + v.nombre + "\\(").test(lin));
        const nargs = pn[0].variables.filter(v => v.argumento);
        x.push(cod(pa[0].funcion) + (d && d.length ? " devuelve " + devuelto(d) : " acaba") + ", y se borra su marco. En la misma línea, " + cod(pn[1].funcion) + " vuelve a llamar a " + cod(fv ? fv.nombre : pn[0].funcion) + (nargs.length ? ", ahora con " + lista(nargs.map(v => cod(v.nombre + " = " + texto(v)))) : "") + ": un marco nuevo.");
        const vistas = pn[0].variables.filter(v => !v.argumento && pa[0].variables.some(u => u.dir === v.dir && u.nombre === v.nombre));
        if (vistas.length) x.push("Dentro se ve otra vez " + lista(vistas.map(v => cod(v.nombre + " = " + texto(v)))) + ": " + (vistas.length > 1 ? "las mismas variables" : "la misma variable") + ".");
      }
      const a = pa[pa.length - pn.length], b = pn[0];
      if (!otraVez && a && a.funcion === b.funcion && pn.length <= pa.length) {
        const nuevas = b.variables.filter(v => !a.variables.some(u => igual(u, v)));
        const otras = b.variables.filter(v => { const u = a.variables.find(u => igual(u, v)); return u && texto(u) !== texto(v); });
        const cp = lineas[ant.linea - 1].match(/^\s*(\w+)\s*:?=\s*(\w+)\s*$/), copiaDe = cp && b.variables.find(u => u.nombre === cp[2] && (u.clase === "array" || u.clase === "struct"));
        if (copiaDe && nuevas.length === 1 && nuevas[0].nombre === cp[1]) { x.push("Aparece " + cod(cp[1]) + ": una copia entera de " + cod(cp[2]) + ", con sus " + (copiaDe.clase === "array" ? copiaDe.len + " valores" : copiaDe.elementos.length + " campos" + (copiaDe.bytes ? " y sus " + copiaDe.bytes.length / 2 + " bytes" : "")) + ", en otro sitio de la memoria."); nuevas.length = 0; }
        // una ficha nueva que es igual que otra que sale en la línea: una copia (como la p de un for … range)
        const copiaDeQuien = v => { if (v.clase !== "struct" && v.clase !== "interfaz") return null; const d = [...DIRS.values()].flat().find(d => d.v !== v && d.v.dir !== v.dir && d.v.tipo === v.tipo && texto(d.v) === texto(v) && new RegExp("\\b" + d.nombre.split(/[.[]/)[0] + "\\b").test(lineas[ant.linea - 1])); return d ? d.nombre : null; };
        const recupera = v => /\brecover\(\)/.test(lineas[ant.linea - 1]) && v.dentro ? cod("recover()") + " para el pánico y devuelve lo que lo causó, un valor de tipo " + cod(v.dentro.tipo) : null;
        const ceros = nuevas.length === 1 && nuevas[0].clase === "struct" && !esWG(nuevas[0]) && /^\s*var\s+\w+\s+[\w.]+\s*$/.test(lineas[ant.linea - 1]);
        const busca = lineas[ant.linea - 1].match(/^\s*(\w+),\s*(\w+)\s*:=\s*(\w+)\[(.+)\]\s*$/), okv = busca && nuevas.find(v => v.nombre === busca[2] && v.clase === "bool");
        if (okv && b.variables.some(u => u.nombre === busca[3] && u.clase === "mapa")) {
          const val = nuevas.find(v => v.nombre === busca[1]);
          x.push(okv.valor === "true" ? "La clave " + cod(busca[4]) + " está en " + cod(busca[3]) + ": " + cod(busca[1] + " = " + texto(val)) + " y " + cod(busca[2] + " = true") + "." :
            "La clave " + cod(busca[4]) + " no está en " + cod(busca[3]) + ". " + cod(busca[1]) + " se queda con el valor cero, " + cod(texto(val)) + ", y " + cod(busca[2] + " = false") + " lo avisa.");
          nuevas.length = 0;
        }
        const aserta = lineas[ant.linea - 1].match(/^\s*(\w+),\s*(\w+)\s*:=\s*(.+)\.\(([\w.*]+)\)\s*$/), okt = aserta && nuevas.find(v => v.nombre === aserta[2] && v.clase === "bool");
        if (okt) {
          const val = nuevas.find(v => v.nombre === aserta[1]), de = [...DIRS.values()].flat().find(d => d.nombre === aserta[3]), dt = de && de.v.dentro ? de.v.dentro.tipo : null;
          x.push(okt.valor === "true" ? "Dentro de " + cod(aserta[3]) + " hay un valor de tipo " + cod(aserta[4]) + ": " + cod(aserta[1]) + " se queda con él, " + cod(texto(val)) + ", y " + cod(aserta[2] + " = true") + "." :
            "Dentro de " + cod(aserta[3]) + " no hay un valor de tipo " + cod(aserta[4]) + (dt ? ", sino de tipo " + cod(dt) : "") + ". " + cod(aserta[1]) + " se queda con el valor cero, " + cod(texto(val)) + ", y " + cod(aserta[2] + " = false") + " lo avisa.");
          nuevas.length = 0;
        }
        for (const v of [...nuevas]) if (callados.has(v.nombre)) nuevas.splice(nuevas.indexOf(v), 1);
        const lin = lineas[ant.linea - 1], pos = v => { const m = lin.match(new RegExp("\\b" + v.nombre + "\\b")); return m ? m.index : 1e9; };
        nuevas.sort((p, q) => pos(p) - pos(q));
        nuevas.filter(v => v.clase === "funcion" && /^context\.With\w+\.func\d+$/.test(v.valor || "")).forEach(v => { const c = nuevas.find(w => w.clase === "contexto" && w.linea === v.linea);
          nuevas.splice(nuevas.indexOf(v), 1); v.anula = c ? c.nombre : "el contexto"; });
        nuevas.filter(v => v.clase === "contexto").forEach(v => { const l = lineas[(v.linea || ant.linea) - 1] || "", w = l.match(/context\.(With\w+)\(/), pl = l.match(/WithTimeout\([^,]+,\s*(.+)\)\s*$/);
          if (!w) return; nuevas.splice(nuevas.indexOf(v), 1);
          x.push("Aparece " + cod(v.nombre) + (varias ? " en " + nombre : "") + ", un " + cod("context.Context") + " hecho con " + cod("context." + w[1]) + ": un aviso que se puede pasar a otras goroutines para decirles que lo dejen. Está vivo." +
            (v.padre && CTXN.get(v.padre) && CTXN.get(v.padre) !== v.nombre ? " Es hijo de " + cod(CTXN.get(v.padre)) + ": si se anula " + cod(CTXN.get(v.padre)) + ", se anula también." : "") +
            (pl ? " Tiene plazo: se anulará solo cuando pasen " + cod(pl[1].trim()) + "." : "")); });
        b.variables.filter(v => v.anula && !a.variables.some(u => igual(u, v))).forEach(v => x.push("Y " + cod(v.nombre) + " es la función que lo anula: cuando se llame, " + cod(v.anula) + " se anulará."));
        const cds = nuevas.filter(esCandado);
        if (cds.length) { x.push((cds.length > 1 ? "Aparecen " + lista(cds.map(v => cod(v.nombre))) + ", dos candados" : "Aparece " + cod(cds[0].nombre) + ", un candado") + " (" + cod("sync.Mutex") + ")" + (varias ? " en " + nombre : "") + ". " + (cds.length > 1 ? "Empiezan abiertos." : "Empieza abierto.")); cds.forEach(v => nuevas.splice(nuevas.indexOf(v), 1)); }
        nuevas.filter(v => v.atomico).forEach(v => { x.push("Aparece " + cod(v.nombre) + (varias ? " en " + nombre : "") + ", un " + cod(v.tipo) + ": un número que se lee y se cambia de un solo golpe. Empieza en " + v.valor + "."); nuevas.splice(nuevas.indexOf(v), 1); });
        nuevas.filter(esWG).forEach(v => { x.push("Aparece " + cod(v.nombre) + (varias ? " en " + nombre : "") + ", un " + cod("sync.WaitGroup") + ": un contador de lo que falta por acabar. Empieza en 0."); nuevas.splice(nuevas.indexOf(v), 1); });
        for (const v of [...nuevas]) { const f = ahora.pila.slice(1).find(f => f.variables.some(w => w.dir === v.dir && w.nombre === v.nombre));
          if (f) { x.push("Aparece " + cod(v.nombre) + ": es la misma " + cod(v.nombre) + " de " + cod(f.funcion) + ", que la función de dentro ve desde fuera."); nuevas.splice(nuevas.indexOf(v), 1); } }
        if (nuevas.length) x.push((nuevas.length > 1 ? "Aparecen " : "Aparece ") + (xs => xs.slice(0, -1).some(s => s.includes(",")) ? xs.slice(0, -1).join(", ") + ", y " + xs[xs.length - 1] : lista(xs))(nuevas.map(v => v.clase === "puntero" ? cod(v.nombre) + (!v.ptr ? " = nil, que no apunta a nada" : en(DIRS, v) ? ", que apunta a " + aQuien(v, b.funcion) : ", que apunta a un " + cod(v.tipo.replace(/^\*/, "")) + " sin nombre" + (v.dentro ? " que vale " + cod(texto(v.dentro)) : "")) : v.clase === "interfaz" ? cod(v.nombre) + (!v.dentro ? (v.tipo === "error" ? " = nil: no hay ningún error" : ", una interfaz vacía, sin tipo ni valor: vale nil") : recupera(v) ? ": " + recupera(v) : ", que guarda " + (copiaDeQuien(v) ? "lo mismo que " + cod(copiaDeQuien(v)) + ": " : "") + guarda(v)) : v.clase === "funcion" ? funcAparece(v, b.funcion) : v.clase === "canal" ? cod(v.nombre) + ", " + (CANALN && v.ptr && CANALN.get(v.ptr) && CANALN.get(v.ptr) !== v.nombre ? "que es el canal " + cod(CANALN.get(v.ptr)) : v.cap ? "un canal con " + v.cap + (v.cap > 1 ? " huecos" : " hueco") : "un canal de mano en mano") : cod(v.nombre + " = " + texto(v)) + (copiaDeQuien(v) ? ", una copia de " + cod(copiaDeQuien(v)) : ""))) + (varias ? " en " + nombre : "") + (ceros ? ": cada campo, con su valor cero." : "."));
        const tapa = nuevas.filter(v => b.variables.some(u => u !== v && u.nombre === v.nombre && u.linea < v.linea));
        if (tapa.length) x.push("Se llama como otra que ya había, y la tapa.");
        const tapaPaquete = conPaquete ? nuevas.filter(v => !tapa.includes(v) && (paso.paquete || []).some(u => u.nombre === v.nombre)) : [];
        if (tapaPaquete.length) x.push("Es una variable nueva, de " + cod(b.funcion) + ", que se llama como la del paquete, y la tapa: desde aquí, dentro de " + cod(b.funcion) + ", " + cod(tapaPaquete[0].nombre) + " es esta.");
        const da = dirsDe(ant), despues = [];
        b.variables.filter(v => v.clase === "puntero" && v.ptr).forEach(v => { const u = a.variables.find(u => igual(u, v));
          if (!u || u.ptr !== v.ptr) return;
          if (en(da, v) && !en(DIRS, v)) despues.push(cod(v.nombre) + " sigue apuntando al mismo sitio, pero ahí ya no está " + cod(en(da, v).nombre) + ": es una casilla que se ha quedado atrás.");
          else if (!en(DIRS, v) && u.dentro && v.dentro && v.dentro.clase === "struct" && u.dentro.elementos) { const cs = v.dentro.elementos.filter((e, i) => !esCandado(e) && u.dentro.elementos[i] && texto(u.dentro.elementos[i]) !== texto(e));
            cs.forEach(e => despues.push(cod(v.nombre + "." + e.nombre) + (C.camara && e.clase === "puntero" && e.ptr && e.dentro ? " pasa a apuntar a " + cod(descObj(e.dentro)) : " pasa a valer " + cod(texto(e))) + ".")); }
          else if (!en(DIRS, v) && u.dentro && v.dentro && texto(u.dentro) !== texto(v.dentro)) despues.push("Cambia el " + cod(v.tipo.replace(/^\*/, "")) + " sin nombre al que apunta " + cod(v.nombre) + ": ahora vale " + cod(texto(v.dentro)) + ".");
        });
        const enLinea = v => new RegExp("\\b" + v.nombre + "\\b").test(lineas[ant.linea - 1]);
        otras.sort((p, q) => enLinea(q) - enLinea(p)).forEach(v => {
          const u = a.variables.find(u => igual(u, v)), aqui = enLinea(v);
          if (v.clase === "canal" && u && u.ptr && !v.ptr) return x.push(cod(v.nombre) + " pasa a valer nil: ya no es ningún canal." + (SELECTS.some(s => s.casos.some(c => (canalDe(c) || {}).ch === v.nombre)) ? " En un " + cod("select") + ", su caso no estará nunca listo: queda apagado." : ""));
          if (v.clase === "contexto") { if (u && u.clase === "contexto" && !u.anulado && v.anulado && !ctxDichos.has(v.ctxid)) { ctxDichos.add(v.ctxid);
              const n = CTXN.get(v.ctxid) || v.nombre, pa = v.padre && CTXN.get(v.padre), l = lineas[ant.linea - 1].trim();
              const porque = v.motivo === "context deadline exceeded" ? ": se ha acabado su plazo" : pa && ctxDichos.has(v.padre) ? ", porque se ha anulado su padre, " + cod(pa) : /^\w+\(.*\)$/.test(l) ? ": lo anula " + cod(l) : "";
              if (/padre/.test(porque)) x.push(cod(n) + " se anula también" + porque + ".");
              else x.push(cod(n) + " se anula" + porque + " (" + cod(v.motivo) + ")" + (v.propio ? ", con un motivo propio, que da " + cod("context.Cause(" + n + ")") : "") + ". Su canal " + cod(n + ".Done()") + " se cierra: todas las goroutines que lo miran se enteran a la vez."); }
            return; }
          if (callados.has(v.nombre) || v.clase === "canal" || esCandado(v)) return;
          if (esWG(v) && u) { wgDichos.add(v.dir); const a = wgEstado(u).faltan, c = wgEstado(v).faltan;
            if (c !== a) x.push(c > a ? "En " + cod(v.nombre) + " ahora " + (c === 1 ? "falta 1" : "faltan " + c) + "." : cod("wg.Done()") + " resta uno en " + cod(v.nombre) + ": " + (c === 1 ? "falta 1." : "faltan " + c + ".")); return; }
          const cs = u && ["struct", "array", "slice"].includes(v.clase) ? cambios(u, v, v.nombre) : [], fino = cs.length && cs.length <= 3 && cs[0][0] !== v.nombre;
          if (aqui && fino) return x.push(dice(cs) + (varias ? " en " + nombre : "") + ".");
          if (v.clase === "funcion" && u && u.valor === v.valor && v.valor) { const cs = (v.elementos || []).filter((e, i) => u.elementos && u.elementos[i] && texto(u.elementos[i]) !== texto(e) && !esCandado(e));
            if (!cs.length && (v.elementos || []).some((e, i) => esCandado(e) && u.elementos && u.elementos[i] && texto(u.elementos[i]) !== texto(e))) return;
            if (cs.length) return x.push(cod(v.nombre) + " se lleva " + (cs.length > 1 ? "esas mismas variables" : "esa misma variable") + ": también ve " + lista(cs.map(e => cod(e.nombre + " = " + texto(e)))) + "."); }
          if (v.clase === "funcion" && v.valor && (!u || u.valor !== v.valor)) return x.push(cod(v.nombre) + " pasa a guardar " + funcion(v.valor) + lleva(v, b.funcion) + ".");
          if (v.clase === "interfaz" && u) return x.push(v.dentro ? cod(v.nombre) + (v.tipo === "error" ? " pasa a ser " : " guarda ahora ") + guarda(v) + "." : cod(v.nombre) + (v.tipo === "error" ? " vuelve a valer nil: ningún error." : " vuelve a estar vacía: vale nil."));
          if (v.clase === "puntero" && u && u.ptr !== v.ptr) return x.push(cod(v.nombre) + (v.ptr ? " pasa a apuntar a " + (aQuien(v, b.funcion) || "otro sitio") : " pasa a valer nil") + ".");
          if (v.clase === "puntero") {
            if (u && u.dentro && v.dentro && texto(u.dentro) !== texto(v.dentro) && !en(DIRS, v)) x.push("Cambia el " + cod(v.tipo.replace(/^\*/, "")) + " sin nombre al que apunta " + cod(v.nombre) + ": ahora vale " + cod(texto(v.dentro)) + ".");
            return;
          }
          const via = !aqui && !["slice", "mapa"].includes(v.clase) && b.variables.find(w => apuntaDentro(w, v));
          if (via && fino) return x.push(dice(cs) + ": " + (cs.length > 1 ? "los" : "lo") + " cambia " + cod(via.nombre) + ", porque apunta a " + aQuien(via, b.funcion) + ".");
          if (via) return x.push(cod(v.nombre) + " pasa a valer " + cod(texto(v)) + ": la cambia " + cod("*" + via.nombre) + ", porque " + cod(via.nombre) + " apunta a ella.");
          if (v.clase === "mapa" && u) {
            const antes = Object.fromEntries((u.pares || []).map(p => [texto(p.clave), texto(p.valor)])), ahora = Object.fromEntries((v.pares || []).map(p => [texto(p.clave), texto(p.valor)]));
            const dice = [];
            Object.keys(ahora).forEach(k => { if (antes[k] === undefined) dice.push("Aparece en " + cod(v.nombre) + " la clave " + cod(k) + ", con " + cod(ahora[k]) + "."); else if (antes[k] !== ahora[k]) dice.push(cod(v.nombre + "[" + k + "]") + " pasa a valer " + cod(ahora[k]) + "."); });
            Object.keys(antes).forEach(k => { if (ahora[k] === undefined) dice.push("Se borra de " + cod(v.nombre) + " la clave " + cod(k) + "."); });
            if (!aqui && dice.length) dice.push("La tabla es la misma que ve quien la cambió.");
            if (dice.length) return x.push(dice.join(" "));
          }
          if (v.clase === "string" && aqui && u && u.ptr !== v.ptr && /\+/.test(lineas[ant.linea - 1])) return x.push("Un texto no se puede cambiar: " + cod("+") + " hace uno nuevo, de " + v.len + " bytes, en otro sitio, y " + cod(v.nombre) + " pasa a mirar ahí: " + cod(texto(v)) + ".");
          if (v.clase === "banco" && u) { const [n0, i0, m0] = u.medida || [0, 0, 0], [n1, i1, m1] = v.medida || [0, 0, 0];
            if (i1 === 1 && i0 === 0) return x.push(cod("b.Loop()") + " se llama por primera vez: pone el cronómetro a cero (lo de antes del " + cod("for") + " no cuenta) y se fija una meta de " + m1 + " vueltas. Devuelve " + cod("true") + ": primera vuelta.");
            if (i1 > i0) return x.push(cod("b.Loop()") + " devuelve " + cod("true") + ": vuelta " + i1 + " de " + m1 + ".");
            if (n1 !== n0 && m1) return x.push(cod("b.Loop()") + " ha llegado a la meta: para el cronómetro, apunta en " + cod("b.N") + " las vueltas que ha dado, " + n1 + ", y devuelve " + cod("false") + ": se acaba el " + cod("for") + ".");
            return; }
          if (v.clase === "prueba" && u && !u.fallada && v.fallada && /\bt\.(Error|Errorf|Fail)\(/.test(lineas[ant.linea - 1])) return x.push("Es lo que escribe " + cod(lineas[ant.linea - 1].trim().replace(/\(.*$/, "")) + ", con el archivo y la línea, y además apunta en " + cod(v.nombre) + " que la prueba ha fallado. Pero no la para: " + cod(b.funcion) + " sigue.");
          if (v.clase === "prueba") return;
          if (v.clase === "slice" && !aqui) return x.push("Y también cambia " + cod(v.nombre) + ", porque mira el mismo array: ahora es " + cod(texto(v)) + ".");
          if (v.clase === "slice" && v.ptr && v.len > u.len && /\bappend\(/.test(lineas[ant.linea - 1])) {
            if (!u.ptr) return x.push(cod("append") + " ve que " + cod(v.nombre) + " no tiene array, y reserva uno para " + v.cap + ": " + cod(v.nombre) + " pasa a valer " + cod(texto(v)) + ".");
            if (u.ptr !== v.ptr) return x.push("No cabía: el array de debajo era de " + u.cap + ". " + cod("append") + " reserva otro de " + v.cap + " en otro sitio, copia lo que había y añade lo nuevo. " + cod(v.nombre) + " ahora mira ahí, y vale " + cod(texto(v)) + ".");
            return x.push(cod("append") + " lo pone en el hueco siguiente del mismo array: len pasa a " + v.len + ", y cap sigue en " + v.cap + ".");
          }
          x.push(cod(v.nombre) + " pasa a valer " + cod(texto(v)) + (varias ? " en " + nombre : "") + ".");
        });
        despues.forEach(t => x.push(t));
        const idas = a.variables.filter(v => !b.variables.some(u => igual(u, v)));
        const deBucle = idas.length && idas.every(v => /^\s*for\b/.test(lineas[v.linea - 1]));
        if (deBucle) { if (!varias && paso.linea !== idas[0].linea) x.push("Con el bucle, " + (idas.length > 1 ? "desaparecen " : "desaparece ") + lista(idas.map(v => cod(v.nombre))) + "."); }
        else if (idas.length && !nuevas.length && !varias) x.push("Se cierra su bloque, y " + (idas.length > 1 ? "desaparecen " : "desaparece ") + lista(idas.map(v => cod(v.nombre + " = " + texto(v))))+ ".");
      }
    }
    if (paso.g === ant.g && ahora && ahora.pila.length === quien.pila.length && !varias)
      for (let i = 1; i < ahora.pila.length; i++) {
        const m = ahora.pila[i], viejo = quien.pila[i];
        if (!viejo || viejo.funcion !== m.funcion) continue;
        m.variables.forEach(v => { const u = viejo.variables.find(u => igual(u, v));
          const misma = u && texto(u) !== texto(v) && ahora.pila[0].variables.find(w => w.dir === v.dir && w.nombre === v.nombre);
          if (misma) return x.push("Y como es la misma " + cod(v.nombre) + " que la de " + cod(m.funcion) + ", allí también cambia.");
          if (v.clase === "funcion" && u && u.valor === v.valor) { const e = (v.elementos || []).find((e, i) => u.elementos && u.elementos[i] && texto(u.elementos[i]) !== texto(e) && ahora.pila[0].variables.some(w => w.dir === e.dir && w.nombre === e.nombre));
            if (e) return x.push("Es la misma " + cod(e.nombre) + " que lleva " + cod(v.nombre) + ", en " + cod(m.funcion) + "."); }
          const via = ahora.pila[0].variables.find(w => apuntaDentro(w, v)), cs = cambios(u, v, v.nombre);
          if (u && texto(u) !== texto(v) && via && cs.length && cs.length <= 3 && cs[0][0] !== v.nombre) return x.push("Y en " + cod(m.funcion) + " " + (cs.length > 1 ? "cambian " : "cambia ") + lista(cs.map(([n, e]) => cod(n) + ", que ahora vale " + cod(texto(e)))) + ": " + cod(via.nombre) + " apunta a " + aQuien(via, m.funcion) + ".");
          if (u && texto(u) !== texto(v) && via) return x.push("Y en " + cod(m.funcion) + " cambia " + cod(v.nombre) + ", que ahora vale " + cod(texto(v)) + ": " + cod(via.nombre) + " apunta a ella.");
          if (u && texto(u) !== texto(v) && (v.clase === "slice" || v.clase === "mapa")) x.push("Y en " + cod(m.funcion) + " también cambia " + cod(v.nombre) + ", que ahora es " + cod(texto(v)) + ": la copia que recibió " + cod(ahora.pila[0].funcion) + (v.clase === "mapa" ? " apunta a la misma tabla." : " mira el mismo array.")); });
      }
    if (!sinDecide && paso.g === ant.g && ahora && ahora.pila.length === quien.pila.length) { const d = decide(ant.linea, paso.linea, quien.pila[0] && quien.pila[0].variables); if (d) x.push(d); }
    if (/^\s*defer\b/.test(lineas[ant.linea - 1]) && ahora && ahora.pila.length === quien.pila.length && !(/\.func\d+$/.test(quien.pila[0].funcion) && /\bfunc\(/.test(lineas[ant.linea - 1]))) x.push(varias ? (d => nombre + (/^func\b/.test(d) ? " deja apuntada la función sin nombre" : " deja apuntado " + cod(d)) + " para cuando acabe " + cod(ahora.pila[0].funcion) + ". Todavía no lo hace.")(lineas[ant.linea - 1].trim().replace(/^defer\s+/, "")) : "No lo hace todavía: lo deja apuntado, para cuando acabe " + cod(ahora.pila[0].funcion) + ".");
    const nacen = paso.goroutines.filter(g => !gDe(ant, g.id)), mueren = ant.goroutines.filter(g => !gDe(paso, g.id));
    // con b.N, primero acaba la pasada de tanteo y después testing llama otra vez a la función
    const pasada = g => conPrueba && tDe(g) && tDe(g).clase === "banco";
    mueren.filter(pasada).forEach(g => x.push("Acaba la pasada de " + cod(g.nombre) + " con " + cod("b.N = " + tDe(g).medida[0]) + "."));
    nacen.forEach(g => { if (g.sistema) { const f = g.pila[g.pila.length - 1], args = f ? f.variables.map(v => cod(v.nombre + " = " + texto(v))) : [];
        return x.push("Entra una goroutine del propio runtime, " + cod(g.nombre) + ": la que hace las limpiezas que se apuntaron con " + cod("runtime.AddCleanup") + "." + (f ? " Llama a " + cod(f.funcion) + (args.length ? " con " + lista(args) : "") + "." : "")); }
      if (conPrueba && tDe(g) && tDe(g).clase === "banco") return x.push(cod("testing") + " vuelve a llamar a " + cod(g.nombre) + " desde el principio, en otra goroutine, y ahora con " + cod("b.N = " + tDe(g).medida[0]) + ": ya sabe lo que tarda una vuelta, y calcula cuántas caben.");
      if (conPrueba) return x.push(RUN.test(lineas[ant.linea - 1]) ? cod("t.Run") + " pone en marcha la subprueba " + cod(g.nombre) + " en una goroutine para ella sola, con su propio " + cod("t") + ", y " + nombre + " se queda esperando a que acabe." :
        cod("testing") + " llama a la siguiente prueba, " + cod(g.nombre) + ", en otra goroutine.");
      x.push(nombre + " pone en marcha otra goroutine, " + cod(g.nombre) + ", y no la espera.");
      if (conColas && paso.siguiente === g.id) x.push(ant.siguiente && gDe(paso, ant.siguiente) ? cod(g.nombre) + " se cuela: se pone la primera de la cola del fogón, y " + nomG(paso, ant.siguiente) + ", que iba la primera, pasa al final." : cod(g.nombre) + " se pone la primera de la cola del fogón.");
      else if (conColas && (paso.cola || []).includes(g.id)) x.push(cod(g.nombre) + " se pone al final de la cola del fogón."); });
    // una goroutine que despierta (le llega lo que esperaba) se cuela en la cola
    if (conColas && paso.siguiente && paso.siguiente !== ant.siguiente && !nacen.some(g => g.id === paso.siguiente)) { const a = gDe(ant, paso.siguiente);
      if (a && a.estado === "espera") x.push("Como acaba de despertar, " + nomG(paso, paso.siguiente) + " se cuela: se pone la primera de la cola del fogón."); }
    const salto = paso.reloj > (ant.reloj || 0) ? "Nadie tiene nada que hacer hasta que el reloj llega a " + segundos(paso.reloj) + "." : "";
    if (salto && paso.g === ant.g) x.push((varias && /\btime\.Sleep\(/.test(lineas[ant.linea - 1]) ? nombre + " se echa a dormir. " : "") + salto);
    mueren.filter(g => !pasada(g)).forEach(g => x.push(conPrueba ? (g.nombre.includes("/") ? "La subprueba " : "La prueba ") + cod(g.nombre) + " ha acabado, " + resultado(g) + "." +
      (g.nombre.includes("/") && gDe(paso, paso.g) && gDe(ant, paso.g) && gDe(ant, paso.g).estado === "espera" ? " " + cod(gDe(paso, paso.g).nombre) + " deja de esperar y sigue." : "") : cod(g.nombre) + " ha acabado."));
    (() => { const todos = p => { const m = new Map(); p.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(v => { if (esWG(v) && !m.has(v.dir)) m.set(v.dir, { v, f: f.funcion }); }))); return m; };
      const a = todos(ant), b = todos(paso);
      b.forEach(({ v, f }, dir) => { const u = a.get(dir); if (!u || wgDichos.has(dir)) return; const c = wgEstado(v).faltan, d = wgEstado(u.v).faltan;
        if (c < d) x.push("Su " + cod("wg.Done()") + " resta uno en " + cod(v.nombre) + " de " + cod(f) + ": " + (c ? (c === 1 ? "falta 1." : "faltan " + c + ".") : "ya no falta ninguna.")); }); })();
    // un contexto anulado por quien ya no está para contarlo (su marco se ha borrado en el mismo paso)
    (() => { const todos = p => { const m = new Map(); p.goroutines.forEach(g => g.pila.forEach(f => f.variables.forEach(v => { if (v.clase === "contexto" && v.ctxid && !m.has(v.ctxid)) m.set(v.ctxid, v); }))); return m; };
      const a = todos(ant), b = todos(paso), l = lineas[ant.linea - 1].trim();
      b.forEach((v, id) => { const u = a.get(id); if (!u || u.anulado || !v.anulado || ctxDichos.has(id) || v.motivo === "context deadline exceeded") return; ctxDichos.add(id);
        const n = CTXN.get(id) || v.nombre, pa = v.padre && CTXN.get(v.padre);
        if (pa && ctxDichos.has(v.padre)) return x.push(cod(n) + " se anula también, porque se ha anulado su padre, " + cod(pa) + ".");
        x.unshift((/^\w+\(.*\)$/.test(l) ? nombre + " llama a " + cod(l) + ", que anula " + cod(n) : cod(n) + " se anula") + " (" + cod(v.motivo) + ")" + (v.propio ? ", con un motivo propio, que da " + cod("context.Cause(" + n + ")") : "") + ". Su canal " + cod(n + ".Done()") + " se cierra: todas las goroutines que lo miran se enteran a la vez."); }); })();
    if (paso.g !== ant.g && !conPrueba) {
      const e = ahora && ahora.estado === "espera" ? ahora.espera : "";
      if (e === "duerme") x.push(nombre + " se echa a dormir.");
      else if (e === "entregar" && envC && (c => c && c.cap)(varEn(quien, envC[1]))) x.push(nombre + " quiere dejar " + cod(ofrece(quien) || envC[2]) + " en el canal " + cod(envC[1]) + ", pero está lleno: se queda esperando a que quede un hueco.");
      else if (e && !(e === "candado" && candadoDicho)) x.push(conCodigo("`" + quien.nombre + "` se queda esperando " + (POR_QUE[e] || "") + "."));
      if (conColas && ahora && ahora.estado === "lista") x.push(/\bruntime\.Gosched\(\)/.test(lineas[ant.linea - 1]) ? nombre + " cede el fogón con " + cod("runtime.Gosched()") + ": se pone a la cola, pero en la general, la de toda la cocina." : nombre + " deja el fogón y se pone al final de la cola.");
      if (salto) x.push(salto);
      x.push("Le toca a " + cod(gDe(paso, paso.g).nombre) + (!conColas ? "." : ant.siguiente === paso.g ? ", la que se había colado." : turnos(ant)[0] === paso.g ? ", la primera de la cola del fogón." : (ant.global || []).includes(paso.g) ? ", que estaba en la cola general: la del fogón se ha quedado vacía, y el fogón va a buscar trabajo a la general." : "."));
      if (conColas && (ant.global || []).includes(paso.g)) { const traidas = (paso.cola || []).filter(id => !turnos(ant).includes(id));
        if (traidas.length) x.push("De paso, también se trae a su cola a " + lista(traidas.map(id => nomG(paso, id))) + "."); }
      const G = gDe(paso, paso.g), Ga = gDe(ant, paso.g), fa = Ga && Ga.pila[0], fg = G && G.pila[0];
      const enSel = Ga && fa && fg && SELECTS.some(s => s.linea === fa.linea) && casoCon(fg.linea);
      const lkA = Ga && fa && fg && fg.linea !== fa.linea && lineas[fa.linea - 1].match(LOCK), cA = lkA && candadoDe(Ga, lkA[1]);
      if (cA) x[x.length - 1] = x[x.length - 1].replace(/\.$/, ", que ya tiene " + nomCandado(lkA[1], cA.dir) + ": lo ha cerrado al quedar libre.");
      else if (enSel) { const c = enSel.c, k = canalDe(c), v = k && varEn(G, k.ch), b = v && CP.get(v.ptr);
        const nv = fg.variables.filter(w => new RegExp("\\b" + w.nombre + "\\b").test(c.texto) && w.clase !== "canal" && !(fa.variables || []).some(u => igual(u, w) && texto(u) === texto(w)) && w.clase === "string" || (w.clase !== "bool" && w.clase !== "canal" && new RegExp("\\b" + w.nombre + "\\b").test(c.texto) && !(fa.variables || []).some(u => igual(u, w))));
        const motivo = !k ? "" : /^time\./.test(k.ch) ? "ha sonado el reloj de " + cod("time.After") : /^\w+\.Done\(\)$/.test(k.ch) ? cod(k.ch.replace(/\.Done\(\)$/, "")) + " se ha anulado" : b && b.cerrado && !b.len && !(nv[0] && texto(nv[0]) !== '""') ? "el canal " + cod(k.ch) + " se ha cerrado" : nv.length ? "le ha llegado " + cod(texto(nv[0])) + " por " + cod(k.ch) : "le ha llegado algo por " + cod(k.ch);
        if (motivo) x[x.length - 1] = x[x.length - 1].replace(/\.$/, ": " + motivo + ", y entra en ese caso del " + cod("select") + "."); }
      else if (Ga && fa && fg && fa.funcion === fg.funcion && G.pila.length === Ga.pila.length && fg.linea !== fa.linea && !/^\s*[\w.]+\s*<-/.test(lineas[fa.linea - 1])) {
        const l = lineas[fa.linea - 1], r = l.match(/^\s*for\s+(?:(\w+)\s*:?=\s*)?range\s+([\w.]+)\s*\{\s*$/);
        const c = r && varEn(Ga, r[2]), b = c && CP.get(c.ptr);
        if (r && b && b.cerrado && !b.len && !(fg.linea > fa.linea && fg.linea < fin(fa.linea))) x.push("El canal " + cod(r[2]) + " está cerrado y vacío: se acaba su " + cod("for") + ".");
        else { const nv = fg.variables.filter(v => new RegExp("\\b" + v.nombre + "\\b").test(l) && v.clase !== "canal" && !fa.variables.some(u => igual(u, v) && texto(u) === texto(v)));
          if (nv.length && /<-|\brange\b/.test(l)) x[x.length - 1] = x[x.length - 1].replace(/\.$/, ", que ya tiene " + lista(nv.map(v => cod(v.nombre + " = " + texto(v)))) + ": lo que le llegó por el canal."); }
      }
    }
    if (C.camara && CAM[k] && CAM[k - 1]) {
      const ahora = CAM[k], antes = CAM[k - 1], estabaViva = dir => antes.lista.some(o => o.dir === dir && o.estado === "viva");
      const nuevas = ahora.lista.filter(o => o.estado !== "viva" && estabaViva(o.dir)).map(o => cod(o.desc));
      if (ahora.gc) { const tira = ahora.lista.filter(o => o.estado === "recogida").map(o => cod(o.desc)), vivas = ahora.lista.filter(o => o.estado === "viva");
        x.unshift("Pasa el recolector de basura: empieza por las variables de las pilas, sigue cada flecha y marca todo lo que alcanza. " +
          (tira.length ? "Lo que se queda sin marcar, lo tira: " + lista(tira) + "." : "No tira nada: todo lo que hay en la cámara se alcanza desde alguna variable.") +
          (vivas.length && tira.length ? "" : vivas.length ? " " + lista(vivas.map((o, i) => cod(i ? o.desc : mayus(o.desc)))) + " sigue" + (vivas.length > 1 ? "n" : "") + " viv" + (vivas.length > 1 ? "os" : "o") + ": l" + (vivas[0].apuntan.length > 1 ? "o apuntan " : "o apunta ") + lista(vivas[0].apuntan) + "." : "")); }
      else if (nuevas.length === 1) x.push("Ya no se llega a " + nuevas[0] + " desde ninguna variable: es basura. Sigue en la cámara hasta que pase el recolector.");
      // desde el capítulo 25: un slice que aparece con su array en la pila (make con un tamaño que el compilador sabe)
      const G = gDe(paso, paso.g), A = gDe(ant, paso.g);
      if (G && G.zona && /\bmake\(/.test(lineas[ant.linea - 1])) (G.pila[0] ? G.pila[0].variables : []).forEach(v => {
        if (v.clase === "slice" && v.ptr && v.cap && v.ptr >= G.zona[0] && v.ptr < G.zona[1] && !(A && A.pila[0] && A.pila[0].variables.some(u => u.dir === v.dir)))
          x.push(cod("make") + " reserva sitio para " + v.cap + " en un array que se queda en la pila de " + cod(G.pila[0].funcion) + ": " + cod(v.nombre) + " no sale de la función y el compilador sabe el tamaño, así que no hace falta ir a la cámara."); });
      if (!ahora.gc && nuevas.length > 1) x.push("Desde las variables ya no se llega a " + lista(nuevas) + ": son basura" + (ahora.lista.some(o => o.estado === "basura" && o.apuntan.some(a => /\bde la\b/.test(a))) ? ", aunque se apunten entre sí" : "") + ". Siguen en la cámara hasta que pase el recolector.");
      const ac = lineas[ant.linea - 1].match(/\bruntime\.AddCleanup\(\s*([^,]+?)\s*,\s*(\w+)\s*,\s*(.+?)\s*\)\s*$/);
      if (ac && ant.g === paso.g) { const G = gDe(paso, paso.g), m = ac[3].match(/^(\w+)\.(\w+)$/), l = ac[3].match(/^len\((\w+)\)$/);
        const base = m ? varEn(G, m[1]) : l ? varEn(G, l[1]) : null, dentro = base && (base.dentro || base);
        const val = m && dentro ? (dentro.elementos || []).find(e => e.nombre === m[2]) : null, vale = val ? texto(val) : l && base ? String(base.len) : "";
        x.push(cod("runtime.AddCleanup") + " apunta una limpieza: cuando el recolector recoja aquello a lo que apunta " + cod(ac[1]) + ", el runtime llamará a " + cod(ac[2]) + " con " + cod(ac[3]) + (vale ? ", que ahora vale " + cod(vale) : "") + "."); }
      ahora.lista.filter(o => o.estado === "viva" && !antes.lista.some(p => p.dir === o.dir) && /^un array/.test(o.desc) && !/^Aparece/.test(x[0] || ""))
        .forEach(o => x.push("En la cámara aparece " + cod(o.desc) + ", nuevo: lo apunta " + lista(o.apuntan) + "."));
    }
    if (!paqueteDicho) x.push(...cambiaPaquete(ant, paso));
    if (!x.length) x.push((varias ? cod(gDe(paso, paso.g).nombre) + " va" : "Va") + " a ejecutar la línea " + paso.linea + ".");
    return x.join(" ");
  }

  function pinta() {
    const fin = compila && k === pasos.length, paso = compila ? pasos[Math.min(k, pasos.length - 1)] : null;
    DK = compila ? DUENOS[Math.min(k, pasos.length - 1)] || new Map() : new Map(); CTXN = ctxn; CANALN = canaln; CORTO = corto;
    const atasco = fin && D.fin.motivo === "atasco";
    if (compila) {
      const otras = !varias || (fin && !atasco) ? [] : paso.goroutines.filter(g => (atasco || g.id !== paso.g) && g.pila.length).map(g => ({ linea: g.pila[0].linea, texto: g.nombre + (g.estado === "espera" || atasco ? " espera" : "") }));
      pintaCodigo(fin && !(D.fin.motivo === "panico") ? 0 : paso.linea, otras);
      if (fin && D.fin.motivo === "acaba") q(".tc-mem").innerHTML = '<span class="tc-vacio">El programa ha terminado: ya no queda nada.</span>';
      else pintaMemoria(paso, k ? pasos[Math.min(k, pasos.length) - 1] : null, atasco);
      q(".tc-reloj").textContent = conReloj ? "reloj: " + segundos((fin ? D.fin.reloj : paso.reloj) || 0) : "";
      q(".tc-donde").textContent = fin ? "" : (varias ? gDe(paso, paso.g).nombre + " · " : "") + "línea " + paso.linea;
      pintaTerminal(Math.min(k + 1, pasos.length), fin);
    } else {
      pintaCodigo(0);
      q(".tc-donde").textContent = k ? "línea " + piezas[k - 1].linea : "";
      pintaTerminal();
    }
    const n = q(".tc-narr");
    n.innerHTML = narra();
    n.classList.toggle("error", (!compila && k > 0) || (fin && D.fin.motivo !== "acaba"));
    q(".atras").disabled = k === 0;
    q(".paso").disabled = k === total - 1;
    q(".tc-cuenta").textContent = "paso " + (k + 1) + " de " + total;
  }
  const para = () => { clearInterval(timer); timer = null; q(".repro").textContent = "Reproducir"; };
  const ve = n => { k = Math.max(0, Math.min(total - 1, n)); pinta(); };
  q(".atras").onclick = () => { para(); ve(k - 1); };
  q(".paso").onclick = () => { para(); ve(k + 1); };
  q(".reini").onclick = () => { para(); ve(0); };
  q(".repro").onclick = () => {
    if (timer) return para();
    if (k === total - 1) k = 0;
    q(".repro").textContent = "Pausa";
    timer = setInterval(() => { if (k >= total - 1) return para(); ve(k + 1); }, 1600);
    pinta();
  };
  pinta();
}
export default { render };
// el laboratorio (widgets/laboratorio.mjs) dibuja con lo mismo lo que vuelve del Go Playground
export { dibuja };
