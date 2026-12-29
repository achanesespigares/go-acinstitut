"""construye.py · monta el libro en inglés en en/_obra y, con --web, lo construye con MyST en /en.

    python3 en/construye.py                    capítulos, visualizadores y datos (sin web)
    python3 en/construye.py --web              además, la web en en/_obra/_build/html, lista para copiar a /en
    python3 en/construye.py --graba [14 15…]   vuelve a compilar, a ejecutar y a trazar con Delve los programas en inglés (los de los
                                               capítulos y los de comprobaciones/) y guarda lo que dicen: las trazas, en en/datos/trazas;
                                               lo del laboratorio, en en/lab; y las comprobaciones, en en/checks
    python3 en/construye.py --comprobar        lo mismo, sin guardar nada: se para si algo no coincide con lo guardado

Los programas en inglés son los del español con otros nombres (codigo.py). Los graban las mismas herramientas (herramientas/*.py),
con el archivo program.go en lugar de programa.go. La carpeta es /tmp/look-and-see-go, una letra más larga, para que la ruta del
programa, que Go guarda dentro del ejecutable, mida lo mismo y las direcciones se parezcan a las del libro en español. Lo grabado
se guarda en el repositorio: al publicar no hace falta grabar nada. Para grabar hace falta Go 1.27.5 (mejor en la carpeta en la que
lo instala GitHub, /opt/hostedtoolcache/go/1.27.5/x64, y es obligatorio para el laboratorio) y Node.

Las medidas de tiempo del capítulo 25 no se repiten: son las del ordenador en el que se escribió el libro.
"""
import json, os, re, shutil, subprocess, sys
from pathlib import Path

EN = Path(__file__).resolve().parent
sys.path.insert(0, str(EN))
import codigo  # noqa: E402

RAIZ, OBRA = EN.parent, EN / "_obra"
GRABA = OBRA / "graba"
WIDGETS = [f"widgets/{n}.mjs" for n in ("traza-go", "laboratorio", "hilo", "rutas")]
LAB = ["lab/traza.mjs", "lab/navegador/obrador.mjs"]
TITULO_A_FONDO = 'content:"A fondo"', 'content:"In depth"'

# lo que cambia en cada herramienta: el nombre del programa, la carpeta y las palabras que quedan grabadas
PROGRAMA = (r"\bprograma(?=_test\.go|\.go|-delve|\(\?:_test\))", "program")
CAMBIOS = {
    "trazar.py": [PROGRAMA, (r"mirar-y-ver-go-taller", "look-and-see-go-tools"), (r"mirar-y-ver-go(?=\")", "look-and-see-go")],
    "comprobar.py": [(re.escape("[…el rastro de la pila, recortado…]"), "[…the stack trace, cut short…]"), (r"\(código \{", "(code {")],
    "rastro/main.go": [(r'"limpiezas"', '"cleanups"')],
    "extraer.py": [], "coincide.py": [], "lab_ejemplos.py": [], "lab_navegador.py": [], "lab_conformidad.mjs": [], "lab_compara.mjs": [],
    "rastro/go.mod": [], "rastro/go.sum": [],
}
# comprobaciones/13-closures-a.go → en/checks/13-closures-a.go: el nombre del capítulo en inglés
CAPITULOS = {p.name[:2]: p.stem for p in (EN / "chapters").glob("[0-9]*.md")}
# lo que el laboratorio carga de aquí; lo demás (Go en WebAssembly) lo hace herramientas/lab_navegador.py y es el mismo en los dos idiomas
GO_WASM = ("compile.wasm.gz", "link.wasm.gz", "std.bin.gz", "instrumenta.wasm.gz", "wasm_exec.js", "version.json")


def corre(*a, **k):
    subprocess.run([str(x) for x in a], check=True, **k)


def traduce(archivos, destino):
    corre(sys.executable, EN / "traduce.py", *[x for f in archivos for x in (RAIZ / f, EN / "textos" / f"{Path(f).name}.txt", destino / f)])


def en_ingles(nombre):
    """El nombre de un archivo de una comprobación: 13-cierres-a.go → 13-closures-a.go."""
    m = re.match(r"(\d\d)-.*-([a-z]\..+)$", nombre)
    return f"{CAPITULOS[m.group(1)]}-{m.group(2)}"


