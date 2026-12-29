"""salidas.py · lo que dicen las comprobaciones en los dos idiomas: ¿lo mismo, con otras palabras?

    python3 en/comprobaciones/salidas.py [NN…]

Compara cada comprobaciones/NN-nombre-x.txt con el suyo de en/checks/: tienen que tener las mismas líneas y, en cada una, los mismos
números. No cuentan las líneas de medidas («~ …») ni las columnas de los errores. Lo que sale es lo que hay que mirar: casi siempre,
un texto que mide otra cosa en inglés. Un error de la terminal que no esté en español (una orden mal traducida) sale con «¡ojo!».
"""
import re
import sys
from pathlib import Path

EN = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(EN))
from construye import en_ingles  # noqa: E402

ROTO = re.compile(r"Syntax error|Traceback|No such file|cannot stat|not found|no required module|undefined:", re.M)
total = mirar = 0
for p in sorted((EN.parent / "comprobaciones").glob("*.txt")):
    if sys.argv[1:] and p.name[:2] not in sys.argv[1:]:
        continue
    total += 1
    a, b = ([l for l in f.read_text(encoding="utf-8").splitlines() if not l.startswith("~")] for f in (p, EN / "checks" / en_ingles(p.name)))
    out = []
    ra, rb = (len(ROTO.findall("\n".join(l for l in x if not l.startswith("$ ")))) for x in (a, b))
    if ra != rb:
        out.append(f"¡ojo! {ra} errores en español y {rb} en inglés")
    if len(a) != len(b):
        out.append(f"{len(a)} líneas en español y {len(b)} en inglés")
    else:
        for x, y in zip(a, b):
            if x[:2] == "$ " or re.search(r"\.go:\d+:\d+", x):
                continue
            if re.findall(r"\d+(?:\.\d+)?", x) != re.findall(r"\d+(?:\.\d+)?", y):
                out.append(f"{x.strip()}  →  {y.strip()}")
    if out:
        mirar += 1
        print(p.stem + "\n    " + "\n    ".join(o[:230] for o in out[:12]))
print(f"{total} comprobaciones, {mirar} con algo que mirar")
