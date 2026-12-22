// Made by scripts/legacy-js.sh from requests.js (sha256 4789782b8f40c0a38f30f9d8888badce8d4b32d6a61a7ccd201ac241146fbbf5), for older TV browsers. Do not edit.
"use strict";
var __getOwnPropSymbols = Object.getOwnPropertySymbols;
var __hasOwnProp = Object.prototype.hasOwnProperty;
var __propIsEnum = Object.prototype.propertyIsEnumerable;
var __objRest = (source, exclude) => {
  var target = {};
  for (var prop in source)
    if (__hasOwnProp.call(source, prop) && exclude.indexOf(prop) < 0)
      target[prop] = source[prop];
  if (source != null && __getOwnPropSymbols)
    for (var prop of __getOwnPropSymbols(source)) {
      if (exclude.indexOf(prop) < 0 && __propIsEnum.call(source, prop))
        target[prop] = source[prop];
    }
  return target;
};
var __async = (__this, __arguments, generator) => {
  return new Promise((resolve, reject) => {
    var fulfilled = (value) => {
      try {
        step(generator.next(value));
      } catch (e) {
        reject(e);
      }
    };
    var rejected = (value) => {
      try {
        step(generator.throw(value));
      } catch (e) {
        reject(e);
      }
    };
    var step = (x) => x.done ? resolve(x.value) : Promise.resolve(x.value).then(fulfilled, rejected);
    step((generator = generator.apply(__this, __arguments)).next());
  });
};
Object.assign(IC, {
  explore: "M12 10.9c-.61 0-1.1.49-1.1 1.1s.49 1.1 1.1 1.1c.61 0 1.1-.49 1.1-1.1s-.49-1.1-1.1-1.1zM12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm2.19 12.19L6 18l3.81-8.19L18 6l-3.81 8.19z",
  inbox: "M19 3H4.99c-1.11 0-1.98.89-1.98 2L3 19c0 1.1.88 2 1.99 2H19c1.1 0 2-.9 2-2V5a2 2 0 0 0-2-2zm0 12h-4c0 1.66-1.35 3-3 3s-3-1.34-3-3H4.99V5H19v10z",
  bell: "M12 22c1.1 0 2-.9 2-2h-4c0 1.1.89 2 2 2zm6-6v-5c0-3.07-1.64-5.64-4.5-6.32V4c0-.83-.67-1.5-1.5-1.5s-1.5.67-1.5 1.5v.68C7.63 5.36 6 7.92 6 11v5l-2 2v1h16v-1l-2-2z",
  flag: "M14.4 6L14 4H5v17h2v-7h5.6l.4 2h7V6z",
  dl: "M19 9h-4V3H9v6H5l7 7 7-7zM5 18v2h14v-2H5z",
  hour: "M6 2v6h.01L6 8.01 10 12l-4 4 .01.01H6V22h12v-5.99h-.01L18 16l-4-4 4-3.99-.01-.01H18V2H6z",
  block: "M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zM4 12c0-4.42 3.58-8 8-8 1.85 0 3.55.63 4.9 1.69L5.69 16.9A7.9 7.9 0 0 1 4 12zm8 8c-1.85 0-3.55-.63-4.9-1.69L18.31 7.1A7.9 7.9 0 0 1 20 12c0 4.42-3.58 8-8 8z",
  shield: "M12 1L3 5v6c0 5.55 3.84 10.74 9 12 5.16-1.26 9-6.45 9-12V5l-9-4z",
  send: "M2.01 21L23 12 2.01 3 2 10l15 2-15 2z",
  refresh: "M17.65 6.35A7.958 7.958 0 0 0 12 4c-4.42 0-7.99 3.58-7.99 8s3.57 8 7.99 8c3.73 0 6.84-2.55 7.73-6h-2.08A5.99 5.99 0 0 1 12 18c-3.31 0-6-2.69-6-6s2.69-6 6-6c1.66 0 3.14.69 4.22 1.78L13 11h7V4l-2.35 2.35z",
  chat: "M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2z",
  more: "M6 10c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2zm12 0c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2zm-6 0c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2z",
  mail: "M20 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V6c0-1.1-.9-2-2-2zm0 4l-8 5-8-5V6l8 5 8-5v2z",
  link: "M3.9 12c0-1.71 1.39-3.1 3.1-3.1h4V7H7c-2.76 0-5 2.24-5 5s2.24 5 5 5h4v-1.9H7c-1.71 0-3.1-1.39-3.1-3.1zM8 13h8v-2H8v2zm9-6h-4v1.9h4c1.71 0 3.1 1.39 3.1 3.1s-1.39 3.1-3.1 3.1h-4V17h4c2.76 0 5-2.24 5-5s-2.24-5-5-5z"
});
const PM = { movie: 1, tv: 2, autoMovie: 4, autoTV: 8, issues: 16, viewAll: 32, manage: 64, advanced: 128 };
const rqApi = (path, method, body) => api(RQ_HOST.base + path, method, body);
const can = (bit) => !!RQ.me && !!(RQ.me.admin || RQ.me.perms & bit);
const reqOn = () => !!RQ.me && (RQ.me.admin || !RQ.me.requestsOff && !!(RQ.me.perms & (PM.movie | PM.tv | PM.issues | PM.manage | PM.viewAll)));
const inAurora = () => RQ_HOST.app === "aurora";
function playButton(mediaId, show, cls = "") {
  if (!mediaId && !show) return "";
  const sz = cls ? 16 : 18;
  if (inAurora()) return mediaId ? `<button class="${cls}" data-play="${mediaId}">${ic("play", sz)}Play</button>` : `<button class="${cls}" data-playshow="${esc(show)}">${ic("play", sz)}Play</button>`;
  const a = RQ.me && RQ.me.auroraUrl;
  if (!a) return "";
  return `<a href="${esc(a)}/#/${mediaId ? "item/" + mediaId : "show/" + enc(show)}" target="_blank" rel="noopener"><button class="${cls}">${ic("play", sz)}Play in Aurora</button></a>`;
}
const canReq = (kind) => can(kind === "tv" ? PM.tv : PM.movie);
const RQ = { me: null, count: {}, info: null, infoAt: 0 };
const since = (t) => {
  const d = Date.now() / 1e3 - t;
  if (d < 60) return "just now";
  if (d < 3600) {
    const m = Math.round(d / 60);
    return m + (m === 1 ? " minute ago" : " minutes ago");
  }
  if (d < 86400) {
    const h = Math.round(d / 3600);
    return h + (h === 1 ? " hour ago" : " hours ago");
  }
  const n = Math.round(d / 86400);
  return n === 1 ? "yesterday" : n < 30 ? n + " days ago" : new Date(t * 1e3).toLocaleDateString();
};
const initials = (n) => String(n || "?").trim().split(/\s+/).map((w) => w[0]).join("").slice(0, 2).toUpperCase();
const longDate = (s) => s ? (/* @__PURE__ */ new Date(s + "T12:00:00")).toLocaleDateString(void 0, { year: "numeric", month: "long", day: "numeric" }) : "";
const langName = (c) => {
  try {
    return new Intl.DisplayNames(["en"], { type: "language" }).of(c);
  } catch (e) {
    return c;
  }
};
const money = (n) => n ? "$" + n.toLocaleString("en-US") : "";
const leftTime = (s) => !s ? "" : s < 90 ? "Under 2 minutes left" : s < 5400 ? `About ${Math.round(s / 60)} minutes left` : s < 172800 ? `About ${Math.round(s / 3600)} hours left` : `About ${Math.round(s / 86400)} days left`;
const seasonsText = (n) => !n || !n.length ? "" : n.length === 1 ? "Season " + n[0] : "Seasons " + (n.length > 2 && n[n.length - 1] - n[0] === n.length - 1 ? n[0] + "–" + n[n.length - 1] : n.join(", "));
const ST = { available: ["ok", "check", "On the server"], partial: ["part", "check", "Partly on the server"], requested: ["req", "hour", "Requested"], processing: ["dl", "dl", "On its way"] };
const stPill = (cls, icon, text) => `<span class="st ${cls}">${ic(icon, 14)}${esc(text)}</span>`;
const titleState = (st) => ST[st] ? stPill(...ST[st]) : "";
function reqState(o) {
  const d = o.download;
  switch (o.status) {
    case "pending":
      return stPill("req", "hour", "Waiting for approval");
    case "approved":
      return d ? stPill("dl", "dl", `Downloading · ${d.pct}%`) : stPill("dl", "check", "Approved");
    case "processing":
      return d ? stPill("dl", "dl", `Downloading · ${d.pct}%`) : stPill("dl", "dl", "Being fetched");
    case "partial":
      return d ? stPill("dl", "dl", `Downloading · ${d.pct}%`) : stPill("part", "check", "Partly ready");
    case "available":
      return stPill("ok", "check", "Ready to watch");
    case "declined":
      return stPill("bad", "close", "Declined");
    case "failed":
      return stPill("bad", "info", "Could not be sent");
  }
  return "";
}
function seasonPill(s) {
  if (s.status === "available") return stPill("ok", "check", "On the server");
  if (s.status === "partial") return stPill("part", "check", `${s.have} of ${s.aired || s.episodes} episodes`);
  if (s.status === "requested") return stPill("req", "hour", "Requested");
  if (s.status === "processing") return stPill("dl", "dl", "On its way");
  if (!s.aired) return stPill("off", "clock", s.airDate ? "Coming " + longDate(s.airDate) : "Not out yet");
  return stPill("off", "plus", "Not requested");
}
const MARK = { available: ["ok", "check"], partial: ["part", "check"], requested: ["req", "hour"], processing: ["dl", "dl"] };
function dCard(it) {
  if (it.kind === "person") return personCard(it);
  const m = MARK[it.status], t = esc(it.title);
  const act = it.status ? "" : canReq(it.kind) ? `<button class="req" data-req="${it.kind}:${it.id}" tabindex="-1">${ic("plus", 16)}Request</button>` : "";
  return `<a class="card rq" href="#/${it.kind}/${it.id}"><div class="thumb">${phArt(it.title, true)}${imgTag(it.poster)}<span class="rqtype ${it.kind}">${it.kind === "tv" ? "Series" : "Movie"}</span>${m ? `<span class="rqmark ${m[0]}" title="${ST[it.status][2]}">${ic(m[1], 15)}</span>` : ""}<div class="rqover"><b>${t}</b>${it.year ? `<small>${it.year}</small>` : ""}<p>${esc(it.overview || "")}</p>${act}</div></div><div class="t" title="${t}">${t}</div><div class="s">${it.role ? esc(it.role) : it.year || "&nbsp;"}</div></a>`;
}
const personCard = (it) => `<a class="card person" href="#/person/${it.id}"><div class="face" style="background:${gradient(it.title)}"><span>${esc(initials(it.title))}</span>${it.poster ? `<img loading="lazy" src="${esc(it.poster)}" alt="" onerror="this.remove()">` : ""}</div><div class="t">${esc(it.title)}</div><div class="s">${esc(it.role || "")}</div></a>`;
const reqCard = (o) => `<a class="card w rqc" href="#/${o.kind}/${o.tmdbId}"><div class="thumb">${phArt(o.title)}${imgTag(o.backdrop)}<div class="shade"></div><span class="rqcst">${reqState(o)}</span><div class="cap"><div class="t">${esc(o.title)}</div><div class="s">${[seasonsText(o.seasons), o.user ? "by " + esc(o.user) : ""].filter(Boolean).join(" · ")}</div></div></div></a>`;
const genreTile = (g, kind) => `<a class="rqtile" href="#/discover/${kind}?genre=${g.id}" style="--h:${hue(g.name)}">${g.backdrop ? `<img loading="lazy" src="${esc(g.backdrop)}" alt="" onerror="this.remove()">` : artFor(g.name)}<b>${esc(g.name)}</b></a>`;
const logoTile = (c, href) => `<a class="rqlogo" href="#/discover/${href}${c.id}" title="${esc(c.name)}">${c.logo ? `<img loading="lazy" src="${esc(c.logo)}" alt="${esc(c.name)}" onerror="this.remove()">` : ""}<span>${esc(c.name)}</span></a>`;
const skelCards = (n) => Array(n).fill('<div class="card"><div class="sk" style="aspect-ratio:2/3;border-radius:12px"></div></div>').join("");
document.addEventListener("click", (e) => {
  const b = e.target.closest("[data-req]");
  if (b) {
    e.preventDefault();
    e.stopPropagation();
    const [k, id] = b.dataset.req.split(":");
    openRequest(k, +id).catch((x) => toast(x.message, { type: "error" }));
    return;
  }
  const r = e.target.closest("[data-report]");
  if (r) {
    e.preventDefault();
    openReport({ mediaId: +r.dataset.report });
  }
}, true);
function rqInfo(fresh) {
  return __async(this, null, function* () {
    if (!RQ.info || fresh || Date.now() - RQ.infoAt > 6e4) {
      RQ.info = yield rqApi("/requests/quota");
      RQ.infoAt = Date.now();
    }
    return RQ.info;
  });
}
let rqTimer = 0;
function rqPoll() {
  return __async(this, null, function* () {
    clearTimeout(rqTimer);
    if (!me || !reqOn()) return;
    try {
      RQ.count = yield rqApi("/requests/count");
      paintBadges();
    } catch (e) {
    }
    rqTimer = setTimeout(rqPoll, 6e4);
  });
}
document.addEventListener("visibilitychange", () => {
  if (!document.hidden && me) rqPoll();
});
function paintBadges() {
  var _a;
  const c = RQ.count || {}, n = (c.pending || 0) + (c.issues || 0), a = $('#nav a[data-r="/requests"]');
  if (a) {
    (_a = $(".nb", a)) == null ? void 0 : _a.remove();
    if (n) a.insertAdjacentHTML("beforeend", `<i class="nb" title="${c.pending || 0} waiting for approval, ${c.issues || 0} open problems">${n > 99 ? "99+" : n}</i>`);
  }
  const b = $("#bell");
  if (b) {
    b.innerHTML = ic("bell", 22) + (c.notices ? `<i>${c.notices > 99 ? "99+" : c.notices}</i>` : "");
    b.setAttribute("aria-label", c.notices ? `Notifications, ${c.notices} new` : "Notifications");
  }
}
const NICON = { request: "inbox", auto: "check", approved: "check", declined: "close", available: "play", failed: "info", issue: "flag", comment: "chat", resolved: "check" };
$("#bell").onclick = (e) => __async(this, null, function* () {
  e.stopPropagation();
  if ($("#bellpanel")) return $("#bellpanel").remove();
  const p = document.createElement("div");
  p.id = "bellpanel";
  p.innerHTML = '<div class="bphead"><b>Notifications</b></div><div class="bplist"><div class="sk" style="height:60px;margin:10px"></div></div>';
  document.body.append(p);
  p.addEventListener("click", (ev) => ev.stopPropagation());
  setTimeout(() => document.addEventListener("click", () => p.remove(), { once: true }), 0);
  try {
    const list = yield rqApi("/notices");
    $(".bplist", p).innerHTML = list.length ? list.map((n) => `<a href="${esc(n.link || "#/requests")}" class="nt ${n.seen ? "" : "new"}">${n.image ? `<img src="${esc(n.image)}" alt="" onerror="this.remove()">` : `<i>${ic(NICON[n.kind] || "info", 20)}</i>`}<span><span>${esc(n.text)}</span><small>${since(n.at)}</small></span></a>`).join("") : `<div class="bpnone">${ic("bell", 30)}<span>Nothing new. News about your requests and problems shows up here.</span></div>`;
    if (list.length) $(".bphead", p).insertAdjacentHTML("beforeend", '<button class="ghost sm" id="bpclear">Clear all</button>');
    $$(".nt", p).forEach((a) => a.onclick = () => p.remove());
    if ($("#bpclear")) $("#bpclear").onclick = () => __async(this, null, function* () {
      yield rqApi("/notices", "DELETE");
      p.remove();
    });
    if (list.some((n) => !n.seen)) {
      yield rqApi("/notices/seen", "POST");
      RQ.count.notices = 0;
      paintBadges();
    }
  } catch (x) {
    $(".bplist", p).innerHTML = `<div class="bpnone">${esc(x.message)}</div>`;
  }
});
window.addEventListener("hashchange", () => {
  var _a;
  return (_a = $("#bellpanel")) == null ? void 0 : _a.remove();
});
let dqFocus = false;
function rqRoute(h, nid) {
  return __async(this, null, function* () {
    let m;
    if (m = h.match(/^\/discover\/search\/(.+)$/)) return pageFind(m[1], nid);
    const [path, qs] = h.split("?"), qp = new URLSearchParams(qs || "");
    if (/^\/(movie|tv|person|collection)\//.test(path)) $$("#nav a").forEach((a) => a.classList.toggle("on", a.dataset.r === "/discover"));
    if (path === "/discover") return pageDiscover(nid);
    if (m = path.match(/^\/discover\/(movies|tv)$/)) return pageBrowse(m[1] === "tv" ? "tv" : "movie", qp, nid);
    if (m = path.match(/^\/discover\/list\/(\w+)$/)) return pageList(m[1], nid);
    if (path === "/discover/watchlist") return pageWatchlist();
    if (m = path.match(/^\/(movie|tv)\/(\d+)$/)) return pageTitle(m[1], +m[2]);
    if (m = path.match(/^\/person\/(\d+)$/)) return pagePerson(+m[1]);
    if (m = path.match(/^\/collection\/(\d+)$/)) return pageCollection(+m[1]);
    if (m = path.match(/^\/requests(?:\/(\w+))?$/)) return pageRequests(m[1] || "all", nid);
    if (m = path.match(/^\/issues\/(\d+)$/)) return pageIssue(+m[1]);
    if (m = path.match(/^\/issues(?:\/(\w+))?$/)) return pageIssues(m[1] || "open", nid);
    return empty("search", "Page not found");
  });
}
function dHead(cur, q = "") {
  return `<div class="rqhead"><h1>Discover</h1><div class="seg">${[["", "Discover"], ["/movies", "Movies"], ["/tv", "Series"], ["/watchlist", "Watchlist"]].map(([p, t]) => `<a href="#/discover${p}" class="${cur === p ? "on" : ""}">${t}</a>`).join("")}</div><span class="sp"></span><label class="rqfind">${ic("search", 20)}<input id="dq" type="search" value="${esc(q)}" placeholder="Find a movie or show to request" autocomplete="off" spellcheck="false" aria-label="Find a movie or show to request"></label></div>`;
}
let dqT = 0;
function wireFind() {
  const q = $("#dq");
  if (!q) return;
  const go = () => {
    const v = q.value.trim();
    if (!v) return;
    dqFocus = document.activeElement === q;
    const h = "#/discover/search/" + enc(v);
    location.hash.startsWith("#/discover/search/") ? location.replace(h) : location.hash = h;
  };
  q.oninput = () => {
    clearTimeout(dqT);
    dqT = setTimeout(go, 650);
  };
  q.onkeydown = (e) => {
    if (e.key === "Enter") {
      clearTimeout(dqT);
      go();
    }
  };
  if (dqFocus) {
    dqFocus = false;
    q.focus();
    q.setSelectionRange(q.value.length, q.value.length);
  }
}
const ROWS = [
  ["watchlist", "Your watchlist", "/watchlist", "#/discover/watchlist"],
  ["requests", "Recent requests", "", "#/requests"],
  ["trending", "Trending this week", "/discover/list/trending", "#/discover/list/trending"],
  ["movies", "Popular movies", "/discover/list/movies", "#/discover/movies"],
  ["genres", "Movie genres", "", ""],
  ["upcoming", "Coming soon to cinemas", "/discover/list/upcoming", "#/discover/list/upcoming"],
  ["studios", "Studios", "", ""],
  ["tv", "Popular series", "/discover/list/tv", "#/discover/tv"],
  ["tvgenres", "Series genres", "", ""],
  ["tvupcoming", "New series coming soon", "/discover/list/tvupcoming", "#/discover/list/tvupcoming"],
  ["networks", "Networks", "", ""]
];
function pageDiscover(nid) {
  return __async(this, null, function* () {
    document.title = "Discover · Aurora";
    const info = yield rqInfo(), hidden = new Set(info.hiddenRows || []);
    const rows = ROWS.filter((r) => !hidden.has(r[0]));
    afterRender = () => {
      wireFind();
      rows.forEach((r) => fillRow(r[0], r[2], nid));
    };
    return dHead("") + `<p class="rqsub">Find something new. If it is not on the server yet, ask for it.</p><div id="dnote"></div>` + rows.map(([k, t, , href]) => `<section class="drow" data-row="${k}">${row(t, k === "requests" ? "" : skelCards(8), href)}</section>`).join("");
  });
}
function fillRow(k, src, nid) {
  return __async(this, null, function* () {
    const sec = $(`.drow[data-row="${k}"]`);
    if (!sec) return;
    try {
      let html = "";
      if (src) html = (yield rqApi(src)).items.map(dCard).join("");
      else if (k === "requests") html = (yield rqApi("/requests?sort=new")).items.slice(0, 12).map(reqCard).join("");
      else if (k === "genres" || k === "tvgenres") {
        const tv = k === "tvgenres";
        html = (yield rqApi("/discover/genres?kind=" + (tv ? "tv" : "movie"))).map((g) => genreTile(g, tv ? "tv" : "movies")).join("");
      } else {
        const st = k === "studios";
        html = (yield rqApi("/discover/companies?kind=" + (st ? "studio" : "network"))).map((c) => logoTile(c, st ? "movies?studio=" : "tv?network=")).join("");
      }
      if (nid !== navId) return;
      if (!html) return sec.remove();
      $(".rowscroll", sec).innerHTML = html;
    } catch (e) {
      if (nid !== navId) return;
      sec.remove();
      const n = $("#dnote");
      if (n && !n.innerHTML) n.innerHTML = `<div class="note warn">${esc(e.message)}</div>`;
    }
  });
}
function gridLoader(url, nid, emptyMsg) {
  let page = 0, pages = 1, busy = false;
  const seen = /* @__PURE__ */ new Set();
  const more = () => __async(this, null, function* () {
    var _a;
    if (busy || page >= pages || nid !== navId) return;
    busy = true;
    try {
      const r = yield rqApi(url + (url.includes("?") ? "&" : "?") + "page=" + (page + 1));
      if (nid !== navId) return;
      page = r.page || page + 1;
      pages = r.pages || 0;
      const fresh = r.items.filter((it) => {
        const k = it.kind + it.id;
        if (seen.has(k)) return false;
        seen.add(k);
        return true;
      });
      $("#dgrid").insertAdjacentHTML("beforeend", fresh.map(dCard).join(""));
      if (!seen.size) $("#dgrid").outerHTML = empty("search", emptyMsg || "Nothing here.");
    } catch (e) {
      (_a = $("#dgmore")) == null ? void 0 : _a.insertAdjacentHTML("beforebegin", `<div class="note bad">${esc(e.message)}</div>`);
      pages = 0;
    }
    busy = false;
    if ($("#dgmore")) $("#dgmore").hidden = page >= pages;
  });
  return () => {
    more();
    $("#dgmore").onclick = more;
    const io = new IntersectionObserver((es) => {
      if (es.some((x) => x.isIntersecting)) more();
    }, { rootMargin: "600px" });
    io.observe($("#dgmore"));
  };
}
const gridShell = () => `<div class="grid p dgrid" id="dgrid"></div><div class="dmore"><button class="ghost" id="dgmore">Show more</button></div>`;
const LISTS = { trending: "Trending this week", movies: "Popular movies", upcoming: "Coming soon to cinemas", tv: "Popular series", tvupcoming: "New series coming soon", toprated: "Top rated movies", tvtoprated: "Top rated series" };
function pageList(name, nid) {
  return __async(this, null, function* () {
    if (!LISTS[name]) return empty("search", "Page not found");
    document.title = LISTS[name] + " · Aurora";
    const load = gridLoader("/discover/list/" + name, nid);
    afterRender = () => {
      wireFind();
      load();
    };
    return dHead("") + `<div class="toolbar"><h1>${LISTS[name]}</h1></div>` + gridShell();
  });
}
const SORTS = [["popular", "Most popular"], ["rating", "Best rated"], ["newest", "Newest"], ["oldest", "Oldest"], ["title", "Title A–Z"]];
function pageBrowse(kind, qp, nid) {
  return __async(this, null, function* () {
    const tv = kind === "tv", word = tv ? "Series" : "Movies";
    document.title = word + " · Discover · Aurora";
    const [genres, comps] = yield Promise.all([rqApi("/discover/genres?kind=" + kind).catch(() => []), qp.get("studio") || qp.get("network") ? rqApi("/discover/companies?kind=" + (tv ? "network" : "studio")).catch(() => []) : []]);
    const sort = qp.get("sort") || "popular", genre = qp.get("genre") || "", comp = qp.get(tv ? "network" : "studio") || "", year = qp.get("year") || "";
    const cname = (comps.find((c) => String(c.id) === comp) || {}).name, gname = (genres.find((g) => String(g.id) === genre) || {}).name;
    const q = new URLSearchParams({ kind, sort });
    if (genre) q.set("genre", genre);
    if (comp) q.set(tv ? "network" : "studio", comp);
    if (/^\d{4}$/.test(year)) q.set("year", year);
    const load = gridLoader("/discover/browse?" + q, nid);
    const nav = (patch) => {
      const n = new URLSearchParams(qp);
      Object.entries(patch).forEach(([k, v]) => v ? n.set(k, v) : n.delete(k));
      location.hash = `/discover/${tv ? "tv" : "movies"}` + (n.toString() ? "?" + n : "");
    };
    afterRender = () => {
      wireFind();
      load();
      $("#fgenre").onchange = (e) => nav({ genre: e.target.value });
      $("#fsort").onchange = (e) => nav({ sort: e.target.value === "popular" ? "" : e.target.value });
      $("#fyear").onchange = (e) => nav({ year: e.target.value });
      if ($("#fcomp")) $("#fcomp").onclick = () => nav({ studio: "", network: "" });
    };
    const thisYear = (/* @__PURE__ */ new Date()).getFullYear();
    return dHead(tv ? "/tv" : "/movies") + `<div class="toolbar dfilter"><h1>${esc([gname, cname].filter(Boolean).join(" · ") || (tv ? "Series" : "Movies"))}</h1>
    ${cname ? `<button class="ghost sm" id="fcomp" title="Show everything">${esc(cname)}&nbsp;${ic("close", 16)}</button>` : ""}<span class="sp"></span>
    <select id="fgenre" aria-label="Genre"><option value="">All genres</option>${genres.map((g) => `<option value="${g.id}" ${String(g.id) === genre ? "selected" : ""}>${esc(g.name)}</option>`).join("")}</select>
    <select id="fyear" aria-label="Year"><option value="">Any year</option>${Array.from({ length: 70 }, (_, i) => thisYear + 1 - i).map((y) => `<option ${String(y) === year ? "selected" : ""}>${y}</option>`).join("")}</select>
    <select id="fsort" aria-label="Sort">${SORTS.map(([v, t]) => `<option value="${v}" ${v === sort ? "selected" : ""}>${t}</option>`).join("")}</select></div>` + gridShell();
  });
}
function pageFind(q, nid) {
  return __async(this, null, function* () {
    document.title = q + " · Discover · Aurora";
    const load = gridLoader("/discover/search?q=" + enc(q), nid, `TMDb knows nothing called “${esc(q)}”.`);
    afterRender = () => {
      wireFind();
      load();
    };
    return dHead("", q) + `<div class="toolbar"><h1>Results for “${esc(q)}”</h1></div>` + gridShell();
  });
}
function pageWatchlist() {
  return __async(this, null, function* () {
    document.title = "Watchlist · Aurora";
    const r = yield rqApi("/watchlist");
    afterRender = wireFind;
    return dHead("/watchlist") + `<div class="toolbar"><h1>Your watchlist</h1><span class="mut">${r.items.length || ""}</span></div>` + (r.items.length ? `<div class="grid p dgrid">${r.items.map(dCard).join("")}</div>` : empty("bookmark", "Your watchlist is empty.", '<p class="mut">Keep an eye on a movie or series: open it and choose Watchlist.</p>'));
  });
}
function rqSearchRow(q, found) {
  const id = "rqs" + Date.now();
  setTimeout(() => __async(this, null, function* () {
    const el = $("#" + id);
    if (!el) return;
    try {
      const r = yield rqApi("/discover/search?q=" + enc(q));
      const items = r.items.filter((i) => i.kind !== "person" && i.status !== "available");
      el.innerHTML = items.length ? row(found ? "Not on the server? Request it" : `Nothing on the server matches “${q}”. Request it?`, items.map(dCard).join(""), "#/discover/search/" + enc(q)) : found ? "" : empty("search", `Nothing matches “${esc(q)}”.`);
    } catch (e) {
      el.innerHTML = found ? "" : empty("search", `Nothing matches “${esc(q)}”.`);
    }
  }), 0);
  return `<section class="drow" id="${id}"></section>`;
}
function pageTitle(kind, id) {
  return __async(this, null, function* () {
    const d = yield rqApi(`/discover/${kind}/${id}`), x = d.extras || {}, tv = kind === "tv";
    document.title = d.title + " · Aurora";
    const open = tv ? (d.seasons || []).filter((s) => (!s.status || s.status === "partial") && !s.asked) : [];
    const askable = (tv ? open.length > 0 : !d.status) && (!x.blocked || can(PM.manage)) && canReq(kind);
    const mine = (x.requests || []).filter((o) => o.userId === RQ.me.id && ["pending", "approved", "processing", "failed"].includes(o.status));
    const play = tv ? d.show ? playButton(0, d.show) + (inAurora() ? `<a href="#/show/${enc(d.show)}"><button class="ghost">Episodes</button></a>` : "") : "" : playButton(d.mediaId);
    const meta = [d.cert, d.year, tv ? d.runtime ? d.runtime + " min" : "" : d.runtime ? dur(d.runtime * 60) : "", (d.genres || []).map((g) => g.name).slice(0, 3).join(", ")].filter(Boolean);
    const facts = tv ? [
      ["Status", d.release],
      ["First aired", longDate(d.date)],
      ["Next episode", d.next ? longDate(d.next.air_date) : ""],
      ["Network", (d.networks || []).map((n) => n.name).join(", ")],
      ["Original language", langName(d.language)],
      ["Seasons", d.seasonCount ? `${d.seasonCount} (${d.episodeCount} episodes)` : ""],
      ["On your server", d.have ? `${d.have} episode${d.have === 1 ? "" : "s"}` : ""]
    ] : [
      ["Status", d.release],
      ["Release date", longDate(d.date)],
      ["Runtime", d.runtime ? dur(d.runtime * 60) : ""],
      ["Original language", langName(d.language)],
      ["Studios", (d.studios || []).map((s) => s.name).join(", ")],
      ["Budget", money(d.budget)],
      ["Box office", money(d.revenue)]
    ];
    const crew = tv ? (d.createdBy || []).map((c) => ({ id: c.id, title: c.name, role: "Creator" })) : (d.crew || []).slice(0, 6);
    const reqLine = (x.requests || []).filter((o) => o.status !== "available").slice(0, 3).map((o) => `<div class="treq">${reqState(o)}<span>${o.userId === RQ.me.id ? "You" : esc(o.user)} asked ${since(o.created)}${o.seasons.length ? " · " + seasonsText(o.seasons) : ""}</span></div>`).join("");
    afterRender = () => {
      if ($("#t-req")) $("#t-req").onclick = () => openRequest(kind, id, d).catch((e) => toast(e.message, { type: "error" }));
      if ($("#t-trailer")) $("#t-trailer").onclick = () => {
        modal(`<div class="trailer"><iframe src="https://www.youtube-nocookie.com/embed/${esc(d.trailer)}?autoplay=1&rel=0" title="Trailer" allow="autoplay; encrypted-media; picture-in-picture; fullscreen" allowfullscreen></iframe></div><div class="frow" style="justify-content:flex-end;margin:12px 0 0"><button class="ghost" data-close>Close</button></div>`);
        $(".mbox").classList.add("wide");
      };
      $("#t-watch").onclick = () => __async(this, null, function* () {
        const on = !x.watchlist;
        yield rqApi("/watchlist", on ? "PUT" : "DELETE", { kind, id, title: d.title, year: d.year, poster: (d.poster || "").replace("/w500/", "/w342/") });
        x.watchlist = on;
        $("#t-watch").classList.toggle("on", on);
        $("#t-watch").innerHTML = `${ic(on ? "check" : "bookmark", 18)}${on ? "On your watchlist" : "Watchlist"}`;
        toast(on ? "Added to your watchlist" : "Removed from your watchlist");
      });
      if ($("#t-report")) $("#t-report").onclick = () => openReport({ kind, tmdbId: id, d });
      if ($("#t-manage")) $("#t-manage").onclick = () => manageTitle(kind, id, d);
      if ($("#t-cancel")) $("#t-cancel").onclick = () => __async(this, null, function* () {
        if (!confirm("Cancel your request?")) return;
        yield rqApi("/requests/" + mine[0].id, "DELETE");
        toast("Request cancelled");
        rqPoll();
        route();
      });
      $$(".seasons [data-sn]").forEach((r) => r.onclick = () => toggleSeason(r, id));
      $$(".seasons [data-sn]").forEach((r) => r.onkeydown = (e) => {
        if (e.key === "Enter") r.click();
      });
    };
    return `<div class="tp"><div class="bdart">${d.backdrop ? `<img src="${esc(d.backdrop)}" alt="" onload="this.classList.add('in')" onerror="this.remove()">` : ""}${d.backdrop ? "" : artFor(d.title)}</div><div class="in">
    <div class="pic">${phArt(d.title, true)}${imgTag(d.poster)}</div>
    <div class="info">${titleState(d.status)}${x.blocked ? stPill("bad", "block", "Blocked from requests") : ""}<h1>${esc(d.title)}${d.year ? ` <small>(${d.year})</small>` : ""}</h1>
    <div class="meta">${meta.map(esc).join("<i></i>")}</div>
    <div class="acts">${play}${askable ? `<button class="req" id="t-req">${ic("plus", 18)}${d.status === "partial" || d.status === "available" ? "Request more" : "Request"}</button>` : ""}
    ${mine.length && mine[0].status === "pending" && !askable ? `<button class="ghost" id="t-cancel">${ic("close", 18)}Cancel request</button>` : ""}
    ${d.trailer ? `<button class="ghost" id="t-trailer">${ic("play", 18)}Trailer</button>` : ""}
    <button class="ghost ${x.watchlist ? "on" : ""}" id="t-watch">${ic(x.watchlist ? "check" : "bookmark", 18)}${x.watchlist ? "On your watchlist" : "Watchlist"}</button>
    ${can(PM.issues) && (d.status === "available" || d.status === "partial") ? `<button class="ghost" id="t-report">${ic("flag", 18)}Report a problem</button>` : ""}
    ${can(PM.manage) ? `<button class="ghost" id="t-manage" aria-label="Manage" title="Manage">${ic("gear", 18)}</button>` : ""}</div>${reqLine ? `<div class="treqs">${reqLine}</div>` : ""}</div></div></div>
    <div class="tpbody"><div>
      ${d.tagline ? `<p class="tagline">${esc(d.tagline)}</p>` : ""}<h2>Overview</h2><p class="ov">${esc(d.overview || "TMDb has no description for this yet.")}</p>
      ${crew.length ? `<div class="crew">${crew.map((c) => `<a href="#/person/${c.id}"><b>${esc(c.title)}</b><span>${esc(c.role)}</span></a>`).join("")}</div>` : ""}
      ${d.collection ? `<a class="colban" href="#/collection/${d.collection.id}">${d.collection.backdrop ? `<img src="${esc(d.collection.backdrop)}" alt="" onerror="this.remove()">` : ""}<span><small>Part of</small><b>${esc(d.collection.name)}</b></span><span class="go">See the collection ${ic("right", 18)}</span></a>` : ""}
      ${tv ? `<h2>Seasons</h2><div class="seasons">${(d.seasons || []).map((s) => `<div class="sea"><div class="sr" data-sn="${s.number}" tabindex="0" role="button" aria-expanded="false"><span class="sn">${esc(s.name || "Season " + s.number)}</span><span class="se">${s.episodes} episode${s.episodes === 1 ? "" : "s"}${s.airDate ? " · " + s.airDate.slice(0, 4) : ""}</span>${seasonPill(s)}<span class="chv">${ic("down", 22)}</span></div><div class="eps" hidden></div></div>`).join("") || '<div class="sea"><div class="sr"><span class="se">TMDb lists no seasons yet.</span></div></div>'}</div>` : ""}
    </div>
    <aside class="facts"><div class="score"><div><b>${d.rating ? Math.round(d.rating * 10) + "%" : "–"}</b><span>TMDb score</span></div><div><b>${d.votes >= 1e3 ? (d.votes / 1e3).toFixed(1) + "k" : d.votes || "–"}</b><span>votes</span></div></div>
      <dl>${facts.filter((f) => f[1]).map(([k, v]) => `<div><dt>${k}</dt><dd>${esc(v)}</dd></div>`).join("")}</dl>
      <div class="ext">${d.imdb ? `<a href="https://www.imdb.com/title/${esc(d.imdb)}/" target="_blank" rel="noopener">IMDb ${ic("link", 16)}</a>` : ""}<a href="https://www.themoviedb.org/${kind}/${id}" target="_blank" rel="noopener">TMDb ${ic("link", 16)}</a></div></aside></div>
    ${d.cast && d.cast.length ? row("Cast", d.cast.map(personCard).join("")).replace("rowscroll", "rowscroll castrow") : ""}
    ${(d.recommendations || []).length ? row("More like this", d.recommendations.map(dCard).join("")) : (d.similar || []).length ? row("Similar", d.similar.map(dCard).join("")) : ""}`;
  });
}
function toggleSeason(r, id) {
  return __async(this, null, function* () {
    const box = r.nextElementSibling, open = box.hidden;
    box.hidden = !open;
    r.setAttribute("aria-expanded", open);
    r.classList.toggle("open", open);
    if (!open || box.dataset.done) return;
    box.innerHTML = '<div class="sk" style="height:60px;margin:10px 16px"></div>';
    try {
      const eps = yield rqApi(`/discover/tv/${id}/season/${r.dataset.sn}`);
      box.dataset.done = 1;
      box.innerHTML = eps.length ? eps.map((e) => `<div class="ep"><div class="still">${e.still ? `<img loading="lazy" src="${esc(e.still)}" alt="" onerror="this.remove()">` : ""}</div><div class="g"><b>${e.number}. ${esc(e.name)}</b><span class="mut">${[e.airDate ? longDate(e.airDate) : "", e.runtime ? e.runtime + " min" : ""].filter(Boolean).join(" · ")}</span><p>${esc(e.overview || "")}</p></div>${e.mediaId ? playButton(e.mediaId, "", "sm") : ""}</div>`).join("") : '<p class="mut" style="padding:12px 18px">No episodes listed yet.</p>';
    } catch (e) {
      box.innerHTML = `<p class="err" style="padding:12px 18px">${esc(e.message)}</p>`;
    }
  });
}
function pagePerson(id) {
  return __async(this, null, function* () {
    const p = yield rqApi("/discover/person/" + id);
    document.title = p.name + " · Aurora";
    const bits = [p.department, p.birthday ? "Born " + longDate(p.birthday) + (p.place ? " in " + p.place : "") : "", p.deathday ? "Died " + longDate(p.deathday) : ""].filter(Boolean);
    afterRender = () => {
      if ($("#pbmore")) $("#pbmore").onclick = () => {
        $(".pbio").classList.add("all");
        $("#pbmore").remove();
      };
    };
    return `<div class="phead"><div class="pface" style="background:${gradient(p.name)}"><span>${esc(initials(p.name))}</span>${p.photo ? `<img src="${esc(p.photo)}" alt="" onerror="this.remove()">` : ""}</div>
    <div><h1>${esc(p.name)}</h1><p class="mut">${bits.map(esc).join(" · ")}</p>${p.bio ? `<div class="pbio">${esc(p.bio).split(/\n+/).map((t) => `<p>${t}</p>`).join("")}</div>${p.bio.length > 600 ? '<button class="ghost sm" id="pbmore">Read more</button>' : ""}` : ""}</div></div>
    ${p.cast.length ? `<div class="toolbar"><h2>Appears in</h2><span class="mut">${p.cast.length}</span></div><div class="grid p dgrid">${p.cast.map(dCard).join("")}</div>` : ""}
    ${p.crew.length ? `<div class="toolbar"><h2>Behind the camera</h2><span class="mut">${p.crew.length}</span></div><div class="grid p dgrid">${p.crew.map(dCard).join("")}</div>` : ""}`;
  });
}
function pageCollection(id) {
  return __async(this, null, function* () {
    const c = yield rqApi("/discover/collection/" + id);
    document.title = c.name + " · Aurora";
    const missing = c.parts.filter((p) => !p.status);
    afterRender = () => {
      if ($("#c-all")) $("#c-all").onclick = () => __async(this, null, function* () {
        if (!confirm(`Request ${missing.length} movie${missing.length === 1 ? "" : "s"} from ${c.name}?`)) return;
        let ok = 0, last = "";
        for (const p of missing) {
          try {
            yield rqApi("/requests", "POST", { kind: "movie", tmdbId: p.id });
            ok++;
          } catch (e) {
            last = e.message;
          }
        }
        toast(ok ? `${ok} requested` + (last ? ` · ${last}` : "") : last, { type: ok ? "" : "error" });
        rqPoll();
        route();
      });
    };
    return `<div class="tp short"><div class="bdart">${c.backdrop ? `<img src="${esc(c.backdrop)}" alt="" onload="this.classList.add('in')" onerror="this.remove()">` : artFor(c.name)}</div><div class="in">
    <div class="pic">${phArt(c.name, true)}${imgTag(c.poster)}</div><div class="info"><h1>${esc(c.name)}</h1><div class="meta"><span>${c.parts.length} movies</span><i></i><span>${c.parts.filter((p) => p.status === "available").length} on the server</span></div>
    <p class="ov">${esc(c.overview || "")}</p>${missing.length && canReq("movie") ? `<div class="acts"><button class="req" id="c-all">${ic("plus", 18)}Request the ${missing.length} missing</button></div>` : ""}</div></div></div>
    <div class="grid p dgrid" style="margin-top:24px">${c.parts.map(dCard).join("")}</div>`;
  });
}
function openRequest(kind, id, d) {
  return __async(this, null, function* () {
    const tv = kind === "tv";
    if (!d) d = yield rqApi(`/discover/${kind}/${id}`);
    const [info, opts] = yield Promise.all([rqInfo(true), can(PM.advanced) || can(PM.manage) ? rqApi("/requests/options?kind=" + kind).catch(() => []) : []]);
    const q = tv ? info.tv : info.movie, whole = tv && info.wholeSeries;
    const seasons = tv ? d.seasons || [] : [], openS = (s) => (!s.status || s.status === "partial") && !s.asked;
    const avail = seasons.filter(openS);
    const quota = q.limit ? `<div class="quota ${q.left === 0 ? "out" : ""}">${ic("info", 20)}<span><b>${q.left} of ${q.limit}</b> ${tv ? "season" : "movie"} requests left for the next ${q.days} days</span><span class="qb"><i style="width:${Math.round(100 * q.left / q.limit)}%"></i></span></div>` : "";
    const adv = opts.length ? `<div class="adv"><h3>${ic("tune", 16)}Where it goes</h3><div class="g3"><label>Server<select id="rqsv">${opts.map((o) => `<option value="${esc(o.id)}" ${o.default ? "selected" : ""}>${esc(o.name)}${o.default ? " (default)" : ""}</option>`).join("")}</select></label>
    <label>Quality<select id="rqpf"></select></label><label>Folder<select id="rqrt"></select></label></div><p class="mut" id="rqadvm" style="margin:8px 0 0"></p></div>` : "";
    modal(`<div class="top"><div class="bdart">${d.backdrop ? `<img src="${esc(d.backdrop)}" alt="" onerror="this.remove()">` : artFor(d.title)}</div><div class="pp">${phArt(d.title, true)}${imgTag((d.poster || "").replace("/w500/", "/w342/"))}</div><div><small>${tv ? "Request series" : "Request movie"}</small><h2>${esc(d.title)}${d.year ? ` <span class="mut">(${d.year})</span>` : ""}</h2></div></div>
    <div class="mid">${tv ? `<div class="stable"><div><input type="checkbox" id="rqall" aria-label="All seasons" ${whole ? "checked disabled" : ""}><span>Season</span><span>Episodes</span><span>Status</span></div>
      ${seasons.map((s) => `<label class="${openS(s) ? "" : "dis"}"><input type="checkbox" data-s="${s.number}" ${openS(s) ? whole || avail.length === 1 ? "checked" : "" : "disabled"} ${whole ? "disabled" : ""}><span>${esc(s.name || "Season " + s.number)}</span><span>${s.episodes}</span><span>${seasonPill(s)}</span></label>`).join("")}</div>
      ${whole ? '<p class="mut" style="margin:10px 0 0">This server takes whole series only, so every missing season is included.</p>' : ""}` : `<p class="ov" style="margin:6px 0 0">${esc((d.overview || "").slice(0, 320))}${(d.overview || "").length > 320 ? "…" : ""}</p>`}
    ${quota}${adv}<p class="err" id="rqerr"></p></div>
    <div class="foot"><span class="mut">${can(tv ? PM.autoTV : PM.autoMovie) ? "Your requests are approved right away." : "Someone who runs the server approves it first."}</span><button class="ghost" data-close>Cancel</button><button class="req" id="rqgo">${ic("plus", 18)}<span>Request</span></button></div>`);
    $(".mbox").classList.add("rqbox");
    const picked = () => $$(".stable [data-s]").filter((c) => c.checked).map((c) => +c.dataset.s);
    const sync = () => {
      if (!tv) return;
      const n = picked().length, go = $("#rqgo");
      $("span", go).textContent = n ? `Request ${n} season${n === 1 ? "" : "s"}` : "Choose seasons";
      const over = q.limit && n > q.left;
      go.disabled = !n || over;
      $("#rqerr").textContent = over ? `That is more than your ${q.left} season requests left. Choose fewer.` : "";
      const all = $("#rqall");
      if (all && !whole) all.checked = n && n === avail.length;
    };
    $$(".stable [data-s]").forEach((c) => c.onchange = sync);
    if ($("#rqall") && !whole) $("#rqall").onchange = (e) => {
      $$(".stable [data-s]:not(:disabled)").forEach((c) => c.checked = e.target.checked);
      sync();
    };
    if (!tv && q.limit && q.left === 0) {
      $("#rqgo").disabled = true;
      $("#rqerr").textContent = "You have no movie requests left for now.";
    }
    sync();
    if (opts.length) {
      const fill = () => {
        const o = opts.find((x) => x.id === $("#rqsv").value) || opts[0];
        $("#rqpf").innerHTML = o.profiles.map((p) => `<option value="${p.id}" ${p.id === o.profile ? "selected" : ""}>${esc(p.name)}</option>`).join("");
        $("#rqrt").innerHTML = o.folders.map((f) => `<option ${f.path === o.root ? "selected" : ""}>${esc(f.path)}</option>`).join("");
        $("#rqadvm").textContent = o.problem ? "This server cannot be reached right now: " + o.problem : "";
      };
      $("#rqsv").onchange = fill;
      fill();
    }
    $("#rqgo").onclick = () => __async(this, null, function* () {
      const body = { kind, tmdbId: id };
      if (tv) body.seasons = picked();
      if (opts.length) {
        const o = opts.find((x) => x.id === $("#rqsv").value);
        body.service = $("#rqsv").value;
        if ($("#rqpf").value && +$("#rqpf").value !== o.profile) body.profile = +$("#rqpf").value;
        if ($("#rqrt").value && $("#rqrt").value !== o.root) body.root = $("#rqrt").value;
      }
      $("#rqgo").disabled = true;
      try {
        const r = yield rqApi("/requests", "POST", body);
        closeModal();
        toast(r.status === "pending" ? `${d.title} was requested` : `${d.title} was requested and approved`, { action: { label: "See requests", fn: () => location.hash = "/requests" } });
        RQ.info = null;
        rqPoll();
        if (location.hash.slice(1).startsWith("/discover") || location.hash.slice(1).startsWith(`/${kind}/`)) route();
      } catch (e) {
        $("#rqerr").textContent = e.message;
        $("#rqgo").disabled = false;
      }
    });
  });
}
function manageTitle(kind, id, d) {
  const x = d.extras || {}, list = x.requests || [];
  modal(`<h2 style="margin-top:0">Manage ${esc(d.title)}</h2>
    ${list.length ? `<div class="panel flush mreqs">${list.map((o) => `<div class="hrow"><div class="g"><b>${reqState(o)}</b><span>${esc(o.user)} · ${since(o.created)}${o.seasons.length ? " · " + seasonsText(o.seasons) : ""}${o.note ? " · " + esc(o.note) : ""}</span></div>${reqButtons(o, true)}</div>`).join("")}</div>` : '<p class="mut">Nobody has requested it.</p>'}
    <div class="frow"><button class="ghost" id="m-block">${ic("block", 18)}&nbsp;${x.blocked ? "Allow requests again" : "Block requests for this title"}</button>
    ${list.some((o) => !["available", "declined"].includes(o.status)) ? `<button class="ghost" id="m-ready">${ic("check", 18)}&nbsp;Mark all as ready</button>` : ""}<span class="sp"></span><button class="ghost" data-close>Close</button></div>`);
  wireReqButtons($("#mbody"), () => {
    closeModal();
    route();
  });
  $("#m-block").onclick = () => __async(this, null, function* () {
    yield rqApi("/blocklist", x.blocked ? "DELETE" : "PUT", { kind, id, title: d.title, year: d.year, poster: (d.poster || "").replace("/w500/", "/w342/") });
    toast(x.blocked ? "Requests allowed again" : "Nobody can request it now");
    closeModal();
    route();
  });
  if ($("#m-ready")) $("#m-ready").onclick = () => __async(this, null, function* () {
    for (const o of list.filter((o2) => !["available", "declined"].includes(o2.status))) yield rqApi(`/requests/${o.id}/available`, "POST");
    toast("Marked as ready");
    closeModal();
    rqPoll();
    route();
  });
}
function reqButtons(o, compact) {
  const mgr = can(PM.manage), mine = o.userId === RQ.me.id, b = [];
  if (mgr && (o.status === "pending" || o.status === "declined")) b.push(`<button class="ok sm" data-ract="approve" data-rid="${o.id}">${ic("check", 16)}Approve</button>`);
  if (mgr && o.status === "pending") b.push(`<button class="no sm" data-ract="decline" data-rid="${o.id}">${ic("close", 16)}Decline</button>`);
  if (mgr && o.status === "failed") b.push(`<button class="sm" data-ract="retry" data-rid="${o.id}">${ic("refresh", 16)}Try again</button>`);
  if (!compact && o.status === "available") {
    b.push(playButton(o.mediaId, o.show, "sm"));
  }
  if (!mgr && mine && o.status === "pending") b.push(`<button class="ghost sm" data-ract="cancel" data-rid="${o.id}">Cancel</button>`);
  if (mgr || mine && ["declined", "failed"].includes(o.status)) b.push(`<button class="ghost sm ib" data-rmore="${o.id}" aria-label="More">${ic("more", 18)}</button>`);
  return `<div class="act">${b.join("")}</div>`;
}
function wireReqButtons(root, after) {
  if (!root) return;
  $$("[data-ract]", root).forEach((btn) => btn.onclick = (e) => __async(this, null, function* () {
    e.preventDefault();
    const id = btn.dataset.rid, a = btn.dataset.ract;
    try {
      if (a === "decline") return declineReq(id, after);
      if (a === "cancel") {
        if (!confirm("Cancel this request?")) return;
        yield rqApi("/requests/" + id, "DELETE");
        toast("Request cancelled");
      } else {
        btn.disabled = true;
        yield rqApi(`/requests/${id}/${a}`, "POST");
        toast({ approve: "Approved", retry: "Sending it again" }[a] || "Done");
      }
      rqPoll();
      after();
    } catch (x) {
      toast(x.message, { type: "error" });
      btn.disabled = false;
    }
  }));
  $$("[data-rmore]", root).forEach((btn) => btn.onclick = (e) => {
    e.preventDefault();
    e.stopPropagation();
    const id = btn.dataset.rmore, mgr = can(PM.manage);
    popup(btn, [
      ...mgr ? [
        { label: "Mark as ready to watch", fn: () => rqApi(`/requests/${id}/available`, "POST").then(() => {
          toast("Marked as ready");
          rqPoll();
          after();
        }) },
        { label: "Send to Radarr or Sonarr again", fn: () => rqApi(`/requests/${id}/retry`, "POST").then(() => {
          toast("Sending it again");
          after();
        }).catch((x) => toast(x.message, { type: "error" })) }
      ] : [],
      { label: "Remove this request", fn: () => __async(this, null, function* () {
        if (!confirm("Remove this request? This does not delete any files.")) return;
        yield rqApi("/requests/" + id, "DELETE");
        toast("Request removed");
        rqPoll();
        after();
      }) }
    ], btn.parentElement);
  });
}
function declineReq(id, after) {
  modal(`<h2 style="margin-top:0">Decline this request?</h2><p class="mut">The person who asked is told, with your reason if you give one.</p>
    <textarea id="dr" rows="3" maxlength="500" placeholder="Reason (optional), for example: it is already on the server under another name"></textarea>
    <div class="frow" style="margin-top:12px"><button class="no" id="drgo">Decline</button><button class="ghost" data-close>Cancel</button><span id="drm" class="err"></span></div>`);
  $("#dr").focus();
  $("#drgo").onclick = () => __async(this, null, function* () {
    try {
      yield rqApi(`/requests/${id}/decline`, "POST", { reason: $("#dr").value });
      closeModal();
      toast("Declined");
      rqPoll();
      after();
    } catch (e) {
      $("#drm").textContent = e.message;
    }
  });
}
const reqHead = (cur) => `<div class="rqhead"><h1>${cur === "issues" ? "Problems" : "Requests"}</h1><div class="seg"><a href="#/requests" class="${cur === "requests" ? "on" : ""}">Requests</a><a href="#/issues" class="${cur === "issues" ? "on" : ""}">Problems${RQ.count.issues ? ` (${RQ.count.issues})` : ""}</a></div></div>`;
const FILTERS = [["all", "All"], ["pending", "Waiting"], ["approved", "Approved"], ["downloading", "Downloading"], ["partial", "Partly ready"], ["available", "Ready"], ["declined", "Declined"], ["failed", "Failed"]];
function pageRequests(filter, nid) {
  return __async(this, null, function* () {
    document.title = "Requests · Aurora";
    const sort = store.get("rqsort", "new"), mine = store.get("rqmine", false), viewAll = can(PM.viewAll) || can(PM.manage);
    let page = 0;
    const url = (p) => `/requests?filter=${filter}&sort=${sort}&page=${p}${mine && viewAll ? "&mine=1" : ""}`;
    const r = yield rqApi(url(0)), c = r.counts || {};
    const cnt = (k) => k === "all" ? c.all : k === "approved" ? (c.approved || 0) + (c.processing || 0) : k === "downloading" ? null : c[k];
    afterRender = () => {
      $("#rqsort").onchange = (e) => {
        store.set("rqsort", e.target.value);
        route();
      };
      if ($("#rqmine")) $("#rqmine").onchange = (e) => {
        store.set("rqmine", e.target.value === "mine");
        route();
      };
      const after = () => route();
      wireReqButtons($("#rqlist"), after);
      if ($("#rqmore")) $("#rqmore").onclick = () => __async(this, null, function* () {
        const n = yield rqApi(url(++page));
        if (nid !== navId) return;
        const box = document.createElement("div");
        box.innerHTML = n.items.map(rqRow).join("");
        wireReqButtons(box, after);
        $("#rqlist").append(...box.children);
        $("#rqmore").hidden = !n.more;
      });
      if (r.items.some((o) => o.download)) setTimeout(() => {
        if (nid === navId && $("#modal").hidden && !$(".popup")) route();
      }, 3e4);
    };
    return reqHead("requests") + `<div class="rqfilters">${FILTERS.filter(([k]) => k === "all" || k === filter || k === "pending" || k === "downloading" && can(PM.manage) || cnt(k)).map(([k, t]) => `<a href="#/requests/${k}" class="${k === filter ? "on" : ""}">${t}${cnt(k) ? ` <em>${cnt(k)}</em>` : ""}</a>`).join("")}
    <span class="sp"></span><select id="rqsort" aria-label="Sort"><option value="new" ${sort === "new" ? "selected" : ""}>Newest first</option><option value="changed" ${sort === "changed" ? "selected" : ""}>Recently changed</option></select>
    ${viewAll ? `<select id="rqmine" aria-label="Whose requests"><option value="all">Everyone's requests</option><option value="mine" ${mine ? "selected" : ""}>Only mine</option></select>` : ""}</div>
    ${r.items.length ? `<div class="rqlist" id="rqlist">${r.items.map(rqRow).join("")}</div>${r.more ? '<div class="dmore"><button class="ghost" id="rqmore">Show more</button></div>' : ""}` : empty("inbox", filter === "all" ? "No requests yet." : "Nothing here right now.", filter === "all" && reqOn() ? '<p class="mut">Find a movie or series in Discover and choose Request.</p><p><a href="#/discover"><button>Open Discover</button></a></p>' : "")}`;
  });
}
function rqRow(o) {
  var _a;
  const href = `#/${o.kind}/${o.tmdbId}`, d = o.download;
  const by = o.by && o.status !== "pending" ? (_a = { declined: "Declined by ", available: "", partial: "" }[o.status]) != null ? _a : "Approved by " : "";
  return `<div class="rqrow" data-id="${o.id}"><div class="bdart">${o.backdrop ? `<img loading="lazy" src="${esc(o.backdrop)}" alt="" onerror="this.remove()">` : artFor(o.title)}</div>
    <a class="pp" href="${href}" tabindex="-1">${phArt(o.title, true)}${imgTag(o.poster)}</a>
    <div class="ti"><a href="${href}"><b>${esc(o.title)}</b></a><span>${[o.year, o.kind === "tv" ? "Series" : "Movie"].filter(Boolean).join(" · ")}</span>${o.seasons.length ? `<div class="chips"><span class="chip">${seasonsText(o.seasons)}</span></div>` : ""}</div>
    <div class="who">${reqState(o)}${d ? `<div class="dlbar"><i style="width:${d.pct}%"></i></div><span class="mut">${leftTime(d.left) || esc(d.state || "")}</span>` : ""}
      <span class="u"><span class="av" style="background:${gradient(o.user)}">${esc(initials(o.user))}</span>${o.userId === RQ.me.id ? "You asked" : "Requested by " + esc(o.user)} · ${since(o.created)}</span>
      ${by && o.by ? `<span class="mut">${by}${esc(o.by)}</span>` : ""}${o.note ? `<span class="mut note2">${esc(o.note)}</span>` : ""}${o.status === "available" && o.ready ? `<span class="mut">Ready since ${since(o.ready)}</span>` : ""}${o.status === "approved" && !d && !o.service && can(PM.manage) ? '<span class="mut">Waiting for the file. Add it to a library and Aurora marks it ready.</span>' : ""}</div>
    ${reqButtons(o)}</div>`;
}
const ITYPE = { video: "Video", audio: "Sound", subtitles: "Subtitles", other: "Something else" };
const where = (i) => i.season ? i.episode ? `Season ${i.season} · Episode ${i.episode}` : `Season ${i.season}` : i.kind === "tv" ? "Whole series" : "Movie";
const issueLink = (i) => {
  const lib = i.mediaId ? "item/" + i.mediaId : i.show ? "show/" + enc(i.show) : "";
  if (lib && inAurora()) return "#/" + lib;
  if (lib && RQ.me && RQ.me.auroraUrl) return RQ.me.auroraUrl + "/#/" + lib;
  return i.tmdbId ? `#/${i.kind}/${i.tmdbId}` : "";
};
function pageIssues(status, nid) {
  return __async(this, null, function* () {
    document.title = "Problems · Aurora";
    if (!["open", "resolved", "all"].includes(status)) status = "open";
    let page = 0;
    const r = yield rqApi(`/issues?status=${status}`), c = r.counts || {};
    const row1 = (i) => `<a class="rqrow irow" href="#/issues/${i.id}"><div class="bdart">${i.backdrop ? `<img loading="lazy" src="${esc(i.backdrop)}" alt="" onerror="this.remove()">` : artFor(i.title)}</div><span class="pp">${phArt(i.title, true)}${imgTag(i.poster)}</span>
    <div class="ti"><b>${esc(i.title)}</b><span>${where(i)}</span><div class="chips"><span class="chip">${ITYPE[i.type] || "Problem"}</span></div></div>
    <div class="who">${i.status === "open" ? stPill("req", "flag", "Open") : stPill("ok", "check", "Fixed")}<span class="u"><span class="av" style="background:${gradient(i.user)}">${esc(initials(i.user))}</span>${i.userId === RQ.me.id ? "You reported it" : "Reported by " + esc(i.user)} · ${since(i.created)}</span>
    <span class="mut ione">“${esc(i.text.slice(0, 140))}”</span></div><div class="act">${i.comments > 1 ? `<span class="mut" title="Replies">${ic("chat", 16)} ${i.comments - 1}</span>` : ""}</div></a>`;
    afterRender = () => {
      if ($("#ismore")) $("#ismore").onclick = () => __async(this, null, function* () {
        const n = yield rqApi(`/issues?status=${status}&page=${++page}`);
        if (nid !== navId) return;
        $("#islist").insertAdjacentHTML("beforeend", n.items.map(row1).join(""));
        $("#ismore").hidden = !n.more;
      });
    };
    return reqHead("issues") + `<div class="rqfilters">${[["open", "Open"], ["resolved", "Fixed"], ["all", "All"]].map(([k, t]) => `<a href="#/issues/${k}" class="${k === status ? "on" : ""}">${t}${c[k === "all" ? "all" : k] ? ` <em>${c[k === "all" ? "all" : k]}</em>` : ""}</a>`).join("")}</div>
    ${r.items.length ? `<div class="rqlist" id="islist">${r.items.map(row1).join("")}</div>${r.more ? '<div class="dmore"><button class="ghost" id="ismore">Show more</button></div>' : ""}` : empty("flag", status === "open" ? "No open problems." : "Nothing here.", can(PM.issues) ? '<p class="mut">Something wrong with a movie or episode? Open it and choose Report a problem.</p>' : "")}`;
  });
}
function pageIssue(id) {
  return __async(this, null, function* () {
    const i = yield rqApi("/issues/" + id), mgr = can(PM.manage), mine = i.userId === RQ.me.id;
    document.title = "Problem: " + i.title + " · Aurora";
    const link = issueLink(i);
    afterRender = () => {
      $("#icgo").onclick = () => __async(this, null, function* () {
        const t = $("#ict").value.trim();
        if (!t) return;
        $("#icgo").disabled = true;
        try {
          yield rqApi(`/issues/${id}/comments`, "POST", { text: t });
          route();
        } catch (e) {
          toast(e.message, { type: "error" });
          $("#icgo").disabled = false;
        }
      });
      $("#ict").onkeydown = (e) => {
        if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) $("#icgo").click();
      };
      if ($("#istate")) $("#istate").onclick = () => __async(this, null, function* () {
        yield rqApi("/issues/" + id, "PUT", { status: i.status === "open" ? "resolved" : "open" });
        toast(i.status === "open" ? "Marked as fixed" : "Reopened");
        rqPoll();
        route();
      });
      if ($("#idel")) $("#idel").onclick = () => __async(this, null, function* () {
        if (!confirm("Remove this problem and its replies?")) return;
        yield rqApi("/issues/" + id, "DELETE");
        rqPoll();
        location.hash = "/issues";
      });
    };
    return `<div class="ihead"><div class="bdart">${i.backdrop ? `<img src="${esc(i.backdrop)}" alt="" onerror="this.remove()">` : artFor(i.title)}</div><div class="in">
    <div class="pp">${phArt(i.title, true)}${imgTag(i.poster)}</div><div class="g"><a class="admback" href="#/issues">${ic("left", 18)}<span>Problems</span></a>
    <h1>${esc(i.title)}</h1><p class="meta">${[where(i), ITYPE[i.type] || "Problem"].join(" · ")}</p>
    <div class="acts">${i.status === "open" ? stPill("req", "flag", "Open") : stPill("ok", "check", "Fixed")}${link ? `<a href="${esc(link)}" ${link.startsWith("#") ? "" : 'target="_blank" rel="noopener"'}><button class="ghost sm">${ic("play", 16)}&nbsp;Open it</button></a>` : ""}
    ${mgr || mine ? `<button class="sm ${i.status === "open" ? "ok" : "ghost"}" id="istate">${i.status === "open" ? ic("check", 16) + "&nbsp;Mark as fixed" : "Reopen"}</button><button class="ghost sm" id="idel">Remove</button>` : ""}</div></div></div></div>
    <div class="thread">${i.thread.map((c) => /^\((marked fixed|reopened)\)$/.test(c.text) ? `<div class="tsys">${esc(c.user)} ${esc(c.text.slice(1, -1))} · ${since(c.at)}</div>` : `<div class="msg ${c.userId === RQ.me.id ? "me" : ""}"><span class="av" style="background:${gradient(c.user)}">${esc(initials(c.user))}</span><div><b>${esc(c.user)} <small>${since(c.at)}</small></b><p>${esc(c.text).replace(/\n/g, "<br>")}</p></div></div>`).join("")}</div>
    <div class="reply"><textarea id="ict" rows="3" maxlength="4000" placeholder="Write a reply"></textarea><button id="icgo">${ic("send", 18)}&nbsp;Send</button></div>`;
  });
}
function openReport(o) {
  return __async(this, null, function* () {
    let kind = o.kind, tmdbId = o.tmdbId || 0, title = o.d ? o.d.title : o.show || "", season = 0, episode = 0, eps = null, seasons = null;
    if (o.mediaId) {
      const m = yield api("/media/" + o.mediaId);
      kind = m.kind === "show" ? "tv" : "movie";
      tmdbId = m.tmdbId || 0;
      season = m.season || 0;
      episode = m.episode || 0;
      title = m.kind === "show" ? `${m.show} · S${m.season} E${m.episode}` : m.title;
    } else if (o.eps && o.eps.length) {
      kind = "tv";
      eps = o.eps;
      tmdbId = (o.eps.find((e) => e.tmdbId) || {}).tmdbId || 0;
    } else if (o.d && kind === "tv") seasons = (o.d.seasons || []).filter((x) => x.have > 0);
    if (!tmdbId) return toast("This title is not matched with TMDb yet, so a problem cannot be reported for it. An administrator can fix the match first.", { type: "error", ms: 7e3 });
    modal(`<h2 style="margin-top:0">Report a problem</h2><p class="mut">${esc(title)}</p>
    <div class="itypes" role="radiogroup" aria-label="What is wrong">${Object.entries(ITYPE).map(([k, t], n) => `<button type="button" class="ity ${n ? "" : "on"}" data-ity="${k}" role="radio" aria-checked="${!n}">${t}</button>`).join("")}</div>
    ${eps ? `<div class="frow"><label>Which episode</label><select id="iep"><option value="">The whole series</option>${eps.map((e) => `<option value="${e.season}:${e.episode}">S${e.season} · E${e.episode}${e.title ? " — " + esc(e.title) : ""}</option>`).join("")}</select></div>` : ""}
    ${seasons && seasons.length ? `<div class="frow"><label>Which season</label><select id="isn"><option value="0">The whole series</option>${seasons.map((x) => `<option value="${x.number}">${esc(x.name || "Season " + x.number)}</option>`).join("")}</select>
      <select id="ien" aria-label="Which episode" hidden></select></div>` : ""}
    <textarea id="itx" rows="4" maxlength="4000" placeholder="What happens? For example: from 12:30 the sound is a second behind the picture."></textarea>
    <div class="frow" style="margin-top:12px"><button id="igo">${ic("flag", 18)}&nbsp;Send</button><button class="ghost" data-close>Cancel</button><span id="ierr" class="err"></span></div>`);
    $("#itx").focus();
    $$(".ity").forEach((b) => b.onclick = () => $$(".ity").forEach((x) => {
      x.classList.toggle("on", x === b);
      x.setAttribute("aria-checked", x === b);
    }));
    if ($("#isn")) $("#isn").onchange = () => {
      const x = seasons.find((v) => v.number === +$("#isn").value), e = $("#ien");
      e.hidden = !x;
      if (x) e.innerHTML = '<option value="0">The whole season</option>' + Array.from({ length: x.episodes }, (_, i) => `<option value="${i + 1}">Episode ${i + 1}</option>`).join("");
    };
    $("#igo").onclick = () => __async(this, null, function* () {
      const body = { kind, tmdbId, season, episode, type: $(".ity.on").dataset.ity, text: $("#itx").value };
      if (eps) {
        const v = $("#iep").value;
        [body.season, body.episode] = v ? v.split(":").map(Number) : [0, 0];
      }
      if ($("#isn")) {
        body.season = +$("#isn").value;
        body.episode = body.season ? +$("#ien").value : 0;
      }
      try {
        const r = yield rqApi("/issues", "POST", body);
        closeModal();
        toast("Thanks. The people who run the server have been told.", { action: { label: "See it", fn: () => location.hash = "/issues/" + r.id } });
        rqPoll();
      } catch (e) {
        $("#ierr").textContent = e.message;
      }
    });
  });
}
const PERMS = [
  [PM.movie, "Request movies", "Ask for movies that are not on the server."],
  [PM.tv, "Request series", "Ask for whole series or single seasons."],
  [PM.autoMovie, "Approve own movie requests", "Their movie requests skip the queue."],
  [PM.autoTV, "Approve own series requests", "Their series requests skip the queue."],
  [PM.issues, "Report problems", "Flag bad sound, video or subtitles."],
  [PM.viewAll, "See everyone's requests", "And everyone’s problems, not just their own."],
  [PM.manage, "Manage requests", "Approve, decline and change requests, and handle problems."],
  [PM.advanced, "Choose server and quality", "Pick the Radarr or Sonarr server, quality and folder for a request."]
];
const TMLANGS = [
  ["en-US", "English"],
  ["en-GB", "English (UK)"],
  ["es-ES", "Spanish"],
  ["es-MX", "Spanish (Latin America)"],
  ["fr-FR", "French"],
  ["de-DE", "German"],
  ["it-IT", "Italian"],
  ["pt-BR", "Portuguese (Brazil)"],
  ["pt-PT", "Portuguese"],
  ["nl-NL", "Dutch"],
  ["sv-SE", "Swedish"],
  ["da-DK", "Danish"],
  ["nb-NO", "Norwegian"],
  ["fi-FI", "Finnish"],
  ["pl-PL", "Polish"],
  ["ru-RU", "Russian"],
  ["tr-TR", "Turkish"],
  ["ja-JP", "Japanese"],
  ["ko-KR", "Korean"],
  ["zh-CN", "Chinese"],
  ["hi-IN", "Hindi"],
  ["ar-SA", "Arabic"]
];
const REGIONS = ["US", "GB", "CA", "AU", "NZ", "IE", "DE", "FR", "ES", "IT", "NL", "BE", "SE", "NO", "DK", "FI", "PL", "PT", "BR", "MX", "AR", "IN", "JP", "KR", "ZA"];
const regionName = (c) => {
  try {
    return new Intl.DisplayNames(["en"], { type: "region" }).of(c);
  } catch (e) {
    return c;
  }
};
const AGENTS = {
  email: ["Email", "mail", "Sends to the email address each person sets under Settings → Profile."],
  discord: ["Discord", "chat", "Posts to a Discord channel through a webhook."],
  slack: ["Slack", "chat", "Posts to a Slack channel through an incoming webhook."],
  telegram: ["Telegram", "send", "A Telegram bot sends to a chat or group."],
  pushover: ["Pushover", "bell", "Push notifications to phones with the Pushover app."],
  gotify: ["Gotify", "bell", "Push notifications through your own Gotify server."],
  ntfy: ["ntfy", "bell", "Push notifications through ntfy.sh or your own ntfy server."],
  webhook: ["Webhook", "link", "Sends each event as JSON to a web address of your choice."]
};
const AFIELDS = {
  email: [["host", "Mail server", "smtp.example.com"], ["port", "Port", "587"], ["security", "Security"], ["user", "User name", ""], ["pass", "Password", "", "password"], ["from", "Sender address", "aurora@example.com"]],
  discord: [["url", "Webhook address", "https://discord.com/api/webhooks/…"]],
  slack: [["url", "Webhook address", "https://hooks.slack.com/services/…"]],
  telegram: [["token", "Bot token", "123456:ABC…"], ["to", "Chat ID", "-1001234567890"]],
  pushover: [["token", "App token", ""], ["to", "User or group key", ""]],
  gotify: [["url", "Server address", "https://gotify.example.com"], ["token", "App token", ""]],
  ntfy: [["url", "Server address", "https://ntfy.sh"], ["to", "Topic", "my-aurora"], ["token", "Access token (optional)", ""]],
  webhook: [["url", "Address", "https://example.com/aurora"], ["token", "Authorization header (optional)", "Bearer …"]]
};
function adminRequests(tab, head, foot, h) {
  return __async(this, null, function* () {
    var _a;
    const { sw, val, flash } = h;
    const data = yield rqApi("/requests/settings"), S = data.settings;
    const save = (patch, msg) => __async(this, null, function* () {
      const body = Object.assign({}, S, { notify: data.notify.map((_a2) => {
        var _b = _a2, { problem } = _b, a = __objRest(_b, ["problem"]);
        return a;
      }) }, patch);
      const r = yield rqApi("/requests/settings", "PUT", body);
      Object.assign(data, r);
      Object.assign(S, r.settings);
      RQ.me = yield rqApi("/me");
      RQ.info = null;
      if (msg) toast(msg);
      return r;
    });
    if (tab === "requests") {
      const rows = ROWS.map((r) => [r[0], r[1]]), hid = new Set(S.hiddenRows || []);
      const block = yield rqApi("/blocklist").catch(() => []);
      afterRender = () => {
        $("#rsgo").onclick = () => __async(this, null, function* () {
          try {
            yield save({
              off: !$("#r-on").checked,
              hideAvailable: $("#r-hide").checked,
              wholeSeries: $("#r-whole").checked,
              region: val("#r-region"),
              language: val("#r-lang"),
              appUrl: val("#r-url"),
              hiddenRows: $$("[data-drow]").filter((c) => !c.checked).map((c) => c.dataset.drow)
            }, "Saved");
            RQ_HOST.reload();
          } catch (e) {
            flash($("#rsm"), e.message, "err");
          }
        });
        $$("[data-unblock]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          const [kind, id] = b.dataset.unblock.split(":");
          yield rqApi("/blocklist", "DELETE", { kind, id: +id });
          toast("Requests allowed again");
          route();
        }));
      };
      return head + (data.artwork ? "" : `<div class="note warn"><b>Discover needs an artwork key.</b> Add one under <a href="${RQ_HOST.settingsHref("general")}">Settings → General</a>, then movies and series show up here.</div>`) + `<div class="panel"><h2>Requests</h2>
      <div class="swcol">${sw("r-on", !S.off, "Let people request movies and series")}${sw("r-hide", S.hideAvailable, "Hide titles already on the server from Discover")}${sw("r-whole", S.wholeSeries, "Series can only be requested whole, not season by season")}</div>
      <div class="frow"><label>Country for release dates</label><select id="r-region">${REGIONS.map((c) => `<option value="${c}" ${c === (S.region || "US") ? "selected" : ""}>${esc(regionName(c))}</option>`).join("")}</select></div>
      <div class="frow"><label>Language for titles</label><select id="r-lang">${TMLANGS.map(([c, n]) => `<option value="${c}" ${c === (S.language || "en-US") ? "selected" : ""}>${n}</option>`).join("")}</select></div>
      <div class="frow"><label>Aurora's web address</label><input id="r-url" type="url" value="${esc(S.appUrl || "")}" placeholder="https://aurora.example.com" style="flex:1;min-width:220px"></div>
      <p class="mut" style="margin:-4px 0 12px">Optional. Links in emails and chat messages open this address.</p>
      <h2 style="margin-top:22px">Rows on Discover</h2><div class="perm">${rows.map(([k, n]) => `<label><input type="checkbox" class="sw" data-drow="${k}" ${hid.has(k) ? "" : "checked"}><div><b>${n}</b></div></label>`).join("")}</div>
      <div class="frow" style="margin-top:18px"><button id="rsgo">Save</button><span id="rsm"></span></div></div>
      <div class="panel ${block.length ? "flush" : ""}"><h2 ${block.length ? 'style="padding:18px 22px 0"' : ""}>Blocked titles</h2>${block.length ? block.map((b) => `<div class="hrow"><span class="bpp">${imgTag(b.poster)}</span><div class="g"><b>${esc(b.title)}${b.year ? ` <span class="mut">(${b.year})</span>` : ""}</b><span>${b.kind === "tv" ? "Series" : "Movie"}${b.by ? " · blocked by " + esc(b.by) : ""} · ${since(b.at)}</span></div><button class="ghost sm" data-unblock="${b.kind}:${b.id}">Allow again</button></div>`).join("") : '<p class="mut">Nothing is blocked. To stop a title from being requested, open it and choose the gear button.</p>'}</div>` + foot;
    }
    if (tab === "services") {
      const svcs = S.services || [];
      const form = (sv, i) => {
        const radarr = sv.kind === "radarr";
        return `<div class="panel svform" data-i="${i}"><h2>${i < 0 ? "Add " : "Edit: "}${radarr ? "Radarr (movies)" : "Sonarr (series)"}</h2><div class="fgrid">
        <label>Name<input id="s-name" value="${esc(sv.name || (radarr ? "Movies" : "Series"))}"></label><label>Address<input id="s-url" type="url" value="${esc(sv.url || "")}" placeholder="http://192.168.1.20:${radarr ? 7878 : 8989}"></label>
        <label>API key<input id="s-key" value="${esc(sv.apiKey || "")}" placeholder="From ${radarr ? "Radarr" : "Sonarr"}: Settings → General" autocomplete="off" spellcheck="false"></label>
        <label>&nbsp;<span class="probe"><button class="ghost" id="s-test">${ic("refresh", 18)}&nbsp;Connect</button><span id="s-st"></span></span></label>
        <label>Quality profile<select id="s-prof"><option value="${sv.profile || ""}">${esc(sv.profileName || (sv.profile ? "Profile " + sv.profile : "Connect first"))}</option></select></label>
        <label>Folder<select id="s-root"><option>${esc(sv.root || "Connect first")}</option></select></label>
        ${radarr ? `<label>Fetch it once it is<select id="s-min">${[["announced", "Announced"], ["inCinemas", "In cinemas"], ["released", "Released"]].map(([v, t]) => `<option value="${v}" ${(sv.minAvail || "released") === v ? "selected" : ""}>${t}</option>`).join("")}</select></label>` : `<label>Anime quality profile<select id="s-aprof"><option value="${sv.animeProfile || 0}">${sv.animeProfile ? "Profile " + sv.animeProfile : "Same as above"}</option></select></label><label>Anime folder<select id="s-aroot"><option value="${esc(sv.animeRoot || "")}">${esc(sv.animeRoot || "Same as above")}</option></select></label>`}
      </div><div class="swline">${radarr ? "" : sw("s-sf", sv.seasonFolders !== false, "Season folders")}${sw("s-search", sv.search !== false, "Start searching right away")}${sw("s-def", sv.default || !svcs.some((x) => x.kind === sv.kind && x.default), "Default server for " + (radarr ? "movies" : "series"))}</div>
      <div class="frow" style="margin-top:16px"><button id="s-save">Save</button><button class="ghost" id="s-cancel">Cancel</button><span id="s-msg"></span></div></div>`;
      };
      const edit = (i, kind) => {
        $$(".svform").forEach((f) => f.remove());
        const sv = i >= 0 ? svcs[i] : { kind, search: true, seasonFolders: true };
        $("#svend").insertAdjacentHTML("beforebegin", form(sv, i));
        $(".svform").scrollIntoView({ behavior: "smooth", block: "start" });
        const probe = (quiet) => __async(this, null, function* () {
          try {
            flash($("#s-st"), "Connecting…", "mut");
            const r = yield rqApi("/requests/probe", "POST", { id: sv.id || "", kind: sv.kind, url: val("#s-url"), apiKey: val("#s-key") });
            $("#s-st").innerHTML = stPill("ok", "check", `${r.app || ""} ${r.version} found`);
            const opt = (list, cur, name, idf, none) => (none ? `<option value="${none[0]}">${none[1]}</option>` : "") + list.map((x) => `<option value="${esc(x[idf])}" ${String(x[idf]) === String(cur) ? "selected" : ""}>${esc(x[name])}${x.free ? ` (${fsize(x.free)} free)` : ""}</option>`).join("");
            $("#s-prof").innerHTML = opt(r.profiles, sv.profile || (r.profiles[0] || {}).id, "name", "id");
            $("#s-root").innerHTML = opt(r.folders, sv.root || (r.folders[0] || {}).path, "path", "path");
            if ($("#s-aprof")) {
              $("#s-aprof").innerHTML = opt(r.profiles, sv.animeProfile, "name", "id", [0, "Same as above"]);
              $("#s-aroot").innerHTML = opt(r.folders, sv.animeRoot, "path", "path", ["", "Same as above"]);
            }
            return true;
          } catch (e) {
            $("#s-st").innerHTML = stPill("bad", "close", e.message);
            if (!quiet) toast(e.message, { type: "error" });
            return false;
          }
        });
        $("#s-test").onclick = () => probe();
        if (sv.url) probe(true);
        $("#s-cancel").onclick = () => $(".svform").remove();
        $("#s-save").onclick = () => __async(this, null, function* () {
          var _a2;
          const n = Object.assign({}, sv, {
            name: val("#s-name"),
            url: val("#s-url"),
            apiKey: val("#s-key"),
            profile: +$("#s-prof").value || 0,
            profileName: ((_a2 = $("#s-prof").selectedOptions[0]) == null ? void 0 : _a2.textContent) || "",
            root: $("#s-root").value === "Connect first" ? "" : $("#s-root").value,
            search: $("#s-search").checked,
            default: $("#s-def").checked
          });
          if (sv.kind === "radarr") n.minAvail = val("#s-min");
          else {
            n.seasonFolders = $("#s-sf").checked;
            n.animeProfile = +$("#s-aprof").value || 0;
            n.animeRoot = $("#s-aroot").value;
          }
          if (!n.url || !n.apiKey) return flash($("#s-msg"), "Fill in the address and the API key.", "err");
          if (!n.profile || !n.root) return flash($("#s-msg"), "Connect first, then choose a quality profile and a folder.", "err");
          const list = svcs.map((x) => n.default && x.kind === n.kind ? Object.assign({}, x, { default: false }) : x);
          if (i >= 0) list[i] = n;
          else list.push(n);
          try {
            yield save({ services: list }, "Saved");
            route();
          } catch (e) {
            flash($("#s-msg"), e.message, "err");
          }
        });
      };
      afterRender = () => {
        $$("[data-sedit]").forEach((b) => b.onclick = () => edit(+b.dataset.sedit));
        $$("[data-sdel]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          if (!confirm("Remove this server? Requests already sent to it stay where they are.")) return;
          yield save({ services: svcs.filter((_, j) => j !== +b.dataset.sdel) }, "Removed");
          route();
        }));
        $("#s-addr").onclick = () => edit(-1, "radarr");
        $("#s-adds").onclick = () => edit(-1, "sonarr");
        svcs.forEach((sv, i) => __async(this, null, function* () {
          const el = $(`[data-sst="${i}"]`);
          try {
            const r = yield rqApi("/requests/probe", "POST", { id: sv.id, kind: sv.kind, url: sv.url, apiKey: sv.apiKey });
            if (el) el.innerHTML = stPill("ok", "check", "Connected · " + (r.version || ""));
          } catch (e) {
            if (el) el.innerHTML = stPill("bad", "close", "Not reachable") + `<span class="mut"> ${esc(e.message)}</span>`;
          }
        }));
      };
      return head + `<div class="note ok"><b>Works without them too.</b> An approved request waits for you to add the file. Aurora notices it at the next library scan, marks the request as ready and tells the person who asked.</div>
      ${svcs.length ? `<div class="panel flush">${svcs.map((sv, i) => `<div class="svc"><span class="lg ${sv.kind === "radarr" ? "m" : "t"}">${sv.kind === "radarr" ? "R" : "S"}</span><div class="g"><b>${esc(sv.name)} <span data-sst="${i}">${stPill("off", "refresh", "Checking…")}</span>${sv.default ? '<span class="chip">Default</span>' : ""}</b>
        <span>${sv.kind === "radarr" ? "Radarr" : "Sonarr"} · ${esc(sv.url)} · ${esc(sv.profileName || "")} · ${esc(sv.root || "")}${sv.search !== false ? " · searches right away" : ""}</span></div><div class="libact"><button class="ghost sm" data-sedit="${i}">Edit</button><button class="danger sm" data-sdel="${i}">Remove</button></div></div>`).join("")}</div>` : ""}
      <div id="svend"></div><div class="frow"><button class="ghost" id="s-addr">${ic("plus", 18)}&nbsp;Add a Radarr server</button><button class="ghost" id="s-adds">${ic("plus", 18)}&nbsp;Add a Sonarr server</button></div>` + foot;
    }
    if (tab === "notify") {
      const list = data.notify || [], evs = data.events || [];
      const form = (a, i) => {
        const k = a.kind, f = AFIELDS[k];
        return `<div class="panel agform"><h2>${i < 0 ? "Add " : "Edit: "}${AGENTS[k][0]}</h2><p class="mut">${AGENTS[k][2]}</p><div class="fgrid">
        <label>Name<input id="a-name" value="${esc(a.name || AGENTS[k][0])}"></label><div class="fsw">${sw("a-on", a.on !== false, "Switched on")}</div>
        ${f.map(([key, label, ph, type]) => {
          var _a2;
          return key === "security" ? `<label>${label}<select id="a-security">${[["starttls", "STARTTLS (usually port 587)"], ["tls", "TLS (usually port 465)"], ["none", "None"]].map(([v, t]) => `<option value="${v}" ${(a.security || "starttls") === v ? "selected" : ""}>${t}</option>`).join("")}</select></label>` : `<label>${label}<input id="a-${key}" ${key === "port" ? 'type="number" min="1" max="65535"' : ""} value="${esc((_a2 = a[key]) != null ? _a2 : "")}" placeholder="${esc(ph)}" autocomplete="off" spellcheck="false"></label>`;
        }).join("")}</div>
        <h3 class="evh">Send news when</h3><div class="evs">${evs.map((e) => `<label><input type="checkbox" data-ev="${e.ID}" ${(a.events || []).includes(e.ID) ? "checked" : ""}><span>${esc(e.Name)}</span></label>`).join("")}</div>
        <div class="frow" style="margin-top:16px"><button id="a-save">Save</button><button class="ghost" id="a-test">${ic("send", 16)}&nbsp;Send a test</button><button class="ghost" id="a-cancel">Cancel</button><span id="a-msg"></span></div></div>`;
      };
      const edit = (i, kind) => {
        $$(".agform").forEach((f) => f.remove());
        const a = i >= 0 ? list[i] : { kind, on: true, events: kind === "email" ? ["approved", "declined", "available", "comment", "resolved", "request", "issue"] : evs.map((e) => e.ID) };
        $("#agend").insertAdjacentHTML("beforebegin", form(a, i));
        $(".agform").scrollIntoView({ behavior: "smooth", block: "start" });
        const read = () => {
          const n = Object.assign({}, a, { name: val("#a-name"), on: $("#a-on").checked, events: $$("[data-ev]").filter((c) => c.checked).map((c) => c.dataset.ev) });
          AFIELDS[a.kind].forEach(([key]) => {
            const el = $("#a-" + key);
            if (el) n[key] = key === "port" ? +el.value || 0 : el.value.trim();
          });
          delete n.problem;
          return n;
        };
        $("#a-cancel").onclick = () => $(".agform").remove();
        $("#a-test").onclick = () => __async(this, null, function* () {
          flash($("#a-msg"), "Sending…", "mut");
          try {
            yield rqApi("/requests/notify/test", "POST", read());
            flash($("#a-msg"), "Sent. Check that it arrived.");
          } catch (e) {
            flash($("#a-msg"), e.message, "err");
          }
        });
        $("#a-save").onclick = () => __async(this, null, function* () {
          const n = read(), all = list.map((_a2) => {
            var _b = _a2, { problem } = _b, x = __objRest(_b, ["problem"]);
            return x;
          });
          if (i >= 0) all[i] = n;
          else all.push(n);
          try {
            yield save({ notify: all }, "Saved");
            route();
          } catch (e) {
            flash($("#a-msg"), e.message, "err");
          }
        });
      };
      afterRender = () => {
        $$("[data-aedit]").forEach((b) => b.onclick = () => edit(+b.dataset.aedit));
        $$("[data-adel]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          if (!confirm("Remove this notification channel?")) return;
          yield save({ notify: list.filter((_, j) => j !== +b.dataset.adel).map((_a2) => {
            var _b = _a2, { problem } = _b, x = __objRest(_b, ["problem"]);
            return x;
          }) }, "Removed");
          route();
        }));
        $$("[data-aon]").forEach((c) => c.onchange = () => __async(this, null, function* () {
          const all = list.map((_a2) => {
            var _b = _a2, { problem } = _b, x = __objRest(_b, ["problem"]);
            return x;
          });
          all[+c.dataset.aon].on = c.checked;
          yield save({ notify: all }, c.checked ? "Switched on" : "Switched off");
        }));
        $("#a-add").onclick = () => edit(-1, val("#a-kind"));
      };
      return head + `<div class="note ok"><b>The bell is always on.</b> Everyone gets news about their own requests and problems in Aurora itself, under the bell at the top. The channels below are for email and other apps.</div>
      ${list.length ? `<div class="panel flush">${list.map((a, i) => `<div class="svc"><span class="lg t">${ic(AGENTS[a.kind][1], 22)}</span><div class="g"><b>${esc(a.name || AGENTS[a.kind][0])} <span class="mut" style="font-weight:500">· ${AGENTS[a.kind][0]}</span></b>
        <span>${(a.events || []).length} kinds of news${a.problem ? ` · <span class="err">Last message failed: ${esc(a.problem)}</span>` : ""}</span></div><input type="checkbox" class="sw" data-aon="${i}" ${a.on ? "checked" : ""} aria-label="Switched on"><div class="libact"><button class="ghost sm" data-aedit="${i}">Edit</button><button class="danger sm" data-adel="${i}">Remove</button></div></div>`).join("")}</div>` : ""}
      <div id="agend"></div><div class="frow"><select id="a-kind" aria-label="Kind of channel">${Object.entries(AGENTS).map(([k, v]) => `<option value="${k}">${v[0]}</option>`).join("")}</select><button class="ghost" id="a-add">${ic("plus", 18)}&nbsp;Add a channel</button></div>` + foot;
    }
    if (tab === "access") {
      const users = yield rqApi("/users"), dp = (_a = S.defaultPerms) != null ? _a : PM.movie | PM.tv | PM.issues;
      const tags = (p) => PERMS.filter(([b]) => p & b).map(([, n]) => `<span class="tg on">${esc(n)}</span>`).join("") || '<span class="tg">Cannot request</span>';
      const left = (q) => !q.limit ? "no limit" : `${q.left} of ${q.limit} left`;
      afterRender = () => {
        $("#acgo").onclick = () => __async(this, null, function* () {
          try {
            yield save({ defaultPerms: $$("[data-dp]").filter((c) => c.checked).reduce((a, c) => a | +c.dataset.dp, 0), movieQuota: +val("#q-mq") || 0, movieDays: +val("#q-md") || 7, tvQuota: +val("#q-tq") || 0, tvDays: +val("#q-td") || 7 }, "Saved");
            route();
          } catch (e) {
            flash($("#acm"), e.message, "err");
          }
        });
        $$("[data-uacc]").forEach((b) => b.onclick = () => {
          const u = users.find((x) => x.id === +b.dataset.uacc), own = u.perms >= 0, p = own ? u.perms : dp;
          const n = (v) => v >= 0 ? v : "";
          modal(`<h2 style="margin-top:0">${esc(u.name)}</h2><div class="swcol">${sw("ua-own", own, "Own rules for this person (otherwise the defaults)")}</div>
          <div class="perm" id="ua-perms">${PERMS.map(([bit, t, d]) => `<label><input type="checkbox" class="sw" data-up="${bit}" ${p & bit ? "checked" : ""}><div><b>${t}</b><span>${d}</span></div></label>`).join("")}</div>
          <h3 style="margin:18px 0 8px">Own limits</h3><p class="mut" style="margin:0 0 10px">Leave empty to use the defaults. 0 means no limit.</p>
          <div class="limits"><div><b>Movies</b><div class="lr"><input id="ua-mq" type="number" min="0" value="${n(u.movieQuota)}" placeholder="${S.movieQuota || 0}"> every <input id="ua-md" type="number" min="1" value="${n(u.movieDays)}" placeholder="${S.movieDays || 7}"> days</div></div>
          <div><b>Series</b><div class="lr"><input id="ua-tq" type="number" min="0" value="${n(u.tvQuota)}" placeholder="${S.tvQuota || 0}"> seasons every <input id="ua-td" type="number" min="1" value="${n(u.tvDays)}" placeholder="${S.tvDays || 7}"> days</div></div></div>
          <div class="frow" style="margin-top:16px"><button id="uago">Save</button><button class="ghost" data-close>Cancel</button><span id="uam" class="err"></span></div>`);
          const paint = () => $$("#ua-perms input").forEach((c) => c.disabled = !$("#ua-own").checked);
          $("#ua-own").onchange = paint;
          paint();
          const num = (id) => val(id) === "" ? -1 : +val(id);
          $("#uago").onclick = () => __async(this, null, function* () {
            try {
              yield rqApi(`/users/${u.id}/access`, "PUT", { perms: $("#ua-own").checked ? $$("[data-up]").filter((c) => c.checked).reduce((a, c) => a | +c.dataset.up, 0) : -1, movieQuota: num("#ua-mq"), movieDays: num("#ua-md"), tvQuota: num("#ua-tq"), tvDays: num("#ua-td") });
              closeModal();
              toast("Saved");
              route();
            } catch (e) {
              $("#uam").textContent = e.message;
            }
          });
        });
      };
      return head + `<div class="panel"><h2>Everyone starts with</h2><div class="perm">${PERMS.map(([bit, t, d]) => `<label><input type="checkbox" class="sw" data-dp="${bit}" ${dp & bit ? "checked" : ""}><div><b>${t}</b><span>${d}</span></div></label>`).join("")}</div></div>
      <div class="panel"><h2>Limits</h2><div class="limits"><div><b>Movies</b><div class="lr"><input id="q-mq" type="number" min="0" value="${S.movieQuota || 0}"> requests every <input id="q-md" type="number" min="1" value="${S.movieDays || 7}"> days</div></div>
      <div><b>Series</b><div class="lr"><input id="q-tq" type="number" min="0" value="${S.tvQuota || 0}"> seasons every <input id="q-td" type="number" min="1" value="${S.tvDays || 7}"> days</div></div></div>
      <p class="mut" style="margin:12px 0 0">0 means no limit. Each person can have their own limits below.</p><div class="frow" style="margin-top:16px"><button id="acgo">Save</button><span id="acm"></span></div></div>
      <div class="panel flush ulist">${users.map((u) => `<div class="hrow"><span class="av" style="background:${gradient(u.name)}">${esc(initials(u.name))}</span><div class="g"><b>${esc(u.name)} <span class="mut" style="font-weight:500">· ${u.admin ? "Administrator: can do everything" : u.perms >= 0 ? "Own rules" : "Uses the defaults"}</span></b>
        ${u.admin ? "" : `<span>Movies: ${left(u.movies)} · Seasons: ${left(u.seasons)}${u.email ? " · " + esc(u.email) : ""}</span><div class="tags">${tags(u.effective)}</div>`}</div>${u.admin ? "" : `<button class="ghost sm" data-uacc="${u.id}">Change</button>`}</div>`).join("")}</div>` + foot;
    }
    return head + foot;
  });
}
