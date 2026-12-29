"""rebloques.py · vuelve a poner en los capítulos ingleses los bloques de Go que da en/nombres.txt.

    python3 en/comprobaciones/rebloques.py        (después de cambiar un nombre en la tabla; bloques.py los comprueba)
"""
import sys
from pathlib import Path

EN = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(EN))
import codigo  # noqa: E402

for p in sorted((EN / "chapters").glob("[0-9]*.md")):
    es = next((EN.parent / "capitulos").glob(p.name[:2] + "-*.md")).read_text(encoding="utf-8")
    t = p.read_text(encoding="utf-8")
    a, b = codigo.bloques(es, p.name[:2]), codigo.bloques(t, p.name[:2])
    if len(a) != len(b):
        raise SystemExit(f"{p.name}: {len(a)} bloques en español y {len(b)} en inglés")
    out, fin, n = [], 0, 0
    for (x, amb), (y, _) in zip(a, b):
        if x.group(3).strip().startswith("go"):
            nuevo = codigo.traduce(x.group(4), amb)
            if nuevo != y.group(4):
                out += [t[fin:y.start(4)], nuevo]
                fin, n = y.end(4), n + 1
    if n:
        p.write_text("".join(out) + t[fin:], encoding="utf-8")
        print(f"{p.name}: {n} bloques")
