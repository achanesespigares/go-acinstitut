#!/usr/bin/env python3
"""comprobar.py · ejecuta las comprobaciones de cada capítulo.

Cada dato que afirma el texto y que no sale en un visualizador (las soluciones de los ejercicios, lo
que dice el compilador en un apartado, la salida de un programa que solo se cita) tiene su programa
en comprobaciones/NN-nombre-x.go. Este script lo pone en marcha con «go run», como trazar.py, y
escribe en NN-nombre-x.txt lo que sale por la terminal y el código con el que acaba.

Si junto al programa hay un NN-nombre-x.entrada, va a su entrada estándar. Si hay un
NN-nombre-x.ordenes, cada línea es una orden de la terminal que se ejecuta después en la carpeta del
programa, y su salida también se guarda.
Después, herramientas/coincide.py compara los .txt con los guardados en el repositorio.

Uso:  python3 herramientas/comprobar.py [comprobaciones/*.go]
"""
import pathlib
import re
import subprocess
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from trazar import RAIZ, RUTA, ORDEN, entorno, en_terminal, limpia, prepara   # noqa: E402


def recorta(t):
    """Un «fatal error» (como el de una pila desbordada) va seguido de un rastro de miles de líneas, con
    direcciones que cambian cada vez: se guarda solo hasta el mensaje."""
    m = re.search(r"^fatal error: .*\n", t, re.M)
    if not m:
        return t
    cola = "exit status 2\n" if t.rstrip().endswith("exit status 2") else ""
    return re.sub(r"^runtime: sp=.*\n", "", t[:m.end()], flags=re.M) + "[…el rastro de la pila, recortado…]\n" + cola


def comprueba(ruta):
    ruta = pathlib.Path(ruta)
    entrada = ruta.with_suffix(".entrada")
    prepara(ruta)
    salida, rc = en_terminal(ORDEN, entrada if entrada.exists() else None)
    texto = "$ " + " ".join(ORDEN) + "\n" + recorta(limpia(salida))
    if not texto.endswith("\n"):
        texto += "⏎\n"   # el programa no termina su última línea
    texto += f"(código {rc})\n"
    ordenes = ruta.with_suffix(".ordenes")
    if ordenes.exists():
        for orden in filter(None, (l.strip() for l in ordenes.read_text(encoding="utf-8").splitlines())):
            r = subprocess.run(["sh", "-c", orden], cwd=RUTA, capture_output=True, text=True, env=entorno())
            texto += "$ " + orden + "\n" + limpia(r.stdout + r.stderr)
    ruta.with_suffix(".txt").write_text(texto, encoding="utf-8")
    print("Comprobación:", ruta.stem)


if __name__ == "__main__":
    for a in sys.argv[1:] or sorted(str(p) for p in (RAIZ / "comprobaciones").glob("*.go")):
        comprueba(a)
