// Renders docs/diagrams/mmd/*.mmd to PNG with Mermaid in headless Chromium.
// Usage: node render.mjs <mermaid.min.js> <outDir> [name...]
import { chromium } from 'playwright'
import fs from 'fs'
import path from 'path'
import url from 'url'
const here = path.dirname(url.fileURLToPath(import.meta.url))
const [js, out, ...only] = process.argv.slice(2)
const all = fs.readdirSync(path.join(here, 'mmd')).filter(f => /\.(mmd|svg)$/.test(f))
const names = all.map(f => f.replace(/\.(mmd|svg)$/, '')).filter(n => !only.length || only.includes(n))
const b = await chromium.launch()
const pg = await (await b.newContext({ deviceScaleFactor: 2, viewport: { width: 1800, height: 1200 } })).newPage()
await pg.setContent('<html><body style="margin:0;background:#fff"><div id="d" style="display:inline-block;padding:24px;background:#fff"></div></body></html>')
await pg.addScriptTag({ path: js })
await pg.evaluate(() => mermaid.initialize({ startOnLoad: false, theme: 'base', securityLevel: 'loose', fontFamily: 'DejaVu Sans, Arial, sans-serif',
  flowchart: { useMaxWidth: false, htmlLabels: true, curve: 'basis', nodeSpacing: 40, rankSpacing: 60 }, class: { htmlLabels: true, useMaxWidth: false }, er: { useMaxWidth: false, fontSize: 14 }, state: { useMaxWidth: false }, sequence: { mirrorActors: false, useMaxWidth: false, wrap: true, width: 130, actorMargin: 25, messageMargin: 34, boxMargin: 8 },
  themeVariables: { primaryColor: '#ecfdf5', primaryBorderColor: '#059669', primaryTextColor: '#064e3b', lineColor: '#334155', secondaryColor: '#f1f5f9', tertiaryColor: '#ffffff', noteBkgColor: '#fef9c3', noteBorderColor: '#ca8a04', fontSize: '15px' } }))
for (const n of names) {
  const isSvg = fs.existsSync(path.join(here, 'mmd', n + '.svg'))
  const src = fs.readFileSync(path.join(here, 'mmd', n + (isSvg ? '.svg' : '.mmd')), 'utf8')
  try {
    const svg = isSvg ? src : await pg.evaluate(async ([id, s]) => (await mermaid.render('g' + id, s)).svg, [n.replace(/\W/g, ''), src])
    await pg.evaluate(h => {
      const d = document.getElementById('d'); d.innerHTML = h
      const el = d.querySelector('svg'); const vb = el.viewBox.baseVal
      if (vb && vb.width) { el.setAttribute('width', vb.width); el.setAttribute('height', vb.height); el.style.maxWidth = 'none' }
    }, svg)
    await pg.locator('#d').screenshot({ path: path.join(out, n + '.png') })
    console.log('ok', n)
  } catch (e) { console.log('FAIL', n, String(e).split('\n')[0]) }
}
await b.close()
