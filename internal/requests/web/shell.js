'use strict';
/* Aurora Requests: the page around the request screens (requests.js) on the request server's
   own site: first-time setup, signing in with an Aurora account, the menu and the settings. */
const $ = (s, e = document) => e.querySelector(s), $$ = (s, e = document) => [...e.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const enc = encodeURIComponent;
const IC = {
  gear: 'M19.14 12.94c.04-.3.06-.61.06-.94s-.02-.64-.07-.94l2.03-1.58a.49.49 0 0 0 .12-.61l-1.92-3.32a.49.49 0 0 0-.59-.22l-2.39.96a7 7 0 0 0-1.62-.94l-.36-2.54a.48.48 0 0 0-.48-.41h-3.84a.48.48 0 0 0-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96a.48.48 0 0 0-.59.22L2.74 8.87a.48.48 0 0 0 .12.61l2.03 1.58c-.05.3-.09.63-.09.94s.02.64.07.94l-2.03 1.58a.49.49 0 0 0-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32a.48.48 0 0 0-.12-.61l-2.01-1.58zM12 15.6A3.6 3.6 0 1 1 12 8.4a3.6 3.6 0 0 1 0 7.2z',
  search: 'M15.5 14h-.79l-.28-.27A6.47 6.47 0 0 0 16 9.5 6.5 6.5 0 1 0 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z',
  info: 'M11 7h2v2h-2zm0 4h2v6h-2zm1-9a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm0 18a8 8 0 1 1 0-16 8 8 0 0 1 0 16z', down: 'M7.41 8.59 12 13.17l4.59-4.58L18 10l-6 6-6-6z',
  play: 'M8 5v14l11-7z', check: 'M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z', close: 'M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z',
  left: 'M15.41 7.41L14 6l-6 6 6 6 1.41-1.41L10.83 12z', right: 'M10 6L8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z', plus: 'M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z',
  clock: 'M11.99 2C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8zm.5-13H11v6l5.25 3.15.75-1.23-4.5-2.67z',
  tune: 'M3 17v2h6v-2H3zM3 5v2h10V5H3zm10 16v-2h8v-2h-8v-2h-2v6h2zM7 9v2H3v2h4v2h2V9H7zm14 4v-2H11v2h10zm-6-4h2V7h4V5h-4V3h-2v6z',
  bookmark: 'M17 3H7a2 2 0 0 0-2 2v16l7-3 7 3V5a2 2 0 0 0-2-2z', person: 'M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z',
  key: 'M12.65 10A5.99 5.99 0 0 0 7 6c-3.31 0-6 2.69-6 6s2.69 6 6 6a5.99 5.99 0 0 0 5.65-4H17v4h4v-4h2v-4H12.65zM7 14c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2z',
  logs: 'M14 17H4v2h10v-2zm6-8H4v2h16V9zM4 15h16v-2H4v2zM4 5v2h16V5H4z', film: 'M18 4l2 4h-3l-2-4h-2l2 4h-3l-2-4H8l2 4H7L5 4H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V4h-4z',
  tv: 'M21 3H3a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h5v2h8v-2h5a2 2 0 0 0 2-2V5a2 2 0 0 0-2-2zm0 14H3V5h18v12z',
  update: 'M21 10.12h-6.78l2.74-2.82c-2.73-2.7-7.15-2.8-9.88-.1-2.73 2.71-2.73 7.08 0 9.79s7.15 2.71 9.88 0C18.32 15.65 19 14.08 19 12.1h2c0 1.98-.88 4.55-2.64 6.29-3.51 3.48-9.21 3.48-12.72 0-3.5-3.47-3.53-9.11-.02-12.58s9.14-3.47 12.65 0L21 3v7.12z',
  copy: 'M16 1H4c-1.1 0-2 .9-2 2v14h2V3h12V1zm3 4H8c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h11c1.1 0 2-.9 2-2V7c0-1.1-.9-2-2-2zm0 16H8V7h11v14z'
};
const ic = (n, sz = 22) => `<svg viewBox="0 0 24 24" width="${sz}" height="${sz}" fill="currentColor" aria-hidden="true"><path d="${IC[n]}"/></svg>`;
const dur = s => { s = Math.round(s || 0); if (!s) return ''; if (s < 60) return s + 's'; const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60); return h ? `${h}h ${m}m` : `${m}m`; };
const store = { get: (k, d) => { try { return JSON.parse(localStorage.getItem('aurora-requests.' + k)) ?? d; } catch { return d; } }, set: (k, v) => localStorage.setItem('aurora-requests.' + k, JSON.stringify(v)) };
const hue = s => { let h = 0; for (const c of String(s)) h = (h * 31 + c.charCodeAt(0)) % 360; return h; };
const gradient = s => `linear-gradient(135deg,hsl(${hue(s)} 55% 38%),hsl(${(hue(s) + 50) % 360} 60% 22%))`;
const fsize = b => b >= 2 ** 40 ? (b / 2 ** 40).toFixed(1) + ' TB' : b >= 2 ** 30 ? (b / 2 ** 30).toFixed(1) + ' GB' : Math.round(b / 2 ** 20) + ' MB';
let me = null, status = {}, navId = 0, afterRender = () => { };
const RQ_HOST = { base: '', app: 'site', reload: () => boot(), settingsHref: t => '#/settings/' + t };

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
    const d = document.createElement('div'); d.textContent = it.label;
    d.onclick = e => { e.stopPropagation(); p.remove(); it.fn(); }; p.appendChild(d);
  });
  host.appendChild(p);
  setTimeout(() => document.addEventListener('click', () => p.remove(), { once: true }), 0);
}
const phArt = (title, poster) => `<div class="ph gen">${artFor(title)}${poster ? `<div class="gtt"><b>${esc(title)}</b></div>` : ''}</div>`;
const imgTag = src => src ? `<img loading="lazy" src="${esc(src)}" alt="" onload="this.classList.add('in')" onerror="this.remove()">` : '';
function row(title, html, href) { return `<div class="rowhead"><h2>${esc(title)}</h2><button class="ib" data-scroll="-1" aria-label="Scroll left">${ic('left')}</button><button class="ib" data-scroll="1" aria-label="Scroll right">${ic('right')}</button>${href ? `<a class="seeall" href="${href}">See All ${ic('right', 18)}</a>` : ''}</div><div class="rowscroll">${html}</div>`; }
const skeleton = () => `<div class="sk" style="height:34px;width:240px;margin:20px 0"></div><div class="grid p">${Array(12).fill('<div class="sk" style="aspect-ratio:2/3"></div>').join('')}</div>`;
const empty = (icon, msg, extra = '') => `<div class="empty"><div class="big">${ic(icon, 40)}</div><div>${msg}</div>${extra}</div>`;
function modal(html) { $('.mbox').className = 'mbox'; $('#mbody').innerHTML = html; $('#modal').hidden = false; }
const closeModal = () => $('#modal').hidden = true;
$('#modal').addEventListener('click', e => { if (e.target.id === 'modal' || e.target.closest('[data-close]')) closeModal(); });
document.addEventListener('keydown', e => {
  if (e.key === 'Escape') { if ($('#bellpanel')) $('#bellpanel').remove(); else if (!$('#modal').hidden) closeModal(); }
  if (e.key === '/' && !/INPUT|TEXTAREA|SELECT/.test(e.target.tagName) && me) { e.preventDefault(); $('#search').focus(); }
});
document.addEventListener('click', e => {
  const sc = e.target.closest('[data-scroll]');
  if (sc) { const r = sc.closest('.rowhead').nextElementSibling; r.scrollBy({ left: +sc.dataset.scroll * r.clientWidth * .8, behavior: 'smooth' }); }
});

