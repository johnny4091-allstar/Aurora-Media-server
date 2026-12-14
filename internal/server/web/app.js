'use strict';
/* ---------- helpers ---------- */
const $ = (s, e = document) => e.querySelector(s), $$ = (s, e = document) => [...e.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const enc = encodeURIComponent;
const IC = {
  play: 'M8 5v14l11-7z', pause: 'M6 19h4V5H6v14zm8-14v14h4V5h-4z', back: 'M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.41-1.41L7.83 13H20v-2z',
  vol: 'M3 9v6h4l5 5V4L7 9H3zm13.5 3A4.5 4.5 0 0 0 14 7.97v8.05c1.48-.73 2.5-2.25 2.5-4.02z', mute: 'M16.5 12A4.5 4.5 0 0 0 14 7.97v2.21l2.45 2.45c.03-.2.05-.41.05-.63zM4.27 3L3 4.27 7.73 9H3v6h4l5 5v-6.73l4.25 4.25c-.67.52-1.42.93-2.25 1.18v2.06a8.99 8.99 0 0 0 3.69-1.81L19.73 21 21 19.73l-9-9L4.27 3zM12 4L9.91 6.09 12 8.18V4z',
  fs: 'M7 14H5v5h5v-2H7v-3zm-2-4h2V7h3V5H5v5zm12 7h-3v2h5v-5h-2v3zM14 5v2h3v3h2V5h-5z', cc: 'M19 4H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2zm-8 7H9.5v-.5h-2v3h2V13H11v1c0 .55-.45 1-1 1H7a1 1 0 0 1-1-1v-4c0-.55.45-1 1-1h3c.55 0 1 .45 1 1v1zm7 0h-1.5v-.5h-2v3h2V13H18v1c0 .55-.45 1-1 1h-3a1 1 0 0 1-1-1v-4c0-.55.45-1 1-1h3c.55 0 1 .45 1 1v1z',
  next: 'M6 18l8.5-6L6 6v12zM16 6v12h2V6h-2z', prev: 'M6 6h2v12H6zm3.5 6l8.5 6V6z', close: 'M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z',
  check: 'M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z', left: 'M15.41 7.41L14 6l-6 6 6 6 1.41-1.41L10.83 12z', right: 'M10 6L8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z',
  lock: 'M18 8h-1V6a5 5 0 0 0-10 0v2H6a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V10a2 2 0 0 0-2-2zM9 6a3 3 0 0 1 6 0v2H9V6z', shuffle: 'M10.59 9.17L5.41 4 4 5.41l5.17 5.17 1.42-1.41zM14.5 4l2.04 2.04L4 18.59 5.41 20 17.96 7.46 20 9.5V4h-5.5zm.33 9.41l-1.41 1.41 3.13 3.13L14.5 20H20v-5.5l-2.04 2.04-3.13-3.13z'
};
const ic = (n, sz = 22) => `<svg viewBox="0 0 24 24" width="${sz}" height="${sz}" fill="currentColor" aria-hidden="true"><path d="${IC[n]}"/></svg>`;
const clock = s => { s = Math.max(0, Math.round(s || 0)); const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60), x = s % 60; return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(x).padStart(2, '0'); };
const dur = s => { s = Math.round(s || 0); if (!s) return ''; if (s < 60) return s + 's'; const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60); return h ? `${h}h ${m}m` : `${m}m`; };
const store = { get: (k, d) => { try { return JSON.parse(localStorage.getItem('aurora.' + k)) ?? d; } catch { return d; } }, set: (k, v) => localStorage.setItem('aurora.' + k, JSON.stringify(v)) };
const hue = s => { let h = 0; for (const c of String(s)) h = (h * 31 + c.charCodeAt(0)) % 360; return h; };
const gradient = s => `linear-gradient(135deg,hsl(${hue(s)} 55% 38%),hsl(${(hue(s) + 50) % 360} 60% 22%))`;

let me = null, libs = [], status = {}, navId = 0;

async function api(path, method = 'GET', body) {
  const r = await fetch('/api' + path, { method, headers: body ? { 'Content-Type': 'application/json' } : {}, body: body ? JSON.stringify(body) : undefined });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) { if (r.status === 401 && me) { me = null; boot(); } const e = new Error(j.error || r.statusText); e.status = r.status; throw e; }
  return j;
}
function toast(msg, o = {}) {
  const t = document.createElement('div'); t.className = 'toast ' + (o.type || '');
  t.innerHTML = `<span>${esc(msg)}</span>${o.action ? `<button>${esc(o.action.label)}</button>` : ''}`;
  if (o.action) t.querySelector('button').onclick = () => { o.action.fn(); t.remove(); };
  $('#toasts').appendChild(t); setTimeout(() => t.remove(), o.ms || 4500);
}
function popup(anchor, items, host = anchor.parentElement) {
  $$('.popup').forEach(p => p.remove());
  const p = document.createElement('div'); p.className = 'popup';
  items.forEach(it => {
    if (it === '-') return p.appendChild(document.createElement('hr'));
    const d = document.createElement('div'); d.textContent = it.label; if (it.on) d.className = 'on';
    d.onclick = e => { e.stopPropagation(); p.remove(); it.fn(); }; p.appendChild(d);
  });
  host.appendChild(p);
  setTimeout(() => document.addEventListener('click', () => p.remove(), { once: true }), 0);
}

/* ---------- boot / auth ---------- */
async function boot() {
  status = await (await fetch('/api/status')).json();
  try { me = await api('/me'); } catch { me = null; }
  $('#bar').hidden = !me;
  if (!me) return renderLogin();
  libs = await api('/libraries');
  $('#usermenu').textContent = me.name;
  $('#nav').innerHTML = `<a href="#/" data-r="/">Home</a>` + libs.map(l => `<a href="#/lib/${l.id}" data-r="/lib/${l.id}">${esc(l.name)}</a>`).join('');
  initCast();
  route();
}
function renderLogin() {
  document.title = 'Aurora';
  const setup = status.needsSetup;
  $('#app').innerHTML = `<div class="panel center"><span class="logo"></span><h2 style="text-align:center">${setup ? 'Welcome to Aurora' : 'Sign in'}</h2>
    ${setup ? '<p class="mut" style="text-align:center">Create the administrator account to get started.</p>' : ''}
    <div class="frow"><input id="u" type="text" placeholder="Username" autocomplete="username" style="flex:1" autofocus></div>
    <div class="frow"><input id="p" type="password" placeholder="Password${setup ? ' (min 6 characters)' : ''}" autocomplete="${setup ? 'new' : 'current'}-password" style="flex:1"></div>
    <div class="frow"><button id="go" style="flex:1">${setup ? 'Create account' : 'Sign in'}</button></div><div id="e" class="err"></div>
    <p class="mut" style="text-align:center;font-size:13px">Aurora Media Server v${esc(status.version)}</p></div>`;
  const go = async () => { try { await api(setup ? '/setup' : '/login', 'POST', { name: $('#u').value, password: $('#p').value }); boot(); } catch (e) { $('#e').textContent = e.message; } };
  $('#go').onclick = go; $('#p').onkeydown = e => e.key === 'Enter' && go(); $('#u').onkeydown = e => e.key === 'Enter' && $('#p').focus();
}
$('#usermenu').onclick = e => { e.stopPropagation(); popup($('#usermenu'), [
  ...(me.admin ? [{ label: 'Admin dashboard', fn: () => location.hash = '/admin' }] : []),
  { label: 'Change password', fn: changePw }, '-',
  { label: 'Sign out', fn: async () => { await api('/logout', 'POST'); stopAll(); me = null; boot(); } }], $('#usermenu').parentElement); $('.popup').style.cssText = 'right:24px;top:52px;position:fixed'; };
