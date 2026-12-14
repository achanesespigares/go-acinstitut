"""Construye lo que necesita el laboratorio para compilar y ejecutar Go en el navegador.

  python3 herramientas/lab_navegador.py CARPETA

Deja en CARPETA, comprimido con gzip (el navegador lo descomprime con DecompressionStream):
  compile.wasm.gz, link.wasm.gz  el compilador y el enlazador de Go, para GOOS=js GOARCH=wasm
  std.bin.gz                     la biblioteca estándar compilada para js/wasm (PAQUETES y lo que
                                 necesitan): 4 bytes con el largo del índice, el índice en JSON
                                 [[paquete, bytes], …] y los .a seguidos
  instrumenta.wasm.gz            el instrumentador (lab/instrumenta) y gofmt
  wasm_exec.js                   el de Go, sin cambios (el reloj lo cambia lab/navegador/obrador.mjs)
  version.json                   la versión de Go y los paquetes de la estándar que hay
  obrador.mjs, instrumentador.mjs, trabajador.mjs   copiados de lab/navegador

La estándar se compila con tres cambios (CAMBIOS), para que se porte como Go en Linux: escribir
en la salida no cede el turno, la goroutine de JavaScript no cuenta y las nuevas se cuelan (runnext).
"""
import gzip
import json
import os
import subprocess
import sys
import tempfile

GO = "/opt/hostedtoolcache/go/1.27.5/x64/bin/go"
RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PAQUETES = ("bufio bytes cmp container/heap container/list context encoding/json errors fmt io iter log maps "
            "math math/big math/bits math/cmplx math/rand math/rand/v2 os regexp runtime runtime/debug slices sort "
            "strconv strings sync sync/atomic text/tabwriter time unicode unicode/utf16 unicode/utf8 unique weak").split()

salida = os.path.abspath(sys.argv[1])
os.makedirs(salida, exist_ok=True)
goroot = subprocess.run([GO, "env", "GOROOT"], capture_output=True, text=True, check=True).stdout.strip()
env = dict(os.environ, GOOS="js", GOARCH="wasm", CGO_ENABLED="0", GOFLAGS="", GOTOOLCHAIN="local")
tmp = tempfile.mkdtemp()

CAMBIOS = [
    # escribir en la salida no cede el turno a otra goroutine, como en Linux (con fsCall, la
    # goroutine espera la respuesta de JavaScript y mientras tanto corren otras)
    ("syscall/fs_js.go", "\tif faketime && (fd == 1 || fd == 2) {",
     "\t// laboratorio de Mirar y ver · Go: escribir en la salida no cede el turno, como en Linux\n"
     "\tif !faketime && (fd == 1 || fd == 2) {\n"
     "\t\tbuf := uint8Array.New(len(b))\n"
     "\t\tjs.CopyBytesToJS(buf, b)\n"
     "\t\treturn jsFS.Call(\"writeSync\", fd, buf).Int(), nil\n"
     "\t}\n\n"
     "\tif faketime && (fd == 1 || fd == 2) {"),
    # la goroutine que nace en js/wasm, la que atiende a JavaScript (handleAsyncEvent), es del
    # runtime: no cuenta en runtime.NumGoroutine (en Linux no existe)
    ("runtime/traceback.go",
     "if f.funcID == abi.FuncID_runtime_main || f.funcID == abi.FuncID_corostart || f.funcID == abi.FuncID_handleAsyncEvent {",
     "if f.funcID == abi.FuncID_runtime_main || f.funcID == abi.FuncID_corostart {"),
    # la goroutine nueva se cuela (runnext), como en Linux; en js/wasm, sin sysmon, Go no lo hace
    ("runtime/proc.go", "\tif !haveSysmon && next {", "\tif false && next { // laboratorio de Mirar y ver · Go: runnext, como en Linux"),
]
reemplazos = {}
for arch, viejo, nuevo in CAMBIOS:
    orig = os.path.join(goroot, "src", arch)
    s = open(orig).read()
    assert s.count(viejo) == 1, arch + " ha cambiado"
    cambiado = os.path.join(tmp, arch.replace("/", "_"))
    open(cambiado, "w").write(s.replace(viejo, nuevo))
    reemplazos[orig] = cambiado
overlay = os.path.join(tmp, "overlay.json")
json.dump({"Replace": reemplazos}, open(overlay, "w"))


def gz(nombre, datos):
    with open(os.path.join(salida, nombre + ".gz"), "wb") as f:
        f.write(gzip.compress(datos, 9, mtime=0))


mod = os.path.join(tmp, "m")
os.makedirs(mod)
open(os.path.join(mod, "go.mod"), "w").write("module m\n\ngo 1.27\n")
r = subprocess.run([GO, "list", "-export", "-overlay=" + overlay, "-f", "{{.ImportPath}} {{.Export}}", "-deps"] + PAQUETES,
                   cwd=mod, env=env, capture_output=True, text=True, check=True)
indice, trozos = [], []
for linea in r.stdout.split("\n"):
    if not linea.strip():
        continue
    p, arch = linea.split(" ", 1)
    if not arch:
        continue
    b = open(arch, "rb").read()
    indice.append([p, len(b)])
    trozos.append(b)
ind = json.dumps(indice, separators=(",", ":")).encode()
gz("std.bin", len(ind).to_bytes(4, "little") + ind + b"".join(trozos))

for cmd in ("compile", "link"):
    out = os.path.join(tmp, cmd + ".wasm")
    subprocess.run([GO, "build", "-trimpath", "-ldflags=-s -w", "-o", out, "cmd/" + cmd], cwd=mod, env=env, check=True)
    gz(cmd + ".wasm", open(out, "rb").read())

out = os.path.join(tmp, "instrumenta.wasm")
subprocess.run([GO, "build", "-trimpath", "-ldflags=-s -w", "-o", out, "."], cwd=os.path.join(RAIZ, "lab", "instrumenta"), env=env, check=True)
gz("instrumenta.wasm", open(out, "rb").read())
with open(os.path.join(salida, "wasm_exec.js"), "w") as f:
    f.write(open(os.path.join(goroot, "lib", "wasm", "wasm_exec.js")).read())
version = subprocess.run([GO, "env", "GOVERSION"], capture_output=True, text=True, check=True).stdout.strip()
descarga = sum(os.path.getsize(os.path.join(salida, n)) for n in os.listdir(salida) if n.endswith(".gz"))
json.dump({"go": version, "descarga": descarga, "paquetes": sorted(p for p, _ in indice if "internal" not in p.split("/") and not p.startswith("vendor/"))},
          open(os.path.join(salida, "version.json"), "w"), ensure_ascii=False)
for n in ("obrador.mjs", "instrumentador.mjs", "trabajador.mjs"):
    with open(os.path.join(salida, n), "w") as f:
        f.write(open(os.path.join(RAIZ, "lab", "navegador", n)).read())
for n in sorted(os.listdir(salida)):
    print(n, os.path.getsize(os.path.join(salida, n)))
print(len(indice), "paquetes")