/* ---------- start, setup and signing in ---------- */
async function boot() {
  status = await (await fetch('/api/status')).json();
  try { me = await api('/me'); } catch { me = null; }
  RQ.me = me;
  $('#bar').hidden = $('#side').hidden = !me;
  document.body.classList.toggle('in', !!me);
  if (!me) return status.needsSetup ? renderSetup() : renderLogin();
  $('#usermenu').innerHTML = `<span class="av">${esc(me.name.trim().split(/\s+/).map(w => w[0]).join('').slice(0, 2).toUpperCase())}</span><span class="un">${esc(me.name)}</span>${ic('down', 18)}`;
  $('#srvver').textContent = 'Version ' + status.version;
  const link = (r, icon, label) => `<a href="#${r}" data-r="${r}">${ic(icon, 24)}<span>${esc(label)}</span></a>`;
  $('#nav').innerHTML = (reqOn() ? link('/discover', 'explore', 'Discover') + link('/discover/movies', 'film', 'Movies') + link('/discover/tv', 'tv', 'Series') + link('/requests', 'inbox', 'Requests') + link('/issues', 'flag', 'Problems') : '') +
    link('/settings', 'gear', 'Settings');
  $('#bell').hidden = !reqOn();
  rqPoll();
  route();
}
const centerPage = inner => `<div class="panel center rqauth">${$('#wordmark').innerHTML}<p class="rqbrand">Requests</p>${inner}<p class="mut" style="text-align:center;font-size:13px">Aurora Requests v${esc(status.version || '')}</p></div>`;
function renderLogin() {
  document.title = 'Sign in · Aurora Requests';
  $('#app').innerHTML = centerPage(`<h2 style="text-align:center">Sign in</h2><p class="mut" style="text-align:center">Use your Aurora Media Server account.</p>
    <div class="frow"><input id="u" type="text" placeholder="Username" autocomplete="username" style="flex:1" autofocus></div>
    <div class="frow"><input id="p" type="password" placeholder="Password" autocomplete="current-password" style="flex:1"></div>
    <div class="frow"><button id="go" style="flex:1">Sign in</button></div><div id="e" class="err"></div>`);
  const go = async () => { $('#e').textContent = ''; try { await api('/login', 'POST', { name: $('#u').value, password: $('#p').value }); boot(); } catch (e) { $('#e').textContent = e.message; } };
  $('#go').onclick = go; $('#p').onkeydown = e => { if (e.key === 'Enter') go(); }; $('#u').onkeydown = e => { if (e.key === 'Enter') $('#p').focus(); };
}
function renderSetup() {
  document.title = 'Set up · Aurora Requests';
  let how = 'login';
  const paint = () => {
    $('#app').innerHTML = centerPage(`<h2 style="text-align:center">Connect to Aurora Media Server</h2>
      <p class="mut" style="text-align:center">Aurora Requests works with your Aurora Media Server. People sign in here with their Aurora accounts, and it knows what is already in your libraries.</p>
      <div class="frow"><input id="su" type="url" value="${esc(store.get('setupUrl', 'http://localhost:2026'))}" placeholder="Aurora's address, like http://192.168.1.20:2026" style="flex:1"></div>
      <div class="seg rqhow"><a href="#" data-how="login" class="${how === 'login' ? 'on' : ''}">Name and password</a><a href="#" data-how="key" class="${how === 'key' ? 'on' : ''}">Access key</a></div>
      ${how === 'login' ? `<div class="frow"><input id="sn" type="text" placeholder="Aurora administrator's username" autocomplete="username" style="flex:1"></div>
      <div class="frow"><input id="sp" type="password" placeholder="Password" autocomplete="current-password" style="flex:1"></div>`
        : `<div class="frow"><input id="sk" type="text" placeholder="aur_…" autocomplete="off" spellcheck="false" style="flex:1;font-family:ui-monospace,Consolas,monospace"></div>
      <p class="mut" style="font-size:13px">Make one in Aurora under Settings → Access keys.</p>`}
      <div class="frow"><button id="sgo" style="flex:1">Connect</button></div><div id="se" class="err"></div>`);
    $$('[data-how]').forEach(a => a.onclick = e => { e.preventDefault(); store.set('setupUrl', $('#su').value); how = a.dataset.how; paint(); });
    const go = async () => {
      $('#se').textContent = ''; $('#sgo').disabled = true; $('#sgo').textContent = 'Connecting…';
      store.set('setupUrl', $('#su').value);
      const body = { url: $('#su').value }; if (how === 'login') { body.name = $('#sn').value; body.password = $('#sp').value; } else body.key = $('#sk').value;
      try { await api('/setup', 'POST', body); boot(); } catch (e) { $('#se').textContent = e.message; $('#sgo').disabled = false; $('#sgo').textContent = 'Connect'; }
    };
    $('#sgo').onclick = go; $$('#app input').forEach(i => i.onkeydown = e => { if (e.key === 'Enter') go(); });
  };
  paint();
}
$('#msearch').innerHTML = ic('search', 22);
$('#msearch').onclick = () => { $('#bar').classList.add('searching'); $('#search').focus(); };
$('#search').addEventListener('keydown', e => { if (e.key === 'Enter' && $('#search').value.trim()) { location.hash = '/discover/search/' + enc($('#search').value.trim()); $('#search').blur(); } });
$('#search').addEventListener('blur', () => setTimeout(() => { if (!$('#search').value) $('#bar').classList.remove('searching'); }, 200));
$('#usermenu').onclick = e => {
  e.stopPropagation();
  popup($('#usermenu'), [{ label: 'Your profile', fn: () => location.hash = '/settings/profile' }, ...(me.auroraUrl ? [{ label: 'Open Aurora', fn: () => window.open(me.auroraUrl, '_blank', 'noopener') }] : []), '-',
    { label: 'Sign out', fn: async () => { await api('/logout', 'POST'); me = null; boot(); } }], $('#usermenu').parentElement);
  $('.popup').style.cssText = 'right:24px;top:60px;position:fixed';
};