async function changePw() {
  const o = prompt('Current password:'); if (o == null) return; const n = prompt('New password (min 6 characters):'); if (n == null) return;
  try { await api('/me/password', 'POST', { old: o, new: n }); toast('Password changed'); } catch (e) { toast(e.message, { type: 'error' }); }
}

/* ---------- cards ---------- */
const thumbOf = m => m.kind === 'music' ? '' : `/api/media/${m.id}/thumb`;
const imgTag = src => src ? `<img loading="lazy" src="${esc(src)}" alt="" onload="this.classList.add('in')" onerror="this.remove()">` : '';
function cardItem(m, o = {}) {
  const wide = o.ratio === 'w';
  const src = wide ? thumbOf(m) || m.poster : (m.poster || thumbOf(m));
  const pct = m.duration && m.position ? Math.min(100, m.position / m.duration * 100) : 0;
  const title = m.kind === 'show' ? m.show : m.title;
  const sub = m.kind === 'show' ? `S${m.season} · E${m.episode}` : m.kind === 'music' ? esc(m.artist) : (m.year || dur(m.duration));
  return `<a class="card ${wide ? 'w' : ''}" ${o.play ? `data-play="${m.id}"` : `href="#/item/${m.id}"`}>
    <div class="thumb"><span class="ph">${m.kind === 'music' ? '♪' : '▶'}</span>${imgTag(src)}${m.watched ? `<span class="badge">${ic('check', 14)}</span>` : ''}
    <button class="pbtn" data-play="${m.id}" aria-label="Play">${ic('play', 28)}</button>${pct ? `<div class="bar"><i style="width:${pct}%"></i></div>` : ''}</div>
    <div class="t" title="${esc(title)}">${esc(title)}</div><div class="s">${sub}</div></a>`;
}
const cardShow = s => `<a class="card" href="#/show/${enc(s.name)}"><div class="thumb"><span class="ph">📺</span>${imgTag(s.poster || (s.thumbId ? `/api/media/${s.thumbId}/thumb` : ''))}</div><div class="t" title="${esc(s.name)}">${esc(s.name)}</div><div class="s">${s.episodes} episode${s.episodes === 1 ? '' : 's'}</div></a>`;
function cardAlbum(a) { return `<a class="card album" href="#/album/${enc(a.artist)}/${enc(a.album)}"><div class="thumb" style="background:${gradient(a.album + a.artist)}">${esc((a.album || '?')[0].toUpperCase())}</div><div class="t">${esc(a.album || 'Unknown album')}</div><div class="s">${esc(a.artist || 'Unknown artist')} · ${a.tracks.length} tracks</div></a>`; }
const ratioOf = items => items.some(i => i.poster) ? 'p' : 'w';
function row(title, html) { return `<div class="rowhead"><h2>${esc(title)}</h2><button class="ib" data-scroll="-1" aria-label="Scroll left">${ic('left')}</button><button class="ib" data-scroll="1" aria-label="Scroll right">${ic('right')}</button></div><div class="rowscroll">${html}</div>`; }
const skeleton = () => `<div class="sk" style="height:34px;width:240px;margin:20px 0"></div><div class="grid p">${Array(12).fill('<div class="sk" style="aspect-ratio:2/3"></div>').join('')}</div>`;
const empty = (icon, msg, extra = '') => `<div class="empty"><div class="big">${icon}</div><div>${msg}</div>${extra}</div>`;

/* ---------- router ---------- */
async function route() {
  const id = ++navId, h = decodeURIComponent(location.hash.slice(1)) || '/', app = $('#app');
  $$('#nav a').forEach(a => a.classList.toggle('on', a.dataset.r === h || (a.dataset.r !== '/' && h.startsWith(a.dataset.r + '/'))));
  app.innerHTML = skeleton(); window.scrollTo(0, 0);
  try {
    let m, html;
    if (h === '/') html = await pageHome();
    else if ((m = h.match(/^\/lib\/(\d+)$/))) html = await pageLib(+m[1], id);
    else if ((m = h.match(/^\/item\/(\d+)$/))) html = await pageItem(+m[1]);
    else if ((m = h.match(/^\/show\/(.+)$/))) html = await pageShow(m[1]);
    else if ((m = h.match(/^\/album\/(.*?)\/(.*)$/))) html = await pageAlbum(m[1], m[2]);
    else if ((m = h.match(/^\/search\/(.+)$/))) html = await pageSearch(m[1]);
    else if ((m = h.match(/^\/admin(?:\/(\w+))?$/))) { if (!me.admin) return location.hash = '/'; html = await pageAdmin(m[1] || 'libraries', id); }
    else html = empty('🧭', 'Page not found');
    if (id !== navId) return; // a newer navigation superseded this one
    if (html != null) app.innerHTML = html;
    afterRender();
  } catch (e) { if (id === navId) app.innerHTML = empty('⚠️', esc(e.message), '<p><button onclick="route()">Retry</button></p>'); }
}
let afterRender = () => { };
window.addEventListener('hashchange', () => me && route());

/* ---------- pages ---------- */
async function pageHome() {
  document.title = 'Home · Aurora'; afterRender = () => { };
  const [cont, next, movies, eps, shows] = await Promise.all([api('/continue'), api('/nextup'), api('/media?kind=movie&sort=recent&limit=20'), api('/media?kind=show&sort=recent&limit=20'), api('/shows')]);
  let out = '';
  if (cont.length) out += row('Continue watching', cont.map(m => cardItem(m, { ratio: 'w', play: true })).join(''));
  if (next.length) out += row('Next up', next.map(m => cardItem(m, { ratio: 'w' })).join(''));
  if (movies.length) out += row('Recently added movies', movies.map(m => cardItem(m, { ratio: ratioOf(movies) })).join(''));
  if (eps.length) out += row('Recently added episodes', eps.map(m => cardItem(m, { ratio: 'w' })).join(''));
  if (shows.length) out += row('TV shows', shows.map(cardShow).join(''));
  const music = libs.filter(l => l.kind === 'music');
  if (music.length) out += `<p class="mut" style="margin-top:28px">Music: ${music.map(l => `<a href="#/lib/${l.id}"><u>${esc(l.name)}</u></a>`).join(', ')}</p>`;
  return out || empty('🎬', 'Nothing here yet.', me.admin ? '<p><a href="#/admin"><button>Add your first library</button></a></p>' : '<p>Ask your admin to add a library.</p>');
}