def monta():
    """El libro en inglés en en/_obra: capítulos, estilo, visualizadores, laboratorio y datos."""
    shutil.copytree(EN / "chapters", OBRA / "chapters")
    for f in ("index.md", "myst.yml"):
        shutil.copy(EN / f, OBRA / f)
    shutil.copytree(EN / "datos", OBRA / "datos")
    shutil.copytree(EN / "lab", OBRA / "lab")
    shutil.copytree(RAIZ / "estilo", OBRA / "estilo")
    css = OBRA / "estilo" / "ac-institut.css"
    texto = css.read_text(encoding="utf-8")
    if texto.count(TITULO_A_FONDO[0]) != 1:
        raise SystemExit("estilo/ac-institut.css: ya no está la cápsula «A fondo»")
    css.write_text(texto.replace(*TITULO_A_FONDO) + (EN / "estilo-en.css").read_text(encoding="utf-8"), encoding="utf-8")
    (OBRA / "node_modules").symlink_to(RAIZ / "node_modules")
    shutil.copy(RAIZ / "package.json", OBRA)
    traduce(WIDGETS + LAB, OBRA)


def web():
    corre(RAIZ / "node_modules" / ".bin" / "myst", "build", "--html", cwd=OBRA, env={**os.environ, "BASE_URL": "/en"})
    html = OBRA / "_build" / "html"
    shutil.copytree(OBRA / "datos", html / "datos")
    # el laboratorio, en /en/lab/ (como el español, en /lab/): Go en el navegador es el mismo; si ya está hecho para el español, se copia
    lab, hecho = html / "lab", RAIZ / "_build" / "html" / "lab"
    if all((hecho / f).exists() for f in GO_WASM):
        lab.mkdir(parents=True)
        for f in GO_WASM:
            shutil.copy(hecho / f, lab)
    else:
        corre(sys.executable, RAIZ / "herramientas" / "lab_navegador.py", lab, stdout=subprocess.DEVNULL)
    for f in ("lab/traza.mjs", "lab/ejemplos.json", "lab/conformidad.json", "widgets/traza-go.mjs", "lab/navegador/obrador.mjs"):
        shutil.copy(OBRA / f, lab)
    for f in ("instrumentador.mjs", "trabajador.mjs"):                         # no llevan textos
        shutil.copy(RAIZ / "lab" / "navegador" / f, lab)
    # todo lo que piden los visualizadores y el laboratorio tiene que estar en la web
    pide = {(c.name, a) for c in (EN / "chapters").glob("*.md") for a in re.findall(r'"archivo":"([^"]+)"', c.read_text(encoding="utf-8"))}
    # y lo que enlazan los capítulos en el repositorio
    rutas = {(c.name, a) for c in (EN / "chapters").glob("*.md")
             for a in re.findall(r"github\.com/achanesespigares/go-acinstitut/(?:blob|tree)/main/([^)#]+)", c.read_text(encoding="utf-8"))}
    rotos = [f"{c}: {a}" for c, a in sorted(pide) if not (html / a).exists()] + [f"{c}: {a}" for c, a in sorted(rutas) if not (RAIZ / a).exists()]
    if rotos:
        raise SystemExit("archivos que no están: " + ", ".join(rotos))


def monta_graba(solo):
    """La misma estructura que el repositorio, con los programas en inglés, para que las herramientas la lean tal cual."""
    shutil.rmtree(GRABA, ignore_errors=True)
    for d in ("capitulos", "programas", "comprobaciones", "herramientas/rastro", "datos/trazas"):
        (GRABA / d).mkdir(parents=True)
    si = lambda n: not solo or n[:2] in solo  # noqa: E731
    for c in (EN / "chapters").glob("[0-9]*.md"):
        if si(c.name):
            shutil.copy(c, GRABA / "capitulos")
    for h, cambios in CAMBIOS.items():
        t = (RAIZ / "herramientas" / h).read_text(encoding="utf-8")
        for a, b in cambios:
            t, n = re.subn(a, b, t)
            if not n:
                raise SystemExit(f"herramientas/{h}: ya no está {a!r}")
        (GRABA / "herramientas" / h).write_text(t, encoding="utf-8")
    (GRABA / "textos").symlink_to(RAIZ / "textos")
    shutil.copytree(RAIZ / "lab", GRABA / "lab", ignore=shutil.ignore_patterns("*.json"))
    traduce(LAB, GRABA)
    for p in (RAIZ / "comprobaciones").iterdir():
        if si(p.name) and p.suffix != ".txt":
            t, cap = p.read_text(encoding="utf-8"), codigo.ambito(p)
            t = codigo.traduce(t, cap) if p.suffix == ".go" else codigo.ordenes(t, cap)
            (GRABA / "comprobaciones" / en_ingles(p.name)).write_text(t, encoding="utf-8")


