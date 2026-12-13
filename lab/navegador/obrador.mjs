// obrador.mjs · Go en el navegador, para el laboratorio (AC Institut)
//
// Compila, enlaza y ejecuta un programa de Go sin salir de la página: el compilador y el enlazador
// de Go (cmd/compile y cmd/link, compilados a WebAssembly con GOOS=js GOARCH=wasm), la biblioteca
// estándar ya compilada para js/wasm, y un sistema de archivos en memoria. Lo usa el trabajador
// (trabajador.mjs) y, en el ordenador, las pruebas (herramientas/lab_conformidad.mjs).
//
// Devuelve lo mismo que el /compile del Go Playground ({Errors, Events, Status}), así que
// lab/traza.mjs lo convierte en traza igual. Dos cambios para que se comporte como en el libro:
//   - un reloj de mentira: el tiempo no corre; cuando todas las goroutines esperan, salta al
//     primer temporizador (como -tags=faketime en el Playground y en el libro).
//   - escribir en la salida no cede el turno (syscall/fs_js.go cambiado al compilar la estándar).
//
// Necesita globalThis.Go (wasm_exec.js de Go) y una función que dé los bytes de cada archivo.

const S_IFDIR = 0o40000, S_IFREG = 0o100000;
const C = { O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 };

function error(code) { const e = new Error(code); e.code = code; return e; }

