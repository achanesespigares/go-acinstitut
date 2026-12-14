// La segunda mitad de herramientas/lab_conformidad.py: compara las trazas del laboratorio con las
// del libro y escribe lab/conformidad.json.
import fs from "fs";
import path from "path";
import { traza, sinCompilar } from "../lab/traza.mjs";

const dir = process.argv[2], raiz = path.dirname(path.dirname(new URL(import.meta.url).pathname));
const nombreDe = p => (p.goroutines.find(g => g.id === p.g) || {}).nombre + "@" + p.linea;
const salida = t => t.pasos.map(p => p.escribe || "").join("") + (t.fin.escribe || "");
const r = { programas: 0, ejecutan: 0, salidaIgual: 0, finIgual: 0, relojIgual: 0, pasosIguales: 0, noCompilan: 0, erroresIguales: 0 };
const fallos = [];
for (const f of fs.readdirSync(dir).filter(f => f.endsWith(".json")).sort()) {
  const { codigo, r: resp } = JSON.parse(fs.readFileSync(path.join(dir, f)));
  const B = JSON.parse(fs.readFileSync(path.join(raiz, "datos", "trazas", f)));
  r.programas++;
  if (!B.compilacion.ok) {
    r.noCompilan++;
    const L = sinCompilar(codigo, resp.Errors || "");
    if (JSON.stringify(L.compilacion.piezas) === JSON.stringify(B.compilacion.piezas)) r.erroresIguales++; else fallos.push(f + ": otros errores");
    continue;
  }
  r.ejecutan++;
  if (resp.Errors) { fallos.push(f + ": no compila con los avisos: " + resp.Errors.split("\n")[0]); continue; }
  const L = traza(codigo, resp);
  if (salida(L) === salida(B)) r.salidaIgual++; else fallos.push(f + ": otra salida");
  if (L.fin.motivo === B.fin.motivo && L.fin.codigo === B.fin.codigo) r.finIgual++; else fallos.push(f + ": acaba de otra manera");
  if ((L.fin.reloj || 0) === (B.fin.reloj || 0)) r.relojIgual++; else fallos.push(f + ": otro reloj");
  if (L.pasos.map(nombreDe).join() === B.pasos.map(nombreDe).join()) r.pasosIguales++;
}
fs.writeFileSync(path.join(raiz, "lab", "conformidad.json"), JSON.stringify(r, null, 1) + "\n");
console.log(r);
if (fallos.length) { console.log(fallos.join("\n")); process.exit(1); }
