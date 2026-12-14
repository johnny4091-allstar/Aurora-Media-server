'use strict';
const $ = (s, el = document) => el.querySelector(s);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
let me = null, libs = [], status = {};

async function api(path, method = 'GET', body) {
  const r = await fetch('/api' + path, { method, headers: body ? { 'Content-Type': 'application/json' } : {}, body: body ? JSON.stringify(body) : undefined });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) { if (r.status === 401 && me) { me = null; boot(); } throw new Error(j.error || r.statusText); }
  return j;
}
const fmtTime = s => { s = Math.round(s || 0); const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60); return h ? `${h}h ${m}m` : `${m}m`; };

async function boot() {
  status = await (await fetch('/api/status')).json();
  try { me = await api('/me'); } catch { me = null; }
  $('#bar').hidden = !me;
  if (!me) return renderLogin();
  libs = await api('/libraries');
  $('#who').textContent = me.name;
  const items = libs.map(l => `<a href="#/lib/${l.id}" data-r="/lib/${l.id}">${esc(l.name)}</a>`).join('');
  $('#nav').innerHTML = `<a href="#/" data-r="/">Home</a>${items}` + (me.admin ? `<a href="#/admin" data-r="/admin">Admin</a>` : '');
  route();
}

function renderLogin() {
  const setup = status.needsSetup;
  $('#app').innerHTML = `<div class="panel center"><h2 style="margin-top:0">${setup ? 'Welcome to Aurora' : 'Sign in'}</h2>
    ${setup ? '<p class="mut">Create the administrator account to get started.</p>' : ''}
    <div class="row"><input id="u" type="text" placeholder="Username" style="flex:1"></div>
    <div class="row"><input id="p" type="password" placeholder="Password (min 6 characters)" style="flex:1"></div>
    <div class="row"><button id="go">${setup ? 'Create account' : 'Sign in'}</button><span id="e" class="err"></span></div>
    <p class="mut">v${esc(status.version)}</p></div>`;
  const go = async () => {
    try { await api(setup ? '/setup' : '/login', 'POST', { name: $('#u').value, password: $('#p').value }); boot(); }
    catch (e) { $('#e').textContent = e.message; }
  };
  $('#go').onclick = go; $('#p').onkeydown = e => e.key === 'Enter' && go();
}

function card(m, extra = '') {
  const pct = m.duration ? Math.min(100, m.position / m.duration * 100) : 0;
  const sub = m.kind === 'show' ? `S${m.season}·E${m.episode}` : m.kind === 'music' ? esc(m.artist) : (m.year || '');
  const icon = m.kind === 'music' ? '♪' : '▶';
  return `<div class="card" data-play="${m.id}"><div class="poster" style="${m.poster ? `background-image:url(${esc(m.poster)})` : ''}">${m.poster ? '' : icon}</div>
    ${m.watched ? '<div class="tick">✓</div>' : ''}${pct ? `<div class="bar"><i style="width:${pct}%"></i></div>` : ''}
    <div class="t">${esc(m.kind === 'show' ? m.show : m.title)}</div><div class="s">${sub} ${extra}</div></div>`;
}