def graba(solo):
    monta_graba(solo)
    corre(sys.executable, "herramientas/extraer.py", cwd=GRABA)
    for h in ["trazar", "comprobar"] + ([] if solo else ["lab_ejemplos"]):
        r = subprocess.run([sys.executable, f"herramientas/{h}.py"], cwd=GRABA, capture_output=True, text=True)
        if r.returncode:
            raise SystemExit(f"{h}.py: {r.stdout[-1500:]}\n{r.stderr[-3000:]}")
        print(f"{h}: {len(r.stdout.splitlines())}", flush=True)
    if not solo:
        # el laboratorio, comparado con lo que se acaba de grabar
        corre(sys.executable, "herramientas/lab_navegador.py", OBRA / "labnav", cwd=GRABA, stdout=subprocess.DEVNULL)
        corre("node", "--expose-gc", "herramientas/lab_conformidad.mjs", OBRA / "labnav", cwd=GRABA)


def grabado(solo):
    """Dónde se guarda cada cosa que se acaba de grabar: {archivo de en/: archivo recién hecho}."""
    out = {EN / "datos" / "trazas" / p.name: p for p in sorted((GRABA / "datos" / "trazas").glob("*.json"))}
    out |= {EN / "checks" / p.name: p for p in sorted((GRABA / "comprobaciones").iterdir())}
    return out if solo else out | {EN / "lab" / f: GRABA / "lab" / f for f in ("ejemplos.json", "conformidad.json")}


def coinciden(viejo, nuevo):
    """¿Dicen lo mismo, con las tolerancias de herramientas/coincide.py (tiempos y últimas cifras)?"""
    sys.path.insert(0, str(RAIZ / "herramientas"))
    import coincide as c
    a, b = viejo.read_bytes(), nuevo.read_bytes()
    if a == b:
        return True
    if viejo.suffix == ".json":
        return c.valores(json.loads(a), json.loads(b))
    return viejo.suffix == ".txt" and c.textos(*(c.sin_medidas(x.decode("utf-8")) for x in (a, b)))


if __name__ == "__main__":
    shutil.rmtree(OBRA, ignore_errors=True)
    OBRA.mkdir()
    if "--graba" in sys.argv or "--comprobar" in sys.argv:
        solo = [a for a in sys.argv[1:] if a[0] != "-"]
        graba(solo)
        nuevos = grabado(solo)
        cambian = [d for d, o in nuevos.items() if not d.exists() or not coinciden(d, o)]
        fijos = {EN / "datos" / "coleccion.json"}                                # lo que no se graba
        sobran = [] if solo else [p for d in ("datos", "checks", "lab") for p in (EN / d).rglob("*") if p.is_file() and p not in nuevos and p not in fijos]
        if "--graba" in sys.argv:
            for d in cambian:                                       # lo que no ha cambiado no se toca
                d.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy(nuevos[d], d)
            for p in sobran:
                p.unlink()
            print(f"{len(nuevos)} archivos grabados, {len(cambian)} nuevos o cambiados, {len(sobran)} quitados")
        elif cambian or sobran:
            raise SystemExit("no coincide con lo guardado: " + ", ".join(p.relative_to(EN).as_posix() for p in cambian + sobran))
        else:
            print(f"{len(nuevos)} archivos, iguales que los guardados")
        if solo:
            raise SystemExit
    if "--comprobar" not in sys.argv:
        monta()
    if "--web" in sys.argv:
        web()
