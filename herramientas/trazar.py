#!/usr/bin/env python3
"""trazar.py · compila cada programa del libro con Go y lo traza con Delve, paso a paso.

Para cada programas/NN-nombre-k.go:
  1. lo copia a una carpeta fija (RUTA) y lo pone en marcha como lo harías tú: go run programa.go,
     en una pseudoterminal. Si no compila, guarda lo que dice el compilador (tal cual y en piezas:
     línea, columna y mensaje) y la traza se queda ahí.
  2. lo compila otra vez para Delve y lo traza con herramientas/rastro (un programa en Go).

Para que la traza salga siempre igual, esta segunda compilación cambia cinco cosas, y ninguna toca
el programa: el reloj es simulado, como en el Go Playground (-tags=faketime); el montón empieza
siempre en la misma dirección; el azar de Go tiene siempre la misma semilla; hay un solo
procesador, sin el vigilante que reparte el tiempo (sysmon); y cada goroutine empieza con una pila
de 32 KB en lugar de 2 KB. Así la pila de un programa del libro no tiene que crecer, y al crecer se
mudaría entera a otro sitio: sus variables cambiarían de dirección a mitad de la traza.

Uso:  python3 herramientas/trazar.py [programas/NOMBRE.go ...]
"""
import functools
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys

RAIZ = pathlib.Path(__file__).resolve().parent.parent
RUTA = pathlib.Path("/tmp/mirar-y-ver-go")
TALLER = pathlib.Path("/tmp/mirar-y-ver-go-taller")     # lo que hace falta para trazar
VERSION = "1.27.5"
ORDEN = ["go", "run", "programa.go"]


@functools.cache
def goroot():
    """La carpeta de Go 1.27.5. Se pueden cambiar archivos suyos al compilar (-overlay), salvo si está
    en la caché de módulos: en ese caso se hace una copia, en la misma carpeta en la que lo instala
    GitHub. El programa compilado lleva dentro esa ruta, y si su largo cambia, cambian las direcciones
    de lo que va detrás (como la tabla de métodos de una interfaz)."""
    env = dict(os.environ, GOTOOLCHAIN="go" + VERSION)
    r = pathlib.Path(subprocess.run(["go", "env", "GOROOT"], capture_output=True, text=True, env=env, check=True).stdout.strip())
    if "pkg/mod" in str(r):
        copia = pathlib.Path("/opt/hostedtoolcache/go") / VERSION / "x64"
        if not (copia / "VERSION").exists():
            shutil.copytree(r, copia, dirs_exist_ok=True)
            for p in [copia, *copia.rglob("*")]:
                p.chmod(p.stat().st_mode | 0o200)
            for p in [*(copia / "bin").iterdir(), *(copia / "pkg" / "tool").rglob("*")]:
                p.chmod(p.stat().st_mode | 0o111)
        r = copia
    if f"go{VERSION}" not in (r / "VERSION").read_text().split():
        sys.exit(f"Hace falta Go {VERSION}, y en {r} hay otro")
    return r


@functools.cache
def entorno():
    e = {"PATH": f"{goroot()}/bin:" + os.environ["PATH"], "HOME": os.environ.get("HOME", "/root"), "GOROOT": str(goroot()),
         "GOTOOLCHAIN": "local", "LC_ALL": "C", "TERM": "dumb"}
    return dict(e, **{k: os.environ[k] for k in ("GOPROXY", "HTTPS_PROXY", "SSL_CERT_FILE", "GOPATH", "GOCACHE") if k in os.environ})