// ---- el sistema de archivos en memoria (lo que pide syscall/fs_js.go) ----
class Disco {
  constructor() {
    this.archivos = new Map();          // ruta → Uint8Array
    this.carpetas = new Set(["/", "/tmp", "/tmp/lab", "/pkg"]);
    this.fds = new Map(); this.sig = 3;
    this.salida = null;                 // (fd, bytes) para 1 y 2
    this.tam = new Map();               // ruta → bytes que tiene (el Uint8Array puede ser más largo)
  }
  norm(p) {
    if (!p.startsWith("/")) p = "/tmp/lab/" + p;
    const r = [];
    for (const x of p.split("/")) { if (!x || x === ".") continue; if (x === "..") r.pop(); else r.push(x); }
    return "/" + r.join("/");
  }
  stats(p) {
    const dir = this.carpetas.has(p), a = this.archivos.get(p);
    if (!dir && !a) return null;
    return {
      dev: 1, ino: 1, mode: dir ? S_IFDIR | 0o755 : S_IFREG | 0o644, nlink: 1, uid: 0, gid: 0, rdev: 0,
      size: dir ? 0 : a.length, blksize: 4096, blocks: 0, atimeMs: 0, mtimeMs: 0, ctimeMs: 0,
      isDirectory: () => dir,
    };
  }
  escribe(fd, b) {
    if (fd === 1 || fd === 2) { if (this.salida) this.salida(fd, b.slice()); return b.length; }
    const f = this.fds.get(fd);
    if (!f) throw error("EBADF");
    const pos = f.append ? this.archivos.get(f.p).length : f.pos;
    this.ponEn(f.p, pos, b); f.pos = pos + b.length;
    return b.length;
  }
  ponEn(p, pos, b) {
    let a = this.archivos.get(p);
    if (pos + b.length > a.length) { const n = new Uint8Array(Math.max(pos + b.length, a.length * 2)); n.set(a); a = n; }
    a.set(b, pos);
    this.archivos.set(p, a);
    this.tam.set(p, Math.max(this.tam.get(p) || 0, pos + b.length));
  }
  fs() {
    const d = this, cb0 = (cb, f) => { try { cb(null, f()); } catch (e) { cb(e); } };
    const lee = p => d.archivos.get(p).subarray(0, d.tam.get(p));
    const st = p => { const s = d.stats(p); if (!s) throw error("ENOENT"); if (!s.isDirectory()) s.size = lee(p).length; return s; };
    return {
      constants: C,
      writeSync: (fd, b) => d.escribe(fd, b),
      write(fd, b, off, len, pos, cb) {
        cb0(cb, () => {
          const x = b.subarray(off, off + len);
          if (pos === null || fd === 1 || fd === 2) return d.escribe(fd, x);
          const f = d.fds.get(fd); if (!f) throw error("EBADF");
          d.ponEn(f.p, pos, x); return len;
        });
      },
      open(p, flags, mode, cb) {
        cb0(cb, () => {
          p = d.norm(p);
          const existe = d.archivos.has(p) || d.carpetas.has(p);
          if (!existe && !(flags & C.O_CREAT)) throw error("ENOENT");
          if (existe && (flags & C.O_CREAT) && (flags & C.O_EXCL)) throw error("EEXIST");
          if (!d.carpetas.has(p) && (!existe || (flags & C.O_TRUNC))) { d.archivos.set(p, new Uint8Array(0)); d.tam.set(p, 0); }
          const fd = d.sig++;
          d.fds.set(fd, { p, pos: 0, append: !!(flags & C.O_APPEND) });
          return fd;
        });
      },
      close(fd, cb) { d.fds.delete(fd); cb(null); },
      fstat(fd, cb) { cb0(cb, () => { const f = d.fds.get(fd); if (!f) throw error("EBADF"); return st(f.p); }); },
      stat(p, cb) { cb0(cb, () => st(d.norm(p))); },
      lstat(p, cb) { cb0(cb, () => st(d.norm(p))); },
      read(fd, b, off, len, pos, cb) {
        cb0(cb, () => {
          const f = d.fds.get(fd); if (!f) throw error("EBADF");
          if (d.carpetas.has(f.p)) throw error("EISDIR");
          const a = lee(f.p), desde = pos === null ? f.pos : pos, n = Math.max(0, Math.min(len, a.length - desde));
          b.set(a.subarray(desde, desde + n), off);
          if (pos === null) f.pos += n;
          return n;
        });
      },
      readdir(p, cb) {
        cb0(cb, () => {
          p = d.norm(p); if (!d.carpetas.has(p)) throw error("ENOENT");
          const pre = p === "/" ? "/" : p + "/", n = new Set();
          for (const x of [...d.archivos.keys(), ...d.carpetas]) if (x.startsWith(pre) && x !== p) n.add(x.slice(pre.length).split("/")[0]);
          return [...n];
        });
      },
      mkdir(p, perm, cb) { cb0(cb, () => { p = d.norm(p); if (d.carpetas.has(p)) throw error("EEXIST"); d.carpetas.add(p); }); },
      rmdir(p, cb) { cb0(cb, () => { d.carpetas.delete(d.norm(p)); }); },
      unlink(p, cb) { cb0(cb, () => { p = d.norm(p); if (!d.archivos.delete(p)) throw error("ENOENT"); }); },
      rename(a, b, cb) { cb0(cb, () => { a = d.norm(a); b = d.norm(b); d.archivos.set(b, d.archivos.get(a)); d.tam.set(b, d.tam.get(a)); d.archivos.delete(a); }); },
      fsync(fd, cb) { cb(null); },
      ftruncate(fd, len, cb) { cb0(cb, () => { const f = d.fds.get(fd); d.tam.set(f.p, len); }); },
      truncate(p, len, cb) { cb0(cb, () => { d.tam.set(d.norm(p), len); }); },
      utimes(p, a, m, cb) { cb(null); }, chmod(p, m, cb) { cb(null); }, fchmod(fd, m, cb) { cb(null); },
      chown(p, u, g, cb) { cb(null); }, fchown(fd, u, g, cb) { cb(null); }, lchown(p, u, g, cb) { cb(null); },
      link(a, b, cb) { cb(error("ENOSYS")); }, symlink(a, b, cb) { cb(error("ENOSYS")); }, readlink(p, cb) { cb(error("ENOSYS")); },
    };
  }
}

