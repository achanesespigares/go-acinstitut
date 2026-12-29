// web.cjs · recorre la web inglesa entera a dos anchos: abre cada página, lleva cada visualizador hasta el final, pulsa las
// dos rutas y busca errores, desbordes y español en pantalla. Con la web servida en /en (python3 -m http.server 8123, desde
// una carpeta en la que en/ sea _build/html):
//     node en/comprobaciones/web.cjs [http://localhost:8123/en] [--guarda TEXTOS.txt]
// Con --guarda, deja en un archivo lo que se lee en los visualizadores que no son trazas (esos los lee narra.cjs), para leerlo entero.
// El laboratorio se prueba aparte, en laboratorio.cjs.
const { chromium } = require('playwright');
const fs = require('fs');
const S = __dirname, BASE = process.argv.slice(2).find(a => a.startsWith('http')) || 'http://localhost:8123/en';
const GUARDA = process.argv.includes('--guarda') ? process.argv[process.argv.indexOf('--guarda') + 1] : null;
const ES = /\b(el|la|los|las|una|unos|que|para|con|por|está|este|esta|más|como|cuando|línea|fila|paso|pasos|vuelta|siguiente|todavía|nuevo|cambia|valor|también|del|se|su|sus|función|programa|página|montón|pila|aviso|sin)\b/gi;
let leido = '';
(async () => {
  const b = await chromium.launch();
  let mal = 0;
  for (const ancho of [1280, 390]) {
    const ctx = await b.newContext({ viewport: { width: ancho, height: 900 }, deviceScaleFactor: 1 });
    const p = await ctx.newPage();
    const errores = [];
    p.on('pageerror', e => errores.push('pageerror: ' + e.message.slice(0, 160)));
    p.on('console', m => { if (m.type() === 'error') errores.push('console: ' + m.text().slice(0, 160)); });
    p.on('response', r => { if (r.status() >= 400 && r.url().includes('localhost')) errores.push(r.status() + ' ' + r.url()); });
    const paginas = ['', ...fs.readdirSync(S + '/../chapters').filter(f => f.endsWith('.md')).sort().map(f => 'chapters/' + f.replace(/^\d+-|\.md$/g, ''))];
    let visores = 0;
    for (const u of paginas) {
      errores.length = 0;
      await p.goto(BASE + '/' + u, { waitUntil: 'load' });
      await p.waitForTimeout(1200);
      const r = await p.evaluate(async () => {
        const cajas = []; const rec = r => r.querySelectorAll('*').forEach(e => { if (e.shadowRoot) { cajas.push(e.shadowRoot); rec(e.shadowRoot); } }); rec(document);
        const out = { n: 0, pasos: 0, pestanas: 0, falla: [], t: new Set(), vacios: 0, otros: [] };
        for (const c of cajas) {
          const cuerpo = () => [...c.children].find(x => x.tagName !== 'STYLE' && x.innerText !== undefined) || c;
          const coge = () => [...c.querySelectorAll('*')].forEach(e => { if (e.tagName !== 'STYLE' && (!e.children.length || e.childNodes.length > e.children.length)) (e.innerText || '').split('\n').forEach(l => l.trim() && out.t.add(l.trim())); });
          const texto = c.textContent.trim();
          if (texto.length < 40) { out.vacios++; continue; }
          out.n++;
          const traza = !!c.querySelector('.tc-narr'), dibujos = [];
          const foto = () => { coge(); if (!traza) dibujos.push(cuerpo().innerText.replace(/\s*\n\s*/g, ' | ')); };
          const pulsa = async (selector, luego) => {      // al pulsar, algunos se vuelven a dibujar: se busca cada vez el botón
            for (let i = 0; i < c.querySelectorAll(selector).length; i++) { c.querySelectorAll(selector)[i].click(); out.pestanas++; await new Promise(r => setTimeout(r, 5)); await luego(); }
          };
          const anda = async () => {
            foto();
            const sig = c.querySelector('.paso');
            let k = 0;
            if (sig) { while (!sig.disabled && k < 2100) { sig.click(); k++; foto(); } if (!sig.disabled) out.falla.push('un visor no llega al final'); }
            out.pasos += k;
            if ([...c.children].some(x => x.scrollWidth > x.clientWidth + 1 && getComputedStyle(x).overflowX === 'visible')) out.falla.push('un visor se sale de su caja: ' + texto.slice(0, 40));
          };
          await anda();
          await pulsa('.rt-sw button', async () => foto());      // las dos rutas
          if (!traza) out.otros.push([...new Set(dibujos)].join('\n   '));
        }
        return { ...out, t: [...out.t], desborde: document.documentElement.scrollWidth - document.documentElement.clientWidth, cuerpo: document.body.innerText };
      });
      visores += r.n;
      if (ancho === 1280 && r.otros.length) leido += `\n════ ${u}\n` + r.otros.join('\n·\n') + '\n';
      const textos = new Set([...r.t, ...r.cuerpo.split('\n')]);
      const esp = [...textos].filter(x => (x.match(ES) || []).length >= 2 || /[¿¡]/.test(x)).slice(0, 8);
      const errs = [...new Set(errores)].filter(e => !/cdn\.jsdelivr|net::ERR_/.test(e));   // la hoja de KaTeX del tema, si aquí no hay red
      if (r.desborde > 0 || r.falla.length || errs.length) mal++;
      console.log(ancho, u || '(portada)', '· visores', r.n, 'pasos', r.pasos, 'pestañas', r.pestanas, r.vacios ? '· vacíos ' + r.vacios : '', r.desborde > 0 ? '· DESBORDA ' + r.desborde : '',
        r.falla.length ? '· ' + [...new Set(r.falla)].join('; ') : '', errs.slice(0, 3).join(' | '), esp.length ? '\n    ES? ' + esp.map(x => x.slice(0, 150)).join('\n    ES? ') : '');
    }
    console.log(ancho, 'visores en total:', visores);
    await ctx.close();
  }
  await b.close();
  if (GUARDA) fs.writeFileSync(GUARDA, leido);
  console.log(mal ? '✗ ' + mal + ' páginas con problemas' : '✓ sin problemas');
  process.exitCode = mal ? 1 : 0;
})();
