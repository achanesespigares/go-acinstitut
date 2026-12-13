// trabajador.mjs · el laboratorio de Go, en un Web Worker (AC Institut)
// Así la página no se queda congelada mientras Go compila, y si un programa no acaba nunca, la
// página puede pararlo (terminate) sin perder nada más.
//
// Mensajes que recibe:  {id, tipo: "ejecuta", codigo}  ·  {id, tipo: "formatea", codigo}
// Mensajes que manda:   {tipo: "aviso", fase, cargado, total}  ·  {id, tipo: "hecho", …}  ·  {id, tipo: "error", mensaje}
const LAB = new URL("./", import.meta.url).href;
const cargado = new Map(), total = new Map();
const aviso = fase => postMessage({ tipo: "aviso", fase, cargado: [...cargado.values()].reduce((a, b) => a + b, 0), total: [...total.values()].reduce((a, b) => a + b, 0) });

// los archivos van comprimidos con gzip (sin Content-Encoding): se descomprimen aquí
async function trae(nombre) {
  const r = await fetch(LAB + nombre + ".gz");
  if (!r.ok) throw new Error(nombre + ": " + r.status);
  total.set(nombre, +r.headers.get("content-length") || 0); cargado.set(nombre, 0);
  const cuenta = new TransformStream({ transform(trozo, c) { cargado.set(nombre, cargado.get(nombre) + trozo.length); aviso("descargando"); c.enqueue(trozo); } });
  const datos = r.body.pipeThrough(cuenta).pipeThrough(new DecompressionStream("gzip"));
  return new Uint8Array(await new Response(datos).arrayBuffer());
}

await import(LAB + "wasm_exec.js");
const { Obrador } = await import(LAB + "obrador.mjs");
const { instrumentador } = await import(LAB + "instrumentador.mjs");
let ins = null;
const obrador = new Obrador(trae, fase => aviso(fase));
const herramientas = async () => { if (!ins) ins = await instrumentador(trae); return ins; };
const deCompilar = e => /(^|\n|\s)(\.\/)?prog\.go:\d+/.test(e) || /package name must be main|could not import/.test(e);

onmessage = async ({ data: m }) => {
  try {
    if (m.tipo === "formatea") {
      const r = (await herramientas()).formatea(m.codigo);
      postMessage({ id: m.id, tipo: "hecho", ...r });
      return;
    }
    const [h] = await Promise.all([herramientas(), obrador.prepara()]);
    const i = h.instrumenta(m.codigo);
    let res = await obrador.ejecuta(i.codigo || m.codigo), conAvisos = !!i.codigo;
    if (res.Errors && conAvisos && deCompilar(res.Errors)) {
      // con los avisos no compila: los errores, sin ellos (son los de Go, no los de los avisos)
      const sin = await obrador.ejecuta(m.codigo);
      if (sin.Errors) res = sin;
      else { res = sin; conAvisos = false; }       // compila sin avisos y no con ellos: un fallo del laboratorio
    }
    postMessage({ id: m.id, tipo: "hecho", res, conAvisos });
  } catch (e) {
    postMessage({ id: m.id, tipo: "error", mensaje: String(e && e.message || e) });
  }
  // un respiro para que el recolector se lleve las instancias de WebAssembly que ya no se usan
  await new Promise(r => setTimeout(r, 0));
};
postMessage({ tipo: "listo" });