async function pageLib(lid, nid) {
  const lib = libs.find(l => l.id === lid); if (!lib) { location.hash = '/'; return null; }
  document.title = lib.name + ' · Aurora';
  const st = store.get('lib' + lid, { sort: lib.kind === 'show' ? 'title' : 'title', unwatched: false });
  if (lib.kind === 'music') {
    const tracks = await api(`/media?library=${lid}&kind=music&sort=track&limit=2000`);
    const albums = groupAlbums(tracks);
    afterRender = () => {
      wireFilter(); $('#shuf').onclick = () => playQueue(shuffle([...tracks]), 0);
    };
    return `<div class="toolbar"><h1>${esc(lib.name)}</h1><span class="mut">${albums.length} albums · ${tracks.length} tracks</span><span class="sp"></span><input id="flt" type="search" placeholder="Filter…"><button id="shuf">${ic('shuffle', 18)}&nbsp;Shuffle all</button></div>
      ${albums.length ? `<div class="grid p" id="grid">${albums.map(cardAlbum).join('')}</div>` : empty('🎵', 'No music found in this library yet.', `<p class="mut">${esc(lib.path)}</p>`)}`;
  }
  const isShow = lib.kind === 'show';
  const data = isShow ? await api('/shows') : await api(`/media?library=${lid}&kind=movie&sort=${st.sort}&limit=2000${st.unwatched ? '&unwatched=1' : ''}`);
  afterRender = () => {
    wireFilter();
    if (!isShow) { $('#srt').onchange = e => { store.set('lib' + lid, { ...st, sort: e.target.value }); route(); }; $('#unw').onchange = e => { store.set('lib' + lid, { ...st, unwatched: e.target.checked }); route(); }; }
  };
  const cards = isShow ? data.map(cardShow).join('') : data.map(m => cardItem(m, { ratio: ratioOf(data) })).join('');
  return `<div class="toolbar"><h1>${esc(lib.name)}</h1><span class="mut">${data.length} ${isShow ? 'shows' : 'movies'}</span><span class="sp"></span><input id="flt" type="search" placeholder="Filter…">
    ${isShow ? '' : `<select id="srt"><option value="title" ${st.sort === 'title' ? 'selected' : ''}>A–Z</option><option value="recent" ${st.sort === 'recent' ? 'selected' : ''}>Recently added</option><option value="year" ${st.sort === 'year' ? 'selected' : ''}>Year</option></select>
    <label><input type="checkbox" id="unw" ${st.unwatched ? 'checked' : ''}> Unwatched</label>`}</div>
    ${data.length ? `<div class="grid ${isShow ? 'p' : ratioOf(data)}" id="grid">${cards}</div>` : empty('🎞️', lib.scanning ? 'Scanning your library…' : 'Nothing found.', `<p class="mut">${esc(lib.path)}</p>${me.admin ? '<p><a href="#/admin"><button class="ghost">Manage libraries</button></a></p>' : ''}`)}`;
}
function wireFilter() {
  const f = $('#flt'); if (!f) return;
  f.oninput = () => { const q = f.value.toLowerCase(); $$('#grid .card').forEach(c => c.hidden = !c.textContent.toLowerCase().includes(q)); };
}
function groupAlbums(tracks) {
  const m = new Map();
  tracks.forEach(t => { const k = t.artist + '\u0000' + t.album; if (!m.has(k)) m.set(k, { artist: t.artist, album: t.album, tracks: [] }); m.get(k).tracks.push(t); });
  return [...m.values()].sort((a, b) => (a.artist + a.album).localeCompare(b.artist + b.album));
}
const shuffle = a => { for (let i = a.length - 1; i > 0; i--) { const j = Math.random() * (i + 1) | 0;[a[i], a[j]] = [a[j], a[i]]; } return a; };

async function pageItem(id) {
  const m = await api('/media/' + id);
  if (m.kind === 'music') { playQueue([m], 0); history.back(); return null; }
  const title = m.kind === 'show' ? m.show : m.title, src = thumbOf(m);
  document.title = title + ' · Aurora';
  const resumable = m.position > 10 && !m.watched;
  afterRender = () => {
    $('#a-play').onclick = () => play(id);
    if ($('#a-start')) $('#a-start').onclick = () => play(id, { start: 0 });
    $('#a-mark').onclick = async () => { await api(`/media/${id}/progress`, 'POST', { position: 0, watched: !m.watched }); route(); };
  };
  return `<div class="hero"><div class="bd" style="background-image:url('${esc(src)}')"></div><div class="in">
    <div class="pic ${m.poster ? '' : 'w'}">${imgTag(m.poster || src)}</div>
    <div class="info"><h1>${esc(title)}</h1>
    <div class="chips">${m.kind === 'show' ? `<span class="chip">Season ${m.season}</span><span class="chip">Episode ${m.episode}</span>` : ''}${m.year ? `<span class="chip">${m.year}</span>` : ''}${m.duration ? `<span class="chip">${dur(m.duration)}</span>` : ''}${m.watched ? '<span class="chip">✓ Watched</span>' : ''}</div>
    <p class="overview">${esc(m.overview || '')}</p>
    <div class="actions"><button id="a-play">${ic('play', 18)}&nbsp;${resumable ? 'Resume from ' + clock(m.position) : 'Play'}</button>${resumable ? '<button id="a-start" class="ghost">Start over</button>' : ''}
    <button id="a-mark" class="ghost">${m.watched ? 'Mark unwatched' : 'Mark watched'}</button>${m.kind === 'show' ? `<a href="#/show/${enc(m.show)}"><button class="ghost">View all episodes</button></a>` : ''}</div></div></div></div>`;
}

async function pageShow(name) {
  const eps = await api(`/media?show=${enc(name)}&sort=episode&limit=2000`);
  if (!eps.length) return empty('📺', 'No episodes found.');
  document.title = name + ' · Aurora';
  const seasons = [...new Set(eps.map(e => e.season))].sort((a, b) => a - b);
  const next = eps.find(e => !e.watched) || eps[0], first = eps[0];
  const left = eps.filter(e => !e.watched).length;
  let sel = store.get('season:' + name, null); if (!seasons.includes(sel)) sel = next.season;
  const rows = s => eps.filter(e => e.season === s).map(e => {
    const pct = e.duration && e.position ? Math.min(100, e.position / e.duration * 100) : 0;
    return `<div data-play="${e.id}"><div class="et">${imgTag(thumbOf(e))}${pct ? `<div class="bar"><i style="width:${pct}%"></i></div>` : ''}</div><span class="en">${e.episode}</span>
    <div class="g"><b>${esc(e.title)}</b><span class="mut">${dur(e.duration)}${e.watched ? ' · ✓ watched' : ''}</span></div>
    <button class="ghost sm" data-watch="${e.id}" data-w="${e.watched ? 1 : 0}" title="Toggle watched">${e.watched ? 'Unwatch' : 'Mark watched'}</button></div>`; }).join('');
  afterRender = () => {
    $('#a-play').onclick = () => play(next.id);
    $$('.chips.tabs .chip').forEach(c => c.onclick = () => { store.set('season:' + name, +c.dataset.s); $$('.chips.tabs .chip').forEach(x => x.classList.toggle('sel', x === c)); $('#eps').innerHTML = rows(+c.dataset.s); });
  };
  return `<div class="hero"><div class="bd" style="background-image:url('${esc(first.poster || thumbOf(first))}')"></div><div class="in"><div class="pic">${imgTag(first.poster || thumbOf(first))}</div>
    <div class="info"><h1>${esc(name)}</h1><div class="chips"><span class="chip">${seasons.length} season${seasons.length > 1 ? 's' : ''}</span><span class="chip">${eps.length} episodes</span>${left === 0 ? '<span class="chip">✓ All watched</span>' : `<span class="chip">${left} unwatched</span>`}</div>
    <p class="overview">${esc(first.overview || '')}</p>
    <div class="actions"><button id="a-play">${ic('play', 18)}&nbsp;${next.position > 10 ? 'Resume' : left === eps.length ? 'Play' : 'Play next'} S${next.season}E${next.episode}</button></div></div></div></div>
    <div class="chips tabs" style="margin-top:20px">${seasons.map(s => `<span class="chip ${s === sel ? 'sel' : ''}" data-s="${s}">${s === 0 ? 'Specials' : 'Season ' + s}</span>`).join('')}</div><div class="eplist" id="eps">${rows(sel)}</div>`;
}