async function route() {
  const h = location.hash.slice(1) || '/';
  document.querySelectorAll('nav a').forEach(a => a.classList.toggle('on', a.dataset.r === h));
  const app = $('#app');
  let m;
  if (h === '/') {
    const [cont, recent] = await Promise.all([api('/continue'), api('/media?sort=recent&limit=24')]);
    app.innerHTML = (cont.length ? `<h2>Continue watching</h2><div class="grid">${cont.map(x => card(x)).join('')}</div>` : '') +
      `<h2>Recently added</h2>` + (recent.length ? `<div class="grid">${recent.map(x => card(x)).join('')}</div>` :
      `<p class="mut">Nothing here yet. ${me.admin ? '<a href="#/admin"><u>Add a library</u></a> to get started.' : 'Ask your admin to add a library.'}</p>`);
  } else if ((m = h.match(/^\/lib\/(\d+)$/))) {
    const lib = libs.find(l => l.id == m[1]);
    if (!lib) return location.hash = '/';
    if (lib.kind === 'show') {
      const shows = await api('/shows');
      const mine = await api(`/media?library=${lib.id}&limit=1`).catch(() => []);
      app.innerHTML = `<h2>${esc(lib.name)}</h2><div class="grid">${shows.map(s => `<div class="card" data-show="${esc(s.name)}"><div class="poster" style="${s.poster ? `background-image:url(${esc(s.poster)})` : ''}">${s.poster ? '' : '📺'}</div><div class="t">${esc(s.name)}</div><div class="s">${s.episodes} episodes</div></div>`).join('')}</div>`;
    } else {
      const items = await api(`/media?library=${lib.id}&sort=${lib.kind === 'music' ? 'track' : 'title'}`);
      app.innerHTML = `<h2>${esc(lib.name)}</h2>` + (lib.kind === 'music'
        ? `<div class="list">${items.map(x => `<div data-play="${x.id}"><span class="n">♪</span><span class="g">${esc(x.title)} <span class="mut">— ${esc(x.artist)} · ${esc(x.album)}</span></span><span class="mut">${fmtTime(x.duration)}</span></div>`).join('')}</div>`
        : `<div class="grid">${items.map(x => card(x)).join('')}</div>`);
    }
  } else if ((m = h.match(/^\/show\/(.+)$/))) {
    const name = decodeURIComponent(m[1]);
    const eps = await api(`/media?show=${encodeURIComponent(name)}&sort=episode`);
    const first = eps[0] || {};
    app.innerHTML = `<div class="hero"><div class="poster" style="${first.poster ? `background-image:url(${esc(first.poster)})` : ''}"></div><div style="flex:1;min-width:260px"><h2 style="margin-top:0">${esc(name)}</h2><p class="mut">${esc(first.overview)}</p></div></div>
      <h2>Episodes</h2><div class="list">${eps.map(e => `<div data-play="${e.id}"><span class="n">S${e.season}E${e.episode}</span><span class="g">${esc(e.title)}</span><span class="mut">${e.watched ? '✓ ' : ''}${fmtTime(e.duration)}</span></div>`).join('')}</div>`;
  } else if (h.startsWith('/search/')) {
    const q = decodeURIComponent(h.slice(8));
    const items = await api(`/media?q=${encodeURIComponent(q)}&limit=100`);
    app.innerHTML = `<h2>Results for “${esc(q)}”</h2><div class="grid">${items.map(x => card(x)).join('') || '<p class="mut">No matches.</p>'}</div>`;
  } else if (h === '/admin') renderAdmin();
}

app_events();
function app_events() {
  document.addEventListener('click', e => {
    const p = e.target.closest('[data-play]'); if (p) return play(+p.dataset.play);
    const s = e.target.closest('[data-show]'); if (s) location.hash = '/show/' + encodeURIComponent(s.dataset.show);
  });
  window.addEventListener('hashchange', () => me && route());
  $('#search').addEventListener('keydown', e => { if (e.key === 'Enter' && e.target.value.trim()) location.hash = '/search/' + encodeURIComponent(e.target.value.trim()); });
  $('#logout').onclick = async () => { await api('/logout', 'POST'); me = null; boot(); };
}