@functools.cache
def rastro():
    """Prepara el rastreador y los tres archivos cambiados de Go."""
    TALLER.mkdir(exist_ok=True)
    subprocess.run(["go", "build", "-o", str(TALLER / "rastro"), "."], cwd=RAIZ / "herramientas" / "rastro", env=entorno(), check=True)
    cambios = {}
    for nombre, antes, despues in (
            ("rand.go", "\tglobalRand.state.Init(*seed)\n", "\tfor i := range seed {\n\t\tseed[i] = byte(i + 1)\n\t}\n\tglobalRand.state.Init(*seed)\n"),
            ("proc.go", 'const haveSysmon = GOARCH != "wasm"\n', "const haveSysmon = false\n"),
            ("stack.go", "\tstackMin = 2048\n", "\tstackMin = 32768\n")):
        original = goroot() / "src" / "runtime" / nombre
        texto = original.read_text(encoding="utf-8")
        if texto.count(antes) != 1:
            sys.exit(f"runtime/{nombre} ya no es como se esperaba")
        (TALLER / nombre).write_text(texto.replace(antes, despues), encoding="utf-8")
        cambios[str(original)] = str(TALLER / nombre)
    (TALLER / "cambios.json").write_text(json.dumps({"Replace": cambios}), encoding="utf-8")
    # Desde el capítulo 21 (el planificador), además, runnext como en un Go de verdad: sin sysmon, Go no
    # lo usa (para que dos goroutines que se pasan el turno no dejen sin él a las demás), y el orden en
    # que les toca a las goroutines no sería el de `go run`. Los programas del libro acaban siempre.
    antes = "\tif !haveSysmon && next {\n"
    texto = (TALLER / "proc.go").read_text(encoding="utf-8")
    if texto.count(antes) != 1:
        sys.exit("runtime/proc.go ya no es como se esperaba (runqput)")
    (TALLER / "proc-colas.go").write_text(texto.replace(antes, "\tif false && next {\n"), encoding="utf-8")
    colas = {k: (str(TALLER / "proc-colas.go") if v == str(TALLER / "proc.go") else v) for k, v in cambios.items()}
    (TALLER / "cambios-colas.json").write_text(json.dumps({"Replace": colas}), encoding="utf-8")
    return TALLER / "rastro"


def con_colas(ruta):
    """Desde el capítulo 21, las trazas llevan las colas del planificador, y runnext."""
    return ruta.stem[:2].isdigit() and int(ruta.stem[:2]) >= 21


def con_paquete(ruta):
    """Desde el capítulo 23, las trazas llevan las variables del paquete y lo que se hace antes de main."""
    return ruta.stem[:2].isdigit() and int(ruta.stem[:2]) >= 23


def con_zonas(ruta):
    """Desde el capítulo 25, cada goroutine lleva los límites de su pila."""
    return ruta.stem[:2].isdigit() and int(ruta.stem[:2]) >= 25


def es_prueba(ruta):
    """Desde el capítulo 24, un programa con funciones TestX(t *testing.T) es un archivo de pruebas: se
    copia como programa_test.go y se ejecuta con go test -v, como lo harías tú."""
    ruta = pathlib.Path(ruta)
    texto = ruta.read_text(encoding="utf-8")
    return (ruta.stem[:2].isdigit() and int(ruta.stem[:2]) >= 24 and not re.search(r"^func main\(\)", texto, re.M)
            and re.search(r"^func (Test\w*\(t \*testing\.T|Benchmark\w*\(b \*testing\.B)\) \{", texto, re.M) is not None)


def es_medida(ruta):
    """Desde el capítulo 25: un archivo de pruebas con funciones BenchmarkX(b *testing.B) y sin TestX
    se ejecuta como medida, con 3 vueltas (-benchtime=3x) y un solo fogón (-cpu=1)."""
    texto = pathlib.Path(ruta).read_text(encoding="utf-8")
    return es_prueba(ruta) and not re.search(r"^func Test\w*\(t \*testing\.T\) \{", texto, re.M)


ORDEN_MEDIDA = ["go", "test", "-run=^$", "-bench=.", "-benchtime=3x", "-cpu=1", "programa_test.go"]
ARGS_MEDIDA = ["-test.run=^$", "-test.bench=.", "-test.benchtime=3x", "-test.cpu=1"]


ORDEN_PRUEBA = ["go", "test", "-v", "programa_test.go"]


def prepara(fuente):
    if RUTA.exists():
        shutil.rmtree(RUTA)
    RUTA.mkdir(parents=True)
    shutil.copy(fuente, RUTA / ("programa_test.go" if es_prueba(fuente) else "programa.go"))
    # desde el capítulo 26: los textos que nombra el programa (quijote.txt), a su lado
    texto = pathlib.Path(fuente).read_text(encoding="utf-8")
    for t in sorted((RAIZ / "textos").glob("*.txt")):
        if t.name in texto:
            shutil.copy(t, RUTA / t.name)