async function pageAlbum(artist, album) {
  artist = decodeURIComponent(artist); album = decodeURIComponent(album);
  const all = await api(`/media?kind=music&q=${enc(album || artist)}&sort=track&limit=500`);
  const tracks = all.filter(t => t.album === album && t.artist === artist);
  document.title = album + ' · Aurora';
  afterRender = () => { $('#a-all').onclick = () => playQueue(tracks, 0); $('#a-shuf').onclick = () => playQueue(shuffle([...tracks]), 0); $$('.tracks [data-i]').forEach(r => r.onclick = () => playQueue(tracks, +r.dataset.i)); };
  return `<div class="hero"><div class="bd" style="background:${gradient(album + artist)}"></div><div class="in"><div class="pic" style="background:${gradient(album + artist)};aspect-ratio:1;display:flex;align-items:center;justify-content:center;font-size:72px;font-weight:800">${esc((album || '?')[0])}</div>
    <div class="info"><h1>${esc(album || 'Unknown album')}</h1><div class="chips"><span class="chip">${esc(artist || 'Unknown artist')}</span><span class="chip">${tracks.length} tracks</span><span class="chip">${dur(tracks.reduce((a, t) => a + t.duration, 0))}</span></div>
    <div class="actions"><button id="a-all">${ic('play', 18)}&nbsp;Play</button><button id="a-shuf" class="ghost">${ic('shuffle', 18)}&nbsp;Shuffle</button></div></div></div></div>
    <div class="tracks">${tracks.map((t, i) => `<div data-i="${i}"><span class="n">${i + 1}</span><div class="g"><div>${esc(t.title)}</div></div><span class="mut">${clock(t.duration)}</span></div>`).join('')}</div>`;
}

async function pageSearch(q) {
  document.title = q + ' · Aurora';
  const items = await api(`/media?q=${enc(q)}&limit=200`);
  const vid = items.filter(i => i.kind !== 'music'), mus = items.filter(i => i.kind === 'music');
  afterRender = () => $$('.tracks [data-i]').forEach(r => r.onclick = () => playQueue(mus, +r.dataset.i));
  return `<div class="toolbar"><h1>Results for “${esc(q)}”</h1><span class="mut">${items.length} found</span></div>` +
    (vid.length ? `<div class="grid w">${vid.map(m => cardItem(m, { ratio: 'w' })).join('')}</div>` : '') +
    (mus.length ? `<h2>Tracks</h2><div class="tracks">${mus.map((t, i) => `<div data-i="${i}"><span class="n">♪</span><div class="g"><div>${esc(t.title)}</div><span class="mut">${esc(t.artist)} · ${esc(t.album)}</span></div><span class="mut">${clock(t.duration)}</span></div>`).join('')}</div>` : '') +
    (items.length ? '' : empty('🔍', `Nothing matches “${esc(q)}”.`));
}

/* ---------- global events ---------- */
document.addEventListener('click', e => {
  const sc = e.target.closest('[data-scroll]');
  if (sc) { const r = sc.closest('.rowhead').nextElementSibling; r.scrollBy({ left: +sc.dataset.scroll * r.clientWidth * .8, behavior: 'smooth' }); return; }
  const w = e.target.closest('[data-watch]');
  if (w) { e.stopPropagation(); api(`/media/${w.dataset.watch}/progress`, 'POST', { position: 0, watched: w.dataset.w !== '1' }).then(route); return; }
  const p = e.target.closest('[data-play]');
  if (p) { e.preventDefault(); playById(+p.dataset.play); }
  if (!e.target.closest('.searchbox')) $('#sres').hidden = true;
});
async function playById(id) { const m = await api('/media/' + id); m.kind === 'music' ? playQueue([m], 0) : play(id); }
$('#logout')?.addEventListener('click', () => { });

// live search
let sTimer, sSeq = 0;
$('#search').addEventListener('input', e => {
  clearTimeout(sTimer); const q = e.target.value.trim(), box = $('#sres');
  if (q.length < 2) return box.hidden = true;
  sTimer = setTimeout(async () => {
    const seq = ++sSeq, items = await api(`/media?q=${enc(q)}&limit=8`).catch(() => []);
    if (seq !== sSeq) return;
    box.hidden = false;
    box.innerHTML = (items.map(m => `<a data-sid="${m.id}" href="${m.kind === 'music' ? '#' : '#/item/' + m.id}"><img src="${thumbOf(m)}" alt="" onerror="this.style.visibility='hidden'"><div class="x"><div><b>${esc(m.kind === 'show' ? m.show : m.title)}</b></div><div class="mut" style="font-size:13px">${m.kind === 'show' ? `S${m.season}E${m.episode}` : m.kind === 'music' ? esc(m.artist) : (m.year || 'Movie')}</div></div></a>`).join('')) +
      `<div class="more" data-all="${esc(q)}">${items.length ? 'See all results' : 'No matches'} for “${esc(q)}”</div>`;
  }, 180);
});
$('#sres').addEventListener('click', e => {
  const a = e.target.closest('[data-sid]'), all = e.target.closest('[data-all]');
  if (a && a.getAttribute('href') === '#') { e.preventDefault(); playById(+a.dataset.sid); }
  if (all) location.hash = '/search/' + enc(all.dataset.all);
  $('#sres').hidden = true;
});
$('#search').addEventListener('keydown', e => {
  if (e.key === 'Enter' && e.target.value.trim()) { location.hash = '/search/' + enc(e.target.value.trim()); $('#sres').hidden = true; e.target.blur(); }
  if (e.key === 'Escape') { $('#sres').hidden = true; e.target.blur(); }
});

