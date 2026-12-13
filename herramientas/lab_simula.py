"""El Go Playground, en casa: para probar el laboratorio sin llamar al de verdad.

Hace lo que hace el Playground con un programa (golang.org/x/playground, sandbox.go y play.go):
lo compila con -tags=faketime en un módulo «play», lo ejecuta (5 s como mucho) y convierte lo que
escribe en eventos {Message, Kind, Delay}, con las mismas reglas: cada escritura lleva una cabecera
0 0 'P' 'B' + 8 bytes de tiempo + 4 de longitud; dos seguidas con el mismo tiempo se juntan; la
salida y los errores se mezclan por tiempo (con el mismo tiempo, primero los errores).

  python3 herramientas/lab_simula.py programa.go [--instrumenta] > respuesta.json
"""
import json
import os
import shutil
import struct
import subprocess
import sys
import tempfile

GO = "/opt/hostedtoolcache/go/1.27.5/x64/bin/go"
RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
EPOCH = 1257894000 * 10**9


def instrumenta(src):
    r = subprocess.run([GO, "run", "."], input=src.encode(), capture_output=True,
                       cwd=os.path.join(RAIZ, "lab", "instrumenta"))
    if r.returncode:
        return None
    return r.stdout.decode()


def decode(kind, out):
    magic, ev, last, i = b"\x00\x00PB", [], EPOCH, 0

    def add(t, b):
        nonlocal last
        if ev and ev[-1]["t"] == t:
            ev[-1]["m"] += b
        else:
            ev.append({"m": b, "k": kind, "t": t})
        last = t
    while i < len(out):
        if not out.startswith(magic, i):
            j = out.find(magic, i)
            if j < 0:
                add(last, out[i:])
                break
            add(last, out[i:j])
            i = j
        i += 4
        t, n = struct.unpack(">QI", out[i:i + 12])
        t = max(t, last)
        i += 12
        add(t, out[i:i + n])
        i += n
    return ev


def eventos(stdout, stderr):
    a, b = decode("stdout", stdout), decode("stderr", stderr)
    todos, i, j = [], 0, 0
    while i < len(a) and j < len(b):
        if a[i]["t"] < b[j]["t"]:
            todos.append(a[i]); i += 1
        else:
            todos.append(b[j]); j += 1
    todos += a[i:] + b[j:]
    res, ahora = [], EPOCH
    for e in todos:
        d = max(e["t"] - ahora, 0)
        res.append({"Message": e["m"].decode("utf-8", "replace"), "Kind": e["k"], "Delay": d})
        if d > 0:
            ahora = e["t"]
    return res


def ejecuta(src, gomod="module play\n\ngo 1.27\n"):
    d = tempfile.mkdtemp()
    try:
        open(os.path.join(d, "prog.go"), "w").write(src)
        open(os.path.join(d, "go.mod"), "w").write(gomod)
        env = {"PATH": os.environ["PATH"], "HOME": os.environ.get("HOME", "/root"), "GOTOOLCHAIN": "local",
               "GOOS": "linux", "GOARCH": "amd64", "CGO_ENABLED": "0", "GOFLAGS": "-mod=mod",
               "GOCACHE": os.path.expanduser("~/.cache/go-build-lab"), "GOPROXY": "off"}
        r = subprocess.run([GO, "build", "-o", "a.out", "-tags=faketime", "."], cwd=d, env=env, capture_output=True)
        if r.returncode:
            return {"Errors": r.stderr.decode().replace(d + "/", "").replace("# play\n", "", 1), "Events": None, "Status": 0}
        try:
            r = subprocess.run(["./a.out"], cwd=d, capture_output=True, timeout=5, env={})
        except subprocess.TimeoutExpired:
            return {"Errors": "timeout running program", "Events": None, "Status": 0}
        return {"Errors": "", "Events": eventos(r.stdout, r.stderr), "Status": r.returncode}
    finally:
        shutil.rmtree(d)


if __name__ == "__main__":
    src = open(sys.argv[1]).read()
    if "--instrumenta" in sys.argv:
        src = instrumenta(src) or src
    json.dump(ejecuta(src), sys.stdout, ensure_ascii=False)