// ---------- player ----------
let hls = null, saveTimer = null, curId = null;
async function play(id, forceTc = false) {
  curId = id;
  const [m, info, subs] = await Promise.all([api('/media/' + id), api(`/media/${id}/play${forceTc ? '?transcode=1' : ''}`), api(`/media/${id}/subtitles`)]);
  const v = $('#video');
  $('#player').hidden = false; $('#ptitle').textContent = m.kind === 'show' ? `${m.show} — S${m.season}E${m.episode}` : m.title;
  $('#ptc').checked = forceTc;
  v.innerHTML = subs.map(s => `<track kind="subtitles" label="${esc(s.label)}" src="/api/media/${id}/subtitle/${s.index}" ${s.index === 0 ? 'default' : ''}>`).join('');
  if (hls) { hls.destroy(); hls = null; }
  const resume = () => { if (m.position > 10 && !m.watched) v.currentTime = m.position; };
  if (info.direct) { v.src = info.url; v.addEventListener('loadedmetadata', resume, { once: true }); }
  else if (window.Hls && Hls.isSupported()) { hls = new Hls(); hls.loadSource(info.url); hls.attachMedia(v); v.addEventListener('loadedmetadata', resume, { once: true }); }
  else { v.src = info.url; }
  v.play().catch(() => {});
  v.onerror = () => { if (info.direct && !forceTc) play(id, true); }; // browser can't decode -> fall back to transcode
  clearInterval(saveTimer);
  saveTimer = setInterval(() => save(false), 10000);
  v.onended = () => save(true);
}
function save(done) {
  const v = $('#video'); if (!curId || !v.duration) return;
  api(`/media/${curId}/progress`, 'POST', { position: v.currentTime, duration: v.duration, watched: done || undefined }).catch(() => {});
}
function closePlayer() {
  save(false); clearInterval(saveTimer);
  const v = $('#video'); v.pause(); v.removeAttribute('src'); v.load();
  if (hls) { hls.destroy(); hls = null; }
  $('#player').hidden = true; curId = null; route();
}
$('#pclose').onclick = closePlayer;
$('#ptc').onchange = e => play(curId, e.target.checked);