/* ---------- Chromecast (browser sender) ---------- */
const CAST = { ready: false, rp: null, rc: null };
function initCast() {
  if (CAST.loaded) return; CAST.loaded = true;
  if (!isSecureContext) {   // Cast SDK refuses plain http:// on a remote address
    if (status.httpsPort && /Chrome|Edg/.test(navigator.userAgent)) { const a = $('#securecast'); a.href = `https://${location.hostname}:${status.httpsPort}/`; a.innerHTML = ic('lock', 16) + '&nbsp;Cast'; a.hidden = false; }
    return;
  }
  if (!/Chrome|Edg/.test(navigator.userAgent)) return;
  window.__onGCastApiAvailable = ok => { if (ok) setupCast(); };
  const s = document.createElement('script'); s.src = 'https://www.gstatic.com/cv/js/sender/v1/cast_sender.js?loadCastFramework=1'; s.onerror = () => { }; document.head.appendChild(s);
}
function setupCast() {
  const ctx = cast.framework.CastContext.getInstance();
  ctx.setOptions({ receiverApplicationId: chrome.cast.media.DEFAULT_MEDIA_RECEIVER_APP_ID, autoJoinPolicy: chrome.cast.AutoJoinPolicy.ORIGIN_SCOPED });
  CAST.rp = new cast.framework.RemotePlayer(); CAST.rc = new cast.framework.RemotePlayerController(CAST.rp);
  CAST.rc.addEventListener(cast.framework.RemotePlayerEventType.PLAYER_STATE_CHANGED, castStateChanged);
  ctx.addEventListener(cast.framework.CastContextEventType.SESSION_STATE_CHANGED, e => {
    const S = cast.framework.SessionState;
    if (e.sessionState === S.SESSION_STARTED || e.sessionState === S.SESSION_RESUMED) {
      toast('Connected to ' + castDevice());
      if (P.id && !P.casting) castLoad(P.id, cur().t).catch(err => toast(err.message, { type: 'error' }));
    } else if (e.sessionState === S.SESSION_ENDED && P.casting) {
      const t = P.lastT; P.casting = false; toast('Cast disconnected'); if (P.id) play(P.id, { start: t });
    }
  });
  CAST.ready = true; $('#castbtn').hidden = false; $('#castbtn2').hidden = false;
}
const castSession = () => CAST.ready ? cast.framework.CastContext.getInstance().getCurrentSession() : null;
const castDevice = () => castSession()?.getCastDevice().friendlyName || 'Chromecast';
async function castLoad(id, start) {
  const info = await api(`/media/${id}/cast${P.tc ? '?transcode=1' : ''}`);
  if (!info.lan) toast('This PC has no LAN address; the TV may not reach the server.', { type: 'error', ms: 8000 });
  const sess = castSession(); if (!sess) throw new Error('No cast session');
  const mi = new chrome.cast.media.MediaInfo(info.url, info.contentType);
  mi.metadata = new chrome.cast.media.GenericMediaMetadata(); mi.metadata.title = info.title;
  if (info.image) mi.metadata.images = [new chrome.cast.Image(info.image)];
  if (P.m?.duration) mi.duration = P.m.duration;
  mi.streamType = chrome.cast.media.StreamType.BUFFERED;
  if (!info.direct && chrome.cast.media.HlsSegmentFormat) { mi.hlsSegmentFormat = chrome.cast.media.HlsSegmentFormat.TS; mi.hlsVideoSegmentFormat = chrome.cast.media.HlsVideoSegmentFormat?.MPEG2_TS; }
  mi.tracks = info.subtitles.map((s, i) => { const t = new chrome.cast.media.Track(i + 1, chrome.cast.media.TrackType.TEXT); t.trackContentId = s.url; t.trackContentType = 'text/vtt'; t.subtype = chrome.cast.media.TextTrackType.SUBTITLES; t.name = s.label; t.language = 'en'; return t; });
  const req = new chrome.cast.media.LoadRequest(mi); req.currentTime = start || 0; req.autoplay = true;
  if (store.get('subsOn', false) && mi.tracks.length) req.activeTrackIds = [1];
  const v = $('#video'); v.pause(); v.removeAttribute('src'); v.load(); if (P.hls) { P.hls.destroy(); P.hls = null; }
  const err = await sess.loadMedia(req);
  if (err) throw new Error('The Chromecast could not load this file (' + err + '). Try “Playback mode → Force transcode”.');
  P.casting = true; $('#video').hidden = true; $('#castpanel').hidden = false;
  $('#castdev').textContent = castDevice(); $('#casttitle').textContent = info.title; $('#castart').src = info.image || ''; $('#castart').hidden = !info.image;
}
function castStateChanged() {
  if (!P.casting || !CAST.rp) return;
  try { if (CAST.rp.playerState === 'IDLE' && castSession()?.getSessionObj().media[0]?.idleReason === 'FINISHED') onEnded(); } catch { }
}

/* ---------- video player ---------- */
const P = { id: null, m: null, info: null, hls: null, casting: false, nextId: 0, subs: [], sub: -1, tc: false, lastT: 0, ended: false };
const video = $('#video');
const IDS = { ppp: 'play', pclose: 'back', pmute: 'vol', pfs: 'fs', psub: 'cc', pnext: 'next' };
Object.entries(IDS).forEach(([id, n]) => $('#' + id).innerHTML = ic(n));
$('#aprev').innerHTML = ic('prev'); $('#anext').innerHTML = ic('next'); $('#appp').innerHTML = ic('play'); $('#aclose').innerHTML = ic('close', 18);

function cur() {
  if (P.casting && CAST.rp) { const t = CAST.rp.currentTime || 0; P.lastT = t; return { t, d: P.m?.duration || CAST.rp.duration || 0, paused: CAST.rp.isPaused, buf: 0 }; }
  const d = P.info?.direct && isFinite(video.duration) && video.duration ? video.duration : (P.m?.duration || (isFinite(video.duration) ? video.duration : 0));
  let buf = 0; for (let i = 0; i < video.buffered.length; i++) if (video.buffered.start(i) <= video.currentTime + .5 && video.buffered.end(i) >= video.currentTime) buf = video.buffered.end(i);
  P.lastT = video.currentTime || 0; return { t: video.currentTime || 0, d, paused: video.paused, buf };
}
let seeking = false;
function tick() {
  if ($('#player').hidden) return;
  const c = cur(); $('#ppp').innerHTML = ic(c.paused ? 'play' : 'pause');
  if (!seeking && c.d) { $('#seek').value = c.t / c.d * 1000; $('#prog').style.width = c.t / c.d * 100 + '%'; $('#buf').style.width = c.buf / c.d * 100 + '%'; }
  $('#ptime').textContent = `${clock(c.t)} / ${clock(c.d)}`;
}
setInterval(tick, 250);