// ---- el reloj de mentira ----
// Empieza a las 23:00:00 del 10 de noviembre de 2009 (como el Playground). No corre: cuando Go
// no tiene nada que hacer y pide que lo despierten dentro de N ms, salta al primer aviso pendiente.
const BASE_MS = 1257894000000;
function conReloj(go, reloj) {
  const g = go.importObject.gojs;
  const i64 = (sp, v) => { go.mem.setUint32(sp, v, true); go.mem.setUint32(sp + 4, Math.floor(v / 4294967296), true); };
  const leeI64 = sp => go.mem.getUint32(sp, true) + go.mem.getInt32(sp + 4, true) * 4294967296;
  g["runtime.nanotime1"] = sp => { sp >>>= 0; i64(sp + 8, reloj.ns); };
  g["runtime.walltime"] = sp => {
    sp >>>= 0;
    const ms = BASE_MS + Math.floor(reloj.ns / 1e6);
    i64(sp + 8, Math.floor(ms / 1000)); go.mem.setInt32(sp + 16, (ms % 1000) * 1e6 + (reloj.ns % 1e6), true);
  };
  g["runtime.scheduleTimeoutEvent"] = sp => {
    sp >>>= 0;
    const id = go._nextCallbackTimeoutID++;
    reloj.pend.set(id, reloj.ns + leeI64(sp + 8) * 1e6);
    go._scheduledTimeouts.set(id, id);
    reloj.cola(() => {
      if (!go._scheduledTimeouts.has(id) || go.exited) return;
      const t = Math.min(...reloj.pend.values());
      if (t > reloj.ns) reloj.ns = t;
      reloj.pend.delete(id);
      go._resume();
      while (go._scheduledTimeouts.has(id) && !go.exited) go._resume();
    });
    go.mem.setInt32(sp + 16, id, true);
  };
  g["runtime.clearTimeoutEvent"] = sp => {
    sp >>>= 0;
    const id = go.mem.getInt32(sp + 8, true);
    go._scheduledTimeouts.delete(id); reloj.pend.delete(id);
  };
}

// ---- el obrador ----
export class Obrador {
  // trae(nombre) → Promise<Uint8Array> con los archivos de /lab/navegador/: compile.wasm,
  // link.wasm, std.bin (la estándar empaquetada)
  constructor(trae, aviso = () => {}) { this.trae = trae; this.aviso = aviso; this.listo = null; }

  prepara() {
    if (this.listo) return this.listo;
    this.listo = (async () => {
      const disco = this.disco = new Disco();
      globalThis.fs = disco.fs();
      // (en Node se deja el suyo: las pruebas lo necesitan)
      if (!globalThis.process?.versions?.node) globalThis.process = { getuid: () => -1, getgid: () => -1, geteuid: () => -1, getegid: () => -1, getgroups: () => { throw error("ENOSYS"); },
        pid: -1, ppid: -1, umask: () => 0o22, cwd: () => "/tmp/lab", chdir: () => { throw error("ENOSYS"); } };
      if (!globalThis.Go) throw new Error("falta wasm_exec.js");
      this.aviso("descargando");
      const [comp, link, std] = await Promise.all(["compile.wasm", "link.wasm", "std.bin"].map(n => this.trae(n)));
      this.aviso("preparando");
      [this.mComp, this.mLink] = await Promise.all([WebAssembly.compile(comp), WebAssembly.compile(link)]);
      // std.bin: 4 bytes con el largo del índice, el índice en JSON [[paquete, bytes], …] y los .a seguidos
      const largo = new DataView(std.buffer, std.byteOffset).getUint32(0, true);
      const indice = JSON.parse(new TextDecoder().decode(std.subarray(4, 4 + largo)));
      let pos = 4 + largo; const cfg = [];
      for (const [p, n] of indice) {
        const ruta = "/pkg/" + p + ".a";
        disco.archivos.set(ruta, std.subarray(pos, pos + n)); disco.tam.set(ruta, n);
        cfg.push("packagefile " + p + "=" + ruta); pos += n;
      }
      this.paquetes = new Set(indice.map(x => x[0]));
      disco.archivos.set("/tmp/lab/importcfg", new TextEncoder().encode(cfg.join("\n") + "\n"));
    })();
    this.listo.catch(() => { this.listo = null; });
    return this.listo;
  }

