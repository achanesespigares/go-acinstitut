"""codigo.py · traduce los programas del libro (los de los capítulos y los de comprobaciones/) con nombres.txt.

Solo cambia los nombres, los textos entre comillas y los comentarios: ni una instrucción ni una línea. Así cada programa inglés
es el español con otros nombres, y se puede comprobar (en/comprobaciones/bloques.py). Las columnas las vuelve a alinear gofmt.

    python3 en/codigo.py ARCHIVO [CAPITULO]     escribe la traducción de un .go o de un .ordenes
    from codigo import traduce, ordenes         traduce(c, "07", avisa=lista)
"""
import functools
import re
import subprocess
import sys
from pathlib import Path

EN = Path(__file__).resolve().parent
TROZO = re.compile(r"(?P<com>//[^\n]*|/\*.*?\*/)|(?P<cruda>`[^`]*`)|(?P<cad>\"(?:[^\"\\\n]|\\.)*\")"
                   r"|(?P<car>'(?:[^'\\\n]|\\(?:x[0-9a-fA-F]{2}|u[0-9a-fA-F]{4}|.))')"
                   r"|(?P<num>\d[\d_]*(?:\.\d[\d_]*)?(?:[eE][+-]?\d+)?\w*)|(?P<nom>[^\W\d]\w*)|(?P<otro>.)", re.S)
F = EN / "comprobaciones" / "no-se-traducen.txt"
CONOCIDOS = {x for l in F.read_text(encoding="utf-8").splitlines() for x in ([l] if re.match(r"\"|`|//|'", l) else l.split())} if F.exists() else set()
# un texto que lleva dentro nombres del libro, y no una frase: una ruta, un módulo o un programa en una sola línea
RUTA = re.compile(r"\"(?:[\w.ñ^$-]*/[\w./ñ-]*|[\w-]+\.(?:go|mod|txt|out)|(?:module|package) [\w./]+(?:\\n.*)?)\"$", re.S)


def lee():
    comunes, propios = {}, {}
    for n, l in enumerate((EN / "nombres.txt").read_text(encoding="utf-8").splitlines(), 1):
        if not l.strip() or l.startswith("# "):
            continue
        if l.count("⟹") != 1:
            raise SystemExit(f"nombres.txt:{n}: hace falta un «⟹» y solo uno")
        a, b = l.split("⟹")
        m = re.match(r"\[([\w-]+(?:,[\w-]+)*)\] (.*)", a, re.S)
        for c in m.group(1).split(",") if m else [None]:
            d = comunes if c is None else propios.setdefault(c, {})
            k = m.group(2) if m else a
            if k in d:
                raise SystemExit(f"nombres.txt:{n}: «{k}» está dos veces")
            d[k] = b
    return comunes, propios


COMUNES, PROPIOS = lee()


def tabla(capitulo):
    """capitulo: «08», «08-3» (el programa de una traza) o «08e» (una comprobación): lo de su capítulo y, encima, lo suyo."""
    c = capitulo or ""
    return {**COMUNES, **PROPIOS.get(c[:2], {}), **PROPIOS.get(c, {})}


def ambito(ruta):
    """El capítulo de un programa: 08-mapas-3 → 08-3; 08-mapas-e → 08e."""
    r = Path(ruta)
    if m := re.match(r"(\d\d)-.*-([a-z])$", r.stem):
        return m.group(1) + m.group(2)
    m = re.match(r"(\d\d)-.*-(\d+)$", r.stem)
    return f"{m.group(1)}-{m.group(2)}" if m else r.stem[:2] if r.stem[:2].isdigit() else None


BLOQUE = re.compile(r"^( *)(`{3,})([^\n]*)\n(.*?)^\1\2 *$", re.S | re.M)


def bloques(texto, capitulo):
    """Todos los bloques de un capítulo, en orden: (match, ámbito). El ámbito es «14-4» si es el programa de la traza 14-genericos-4
    (el que va justo antes de su visualizador), y «14» si no."""
    out, previo = [], None
    for m in BLOQUE.finditer(texto):
        out.append([m, capitulo])
        if m.group(3).strip() == "go":
            previo = out[-1]
        elif "anywidget" in m.group(3) and previo and (a := re.search(r'"archivo":"[^"]*?-(\d+)\.json"', m.group(4))):
            previo[1], previo = f"{capitulo}-{a.group(1)}", None
    return [tuple(x) for x in out]