async function play(id, o = {}) {
  stopAudio();
  if (P.id && P.id !== id) saveNow();
  let m, info, subs, nx;
  try { [m, info, subs, nx] = await Promise.all([api('/media/' + id), api(`/media/${id}/play${o.tc ? '?transcode=1' : ''}`), api(`/media/${id}/subtitles`), api(`/media/${id}/next`)]); }
  catch (e) { return toast(e.message, { type: 'error' }); }
  Object.assign(P, { id, m, info, subs, nextId: nx.id, tc: !!o.tc, ended: false });
  const start = o.start ?? (!m.watched && m.position > 10 ? m.position : 0);
  $('#player').hidden = false; document.body.classList.add('noscroll'); $('#upnext').hidden = true; clearInterval(P.unTimer);
  $('#ptitle').textContent = m.kind === 'show' ? `${m.show} — S${m.season}E${m.episode} · ${m.title.replace(/^.* S\d+E\d+$/, '') || ''}`.replace(/ · $/, '') : m.title + (m.year ? ` (${m.year})` : '');
  $('#pnext').hidden = !P.nextId; $('#pset').textContent = P.tc ? 'Transcode' : (info.direct ? 'Direct' : 'Auto→HLS'); $('#psub').hidden = !subs.length;
  document.title = '▶ ' + m.title; wake();
  if (castSession()) {
    try { await castLoad(id, start); return; } catch (e) { toast(e.message, { type: 'error', ms: 7000 }); P.casting = false; }
  }
  localLoad(start);
}
function localLoad(start) {
  P.casting = false; $('#castpanel').hidden = true; video.hidden = false;
  if (P.hls) { P.hls.destroy(); P.hls = null; }
  video.innerHTML = P.subs.map(s => `<track kind="subtitles" label="${esc(s.label)}" srclang="en" src="/api/media/${P.id}/subtitle/${s.index}">`).join('');
  video.volume = store.get('vol', 1); video.muted = false; $('#pvol').value = video.volume; video.playbackRate = store.get('speed', 1); $('#pspeed').textContent = video.playbackRate + '×';
  if (P.info.direct) video.src = P.info.url;
  else if (window.Hls && Hls.isSupported()) {
    const h = P.hls = new Hls({ maxBufferLength: 60 }); h.loadSource(P.info.url); h.attachMedia(video);
    h.on(Hls.Events.ERROR, (_, d) => { if (!d.fatal) return; if (d.type === Hls.ErrorTypes.NETWORK_ERROR) h.startLoad(); else if (d.type === Hls.ErrorTypes.MEDIA_ERROR) h.recoverMediaError(); else toast('Playback failed: ' + d.details, { type: 'error' }); });
  } else video.src = P.info.url;
  video.addEventListener('loadedmetadata', () => { if (start > 0) video.currentTime = start; setSub(store.get('subsOn', false) && P.subs.length ? 0 : -1, true); }, { once: true });
  video.play().catch(() => { });
}
video.onerror = () => { if (P.info?.direct && !P.tc && P.id) { toast('Browser could not play this file directly — switching to transcoding'); play(P.id, { tc: true, start: video.currentTime || 0 }); } };
['waiting', 'seeking'].forEach(ev => video.addEventListener(ev, () => $('#spin').hidden = false));
['playing', 'canplay', 'seeked'].forEach(ev => video.addEventListener(ev, () => $('#spin').hidden = true));
video.addEventListener('pause', () => { if (!P.casting && !video.ended) saveNow(); });
video.addEventListener('ended', onEnded);
setInterval(() => { if (P.id && !$('#player').hidden && !cur().paused) saveNow(); }, 10000);
document.addEventListener('visibilitychange', () => document.hidden && saveNow());

function saveNow(done) {
  if (!P.id || !P.m) return; const c = cur(); if (!done && c.t < 3) return;
  fetch(`/api/media/${P.id}/progress`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, keepalive: true, body: JSON.stringify({ position: c.t, duration: c.d, watched: done || undefined }) }).catch(() => { });
}
function onEnded() {
  if (P.ended) return; P.ended = true; saveNow(true);
  if (!P.nextId) return closePlayer();
  api('/media/' + P.nextId).then(n => {
    $('#untitle').textContent = n.show ? `${n.show} — S${n.season}E${n.episode}` : n.title; $('#upnext').hidden = false; let c = 8; $('#uncount').textContent = c;
    clearInterval(P.unTimer); P.unTimer = setInterval(() => { $('#uncount').textContent = --c; if (c <= 0) { clearInterval(P.unTimer); play(P.nextId); } }, 1000);
  });
}
$('#unplay').onclick = () => { clearInterval(P.unTimer); play(P.nextId); };
$('#uncancel').onclick = () => { clearInterval(P.unTimer); $('#upnext').hidden = true; };
function closePlayer() {
  saveNow(); clearInterval(P.unTimer);
  if (P.casting && CAST.rc) try { CAST.rc.stop(); } catch { }
  video.pause(); video.removeAttribute('src'); video.load(); if (P.hls) { P.hls.destroy(); P.hls = null; }
  if (document.fullscreenElement) document.exitFullscreen();
  $('#player').hidden = true; document.body.classList.remove('noscroll'); P.id = null; P.casting = false;
  if (me) route();
}
function stopAll() { if (P.id) closePlayer(); stopAudio(true); }

// controls
const seekTo = t => { if (P.casting) { CAST.rp.currentTime = t; CAST.rc.seek(); } else video.currentTime = t; };
const toggle = () => P.casting ? CAST.rc.playOrPause() : (video.paused ? video.play() : video.pause());
const skip = d => { const c = cur(); seekTo(Math.max(0, Math.min(c.d || 1e9, c.t + d))); };
const setVol = v => { v = Math.max(0, Math.min(1, v)); store.set('vol', v); $('#pvol').value = v; if (P.casting) { CAST.rp.volumeLevel = v; CAST.rc.setVolumeLevel(); } else { video.volume = v; video.muted = false; } $('#pmute').innerHTML = ic(v ? 'vol' : 'mute'); };
$('#ppp').onclick = toggle; $('#pback').onclick = () => skip(-10); $('#pfwd').onclick = () => skip(10); $('#pnext').onclick = () => P.nextId && play(P.nextId);
$('#pclose').onclick = closePlayer; video.onclick = toggle; video.ondblclick = () => fullscreen();
$('#pvol').oninput = e => setVol(+e.target.value);
$('#pmute').onclick = () => { if (P.casting) { CAST.rc.muteOrUnmute(); } else { video.muted = !video.muted; $('#pmute').innerHTML = ic(video.muted ? 'mute' : 'vol'); } };
const fullscreen = () => document.fullscreenElement ? document.exitFullscreen() : $('#player').requestFullscreen?.();
$('#pfs').onclick = fullscreen;
$('#seek').addEventListener('pointerdown', () => seeking = true);
$('#seek').addEventListener('input', e => { const d = cur().d; $('#prog').style.width = e.target.value / 10 + '%'; $('#ptime').textContent = `${clock(e.target.value / 1000 * d)} / ${clock(d)}`; });
$('#seek').addEventListener('change', e => { seekTo(e.target.value / 1000 * cur().d); seeking = false; });
$('#seek').addEventListener('pointermove', e => { const r = e.target.getBoundingClientRect(), f = Math.max(0, Math.min(1, (e.clientX - r.left) / r.width)), t = $('#seektip'); t.hidden = false; t.style.left = f * 100 + '%'; t.textContent = clock(f * cur().d); });
$('#seek').addEventListener('pointerleave', () => $('#seektip').hidden = true);
$('#pspeed').onclick = () => popup($('#pspeed'), [0.5, 0.75, 1, 1.25, 1.5, 2].map(s => ({ label: s + '×', on: video.playbackRate === s, fn: () => { video.playbackRate = s; store.set('speed', s); $('#pspeed').textContent = s + '×'; } })), $('#player'));
$('#pset').onclick = () => popup($('#pset'), [{ label: 'Auto (direct play when possible)', on: !P.tc, fn: () => play(P.id, { start: cur().t }) }, { label: 'Force transcode (compatibility)', on: P.tc, fn: () => play(P.id, { tc: true, start: cur().t }) }], $('#player'));
function setSub(i, quiet) {
  P.sub = i; if (!quiet) store.set('subsOn', i >= 0);
  $$('track', video).forEach((_, k) => { if (video.textTracks[k]) video.textTracks[k].mode = k === i ? 'showing' : 'disabled'; });
  if (P.casting) try { const ms = castSession().getSessionObj().media[0]; ms.editTracksInfo(new chrome.cast.media.EditTracksInfoRequest(i >= 0 ? [i + 1] : []), () => { }, () => { }); } catch { }
}
$('#psub').onclick = () => popup($('#psub'), [{ label: 'Off', on: P.sub < 0, fn: () => setSub(-1) }, ...P.subs.map((s, i) => ({ label: s.label, on: P.sub === i, fn: () => setSub(i) }))], $('#player'));