/* ---------- pages ---------- */
async function route() {
  let h = location.hash.slice(1); try { h = decodeURIComponent(h); } catch { } h = h || '/'; const id = ++navId;
  if (h === '/' || h === '') { location.replace(reqOn() ? '#/discover' : '#/settings/profile'); return; }
  const tab = (h.match(/^\/settings(?:\/(\w+))?$/) || [])[1];
  $$('#nav a').forEach(a => a.classList.toggle('on', a.dataset.r === h || (h.startsWith(a.dataset.r + '/') && a.dataset.r !== '/discover') || (h.startsWith(a.dataset.r + '?'))
    || (a.dataset.r === '/discover' && (h === '/discover' || /^\/discover\/(list|search|watchlist)|^\/(movie|tv|person|collection)\//.test(h)))));
  if (innerWidth <= 900) $('#nav a.on')?.scrollIntoView({ inline: 'nearest', block: 'nearest' });
  $('#app').innerHTML = skeleton(); window.scrollTo(0, 0); afterRender = () => { };
  try {
    const html = h.startsWith('/settings') ? await pageSettings(tab) : await rqRoute(h, id);
    if (id !== navId) return;
    if (html != null) $('#app').innerHTML = html;
    afterRender();
  } catch (e) { if (id === navId) $('#app').innerHTML = empty('info', esc(e.message), '<p><button onclick="route()">Try again</button></p>'); }
}
window.addEventListener('hashchange', () => { $('#bar').classList.remove('searching'); if (me) route(); });

const ago = t => { if (!t) return 'never'; const d = Date.now() / 1000 - t; return d < 90 ? 'just now' : d < 5400 ? Math.round(d / 60) + ' minutes ago' : d < 86400 * 2 ? Math.round(d / 3600) + ' hours ago' : Math.round(d / 86400) + ' days ago'; };
const val = id => $(id).value, flash = (el, msg, cls = 'ok') => { el.className = cls; el.textContent = msg; };
const sw = (id, on, label) => `<label class="swrow"><input type="checkbox" class="sw" id="${id}" ${on ? 'checked' : ''}><span>${label}</span></label>`;
const ini = n => n.trim().split(/\s+/).map(w => w[0]).join('').slice(0, 2).toUpperCase();

async function pageSettings(tab) {
  const tabs = me.admin ? [
    ['general', 'General', 'gear', 'How this server reaches Aurora Media Server, its API key and updates.'],
    ['requests', 'Requests', 'inbox', 'Whether people can ask for movies and series, and what Discover shows.'],
    ['services', 'Radarr & Sonarr', 'dl', 'Optional. Send approved requests to Radarr (movies) and Sonarr (series) so they are fetched for you.'],
    ['notify', 'Notifications', 'bell', 'Where news about requests and problems goes: email, Discord, Slack, Telegram and more.'],
    ['access', 'Access & limits', 'shield', 'What each person may ask for, and how much. Aurora administrators can always do everything.'],
    ['activity', 'History', 'logs', 'What happened on this server lately.'],
    ['profile', 'Profile', 'person', 'Your email address for news about your requests.']]
    : [['profile', 'Profile', 'person', 'Your email address for news about your requests.']];
  if (!tab || !tabs.some(t => t[0] === tab)) { location.replace('#/settings/' + tabs[0][0]); return null; }
  const cur = tabs.find(t => t[0] === tab);
  document.title = cur[1] + ' · Settings · Aurora Requests';
  const head = `<div class="admp"><div class="admtop"><span class="admcrumb">Settings</span></div>
    <div class="admpills" role="tablist">${tabs.map(([k, n, i]) => `<a href="#/settings/${k}" class="${k === tab ? 'on' : ''}" ${k === tab ? 'aria-current="page"' : ''}>${ic(i, 16)}<span>${n}</span></a>`).join('')}</div>
    <div class="admbody"><div class="admhead"><span class="hubic" style="--h:300">${ic(cur[2], 26)}</span><div><h1>${cur[1]}</h1><p class="mut">${cur[3]}</p></div></div>`, foot = '</div></div>';

  if (tab === 'profile') {
    afterRender = () => {
      $('#pemgo').onclick = async () => { try { await api('/me/email', 'PUT', { email: val('#pem') }); me.email = val('#pem').trim(); flash($('#pemm'), 'Saved.'); } catch (e) { flash($('#pemm'), e.message, 'err'); } };
      $('#out').onclick = async () => { await api('/logout', 'POST'); me = null; boot(); };
    };
    return head + `<div class="panel flush"><div class="hrow"><span class="av" style="background:${gradient(me.name)}">${esc(ini(me.name))}</span><div class="g"><b>${esc(me.name)}</b><span>${me.admin ? 'Administrator of Aurora' : 'Your Aurora account'}. Change your password in Aurora.</span></div><button class="ghost sm" id="out">Sign out</button></div></div>
      <div class="panel"><h2>Email for news</h2><p class="mut">When this server sends email, you hear here about your requests and the problems you report.</p>
      <div class="frow"><label>Email address</label><input id="pem" type="email" value="${esc(me.email || '')}" placeholder="you@example.com" autocomplete="email"><button id="pemgo">Save</button><span id="pemm"></span></div></div>` + foot;
  }

  if (tab === 'activity') {
    const list = await api('/activity');
    const when = t => new Date(t * 1000).toLocaleString([], { month: 'numeric', day: 'numeric', year: '2-digit', hour: 'numeric', minute: '2-digit' });
    return head + (list.length ? `<div class="panel flush">${list.map(e => `<div class="ev ${e.level}"><i>${ic(e.level === 'alert' ? 'info' : 'check', 20)}</i><div class="g"><b>${esc(e.text)}</b><span>${when(e.at)}${e.detail ? ' · ' + esc(e.detail) : ''}</span></div></div>`).join('')}</div>`
      : '<div class="panel quiet">Nothing yet. Requests, approvals and problems show up here.</div>') + foot;
  }

  if (tab === 'general') {
    const c = await api('/connection');
    afterRender = () => {
      $('#cgo').onclick = async () => {
        const body = { auroraPublic: val('#cpub') };
        if (val('#curl') !== c.auroraUrl || val('#cname') || val('#ckey')) { body.auroraUrl = val('#curl'); body.name = val('#cname'); body.password = val('#cpass'); body.key = val('#ckey'); }
        if (body.auroraUrl !== undefined && !body.name && !body.key) return flash($('#cm'), 'To connect to another address, also enter an administrator\u2019s name and password, or an access key.', 'err');
        flash($('#cm'), 'Saving…', 'mut');
        try { await api('/connection', 'PUT', body); toast('Saved'); route(); } catch (e) { flash($('#cm'), e.message, 'err'); }
      };
      $('#kcopy').onclick = () => { navigator.clipboard?.writeText(c.apiKey).then(() => toast('Copied')).catch(() => toast('Select the key and copy it')); };
      $('#knew').onclick = async () => { if (!confirm('Make a new API key? Aurora Media Server and other programs using the old one stop working until you give them the new one.')) return; await api('/connection/newkey', 'POST'); toast('New key made'); route(); };
      $('#tgo').onclick = async () => { try { await api('/connection', 'PUT', { tmdbKey: val('#tk') }); toast('Saved'); route(); } catch (e) { toast(e.message, { type: 'error' }); } };
      $('#au').onchange = e => api('/connection', 'PUT', { autoUpdate: e.target.checked }).then(() => toast('Saved'));
      $('#ucheck').onclick = async () => {
        flash($('#um'), 'Checking…', 'mut');
        try {
          const r = await api('/update/check');
          if (!r.available) return flash($('#um'), r.waiting ? 'Updates are paused for now.' : 'Aurora Requests is up to date.');
          if (r.manual) return $('#um').innerHTML = `Version ${esc(r.tag)} is available. ${esc(r.manual)}`;
          $('#um').innerHTML = `Version ${esc(r.tag)} is available. <button class="sm" id="uapply">Install it now</button>`;
          $('#uapply').onclick = async () => { flash($('#um'), 'Installing… the page reloads in a moment.', 'mut'); try { await api('/update/apply', 'POST'); setTimeout(() => location.reload(), 8000); } catch (e) { flash($('#um'), e.message, 'err'); } };
        } catch (e) { flash($('#um'), e.message, 'err'); }
      };
    };
    return head + `<div class="panel"><h2>Aurora Media Server</h2>
      <div class="frow"><label>Connection</label>${c.problem ? `<span class="st bad">${ic('close', 14)}${esc(c.problem)}</span>` : `<span class="st ok">${ic('check', 14)}Connected · Aurora ${esc(c.auroraVersion || '')}</span><span class="mut">${c.users} account${c.users === 1 ? '' : 's'}</span>`}</div>
      <div class="frow"><label>Address</label><input id="curl" type="url" value="${esc(c.auroraUrl || '')}" placeholder="http://localhost:2026"></div>
      <div class="frow"><label>Address people open</label><input id="cpub" type="url" value="${esc(c.auroraPublic || '')}" placeholder="Same as above"></div>
      <p class="mut" style="margin:-4px 0 14px">Used for the Play buttons. Set it when people reach Aurora at another address than this server does.</p>
      <details class="recon"><summary>Connect again or somewhere else</summary>
      <div class="frow"><label>Administrator</label><input id="cname" type="text" placeholder="Aurora administrator's username" autocomplete="off"><input id="cpass" type="password" placeholder="Password" autocomplete="new-password"></div>
      <div class="frow"><label>Or an access key</label><input id="ckey" type="text" placeholder="aur_…" autocomplete="off" spellcheck="false"></div></details>
      <div class="frow"><button id="cgo">Save</button><span id="cm"></span></div></div>
      <div class="panel"><h2>This server's API key</h2><p class="mut">To show Discover and Requests inside Aurora's own app, enter this server's address and this key in Aurora under Settings → Aurora Requests. Other programs can use it too. Keep it private.</p>
      <div class="frow"><label>Address</label><code>${esc(location.origin)}</code></div>
      <div class="frow"><label>API key</label><code class="apikey">${esc(c.apiKey)}</code><button class="ghost sm" id="kcopy">${ic('copy', 16)}&nbsp;Copy</button><button class="ghost sm" id="knew">Make a new key</button></div></div>
      <div class="panel"><h2>Posters and details</h2><p class="mut">${c.tmdbBuiltin ? 'This version comes with a TMDb key, so Discover works without one of your own.' : c.tmdbFromAurora ? 'Discover uses the same TMDb key as Aurora Media Server. You only need your own to use a different one.' : 'Discover needs a free TMDb key. Make one at themoviedb.org under Settings → API, or add one to Aurora Media Server.'}</p>
      <div class="frow"><label>Your own TMDb key</label><input id="tk" type="text" value="${esc(c.tmdbKey || '')}" placeholder="${c.tmdbBuiltin ? 'Optional' : 'API key or read access token'}" autocomplete="off" spellcheck="false"><button class="ghost" id="tgo">Save</button></div></div>
      <div class="panel"><h2>Updates</h2><div class="frow"><label>This version</label><b>${esc(c.version)}</b></div>
      <div class="swcol">${sw('au', c.autoUpdate, 'Install updates by itself')}</div><div class="frow"><button class="ghost" id="ucheck">${ic('update', 18)}&nbsp;Check for updates</button><span id="um"></span></div></div>` + foot;
  }
  return adminRequests(tab, head, foot, { sw, val, flash, ago, ini });
}

document.addEventListener('DOMContentLoaded', () => boot());