def limpia_prueba(t):
    """go test escribe lo que tarda cada prueba y el paquete entero, y eso cambia de una vez a otra. Las
    del libro no esperan a nada: cada prueba tarda 0.00s; el total se cambia por «…»."""
    t = re.sub(r"^(\s*--- (?:PASS|FAIL|SKIP): .*) \(\d+\.\d+s\)$", r"\1 (0.00s)", t, flags=re.M)
    # las medidas: el procesador y lo que tarda cada vuelta cambian de un ordenador a otro
    t = re.sub(r"^cpu: .*$", "cpu: …", t, flags=re.M)
    # (con el reloj del visualizador, que no corre, testing ni siquiera escribe los ns/op)
    t = re.sub(r"^(Benchmark\S*\s+\d+)(?:\s+\d+(?:\.\d+)? ns/op)?$", r"\1\t… ns/op", t, flags=re.M)
    return re.sub(r"^(ok  |FAIL)\tcommand-line-arguments\t\d+\.\d+s$", r"\1\tcommand-line-arguments\t…", t, flags=re.M)


def en_terminal(orden, entrada=None, extra=None):
    """(lo que sale por la terminal, el código con el que acaba)"""
    import pty
    maestro, esclavo = pty.openpty()
    with open(entrada or os.devnull, "rb") as e:
        p = subprocess.Popen(orden, cwd=RUTA, stdin=e, stdout=esclavo, stderr=esclavo, env=dict(entorno(), **(extra or {})))
    os.close(esclavo)
    trozos = []
    while True:
        try:
            b = os.read(maestro, 4096)
        except OSError:
            break
        if not b:
            break
        trozos.append(b)
    os.close(maestro)
    rc = p.wait(timeout=60)
    return b"".join(trozos).decode("utf-8", "replace").replace("\r\n", "\n"), rc


def limpia(t):
    """Los rastros de un pánico llevan direcciones que cambian: «main.f(0xc000012345)» y «+0x1d».
    Las del montón de un go run normal, como «0x19447e60e030», también cambian cada vez."""
    t = re.sub(r"0xc[0-9a-f]{9}\b", "0xc…", t)
    t = re.sub(r"0x(?!f{16}\b)[0-9a-f]{10,}\b", "0x…", t)
    # Y el número de una goroutine que no es main depende de cuántas ha lanzado ya el propio Go.
    return re.sub(r"^goroutine (?!1 )\d+ \[", "goroutine … [", t, flags=re.M)


def ejecuta(fuente, entrada=None):
    """Lo mismo que harías tú: go run programa.go."""
    prepara(fuente)
    prueba = es_prueba(fuente)
    orden = (ORDEN_MEDIDA if es_medida(fuente) else ORDEN_PRUEBA) if prueba else ORDEN
    # Desde el capítulo 21, los programas piden un solo fogón con runtime.GOMAXPROCS(1). Al pasar de
    # varios a uno, muy de vez en cuando (3 de cada 1000), main cede el fogón una vez al empezar y el
    # orden cambia; con un solo fogón desde el principio, como dentro de Delve, no pasa.
    salida, rc = en_terminal(orden, entrada, {"GOMAXPROCS": "1"} if con_colas(pathlib.Path(fuente)) else None)
    if salida.startswith("# command-line-arguments\n") or salida.startswith("# command-line-arguments [") or re.match(r"programa(?:_test)?\.go:\d+:\d+: ", salida):
        piezas = [{"linea": int(m[1]), "col": int(m[2]), "mensaje": m[3]} for m in re.finditer(r"^(?:\./)?programa(?:_test)?\.go:(\d+):(\d+): (.*)$", salida, re.M)]
        return {"compilacion": {"orden": " ".join(orden), "mensajes": salida, "piezas": piezas, "ok": False}}
    salida = limpia(salida)
    if prueba:
        salida = limpia_prueba(salida)
    return {"compilacion": {"orden": " ".join(orden), "mensajes": "", "piezas": [], "ok": True},
            "ejecucion": {"salida": salida, "codigo_salida": rc}, **({"prueba": True} if prueba else {})}