// auto-hide controls
let idleT;
function wake() { $('#player').classList.remove('idle'); clearTimeout(idleT); idleT = setTimeout(() => { if (!cur().paused && !$('#player .popup')) $('#player').classList.add('idle'); }, 3000); }
$('#player').addEventListener('mousemove', wake); $('#player').addEventListener('touchstart', wake, { passive: true });

/* ---------- audio queue ---------- */
const A = { q: [], i: -1 }, audio = $('#audio');
function playQueue(items, i) { if (!items.length) return; if (P.id) closePlayer(); A.q = items; A.i = i; loadTrack(); }
function loadTrack() {
  const t = A.q[A.i]; if (!t) return stopAudio(true);
  audio.src = `/api/media/${t.id}/file`; audio.volume = store.get('avol', 1); $('#avol').value = audio.volume; audio.play().catch(() => { });
  $('#audiobar').hidden = false; $('#atitle').textContent = t.title; $('#asub').textContent = `${t.artist || 'Unknown artist'} — ${t.album || ''} · ${A.i + 1}/${A.q.length}`;
  const art = $('#aart'); art.style.background = gradient(t.album + t.artist); art.textContent = (t.album || t.title)[0];
  if ('mediaSession' in navigator) { navigator.mediaSession.metadata = new MediaMetadata({ title: t.title, artist: t.artist, album: t.album }); navigator.mediaSession.setActionHandler('previoustrack', prevTrack); navigator.mediaSession.setActionHandler('nexttrack', nextTrack); }
  document.title = '♪ ' + t.title;
}
const nextTrack = () => { if (A.i + 1 < A.q.length) { A.i++; loadTrack(); } else stopAudio(true); };
const prevTrack = () => { if (audio.currentTime > 4) audio.currentTime = 0; else if (A.i > 0) { A.i--; loadTrack(); } };
function stopAudio(hide) { audio.pause(); if (hide) { audio.removeAttribute('src'); $('#audiobar').hidden = true; A.q = []; A.i = -1; } }
$('#appp').onclick = () => audio.paused ? audio.play() : audio.pause(); $('#anext').onclick = nextTrack; $('#aprev').onclick = prevTrack; $('#aclose').onclick = () => stopAudio(true);
audio.onended = nextTrack; audio.onerror = () => { toast('Cannot play “' + (A.q[A.i]?.title || 'track') + '” — skipping', { type: 'error' }); nextTrack(); };
audio.ontimeupdate = () => { $('#atime').textContent = clock(audio.currentTime); $('#adur').textContent = clock(audio.duration || A.q[A.i]?.duration); if (audio.duration) $('#aseek').value = audio.currentTime / audio.duration * 1000; };
audio.onplay = audio.onpause = () => $('#appp').innerHTML = ic(audio.paused ? 'play' : 'pause');
$('#aseek').oninput = e => { if (audio.duration) audio.currentTime = e.target.value / 1000 * audio.duration; };
$('#avol').oninput = e => { audio.volume = +e.target.value; store.set('avol', +e.target.value); };

/* ---------- keyboard ---------- */
document.addEventListener('keydown', e => {
  const typing = /INPUT|TEXTAREA|SELECT/.test(e.target.tagName) && e.target.type !== 'range';
  if (e.key === '/' && !typing) { e.preventDefault(); $('#search').focus(); return; }
  if (typing || e.ctrlKey || e.metaKey || e.altKey) return;
  if (!$('#player').hidden) {
    wake();
    const k = e.key.toLowerCase(), acts = {
      ' ': toggle, k: toggle, arrowleft: () => skip(-5), arrowright: () => skip(5), j: () => skip(-10), l: () => skip(10),
      arrowup: () => setVol(+$('#pvol').value + .05), arrowdown: () => setVol(+$('#pvol').value - .05), m: () => $('#pmute').click(), f: fullscreen,
      c: () => P.subs.length && setSub(P.sub < 0 ? 0 : (P.sub + 1 < P.subs.length ? P.sub + 1 : -1)), n: () => P.nextId && play(P.nextId),
      escape: () => document.fullscreenElement ? document.exitFullscreen() : closePlayer(), '>': () => $('#pspeed').click(), '0': () => seekTo(0)
    };
    if (/^[1-9]$/.test(k)) { seekTo(cur().d * (+k / 10)); e.preventDefault(); return; }
    if (acts[k]) { e.preventDefault(); acts[k](); }
  } else if (e.key === ' ' && !$('#audiobar').hidden) { e.preventDefault(); $('#appp').click(); }
});

