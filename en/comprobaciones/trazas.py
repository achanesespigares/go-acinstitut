"""trazas.py · lo que grabaron Go y Delve, en los dos idiomas: ¿es el mismo programa con otros nombres?

    python3 en/comprobaciones/trazas.py [14 15…] [--todo]

Recorre cada archivo de datos/ y el suyo de en/datos/. Los números (líneas, direcciones, bytes, valores, cuentas) tienen que ser
los mismos, y los nombres, los de nombres.txt. Lo que cambia porque cambia un texto (sus letras, su longitud, lo que el
programa escribe, los bytes con su dirección) no se enseña. Lo que sale es lo que hay que mirar.
"""
import json, re, sys
from pathlib import Path

EN = Path(__file__).resolve().parent.parent
RAIZ = EN.parent
sys.path[:0] = [str(EN), str(RAIZ / "herramientas")]
import codigo, coincide  # noqa: E402,E401

solo = [a for a in sys.argv[1:] if a[0] != "-"]
TEXTO = {"salida", "mensajes", "orden", "codigo", "escribe", "texto"}
total = distintos = 0


# las palabras que escriben las propias herramientas
FRASES = {"limpiezas": "cleanups"}


def mira(a, b, ruta, amb, out):
    if type(a) is not type(b):
        out.append((ruta, a, b))
    elif isinstance(a, dict):
        if a.get("clase") == b.get("clase") == "string":            # un texto: sus letras, cuántas son y dónde están cambian con el idioma
            a, b = ({k: v for k, v in x.items() if k not in ("ptr", "len", "debajo")} for x in (a, b))
        for k in {**a, **b}:
            if k not in a or k not in b:
                out.append((f"{ruta}.{k}", a.get(k, "∅"), b.get(k, "∅")))
            elif not (k == "bytes" and len(a[k]) == len(b[k])):     # los bytes llevan las direcciones de los textos
                mira(a[k], b[k], f"{ruta}.{k}", amb, out)
    elif isinstance(a, list):
        if len(a) != len(b):
            out.append((f"{ruta}#", len(a), len(b)))
        for i, (x, y) in enumerate(zip(a, b)):
            mira(x, y, f"{ruta}[{i}]", amb, out)
    elif isinstance(a, str):
        for x, y in FRASES.items():
            a = a.replace(x, y)
        if a != b and codigo.traduce(a, amb) != b and codigo.traduce(f'"{a}"', amb) != f'"{b}"':
            out.append((ruta, a, b))
    elif a != b and not coincide.cerca(a, b):
        out.append((ruta, a, b))


for p in sorted((EN / "datos").rglob("*.json")):
    if solo and p.name[:2] not in solo or not p.name[:2].isdigit():
        continue
    total += 1
    a, b = (json.loads(f.read_text(encoding="utf-8")) for f in (RAIZ / p.relative_to(EN), p))
    out = []
    mira(a, b, "", codigo.ambito(p), out)
    # los textos de verdad (lo que se escribe, el código) se miran aparte: aquí solo se cuentan
    clave = lambda r: re.sub(r"\[\d+\]", "", r).split(".")[-1]  # noqa: E731
    duros = [o for o in out if clave(o[0]) not in TEXTO]
    if duros:
        distintos += 1
        tipos = {}
        for r, x, y in duros:
            tipos.setdefault(re.sub(r"\[\d+\]", "", r), []).append((r, x, y))
        print(f"{p.stem}")
        for k, v in tipos.items():
            pares = list(dict.fromkeys((str(x)[:60], str(y)[:60]) for _, x, y in v))
            print(f"    {k} ({len(v)}): " + " · ".join(f"{x} → {y}" for x, y in pares[: None if "--todo" in sys.argv else 4]))
print(f"{total} grabaciones, {distintos} con algo que cambia además de los textos")
