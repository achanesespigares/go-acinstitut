"""La conformidad del laboratorio: ¿da lo mismo que el libro?

Cada ejemplo del laboratorio (lab/ejemplos.json) se pasa por el instrumentador y por el Go
Playground de casa (lab_simula.py, que hace lo mismo que el de verdad: compilar con
-tags=faketime, ejecutar y devolver la salida en eventos). Los que no compilan se mandan tal cual,
como hace el laboratorio. Después, herramientas/lab_compara.mjs lo convierte en trazas con
lab/traza.mjs y las compara con las de Delve (datos/trazas/): la salida, cómo acaba, el reloj, los
errores del compilador y los pasos. Escribe lab/conformidad.json y falla si la salida, el final, el
reloj o los errores no coinciden en alguno.

  python3 herramientas/lab_conformidad.py
"""
import json
import os
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lab_simula  # noqa: E402
from lab_ejemplos import ejemplos  # noqa: E402

RAIZ = lab_simula.RAIZ
d = tempfile.mkdtemp()
binario = os.path.join(d, "instrumenta")
subprocess.run([lab_simula.GO, "build", "-o", binario, "."], cwd=os.path.join(RAIZ, "lab", "instrumenta"), check=True)


def uno(x):
    src = x["codigo"]
    if x["compila"]:
        r = subprocess.run([binario], input=src.encode(), capture_output=True, check=True)
        res = lab_simula.ejecuta(r.stdout.decode())
    else:
        res = lab_simula.ejecuta(src)
    with open(os.path.join(d, x["id"] + ".json"), "w", encoding="utf-8") as f:
        json.dump({"codigo": src, "r": res}, f, ensure_ascii=False)


todos = [x for c in ejemplos()["capitulos"] for x in c["ejemplos"]]
with ThreadPoolExecutor(2) as ex:
    list(ex.map(uno, todos))
sys.exit(subprocess.run(["node", os.path.join(RAIZ, "herramientas", "lab_compara.mjs"), d]).returncode)
