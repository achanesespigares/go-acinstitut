// laboratorio.cjs · ejecuta en Chromium los ejemplos del laboratorio, hasta el último paso, y unos cuantos programas que se escriben
// en él, con sus botones: Run, Format y Back to the example. Go entero corre en el navegador: no hace falta red. Con la web servida:
//     node en/comprobaciones/laboratorio.cjs [http://localhost:8123/en] [--todos]
// Sin --todos, un ejemplo de cada capítulo; con --todos, todos (varios minutos).
const { chromium } = require('playwright');
const TODOS = process.argv.includes('--todos');
const BASE = process.argv.slice(2).find(a => a.startsWith('http')) || 'http://localhost:8123/en';
const ES = /[¿¡]|[áéíóú]|\b(línea|paso|pasos|montón|pila|aviso|función|ejecuta|del|los|las|una|que|con|para|sin|compila|programa|código|pánico|limpiezas|espera)\b/i;
const DEJADO = /jamón|\bó\b|\d ó|En un lugar|señor|Él|él|sí|SÍ|ñ|café|puré|flambé|"(que|de|y|la)"|que: |que:\d/i;
const M = 'package main\n\nimport "fmt"\n\nfunc main() {\n';
const PROPIOS = {
  'changed': M + '\trows := 3 + 2\n\tfmt.Println(rows)\n}\n',
  'unused variable': M + '\trows := 3\n\tfmt.Println("hi")\n}\n',
  'unused import': 'package main\n\nimport "fmt"\n\nfunc main() {\n}\n',
  'syntax': M + '\tfmt.Println("hi"\n}\n',
  'undefined': M + '\tfmt.Println(dish)\n}\n',
  'package not in the lab': 'package main\n\nimport "net/http"\n\nfunc main() {\n\thttp.Get("x")\n}\n',
  'panic': M + '\tv := []int{1, 2}\n\ti := len(v)\n\tfmt.Println("before")\n\tfmt.Println(v[i])\n}\n',
  'exit code': 'package main\n\nimport "os"\n\nfunc main() {\n\tos.Exit(3)\n}\n',
  'deadlock': M + '\tc := make(chan int)\n\tc <- 1\n\tfmt.Println("never")\n}\n',
  'goroutines': 'package main\n\nimport (\n\t"fmt"\n\t"sync"\n\t"time"\n)\n\nfunc cook(n int) {\n\ttime.Sleep(time.Duration(n) * time.Second)\n\tfmt.Println("ready", n)\n}\n\nfunc main() {\n\tvar wg sync.WaitGroup\n\tfor i := range 3 {\n\t\twg.Go(func() { cook(i) })\n\t}\n\twg.Wait()\n}\n',
  'more than 3000 steps': M + '\tn := 0\n\tfor i := range 5000 {\n\t\tn += i\n\t}\n\tfmt.Println(n)\n}\n',
  'endless': M + '\tn := 0\n\tfor {\n\t\tn++\n\t\tif n < 0 {\n\t\t\tfmt.Println(n)\n\t\t}\n\t}\n}\n',
};
(async () => {
  const b = await chromium.launch();
  let mal = 0;
  for (const w of [1280, 390]) {
    const p = await (await b.newContext({ viewport: { width: w, height: 1000 } })).newPage();
    p.on('console', m => { if (m.type() === 'error' && !/jsdelivr|net::ERR_/.test(m.text())) { mal++; console.log('  consola:', m.text().slice(0, 200)); } });
    p.on('pageerror', e => { mal++; console.log('  error:', e.message.slice(0, 200)); });
    await p.goto(BASE + '/chapters/lab');
    await p.locator('.lab select option').nth(5).waitFor({ state: 'attached' });
    const lab = p.locator('.lab');
    const libre = () => p.waitForFunction(() => { const q = r => { for (const e of r.querySelectorAll('*')) { if (e.matches('.lab .ejecuta')) return e; if (e.shadowRoot) { const x = q(e.shadowRoot); if (x) return x; } } return null; }; return !q(document).disabled; }, null, { timeout: 120000 });
    const estados = new Set();
    const corre = async boton => {
      await p.locator('.lab ' + boton).click();
      for (let i = 0; i < 6; i++) { estados.add((await p.locator('.lab-estado').innerText()).replace(/[\d.]+ of [\d.]+/, 'N of M')); await p.waitForTimeout(40); }
      await libre();
      return lab.evaluate(el => {
        const t = new Set(), narr = [], res = el.querySelector('.lab-sale');
        const coge = () => { res.innerText.split('\n').forEach(l => l.trim() && t.add(l.trim())); const n = res.querySelector('.tc-narr'); if (n) narr.push(n.innerText); };
        coge();
        const s = res.querySelector('.paso'); let k = 0;
        if (s) while (!s.disabled && k++ < 3100) { s.click(); if (k < 400 || s.disabled) coge(); }
        return { k, fin: !s || s.disabled, visor: !!s, t: [...t], narr, aviso: el.querySelector('.lab-estado').innerText, ancho: el.scrollWidth > el.clientWidth + 1 };
      });
    };
    const espanol = r => [...r.t, r.aviso].filter(x => ES.test(x) && !DEJADO.test(x));
    const ops = await p.locator('.lab select').evaluate(s => [...s.querySelectorAll('optgroup')].map(g => [...g.querySelectorAll('option')].map(x => [x.value, g.label + ' · ' + x.textContent])));
    const lista = TODOS && w === 1280 ? ops.flat() : ops.map((g, i) => g[i % g.length]);
    let bien = 0, pasos = 0;
    for (const [v, nombre] of lista) {
      await p.locator('.lab select').selectOption(v);
      const r = await corre('.ejecuta'), es = espanol(r);
      const cuadra = /doesn't compile/.test(nombre) === /There is no program/.test(r.narr.at(-1) || '');      // lo que pasa, con lo que dice la lista
      if (r.fin && r.visor && !r.ancho && !es.length && cuadra) { bien++; pasos += r.k; } else { mal++; console.log(w, '✗', nombre, r.fin ? '' : 'no llega al final', r.ancho ? 'se sale' : '', cuadra ? '' : 'no cuadra: ' + (r.narr.at(-1) || r.aviso).slice(0, 160), es.slice(0, 3)); }
    }
    console.log(w, bien, 'de', lista.length, 'ejemplos hasta el final,', pasos, 'pasos');
    for (const [n, cod] of Object.entries(PROPIOS).slice(0, w === 1280 ? 99 : 5)) {
      await p.locator('.lab textarea').fill(cod);
      const r = await corre('.ejecuta'), es = espanol(r);
      if (es.length || !r.fin || r.ancho || (!r.visor && !r.aviso)) mal++;
      if (w === 1280) console.log(`\n[${n}] ` + (r.narr.length ? r.narr.slice(0, 14).join('\n   ') : '') + (r.aviso ? '\n   aviso: ' + r.aviso : '') + '\n   · ' + r.t.slice(-4).join(' ⏎ ') + (es.length ? '\n   ES? ' + es : ''));
    }
    for (const [n, cod] of [['format', 'package main\nimport "fmt"\nfunc main(){fmt.Println( "hi" )}'], ['format, broken', 'package main\nfunc main( {\n']]) {
      await p.locator('.lab textarea').fill(cod);
      await p.locator('.lab .formatea').click(); await libre();
      if (w === 1280) console.log(`\n[${n}] ` + await p.locator('.lab-estado').innerText() + '\n' + await p.locator('.lab textarea').inputValue());
    }
    await p.locator('.lab .vuelve').click();
    if (w === 1280) console.log('\nestados:', [...estados].join(' · '), '\nnota:', await p.locator('.lab-conf').innerText());
    const d = await p.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    if (d > 0) mal++;
    console.log(w, 'desborde', d);
  }
  await b.close();
  console.log(mal ? '✗ ' + mal + ' problemas' : '✓ sin problemas');
  process.exitCode = mal ? 1 : 0;
})();
