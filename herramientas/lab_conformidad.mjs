// La conformidad del laboratorio: ¿da lo mismo que el libro?
//
//   python3 herramientas/lab_navegador.py /tmp/labnav     # lo que carga el navegador
//   node herramientas/lab_conformidad.mjs /tmp/labnav
//
// Cada ejemplo del laboratorio (lab/ejemplos.json) se compila y se ejecuta como en la página: con
// el instrumentador y el obrador (lab/navegador), el compilador y el enlazador de Go en WebAssembly
// y la estándar para js/wasm. Los que no compilan, sin avisos. Después, lab_compara.mjs compara
// las trazas con las de Delve y escribe lab/conformidad.json.
import fs from "fs";
import os from "os";
import path from "path";
import process from "process";
import zlib from "zlib";
import { spawnSync } from "child_process";

const dir = path.resolve(process.argv[2]), raiz = path.dirname(path.dirname(new URL(import.meta.url).pathname));
const trae = async n => new Uint8Array(zlib.gunzipSync(fs.readFileSync(path.join(dir, n + ".gz"))));
await import(path.join(dir, "wasm_exec.js"));
const { Obrador } = await import(path.join(raiz, "lab/navegador/obrador.mjs"));
const { instrumentador } = await import(path.join(raiz, "lab/navegador/instrumentador.mjs"));
const ins = await instrumentador(trae), o = new Obrador(trae);
await o.prepara();
const sale = fs.mkdtempSync(path.join(os.tmpdir(), "labconf-"));
const E = JSON.parse(fs.readFileSync(path.join(raiz, "lab/ejemplos.json")));
let n = 0; const t0 = Date.now();
for (const c of E.capitulos) for (const x of c.ejemplos) {
  let cuerpo = x.codigo;
  if (x.compila) { const r = ins.instrumenta(x.codigo); if (r.error) throw new Error(x.id + ": " + r.error); cuerpo = r.codigo; }
  const r = await o.ejecuta(cuerpo);
  fs.writeFileSync(path.join(sale, x.id + ".json"), JSON.stringify({ codigo: x.codigo, r }));
  await new Promise(r => setTimeout(r, 20));
  if (globalThis.gc) globalThis.gc();
  if (++n % 20 === 0) console.error(n, "ejemplos,", Math.round((Date.now() - t0) / 1000), "s,", Math.round(process.memoryUsage().rss / 1e6), "MB");
}
if (process.env.LAB_GUARDA) fs.cpSync(sale, process.env.LAB_GUARDA, { recursive: true });
const r = spawnSync("node", [path.join(raiz, "herramientas/lab_compara.mjs"), sale], { stdio: "inherit" });
process.exit(r.status);
