// Takes the guide's pictures from a running Aurora (see make-shots.sh), and records where each
// marked button is, so the website can draw arrows and numbers on them.
//
//   node website/guide/shoot.cjs <aurora address> <media folder> <live TV playlist address>
const { chromium } = require('playwright');
const fs = require('fs');
const path = require('path');

const [BASE, MEDIA, PLAYLIST] = process.argv.slice(2);
const HERE = __dirname, OUT = path.join(HERE, '..', 'public', 'guide', 'img');
const spec = JSON.parse(fs.readFileSync(path.join(HERE, 'shots.json'), 'utf8')).shots;
const ADMIN = { name: 'Alex', password: 'aurora-demo' };

async function call(ctx, method, p, body) {
  const r = await ctx.request.fetch(BASE + p, { method, data: body === undefined ? undefined : body, headers: { 'Content-Type': 'application/json' } });
  if (!r.ok()) throw new Error(`${method} ${p}: ${r.status()} ${await r.text()}`);
  const t = await r.text(); return t ? JSON.parse(t) : null;
}

async function shoot(page, s, items) {
  let url = s.path;
  if (url === 'item:first-movie') url = '#/item/' + items.movie;
  await page.goto('about:blank'); // a fresh load each time: only the part after # would change otherwise
  await page.goto(BASE + '/' + url); await page.waitForTimeout(s.wait || 1800);
  for (const d of s.do || []) {
    if (d.scroll) await page.evaluate(sel => document.querySelector(sel)?.scrollIntoView({ block: 'center' }), d.scroll);
    if (d.focus) await page.focus(d.focus);
    if (d.type) await page.keyboard.type(d.type, { delay: 40 });
    if (d.click) await page.click(d.click);
    for (const k of d.keys || []) { await page.keyboard.press(k); await page.waitForTimeout(700); }
    await page.waitForTimeout(400);
  }
  // The demo files live in a temporary folder; show the kind of folder people really use.
  await page.evaluate(media => {
    const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    for (let n = w.nextNode(); n; n = w.nextNode()) if (n.nodeValue.includes(media)) n.nodeValue = n.nodeValue.split(media).join('/srv/media');
  }, MEDIA);
  // A picture of part of the page: that part, scrolled into view, with the bar at the top hidden.
  let clip = null;
  if (s.clip) {
    clip = await page.evaluate(([sel, text, up, pad]) => {
      let el = [...document.querySelectorAll(sel)].find(e => !text || e.textContent.includes(text)); if (!el) return null;
      if (up) el = el.closest(up) || el;
      document.querySelector('#bar')?.style.setProperty('visibility', 'hidden');
      el.scrollIntoView({ block: 'center' });
      const r = el.getBoundingClientRect();
      const x = Math.max(0, r.left - pad), y = Math.max(0, r.top - pad);
      return { x, y, width: Math.min(innerWidth - x, r.width + 2 * pad), height: Math.min(innerHeight - y, r.height + 2 * pad) };
    }, [s.clip, s.clipText || '', s.clipUp || '', s.pad ?? 22]);
    if (!clip) throw new Error(`${s.id}: nothing matches ${s.clip}`);
    await page.waitForTimeout(500);
  }
  const marks = [];
  for (const m of s.marks) {
    const box = await page.evaluate(([sel, text, up]) => {
      let el = [...document.querySelectorAll(sel)].find(e => !text || e.textContent.includes(text)); if (!el) return null;
      if (up) el = el.closest(up) || el;
      const r = el.getBoundingClientRect(); return [r.left, r.top, r.width, r.height];
    }, [m.sel, m.text || '', m.up || '']);
    if (!box) throw new Error(`${s.id}: nothing matches ${m.sel}`);
    if (box[2] < 1 || box[3] < 1) throw new Error(`${s.id}: ${m.sel} is there but cannot be seen`);
    const o = clip ? [clip.x, clip.y] : [0, 0];
    marks.push({ box: [Math.round(box[0] - o[0]), Math.round(box[1] - o[1]), Math.round(box[2]), Math.round(box[3])], n: m.n, label: m.label, side: m.side, at: m.at });
  }
  const vp = page.viewportSize();
  const file = path.join(OUT, s.id + '.jpg');
  await page.screenshot({ path: file, type: 'jpeg', quality: 82, clip: clip || undefined });
  await page.evaluate(() => document.querySelector('#bar')?.style.removeProperty('visibility'));
  return { w: Math.round(clip ? clip.width : vp.width), h: Math.round(clip ? clip.height : vp.height), marks };
}

(async () => {
  fs.mkdirSync(OUT, { recursive: true });
  const b = await chromium.launch();
  const ctx = await b.newContext({ viewport: { width: 1280, height: 760 }, deviceScaleFactor: 2 });
  const page = await ctx.newPage();
  const errs = []; page.on('pageerror', e => errs.push(e.message));
  const out = {};
  // The very first screen, before anyone has set the server up.
  const first = spec.find(s => s.before === 'setup');
  if (first) out[first.id] = await shoot(page, first, {});
  // A household: an administrator, Sam, movies and TV shows, live TV, and a film half-watched.
  await call(ctx, 'POST', '/api/setup', ADMIN);
  await call(ctx, 'POST', '/api/users', { name: 'Sam', password: 'aurora-demo' });
  await call(ctx, 'POST', '/api/libraries', { name: 'Movies', kind: 'movie', path: path.join(MEDIA, 'Movies') });
  await call(ctx, 'POST', '/api/libraries', { name: 'TV Shows', kind: 'show', path: path.join(MEDIA, 'TV Shows') });
  if (PLAYLIST) await call(ctx, 'POST', '/api/live/sources', { kind: 'm3u', name: 'My TV provider', url: PLAYLIST });
  // Two wrong passwords, so the Overview has something under "needs you" to point at.
  for (let i = 0; i < 2; i++) await fetch(BASE + '/api/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: 'Sam', password: 'not-the-password' }) });
  let movies = [];
  for (let i = 0; i < 40 && movies.length < 6; i++) { await page.waitForTimeout(1000); movies = await call(ctx, 'GET', '/api/media?kind=movie&limit=50'); }
  if (!movies.length) throw new Error('the demo movies were not found');
  const movie = movies.find(m => /Northern/.test(m.title)) || movies[0];
  await call(ctx, 'POST', `/api/media/${movie.id}/progress`, { position: 50, duration: 120, stopped: true });
  for (const s of spec) {
    if (s.before === 'setup') continue;
    out[s.id] = await shoot(page, s, { movie: movie.id });
    process.stdout.write(s.id + ' ');
  }
  fs.writeFileSync(path.join(OUT, 'shots.json'), JSON.stringify(out, null, 1) + '\n');
  console.log('\n' + Object.keys(out).length + ' pictures in ' + OUT);
  if (errs.length) { console.error('page errors:\n' + errs.join('\n')); process.exitCode = 1; }
  await b.close();
})().catch(e => { console.error(e.message); process.exit(1); });