@functools.cache
def gofmt(t):
    """El programa como lo deja gofmt, o None si no se puede leer (hay programas que no compilan a propósito)."""
    r = subprocess.run(["gofmt"], input=t, capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else None


def traduce(t, capitulo=None, avisa=None):
    tab = tabla(capitulo)

    def cambia(m):
        s, g = m.group(), m.lastgroup
        if g in ("otro", "num"):
            return s
        if s in tab:
            return tab[s]
        if g == "cruda":
            if "\n" in s or "package " in s:                           # un programa de Go (o un go.mod) dentro de otro
                return "`" + traduce(s[1:-1], capitulo, avisa) + "`"
            if 'json:"' in s:
                return palabras(s, tab)
        if g == "com" and "#include" in s:                             # el C de un programa con cgo
            return "/*" + traduce(s[2:-2], capitulo, avisa) + "*/"
        if g == "cad" and RUTA.match(s):
            return palabras(s, tab)
        if avisa is not None and s not in CONOCIDOS and (g != "cad" or re.search(r"[^\W\d_]{2,}|\b[yoe]\b|[^\x00-\x7f]", re.sub(r"%[-\d.]*[a-zA-Z]|\\.", " ", s))) and (g != "car" or re.search(r"[^\x00-\x7f]", s)):
            avisa.append((g, s))
        return s
    nuevo = TROZO.sub(cambia, t)
    antes = t.lstrip("\n")
    if re.search(r"^package ", antes, re.M) and gofmt(antes) == antes:      # si el español está como lo deja gofmt, el inglés también
        sangria = nuevo[:len(nuevo) - len(nuevo.lstrip("\n"))]
        return sangria + (gofmt(nuevo.lstrip("\n")) or nuevo.lstrip("\n"))
    return fragmento(t, nuevo) or alinea(t, nuevo)


def fragmento(es, en):
    """Un trozo de programa, sin package y quizá dentro de una lista: gofmt también los sabe leer."""
    if not re.search(r"^ *(?:type|const|var|func|\w+ :?= )", es, re.M):
        return None
    lineas = [x for x in es.split("\n") if x.strip()]
    margen = min(len(x) - len(x.lstrip(" ")) for x in lineas)
    espacios = not any(x.startswith("\t") for x in lineas)

    def tabuladores(t):
        t = "\n".join(x[margen:] for x in t.split("\n"))
        return re.sub(r"^(?: {4})+", lambda m: "\t" * (len(m[0]) // 4), t, flags=re.M) if espacios else t
    if gofmt(tabuladores(es)) != tabuladores(es) or not (nuevo := gofmt(tabuladores(en))):
        a, b = es.split("\n\n"), en.split("\n\n")
        if len(a) == 1 or len(a) != len(b):
            return None
        return "\n\n".join(fragmento(x, y) or y for x, y in zip(a, b))
    if espacios:
        nuevo = re.sub(r"^\t+", lambda m: "    " * len(m[0]), nuevo, flags=re.M)
    return "\n".join(" " * margen + x if x else x for x in nuevo.split("\n"))


def palabras(s, tab):
    return re.sub(r"\\+[ntr\"0]|[^\W\d]\w*", lambda m: tab.get(m.group(), m.group()), s)


def alinea(es, en):
    """Con otros nombres, las columnas se mueven: los comentarios que iban en columna vuelven a ir en columna."""
    a, b = es.split("\n"), en.split("\n")
    if len(a) != len(b):
        return en
    col = [m.start(1) if (m := re.match(r"[^\n]*?\S *  (//[^\"]*)$", x)) else None for x in a]
    i = 0
    while i < len(a):
        j = i + 1
        while col[i] is not None and j < len(a) and col[j] == col[i]:
            j += 1
        if j - i > 1:
            corte = [b[x].rfind("  //") + 2 for x in range(i, j)]
            partes = [(b[x][:c].rstrip(), b[x][c:]) for x, c in zip(range(i, j), corte)]
            hueco = min(col[x] - len(a[x][:col[x]].rstrip()) for x in range(i, j))
            fin = max(len(p) for p, _ in partes) + hueco
            for x, (p, c) in zip(range(i, j), partes):
                b[x] = p.ljust(fin) + c
        i = j
    return "\n".join(b)


def ordenes(t, capitulo=None, avisa=None):
    """Las órdenes de la terminal de una comprobación (o un bloque de texto): las frases de la tabla que empiezan por «$» y,
    después, los textos entre comillas y los nombres."""
    tab = tabla(capitulo)
    marcas = []
    frases = {k[1:]: v for k, v in tab.items() if k.startswith("$")}
    for k, v in tab.items():
        if k.startswith('"') or k.startswith("//"):
            frases[k] = v
    for k in sorted(frases, key=len, reverse=True):
        if k in t:
            marcas.append(frases[k])
            t = t.replace(k, f"\x00{len(marcas) - 1}\x01")

    def cambia(m):
        s = m.group()
        if s[0] in "\\\x00" or s not in tab:
            if avisa is not None and s[0] not in "\\\x00" and s not in CONOCIDOS:
                avisa.append(("orden", s))
            return s
        return tab[s]
    t = re.sub(r"\\+[ntr\"0]|\x00\d+\x01|[^\W\d]\w*", cambia, t)
    while "\x00" in t:
        t = re.sub(r"\x00(\d+)\x01", lambda m: marcas[int(m.group(1))], t)
    return t


if __name__ == "__main__":
    f, avisos = Path(sys.argv[1]), []
    cap = sys.argv[2] if len(sys.argv) > 2 else ambito(f)
    t = f.read_text(encoding="utf-8")
    sys.stdout.write(ordenes(t, cap, avisos) if f.suffix == ".ordenes" else traduce(t, cap, avisos))
    for a in dict.fromkeys(avisos):
        print("·", *a, file=sys.stderr)