def traza(ruta):
    ruta = pathlib.Path(ruta)
    entrada = ruta.with_suffix(".entrada")
    entrada = entrada if entrada.exists() else None
    t = {"codigo": ruta.read_text(encoding="utf-8"), **ejecuta(ruta, entrada)}
    ok = t["compilacion"]["ok"]
    if ok:
        programa = rastro()
        prueba = es_prueba(ruta)
        fuente = "programa_test.go" if prueba else "programa.go"
        compila = ["go", "test", "-c"] if prueba else ["go", "build"]
        r = subprocess.run(compila + ["-overlay", str(TALLER / ("cambios-colas.json" if con_colas(ruta) else "cambios.json")), "-gcflags=all=-N -l", "-tags=faketime", "-o", "programa-delve", fuente],
                           cwd=RUTA, env=dict(entorno(), GOEXPERIMENT="norandomizedheapbase64"), capture_output=True, text=True)
        if r.returncode:
            sys.exit(f"{ruta.name}: no compila para Delve\n{r.stderr}")
        r = subprocess.run([programa, RUTA / "programa-delve", RUTA / fuente, RUTA / "salida.txt", RUTA / "traza.json"] + ((ARGS_MEDIDA if es_medida(ruta) else ["-test.v"]) if prueba else []),
                           cwd=RUTA, capture_output=True, text=True, timeout=300,
                           env=dict(os.environ, **({"RASTRO_COLAS": "1"} if con_colas(ruta) and not prueba else {}), **({"RASTRO_PAQUETE": "1"} if con_paquete(ruta) else {}),
                                    **({"RASTRO_PRUEBA": "1"} if prueba else {}), **({"RASTRO_ZONAS": "1"} if con_zonas(ruta) else {})))
        if r.returncode:
            sys.exit(f"{ruta.name}: no se ha podido trazar\n{r.stdout[-2000:]}\n{r.stderr[-2000:]}")
        dentro = json.loads((RUTA / "traza.json").read_text(encoding="utf-8"))
        t.update(dentro)
        if prueba and es_medida(ruta):
            # al entrar en el for de b.Loop, Delve para dos veces en la misma línea sin que cambie nada
            t["pasos"] = [p for i, p in enumerate(t["pasos"]) if not (i and p == t["pasos"][i - 1])]
        if prueba:
            for p in t["pasos"] + [t["fin"]]:
                if p.get("escribe"):
                    p["escribe"] = limpia_prueba(p["escribe"])
        escrito = "".join(p.get("escribe", "") for p in t["pasos"]) + t["fin"].get("escribe", "")
        fuera = t["ejecucion"]["salida"]
        if prueba:
            # el ejecutable de las pruebas escribe hasta PASS o FAIL; la última línea la pone go test
            escrito = limpia_prueba(escrito)
            if re.fullmatch(r"(ok  |FAIL)\tcommand-line-arguments\t…\n(FAIL\n)?", fuera[len(escrito):]) and fuera.startswith(escrito):
                fuera = escrito
        # si el programa se rompe, detrás de lo que escribe van los mensajes de Go
        if not t["cortado"] and not (fuera == escrito if t["fin"]["motivo"] == "acaba" and not t["fin"]["codigo"] else fuera.startswith(escrito.split("panic:")[0].split("fatal error:")[0])):
            sys.exit(f"{ruta.name}: dentro de Delve hace otra cosa:\n{escrito!r}\n{fuera!r}")
    destino = RAIZ / "datos" / "trazas" / (ruta.stem + ".json")
    destino.write_text(json.dumps(t, ensure_ascii=False, separators=(",", ":")) + "\n", encoding="utf-8")
    print("Traza:", ruta.stem, f"({len(t['pasos'])} pasos)" if ok else "(no compila)")
    return t


if __name__ == "__main__":
    for r in sys.argv[1:] or sorted(str(p) for p in (RAIZ / "programas").glob("*.go")):
        traza(r)