// ---------- admin ----------
async function renderAdmin() {
  const [s, users, ls] = await Promise.all([api('/settings'), api('/users'), api('/libraries')]);
  libs = ls;
  $('#app').innerHTML = `
  <div class="panel"><h2 style="margin-top:0">Libraries</h2>
    <div class="list">${ls.map(l => `<div style="cursor:default"><span class="g"><b>${esc(l.name)}</b> <span class="mut">(${l.kind}) ${esc(l.path)} ${l.scanning ? '— scanning…' : ''}</span></span>
      <button class="ghost" data-scan="${l.id}">Rescan</button><button class="danger" data-dellib="${l.id}">Remove</button></div>`).join('') || '<p class="mut">No libraries yet.</p>'}</div>
    <h3>Add library</h3>
    <div class="row"><label>Name</label><input id="ln" type="text" placeholder="Movies"></div>
    <div class="row"><label>Type</label><select id="lk"><option value="movie">Movies</option><option value="show">TV Shows</option><option value="music">Music</option></select></div>
    <div class="row"><label>Folder</label><input id="lp" type="text" placeholder="D:\\Media\\Movies"><button class="ghost" id="browse">Browse…</button></div>
    <div id="fsbox"></div>
    <div class="row"><button id="addlib">Add &amp; scan</button><span id="le" class="err"></span></div></div>

  <div class="panel"><h2 style="margin-top:0">Updates</h2>
    <p>Installed version: <b>${esc(status.version)}</b></p>
    <div class="row"><button id="chk">Check for updates</button><span id="upmsg" class="mut"></span></div>
    <div class="row"><label><input type="checkbox" id="auto" ${s.autoUpdate ? 'checked' : ''}> Install updates automatically</label></div></div>

  <div class="panel"><h2 style="margin-top:0">Settings</h2>
    <div class="row"><label>FFmpeg path</label><input id="ff" type="text" value="${esc(s.ffmpegPath)}" placeholder="auto-detect"><span class="${s.ffmpegFound ? 'ok' : 'err'}">${s.ffmpegFound ? '✓ found' : '✗ not found — transcoding disabled'}</span></div>
    <div class="row"><label>TMDb API key</label><input id="tm" type="text" value="${esc(s.tmdbKey)}" placeholder="optional — enables posters &amp; summaries"></div>
    <div class="row"><label>Update repo</label><input id="ur" type="text" value="${esc(s.updateRepo)}"></div>
    <div class="row"><label>Rescan every (min)</label><input id="sm" type="text" value="${s.scanMinutes}" style="max-width:100px"></div>
    <div class="row"><button id="save">Save settings</button><span id="sv" class="ok"></span></div></div>

  <div class="panel"><h2 style="margin-top:0">Users</h2>
    <div class="list">${users.map(u => `<div style="cursor:default"><span class="g">${esc(u.name)} ${u.admin ? '<span class="mut">(admin)</span>' : ''}</span>${u.id === me.id ? '' : `<button class="danger" data-deluser="${u.id}">Delete</button>`}</div>`).join('')}</div>
    <div class="row"><input id="nu" type="text" placeholder="Username"><input id="np" type="password" placeholder="Password"><label style="min-width:0"><input type="checkbox" id="na"> admin</label><button id="adduser">Add user</button><span id="ue" class="err"></span></div></div>`;

  const val = id => $(id).value;
  $('#browse').onclick = () => browse(val('#lp'));
  $('#addlib').onclick = async () => { try { await api('/libraries', 'POST', { name: val('#ln'), kind: val('#lk'), path: val('#lp') }); boot(); } catch (e) { $('#le').textContent = e.message; } };
  $('#chk').onclick = async () => {
    $('#upmsg').textContent = 'Checking…';
    try {
      const r = await api('/update/check');
      if (!r.available) return $('#upmsg').textContent = r.tag ? `You're up to date (latest ${r.tag}).` : 'No releases published yet.';
      $('#upmsg').innerHTML = `Version <b>${esc(r.tag)}</b> is available. <button id="doup">Install &amp; restart</button>`;
      $('#doup').onclick = async () => { $('#upmsg').textContent = 'Downloading…'; try { await api('/update/apply', 'POST'); $('#upmsg').textContent = 'Updated — restarting…'; setTimeout(() => location.reload(), 5000); } catch (e) { $('#upmsg').innerHTML = `<span class="err">${esc(e.message)}</span>`; } };
    } catch (e) { $('#upmsg').innerHTML = `<span class="err">${esc(e.message)}</span>`; }
  };
  $('#save').onclick = async () => { try { await api('/settings', 'PUT', { ffmpegPath: val('#ff'), tmdbKey: val('#tm'), updateRepo: val('#ur'), autoUpdate: $('#auto').checked, scanMinutes: +val('#sm') || 0 }); $('#sv').textContent = 'Saved'; } catch (e) { $('#sv').textContent = e.message; } };
  $('#adduser').onclick = async () => { try { await api('/users', 'POST', { name: val('#nu'), password: val('#np'), admin: $('#na').checked }); renderAdmin(); } catch (e) { $('#ue').textContent = e.message; } };
  document.querySelectorAll('[data-scan]').forEach(b => b.onclick = async () => { await api(`/libraries/${b.dataset.scan}/scan`, 'POST'); b.textContent = 'Scanning…'; });
  document.querySelectorAll('[data-dellib]').forEach(b => b.onclick = async () => { if (confirm('Remove this library from Aurora? Files on disk are not touched.')) { await api('/libraries/' + b.dataset.dellib, 'DELETE'); boot(); } });
  document.querySelectorAll('[data-deluser]').forEach(b => b.onclick = async () => { if (confirm('Delete this user?')) { await api('/users/' + b.dataset.deluser, 'DELETE'); renderAdmin(); } });
}
async function browse(p) {
  const r = await api('/fs?path=' + encodeURIComponent(p || ''));
  const box = $('#fsbox');
  box.innerHTML = `<div class="mut">${esc(r.path || 'Drives')}</div><div class="fs">${r.parent !== undefined && r.path ? `<div data-fs="${esc(r.parent)}">⬆ ..</div>` : ''}${r.dirs.map(d => `<div data-fs="${esc(d.path)}">📁 ${esc(d.name)}</div>`).join('')}</div><button class="ghost" id="pick">Use this folder</button>`;
  box.querySelectorAll('[data-fs]').forEach(d => d.onclick = () => browse(d.dataset.fs));
  $('#pick').onclick = () => { $('#lp').value = r.path; box.innerHTML = ''; if (!$('#ln').value) $('#ln').value = r.path.split(/[\\/]/).filter(Boolean).pop() || ''; };
}
boot();