/* ---------- admin ---------- */
async function pageAdmin(tab, nid) {
  document.title = 'Admin · Aurora';
  const tabs = [['libraries', 'Libraries'], ['users', 'Users'], ['settings', 'Settings'], ['casting', 'Casting & network'], ['updates', 'Updates']];
  const head = `<h1>Admin</h1><div class="tabs2">${tabs.map(([k, n]) => `<a href="#/admin/${k}" class="${k === tab ? 'on' : ''}">${n}</a>`).join('')}</div>`;
  const val = id => $(id).value, flash = (el, msg, cls = 'ok') => { el.className = cls; el.textContent = msg; };
  if (tab === 'libraries') {
    const [ls, st] = await Promise.all([api('/libraries'), api('/stats')]); libs = ls;
    if (ls.some(l => l.scanning)) setTimeout(() => { if (nid === navId) route(); }, 2500);
    afterRender = () => {
      $('#browse').onclick = () => browse(val('#lp'));
      $('#addlib').onclick = async () => { try { await api('/libraries', 'POST', { name: val('#ln'), kind: val('#lk'), path: val('#lp') }); toast('Library added — scanning…'); await boot(); location.hash = '/admin/libraries'; } catch (e) { flash($('#le'), e.message, 'err'); } };
      $$('[data-scan]').forEach(b => b.onclick = async () => { await api(`/libraries/${b.dataset.scan}/scan`, 'POST'); toast('Scan started'); setTimeout(route, 800); });
      $$('[data-dellib]').forEach(b => b.onclick = async () => { if (confirm('Remove this library from Aurora? Files on disk are not touched.')) { await api('/libraries/' + b.dataset.dellib, 'DELETE'); boot(); } });
    };
    return head + `<div class="stats"><div class="stat"><b>${st.movie.count}</b><span>Movies</span></div><div class="stat"><b>${st.show.count}</b><span>Episodes</span></div><div class="stat"><b>${st.music.count}</b><span>Tracks</span></div><div class="stat"><b>${Math.round(st.movie.hours + st.show.hours)}h</b><span>Of video</span></div><div class="stat"><b>${st.users}</b><span>Users</span></div></div>
    <div class="panel"><h2>Libraries</h2><div class="list">${ls.map(l => `<div><span class="g"><b>${esc(l.name)}</b> <span class="mut">(${l.kind}) ${esc(l.path)}</span> ${l.scanning ? '<span class="ok">● scanning…</span>' : ''}</span><button class="ghost sm" data-scan="${l.id}">Rescan</button><button class="danger sm" data-dellib="${l.id}">Remove</button></div>`).join('') || '<p class="mut">No libraries yet — add one below.</p>'}</div></div>
    <div class="panel"><h2>Add a library</h2>
    <div class="frow"><label>Name</label><input id="ln" type="text" placeholder="Movies"></div>
    <div class="frow"><label>Type</label><select id="lk"><option value="movie">Movies</option><option value="show">TV Shows</option><option value="music">Music</option></select></div>
    <div class="frow"><label>Folder</label><input id="lp" type="text" placeholder="D:\\Media\\Movies"><button class="ghost" id="browse">Browse…</button></div><div id="fsbox"></div>
    <div class="frow"><button id="addlib">Add &amp; scan</button><span id="le"></span></div></div>`;
  }
  if (tab === 'users') {
    const users = await api('/users');
    afterRender = () => {
      $('#adduser').onclick = async () => { try { await api('/users', 'POST', { name: val('#nu'), password: val('#np'), admin: $('#na').checked }); toast('User added'); route(); } catch (e) { flash($('#ue'), e.message, 'err'); } };
      $$('[data-deluser]').forEach(b => b.onclick = async () => { if (confirm('Delete this user and their watch history?')) { await api('/users/' + b.dataset.deluser, 'DELETE'); route(); } });
    };
    return head + `<div class="panel"><h2>Users</h2><div class="list">${users.map(u => `<div><span class="g"><b>${esc(u.name)}</b> ${u.admin ? '<span class="mut">administrator</span>' : ''}</span>${u.id === me.id ? '<span class="mut">you</span>' : `<button class="danger sm" data-deluser="${u.id}">Delete</button>`}</div>`).join('')}</div></div>
    <div class="panel"><h2>Add user</h2><div class="frow"><input id="nu" type="text" placeholder="Username"><input id="np" type="password" placeholder="Password (min 6)"><label style="width:auto;display:flex;gap:6px;align-items:center"><input type="checkbox" id="na"> administrator</label><button id="adduser">Add</button><span id="ue"></span></div></div>`;
  }
  if (tab === 'settings') {
    const s = await api('/settings');
    afterRender = () => $('#save').onclick = async () => {
      try { await api('/settings', 'PUT', { ffmpegPath: val('#ff'), tmdbKey: val('#tm'), updateRepo: s.updateRepo, autoUpdate: s.autoUpdate, scanMinutes: +val('#sm') || 0, httpsPort: +val('#hp') || 0 }); flash($('#sv'), 'Saved. Port changes apply after restart.'); } catch (e) { flash($('#sv'), e.message, 'err'); } };
    return head + `<div class="panel"><h2>Settings</h2>
    <div class="frow"><label>FFmpeg path</label><input id="ff" type="text" value="${esc(s.ffmpegPath)}" placeholder="auto-detect (next to aurora.exe or on PATH)"><span class="${s.ffmpegFound ? 'ok' : 'err'}">${s.ffmpegFound ? '✓ found' : '✗ not found — transcoding &amp; thumbnails disabled'}</span></div>
    <div class="frow"><label>TMDb API key</label><input id="tm" type="text" value="${esc(s.tmdbKey)}" placeholder="optional — posters &amp; summaries"></div>
    <div class="frow"><label>Rescan every (min)</label><input id="sm" type="text" value="${s.scanMinutes}" style="max-width:100px;flex:none"><span class="mut">0 = never</span></div>
    <div class="frow"><label>HTTPS port</label><input id="hp" type="text" value="${s.httpsPort}" style="max-width:100px;flex:none"><span class="mut">0 = disable. Needed for Chromecast from other PCs.</span></div>
    <div class="frow"><button id="save">Save settings</button><span id="sv"></span></div></div>`;
  }
  if (tab === 'casting') {
    afterRender = () => { };
    const sec = `https://${location.hostname}:${status.httpsPort}/`;
    return head + `<div class="panel"><h2>Chromecast</h2>
    <p>Aurora casts through the browser (Chrome or Edge). Open any video and click the <b>cast icon</b> in the top bar — playback moves to your TV and the player becomes a remote control.</p>
    <p><b>Requirements</b></p><ul>
    <li>The Chromecast and this server must be on the same network.</li>
    <li>Chrome only allows casting from <code>http://localhost</code> or an <b>https://</b> page. From another PC, open the secure address: <a href="${esc(sec)}"><code>${esc(sec)}</code></a> (accept the one-time self-signed certificate warning).</li>
    <li>Windows Firewall must allow port <code>8096</code> in (the installer adds this rule).</li>
    <li>The browser loads Google’s cast script, so the <i>browser</i> needs internet; the media itself streams directly from this server to the TV.</li></ul>
    <p><b>Address the TV will use to fetch media</b></p><div>${(status.castTargets || []).map(t => `<code>${esc(t)}</code>`).join(' ') || '<span class="err">No LAN address detected</span>'}</div>
    <p class="mut">Status: ${isSecureContext ? '<span class="ok">✓ this page is a secure context</span>' : '<span class="err">✗ this page is plain http — use the https address above</span>'} · ${CAST.ready ? '<span class="ok">✓ Cast SDK loaded</span>' : 'Cast SDK not loaded'}</p>
    <p class="mut">Tip: MKV/HEVC files are transcoded to H.264/AAC HLS automatically for the TV (needs ffmpeg).</p></div>`;
  }
  if (tab === 'updates') {
    const s = await api('/settings');
    afterRender = () => {
      $('#auto').onchange = async e => { await api('/settings', 'PUT', { ...s, autoUpdate: e.target.checked }); toast('Saved'); };
      $('#chk').onclick = async () => {
        const out = $('#upmsg'); out.className = 'mut'; out.textContent = 'Checking…';
        try {
          const r = await api('/update/check');
          if (!r.available) return out.textContent = r.tag ? `You're up to date (latest is ${r.tag}).` : 'No releases published yet.';
          out.innerHTML = `Version <b>${esc(r.tag)}</b> is available. <button id="doup" class="sm">Install &amp; restart</button><pre style="white-space:pre-wrap;max-height:200px;overflow:auto" class="mut">${esc(r.notes || '')}</pre>`;
          $('#doup').onclick = async () => { out.textContent = 'Downloading and verifying…'; try { await api('/update/apply', 'POST'); out.textContent = 'Updated — restarting…'; setTimeout(() => location.reload(), 5000); } catch (e) { flash(out, e.message, 'err'); } };
        } catch (e) { flash(out, e.message, 'err'); }
      };
    };
    return head + `<div class="panel"><h2>Updates</h2><p>Installed version: <b>${esc(status.version)}</b> · Source: <code>${esc(s.updateRepo)}</code></p>
    <div class="frow"><button id="chk">Check for updates</button><span id="upmsg"></span></div>
    <div class="frow"><label style="width:auto;display:flex;gap:8px;align-items:center;color:var(--fg)"><input type="checkbox" id="auto" ${s.autoUpdate ? 'checked' : ''}> Install updates automatically (checked every 6 hours)</label></div></div>`;
  }
  return head;
}
async function browse(p) {
  const r = await api('/fs?path=' + enc(p || '')), box = $('#fsbox');
  box.innerHTML = `<div class="mut">${esc(r.path || 'Drives')}</div><div class="fs">${r.path ? `<div data-fs="${esc(r.parent)}">⬆ ..</div>` : ''}${r.dirs.map(d => `<div data-fs="${esc(d.path)}">📁 ${esc(d.name)}</div>`).join('')}</div><button class="ghost" id="pick">Use this folder</button>`;
  $$('[data-fs]', box).forEach(d => d.onclick = () => browse(d.dataset.fs));
  $('#pick').onclick = () => { $('#lp').value = r.path; box.innerHTML = ''; if (!$('#ln').value) $('#ln').value = r.path.split(/[\\/]/).filter(Boolean).pop() || ''; };
}
boot();