  // corre un .wasm de Go con sus argumentos; recoge lo que escribe con el reloj de cada escritura
  async corre(modulo, argv, env, limite) {
    const go = new globalThis.Go(), reloj = { ns: 1e9, pend: new Map() }, salida = [];
    let tam = 0, cortada = false, codigo = 0;
    const cola = []; let girando = false;
    reloj.cola = f => {
      cola.push(f);
      if (!girando) { girando = true; Promise.resolve().then(gira); }
    };
    const gira = () => { while (cola.length) cola.shift()(); girando = false; };
    conReloj(go, reloj);
    go.argv = argv; go.env = env; go.exit = c => { codigo = c; };
    this.disco.salida = (fd, b) => {
      tam += b.length;
      if (tam > limite) { cortada = true; return; }
      salida.push({ fd, ns: reloj.ns - 1e9, b });
    };
    const inst = await WebAssembly.instantiate(modulo, go.importObject);
    const fin = go.run(inst);
    // si Go vuelve a JavaScript sin nada pendiente y sin haber acabado, nadie lo va a despertar
    let parado = false;
    await Promise.race([fin, (async () => {
      for (;;) {
        await new Promise(r => setTimeout(r, 0));
        if (go.exited) return;
        if (!girando && !cola.length && !reloj.pend.size) { parado = true; return; }
      }
    })()]);
    this.disco.salida = null;
    return { codigo, salida, cortada, parado };
  }

  // lo mismo que el /compile del Playground: {Errors, Events, Status}
  async ejecuta(codigo, { limite = 1 << 21 } = {}) {
    await this.prepara();
    const d = this.disco, dec = new TextDecoder();
    for (const p of ["/tmp/lab/prog.go", "/tmp/lab/prog.a", "/tmp/lab/prog.wasm"]) d.archivos.delete(p);
    const fuente = new TextEncoder().encode(codigo);
    d.archivos.set("/tmp/lab/prog.go", fuente); d.tam.set("/tmp/lab/prog.go", fuente.length);
    const env = { GOOS: "js", GOARCH: "wasm", HOME: "/tmp", TMPDIR: "/tmp", GOROOT: "/nonexistent" };
    const errores = r => r.salida.filter(x => x.fd === 2 || x.fd === 1).map(x => dec.decode(x.b)).join("");
    this.aviso("compilando");
    let r = await this.corre(this.mComp, ["compile", "-o", "prog.a", "-p", "main", "-complete", "-importcfg", "importcfg", "-pack", "-lang=go1.27", "-c=1", "prog.go"], env, 1 << 20);
    if (r.codigo !== 0) {
      let e = errores(r);
      // un paquete que no está en el laboratorio: Go dice que no puede abrir su archivo
      e = e.replace(/could not import (\S+) \(open [^)]*\)/g, (t, p) => this.paquetes.has(p) ? t : "could not import " + p + " (no está en el laboratorio: pruébalo en el Go Playground)");
      return { Errors: e || "el compilador ha fallado", Events: null, Status: 0 };
    }
    this.aviso("enlazando");
    r = await this.corre(this.mLink, ["link", "-o", "prog.wasm", "-importcfg", "importcfg", "-buildmode=exe", "-s", "-w", "prog.a"], env, 1 << 20);
    if (r.codigo !== 0) return { Errors: errores(r) || "el enlazador ha fallado", Events: null, Status: 0 };
    const prog = await WebAssembly.compile(d.archivos.get("/tmp/lab/prog.wasm").subarray(0, d.tam.get("/tmp/lab/prog.wasm")));
    this.aviso("ejecutando");
    r = await this.corre(prog, ["prog"], {}, limite);
    // a eventos del Playground: {Message, Kind, Delay}, juntando los seguidos del mismo tipo y tiempo
    const ev = []; let ahora = 0;
    for (const x of r.salida) {
      const Kind = x.fd === 2 ? "stderr" : "stdout", Delay = Math.max(0, x.ns - ahora), m = dec.decode(x.b);
      const u = ev[ev.length - 1];
      if (u && u.Kind === Kind && Delay === 0) u.Message += m; else ev.push({ Message: m, Kind, Delay });
      ahora = Math.max(ahora, x.ns);
    }
    if (r.parado) {
      // Go no detecta este atasco en js/wasm (espera a JavaScript): se escribe como en Linux
      ev.push({ Message: "fatal error: all goroutines are asleep - deadlock!\n", Kind: "stderr", Delay: 0 });
      return { Errors: "", Events: ev, Status: 2, Parado: true, Cortada: r.cortada };
    }
    return { Errors: "", Events: ev, Status: r.codigo, Cortada: r.cortada };
  }
}
