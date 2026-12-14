// instrumentador.mjs · carga lab/instrumenta (compilado a WebAssembly): goInstrumenta y goFormatea
// trae(nombre) → Promise<Uint8Array>, como en obrador.mjs. Necesita globalThis.Go (wasm_exec.js).
export async function instrumentador(trae) {
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(await trae("instrumenta.wasm"), go.importObject);
  go.run(instance);
  const llama = f => codigo => { const r = f(codigo); return r.error ? { error: r.error } : { codigo: r.codigo }; };
  return { instrumenta: llama(globalThis.goInstrumenta), formatea: llama(globalThis.goFormatea) };
}
