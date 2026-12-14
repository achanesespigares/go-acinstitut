"""Los ejemplos del laboratorio (lab/ejemplos.json): los programas de los capítulos, con su título.

De cada capítulo, los visualizadores en orden: su título (config.titulo), su archivo y su código
(de datos/trazas/). Fuera los que el Playground no puede ejecutar como el libro: pruebas sin main,
los que leen un archivo (el Quijote) o la red, y los que leen el teclado. También guarda las
traducciones de los errores (config.traduce) de todos los capítulos.

  python3 herramientas/lab_ejemplos.py          # escribe lab/ejemplos.json
  python3 herramientas/lab_ejemplos.py --lista  # solo la lista de archivos (para la conformidad)
"""
import glob
import json
import os
import re
import sys

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def fuera(codigo):
    return ("func main()" not in codigo or "quijote" in codigo or '"net"' in codigo
            or "os.Stdin" in codigo or "bufio.NewScanner(os.Stdin" in codigo)


def ejemplos():
    caps, traduce = [], {}
    for md in sorted(glob.glob(os.path.join(RAIZ, "capitulos", "*.md"))):
        texto = open(md, encoding="utf-8").read()
        m = re.search(r"^title:\s*(.+)$", texto, re.M)
        titulo = m.group(1).strip().strip('"') if m else os.path.basename(md)
        num = os.path.basename(md).split("-")[0]
        lista = []
        for bloque in re.findall(r"```\{anywidget\} \.\./widgets/traza-go\.mjs\n(.*?)\n```", texto, re.S):
            w = json.loads(bloque)
            arch = w["archivo"]
            traduce.update(w.get("config", {}).get("traduce", {}))
            t = json.load(open(os.path.join(RAIZ, arch), encoding="utf-8"))
            if fuera(t["codigo"]):
                continue
            lista.append({"id": os.path.basename(arch)[:-5], "titulo": w.get("config", {}).get("titulo", ""),
                          "compila": t["compilacion"]["ok"], "codigo": t["codigo"]})
        if lista:
            caps.append({"capitulo": num, "titulo": titulo, "ejemplos": lista})
    return {"capitulos": caps, "traduce": traduce}


if __name__ == "__main__":
    e = ejemplos()
    if "--lista" in sys.argv:
        for c in e["capitulos"]:
            for x in c["ejemplos"]:
                print(x["id"])
    else:
        with open(os.path.join(RAIZ, "lab", "ejemplos.json"), "w", encoding="utf-8") as f:
            json.dump(e, f, ensure_ascii=False, indent=1)
            f.write("\n")
        print(sum(len(c["ejemplos"]) for c in e["capitulos"]), "ejemplos")
