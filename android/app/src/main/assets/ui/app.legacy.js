// Made by scripts/legacy-js.sh from app.js (sha256 0adafdacc492034e5e4e4682f59561e858160f9cdfbb5e3a7d5627bed178d30a), for older TV browsers. Do not edit.
"use strict";
var __defProp = Object.defineProperty;
var __defProps = Object.defineProperties;
var __getOwnPropDescs = Object.getOwnPropertyDescriptors;
var __getOwnPropSymbols = Object.getOwnPropertySymbols;
var __hasOwnProp = Object.prototype.hasOwnProperty;
var __propIsEnum = Object.prototype.propertyIsEnumerable;
var __defNormalProp = (obj, key, value) => key in obj ? __defProp(obj, key, { enumerable: true, configurable: true, writable: true, value }) : obj[key] = value;
var __spreadValues = (a, b) => {
  for (var prop in b || (b = {}))
    if (__hasOwnProp.call(b, prop))
      __defNormalProp(a, prop, b[prop]);
  if (__getOwnPropSymbols)
    for (var prop of __getOwnPropSymbols(b)) {
      if (__propIsEnum.call(b, prop))
        __defNormalProp(a, prop, b[prop]);
    }
  return a;
};
var __spreadProps = (a, b) => __defProps(a, __getOwnPropDescs(b));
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
var _a;
const $ = (s, e = document) => e.querySelector(s), $$ = (s, e = document) => [...e.querySelectorAll(s)];
const esc = (s) => String(s != null ? s : "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
let PC = "PC";
const egPath = (win, other) => status.os && status.os !== "windows" ? other : win;
const enc = encodeURIComponent, undo = (s) => {
  try {
    return decodeURIComponent(s);
  } catch (e) {
    return s;
  }
};
const IC = {
  download: "M5 20h14v-2H5v2zM19 9h-4V3H9v6H5l7 7 7-7z",
  key: "M12.65 10A5.99 5.99 0 0 0 7 6c-3.31 0-6 2.69-6 6s2.69 6 6 6a5.99 5.99 0 0 0 5.65-4H17v4h4v-4h2v-4H12.65zM7 14c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2z",
  clock: "M11.99 2C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8zm.5-13H11v6l5.25 3.15.75-1.23-4.5-2.67z",
  db: "M2 20h20v-4H2v4zm2-3h2v2H4v-2zM2 4v4h20V4H2zm4 3H4V5h2v2zm-4 7h20v-4H2v4zm2-3h2v2H4v-2z",
  logs: "M14 17H4v2h10v-2zm6-8H4v2h16V9zM4 15h16v-2H4v2zM4 5v2h16V5H4z",
  backup: "M13 3a9 9 0 0 0-9 9H1l3.89 3.89.07.14L9 12H6c0-3.87 3.13-7 7-7s7 3.13 7 7-3.13 7-7 7c-1.93 0-3.68-.79-4.94-2.06l-1.42 1.42A8.954 8.954 0 0 0 13 21a9 9 0 0 0 0-18zm-1 5v5l4.28 2.54.72-1.21-3.5-2.08V8H12z",
  net: "M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 17.93c-3.95-.49-7-3.85-7-7.93 0-.62.08-1.21.21-1.79L9 15v1c0 1.1.9 2 2 2v1.93zm6.9-2.54c-.26-.81-1-1.39-1.9-1.39h-1v-3c0-.55-.45-1-1-1H8v-2h2c.55 0 1-.45 1-1V7h2c1.1 0 2-.9 2-2v-.41c2.93 1.19 5 4.06 5 7.41 0 2.08-.8 3.97-2.1 5.39z",
  tune: "M3 17v2h6v-2H3zM3 5v2h10V5H3zm10 16v-2h8v-2h-8v-2h-2v6h2zM7 9v2H3v2h4v2h2V9H7zm14 4v-2H11v2h10zm-6-4h2V7h4V5h-4V3h-2v6z",
  edit: "M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04a1 1 0 0 0 0-1.41l-2.34-2.34a1 1 0 0 0-1.41 0l-1.83 1.83 3.75 3.75 1.83-1.83z",
  person: "M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z",
  castic: "M21 3H3c-1.1 0-2 .9-2 2v3h2V5h18v14h-7v2h7c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2zM1 18v3h3c0-1.66-1.34-3-3-3zm0-4v2c2.76 0 5 2.24 5 5h2c0-3.87-3.13-7-7-7zm0-4v2a9 9 0 0 1 9 9h2c0-6.08-4.93-11-11-11z",
  livetv: "M21 6h-7.59l3.29-3.29L16 2l-4 4-4-4-.71.71L10.59 6H3a2 2 0 0 0-2 2v12c0 1.1.9 2 2 2h18c1.1 0 2-.9 2-2V8a2 2 0 0 0-2-2zm0 14H3V8h18v12zM9 10v8l7-4z",
  star: "M12 17.27L18.18 21l-1.64-7.03L22 9.24l-7.19-.61L12 2 9.19 8.63 2 9.24l5.46 4.73L5.82 21z",
  chev: "M10 6L8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z",
  copy: "M16 1H4c-1.1 0-2 .9-2 2v14h2V3h12V1zm3 4H8c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h11c1.1 0 2-.9 2-2V7c0-1.1-.9-2-2-2zm0 16H8V7h11v14z",
  power: "M13 3h-2v10h2V3zm4.83 2.17l-1.42 1.42C17.99 7.86 19 9.81 19 12c0 3.87-3.13 7-7 7s-7-3.13-7-7c0-2.19 1.01-4.14 2.58-5.42L6.17 5.17C4.23 6.82 3 9.26 3 12c0 4.97 4.03 9 9 9s9-4.03 9-9c0-2.74-1.23-5.18-3.17-6.83z",
  dash: "M3 13h8V3H3v10zm0 8h8v-6H3v6zm10 0h8V11h-8v10zm0-18v6h8V3h-8z",
  folder: "M10 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2h-8l-2-2z",
  users: "M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z",
  devices: "M4 6h18V4H4c-1.1 0-2 .9-2 2v11H0v3h14v-3H4V6zm19 2h-6c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h6c.55 0 1-.45 1-1V9c0-.55-.45-1-1-1zm-1 9h-4v-7h4v7z",
  update: "M21 10.12h-6.78l2.74-2.82c-2.73-2.7-7.15-2.8-9.88-.1-2.73 2.71-2.73 7.08 0 9.79s7.15 2.71 9.88 0C18.32 15.65 19 14.08 19 12.1h2c0 1.98-.88 4.55-2.64 6.29-3.51 3.48-9.21 3.48-12.72 0-3.5-3.47-3.53-9.11-.02-12.58s9.14-3.47 12.65 0L21 3v7.12z",
  home: "M10 20v-6h4v6h5v-8h3L12 3 2 12h3v8z",
  film: "M18 4l2 4h-3l-2-4h-2l2 4h-3l-2-4H8l2 4H7L5 4H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V4h-4z",
  tv: "M21 3H3a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h5v2h8v-2h5a2 2 0 0 0 2-2V5a2 2 0 0 0-2-2zm0 14H3V5h18v12z",
  music: "M12 3v10.55A4 4 0 1 0 14 17V7h4V3h-6z",
  bookmark: "M17 3H7a2 2 0 0 0-2 2v16l7-3 7 3V5a2 2 0 0 0-2-2z",
  plus: "M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z",
  search: "M15.5 14h-.79l-.28-.27A6.47 6.47 0 0 0 16 9.5 6.5 6.5 0 1 0 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z",
  gear: "M19.14 12.94c.04-.3.06-.61.06-.94s-.02-.64-.07-.94l2.03-1.58a.49.49 0 0 0 .12-.61l-1.92-3.32a.49.49 0 0 0-.59-.22l-2.39.96a7 7 0 0 0-1.62-.94l-.36-2.54a.48.48 0 0 0-.48-.41h-3.84a.48.48 0 0 0-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96a.48.48 0 0 0-.59.22L2.74 8.87a.48.48 0 0 0 .12.61l2.03 1.58c-.05.3-.09.63-.09.94s.02.64.07.94l-2.03 1.58a.49.49 0 0 0-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32a.48.48 0 0 0-.12-.61l-2.01-1.58zM12 15.6A3.6 3.6 0 1 1 12 8.4a3.6 3.6 0 0 1 0 7.2z",
  info: "M11 7h2v2h-2zm0 4h2v6h-2zm1-9a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm0 18a8 8 0 1 1 0-16 8 8 0 0 1 0 16z",
  down: "M7.41 8.59 12 13.17l4.59-4.58L18 10l-6 6-6-6z",
  play: "M8 5v14l11-7z",
  pause: "M6 19h4V5H6v14zm8-14v14h4V5h-4z",
  back: "M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.41-1.41L7.83 13H20v-2z",
  vol: "M3 9v6h4l5 5V4L7 9H3zm13.5 3A4.5 4.5 0 0 0 14 7.97v8.05c1.48-.73 2.5-2.25 2.5-4.02z",
  mute: "M16.5 12A4.5 4.5 0 0 0 14 7.97v2.21l2.45 2.45c.03-.2.05-.41.05-.63zM4.27 3L3 4.27 7.73 9H3v6h4l5 5v-6.73l4.25 4.25c-.67.52-1.42.93-2.25 1.18v2.06a8.99 8.99 0 0 0 3.69-1.81L19.73 21 21 19.73l-9-9L4.27 3zM12 4L9.91 6.09 12 8.18V4z",
  fs: "M7 14H5v5h5v-2H7v-3zm-2-4h2V7h3V5H5v5zm12 7h-3v2h5v-5h-2v3zM14 5v2h3v3h2V5h-5z",
  cc: "M19 4H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2zm-8 7H9.5v-.5h-2v3h2V13H11v1c0 .55-.45 1-1 1H7a1 1 0 0 1-1-1v-4c0-.55.45-1 1-1h3c.55 0 1 .45 1 1v1zm7 0h-1.5v-.5h-2v3h2V13H18v1c0 .55-.45 1-1 1h-3a1 1 0 0 1-1-1v-4c0-.55.45-1 1-1h3c.55 0 1 .45 1 1v1z",
  next: "M6 18l8.5-6L6 6v12zM16 6v12h2V6h-2z",
  prev: "M6 6h2v12H6zm3.5 6l8.5 6V6z",
  close: "M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z",
  check: "M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z",
  left: "M15.41 7.41L14 6l-6 6 6 6 1.41-1.41L10.83 12z",
  right: "M10 6L8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z",
  lock: "M18 8h-1V6a5 5 0 0 0-10 0v2H6a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V10a2 2 0 0 0-2-2zM9 6a3 3 0 0 1 6 0v2H9V6z",
  shuffle: "M10.59 9.17L5.41 4 4 5.41l5.17 5.17 1.42-1.41zM14.5 4l2.04 2.04L4 18.59 5.41 20 17.96 7.46 20 9.5V4h-5.5zm.33 9.41l-1.41 1.41 3.13 3.13L14.5 20H20v-5.5l-2.04 2.04-3.13-3.13z",
  menu: "M3 18h18v-2H3v2zm0-5h18v-2H3v2zm0-7v2h18V6H3z",
  replay: "M12 5V1L7 6l5 5V7c3.31 0 6 2.69 6 6s-2.69 6-6 6-6-2.69-6-6H4c0 4.42 3.58 8 8 8s8-3.58 8-8-3.58-8-8-8z",
  sort: "M3 18h6v-2H3v2zM3 6v2h18V6H3zm0 7h12v-2H3v2z",
  list: "M3 13h2v-2H3v2zm0 4h2v-2H3v2zm0-8h2V7H3v2zm4 4h14v-2H7v2zm0 4h14v-2H7v2zM7 7v2h14V7H7z",
  warn: "M1 21h22L12 2 1 21zm12-3h-2v-2h2v2zm0-4h-2v-4h2v4z",
  spark: "M10 3l1.9 5.6L17.5 10.5l-5.6 1.9L10 18l-1.9-5.6L2.5 10.5l5.6-1.9zM18 13l.95 2.55L21.5 16.5l-2.55.95L18 20l-.95-2.55L14.5 16.5l2.55-.95zM18 2l.7 1.8 1.8.7-1.8.7L18 7l-.7-1.8-1.8-.7 1.8-.7z",
  calendar: "M19 4h-1V2h-2v2H8V2H6v2H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2zm0 16H5V10h14v10zm0-12H5V6h14v2zM7 12h5v5H7z"
};
const cssURL = (u) => `url("${String(u || "").replace(/["'\\\n\r]/g, (c) => ({ '"': "%22", "'": "%27", "\\": "%5C" })[c] || "")}")`;
const ic = (n, sz = 22) => `<svg viewBox="0 0 24 24" width="${sz}" height="${sz}" fill="currentColor" aria-hidden="true"><path d="${IC[n]}"/></svg>`;
const clock = (s) => {
  s = Math.max(0, Math.round(s || 0));
  const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60), x = s % 60;
  return (h ? h + ":" + String(m).padStart(2, "0") : m) + ":" + String(x).padStart(2, "0");
};
const dur = (s) => {
  s = Math.round(s || 0);
  if (!s) return "";
  if (s < 60) return s + "s";
  const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60);
  return h ? `${h}h ${m}m` : `${m}m`;
};
const store = { get: (k, d) => {
  var _a2;
  try {
    return (_a2 = JSON.parse(localStorage.getItem("aurora." + k))) != null ? _a2 : d;
  } catch (e) {
    return d;
  }
}, set: (k, v) => localStorage.setItem("aurora." + k, JSON.stringify(v)) };
const hue = (s) => {
  let h = 0;
  for (const c of String(s)) h = (h * 31 + c.charCodeAt(0)) % 360;
  return h;
};
const gradient = (s) => `linear-gradient(135deg,hsl(${hue(s)} 55% 38%),hsl(${(hue(s) + 50) % 360} 60% 22%))`;
const RQ_HOST = { base: "/rq", app: "aurora", reload: () => boot(), settingsHref: (t) => (me && me.requestsUrl || "") + "/#/settings/" + t };
let me = null, libs = [], status = {}, navId = 0, myList = /* @__PURE__ */ new Set(), featTimer = 0, prefs = {}, liveInfo = { total: 0 };
const LANGS = [["eng", "English", "en"], ["spa", "Spanish", "es"], ["fre", "French", "fr", "fra"], ["ger", "German", "de", "deu"], ["ita", "Italian", "it"], ["por", "Portuguese", "pt"], ["jpn", "Japanese", "ja"], ["kor", "Korean", "ko"], ["chi", "Chinese", "zh", "zho"], ["rus", "Russian", "ru"], ["hin", "Hindi", "hi"], ["ara", "Arabic", "ar"], ["dut", "Dutch", "nl", "nld"], ["swe", "Swedish", "sv"], ["pol", "Polish", "pl"], ["tur", "Turkish", "tr"]];
const langIs = (have, want) => {
  have = (have || "").toLowerCase().slice(0, 3);
  if (!have || !want) return false;
  const l = LANGS.find((x) => x[0] === want);
  return l ? l.some((c, i) => i !== 1 && c === have) : have === want;
};
const cueStyle = () => ({ size: { small: 80, large: 135, huge: 175 }[prefs.subSize] || 100, color: prefs.subColor === "yellow" ? "#ffe45c" : "#fff", bg: prefs.subBack === "shadow" ? "transparent" : "#000b", shadow: prefs.subBack === "shadow" ? "0 0 4px #000,0 0 4px #000,1px 1px 3px #000" : "none" });
function applyPrefs() {
  let st = $("#cuecss");
  if (!st) {
    st = document.createElement("style");
    st.id = "cuecss";
    document.head.append(st);
  }
  const c = cueStyle();
  st.textContent = `#video::cue{font-size:${c.size * 1.3 / 100}em;color:${c.color};background:${c.bg};text-shadow:${c.shadow}}`;
}
function savePrefs(patch) {
  return __async(this, null, function* () {
    Object.assign(prefs, patch);
    applyPrefs();
    try {
      yield api("/prefs", "PUT", prefs);
      toast("Saved");
    } catch (e) {
      toast(e.message, { type: "error" });
    }
  });
}
function api(path, method = "GET", body) {
  return __async(this, null, function* () {
    const r = yield fetch("/api" + path, { method, headers: body ? { "Content-Type": "application/json" } : {}, body: body ? JSON.stringify(body) : void 0 });
    const j = yield r.json().catch(() => ({}));
    if (!r.ok) {
      if (r.status === 401 && me) {
        me = null;
        boot();
      }
      const e = new Error(j.error || r.statusText);
      e.status = r.status;
      throw e;
    }
    return j;
  });
}
function toast(msg, o = {}) {
  const t = document.createElement("div");
  t.className = "toast " + (o.type || "");
  t.innerHTML = `<span>${esc(msg)}</span>${o.action ? `<button>${esc(o.action.label)}</button>` : ""}`;
  if (o.action) t.querySelector("button").onclick = () => {
    o.action.fn();
    t.remove();
  };
  $("#toasts").appendChild(t);
  setTimeout(() => t.remove(), o.ms || 4500);
}
function popup(anchor, items, host = anchor.parentElement) {
  var _a2;
  $$(".popup").forEach((p2) => p2.remove());
  const p = document.createElement("div");
  p.className = "popup";
  items.forEach((it) => {
    if (it === "-") return p.appendChild(document.createElement("hr"));
    const d = document.createElement("div");
    d.textContent = it.label;
    if (it.on) d.className = "on";
    d.tabIndex = 0;
    d.setAttribute("role", "menuitem");
    d.onclick = (e) => {
      e.stopPropagation();
      p.remove();
      if (dpad && anchor.isConnected) anchor.focus({ preventScroll: true });
      it.fn();
    };
    p.appendChild(d);
  });
  p.anchor = anchor;
  host.appendChild(p);
  if (dpad) (_a2 = p.querySelector("div")) == null ? void 0 : _a2.focus({ preventScroll: true });
  setTimeout(() => document.addEventListener("click", () => p.remove(), { once: true }), 0);
}
function hideSplash() {
  const A2 = window.auroraSplash;
  if (A2 && A2.full && !A2.ended) {
    A2.ready = true;
    return;
  }
  const s = $("#splash");
  if (!s || s.dataset.going) return;
  s.dataset.going = 1;
  setTimeout(() => {
    s.classList.add("out");
    setTimeout(() => s.remove(), 600);
  }, Math.max(0, 900 - performance.now()));
}
setTimeout(hideSplash, 6e3);
function boot() {
  return __async(this, null, function* () {
    var _a2;
    status = yield (yield fetch("/api/status")).json();
    PC = egPath("PC", "computer");
    try {
      me = yield api("/me");
    } catch (e) {
      me = null;
    }
    RQ.me = me && me.requests ? yield api("/rq/me").catch(() => null) : null;
    $("#bar").hidden = $("#side").hidden = !me;
    if (!me) $("#bell").hidden = true;
    document.body.classList.toggle("in", !!me);
    if (!me) return renderLogin();
    [libs, , prefs, liveInfo] = yield Promise.all([api("/libraries"), loadMyList(), api("/prefs").catch(() => ({})), api("/live/groups").catch(() => ({ total: 0 }))]);
    applyPrefs();
    const initials = me.name.trim().split(/\s+/).map((w) => w[0]).join("").slice(0, 2).toUpperCase();
    $("#usermenu").innerHTML = `<span class="av">${esc(initials)}</span><span class="un">${esc(me.name)}</span>${ic("down", 18)}`;
    $("#usermenu").setAttribute("aria-label", "Account: " + me.name);
    $("#srvver").textContent = "Running · v" + status.version;
    const kindIcon = { movie: "film", show: "tv", music: "music" };
    const link = (r, icon, label) => `<a href="#${r}" data-r="${r}">${ic(icon, 24)}<span>${esc(label)}</span></a>`;
    const watchable = libs.some((l) => l.kind !== "music"), hasShows = libs.some((l) => l.kind === "show");
    $("#nav").innerHTML = link("/", "home", "Home") + (watchable ? link("/foryou", "spark", "For You") : "") + libs.map((l) => link("/lib/" + l.id, kindIcon[l.kind] || "film", l.name)).join("") + (hasShows || liveInfo.total ? link("/calendar", "calendar", "Calendar") : "") + (liveInfo.total || passLocked() && me.admin ? link("/live", "livetv", "Live TV") : "") + link("/mylist", "bookmark", "My List") + (reqOn() ? link("/discover", "explore", "Discover") + link("/requests", "inbox", "Requests") : "") + `<a href="#/search" data-r="/search" id="navsearch">${ic("search", 24)}<span>Search</span></a>` + link("/admin", "gear", "Settings") + `<a href="#" id="navmore" role="button" aria-haspopup="menu" hidden>${ic("list", 24)}<span>More</span></a>`;
    $("#navmore").onclick = (e) => {
      e.preventDefault();
      e.stopPropagation();
      const more = $("#navmore"), r = more.getBoundingClientRect();
      popup(more, $$("#nav a[hidden]:not(#navmore)").map((a) => ({ label: a.textContent.trim(), on: a.classList.contains("on"), fn: () => {
        location.hash = a.getAttribute("href");
      } })), document.body);
      $(".popup").style.cssText = `position:fixed;top:${Math.round(r.bottom + 8)}px;left:${Math.round(Math.min(r.left, innerWidth - 240))}px;right:auto`;
    };
    fitNav();
    (_a2 = document.fonts) == null ? void 0 : _a2.ready.then(fitNav);
    $("#navsearch").onclick = (e) => {
      e.preventDefault();
      $("#bar").classList.add("searching");
      $("#search").focus();
    };
    $("#bell").hidden = !reqOn();
    initCast();
    rqPoll();
    route();
  });
}
function renderLogin() {
  document.title = "Aurora Media Server";
  hideSplash();
  const setup = status.needsSetup;
  $("#app").innerHTML = `<div class="panel center"><svg class="logo lword" aria-hidden="true" viewBox="113.5 21 333.0 80" aria-label="Aurora Media Server"><defs><linearGradient id="awgl" x1="0" y1="0" x2="1" y2="0" gradientUnits="objectBoundingBox"><stop offset="0" stop-color="#5eead4"/><stop offset=".55" stop-color="#7aa8ff"/><stop offset="1" stop-color="#8b7bff"/></linearGradient></defs><path d="M134.95 22.47 118.57 66.29 114.50999999999999 67.13V70.0H128.23V67.13L123.67999999999999 66.78L122.97999999999999 65.8L127.94999999999999 52.43H144.47L149.51 65.8L149.01999999999998 66.78L144.68 67.13V70.0H160.57V67.13L156.37 66.29L139.57 22.47ZM136.07 29.819999999999993 143.28 49.209999999999994H129.14ZM171.55 23.029999999999994V25.83L175.54000000000002 26.249999999999993L176.73000000000002 27.229999999999997V53.2C176.73000000000002 58.379999999999995 177.08 62.23 179.81 65.52C182.47000000000003 68.74 187.65 70.84 194.3 70.84C200.95000000000002 70.84 206.13000000000002 68.74 208.79000000000002 65.52C211.52 62.23 211.87 58.31 211.87 53.2V27.72L213.13000000000002 26.459999999999994L217.33 25.83V23.029999999999994H202.56V25.83L206.76000000000002 26.459999999999994L208.09000000000003 27.72V52.56999999999999C208.09000000000003 62.089999999999996 204.45000000000002 66.5 195.63000000000002 66.5C186.67000000000002 66.5 183.10000000000002 62.089999999999996 183.10000000000002 52.56999999999999V27.229999999999997L184.36 26.249999999999993L188.70000000000002 25.83V23.029999999999994ZM230.69000000000003 23.029999999999994V25.83L234.68000000000004 26.249999999999993L235.87000000000003 27.229999999999997V65.8L234.68000000000004 66.78L230.69000000000003 67.13V70.0H247.35000000000002V67.13L243.36 66.78L242.17000000000002 65.8V49.14C243.43000000000004 49.06999999999999 244.62000000000003 49.0 245.67000000000002 49.0C252.04000000000002 49.0 254.77000000000004 50.81999999999999 256.66 56.56C258.13000000000005 61.04 258.41 65.59 261.77000000000004 68.53C263.38 69.93 265.69000000000005 70.56 268.84000000000003 70.56C270.45000000000005 70.56 272.20000000000005 70.35 274.3 69.93V67.27C274.09000000000003 67.27 273.88000000000005 67.27 273.67 67.27C268.35 67.27 266.11 66.43 264.57000000000005 62.3C263.31000000000006 59.01 263.24 55.16 261.28000000000003 51.94C259.88000000000005 49.629999999999995 257.5 48.16 254.07000000000002 47.25C261.63 45.56999999999999 265.41 41.65 265.41 35.629999999999995C265.41 27.019999999999996 259.88000000000005 23.029999999999994 248.54000000000002 23.029999999999994ZM242.17000000000002 26.249999999999993H245.53000000000003C254.21000000000004 26.249999999999993 258.41 28.909999999999997 258.41 36.19C258.41 43.12 254.42000000000002 45.849999999999994 246.02000000000004 45.849999999999994C245.60000000000002 45.849999999999994 244.34000000000003 45.849999999999994 242.17000000000002 45.78ZM309.22 21.839999999999996C303.20000000000005 21.839999999999996 297.95000000000005 23.939999999999998 293.75 27.999999999999993C289.06 32.55 286.61 38.849999999999994 286.61 46.48C286.61 54.11 289.06 60.48 293.82000000000005 65.1C297.88 69.02 303.27000000000004 71.12 309.22 71.12C317.34000000000003 71.12 324.34000000000003 67.06 328.26000000000005 60.34C330.64000000000004 56.28 331.83000000000004 51.66 331.83000000000004 46.48C331.83000000000004 38.849999999999994 329.31 32.55 324.62 27.999999999999993C320.42 23.939999999999998 315.24 21.839999999999996 309.22 21.839999999999996ZM309.22 25.619999999999997C318.25 25.619999999999997 324.48 33.459999999999994 324.48 46.48C324.48 59.5 318.25 67.41 309.22 67.41C300.12 67.41 293.89000000000004 59.5 293.89000000000004 46.48C293.89000000000004 33.31999999999999 300.12 25.619999999999997 309.22 25.619999999999997ZM347.08000000000004 23.029999999999994V25.83L351.07000000000005 26.249999999999993L352.26000000000005 27.229999999999997V65.8L351.07000000000005 66.78L347.08000000000004 67.13V70.0H363.74000000000007V67.13L359.75000000000006 66.78L358.56000000000006 65.8V49.14C359.82000000000005 49.06999999999999 361.01000000000005 49.0 362.06000000000006 49.0C368.43000000000006 49.0 371.16 50.81999999999999 373.05000000000007 56.56C374.52000000000004 61.04 374.80000000000007 65.59 378.16 68.53C379.77000000000004 69.93 382.08000000000004 70.56 385.23 70.56C386.84000000000003 70.56 388.59000000000003 70.35 390.69000000000005 69.93V67.27C390.48 67.27 390.27000000000004 67.27 390.06000000000006 67.27C384.74000000000007 67.27 382.50000000000006 66.43 380.96000000000004 62.3C379.70000000000005 59.01 379.63000000000005 55.16 377.6700000000001 51.94C376.27000000000004 49.629999999999995 373.89000000000004 48.16 370.46000000000004 47.25C378.02000000000004 45.56999999999999 381.80000000000007 41.65 381.80000000000007 35.629999999999995C381.80000000000007 27.019999999999996 376.27000000000004 23.029999999999994 364.93000000000006 23.029999999999994ZM358.56000000000006 26.249999999999993H361.92C370.6 26.249999999999993 374.80000000000007 28.909999999999997 374.80000000000007 36.19C374.80000000000007 43.12 370.81000000000006 45.849999999999994 362.41 45.849999999999994C361.99000000000007 45.849999999999994 360.73 45.849999999999994 358.56000000000006 45.78ZM419.87000000000006 22.47 403.49000000000007 66.29 399.43000000000006 67.13V70.0H413.1500000000001V67.13L408.6000000000001 66.78L407.9000000000001 65.8L412.87000000000006 52.43H429.39000000000004L434.43000000000006 65.8L433.94000000000005 66.78L429.6000000000001 67.13V70.0H445.49000000000007V67.13L441.2900000000001 66.29L424.49000000000007 22.47ZM420.99000000000007 29.819999999999993 428.20000000000005 49.209999999999994H414.06000000000006Z" fill="#ffffff"/><rect x="114.5" y="93" width="58.3" height="2" rx="1" fill="url(#awgl)"/><rect x="387.2" y="93" width="58.3" height="2" rx="1" fill="url(#awgl)"/><path d="M190.7655859375 99.0H192.2831640625V93.517578125C192.2831640625 92.73828125 192.248984375 91.4326171875 192.221640625 90.3662109375C192.6112890625 91.6240234375 193.014609375 92.90234375 193.24703125 93.517578125L195.3593359375 99.0H196.69234375L198.7773046875 93.517578125C199.0097265625 92.8818359375 199.4335546875 91.5693359375 199.795859375 90.33203125C199.7753515625 91.466796875 199.741171875 92.765625 199.741171875 93.517578125V99.0H201.2929296875V88.814453125H198.9823828125L196.7948828125 94.6591796875C196.596640625 95.2197265625 196.2753515625 96.3544921875 196.03609375 97.263671875C195.803671875 96.333984375 195.4823828125 95.2060546875 195.284140625 94.6591796875L193.0624609375 88.814453125H190.7655859375ZM210.541953125 99.0H216.995078125V97.66015625H212.100546875V94.5224609375H216.612265625V93.189453125H212.100546875V90.154296875H216.9540625V88.814453125H210.541953125ZM229.299765625 99.0C232.3964453125 99.0 234.194296875 97.0791015625 234.194296875 93.8935546875C234.194296875 90.728515625 232.3964453125 88.814453125 229.39546875 88.814453125H225.9843359375V99.0ZM227.5429296875 97.6328125V90.181640625H229.2929296875C231.514609375 90.181640625 232.663046875 91.5009765625 232.663046875 93.8935546875C232.663046875 96.306640625 231.514609375 97.6328125 229.2108984375 97.6328125ZM244.6464453125 88.814453125H243.0878515625V99.0H244.6464453125ZM253.1230078125 99.0H254.811484375L255.7206640625 96.3134765625H259.72652343749996L260.66304687499996 99.0H262.35152343749996L258.66011718749996 88.814453125H256.74605468749996ZM256.16499999999996 95.0146484375 256.73238281249996 93.3330078125C256.98531249999996 92.5537109375 257.29976562499996 91.494140625 257.69624999999996 90.0380859375C258.09957031249996 91.48046875 258.40718749999996 92.51953125 258.68062499999996 93.3330078125L259.26851562499996 95.0146484375ZM285.1660546875 99.1708984375C287.5586328125 99.1708984375 288.9394921875 97.9130859375 288.9394921875 96.18359375C288.9394921875 94.3447265625 287.305703125 93.6474609375 286.006875 93.3125L285.0156640625 93.052734375C284.2363671875 92.84765625 283.1836328125 92.4853515625 283.1836328125 91.521484375C283.1836328125 90.66015625 283.9629296875 90.03125 285.200234375 90.03125C286.3555078125 90.03125 287.18265625 90.564453125 287.2851953125 91.494140625H288.8027734375C288.754921875 89.8740234375 287.3262109375 88.677734375 285.2344140625 88.677734375C283.1836328125 88.677734375 281.6250390625 89.8466796875 281.6250390625 91.6103515625C281.6250390625 93.0048828125 282.6094140625 93.859375 284.2773828125 94.3037109375L285.4668359375 94.6318359375C286.5605859375 94.92578125 287.40140625 95.2744140625 287.40140625 96.1630859375C287.40140625 97.1474609375 286.4512109375 97.8037109375 285.15921875 97.8037109375C283.9834375 97.8037109375 282.9990625 97.2841796875 282.9101953125 96.169921875H281.344765625C281.44046875 98.029296875 282.876015625 99.1708984375 285.1660546875 99.1708984375ZM297.79203125 99.0H304.24515625V97.66015625H299.350625V94.5224609375H303.86234375V93.189453125H299.350625V90.154296875H304.204140625V88.814453125H297.79203125ZM313.2344140625 99.0H314.7930078125V95.1513671875H316.8711328125C316.8984765625 95.1513671875 316.93265625 95.1513671875 316.96 95.1513671875L319.024453125 99.0H320.7949609375L318.5527734375 94.884765625C319.790078125 94.419921875 320.4121484375 93.380859375 320.4121484375 92.013671875C320.4121484375 90.1337890625 319.243203125 88.814453125 316.8848046875 88.814453125H313.2344140625ZM314.7930078125 93.818359375V90.1474609375H316.7070703125C318.2109765625 90.1474609375 318.833046875 90.865234375 318.833046875 92.013671875C318.833046875 93.1552734375 318.2109765625 93.818359375 316.7207421875 93.818359375ZM332.2109765625 99.0H334.118203125L337.754921875 88.814453125H336.0664453125L334.1387109375 94.4814453125C333.88578125 95.25390625 333.571328125 96.2998046875 333.17484375 97.7490234375C332.7715234375 96.3271484375 332.450234375 95.25390625 332.19046875 94.4814453125L330.208046875 88.814453125H328.52640625ZM346.231484375 99.0H352.684609375V97.66015625H347.790078125V94.5224609375H352.301796875V93.189453125H347.790078125V90.154296875H352.64359375V88.814453125H346.231484375ZM361.6738671875 99.0H363.2324609375V95.1513671875H365.3105859375C365.3379296875 95.1513671875 365.372109375 95.1513671875 365.399453125 95.1513671875L367.46390625 99.0H369.2344140625L366.9922265625 94.884765625C368.22953125 94.419921875 368.8516015625 93.380859375 368.8516015625 92.013671875C368.8516015625 90.1337890625 367.68265625 88.814453125 365.3242578125 88.814453125H361.6738671875ZM363.2324609375 93.818359375V90.1474609375H365.1465234375C366.6504296875 90.1474609375 367.2725 90.865234375 367.2725 92.013671875C367.2725 93.1552734375 366.6504296875 93.818359375 365.1601953125 93.818359375Z" fill="#5eead4"/></svg><h2 style="text-align:center">${setup ? "Welcome to Aurora" : "Sign in"}</h2>
    ${setup ? '<p class="mut" style="text-align:center">Create the administrator account to get started.</p>' : ""}
    <div class="frow"><input id="u" type="text" placeholder="Username" autocomplete="username" style="flex:1"${dpad ? "" : " autofocus"}></div>
    <div class="frow"><input id="p" type="password" placeholder="Password${setup ? " (min 6 characters)" : ""}" autocomplete="${setup ? "new" : "current"}-password" style="flex:1"></div>
    <div class="frow"><button id="go" style="flex:1">${setup ? "Create account" : "Sign in"}</button></div><div id="e" class="err"></div>
    <p class="mut" style="text-align:center;font-size:13px">Aurora Media Server v${esc(status.version)}</p></div>`;
  const go = () => __async(this, null, function* () {
    try {
      yield api(setup ? "/setup" : "/login", "POST", { name: $("#u").value, password: $("#p").value });
      boot();
    } catch (e) {
      $("#e").textContent = e.message;
    }
  });
  $("#go").onclick = go;
  $("#p").onkeydown = (e) => {
    if (e.key === "Enter") go();
  };
  $("#u").onkeydown = (e) => {
    if (e.key === "Enter" && e.target.value.trim()) $("#p").focus();
  };
  if (dpad) dpadFocus($("#u"));
}
$("#msearch").innerHTML = ic("search", 22);
$("#setlink").innerHTML = ic("gear", 22);
$("#msearch").onclick = () => {
  $("#bar").classList.add("searching");
  $("#search").focus();
};
$("#search").addEventListener("blur", () => setTimeout(() => {
  if (!$("#search").value) $("#bar").classList.remove("searching");
}, 200));
window.addEventListener("hashchange", () => {
  $("#bar").classList.remove("searching");
});
$("#usermenu").onclick = (e) => {
  e.stopPropagation();
  popup($("#usermenu"), [
    ...me.admin ? [{ label: "Admin dashboard", fn: () => location.hash = "/admin/overview" }] : [],
    { label: "My preferences", fn: () => location.hash = "/admin/playback" },
    { label: "Change password", fn: () => location.hash = "/admin/profile" },
    ...installEvt ? [{ label: "Install Aurora as an app", fn: () => installEvt.prompt() }] : [],
    "-",
    { label: "Sign out", fn: () => __async(this, null, function* () {
      yield api("/logout", "POST");
      stopAll();
      me = null;
      boot();
    }) }
  ], $("#usermenu").parentElement);
  $(".popup").style.cssText = "right:24px;top:60px;position:fixed";
};
const thumbOf = (m) => m.kind === "music" ? "" : `/api/media/${m.id}/thumb`;
const phArt = (title, poster) => `<div class="ph gen">${artFor(title)}${poster ? `<div class="gtt"><b>${esc(title)}</b></div>` : ""}</div>`;
const imgTag = (src) => src ? `<img loading="lazy" src="${esc(src)}" alt="" onload="this.classList.add('in')" onerror="this.remove()">` : "";
const wideArt = (m) => m.backdrop || thumbOf(m) || m.poster || "";
const firstGenre = (m) => (m.genres || "").split(",")[0].trim();
const minsLeft = (m) => m.duration && m.position ? Math.max(1, Math.round((m.duration - m.position) / 60)) + " min left" : "";
function cardItem(m, o = {}) {
  const wide = o.ratio === "w";
  const pct = m.duration && m.position ? Math.min(100, m.position / m.duration * 100) : 0;
  const title = m.kind === "show" ? m.show : m.title;
  const target = o.play ? `data-play="${m.id}" tabindex="0"` : `href="#/item/${m.id}"`;
  const watched = m.watched ? `<span class="badge">${ic("check", 14)}</span>` : "";
  const bar = pct ? `<div class="bar"><i style="width:${pct}%"></i></div>` : "";
  if (wide) {
    const left = o.play && pct ? minsLeft(m) : "";
    const sub2 = m.kind === "show" ? [`S${m.season} · E${m.episode}`, left || esc(m.title)].filter(Boolean).join(" · ") : [m.year, left || firstGenre(m) || dur(m.duration)].filter(Boolean).join(" · ");
    return `<a class="card w" ${target} title="${esc(title)}">
      <div class="thumb">${phArt(title)}${imgTag(wideArt(m))}${watched}${m.kind === "show" ? `<span class="epb">S${m.season} E${m.episode}</span>` : ""}
      <button class="pbtn" data-play="${m.id}" aria-label="Play ${esc(title)}">${ic("play", 22)}</button>${bar}</div>
      <div class="t">${esc(title)}</div><div class="s">${sub2}</div></a>`;
  }
  const src = m.poster || thumbOf(m);
  const sub = m.kind === "show" ? `S${m.season} · E${m.episode}` : m.kind === "music" ? esc(m.artist) : [m.year, firstGenre(m) || dur(m.duration)].filter(Boolean).join(" · ");
  return `<a class="card" ${target}>
    <div class="thumb">${phArt(title, true)}${imgTag(src)}${watched}
    <button class="pbtn" data-play="${m.id}" aria-label="Play">${ic("play", 28)}</button>${bar}</div>
    <div class="t" title="${esc(title)}">${esc(title)}</div><div class="s">${sub}</div></a>`;
}
const showArt = (s) => s.backdrop || (s.thumbId ? `/api/media/${s.thumbId}/thumb` : "") || s.poster || "";
const showSub = (s) => [s.year, s.seasons ? `${s.seasons} season${s.seasons === 1 ? "" : "s"}` : `${s.episodes} episode${s.episodes === 1 ? "" : "s"}`].filter(Boolean).join(" · ");
const cardShow = (s, wide) => wide === true ? `<a class="card w" href="#/show/${enc(s.name)}" title="${esc(s.name)}"><div class="thumb">${phArt(s.name)}${imgTag(showArt(s))}</div><div class="t">${esc(s.name)}</div><div class="s">${showSub(s)}</div></a>` : `<a class="card" href="#/show/${enc(s.name)}"><div class="thumb">${phArt(s.name, true)}${imgTag(s.poster || (s.thumbId ? `/api/media/${s.thumbId}/thumb` : ""))}</div><div class="t" title="${esc(s.name)}">${esc(s.name)}</div><div class="s">${showSub(s)}</div></a>`;
function loadMyList() {
  return __async(this, null, function* () {
    try {
      myList = new Set((yield api("/mylist")).map((e) => e.kind + ":" + e.ref));
    } catch (e) {
      myList = /* @__PURE__ */ new Set();
    }
  });
}
const listBtn = (key, cls = "round") => `<button class="${cls} ${myList.has(key) ? "on" : ""}" data-list="${esc(key)}" title="${myList.has(key) ? "Remove from My List" : "Add to My List"}" aria-label="${myList.has(key) ? "Remove from My List" : "Add to My List"}">${ic(myList.has(key) ? "check" : "plus", 22)}${cls.split(" ").includes("round") ? "" : `<span>&nbsp;${myList.has(key) ? "In My List" : "My List"}</span>`}</button>`;
function toggleList(key) {
  return __async(this, null, function* () {
    const i = key.indexOf(":"), on = !myList.has(key);
    yield api("/mylist", on ? "PUT" : "DELETE", { kind: key.slice(0, i), ref: key.slice(i + 1) });
    on ? myList.add(key) : myList.delete(key);
    $$("[data-list]").forEach((b) => {
      if (b.dataset.list !== key) return;
      const n = document.createElement("div");
      n.innerHTML = listBtn(key, [...b.classList].filter((c) => c !== "on").join(" ") || "round");
      const nb = n.firstElementChild;
      b.className = nb.className;
      b.title = nb.title;
      b.setAttribute("aria-label", nb.getAttribute("aria-label"));
      b.innerHTML = nb.innerHTML;
    });
    toast(on ? "Added to My List" : "Removed from My List");
    if (location.hash === "#/mylist") route();
  });
}
function cardAlbum(a) {
  return `<a class="card album" href="#/album/${enc(a.artist)}/${enc(a.album)}"><div class="thumb" style="background:${gradient(a.album + a.artist)}">${esc((a.album || "?")[0].toUpperCase())}</div><div class="t">${esc(a.album || "Unknown album")}</div><div class="s">${esc(a.artist || "Unknown artist")} · ${a.tracks.length} tracks</div></a>`;
}
const ratioOf = (items) => items.some((i) => i.poster) ? "p" : "w";
const metaLine = (tags, rating) => [...tags.filter(Boolean).map((t) => `<span>${esc(t)}</span>`), rating ? `<span class="star"><b>★</b> ${(+rating).toFixed(1)}</span>` : ""].filter(Boolean).join('<i class="dot"></i>');
const techCache = /* @__PURE__ */ new Map();
function techInfo(id) {
  if (!techCache.has(id)) techCache.set(id, api(`/media/${id}/streams`).catch(() => ({})));
  return techCache.get(id);
}
function techChips(id) {
  return __async(this, null, function* () {
    const st = yield techInfo(id);
    if (!st || !st.video) return "";
    const v = st.video, h = v.height, w = v.width, res = w >= 3800 || h >= 2e3 ? "4K" : w >= 1900 || h >= 1e3 ? "HD" : "";
    const a = (st.audio || []).find((x) => x.default) || (st.audio || [])[0], ch = a && { 6: "5.1", 8: "7.1" }[a.channels];
    return [res, v.hdr, v.atmos ? "Dolby Atmos" : ch ? ch : ""].filter(Boolean).map((x) => `<span class="chip">${esc(x)}</span>`).join("");
  });
}
function row(title, html, href) {
  return `<div class="rowhead"><h2>${esc(title)}</h2><button class="ib" data-scroll="-1" aria-label="Scroll left">${ic("left")}</button><button class="ib" data-scroll="1" aria-label="Scroll right">${ic("right")}</button>${href ? `<a class="seeall" href="${href}">See All ${ic("right", 18)}</a>` : ""}</div><div class="rowscroll">${html}</div>`;
}
const skeleton = () => `<div class="sk" style="height:34px;width:240px;margin:20px 0"></div><div class="grid p">${Array(12).fill('<div class="sk" style="aspect-ratio:2/3"></div>').join("")}</div>`;
const SITE = "https://aurora-media-server.org";
const passLocked = () => !!status.passRequired && !status.pass;
const passWall = (what) => `<div class="empty passwall"><div class="passbadge">${ic("key", 34)}</div><h2>${what} part of Aurora Pass</h2>` + (me.admin ? `<p>Aurora Pass adds live TV and recording, watching away from home and faster conversion with your graphics card.</p><p><a href="#/admin/pass"><button>Enter your key</button></a> <a href="${SITE}/pricing.html" target="_blank" rel="noopener"><button class="ghost">See plans</button></a></p>` : "<p>Ask the person who runs this server to add Aurora Pass.</p>") + "</div>";
const empty = (icon, msg, extra = "") => `<div class="empty"><div class="big">${ic(icon, 40)}</div><div>${msg}</div>${extra}</div>`;
function focusKey(el) {
  if (!el || el === document.body || !$("#app").contains(el)) return null;
  if (el.id) return "#" + CSS.escape(el.id);
  const a = [...el.attributes].find((x) => x.name.startsWith("data-")) || el.getAttributeNode("href");
  return a ? `${el.tagName.toLowerCase()}[${a.name}="${CSS.escape(a.value)}"]` : null;
}
const editing = () => $$("#app input, #app textarea, #app select").some((e) => e === document.activeElement || (e.tagName === "SELECT" ? [...e.options].some((o) => o.selected !== o.defaultSelected) : e.type === "checkbox" || e.type === "radio" ? e.checked !== e.defaultChecked : e.value !== e.defaultValue));
let lastRoute = null;
const spots = /* @__PURE__ */ new Map();
function route() {
  return __async(this, null, function* () {
    var _a2, _b, _c;
    const raw = location.hash.slice(1), id = ++navId, h = (undo(raw) || "/").replace(/(.)\/+$/, "$1"), app = $("#app");
    const again = raw === lastRoute && !!me, y = scrollY, keep = again ? focusKey(document.activeElement) : null;
    if (!again && lastRoute) spots.set(lastRoute, { y, key: focusKey(document.activeElement) || (lastStop.hash === "#" + lastRoute ? lastStop.key : null) });
    lastRoute = raw;
    clearInterval(featTimer);
    document.body.classList.toggle("home", h === "/");
    $$("#nav a").forEach((a) => a.classList.toggle("on", a.dataset.r === h || a.dataset.r !== "/" && (h.startsWith(a.dataset.r + "/") || h.startsWith(a.dataset.r + "?"))));
    $("#setlink").classList.toggle("on", h.startsWith("/admin"));
    (_a2 = $("#navmore")) == null ? void 0 : _a2.classList.toggle("on", $$("#nav a[hidden].on").length > 0);
    if (innerWidth <= 900) (_b = $("#nav a.on")) == null ? void 0 : _b.scrollIntoView({ inline: "nearest", block: "nearest" });
    if (!again) {
      app.innerHTML = skeleton();
      window.scrollTo(0, 0);
    }
    afterRender = () => {
    };
    try {
      let m, html;
      if (h === "/") html = yield pageHome();
      else if (m = h.match(/^\/lib\/(\d+)$/)) html = yield pageLib(+m[1], id);
      else if (m = h.match(/^\/item\/(\d+)$/)) html = yield pageItem(+m[1]);
      else if (m = h.match(/^\/show\/(.+)$/)) html = yield pageShow(m[1]);
      else if (m = raw.match(/^\/album\/([^/]*)\/(.*)$/)) html = yield pageAlbum(undo(m[1]), undo(m[2]));
      else if (h === "/mylist") html = yield pageMyList();
      else if (h === "/foryou") html = yield pageForYou();
      else if (h === "/calendar") html = yield pageCalendar();
      else if (h.startsWith("/live") && passLocked()) {
        document.title = "Live TV · Aurora";
        afterRender = () => {
        };
        html = passWall("Live TV and recording are");
      } else if (h === "/live") html = yield pageLive();
      else if (h === "/live/guide") html = yield pageGuide();
      else if (h === "/live/recordings") html = yield pageRecordings();
      else if (m = h.match(/^\/search\/(.+)$/)) html = yield pageSearch(m[1]);
      else if (/^\/(discover|requests|issues)(\/|\?|$)|^\/(movie|tv|person|collection)\/\d+$/.test(h)) html = yield rqRoute(h, id);
      else if (m = h.match(/^\/admin(?:\/(\w+))?(?:\/\w+)?$/)) html = yield pageAdmin(m[1], id);
      else html = empty("search", "Page not found");
      if (id !== navId) return;
      if (html != null) app.innerHTML = html;
      afterRender();
      if (again) {
        window.scrollTo(0, y);
        if (keep) (_c = $(keep)) == null ? void 0 : _c.focus({ preventScroll: true });
      } else if (spots.has(raw)) {
        const sp = spots.get(raw), el = sp.key && $(sp.key);
        window.scrollTo(0, sp.y);
        if (el && dpad) {
          dpadFocus(el);
          el.scrollIntoView({ block: "nearest", inline: "nearest" });
        }
      }
      hideSplash();
    } catch (e) {
      if (id === navId) app.innerHTML = empty("info", esc(e.message), '<p><button onclick="route()">Retry</button></p>');
      hideSplash();
    }
  });
}
let afterRender = () => {
};
let hashBack = false;
window.addEventListener("hashchange", () => {
  if (hashBack) {
    hashBack = false;
    return;
  }
  if (SaveBar.dirty) {
    if (!confirm("You changed settings on this page without saving them. Leave and lose the changes?")) {
      hashBack = true;
      location.hash = lastRoute || "";
      return;
    }
    SaveBar.dirty = false;
    SaveBar.hide();
  }
  if (P.id && !P.casting) closePlayer();
  closeLive();
  if (!$("#modal").hidden) closeModal();
  $$(".popup").forEach((p) => p.remove());
  if (me) route();
});
const FREE_TV = [
  { id: "tubi", name: "Tubi", about: "Free films and series", bg: "#1c1640,#4b3fb0" },
  { id: "pluto", name: "Pluto TV", about: "Free live channels", bg: "#0a2a3a,#1f8fae" },
  { id: "redbull", name: "Red Bull TV", about: "Sport, music and adventure", bg: "#2b0d1a,#b2335f" },
  { id: "nasa", name: "NASA+", about: "Space, science and launches", app: "the NASA app", bg: "#07102a,#2c4fa8" }
];
const freeHere = () => !!(window.AuroraApp && AuroraApp.freeApps);
function freeState() {
  try {
    return JSON.parse(AuroraApp.freeApps());
  } catch (e) {
    return { store: "none", apps: [] };
  }
}
const freeCard = (a, on) => `<a class="card w free" data-free="${a.id}" tabindex="0" role="button" aria-label="${esc(a.name)}: ${on ? "opens the app" : "get the app"}">
  <div class="thumb fr" style="background:linear-gradient(135deg,${a.bg})"><span>${esc(a.name)}</span></div>
  <div class="t">${esc(a.name)}</div><div class="s">${esc(a.about)}</div><div class="s ${on ? "frok" : "frget"}">${on ? TV ? "● On this TV" : "● Installed" : "↓ Get the app"}</div></a>`;
function freeRow() {
  return __async(this, null, function* () {
    if (!freeHere()) return "";
    const set = yield api("/freetv").catch(() => ({ on: true, hide: [] }));
    if (!set.on) return "";
    const have = new Map(freeState().apps.map((a) => [a.id, a.installed]));
    const list = FREE_TV.filter((a) => have.has(a.id) && !(set.hide || []).includes(a.id));
    return list.length ? row("More free TV", list.map((a) => freeCard(a, have.get(a.id))).join("")).replace("<h2>More free TV</h2>", '<h2>More free TV<span class="rowsub">Free apps, opened from Aurora</span></h2>') : "";
  });
}
function freeOpen(id) {
  const a = FREE_TV.find((x) => x.id === id);
  if (!a || !freeHere()) return;
  if (AuroraApp.openFreeApp(id) === "ok") return;
  const where = TV ? "TV" : "device", store2 = { google: "Google Play", amazon: "the Amazon Appstore" }[freeState().store], what = a.app || a.name;
  modal(`<div class="frmodal"><div class="frtile" style="background:linear-gradient(135deg,${a.bg})"><span>${esc(a.name)}</span></div>
    <h2>${esc(a.name)} isn't on this ${where} yet</h2>
    ${store2 ? `<p>${esc(a.name)} is free.${a.app ? ` It's in ${esc(a.app)}.` : ""} Get it from ${store2}, then come back here: it opens straight from the More free TV row.</p>
    <div class="frow"><button id="frget">${ic("download")}&nbsp;Get ${esc(what)}</button><button class="ghost" data-close>Not now</button></div>
    <p class="mut">Aurora only opens the store's page. Nothing is installed unless you choose to install it there.</p>` : `<p>This ${where} has no app store Aurora can open. Look for ${esc(what)} in its own app store.</p><div class="frow"><button class="ghost" data-close>OK</button></div>`}</div>`);
  const g = $("#frget");
  if (g) g.onclick = () => {
    const r = AuroraApp.getFreeApp(id);
    closeModal();
    if (r !== "ok") toast(`This ${where} has no app store Aurora can open.`, { type: "error" });
  };
}
function pageHome() {
  return __async(this, null, function* () {
    document.title = "Home · Aurora";
    afterRender = () => {
    };
    const [cont, next, movies, eps, shows, free] = yield Promise.all([api("/continue"), api("/nextup"), api("/media?kind=movie&sort=recent&limit=20"), api("/media?kind=show&sort=recent&limit=20"), api("/shows"), freeRow()]);
    const libOf = (kind) => libs.find((l) => l.kind === kind), href = (kind) => libOf(kind) ? "#/lib/" + libOf(kind).id : "";
    const best = (list) => list.filter((f) => f.art).sort((a, b) => b.real - a.real);
    const fm = best(movies.map((m) => ({ key: "media:" + m.id, title: m.title, art: m.backdrop || thumbOf(m), real: !!m.backdrop, overview: m.overview, href: "#/item/" + m.id, playId: m.id, rating: m.rating, tags: [m.year, m.genres, dur(m.duration)].filter(Boolean) })));
    const fs = best(shows.map((s) => ({ key: "show:" + s.name, title: s.name, art: showArt(s), real: !!s.backdrop, overview: s.overview, href: "#/show/" + enc(s.name), show: s.name, rating: s.rating, tags: [s.year, s.genres, `${s.seasons} Season${s.seasons === 1 ? "" : "s"}`].filter(Boolean) })));
    const feats = [];
    for (let i = 0; feats.length < 5 && (i < fm.length || i < fs.length); i++) {
      if (fm[i]) feats.push(fm[i]);
      if (fs[i] && feats.length < 5) feats.push(fs[i]);
    }
    let out = "";
    const hid = new Set(prefs.hideRows || []);
    if (hid.has("featured")) feats.length = 0;
    if (feats.length) out += `<section class="feat" id="feat"><div class="fart" id="fart"></div><div class="fbg"></div><div class="fbg"></div><div class="fshade"></div><div class="fin" id="fin"></div>
    <div class="fdots">${feats.map((_, i) => `<button data-feat="${i}" aria-label="Featured ${i + 1}"></button>`).join("")}</div></section>`;
    if (cont.length && !hid.has("continue")) out += row("Continue Watching", cont.map((m) => cardItem(m, { ratio: "w", play: true })).join(""));
    if (next.length && !hid.has("nextup")) out += row("Next Up", next.map((m) => cardItem(m, { ratio: "w" })).join(""));
    if (free && !hid.has("freetv")) out += free;
    if (movies.length && !hid.has("movies")) out += row("Recently Added Movies", movies.map((m) => cardItem(m, { ratio: ratioOf(movies) })).join(""), href("movie"));
    if (shows.length && !hid.has("shows")) out += row("TV Shows", shows.map((s) => cardShow(s, !shows.some((x) => x.poster))).join(""), href("show"));
    if (eps.length && !hid.has("episodes")) out += row("Recently Added Episodes", eps.map((m) => cardItem(m, { ratio: "w" })).join(""), href("show"));
    if (libs.length && !hid.has("browse")) {
      const kindIcon = { movie: "film", show: "tv", music: "music" };
      out += `<div class="rowhead"><h2>Browse</h2></div><div class="tiles">${libs.map((l) => `<a class="tile" href="#/lib/${l.id}">${artFor(l.name)}<small>${esc({ movie: "Movies", show: "TV shows", music: "Music" }[l.kind] || "")}</small><span>${esc(l.name)}</span></a>`).join("")}<a class="tile" href="#/mylist">${artFor("My List")}<small>Saved</small><span>My List</span></a></div>`;
    }
    if (!out && hid.size) return empty("home", "Every home screen row is turned off.", '<p><a href="#/admin/home"><button>Choose rows</button></a></p>');
    if (!out) return empty("film", "Your library is empty.", me.admin ? '<p><a href="#/admin/libraries"><button>Add your first library</button></a></p>' : "<p>Ask your admin to add a library.</p>");
    afterRender = () => {
      if (!feats.length) return;
      let cur2 = -1;
      const show = (i) => {
        cur2 = (i + feats.length) % feats.length;
        const f = feats[cur2], bgs = $$("#feat .fbg");
        const back = bgs.find((b) => !b.classList.contains("on")) || bgs[0];
        back.style.backgroundImage = cssURL(f.art);
        $("#fart").innerHTML = artFor(f.title);
        back.classList.toggle("soft", !f.real);
        bgs.forEach((b) => b.classList.toggle("on", b === back));
        $("#fin").innerHTML = `<div class="ftag"><i></i>New on Aurora</div><h1 class="ftitle">${esc(f.title)}</h1>
        <div class="fmeta">${metaLine(f.tags, f.rating)}</div><div class="fchips" id="fchips"></div>
        ${f.overview ? `<p class="fov">${esc(f.overview)}</p>` : ""}
        <div class="actions"><button class="big" ${f.playId ? `data-play="${f.playId}"` : `data-playshow="${esc(f.show)}"`}>${ic("play", 22)}&nbsp;Play</button>
        ${listBtn(f.key, "ghost big glass")}<a class="round" href="${f.href}" aria-label="More about ${esc(f.title)}" data-tip="More info">${ic("info", 24)}</a></div>`;
        if (f.playId) techChips(f.playId).then((c) => {
          if ($("#fchips") && feats[cur2] === f) $("#fchips").innerHTML = c;
        });
        $$("#feat .fdots button").forEach((d, n) => d.classList.toggle("on", n === cur2));
      };
      $$("#feat .fdots button").forEach((d) => d.onclick = () => {
        show(+d.dataset.feat);
        restart();
      });
      const restart = () => {
        clearInterval(featTimer);
        if (feats.length > 1) featTimer = setInterval(() => {
          if (!document.hidden && !P.id && !$("#feat").contains(document.activeElement)) show(cur2 + 1);
        }, 9e3);
      };
      show(0);
      restart();
    };
    return out;
  });
}
function playShow(name) {
  return __async(this, null, function* () {
    const eps = yield api(`/media?show=${enc(name)}&sort=episode&limit=2000`);
    if (eps.length) play((eps.find((e) => !e.watched) || eps[0]).id);
  });
}
function pageMyList() {
  return __async(this, null, function* () {
    document.title = "My List · Aurora";
    afterRender = () => {
    };
    yield loadMyList();
    const ids = [...myList].filter((k) => k.startsWith("media:")).map((k) => k.slice(6)), names = new Set([...myList].filter((k) => k.startsWith("show:")).map((k) => k.slice(5)));
    const [items, shows] = yield Promise.all([ids.length ? api("/media?ids=" + ids.join(",") + "&limit=500") : [], names.size ? api("/shows") : []]);
    const mine = shows.filter((s) => names.has(s.name));
    if (!items.length && !mine.length) return `<div class="toolbar"><h1>My List</h1></div>` + empty("bookmark", "Your list is empty.", `<p class="mut">Use the ${ic("plus", 16)} button on any movie or show to save it here.</p>`);
    return `<div class="toolbar"><h1>My List</h1><span class="mut">${items.length + mine.length} saved</span></div>
    <div class="grid w" id="grid">${mine.map((s) => cardShow(s, true)).join("")}${items.map((m) => cardItem(m, { ratio: "w" })).join("")}</div>`;
  });
}
function pageForYou() {
  return __async(this, null, function* () {
    document.title = "For You · Aurora";
    afterRender = () => {
    };
    const { rows } = yield api("/foryou");
    if (!rows.length) return `<div class="toolbar"><h1>For You</h1></div>` + empty("spark", "Nothing to suggest yet.", `<p class="mut">When your libraries have movies or shows you have not watched, picks for you show up here.</p>`);
    const card = (it) => it.show ? cardShow(it.show) : cardItem(it.media, { ratio: "p" });
    const top = rows[0].items[0], m = top.media, sh = top.show;
    const f = m ? { key: "media:" + m.id, title: m.title, art: m.backdrop || thumbOf(m), real: !!m.backdrop, overview: m.overview, href: "#/item/" + m.id, rating: m.rating, tags: [m.year, m.genres, dur(m.duration)] } : { key: "show:" + sh.name, title: sh.name, art: showArt(sh), real: !!sh.backdrop, overview: sh.overview, href: "#/show/" + enc(sh.name), rating: sh.rating, tags: [sh.year, sh.genres, showSub(sh).split(" · ").pop()] };
    afterRender = () => {
      if (m) techChips(m.id).then((c) => {
        if ($("#fchips")) $("#fchips").innerHTML = c;
      });
    };
    return `<div class="hero big spot"><div class="bd ${f.real ? "clear" : ""}" style="background-image:${esc(cssURL(f.art))}"></div><div class="in"><div class="info">
    <div class="ftag"><i></i>${rows[0].title === "Picked for you" ? "Top pick for you" : "A good place to start"}</div><h1>${esc(f.title)}</h1>
    <div class="fmeta">${metaLine(f.tags.filter(Boolean), f.rating)}</div><div class="fchips" id="fchips"></div>
    ${f.overview ? `<p class="overview">${esc(f.overview)}</p>` : ""}
    <div class="actions"><button id="a-play" class="big" ${m ? `data-play="${m.id}"` : `data-playshow="${esc(sh.name)}"`}>${ic("play", 22)}&nbsp;Play</button>${listBtn(f.key, "ghost big glass")}<a class="round" href="${f.href}" aria-label="More about ${esc(f.title)}" data-tip="More info">${ic("info", 24)}</a></div></div></div></div>` + rows.map((r, i) => i ? r : __spreadProps(__spreadValues({}, r), { items: r.items.slice(1) })).filter((r) => r.items.length).map((r) => row(r.title, r.items.map(card).join(""))).join("");
  });
}
const dayKey = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
const keyDay = (k) => {
  const [y, mo, d] = k.split("-").map(Number);
  return new Date(y, mo - 1, d);
};
function calDay(k) {
  const t = /* @__PURE__ */ new Date(), diff = Math.round((keyDay(k) - new Date(t.getFullYear(), t.getMonth(), t.getDate())) / 864e5);
  const long = keyDay(k).toLocaleDateString(void 0, { weekday: "long", day: "numeric", month: "long" });
  return diff === 0 ? ["Today", long] : diff === 1 ? ["Tomorrow", long] : diff === -1 ? ["Yesterday", long] : [long, ""];
}
function pageCalendar() {
  return __async(this, null, function* () {
    document.title = "Calendar · Aurora";
    afterRender = () => {
    };
    const c = yield api("/calendar"), today = dayKey(/* @__PURE__ */ new Date()), days = /* @__PURE__ */ new Map();
    const put = (k, html) => {
      if (!days.has(k)) days.set(k, []);
      days.get(k).push(html);
    }, more = /* @__PURE__ */ new Map();
    const hhmm2 = (t) => new Date(t * 1e3).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
    for (const e of c.episodes) {
      if (e.date < today && !e.have && e.date < dayKey(new Date(Date.now() - 7 * 864e5))) continue;
      const art = e.still || e.backdrop || (e.thumbId ? `/api/media/${e.thumbId}/thumb` : "") || e.poster;
      const note2 = e.date >= today && !e.have ? "New episode" : e.have ? e.watched ? "✓ Watched" : "In your library" : "Not in your library yet";
      put(e.date, `<a class="card w cal ${e.date >= today && !e.have ? "soon" : ""}" href="${e.have ? "#/item/" + e.have : "#/show/" + enc(e.show)}" title="${esc(e.show)}">
      <div class="thumb">${phArt(e.show)}${imgTag(art)}<span class="epb">S${e.season} E${e.episode}</span></div>
      <div class="t">${esc(e.show)}</div><div class="s">${[esc(e.name || "Episode " + e.episode), note2].join(" · ")}</div></a>`);
    }
    for (const x of c.recordings) {
      const k = dayKey(new Date(x.start * 1e3));
      put(k, `<a class="card w cal rec" href="#/live/recordings" title="${esc(x.title)}"><div class="thumb">${phArt(x.title)}<span class="epb">${x.status === "recording" ? "● Recording now" : hhmm2(x.start)}</span></div>
      <div class="t">${esc(x.title)}</div><div class="s">Recording · ${esc(x.channel)}</div></a>`);
    }
    const added = /* @__PURE__ */ new Map();
    for (const a of c.added) {
      const k = dayKey(new Date(a.addedAt * 1e3)), g = k + "|" + (a.kind === "show" ? "show:" + a.show : "media:" + a.id);
      if (!added.has(g)) added.set(g, { k, list: [] });
      added.get(g).list.push(a);
    }
    for (const { k, list } of added.values()) {
      const a = list[0], shown = (days.get(k) || []).filter((h) => h.includes("cal add")).length;
      if (shown >= 12) {
        more.set(k, (more.get(k) || 0) + list.length);
        continue;
      }
      if (list.length === 1) {
        put(k, cardItem(a, { ratio: "w" }).replace('class="card w"', 'class="card w cal add"'));
        continue;
      }
      put(k, `<a class="card w cal add" href="#/show/${enc(a.show)}" title="${esc(a.show)}"><div class="thumb">${phArt(a.show)}${imgTag(a.backdrop || thumbOf(a) || a.poster)}<span class="epb">${list.length} episodes</span></div>
      <div class="t">${esc(a.show)}</div><div class="s">Added · ${list.length} new episodes</div></a>`);
    }
    const notes = [];
    if (!c.tmdb && libs.some((l) => l.kind === "show")) notes.push(me.admin ? `To see when new episodes air, turn on posters and descriptions. <a href="#/admin/general">Open Settings</a>` : "New episode dates show here once the person who runs this server turns on posters and descriptions.");
    if (c.partial) notes.push("Still looking up some shows. Open the calendar again in a minute to see them all.");
    const note = notes.filter(Boolean).map((n) => `<p class="calnote">${ic("info", 18)}<span>${n}</span></p>`).join("");
    const day = (k) => {
      const [a, b] = calDay(k);
      return `<section class="calday"><h2>${esc(a)}${b ? `<span>${esc(b)}</span>` : ""}</h2><div class="grid w">${days.get(k).join("")}</div>${more.get(k) ? `<p class="calmore">and ${more.get(k)} more added this day</p>` : ""}</section>`;
    };
    const keys = [...days.keys()], next = keys.filter((k) => k >= today).sort(), past = keys.filter((k) => k < today).sort().reverse();
    const head = `<div class="toolbar"><h1>Calendar</h1><span class="mut">New episodes, recordings and what was added</span></div>${note}`;
    if (!keys.length) return head + empty("calendar", "Nothing on the calendar this week.", `<p class="mut">New episodes of your shows, planned recordings and new additions show up here.</p>`);
    return head + (next.length ? `<div class="calsec">Coming up</div>${next.map(day).join("")}` : `<div class="calsec">Coming up</div><p class="mut">No new episodes or recordings planned yet.</p>`) + (past.length ? `<div class="calsec">This past week</div>${past.map(day).join("")}` : "");
  });
}
function pageLib(lid, nid) {
  return __async(this, null, function* () {
    const lib = libs.find((l) => l.id === lid);
    if (!lib) {
      location.hash = "/";
      return null;
    }
    document.title = lib.name + " · Aurora";
    const st = store.get("lib" + lid, { sort: lib.kind === "show" ? "title" : "title", unwatched: false });
    if (lib.kind === "music") {
      const tracks = yield api(`/media?library=${lid}&kind=music&sort=track&limit=2000`);
      const albums = groupAlbums(tracks);
      afterRender = () => {
        wireFilter();
        $("#shuf").onclick = () => playQueue(shuffle([...tracks]), 0);
      };
      return `<div class="toolbar"><h1>${esc(lib.name)}</h1><span class="mut">${albums.length} albums · ${tracks.length} tracks</span><span class="sp"></span><input id="flt" type="search" placeholder="Filter…"><button id="shuf">${ic("shuffle", 18)}&nbsp;Shuffle all</button></div>
      ${albums.length ? `<div class="grid p" id="grid">${albums.map(cardAlbum).join("")}</div>` : empty("music", "No music found in this library yet.", `<p class="mut">${esc(lib.path)}</p>`)}`;
    }
    const isShow = lib.kind === "show";
    const data = isShow ? yield api("/shows") : yield api(`/media?library=${lid}&kind=movie&sort=${st.sort}&limit=2000${st.unwatched ? "&unwatched=1" : ""}`);
    const byTitle = isShow || st.sort === "title";
    afterRender = () => {
      wireFilter();
      if (!isShow) {
        $("#srt").onchange = (e) => {
          store.set("lib" + lid, __spreadProps(__spreadValues({}, st), { sort: e.target.value }));
          route();
        };
        $("#unw").onchange = (e) => {
          store.set("lib" + lid, __spreadProps(__spreadValues({}, st), { unwatched: e.target.checked }));
          route();
        };
      }
      if ($("#libshuf")) $("#libshuf").onclick = () => {
        const pick = data[Math.floor(Math.random() * data.length)];
        if (!pick) return;
        isShow ? playShow(pick.name) : play(pick.id);
      };
      $$(".az [data-az]").forEach((b) => b.onclick = () => {
        const card = $$("#grid .card").find((c) => {
          var _a2;
          return !c.hidden && azKey((_a2 = c.querySelector(".t")) == null ? void 0 : _a2.textContent) >= b.dataset.az;
        });
        if (card) {
          card.scrollIntoView({ block: "center" });
          dpad ? dpadFocus(card) : card.focus({ preventScroll: true });
        }
      });
    };
    const cards = isShow ? data.map((s) => cardShow(s, !data.some((x) => x.poster))).join("") : data.map((m) => cardItem(m, { ratio: ratioOf(data) })).join("");
    const letters = new Set(data.map((x) => azKey(isShow ? x.name : x.title)[0]));
    const az = byTitle && data.length > 24 ? `<nav class="az" aria-label="Jump to a letter">${"#ABCDEFGHIJKLMNOPQRSTUVWXYZ".split("").map((c) => letters.has(c) ? `<button data-az="${c}" aria-label="Jump to ${c}">${c}</button>` : `<span>${c}</span>`).join("")}</nav>` : "";
    return `<div class="toolbar libbar"><h1>${esc(lib.name)}</h1><span class="n">${data.length} ${isShow ? data.length === 1 ? "show" : "shows" : data.length === 1 ? "film" : "films"}</span><span class="sp"></span>
    <label class="lpill find">${ic("search", 18)}<input id="flt" type="search" placeholder="Filter" aria-label="Filter"></label>
    ${isShow ? "" : `<label class="lpill">${ic("sort", 18)}<select id="srt" aria-label="Order"><option value="title" ${st.sort === "title" ? "selected" : ""}>A–Z</option><option value="recent" ${st.sort === "recent" ? "selected" : ""}>Recently added</option><option value="year" ${st.sort === "year" ? "selected" : ""}>Year</option></select></label>
    <label class="lpill"><input type="checkbox" id="unw" ${st.unwatched ? "checked" : ""}> Unwatched</label>`}
    ${data.length ? `<button class="lpill" id="libshuf">${ic("shuffle", 18)}&nbsp;Shuffle</button>` : ""}</div>
    ${data.length ? `<div class="grid ${isShow ? data.some((x) => x.poster) ? "p" : "w" : ratioOf(data)}" id="grid">${cards}</div>${az}` : empty("film", lib.scanning ? "Scanning your library…" : "Nothing found.", `<p class="mut">${esc(lib.path)}</p>${me.admin ? '<p><a href="#/admin"><button class="ghost">Manage libraries</button></a></p>' : ""}`)}`;
  });
}
const azKey = (t) => {
  const k = (t || "").trim().toUpperCase().replace(/^(THE|A|AN) /, "");
  return /^[A-Z]/.test(k) ? k : "#" + k;
};
function wireFilter() {
  const f = $("#flt");
  if (!f) return;
  f.oninput = () => {
    const q = f.value.toLowerCase();
    $$("#grid .card").forEach((c) => c.hidden = !c.textContent.toLowerCase().includes(q));
  };
}
function groupAlbums(tracks) {
  const m = /* @__PURE__ */ new Map();
  tracks.forEach((t) => {
    const k = t.artist + "\0" + t.album;
    if (!m.has(k)) m.set(k, { artist: t.artist, album: t.album, tracks: [] });
    m.get(k).tracks.push(t);
  });
  return [...m.values()].sort((a, b) => (a.artist + a.album).localeCompare(b.artist + b.album));
}
const shuffle = (a) => {
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.random() * (i + 1) | 0;
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
};
function pageItem(id) {
  return __async(this, null, function* () {
    const m = yield api("/media/" + id);
    if (m.kind === "music") {
      playQueue([m], 0);
      history.back();
      return null;
    }
    const title = m.kind === "show" ? m.show : m.title, src = thumbOf(m);
    document.title = title + " · Aurora";
    const resumable = m.position > 10 && !m.watched;
    afterRender = () => {
      $("#a-play").onclick = () => play(id);
      if ($("#a-start")) $("#a-start").onclick = () => play(id, { start: 0 });
      $("#a-mark").onclick = () => __async(this, null, function* () {
        yield api(`/media/${id}/progress`, "POST", { position: 0, watched: !m.watched });
        route();
      });
      if ($("#a-fix")) $("#a-fix").onclick = () => fixMatch(id, "movie", m.title);
      techLine(id);
      techChips(id).then((c) => {
        if ($("#tchips") && location.hash === "#/item/" + id) $("#tchips").innerHTML = c;
      });
    };
    const ep = m.kind === "show" ? `<p class="epline">Season ${m.season} · Episode ${m.episode}${m.title && m.title !== m.show ? " — " + esc(m.title) : ""}</p>` : "";
    const tags = [m.year, m.genres, m.duration ? dur(m.duration) : ""].filter(Boolean);
    const round = (id2, icon, tip, extra = "") => `<button class="round" ${id2 ? `id="${id2}"` : ""} aria-label="${tip}" data-tip="${tip}" ${extra}>${ic(icon, 24)}</button>`;
    return `<div class="hero big"><div class="bd ${m.backdrop ? "clear" : ""}" style="background-image:${esc(cssURL(m.backdrop || src))}"></div><div class="in">
    <div class="pic ${m.poster ? "" : "w"}">${phArt(title, !!m.poster)}${imgTag(m.poster || m.backdrop || src)}</div>
    <div class="info"><h1>${esc(title)}</h1>${ep}
    <div class="fmeta">${metaLine(tags, m.rating)}${m.watched ? '<i class="dot"></i><span>✓ Watched</span>' : ""}</div><div class="fchips" id="tchips"></div>
    <p class="overview">${esc(m.overview || "")}</p><div class="tech" id="tech"></div>
    <div class="actions"><button id="a-play" class="big">${ic("play", 22)}&nbsp;${resumable ? "Resume from " + clock(m.position) : "Play"}</button>
    ${resumable ? round("a-start", "replay", "Start over") : ""}${round("a-mark", "check", m.watched ? "Mark unwatched" : "Mark watched")}${m.kind === "movie" ? listBtn("media:" + m.id, "round") : ""}
    ${me.admin && m.kind === "movie" ? round("a-fix", "edit", "Fix match") : ""}${can(PM.issues) ? round("", "flag", "Report a problem", `data-report="${m.id}"`) : ""}
    ${m.kind === "show" ? `<a class="round" href="#/show/${enc(m.show)}" aria-label="All episodes" data-tip="All episodes">${ic("list", 24)}</a>` : ""}</div></div></div></div>`;
  });
}
function techLine(id) {
  return __async(this, null, function* () {
    const st = yield techInfo(id), box = $("#tech");
    if (!box || !st || !st.video) return;
    const v = st.video, h = v.height, w = v.width, res = w >= 3800 || h >= 2e3 ? "4K" : w >= 1900 || h >= 1e3 ? "1080p" : w >= 1260 || h >= 700 ? "720p" : h ? h + "p" : "";
    const a = (st.audio || []).find((x) => x.default) || (st.audio || [])[0], ch = a && { 1: "Mono", 2: "Stereo", 6: "5.1", 8: "7.1" }[a.channels];
    const sub = (st.subs || []).find((x) => x.default) || (st.subs || [])[0];
    const part = (label, value) => value ? `<div><small>${label}</small>${esc(value)}</div>` : "";
    box.innerHTML = part("Version", [res, v.hdr, codecName(v.codec)].filter(Boolean).join(" · ")) + part("Audio", a ? [a.label && !/^(Audio|Track)\b/i.test(a.label) && a.label.split(" · ")[0], codecName(a.codec) + (ch ? " " + ch : ""), v.atmos ? "Dolby Atmos" : ""].filter(Boolean).join(" · ") : "") + part("Subtitles", sub ? (sub.label || "").replace(/ \(file\)$/, "") + ((st.subs || []).length > 1 ? ` +${st.subs.length - 1} more` : "") : "None");
  });
}
function pageShow(name) {
  return __async(this, null, function* () {
    const eps = yield api(`/media?show=${enc(name)}&sort=episode&limit=2000`);
    if (!eps.length) return empty("tv", "No episodes found.");
    document.title = name + " · Aurora";
    const seasons = [...new Set(eps.map((e) => e.season))].sort((a, b) => a - b);
    const next = eps.find((e) => !e.watched) || eps[0], first = eps[0];
    const left = eps.filter((e) => !e.watched).length;
    let sel = store.get("season:" + name, null);
    if (!seasons.includes(sel)) sel = next.season;
    const rows = (s) => eps.filter((e) => e.season === s).map((e) => {
      const pct = e.duration && e.position ? Math.min(100, e.position / e.duration * 100) : 0;
      return `<div data-play="${e.id}"><div class="et">${phArt(name)}${imgTag(thumbOf(e))}${pct ? `<div class="bar"><i style="width:${pct}%"></i></div>` : ""}${e.watched ? `<span class="badge">${ic("check", 14)}</span>` : ""}</div><span class="en">${e.episode}</span>
    <div class="g"><b>${esc(e.title)}</b><span class="mut">${dur(e.duration)}${e.watched ? " · Watched" : pct ? " · " + minsLeft(e) : ""}</span></div>
    <button class="ghost sm" data-watch="${e.id}" data-w="${e.watched ? 1 : 0}" title="Toggle watched">${e.watched ? "Unwatch" : "Mark watched"}</button></div>`;
    }).join("");
    afterRender = () => {
      $("#a-play").onclick = () => play(next.id);
      if ($("#a-fix")) $("#a-fix").onclick = () => fixMatch(first.id, "show", name);
      if ($("#a-report")) $("#a-report").onclick = () => openReport({ show: name, eps });
      $$(".chips.tabs .chip").forEach((c) => c.onclick = () => {
        store.set("season:" + name, +c.dataset.s);
        $$(".chips.tabs .chip").forEach((x) => x.classList.toggle("sel", x === c));
        $("#eps").innerHTML = rows(+c.dataset.s);
      });
    };
    const years = eps.map((e) => e.year).filter(Boolean), y0 = years.length ? Math.min(...years) : 0;
    const tags = [y0, first.genres, `${seasons.filter((x) => x > 0).length || seasons.length} Season${seasons.length > 1 ? "s" : ""}`, left === 0 ? "✓ All watched" : `${left} unwatched`];
    return `<div class="hero big"><div class="bd ${first.backdrop ? "clear" : ""}" style="background-image:${esc(cssURL(first.backdrop || first.poster || thumbOf(first)))}"></div><div class="in"><div class="pic">${phArt(name, true)}${imgTag(first.poster || thumbOf(first))}</div>
    <div class="info"><h1>${esc(name)}</h1><div class="fmeta">${metaLine(tags, first.rating)}</div>
    <p class="overview">${esc(first.overview || "")}</p>
    <div class="actions"><button id="a-play" class="big">${ic("play", 22)}&nbsp;${next.position > 10 ? "Resume" : left === eps.length ? "Play" : "Play next"} S${next.season} · E${next.episode}</button>${listBtn("show:" + name, "round")}${me.admin ? `<button class="round" id="a-fix" aria-label="Fix match" data-tip="Fix match">${ic("edit", 24)}</button>` : ""}${can(PM.issues) ? `<button class="round" id="a-report" aria-label="Report a problem" data-tip="Report a problem">${ic("flag", 24)}</button>` : ""}</div></div></div></div>
    <div class="chips tabs" style="margin-top:20px">${seasons.map((s) => `<span class="chip ${s === sel ? "sel" : ""}" data-s="${s}">${s === 0 ? "Specials" : "Season " + s}</span>`).join("")}</div><div class="eplist" id="eps">${rows(sel)}</div>`;
  });
}
function pageAlbum(artist, album) {
  return __async(this, null, function* () {
    const all = yield api(`/media?kind=music&q=${enc(album || artist)}&sort=track&limit=500`);
    const tracks = all.filter((t) => t.album === album && t.artist === artist);
    document.title = album + " · Aurora";
    afterRender = () => {
      $("#a-all").onclick = () => playQueue(tracks, 0);
      $("#a-shuf").onclick = () => playQueue(shuffle([...tracks]), 0);
      $$(".tracks [data-i]").forEach((r) => r.onclick = () => playQueue(tracks, +r.dataset.i));
    };
    return `<div class="hero"><div class="bd" style="background:${gradient(album + artist)}"></div><div class="in"><div class="pic" style="background:${gradient(album + artist)};aspect-ratio:1;display:flex;align-items:center;justify-content:center;font-size:72px;font-weight:800">${esc((album || "?")[0])}</div>
    <div class="info"><h1>${esc(album || "Unknown album")}</h1><div class="chips"><span class="chip">${esc(artist || "Unknown artist")}</span><span class="chip">${tracks.length} tracks</span><span class="chip">${dur(tracks.reduce((a, t) => a + t.duration, 0))}</span></div>
    <div class="actions"><button id="a-all">${ic("play", 18)}&nbsp;Play</button><button id="a-shuf" class="ghost">${ic("shuffle", 18)}&nbsp;Shuffle</button></div></div></div></div>
    <div class="tracks">${tracks.map((t, i) => `<div data-i="${i}"><span class="n">${i + 1}</span><div class="g"><div>${esc(t.title)}</div></div><span class="mut">${clock(t.duration)}</span></div>`).join("")}</div>`;
  });
}
function pageSearch(q) {
  return __async(this, null, function* () {
    document.title = q + " · Aurora";
    const items = yield api(`/media?q=${enc(q)}&limit=200`);
    const vid = items.filter((i) => i.kind !== "music"), mus = items.filter((i) => i.kind === "music");
    afterRender = () => $$(".tracks [data-i]").forEach((r) => r.onclick = () => playQueue(mus, +r.dataset.i));
    return `<div class="toolbar"><h1>Results for “${esc(q)}”</h1><span class="mut">${items.length} found</span></div>` + (vid.length ? `<div class="grid w">${vid.map((m) => cardItem(m, { ratio: "w" })).join("")}</div>` : "") + (mus.length ? `<h2>Tracks</h2><div class="tracks">${mus.map((t, i) => `<div data-i="${i}"><span class="n">♪</span><div class="g"><div>${esc(t.title)}</div><span class="mut">${esc(t.artist)} · ${esc(t.album)}</span></div><span class="mut">${clock(t.duration)}</span></div>`).join("")}</div>` : "") + (items.length ? "" : reqOn() ? "" : empty("search", `Nothing matches “${esc(q)}”.`)) + (reqOn() ? rqSearchRow(q, items.length) : "");
  });
}
document.addEventListener("click", (e) => {
  const sc = e.target.closest("[data-scroll]");
  if (sc) {
    const r = sc.closest(".rowhead").nextElementSibling;
    r.scrollBy({ left: +sc.dataset.scroll * r.clientWidth * 0.8, behavior: "smooth" });
    return;
  }
  const w = e.target.closest("[data-watch]");
  if (w) {
    e.stopPropagation();
    api(`/media/${w.dataset.watch}/progress`, "POST", { position: 0, watched: w.dataset.w !== "1" }).then(route);
    return;
  }
  const li = e.target.closest("[data-list]");
  if (li) {
    e.preventDefault();
    e.stopPropagation();
    toggleList(li.dataset.list).catch((x) => toast(x.message, { type: "error" }));
    return;
  }
  const ps = e.target.closest("[data-playshow]");
  if (ps) {
    e.preventDefault();
    playShow(ps.dataset.playshow);
    return;
  }
  const fr = e.target.closest("[data-free]");
  if (fr) {
    e.preventDefault();
    freeOpen(fr.dataset.free);
    return;
  }
  const p = e.target.closest("[data-play]");
  if (p) {
    e.preventDefault();
    playById(+p.dataset.play);
  }
  if (!e.target.closest(".searchbox")) $("#sres").hidden = true;
});
function playById(id) {
  return __async(this, null, function* () {
    const m = yield api("/media/" + id);
    m.kind === "music" ? playQueue([m], 0) : play(id);
  });
}
(_a = $("#logout")) == null ? void 0 : _a.addEventListener("click", () => {
});
let sTimer, sSeq = 0;
$("#search").addEventListener("input", (e) => {
  clearTimeout(sTimer);
  const q = e.target.value.trim(), box = $("#sres");
  if (q.length < 2) return box.hidden = true;
  sTimer = setTimeout(() => __async(this, null, function* () {
    const seq = ++sSeq, items = yield api(`/media?q=${enc(q)}&limit=8`).catch(() => []);
    if (seq !== sSeq) return;
    box.hidden = false;
    box.innerHTML = items.map((m) => `<a data-sid="${m.id}" href="${m.kind === "music" ? "#" : "#/item/" + m.id}"><img src="${thumbOf(m)}" alt="" onerror="this.style.visibility='hidden'"><div class="x"><div><b>${esc(m.kind === "show" ? m.show : m.title)}</b></div><div class="mut" style="font-size:13px">${m.kind === "show" ? `S${m.season}E${m.episode}` : m.kind === "music" ? esc(m.artist) : m.year || "Movie"}</div></div></a>`).join("") + `<div class="more" data-all="${esc(q)}">${items.length ? "See all results" : "No matches"} for “${esc(q)}”</div>`;
  }), 180);
});
$("#sres").addEventListener("click", (e) => {
  const a = e.target.closest("[data-sid]"), all = e.target.closest("[data-all]");
  if (a && a.getAttribute("href") === "#") {
    e.preventDefault();
    playById(+a.dataset.sid);
  }
  if (all) location.hash = "/search/" + enc(all.dataset.all);
  $("#sres").hidden = true;
});
$("#search").addEventListener("keydown", (e) => {
  if (e.key === "Enter" && e.target.value.trim()) {
    location.hash = "/search/" + enc(e.target.value.trim());
    $("#sres").hidden = true;
    e.target.blur();
  }
  if (e.key === "Escape") {
    $("#sres").hidden = true;
    e.target.blur();
  }
});
const CAST = { ready: false, rp: null, rc: null };
function initCast() {
  if (CAST.loaded) return;
  CAST.loaded = true;
  if (!isSecureContext) {
    if (status.httpsPort && /Chrome|Edg/.test(navigator.userAgent)) {
      const a = $("#securecast");
      a.href = `https://${location.hostname}:${status.httpsPort}/`;
      a.innerHTML = ic("lock", 16) + "&nbsp;Cast";
      a.hidden = false;
    }
    return;
  }
  if (!/Chrome|Edg/.test(navigator.userAgent)) return;
  window.__onGCastApiAvailable = (ok) => {
    if (ok) setupCast();
  };
  const s = document.createElement("script");
  s.src = "https://www.gstatic.com/cv/js/sender/v1/cast_sender.js?loadCastFramework=1";
  s.onerror = () => {
  };
  document.head.appendChild(s);
}
function setupCast() {
  const ctx = cast.framework.CastContext.getInstance();
  ctx.setOptions({ receiverApplicationId: chrome.cast.media.DEFAULT_MEDIA_RECEIVER_APP_ID, autoJoinPolicy: chrome.cast.AutoJoinPolicy.ORIGIN_SCOPED });
  CAST.rp = new cast.framework.RemotePlayer();
  CAST.rc = new cast.framework.RemotePlayerController(CAST.rp);
  CAST.rc.addEventListener(cast.framework.RemotePlayerEventType.PLAYER_STATE_CHANGED, castStateChanged);
  ctx.addEventListener(cast.framework.CastContextEventType.SESSION_STATE_CHANGED, (e) => {
    const S = cast.framework.SessionState;
    if (e.sessionState === S.SESSION_STARTED || e.sessionState === S.SESSION_RESUMED) {
      toast("Connected to " + castDevice());
      if (P.id && !P.casting) castLoad(P.id, cur().t).catch((err) => toast(err.message, { type: "error" }));
    } else if (e.sessionState === S.SESSION_ENDED && P.casting) {
      const t = P.lastT;
      P.casting = false;
      toast("Cast disconnected");
      if (P.id) play(P.id, { start: t });
    }
  });
  CAST.ready = true;
  $("#castbtn").hidden = false;
  $("#castbtn2").hidden = false;
}
const castSession = () => CAST.ready ? cast.framework.CastContext.getInstance().getCurrentSession() : null;
const castDevice = () => {
  var _a2;
  return ((_a2 = castSession()) == null ? void 0 : _a2.getCastDevice().friendlyName) || "Chromecast";
};
function castLoad(id, start) {
  return __async(this, null, function* () {
    var _a2, _b;
    const info = yield api(`/media/${id}/cast${P.qs ? "?" + P.qs : ""}`);
    if (!info.lan) toast("This " + PC + " has no LAN address; the TV may not reach the server.", { type: "error", ms: 8e3 });
    const sess = castSession();
    if (!sess) throw new Error("No cast session");
    const mi = new chrome.cast.media.MediaInfo(info.url, info.contentType);
    mi.metadata = new chrome.cast.media.GenericMediaMetadata();
    mi.metadata.title = info.title;
    if (info.image) mi.metadata.images = [new chrome.cast.Image(info.image)];
    if ((_a2 = P.m) == null ? void 0 : _a2.duration) mi.duration = P.m.duration;
    mi.streamType = chrome.cast.media.StreamType.BUFFERED;
    if (!info.direct && chrome.cast.media.HlsSegmentFormat) {
      mi.hlsSegmentFormat = chrome.cast.media.HlsSegmentFormat.TS;
      mi.hlsVideoSegmentFormat = (_b = chrome.cast.media.HlsVideoSegmentFormat) == null ? void 0 : _b.MPEG2_TS;
    }
    mi.tracks = info.subtitles.map((s, i) => {
      const t = new chrome.cast.media.Track(i + 1, chrome.cast.media.TrackType.TEXT);
      t.trackContentId = s.url;
      t.trackContentType = "text/vtt";
      t.subtype = chrome.cast.media.TextTrackType.SUBTITLES;
      t.name = s.label;
      t.language = "en";
      return t;
    });
    const req = new chrome.cast.media.LoadRequest(mi);
    req.currentTime = start || 0;
    req.autoplay = true;
    if (store.get("subsOn", false) && mi.tracks.length) req.activeTrackIds = [1];
    const v = $("#video");
    v.pause();
    v.removeAttribute("src");
    v.load();
    if (P.hls) {
      P.hls.destroy();
      P.hls = null;
    }
    const err = yield sess.loadMedia(req);
    if (err) throw new Error("The Chromecast could not load this file (" + err + "). Try “Playback mode → Always convert (compatibility)”.");
    P.casting = true;
    P.ready = true;
    $("#video").hidden = true;
    $("#castpanel").hidden = false;
    $("#castdev").textContent = castDevice();
    $("#casttitle").textContent = info.title;
    $("#castart").src = info.image || "";
    $("#castart").hidden = !info.image;
  });
}
function castStateChanged() {
  var _a2, _b;
  if (!P.casting || !CAST.rp) return;
  try {
    if (CAST.rp.playerState === "IDLE" && ((_b = (_a2 = castSession()) == null ? void 0 : _a2.getSessionObj().media[0]) == null ? void 0 : _b.idleReason) === "FINISHED") onEnded();
  } catch (e) {
  }
}
const CAPS = (() => {
  const v = document.createElement("video"), can2 = (t) => v.canPlayType(t) !== "", vc = ["h264"], ac = [], ct = ["mp4", "mp3"];
  const add = (arr, n, ...types) => {
    if (types.some(can2)) arr.push(n);
  };
  add(vc, "hevc", 'video/mp4; codecs="hvc1.1.6.L93.B0"', 'video/mp4; codecs="hev1.1.6.L93.B0"');
  add(vc, "av1", 'video/mp4; codecs="av01.0.05M.08"');
  add(vc, "vp9", 'video/webm; codecs="vp9"', 'video/mp4; codecs="vp09.00.10.08"');
  add(vc, "vp8", 'video/webm; codecs="vp8"');
  add(ac, "aac", 'audio/mp4; codecs="mp4a.40.2"');
  add(ac, "mp3", "audio/mpeg");
  add(ac, "opus", 'audio/webm; codecs="opus"', 'audio/ogg; codecs="opus"');
  add(ac, "vorbis", 'audio/ogg; codecs="vorbis"', 'audio/webm; codecs="vorbis"');
  add(ac, "flac", "audio/flac", 'audio/mp4; codecs="flac"');
  add(ac, "ac3", 'audio/mp4; codecs="ac-3"');
  add(ac, "eac3", 'audio/mp4; codecs="ec-3"');
  add(ac, "alac", 'audio/mp4; codecs="alac"');
  add(ac, "pcm", "audio/wav");
  add(ct, "webm", "video/webm");
  add(ct, "ogg", "audio/ogg");
  add(ct, "wav", "audio/wav");
  add(ct, "flac", "audio/flac");
  add(ct, "aac", "audio/aac");
  if (can2("video/x-matroska") || window.chrome) ct.push("mkv");
  return `vc=${vc}&ac=${ac}&ct=${ct}`;
})();
const CODEC = { h264: "H.264", hevc: "HEVC", av1: "AV1", vp9: "VP9", vp8: "VP8", mpeg4: "MPEG-4", mpeg2: "MPEG-2", mpeg1: "MPEG-1", vc1: "VC-1", wmv: "WMV", truehd: "TrueHD", eac3: "EAC3", ac3: "AC3", dts: "DTS", flac: "FLAC", opus: "Opus", aac: "AAC", alac: "ALAC", pcm: "PCM", vorbis: "Vorbis", mp3: "MP3", wma: "WMA", mp2: "MP2" };
const codecName = (c) => CODEC[c] || (c || "").toUpperCase();
const inApp = () => !!(window.AuroraApp && AuroraApp.play);
window.auroraNativeDone = () => {
  if (me && !P.id) route();
};
const P = { id: null, m: null, info: null, hls: null, casting: false, nextId: 0, subs: [], sub: -1, tc: false, lastT: 0, ended: false };
const video = $("#video");
const IDS = { ppp: "play", pclose: "back", pmute: "vol", pfs: "fs", psub: "cc", pnext: "next" };
Object.entries(IDS).forEach(([id, n]) => $("#" + id).innerHTML = ic(n));
$("#aprev").innerHTML = ic("prev");
$("#anext").innerHTML = ic("next");
$("#appp").innerHTML = ic("play");
$("#aclose").innerHTML = ic("close", 18);
function cur() {
  var _a2, _b, _c;
  if (P.casting && CAST.rp) {
    const t = CAST.rp.currentTime || 0;
    P.lastT = t;
    return { t, d: ((_a2 = P.m) == null ? void 0 : _a2.duration) || CAST.rp.duration || 0, paused: CAST.rp.isPaused, buf: 0 };
  }
  const d = ((_b = P.info) == null ? void 0 : _b.direct) && isFinite(video.duration) && video.duration ? video.duration : ((_c = P.m) == null ? void 0 : _c.duration) || (isFinite(video.duration) ? video.duration : 0);
  let buf = 0;
  for (let i = 0; i < video.buffered.length; i++) if (video.buffered.start(i) <= video.currentTime + 0.5 && video.buffered.end(i) >= video.currentTime) buf = video.buffered.end(i);
  P.lastT = video.currentTime || 0;
  return { t: video.currentTime || 0, d, paused: video.paused, buf };
}
let seeking = false;
function tick() {
  if ($("#player").hidden) return;
  const c = cur();
  $("#ppp").innerHTML = ic(c.paused ? "play" : "pause");
  if (!seeking && c.d) {
    $("#seek").value = c.t / c.d * 1e3;
    $("#prog").style.width = c.t / c.d * 100 + "%";
    $("#buf").style.width = c.buf / c.d * 100 + "%";
  }
  $("#ptime").textContent = `${clock(c.t)} / ${clock(c.d)}`;
}
setInterval(tick, 250);
function play(_0) {
  return __async(this, arguments, function* (id, o = {}) {
    var _a2, _b, _c;
    {
      const fk = focusKey(document.activeElement);
      if (fk) P.from = fk;
    }
    stopAudio();
    closeLive();
    if (inApp() && !castSession()) return AuroraApp.play(String(id), (_a2 = o.start) != null ? _a2 : -1);
    if (P.id && P.id !== id) saveNow();
    let m, st, nx;
    try {
      [m, st, nx] = yield Promise.all([api("/media/" + id), api(`/media/${id}/streams`), api(`/media/${id}/next`)]);
    } catch (e) {
      return toast(e.message, { type: "error" });
    }
    let a = o.a;
    if (a === void 0) {
      const pl = store.get("alang", "");
      let i = st.audio.findIndex((t) => pl && t.lang === pl);
      if (i < 0) i = st.audio.findIndex((t) => langIs(t.lang, prefs.audioLang));
      a = i > 0 ? i : 0;
    }
    const qs = new URLSearchParams(CAPS);
    if (o.tc) qs.set("transcode", "1");
    if (a > 0) qs.set("a", a);
    if (o.s !== void 0 && o.s >= 0) qs.set("s", o.s);
    let info;
    try {
      info = yield api(`/media/${id}/play?${qs}`);
    } catch (e) {
      return toast(e.message, { type: "error" });
    }
    if (info.warning) toast(info.warning, { type: "error", ms: 12e3 });
    const text = st.subs.filter((x) => x.url);
    P.ready = false;
    Object.assign(P, { id, m, info, audio: st.audio, subs: st.subs, textSubs: text, nextId: nx.id, tc: !!o.tc, a, burn: (_b = o.s) != null ? _b : -1, qs: qs.toString(), ended: false, sub: -1 });
    const start = (_c = o.start) != null ? _c : !m.watched && m.position > 10 ? m.position : 0;
    $("#player").hidden = false;
    document.body.classList.add("noscroll");
    $("#upnext").hidden = true;
    clearInterval(P.unTimer);
    $("#ptitle").textContent = m.kind === "show" ? `${m.show} — S${m.season}E${m.episode}${m.title.replace(/^.* S\d+E\d+$/, "") ? " · " + m.title : ""}` : m.title + (m.year ? ` (${m.year})` : "");
    $("#pnext").hidden = !P.nextId;
    $("#psub").hidden = !P.subs.length;
    $("#paud").hidden = P.audio.length < 2;
    $("#pset").textContent = info.direct ? "Direct play" : info.mode === "remux" ? "Converting sound" : "Converting";
    document.title = "▶ " + m.title;
    wake();
    if (castSession()) {
      try {
        yield castLoad(id, start);
        return;
      } catch (e) {
        toast(e.message, { type: "error", ms: 7e3 });
        P.casting = false;
      }
    }
    localLoad(start);
  });
}
function localLoad(start) {
  video.pause();
  video.removeAttribute("src");
  video.load();
  P.casting = false;
  $("#castpanel").hidden = true;
  video.hidden = false;
  if (P.hls) {
    P.hls.destroy();
    P.hls = null;
  }
  video.innerHTML = P.textSubs.map((s) => `<track kind="subtitles" label="${esc(s.label)}" src="${esc(s.url)}">`).join("");
  $$("track", video).forEach((t) => t.addEventListener("load", () => {
    [...t.track.cues || []].forEach((c) => {
      c.snapToLines = true;
      c.line = -5;
    });
    const m = t.track.mode;
    t.track.mode = "disabled";
    t.track.mode = m;
  }));
  video.volume = store.get("vol", 1);
  video.muted = false;
  $("#pvol").value = video.volume;
  video.playbackRate = store.get("speed", 1);
  $("#pspeed").textContent = video.playbackRate + "×";
  if (P.info.direct) video.src = P.info.url;
  else if (window.Hls && Hls.isSupported()) {
    const h = P.hls = new Hls({ maxBufferLength: 60 });
    h.loadSource(P.info.url);
    h.attachMedia(video);
    h.on(Hls.Events.ERROR, (_, d) => {
      if (!d.fatal) return;
      if (d.type === Hls.ErrorTypes.NETWORK_ERROR) h.startLoad();
      else if (d.type === Hls.ErrorTypes.MEDIA_ERROR) h.recoverMediaError();
      else toast("Playback failed: " + d.details, { type: "error" });
    });
  } else video.src = P.info.url;
  video.removeEventListener("loadedmetadata", P.onMeta);
  video.addEventListener("loadedmetadata", P.onMeta = () => {
    if (start > 0) video.currentTime = start;
    P.ready = true;
    if (P.burn >= 0) return;
    const mode = prefs.subMode || "remember", on = mode === "on" || mode === "remember" && store.get("subsOn", false);
    const want = on ? P.subs.findIndex((x) => x.url && langIs(x.lang, prefs.subLang || "eng")) : -1;
    setSub(want >= 0 ? want : on ? P.subs.findIndex((x) => x.url) : -1, true);
  }, { once: true });
  video.play().catch(() => {
  });
}
video.onerror = () => {
  var _a2;
  if (((_a2 = P.info) == null ? void 0 : _a2.direct) && !P.tc && P.id) {
    toast("This browser could not play the file as it is — converting it instead");
    play(P.id, { tc: true, a: P.a, start: video.currentTime || 0 });
  }
};
["waiting", "seeking"].forEach((ev) => video.addEventListener(ev, () => $("#spin").hidden = false));
["playing", "canplay", "seeked"].forEach((ev) => video.addEventListener(ev, () => $("#spin").hidden = true));
video.addEventListener("pause", () => {
  if (!P.casting && !video.ended) saveNow();
});
video.addEventListener("ended", onEnded);
setInterval(() => {
  if (P.id && !$("#player").hidden) saveNow();
}, 1e4);
document.addEventListener("visibilitychange", () => document.hidden && saveNow());
window.addEventListener("pagehide", () => {
  leaving = true;
  saveNow(false, true);
  audioPing(true);
  leaving = false;
});
let leaving = false;
function saveNow(done, stopped) {
  if (!P.id || !P.m) return;
  const c = cur(), url = (what) => `/api/media/${P.id}/${what}`;
  const post = (what, body) => leaving && navigator.sendBeacon ? navigator.sendBeacon(url(what), new Blob([JSON.stringify(body)], { type: "application/json" })) : fetch(url(what), { method: "POST", headers: { "Content-Type": "application/json" }, keepalive: true, body: JSON.stringify(body) }).catch(() => {
  });
  if (!P.ready || !done && c.t < 3) {
    if (stopped) post("ping", { position: c.t, duration: c.d, stopped: true });
    return;
  }
  post("progress", { position: c.t, duration: c.d, watched: done || void 0, paused: c.paused || void 0, stopped: stopped || void 0 });
}
function onEnded() {
  if (P.ended) return;
  P.ended = true;
  saveNow(true);
  if (!P.nextId || prefs.autoNext === false) return closePlayer();
  api("/media/" + P.nextId).then((n) => {
    $("#untitle").textContent = n.show ? `${n.show} — S${n.season}E${n.episode}` : n.title;
    $("#upnext").hidden = false;
    let c = 8;
    $("#uncount").textContent = c;
    clearInterval(P.unTimer);
    P.unTimer = setInterval(() => {
      $("#uncount").textContent = --c;
      if (c <= 0) {
        clearInterval(P.unTimer);
        play(P.nextId);
      }
    }, 1e3);
  });
}
$("#unplay").onclick = () => {
  clearInterval(P.unTimer);
  play(P.nextId);
};
$("#uncancel").onclick = () => {
  clearInterval(P.unTimer);
  $("#upnext").hidden = true;
};
function closePlayer() {
  saveNow(false, true);
  clearInterval(P.unTimer);
  if (P.casting && CAST.rc) try {
    CAST.rc.stop();
  } catch (e) {
  }
  video.pause();
  video.removeAttribute("src");
  video.load();
  if (P.hls) {
    P.hls.destroy();
    P.hls = null;
  }
  if (document.fullscreenElement) document.exitFullscreen();
  $("#player").hidden = true;
  document.body.classList.remove("noscroll");
  P.id = null;
  P.casting = false;
  const from = P.from && $(P.from);
  P.from = null;
  if (from && dpad) dpadFocus(from);
  if (me) route();
}
function stopAll() {
  if (P.id) closePlayer();
  stopAudio(true);
  closeLive();
}
const seekTo = (t) => {
  if (P.casting) {
    CAST.rp.currentTime = t;
    CAST.rc.seek();
  } else video.currentTime = t;
};
const toggle = () => P.casting ? CAST.rc.playOrPause() : video.paused ? video.play() : video.pause();
const skip = (d) => {
  const c = cur();
  seekTo(Math.max(0, Math.min(c.d || 1e9, c.t + d)));
};
const setVol = (v) => {
  v = Math.max(0, Math.min(1, v));
  store.set("vol", v);
  $("#pvol").value = v;
  if (P.casting) {
    CAST.rp.volumeLevel = v;
    CAST.rc.setVolumeLevel();
  } else {
    video.volume = v;
    video.muted = false;
  }
  $("#pmute").innerHTML = ic(v ? "vol" : "mute");
};
$("#ppp").onclick = toggle;
$("#pback").onclick = () => skip(-10);
$("#pfwd").onclick = () => skip(10);
$("#pnext").onclick = () => P.nextId && play(P.nextId);
$("#pclose").onclick = closePlayer;
video.ondblclick = () => fullscreen();
let tapBy = "mouse", tapIdle = false;
video.addEventListener("pointerdown", (e) => {
  tapBy = e.pointerType;
  tapIdle = $("#player").classList.contains("idle");
});
video.onclick = () => {
  if (tapBy !== "touch") return toggle();
  if (tapIdle) return wake();
  clearTimeout(idleT);
  $("#player").classList.add("idle");
};
$("#pvol").oninput = (e) => setVol(+e.target.value);
$("#pmute").onclick = () => {
  if (P.casting) {
    CAST.rc.muteOrUnmute();
  } else {
    video.muted = !video.muted;
    $("#pmute").innerHTML = ic(video.muted ? "mute" : "vol");
  }
};
function toggleFull(box, vid) {
  const d = document;
  if (d.fullscreenElement || d.webkitFullscreenElement) return (d.exitFullscreen || d.webkitExitFullscreen).call(d);
  const go = box.requestFullscreen || box.webkitRequestFullscreen;
  if (go) {
    const r = go.call(box);
    if (r && r.then && window.screen && screen.orientation && screen.orientation.lock && matchMedia("(pointer:coarse)").matches) r.then(() => screen.orientation.lock("landscape")).catch(() => {
    });
    return;
  }
  if (vid && vid.webkitEnterFullscreen) vid.webkitEnterFullscreen();
}
document.addEventListener("fullscreenchange", () => {
  if (!document.fullscreenElement) try {
    screen.orientation.unlock();
  } catch (e) {
  }
});
const fullscreen = () => toggleFull($("#player"), video);
$("#pfs").onclick = fullscreen;
$("#seek").addEventListener("pointerdown", () => seeking = true);
["pointerup", "pointercancel"].forEach((ev) => addEventListener(ev, () => {
  if (seeking) setTimeout(() => seeking = false, 0);
}));
$("#seek").addEventListener("input", (e) => {
  const d = cur().d;
  $("#prog").style.width = e.target.value / 10 + "%";
  $("#ptime").textContent = `${clock(e.target.value / 1e3 * d)} / ${clock(d)}`;
});
$("#seek").addEventListener("change", (e) => {
  seekTo(e.target.value / 1e3 * cur().d);
  seeking = false;
});
$("#seek").addEventListener("pointermove", (e) => {
  const r = e.target.getBoundingClientRect(), f = Math.max(0, Math.min(1, (e.clientX - r.left) / r.width)), t = $("#seektip");
  t.hidden = false;
  t.style.left = f * 100 + "%";
  t.textContent = clock(f * cur().d);
});
$("#seek").addEventListener("pointerleave", () => $("#seektip").hidden = true);
$("#pspeed").onclick = () => popup($("#pspeed"), [0.5, 0.75, 1, 1.25, 1.5, 2].map((s) => ({ label: s + "×", on: video.playbackRate === s, fn: () => {
  video.playbackRate = s;
  store.set("speed", s);
  $("#pspeed").textContent = s + "×";
} })), $("#player"));
const reopen = (extra) => play(P.id, __spreadValues({ tc: P.tc, a: P.a, s: P.burn >= 0 ? P.burn : void 0, start: cur().t }, extra));
$("#pset").onclick = () => popup($("#pset"), [{ label: "Auto (direct play when possible)", on: !P.tc, fn: () => reopen({ tc: false }) }, { label: "Always convert (compatibility)", on: P.tc, fn: () => reopen({ tc: true }) }], $("#player"));
$("#paud").onclick = () => popup($("#paud"), P.audio.map((t, i) => ({ label: t.label, on: P.a === i, fn: () => {
  store.set("alang", t.lang || "");
  reopen({ a: i });
} })), $("#player"));
function setSub(i, quiet) {
  const sub = P.subs[i];
  if (sub && sub.burn >= 0) {
    store.set("subsOn", true);
    return reopen({ s: sub.burn });
  }
  if (!sub && P.burn >= 0 && !quiet) {
    store.set("subsOn", false);
    return play(P.id, { tc: P.tc, a: P.a, start: cur().t });
  }
  P.sub = sub ? i : -1;
  if (!quiet) store.set("subsOn", !!sub);
  const ti = sub ? P.textSubs.indexOf(sub) : -1;
  $$("track", video).forEach((_, k) => {
    if (video.textTracks[k]) video.textTracks[k].mode = k === ti ? "showing" : "disabled";
  });
  if (P.casting) try {
    const ms = castSession().getSessionObj().media[0];
    ms.editTracksInfo(new chrome.cast.media.EditTracksInfoRequest(ti >= 0 ? [ti + 1] : []), () => {
    }, () => {
    });
  } catch (e) {
  }
}
$("#psub").onclick = () => popup($("#psub"), [{ label: "Off", on: P.sub < 0 && P.burn < 0, fn: () => setSub(-1) }, ...P.subs.map((s, i) => ({ label: s.label + (s.burn >= 0 ? " — burned in" : ""), on: P.sub === i || s.burn >= 0 && s.burn === P.burn, fn: () => setSub(i) }))], $("#player"));
let idleT;
function wake() {
  $("#player").classList.remove("idle");
  clearTimeout(idleT);
  idleT = setTimeout(() => {
    if (!cur().paused && !$("#player .popup")) $("#player").classList.add("idle");
  }, 3e3);
}
$("#player").addEventListener("mousemove", wake);
$("#player").addEventListener("touchstart", wake, { passive: true });
const A = { q: [], i: -1 }, audio = $("#audio");
function playQueue(items, i) {
  if (!items.length) return;
  if (P.id) closePlayer();
  A.q = items;
  A.i = i;
  loadTrack();
}
function loadTrack() {
  const t = A.q[A.i];
  if (!t) return stopAudio(true);
  if (A.hls) {
    A.hls.destroy();
    A.hls = null;
  }
  api(`/media/${t.id}/play?${CAPS}`).catch(() => ({ direct: true, url: `/api/media/${t.id}/file` })).then((info) => {
    if (A.q[A.i] !== t) return;
    if (info.direct || !window.Hls || !Hls.isSupported()) audio.src = info.url;
    else {
      const h = A.hls = new Hls();
      h.loadSource(info.url);
      h.attachMedia(audio);
      h.on(Hls.Events.ERROR, (_, d) => {
        if (d.fatal) audio.onerror();
      });
    }
    audio.play().catch(() => {
    });
  });
  audio.volume = store.get("avol", 1);
  $("#avol").value = audio.volume;
  $("#audiobar").hidden = false;
  $("#atitle").textContent = t.title;
  $("#asub").textContent = `${t.artist || "Unknown artist"} — ${t.album || ""} · ${A.i + 1}/${A.q.length}`;
  const art = $("#aart");
  art.style.background = gradient(t.album + t.artist);
  art.textContent = (t.album || t.title)[0];
  if ("mediaSession" in navigator) {
    navigator.mediaSession.metadata = new MediaMetadata({ title: t.title, artist: t.artist, album: t.album });
    navigator.mediaSession.setActionHandler("previoustrack", prevTrack);
    navigator.mediaSession.setActionHandler("nexttrack", nextTrack);
  }
  document.title = "♪ " + t.title;
}
const nextTrack = () => {
  if (A.i + 1 < A.q.length) {
    A.i++;
    loadTrack();
  } else stopAudio(true);
};
const prevTrack = () => {
  if (audio.currentTime > 4) audio.currentTime = 0;
  else if (A.i > 0) {
    A.i--;
    loadTrack();
  }
};
function audioPing(stopped) {
  const t = A.q[A.i];
  if (!t) return;
  if (leaving && navigator.sendBeacon) return navigator.sendBeacon(`/api/media/${t.id}/ping`, new Blob([JSON.stringify({ stopped: true })], { type: "application/json" }));
  fetch(`/api/media/${t.id}/ping`, { method: "POST", headers: { "Content-Type": "application/json" }, keepalive: true, body: JSON.stringify({ position: audio.currentTime || 0, duration: t.duration || audio.duration || 0, paused: audio.paused, stopped: !!stopped }) }).catch(() => {
  });
}
setInterval(() => {
  if (A.q[A.i] && !audio.paused) audioPing();
}, 15e3);
function stopAudio(hide) {
  audio.pause();
  if (hide) {
    audioPing(true);
    if (A.hls) {
      A.hls.destroy();
      A.hls = null;
    }
    audio.removeAttribute("src");
    $("#audiobar").hidden = true;
    A.q = [];
    A.i = -1;
  }
}
$("#appp").onclick = () => audio.paused ? audio.play() : audio.pause();
$("#anext").onclick = nextTrack;
$("#aprev").onclick = prevTrack;
$("#aclose").onclick = () => stopAudio(true);
audio.onended = nextTrack;
audio.onerror = () => {
  var _a2;
  toast("Cannot play “" + (((_a2 = A.q[A.i]) == null ? void 0 : _a2.title) || "track") + "” — skipping", { type: "error" });
  nextTrack();
};
audio.ontimeupdate = () => {
  var _a2, _b;
  $("#atime").textContent = clock(audio.currentTime);
  const ad = A.hls ? ((_a2 = A.q[A.i]) == null ? void 0 : _a2.duration) || audio.duration : audio.duration;
  $("#adur").textContent = clock(ad || ((_b = A.q[A.i]) == null ? void 0 : _b.duration));
  if (ad) $("#aseek").value = audio.currentTime / ad * 1e3;
};
audio.onplay = audio.onpause = () => {
  audioPing();
  $("#appp").innerHTML = ic(audio.paused ? "play" : "pause");
};
$("#aseek").oninput = (e) => {
  var _a2;
  const ad = A.hls ? ((_a2 = A.q[A.i]) == null ? void 0 : _a2.duration) || audio.duration : audio.duration;
  if (ad) audio.currentTime = e.target.value / 1e3 * ad;
};
$("#avol").oninput = (e) => {
  audio.volume = +e.target.value;
  store.set("avol", +e.target.value);
};
function playerRemote(e) {
  var _a2, _b, _c, _d, _e;
  const t = e.target, k = keyOf(e), stops = (sel) => $$(sel).filter((x) => !x.closest("[hidden]") && x.getBoundingClientRect().width > 0);
  const menu = $("#player .popup");
  if (menu) {
    const items = stops("#player .popup>div");
    if (BACKKEYS.includes(k)) {
      e.preventDefault();
      menu.remove();
      (_a2 = menu.anchor) == null ? void 0 : _a2.focus({ preventScroll: true });
      return true;
    }
    if (k === "Enter" && ((_b = t.matches) == null ? void 0 : _b.call(t, ".popup>div"))) {
      e.preventDefault();
      t.click();
      return true;
    }
    if (k === "ArrowUp" || k === "ArrowDown") {
      e.preventDefault();
      const i = items.indexOf(t), n = items[i < 0 ? 0 : (i + (k === "ArrowDown" ? 1 : -1) + items.length) % items.length];
      n == null ? void 0 : n.focus({ preventScroll: true });
      return true;
    }
    return false;
  }
  const ctl = ((_c = t.closest) == null ? void 0 : _c.call(t, "#player")) && ((_d = t.matches) == null ? void 0 : _d.call(t, "button, input[type=range]")) ? t : null;
  if (!ctl) {
    if (k !== "Enter") return false;
    e.preventDefault();
    (_e = $("#ppp") || stops("#player button")[0]) == null ? void 0 : _e.focus({ preventScroll: true });
    return true;
  }
  if (k === "Enter") return true;
  if (k === "ArrowUp") {
    e.preventDefault();
    ctl.blur();
    return true;
  }
  if ((k === "ArrowLeft" || k === "ArrowRight") && ctl.type !== "range") {
    e.preventDefault();
    const n = nextStop(ctl, stops("#player button, #player input[type=range]"), [k === "ArrowRight" ? 1 : -1, 0]);
    n == null ? void 0 : n.focus({ preventScroll: true });
    return true;
  }
  return ctl.type === "range" && (k === "ArrowLeft" || k === "ArrowRight");
}
document.addEventListener("keydown", (e) => {
  const typing = /INPUT|TEXTAREA|SELECT/.test(e.target.tagName) && e.target.type !== "range" && !e.target.readOnly;
  if (e.key === "/" && !typing) {
    e.preventDefault();
    const f = $("#setfind");
    if (f && f.offsetParent) f.focus();
    else {
      $("#bar").classList.add("searching");
      $("#search").focus();
    }
    return;
  }
  if (typing || e.ctrlKey || e.metaKey || e.altKey) return;
  if (!$("#player").hidden) {
    wake();
    if (playerRemote(e)) return;
    const k = keyOf(e).toLowerCase(), acts = {
      " ": toggle,
      k: toggle,
      arrowleft: () => skip(-5),
      arrowright: () => skip(5),
      j: () => skip(-10),
      l: () => skip(10),
      arrowup: () => setVol(+$("#pvol").value + 0.05),
      arrowdown: () => setVol(+$("#pvol").value - 0.05),
      m: () => $("#pmute").click(),
      f: fullscreen,
      c: () => {
        var _a2;
        const t = P.subs.map((x, i) => x.url ? i : -1).filter((i) => i >= 0);
        if (t.length) setSub(P.sub < 0 ? t[0] : (_a2 = t[t.indexOf(P.sub) + 1]) != null ? _a2 : -1);
      },
      a: () => P.audio.length > 1 && reopen({ a: (P.a + 1) % P.audio.length }),
      n: () => P.nextId && play(P.nextId),
      escape: () => document.fullscreenElement ? document.exitFullscreen() : closePlayer(),
      ">": () => $("#pspeed").click(),
      "0": () => seekTo(0),
      goback: closePlayer,
      browserback: closePlayer,
      backspace: closePlayer,
      mediastop: closePlayer,
      mediaplaypause: toggle,
      mediaplay: () => video.paused && toggle(),
      mediapause: () => !video.paused && toggle(),
      mediafastforward: () => skip(30),
      mediarewind: () => skip(-10),
      mediatracknext: () => P.nextId && play(P.nextId)
    };
    if (/^[1-9]$/.test(k)) {
      seekTo(cur().d * (+k / 10));
      e.preventDefault();
      return;
    }
    if (acts[k]) {
      e.preventDefault();
      e.stopImmediatePropagation();
      acts[k]();
    }
  } else if (e.key === " " && !$("#audiobar").hidden) {
    e.preventDefault();
    $("#appp").click();
  }
});
const LV = { group: null, fav: false, q: "", list: [], total: 0, ch: null, hls: null, idle: 0, timer: 0 };
const hhmm = (t) => new Date(t * 1e3).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
const chanLogo = (c) => c.logo ? `<img loading="lazy" src="/api/live/channels/${c.id}/logo" alt="" onerror="this.replaceWith(Object.assign(document.createElement('span'),{textContent:this.dataset.i}))" data-i="${esc((c.name || "?").trim()[0].toUpperCase())}">` : `<span>${esc((c.name || "?").trim()[0].toUpperCase())}</span>`;
function chanCard(c) {
  const now = Date.now() / 1e3, pct = c.now ? Math.max(0, Math.min(100, (now - c.now.start) / (c.now.stop - c.now.start) * 100)) : 0;
  return `<div class="chan" data-ch="${c.id}" tabindex="0" role="button" aria-label="Watch ${esc(c.name)}"><div class="clogo" style="background:${gradient(c.name)}">${chanLogo(c)}</div>
    <div class="g"><b>${c.number ? `<span class="cnum">${esc(c.number)}</span>` : ""}${esc(c.name)}</b>
    ${c.now ? `<span class="cnow">${esc(c.now.title)}</span><div class="npbar"><i style="width:${pct}%"></i></div>` : `<span class="cnow mut">${esc(c.group || "Live")}</span>`}
    ${c.next ? `<span class="cnext">${hhmm(c.next.start)} · ${esc(c.next.title)}</span>` : ""}</div>
    <button class="ib cfav ${c.fav ? "on" : ""}" data-fav="${c.id}" title="${c.fav ? "Remove from favourites" : "Add to favourites"}" aria-label="${c.fav ? "Remove from favourites" : "Add to favourites"}">${ic("star", 22)}</button></div>`;
}
function loadChannels(more) {
  return __async(this, null, function* () {
    const p = new URLSearchParams({ limit: 60, offset: more ? LV.list.length : 0 });
    if (LV.fav) p.set("fav", "1");
    else if (LV.group !== null) p.set("group", LV.group);
    if (LV.q) p.set("q", LV.q);
    const r = yield api("/live/channels?" + p);
    LV.list = more ? LV.list.concat(r.channels) : r.channels;
    LV.total = r.total;
  });
}
function paintChannels() {
  const g = $("#lgrid");
  if (!g) return;
  g.innerHTML = LV.list.map(chanCard).join("") || `<div class="empty" style="grid-column:1/-1"><div>${LV.fav ? "No favourites yet. Choose “Choose favourites”, then the channels you want here." : "No channels match."}</div></div>`;
  $("#lmore").hidden = LV.list.length >= LV.total;
  $("#lcount").textContent = LV.total.toLocaleString() + (LV.total === 1 ? " channel" : " channels");
}
function pageLive() {
  return __async(this, null, function* () {
    document.title = "Live TV · Aurora";
    const info = yield api("/live/groups");
    liveInfo = info;
    if (!info.total) {
      afterRender = () => {
      };
      return noLive();
    }
    if (LV.group !== null && !info.groups.some((g) => g.name === LV.group)) LV.group = null;
    yield loadChannels();
    afterRender = () => {
      paintChannels();
      let t;
      $("#lgroup").onchange = (e) => __async(this, null, function* () {
        pickGroup(e.target.value);
        yield loadChannels();
        paintChannels();
      });
      $("#lq").oninput = (e) => {
        clearTimeout(t);
        t = setTimeout(() => __async(this, null, function* () {
          LV.q = e.target.value.trim();
          yield loadChannels();
          paintChannels();
        }), 250);
      };
      $("#lmore").onclick = () => __async(this, null, function* () {
        yield loadChannels(true);
        paintChannels();
      });
      const favMode = (on) => {
        LV.favEdit = on;
        $("#lgrid").classList.toggle("favedit", on);
        $("#lfavedit").innerHTML = on ? `${ic("check", 18)}&nbsp;Done` : `${ic("star", 18)}&nbsp;Choose favourites`;
      };
      $("#lfavedit").onclick = () => favMode(!LV.favEdit);
      favMode(false);
      $("#lgrid").onclick = (e) => __async(this, null, function* () {
        const f = e.target.closest("[data-fav]"), card = e.target.closest("[data-ch]");
        if (f || card && LV.favEdit) {
          e.stopPropagation();
          const c = LV.list.find((x) => x.id === +(f ? f.dataset.fav : card.dataset.ch));
          if (!c) return;
          c.fav = !c.fav;
          yield api(`/live/channels/${c.id}/fav`, c.fav ? "PUT" : "DELETE");
          if (LV.fav && !c.fav) {
            yield loadChannels();
          }
          paintChannels();
          toast(c.fav ? `${c.name} added to favourites` : `${c.name} removed from favourites`);
          return;
        }
        if (card) playLive(+card.dataset.ch);
      });
      clearInterval(LV.timer);
      LV.timer = setInterval(() => __async(this, null, function* () {
        if (!$("#lgrid")) return clearInterval(LV.timer);
        if (document.hidden || LV.ch) return;
        const n = LV.list.length;
        try {
          const p = new URLSearchParams({ limit: Math.min(200, Math.max(60, n)), offset: 0 });
          if (LV.fav) p.set("fav", "1");
          else if (LV.group !== null) p.set("group", LV.group);
          if (LV.q) p.set("q", LV.q);
          const r = yield api("/live/channels?" + p);
          if (n <= 200) {
            LV.list = r.channels;
            LV.total = r.total;
            paintChannels();
          }
        } catch (e) {
        }
      }), 6e4);
    };
    return liveTabs("") + `<div class="frow livebar">${groupSelect(info)}
    <input id="lq" type="text" placeholder="Find a channel" value="${esc(LV.q)}" aria-label="Find a channel"><button class="ghost" id="lfavedit"></button></div>
    <div class="changrid" id="lgrid"></div><p style="text-align:center"><button class="ghost" id="lmore" hidden>Show more channels</button></p>`;
  });
}
function liveEl() {
  let el = $("#livep");
  if (el) return el;
  el = document.createElement("div");
  el.id = "livep";
  el.hidden = true;
  el.innerHTML = `<video id="lvideo" playsinline></video><div id="lspin"></div><div id="lmsg" hidden></div>
    <div id="lui"><div class="ptop"><button class="ib" id="lclose" title="Close (Esc)">${ic("back")}</button><div class="clogo sm" id="llogo"></div><div class="ltitle"><b id="lname"></b><span id="lnow"></span></div><span class="livebadge">LIVE</span></div>
    <div id="lrecmenu" hidden></div><div class="lbot"><button class="ib" id="lprev" title="Previous channel (↑)">${ic("left")}</button><button class="ib" id="lnext" title="Next channel (↓)">${ic("right")}</button><button class="ib" id="lrec" title="Record" aria-label="Record" hidden><i></i></button><span class="sp" style="flex:1"></span>
    <button class="ib" id="lmute" title="Mute (M)">${ic("vol")}</button><input id="lvol" type="range" min="0" max="1" step="0.05" aria-label="Volume"><button class="ib" id="lfs" title="Full screen (F)">${ic("fs")}</button></div></div>`;
  document.body.append(el);
  const v = $("#lvideo"), wakeL = () => {
    el.classList.remove("idle");
    clearTimeout(LV.idle);
    LV.idle = setTimeout(() => {
      if (!v.paused && $("#lmsg").hidden && $("#lrecmenu").hidden) el.classList.add("idle");
    }, 3500);
  };
  ["mousemove", "touchstart", "keydown", "click"].forEach((ev) => el.addEventListener(ev, wakeL));
  LV.wake = wakeL;
  $("#lrec").onclick = liveRecMenu;
  $("#lrecmenu").onclick = (e) => {
    const b = e.target.closest("[data-rs]");
    if (b) liveRecPick(b.dataset.rs);
  };
  $("#lclose").onclick = closeLive;
  $("#lprev").onclick = () => stepLive(-1);
  $("#lnext").onclick = () => stepLive(1);
  $("#lfs").onclick = () => toggleFull(el, v);
  const vol = (x) => {
    v.volume = x;
    v.muted = x === 0;
    store.set("vol", x);
    $("#lvol").value = x;
    $("#lmute").innerHTML = ic(x ? "vol" : "mute");
  };
  $("#lvol").oninput = (e) => vol(+e.target.value);
  $("#lmute").onclick = () => vol(v.volume && !v.muted ? 0 : store.get("lastvol", 1) || 1);
  v.addEventListener("volumechange", () => {
    if (v.volume) store.set("lastvol", v.volume);
  });
  ["waiting", "loadstart"].forEach((ev) => v.addEventListener(ev, () => {
    if ($("#lmsg").hidden) $("#lspin").hidden = false;
  }));
  ["playing", "canplay"].forEach((ev) => v.addEventListener(ev, () => $("#lspin").hidden = true));
  v.addEventListener("click", () => v.paused ? v.play() : null);
  LV.vol = vol;
  return el;
}
function liveFail(msg) {
  $("#lspin").hidden = true;
  const m = $("#lmsg");
  m.hidden = false;
  m.innerHTML = `<b>This channel is not playing</b><span>${esc(msg)}</span><div><button id="lretry">Try again</button><button class="ghost" id="lback">Back to channels</button></div>`;
  $("#lretry").onclick = () => playLive(LV.ch.id);
  $("#lback").onclick = closeLive;
  $("#livep").classList.remove("idle");
}
function playLive(id) {
  return __async(this, null, function* () {
    var _a2;
    if (P.id) closePlayer();
    stopAudio(true);
    if (window.AuroraApp && AuroraApp.live) return AuroraApp.live(String(id), liveFilter(new URLSearchParams()).toString());
    let c = LV.list.find((x) => x.id === id);
    if (!c) {
      try {
        c = (yield api("/live/channels?id=" + id)).channels[0];
      } catch (e) {
      }
    }
    if (!c) return toast("Channel not found", { type: "error" });
    const el = liveEl(), v = $("#lvideo");
    if (LV.ch && LV.ch.id !== id) leaveLive();
    if (LV.hls) {
      LV.hls.destroy();
      LV.hls = null;
    }
    if (!LV.ch) LV.from = focusKey(document.activeElement);
    LV.ch = c;
    el.hidden = false;
    document.body.classList.add("noscroll");
    $("#lmsg").hidden = true;
    $("#lspin").hidden = false;
    if (!el.contains(document.activeElement)) {
      el.tabIndex = -1;
      el.focus({ preventScroll: true });
    }
    (_a2 = LV.wake) == null ? void 0 : _a2.call(LV);
    $("#lname").textContent = (c.number ? c.number + "  " : "") + c.name;
    $("#lnow").textContent = c.now ? `${c.now.title} · until ${hhmm(c.now.stop)}` : c.group || "";
    $("#llogo").innerHTML = chanLogo(c);
    $("#llogo").style.background = gradient(c.name);
    document.title = "▶ " + c.name;
    LV.vol(store.get("vol", 1));
    LV.rec = null;
    $("#lrec").hidden = true;
    $("#lrecmenu").hidden = true;
    liveRecState();
    const url = `/api/live/channels/${id}/hls/index.m3u8`;
    if (window.Hls && Hls.isSupported()) {
      const h = LV.hls = new Hls({ manifestLoadingTimeOut: 5e4, manifestLoadingMaxRetry: 0, levelLoadingTimeOut: 2e4, liveSyncDurationCount: 3, maxBufferLength: 20 });
      let recovered = 0;
      h.on(Hls.Events.ERROR, (_, d) => {
        var _a3;
        if (!d.fatal || LV.hls !== h) return;
        if (d.type === Hls.ErrorTypes.MEDIA_ERROR && recovered++ < 2) return h.recoverMediaError();
        let msg = "";
        try {
          msg = JSON.parse(((_a3 = d.networkDetails) == null ? void 0 : _a3.responseText) || "{}").error || "";
        } catch (e) {
        }
        h.destroy();
        LV.hls = null;
        liveFail(msg || "The channel stopped sending video. It may be off the air, or your provider may be busy.");
      });
      h.loadSource(url);
      h.attachMedia(v);
    } else {
      v.src = url;
      v.onerror = () => liveFail("The channel could not be played on this device.");
    }
    v.play().catch(() => {
    });
  });
}
function leaveLive() {
  if (LV.ch) fetch(`/api/live/channels/${LV.ch.id}/stop`, { method: "POST", keepalive: true }).catch(() => {
  });
}
function closeLive() {
  if (!LV.ch) return;
  const was = LV.ch.id;
  leaveLive();
  LV.ch = null;
  if (LV.hls) {
    LV.hls.destroy();
    LV.hls = null;
  }
  const v = $("#lvideo");
  v.onerror = null;
  v.pause();
  v.removeAttribute("src");
  v.load();
  if (document.fullscreenElement) document.exitFullscreen();
  $("#livep").hidden = true;
  document.body.classList.remove("noscroll");
  document.title = "Live TV · Aurora";
  const back = LV.from && $(LV.from) || $(`.chan[data-ch="${was}"]`) || $(".chan[data-ch]");
  LV.from = null;
  if (back) {
    dpad ? dpadFocus(back) : back.focus({ preventScroll: true });
    back.scrollIntoView({ block: "nearest" });
  }
  if (location.hash === "#/live/guide" && $("#ggrid")) loadGuide(false, true).then(paintGuide).catch(() => {
  });
}
function stepLive(d) {
  if (!LV.ch || !LV.list.length) return;
  $("#lrecmenu").hidden = true;
  const i = LV.list.findIndex((x) => x.id === LV.ch.id);
  const n = LV.list[(i + d + LV.list.length) % LV.list.length];
  if (n && n.id !== LV.ch.id) playLive(n.id);
}
window.addEventListener("pagehide", leaveLive);
document.addEventListener("keydown", (e) => {
  if (!LV.ch) return;
  const k = keyOf(e).toLowerCase(), acts = { escape: () => !$("#lrecmenu").hidden ? $("#lrecmenu").hidden = true : document.fullscreenElement ? document.exitFullscreen() : closeLive(), backspace: closeLive, browserback: closeLive, goback: closeLive, arrowup: () => stepLive(-1), arrowdown: () => stepLive(1), pageup: () => stepLive(-1), pagedown: () => stepLive(1), channelup: () => stepLive(1), channeldown: () => stepLive(-1), m: () => $("#lmute").click(), f: () => $("#lfs").click() };
  if (/BUTTON|INPUT/.test(e.target.tagName) && (k === "enter" || k === " ")) return;
  if (!$("#lrecmenu").hidden && (k === "arrowup" || k === "arrowdown")) return;
  if (acts[k]) {
    e.preventDefault();
    e.stopImmediatePropagation();
    acts[k]();
  }
}, true);
const pill = (state, text) => `<span class="pill ${state}">${text}</span>`;
const GD = { from: 0, hours: 6, rows: [], total: 0, start: 0, end: 0, can: false, lo: 0, hi: 0, timer: 0 };
const liveTabs = (cur2) => `<div class="livehead"><h1>Live TV</h1><div class="seg">${[["", "Channels"], ["/guide", "Guide"], ["/recordings", "Recordings"]].map(([p, t]) => `<a href="#/live${p}" class="${cur2 === p ? "on" : ""}">${t}</a>`).join("")}</div><span class="mut" id="lcount"></span></div>`;
const fsize = (b) => b >= 2 ** 30 ? (b / 2 ** 30).toFixed(1) + " GB" : b >= 2 ** 20 ? Math.round(b / 2 ** 20) + " MB" : Math.max(b ? 1 : 0, Math.round(b / 1024)) + " KB";
const dayName = (t) => {
  const d = new Date(t * 1e3), n = /* @__PURE__ */ new Date(), day = (k) => new Date(n.getFullYear(), n.getMonth(), n.getDate() + k).toDateString();
  return d.toDateString() === day(0) ? "Today" : d.toDateString() === day(1) ? "Tomorrow" : d.toDateString() === day(-1) ? "Yesterday" : d.toLocaleDateString([], { weekday: "short", month: "short", day: "numeric" });
};
const liveFilter = (p) => {
  if (LV.fav) p.set("fav", "1");
  else if (LV.group !== null) p.set("group", LV.group);
  if (LV.q) p.set("q", LV.q);
  return p;
};
const groupSelect = (info) => {
  var _a2;
  const sel = LV.fav ? "fav" : LV.group === null ? "all" : LV.group;
  return `<select id="lgroup" aria-label="Channel group"><option value="all" ${sel === "all" ? "selected" : ""}>All channels (${info.total.toLocaleString()})</option><option value="fav" ${sel === "fav" ? "selected" : ""}>★ Favourites (${info.favourites})</option>
    ${info.groups.length > 1 || ((_a2 = info.groups[0]) == null ? void 0 : _a2.name) ? `<optgroup label="Groups">${info.groups.map((g) => `<option value="${esc(g.name)}" ${sel === g.name ? "selected" : ""}>${esc(g.name || "No group")} (${g.count})</option>`).join("")}</optgroup>` : ""}</select>`;
};
const pickGroup = (v) => {
  LV.fav = v === "fav";
  LV.group = v === "all" || LV.fav ? null : v;
};
const noLive = () => empty("livetv", "No live TV channels yet.", me.admin ? '<p class="mut">Add an M3U playlist, an Xtream account or an HDHomeRun tuner.</p><p><a href="#/admin/livetv"><button>Add a live TV source</button></a></p>' : "<p>Ask your admin to add a live TV source.</p>");
function loadGuide(more, keep) {
  return __async(this, null, function* () {
    const p = liveFilter(new URLSearchParams({ limit: keep ? Math.min(200, Math.max(40, GD.rows.length)) : 40, offset: more ? GD.rows.length : 0, hours: GD.hours }));
    if (GD.from) p.set("from", GD.from);
    const r = yield api("/live/guide?" + p);
    GD.rows = more ? GD.rows.concat(r.channels) : r.channels;
    Object.assign(GD, { total: r.total, start: r.from, end: r.to, can: r.canRecord, lo: r.guideFrom, hi: r.guideTo });
  });
}
function paintGuide() {
  const box = $("#ggrid");
  if (!box) return;
  const phone = innerWidth < 700, ppm = phone ? 4 : 6, chW = phone ? 92 : 216, W = (GD.end - GD.start) / 60 * ppm, now = Date.now() / 1e3;
  const x = (t) => Math.max(0, Math.min(W, (t - GD.start) / 60 * ppm));
  let ticks = "";
  for (let t = GD.start; t < GD.end; t += 1800) ticks += `<span style="width:${30 * ppm}px">${hhmm(t)}</span>`;
  const rows = GD.rows.map((c, i) => {
    const progs = c.programs.map((p, j) => {
      const l = x(p.start), w = x(p.stop) - l;
      if (w < 4) return "";
      const live = p.start <= now && p.stop > now, what = p.rec === "recording" ? "Recording now" : p.rec === "scheduled" ? "Will be recorded" : p.rec === "done" ? "Recorded" : "";
      return `<button class="gp ${live ? "live" : p.stop <= now ? "past" : ""}" style="left:${l}px;width:${w - 3}px" data-gp="${i},${j}" title="${esc(p.title)} · ${hhmm(p.start)} – ${hhmm(p.stop)}${what ? " · " + what : ""}"><b>${p.rec ? `<i class="recdot ${p.rec}" aria-label="${what}"></i>` : ""}${esc(p.title)}</b><span>${hhmm(p.start)} – ${hhmm(p.stop)}</span></button>`;
    }).join("");
    return `<div class="grow"><button class="gch" data-gch="${c.id}" title="Watch ${esc(c.name)}"><div class="clogo sm" style="background:${gradient(c.name)}">${chanLogo(c)}</div><span>${c.number ? `<i>${esc(c.number)}</i>` : ""}${esc(c.name)}</span></button>
      <div class="gline" style="width:${W}px">${progs || `<button class="gp none" style="left:0;width:${W - 3}px" data-gch="${c.id}"><b>No guide information</b><span>Press to watch this channel</span></button>`}</div></div>`;
  }).join("");
  box.style.setProperty("--chw", chW + "px");
  box.innerHTML = `<div class="grow ghead"><div class="gch gcorner">${dayName(GD.start)}</div><div class="gline gticks" style="width:${W}px">${ticks}</div></div>${rows || '<div class="quiet" style="padding:26px">No channels match.</div>'}${now >= GD.start && now < GD.end && rows ? `<i class="gnow" style="left:${chW + x(now)}px"></i>` : ""}`;
  $("#gmore").hidden = GD.rows.length >= GD.total;
  $("#lcount").textContent = `${dayName(GD.start)}, ${hhmm(GD.start)} – ${hhmm(GD.end)}`;
  $("#gprev").disabled = !GD.lo || GD.start <= GD.lo;
  $("#gnext").disabled = !GD.hi || GD.end >= GD.hi;
}
function recordProg(c, p, series) {
  return __async(this, null, function* () {
    const r = yield api("/live/recordings", "POST", { channelId: c.id, start: p.start, stop: p.stop, title: p.title, desc: p.desc || "", series: !!series });
    toast(series ? `Every episode of “${p.title}” on ${c.name} will be recorded` : p.start <= Date.now() / 1e3 ? "Recording started" : "Recording scheduled");
    return r;
  });
}
function progModal(c, p) {
  const now = Date.now() / 1e3, live = p.start <= now && p.stop > now, over = p.stop <= now;
  let acts = live ? `<button id="gwatch">Watch now</button>` : "";
  if (p.rec === "recording") acts += GD.can ? `<button class="danger" id="gstop">Stop recording</button>` : "";
  else if (p.rec === "scheduled") acts += GD.can ? `<button class="danger" id="gstop">Cancel recording</button>` : "";
  else if (p.rec === "done") acts += `<a href="#/live/recordings"><button class="ghost" data-close>See the recording</button></a>`;
  else if (!over && GD.can) acts += `<button class="${live ? "ghost" : ""}" id="grec">Record</button><button class="ghost" id="gser">Record every episode</button>`;
  modal(`<h2>${esc(p.title)}</h2><p class="mut">${esc(c.name)} · ${dayName(p.start)}, ${hhmm(p.start)} – ${hhmm(p.stop)}${live ? " · on now" : over ? " · finished" : ""}</p>
    ${p.rec ? `<p>${pill(p.rec === "done" ? "ok" : "bad", p.rec === "recording" ? "Recording now" : p.rec === "scheduled" ? "Will be recorded" : "Recorded")}</p>` : ""}${p.desc ? `<p>${esc(p.desc)}</p>` : ""}
    <div class="frow">${acts}<button class="ghost" data-close>Close</button></div><p id="gmsg"></p>`);
  const after = () => __async(this, null, function* () {
    closeModal();
    yield loadGuide(false, true);
    paintGuide();
  }), run = (fn) => () => __async(this, null, function* () {
    try {
      yield fn();
      yield after();
    } catch (e) {
      const el = $("#gmsg");
      el.className = "err";
      el.textContent = e.message;
    }
  });
  if ($("#gwatch")) $("#gwatch").onclick = () => {
    closeModal();
    playLive(c.id);
  };
  if ($("#grec")) $("#grec").onclick = run(() => recordProg(c, p));
  if ($("#gser")) $("#gser").onclick = run(() => recordProg(c, p, true));
  if ($("#gstop")) $("#gstop").onclick = run(() => __async(this, null, function* () {
    yield api("/live/recordings/" + p.recId, "DELETE");
    toast(p.rec === "recording" ? "Recording stopped. What was recorded so far is kept." : "Recording cancelled");
  }));
}
function pageGuide() {
  return __async(this, null, function* () {
    document.title = "TV Guide · Aurora";
    const info = yield api("/live/groups");
    liveInfo = info;
    if (!info.total) {
      afterRender = () => {
      };
      return noLive();
    }
    if (LV.group !== null && !info.groups.some((g) => g.name === LV.group)) LV.group = null;
    yield loadGuide();
    afterRender = () => {
      paintGuide();
      let t;
      const again = () => __async(this, null, function* () {
        yield loadGuide();
        paintGuide();
        $("#gwrap").scrollLeft = 0;
      });
      $("#lgroup").onchange = (e) => {
        pickGroup(e.target.value);
        again();
      };
      $("#lq").oninput = (e) => {
        clearTimeout(t);
        t = setTimeout(() => {
          LV.q = e.target.value.trim();
          again();
        }, 250);
      };
      $("#gmore").onclick = () => __async(this, null, function* () {
        yield loadGuide(true);
        paintGuide();
      });
      const half = GD.hours * 1800;
      $("#gprev").onclick = () => {
        GD.from = Math.max(GD.start - half, Math.floor(GD.lo / 1800) * 1800);
        again();
      };
      $("#gnext").onclick = () => {
        GD.from = GD.start + half;
        again();
      };
      $("#gnowb").onclick = () => {
        GD.from = 0;
        again();
      };
      $("#ggrid").onclick = (e) => {
        const g = e.target.closest("[data-gp]");
        if (g) {
          const [i, j] = g.dataset.gp.split(",").map(Number), c = GD.rows[i];
          return progModal(c, c.programs[j]);
        }
        const ch = e.target.closest("[data-gch]");
        if (ch) playLive(+ch.dataset.gch);
      };
      clearInterval(GD.timer);
      GD.timer = setInterval(() => __async(this, null, function* () {
        if (!$("#ggrid")) return clearInterval(GD.timer);
        if (document.hidden || LV.ch || !$("#modal").hidden) return;
        try {
          const w = $("#gwrap"), l = w.scrollLeft, tp = w.scrollTop;
          yield loadGuide(false, true);
          paintGuide();
          w.scrollLeft = l;
          w.scrollTop = tp;
        } catch (e) {
        }
      }), 6e4);
    };
    return liveTabs("/guide") + `<div class="frow livebar">${groupSelect(info)}<input id="lq" type="text" placeholder="Find a channel" value="${esc(LV.q)}" aria-label="Find a channel">
    <span class="sp"></span><button class="ghost sm" id="gprev">◀ Earlier</button><button class="ghost sm" id="gnowb">Now</button><button class="ghost sm" id="gnext">Later ▶</button></div>
    <div class="gwrap" id="gwrap"><div class="ggrid" id="ggrid"></div></div><p style="text-align:center"><button class="ghost" id="gmore" hidden>Show more channels</button></p>
    <p class="mut">Press a programme to watch or record it. <i class="recdot scheduled"></i> will be recorded &nbsp; <i class="recdot recording"></i> recording now &nbsp; <i class="recdot done"></i> recorded</p>`;
  });
}
function pageRecordings() {
  return __async(this, null, function* () {
    document.title = "Recordings · Aurora";
    const nid = navId, r = yield api("/live/recordings"), can2 = r.canRecord;
    const of = (...s) => r.recordings.filter((x) => s.includes(x.status));
    const live = of("recording"), soon = of("scheduled").sort((a, b) => a.start - b.start), done = of("done", "failed").sort((a, b) => b.start - a.start);
    const row2 = (x) => {
      const st = { recording: pill("bad", "Recording now"), scheduled: "", done: x.watched ? pill("", "Watched") : "", failed: pill("warn", "Did not record") }[x.status];
      let acts = "";
      if (x.status === "done" && x.mediaId) acts += `<button class="sm" data-rplay="${x.mediaId}">${x.position > 30 && !x.watched ? "Resume" : "Play"}</button>`;
      if (can2) acts += `<button class="${x.status === "recording" ? "danger" : "ghost"} sm" data-rdel="${x.id}" data-st="${x.status}">${x.status === "recording" ? "Stop" : x.status === "scheduled" ? "Cancel" : "Delete"}</button>`;
      return `<div class="hrow"><div class="libic">${ic(x.status === "scheduled" ? "clock" : "livetv", 24)}</div><div class="g"><b>${esc(x.title)} ${st}</b>
      <span>${esc(x.channel)} · ${dayName(x.start)}, ${hhmm(x.start)} – ${hhmm(x.stop)}${x.size ? " · " + fsize(x.size) : ""}${x.series ? " · part of a series" : ""}</span>
      ${x.error ? `<span class="err">${esc(x.error)}</span>` : ""}</div><div class="libact">${acts}</div></div>`;
    };
    const sect = (title, list, none) => list.length || none ? `<h2 class="rech">${title}${list.length ? ` <span class="count">${list.length}</span>` : ""}</h2><div class="panel flush">${list.map(row2).join("") || `<div class="quiet" style="padding:22px">${none}</div>`}</div>` : "";
    afterRender = () => {
      $$("[data-rplay]").forEach((b) => b.onclick = () => play(+b.dataset.rplay));
      $$("[data-rdel]").forEach((b) => b.onclick = () => __async(this, null, function* () {
        const st = b.dataset.st;
        if (st !== "scheduled" && !confirm({ done: "Delete this recording? The video file is removed from the disk.", recording: "Stop this recording? What was recorded so far is kept." }[st] || "Remove this entry?")) return;
        try {
          yield api("/live/recordings/" + b.dataset.rdel, "DELETE");
          toast(st === "recording" ? "Recording stopped. What was recorded so far is kept." : st === "scheduled" ? "Recording cancelled" : "Deleted");
        } catch (e) {
          toast(e.message, { type: "error" });
        }
        route();
      }));
      $$("[data-ruledel]").forEach((b) => b.onclick = () => __async(this, null, function* () {
        if (!confirm("Stop recording this series? Episodes already recorded are kept.")) return;
        try {
          yield api("/live/rules/" + b.dataset.ruledel, "DELETE");
          toast("Series removed");
        } catch (e) {
          toast(e.message, { type: "error" });
        }
        route();
      }));
      if (live.length || soon.some((x) => x.start - Date.now() / 1e3 < 120)) setTimeout(() => {
        if (nid === navId && location.hash === "#/live/recordings" && !P.id && !LV.ch && $("#modal").hidden) route();
      }, 1e4);
    };
    const rules = r.rules.length ? `<h2 class="rech">Series</h2><div class="panel flush">${r.rules.map((x) => `<div class="hrow"><div class="libic">${ic("tv", 24)}</div><div class="g"><b>${esc(x.title)}</b><span>Every episode on ${esc(x.channel)}</span></div>${can2 ? `<div class="libact"><button class="ghost sm" data-ruledel="${x.id}">Stop recording this series</button></div>` : ""}</div>`).join("")}</div>` : "";
    const nothing = !r.recordings.length && !r.rules.length;
    return liveTabs("/recordings") + (nothing ? empty("⏺", "No recordings yet.", can2 ? '<p class="mut">Open the guide, choose a programme and press Record. You can also press the record button while watching a channel.</p><p><a href="#/live/guide"><button>Open the guide</button></a></p>' : '<p class="mut">Only an administrator can record on this server.</p>') : sect("Recording now", live) + sect("Scheduled", soon) + rules + sect("Recorded", done, "Nothing recorded yet."));
  });
}
function liveRecState() {
  return __async(this, null, function* () {
    const b = $("#lrec");
    if (!b || !LV.ch) return;
    const id = LV.ch.id;
    try {
      const r = yield api("/live/recordings"), now = Date.now() / 1e3;
      if (!LV.ch || LV.ch.id !== id) return;
      LV.rec = r.recordings.find((x) => x.channelId === id && x.id !== LV.stopped && (x.status === "recording" || x.status === "scheduled" && x.start <= now + 30)) || null;
      b.hidden = !r.canRecord;
      b.classList.toggle("on", !!LV.rec);
      b.title = LV.rec ? "Recording. Press to stop." : "Record";
    } catch (e) {
      b.hidden = true;
    }
  });
}
function liveRecMenu() {
  const m = $("#lrecmenu"), c = LV.ch, now = Date.now() / 1e3;
  if (!m.hidden) return m.hidden = true;
  const len = (n) => n < 60 ? n + " minutes" : n === 60 ? "1 hour" : n / 60 + " hours";
  m.innerHTML = LV.rec ? `<b>Recording “${esc(LV.rec.title)}” until ${hhmm(LV.rec.stop)}</b><button class="danger" data-rs="stop">Stop recording</button>` : `<b>Record this channel</b>${c.now && c.now.stop > now ? `<button data-rs="prog">${esc(c.now.title)} (until ${hhmm(c.now.stop)})</button>` : ""}${[30, 60, 120, 180].map((n) => `<button class="ghost" data-rs="${n}">The next ${len(n)}</button>`).join("")}`;
  m.hidden = false;
  m.querySelector("button").focus({ preventScroll: true });
}
function liveRecPick(k) {
  return __async(this, null, function* () {
    const c = LV.ch;
    $("#lrecmenu").hidden = true;
    if (!c) return;
    try {
      if (k === "stop") {
        yield api("/live/recordings/" + LV.rec.id, "DELETE");
        LV.stopped = LV.rec.id;
        toast("Recording stopped. Find it under Recordings.");
      } else {
        yield api("/live/recordings", "POST", k === "prog" ? { channelId: c.id, start: c.now.start, stop: c.now.stop, title: c.now.title, desc: c.now.desc || "" } : { channelId: c.id, minutes: +k, title: c.name });
        toast("Recording started");
      }
    } catch (e) {
      toast(e.message, { type: "error" });
    }
    yield liveRecState();
  });
}
const GROUP_HUE = { "Your server": 255, Watching: 205, "Looking after it": 150, "Account & more": 35, "My preferences": 170 };
const ADMIN_BLURB = { overview: "How your server is doing right now: what needs you, who is watching and what happened lately." };
function adminGroups() {
  const mine = ["My preferences", [
    ["home", "Home screen", "home", "Choose what your home screen shows. These choices are yours, and they follow you to every device."],
    ["playback", "Playback", "play", "Your language and next-episode choices. They follow you to every device."],
    ["subtitles", "Subtitles", "cc", "How subtitles look when you watch in a web browser."],
    ["profile", "Profile", "person", "Your account and password."]
  ]];
  if (!me.admin) return [mine];
  return [
    ["Your server", [
      ["overview", "Overview", "dash", ""],
      ["libraries", "Libraries", "folder", "The folders on this " + PC + " that Aurora shows as movies, TV shows and music."],
      ["users", "People", "users", "Who can sign in. Each person gets their own watch history and My List."],
      ["livetv", "Live TV", "livetv", "Add your own channels: an M3U playlist, an Xtream account or an HDHomeRun tuner."],
      ["requestserver", "Aurora Requests", "bookmark", "Show Discover and Requests from Aurora Requests, a separate server, inside Aurora."]
    ]],
    ["Watching", [
      ["remote", "Phones & TVs", "tv", "How to watch on phones, tablets and TVs, at home and away."],
      ["devices", "Signed-in devices", "devices", "Browsers, phones and TVs that are signed in right now."],
      ["dlna", "Smart TVs (DLNA)", "castic", "Let smart TVs, consoles and VLC find Aurora without the app."],
      ["transcoding", "Video conversion", "tune", "When a phone or TV cannot play a file as it is, Aurora converts it while you watch."],
      ["network", "Ports & security", "net", "The addresses and ports people use to reach this server, and its secure connection."]
    ]],
    ["Looking after it", [
      ["tasks", "Automations", "clock", "Jobs Aurora does by itself in the background. Choose how often, or at what time of day, each one runs, or start one now."],
      ["backup", "Backups", "backup", "Save a copy of your users, watch history and settings, and bring it back later."],
      ["updates", "Updates", "update", "Keep Aurora up to date."],
      ["activity", "History", "info", "What happened on this server. Things that happen many times are grouped."],
      ["logs", "Server log", "logs", "A running record of what the server is doing. Useful when something goes wrong."]
    ]],
    ["Account & more", [
      ["pass", "Aurora Pass", "key", "Your key for live TV and recording, watching away from home and faster conversion."],
      ["general", "Name & posters", "gear", "The server's name, and the posters and descriptions for your movies and shows."],
      ["apikeys", "Access keys", "key", "Let scripts and other programs talk to Aurora."],
      ["metadata", "Fix titles & artwork", "edit", "Check and correct titles, posters and descriptions in one place."],
      ["database", "Database", "db", "Where Aurora keeps its records, and how big they are."]
    ]],
    mine
  ];
}
const SETTING_INDEX = [
  ["Server name", "The name shown at the top of the Overview", "general", "#sn", 1],
  ["Posters and descriptions", "Artwork and descriptions from The Movie Database (TMDb), with your own key", "general", "#tm", 1],
  ["Add a library", "A folder of movies, shows or music", "libraries", "#ln", 1],
  ["Library folders", "Add or remove folders, or look for new files", "libraries", "", 1],
  ["How often Aurora looks for new files", "Scan all libraries every hour, or at a time of day", "tasks", "", 1],
  ["Add a person", "Accounts for the people who watch", "users", "", 1],
  ["Reset someone's password", "Give a person a new password", "users", "", 1],
  ["Change your password", "Your own sign-in", "profile", "", 0],
  ["Home screen rows", "Which rows your home screen shows", "home", "", 0],
  ["Sound language", "Which language plays first", "playback", "#pa", 0],
  ["Subtitle language", "Which language Aurora turns on by itself", "playback", "#pl", 0],
  ["Play the next episode automatically", "For TV shows", "playback", "#pn", 0],
  ["How subtitles look", "Size, colour and background in a web browser", "subtitles", "", 0],
  ["Graphics card for converting video", "Faster and quieter conversion with NVIDIA, Intel or AMD graphics", "transcoding", "", 1],
  ["ffmpeg", "The converter Aurora uses for sound and video", "transcoding", "#ff", 1],
  ["Temporary files", "Clear converted video", "transcoding", "", 1],
  ["Watch away from home", "Reach Aurora from the internet (remote access)", "remote", "#ra", 1],
  ["Android app", "The app for phones, tablets and Android TV", "remote", "", 1],
  ["Chromecast", "Cast from Chrome or Edge to a TV", "remote", "", 1],
  ["DLNA", "Let smart TVs, consoles and VLC find Aurora", "dlna", "", 1],
  ["Ports and secure connection (https)", "The secure port and your own certificate", "network", "#hp", 1],
  ["Signed-in devices", "See and sign out phones, TVs and browsers", "devices", "", 1],
  ["Live TV sources", "M3U playlist, Xtream account or HDHomeRun tuner", "livetv", "", 1],
  ["TV guide", "Programme listings (XMLTV) for your channels", "livetv", "", 1],
  ["Recordings folder", "Where recordings go, and starting early or ending late", "livetv", "#dvf", 1],
  ["Aurora Pass key", "Live TV, recording, away from home and faster conversion", "pass", "", 1],
  ["Aurora Requests", "Show Discover and Requests inside Aurora", "requestserver", "", 1],
  ["Back up now", "Save users, watch history and settings", "backup", "", 1],
  ["Restore a backup", "Bring back an earlier copy", "backup", "", 1],
  ["Automatic updates", "Install new versions by itself", "updates", "", 1],
  ["Automations", "Scans, backups and clean-ups, and when they run", "tasks", "", 1],
  ["History", "Sign-ins, playback and problems", "activity", "", 1],
  ["Failed sign-ins", "Wrong passwords, and where they came from", "activity/alert", "", 1],
  ["Server log", "What the server is doing, for troubleshooting", "logs", "", 1],
  ["Access keys (API)", "Let scripts and other programs talk to Aurora", "apikeys", "", 1],
  ["Fix titles and artwork", "Correct a wrong match, poster or description", "metadata", "", 1],
  ["Database size", "Tidy up the database", "database", "", 1],
  ["Restart the server", "From the Overview", "overview", "#dashrestart", 1]
];
const HELP_INDEX = [
  ["Why are posters missing?", "Check the artwork key, then choose “Refresh posters” on the Libraries page", "general", 1],
  ["Why does a film play without sound?", "Aurora needs ffmpeg to convert Dolby and DTS sound", "transcoding", 1],
  ["How do I watch on my TV?", "The Android TV app, Chromecast, or DLNA for other smart TVs", "remote", 1],
  ["Why are subtitles missing?", "Name the subtitle file like the film: Film (2020).en.srt", "libraries", 1],
  ["How do I watch away from home?", "Turn on “Let me reach Aurora from the internet”", "remote", 1]
];
let setFocusNext = "";
function setNav(groups, tab) {
  const cur2 = groups.flatMap((g) => g[1]).find((t) => t[0] === tab);
  return `<button class="setnavbtn" type="button" aria-expanded="false">${ic("menu", 20)}<span>${esc(cur2 ? cur2[1] : "Settings")}</span>${ic("down", 18)}</button>
    <div class="setnav" role="navigation" aria-label="Settings">
      <div class="setfind">${ic("search", 18)}<input id="setfind" type="search" placeholder="Find a setting" autocomplete="off" spellcheck="false" aria-label="Find a setting"><kbd>/</kbd><div class="setres" id="setres" hidden></div></div>
      ${groups.map(([cap, list]) => `<h4>${esc(cap)}</h4>` + list.map(([k, n, i]) => `<a href="#/admin/${k}" class="${k === tab ? "on" : ""}" ${k === tab ? 'aria-current="page"' : ""}>${ic(i, 18)}<span>${esc(n)}</span><i class="nb" data-nb="${k}"></i></a>`).join("")).join("")}
    </div>`;
}
let navCache = { at: 0, v: null }, updCache = { at: 0, r: null };
function updateInfo(fresh) {
  return __async(this, null, function* () {
    if (fresh || !updCache.r || Date.now() - updCache.at > 10 * 6e4) updCache = { at: Date.now(), r: yield api("/update/check").catch(() => null) };
    return updCache.r;
  });
}
function navBadges() {
  return __async(this, null, function* () {
    if (!me.admin || !$(".setnav")) return;
    if (!navCache.v || Date.now() - navCache.at > 6e4) {
      const [u, tasks, srcs] = yield Promise.all([updateInfo(), api("/tasks").catch(() => []), api("/live/sources").catch(() => [])]);
      navCache = { at: Date.now(), v: { updates: u && u.available ? 1 : 0, tasks: tasks.filter((t) => t.lastAt && !t.ok && !t.running).length, livetv: (srcs || []).filter((x) => x.lastError).length } };
    }
    const v = navCache.v, set = (k, text, cls, title) => {
      const el = $(`.setnav [data-nb="${k}"]`);
      if (el) {
        el.textContent = text;
        el.className = "nb " + cls;
        el.title = title || "";
      }
    };
    if (v.updates) set("updates", "1", "warn", "A new version is ready");
    if (v.tasks) set("tasks", String(v.tasks), "bad", v.tasks === 1 ? "A job did not work" : v.tasks + " jobs did not work");
    if (v.livetv) set("livetv", "", "dot", "A source could not refresh");
  });
}
const fitSetNav = () => {
  const nav = $(".setnav");
  if (nav) nav.classList.toggle("tall", nav.scrollHeight > innerHeight - 100);
};
addEventListener("resize", fitSetNav);
function fitNav() {
  const nav = $("#nav"), more = $("#navmore");
  if (!nav || !more) return;
  const tabs = $$("#nav a:not(#navmore)");
  tabs.forEach((a) => {
    a.hidden = false;
  });
  more.hidden = true;
  const r = nav.getBoundingClientRect();
  if (!r.width || r.height >= r.width || r.top > innerHeight / 2 || nav.scrollWidth <= nav.clientWidth + 1) {
    more.classList.remove("on");
    return;
  }
  more.hidden = false;
  const shown = tabs.filter((a) => getComputedStyle(a).display !== "none");
  for (let i = shown.length - 1; i > 1 && nav.scrollWidth > nav.clientWidth + 1; i--) shown[i].hidden = true;
  more.classList.toggle("on", shown.some((a) => a.hidden && a.classList.contains("on")));
}
addEventListener("resize", () => {
  clearTimeout(fitNav.t);
  fitNav.t = setTimeout(fitNav, 150);
});
function wireSetNav() {
  const nav = $(".setnav");
  if (!nav) return;
  fitSetNav();
  const btn = $(".setnavbtn");
  btn.onclick = () => {
    var _a2;
    const open = nav.classList.toggle("open");
    btn.setAttribute("aria-expanded", open);
    if (open) (_a2 = $("a.on", nav)) == null ? void 0 : _a2.focus({ preventScroll: true });
  };
  const q = $("#setfind"), box = $("#setres");
  let sel = 0, hits = [];
  const mark2 = (t, w) => {
    const i = t.toLowerCase().indexOf(w);
    return i < 0 ? esc(t) : esc(t.slice(0, i)) + "<mark>" + esc(t.slice(i, i + w.length)) + "</mark>" + esc(t.slice(i + w.length));
  };
  const pages = Object.fromEntries(adminGroups().flatMap(([cap, list]) => list.map(([k, n, i]) => [k, { n, i, cap }])));
  const where = (tab) => {
    const p = pages[tab.split("/")[0]];
    return p ? (p.cap === "My preferences" ? "My preferences › " : "") + p.n : "";
  };
  const go = (h) => {
    if (!h) return;
    setFocusNext = h.field || "";
    q.value = "";
    box.hidden = true;
    nav.classList.remove("open");
    location.hash = "/admin/" + h.tab;
  };
  const draw = () => {
    const t = q.value.trim().toLowerCase(), words = t.split(/\s+/).filter(Boolean);
    if (!words.length) {
      box.hidden = true;
      return;
    }
    const ok = (title, hint, tab) => words.every((w) => (title + " " + hint + " " + where(tab)).toLowerCase().includes(w));
    const pageHits = Object.entries(pages).filter(([k, p]) => ok(p.n, "", k)).map(([k, p]) => ({ title: p.n, hint: "Settings page", tab: k, icon: p.i, kind: "Pages" }));
    const setHits = SETTING_INDEX.filter(([t2, h, tab, , adm]) => (me.admin || !adm) && pages[tab.split("/")[0]] && ok(t2, h, tab)).map(([title, hint, tab, field]) => ({ title, hint, tab, field, icon: pages[tab.split("/")[0]].i, kind: "Settings" }));
    const helpHits = HELP_INDEX.filter(([t2, h, tab, adm]) => (me.admin || !adm) && ok(t2, h, tab)).map(([title, hint, tab]) => ({ title, hint, tab, icon: "info", kind: "Help" }));
    hits = [...setHits.slice(0, 7), ...pageHits.filter((p) => !setHits.some((s) => s.tab === p.tab)).slice(0, 3), ...helpHits.slice(0, 3)];
    sel = Math.min(sel, Math.max(0, hits.length - 1));
    let last = "";
    box.innerHTML = hits.length ? hits.map((h, i) => {
      const head = h.kind !== last ? `<div class="sh">${h.kind}</div>` : "";
      last = h.kind;
      return head + `<a class="sr${i === sel ? " sel" : ""}" data-i="${i}" href="#/admin/${esc(h.tab)}" tabindex="-1"><span class="si">${ic(h.icon, 17)}</span><span class="st"><b>${mark2(h.title, words[0])}</b><small>${esc(h.hint)}</small></span><em>${esc(h.kind === "Help" ? "Answer" : where(h.tab))}</em></a>`;
    }).join("") : `<div class="snone">No setting matches “${esc(q.value.trim())}”.</div>`;
    box.hidden = false;
    $$(".sr", box).forEach((a) => a.onmousedown = (e) => {
      e.preventDefault();
      go(hits[+a.dataset.i]);
    });
  };
  q.oninput = () => {
    sel = 0;
    draw();
  };
  q.onfocus = () => {
    $(".setfind").classList.add("on");
    if (q.value.trim()) draw();
  };
  q.onblur = () => {
    var _a2;
    (_a2 = $(".setfind")) == null ? void 0 : _a2.classList.remove("on");
    setTimeout(() => {
      if (document.activeElement !== q) box.hidden = true;
    }, 150);
  };
  q.onkeydown = (e) => {
    if (box.hidden || !hits.length) {
      if (e.key === "Escape") {
        q.value = "";
        q.blur();
      }
      return;
    }
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      e.stopPropagation();
      sel = (sel + (e.key === "ArrowDown" ? 1 : hits.length - 1)) % hits.length;
      draw();
    } else if (e.key === "Enter") {
      e.preventDefault();
      go(hits[sel]);
    } else if (e.key === "Escape") {
      e.stopPropagation();
      box.hidden = true;
    }
  };
  if (setFocusNext) {
    const el = $(setFocusNext);
    setFocusNext = "";
    if (el) {
      el.scrollIntoView({ block: "center" });
      el.classList.add("pulse");
      setTimeout(() => el.classList.remove("pulse"), 2200);
      if (el.matches("input,select,textarea")) el.focus({ preventScroll: true });
    }
  }
  navBadges().catch(() => {
  });
}
const fieldVal = (f) => f.type === "checkbox" || f.type === "radio" ? String(f.checked) : f.value;
const SaveBar = {
  dirty: false,
  scopes: [],
  attach() {
    this.scopes = [];
    this.dirty = false;
    this.hide();
    const btns = [...$$(".admbody .savebar > button"), ...$$("#dvsave")];
    for (const b of btns) {
      const scope = b.id === "dvsave" ? b.closest(".panel") : b.closest(".admbody");
      if (!scope) continue;
      b.classList.add("barhid");
      const fields = () => $$("input, select, textarea", scope).filter((f) => !f.dataset.nobar && f.type !== "file" && f.type !== "search" && !f.closest(".setnav"));
      const s = { b, fields, snap: /* @__PURE__ */ new Map() };
      s.snap = new Map(fields().map((f) => [f, fieldVal(f)]));
      this.scopes.push(s);
      ["input", "change"].forEach((ev) => scope.addEventListener(ev, () => this.check()));
    }
  },
  changed(s) {
    return s.fields().filter((f) => s.snap.has(f) && fieldVal(f) !== s.snap.get(f));
  },
  check() {
    const names = /* @__PURE__ */ new Set();
    for (const s of this.scopes) for (const f of this.changed(s)) names.add(f.type === "radio" ? "r:" + f.name : f);
    this.dirty = names.size > 0;
    this.dirty ? this.show(`You changed ${names.size} ${names.size === 1 ? "setting" : "settings"}`) : this.hide();
  },
  show(msg, err) {
    let bar = $(".unsaved");
    if (!bar) {
      bar = document.createElement("div");
      bar.className = "unsaved";
      bar.setAttribute("role", "status");
      bar.innerHTML = '<i class="dot"></i><span class="um"></span><button class="ghost sm" data-u="undo">Undo</button><button class="sm" data-u="save">Save changes</button>';
      $("#app").appendChild(bar);
      $("[data-u=undo]", bar).onclick = () => this.undo();
      $("[data-u=save]", bar).onclick = () => this.save();
    }
    bar.classList.toggle("err", !!err);
    $(".um", bar).textContent = msg;
  },
  hide() {
    var _a2;
    (_a2 = $(".unsaved")) == null ? void 0 : _a2.remove();
  },
  save() {
    const b = $(".unsaved [data-u=save]");
    if (b) b.disabled = true;
    for (const s of this.scopes) if (this.changed(s).length) s.b.click();
  },
  saved() {
    for (const s of this.scopes) s.snap = new Map(s.fields().map((f) => [f, fieldVal(f)]));
    this.check();
    if (!this.dirty) toast("Saved");
  },
  failed(msg) {
    this.show("Not saved: " + msg, true);
    const b = $(".unsaved [data-u=save]");
    if (b) b.disabled = false;
  },
  undo() {
    this.dirty = false;
    this.hide();
    route();
  }
};
addEventListener("beforeunload", (e) => {
  if (SaveBar.dirty) {
    e.preventDefault();
    e.returnValue = "";
  }
});
const EV_ICON = { signin: "person", signin_failed: "lock", play: "play", stop: "pause", finish: "check", library: "folder", update: "update", server: "gear", issue: "info", request: "bookmark", setup: "gear", key: "key", user: "users" };
const dayOf = (t) => {
  const d = new Date(t * 1e3), n = /* @__PURE__ */ new Date(), k = (x) => new Date(n.getFullYear(), n.getMonth(), n.getDate() - x).toDateString();
  return d.toDateString() === k(0) ? "Today" : d.toDateString() === k(1) ? "Yesterday" : d.toLocaleDateString([], { weekday: "long", month: "long", day: "numeric" });
};
const hm = (t) => new Date(t * 1e3).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
function groupEvents(list) {
  const out = [], seen = /* @__PURE__ */ new Map();
  for (const e of list) {
    const key = e.kind === "signin" ? "signin|" + e.user : e.kind + "|" + e.user + "|" + e.text, k = dayOf(e.at) + "#" + key, g = seen.get(k);
    if (g) g.items.push(e);
    else {
      const n = { key, items: [e] };
      seen.set(k, n);
      out.push(n);
    }
  }
  return out;
}
function groupTitle(g) {
  const e = g.items[0], n = g.items.length;
  if (n === 1) return e.text;
  if (e.kind === "signin") return `${e.user || "Someone"} signed in ${n} times`;
  if (e.kind === "signin_failed") return `${n} failed sign-ins for ${e.text.replace(/^Failed sign-in attempt for /, "")}`;
  const rep = e.text.match(/^(.+) reported a problem with (.+)$/);
  if (rep) return `${rep[1]} reported ${n} problems with ${rep[2]}`;
  return `${e.text} · ${n} times`;
}
function eventRows(groups, opts = {}) {
  return groups.map((g, gi) => {
    const e = g.items[0], n = g.items.length, first = g.items[n - 1];
    const when = n > 1 && dayOf(first.at) === dayOf(e.at) && hm(first.at) !== hm(e.at) ? `${hm(first.at)} – ${hm(e.at)}` : opts.dated ? new Date(e.at * 1e3).toLocaleString([], { month: "short", day: "numeric", hour: "numeric", minute: "2-digit" }) : hm(e.at);
    const more = n > 1 && opts.expand ? ` <button class="linkb" data-more="${gi}">Show all ${n}</button>` : "";
    const sub = n > 1 && opts.expand ? `<div class="evmore" id="evm${gi}" hidden>${g.items.map((x) => `<div><span>${hm(x.at)}</span>${esc(x.text)}${x.detail ? " · " + esc(x.detail) : ""}</div>`).join("")}</div>` : "";
    return `<div class="fx ${e.level === "alert" ? "bad" : "info"}"><span class="fi">${ic(EV_ICON[e.kind] || "info", 18)}</span><div class="fg"><b>${esc(groupTitle(g))}</b><span>${esc(e.detail || "")}${more}</span>${sub}</div><span class="fw">${when}</span></div>`;
  }).join("");
}
function wireEventRows() {
  $$("[data-more]").forEach((b) => b.onclick = () => {
    const m = $("#evm" + b.dataset.more);
    m.hidden = !m.hidden;
    b.textContent = m.hidden ? b.textContent.replace("Hide", "Show all") : b.textContent.replace("Show all", "Hide");
  });
}
const encTested = {};
function pageAdmin(tab, nid) {
  return __async(this, null, function* () {
    const html = yield adminPage(tab, nid);
    const inner = afterRender;
    afterRender = () => {
      inner();
      wireSetNav();
      SaveBar.attach();
    };
    return html;
  });
}
function adminPage(tab, nid) {
  return __async(this, null, function* () {
    if (tab === "casting") tab = "remote";
    if (tab === "settings") tab = "general";
    const groups = adminGroups();
    const tabs = groups.flatMap((g) => g[1]);
    if (!tab || !tabs.some((t) => t[0] === tab)) {
      location.replace("#/admin/" + (me.admin ? "overview" : "home"));
      return null;
    }
    const cur2 = tabs.find((t) => t[0] === tab);
    document.title = cur2[1] + " · Settings · Aurora";
    const grp = groups.find((g) => g[1].includes(cur2));
    const head = `<div class="setwrap">${setNav(groups, tab)}<div class="admbody"><div class="admhead"><span class="hubic" style="--h:${GROUP_HUE[grp[0]] || 170}">${ic(cur2[2], 26)}</span><div><h1>${cur2[1]}</h1><p class="mut">${cur2[3] || ADMIN_BLURB[cur2[0]] || ""}</p></div></div>`, foot = "</div></div>";
    const ago = (t) => {
      if (!t) return "never";
      const d = Date.now() / 1e3 - t;
      return d < 90 ? "just now" : d < 5400 ? Math.round(d / 60) + " minutes ago" : d < 86400 * 2 ? Math.round(d / 3600) + " hours ago" : Math.round(d / 86400) + " days ago";
    };
    const bytes = (b) => b >= 2 ** 30 ? (b / 2 ** 30).toFixed(1) + " GB" : b >= 2 ** 20 ? (b / 2 ** 20).toFixed(1) + " MB" : Math.max(b ? 1 : 0, Math.round(b / 1024)) + " KB";
    const ini = (n) => n.trim().split(/\s+/).map((w) => w[0]).join("").slice(0, 2).toUpperCase();
    const val = (id) => $(id).value, flash = (el, msg, cls = "ok") => {
      el.className = cls;
      el.textContent = msg;
    };
    const sw = (id, on, label) => `<label class="swrow"><input type="checkbox" class="sw" id="${id}" ${on ? "checked" : ""}><span>${label}</span></label>`;
    const kindName = { movie: "Movies", show: "TV shows", music: "Music" }, kindIcon = { movie: "film", show: "tv", music: "music" };
    if (tab === "requestserver") return requestServerPage(head, foot, { sw, val, flash });
    if (tab === "pass") {
      const ps = yield api("/pass");
      const day = (ms) => new Date(ms).toLocaleDateString(void 0, { year: "numeric", month: "long", day: "numeric" });
      const planName = { monthly: "Monthly", yearly: "Yearly", lifetime: "Lifetime" }[ps.plan] || "";
      const after = () => __async(this, null, function* () {
        status = yield (yield fetch("/api/status")).json();
        yield boot();
      });
      afterRender = () => {
        const msg = $("#pkm"), go = (body, busy) => __async(this, null, function* () {
          flash(msg, busy, "mut");
          $("#pkmove").hidden = true;
          try {
            yield api("/pass", "POST", body);
            toast("Aurora Pass is active");
            yield after();
          } catch (e) {
            flash(msg, e.message, "err");
            if (/already in use/.test(e.message)) $("#pkmove").hidden = false;
            else if (body.key === void 0) after();
          }
        });
        if ($("#pkgo")) {
          $("#pkgo").onclick = () => go({ key: val("#pk") }, "Checking your key…");
          $("#pk").onkeydown = (e) => {
            if (e.key === "Enter") $("#pkgo").click();
          };
        }
        $("#pkmove").onclick = () => {
          if (confirm("Move this key to this server? The other server loses its Aurora Pass.")) go({ key: $("#pk") ? val("#pk") : "", move: true }, "Moving your key…");
        };
        if ($("#pkagain")) $("#pkagain").onclick = () => go({}, "Checking…");
        if ($("#pkdel")) $("#pkdel").onclick = () => __async(this, null, function* () {
          if (!confirm("Remove the key from this server? You can then use it on another one.")) return;
          yield api("/pass", "DELETE");
          toast("Key removed");
          yield after();
        });
      };
      const top = ps.active ? `<div class="note ok"><b>Aurora Pass is active.</b> Live TV and recording, watching away from home and graphics card conversion are switched on.</div>` : ps.problem ? `<div class="note bad"><b>Aurora Pass is not working.</b> ${esc(ps.problem)}</div>` : ps.required ? `<div class="note warn"><b>No Aurora Pass on this server.</b> Live TV and recording, watching away from home and graphics card conversion are switched off. Everything else works as before.</div>` : `<div class="note ok"><b>Nothing is locked yet.</b> Aurora Pass is not on sale yet, so every feature works without a key for now.</div>`;
      const details = ps.hasKey ? `<div class="panel"><h2>Your pass</h2>
      <div class="frow"><label>Status</label>${ps.active ? pill("ok", "Active") : pill("bad", "Not working")}</div>
      <div class="frow"><label>Key</label><code>${esc(ps.key)}</code></div>
      ${planName ? `<div class="frow"><label>Plan</label><b>${planName}</b><span class="mut">${ps.plan === "lifetime" ? "Yours for good." : (ps.renews ? "Renews on " : "Runs until ") + day(ps.expires) + "."}</span></div>` : ""}
      <div class="frow"><label>Last checked</label><span>${ago(ps.checked)}</span>${ps.active ? `<span class="mut">Keeps working without internet until ${day(ps.goodUntil * 1e3)}.</span>` : ""}</div>
      <div class="frow"><button class="ghost" id="pkagain">Check again</button><button class="ghost" id="pkmove" hidden>Move the key to this server</button><button class="danger" id="pkdel">Remove the key from this server</button><span id="pkm"></span></div>
      <p class="mut">One key runs one Aurora server. To use it on another ${PC}, remove it here first.</p></div>` : `<div class="panel"><h2>Enter your key</h2><p class="mut">It was shown right after you paid, and looks like AURA-XXXXX-XXXXX-XXXXX-XXXXX.</p>
      <div class="frow"><label>Aurora Pass key</label><input id="pk" type="text" placeholder="AURA-XXXXX-XXXXX-XXXXX-XXXXX" autocomplete="off" spellcheck="false" style="font-family:ui-monospace,Consolas,monospace;text-transform:uppercase"><button id="pkgo">Activate</button></div>
      <div class="frow"><button class="ghost" id="pkmove" hidden>Move the key to this server</button><span id="pkm"></span></div></div>
      <div class="panel"><h2>Don't have one?</h2><p class="mut">Aurora Pass adds live TV with the full guide, recording, watching away from home and faster conversion with your graphics card.</p><p><a href="${SITE}/pricing.html" target="_blank" rel="noopener"><button class="ghost">See plans and prices</button></a></p></div>`;
      return head + top + details + foot;
    }
    if (tab === "overview") {
      const [d, ls, s, ulist, tasks, srcs, bk, devs] = yield Promise.all([
        api("/dashboard"),
        api("/libraries"),
        api("/settings"),
        api("/users").catch(() => []),
        api("/tasks").catch(() => []),
        api("/live/sources").catch(() => []),
        api("/backups").catch(() => ({ backups: [] })),
        api("/devices").catch(() => [])
      ]);
      libs = ls;
      const hidden = store.get("fixhide", {}), hide = (k) => {
        hidden[k] = Date.now();
        for (const [x, t] of Object.entries(hidden)) if (Date.now() - t > 60 * 864e5) delete hidden[x];
        store.set("fixhide", hidden);
      };
      const items = [];
      const add = (key, tone, icon, title, text, acts, keep) => {
        if (!hidden[key]) items.push({ key, tone, icon, title, text, acts, keep });
      };
      const dl = (s.ffmpegState || "").startsWith("downloading");
      if (!s.ffmpegFound) add("ffmpeg", dl ? "warn" : "bad", "tune", dl ? "The sound and video converter is downloading" : "The sound and video converter is missing", dl ? "Until it finishes, some films play without sound." : "Some films play without sound until it is installed. Aurora retries the download by itself.", [["See details", "#/admin/transcoding"]], true);
      if (d.remote.enabled && d.remote.state === "error") add("remote:" + d.remote.message, "bad", "net", "Watching away from home is not working", d.remote.message || "", [["Try again", "remote-retry", 1], ["See details", "#/admin/remote"]]);
      for (const x of srcs || []) if (x.lastError) add(`src:${x.id}:${x.lastAt}`, "bad", "livetv", `Live TV could not refresh “${x.name}”`, x.lastError.charAt(0).toUpperCase() + x.lastError.slice(1) + (x.channels ? ". Its channels still play, but the guide may be out of date." : "."), [["Try again", "src:" + x.id, 1], ["Check the source", "#/admin/livetv"]]);
      for (const t of tasks) if (t.lastAt && !t.ok && !t.running && !(t.id === "livetv" && (srcs || []).some((x) => x.lastError))) add(`task:${t.id}:${t.lastAt}`, "bad", "clock", `“${t.name}” did not work`, (t.result || "") + " · " + ago(t.lastAt), [["Try again", "task:" + t.id, 1], ["Details", "#/admin/tasks"]]);
      const groups2 = groupEvents(d.alerts.filter((e) => !(e.kind === "server" && /^The task /.test(e.text))));
      for (const g of groups2) {
        const e = g.items[0], top = Math.max(...g.items.map((x) => x.id)), key = "ev:" + g.key + ":" + top;
        const act = e.kind === "signin_failed" ? [["See them", "#/admin/activity/alert"]] : e.kind === "issue" ? [[reqOn() ? "Look at it" : "See history", reqOn() ? "#/issues" : "#/admin/activity/alert", 1]] : e.kind === "library" ? [["Look again", "scan", 1], ["Libraries", "#/admin/libraries"]] : e.kind === "request" ? [["Open requests", "#/requests", 1]] : /Aurora Pass/.test(e.text) ? [["Check your key", "#/admin/pass", 1]] : /^Recording/.test(e.text) ? [["Recordings", "#/live/recordings", 1]] : [["See history", "#/admin/activity/alert"]];
        add(key, e.kind === "issue" ? "warn" : "bad", EV_ICON[e.kind] || "info", groupTitle(g), (e.detail ? e.detail + " · " : "") + ago(e.at), act);
      }
      const draw = () => items.map((x, i) => x.gone ? "" : `<div class="fx ${x.tone}" data-fx="${i}"><span class="fi">${ic(x.icon, 20)}</span><div class="fg"><b>${esc(x.title)}</b><span>${esc(x.text)}</span></div>
      <div class="fa">${x.acts.map(([l, a, pri]) => a.startsWith("#") ? `<a href="${esc(a)}"><button class="${pri ? "" : "ghost "}sm">${esc(l)}</button></a>` : `<button class="${pri ? "" : "ghost "}sm" data-do="${esc(a)}">${esc(l)}</button>`).join("")}${x.keep ? "" : `<button class="fxx" data-hide="${i}" title="Hide this" aria-label="Hide this">${ic("close", 18)}</button>`}</div></div>`).join("");
      const phones = devs.some((x) => !/PC|Mac|Chromebook|^$/.test(x.device || ""));
      const backupTask = tasks.find((t) => t.id === "backup");
      const steps = [
        [ls.length > 0, "Add your movies and shows", "#/admin/libraries", "Add a library"],
        [ulist.length > 1 || hidden["step:people"], "Add the people who watch", "#/admin/users", "Add people", "people"],
        [!!(s.tmdbKey || s.tmdbBuiltin), "Posters and descriptions", "#/admin/general", "Turn on"],
        [!backupTask || backupTask.schedule && backupTask.schedule.mode !== "off", "Daily backups", "#/admin/tasks", "Turn on"],
        [phones || hidden["step:phones"], "Phones and TVs", "#/admin/remote", "Show me", "phones"],
        [d.remote.enabled && d.remote.state === "ok" || hidden["step:away"], "Watch away from home", "#/admin/remote", "Set up", "away"]
      ];
      const done = steps.filter((x) => x[0]).length, showSetup = done < steps.length && !hidden.setup;
      const kinds = {};
      ls.forEach((l) => kinds[l.kind] = (kinds[l.kind] || 0) + (l.items || 0));
      const what = [["movie", "movie", "movies"], ["show", "episode", "episodes"], ["music", "song", "songs"]].filter(([k]) => kinds[k]).map(([k, a, b]) => `${kinds[k].toLocaleString()} ${kinds[k] === 1 ? a : b}`).join(" · ");
      const newest = (bk.backups || []).reduce((a, b) => !a || b.at > a.at ? b : a, null);
      const names = ulist.map((u) => u.name), people = names.slice(0, 3).join(", ") + (names.length > 3 ? ` and ${names.length - 3} more` : "");
      const watchers = [...new Set(d.nowPlaying.map((n) => n.user))];
      const glance = (to, big, label, sub) => `<a class="gl" href="#/admin/${to}"><span class="ga">${ic("chev", 18)}</span><b>${big}</b><span>${label}</span><em>${sub}</em></a>`;
      const how = (h) => `<span class="how ${/^Convert/.test(h) ? "conv" : ""}">→ ${esc(h)}</span>`;
      const live = (x) => (x.nowPlaying.length ? `<div class="sech"><h2>Watching now <span class="count">${x.nowPlaying.length}</span></h2></div><div class="nplist">${x.nowPlaying.map((n) => `<div class="np">
        <div class="nptop"><img src="${esc(n.poster || `/api/media/${n.mediaId}/thumb`)}" alt="" onerror="this.style.visibility='hidden'"><div class="g"><b>${esc(n.title)}</b>${n.sub ? `<span>${esc(n.sub)}</span>` : ""}<span>${clock(n.position)} / ${clock(n.duration)}${n.paused ? " · Paused" : ""}</span></div></div>
        <div class="npbar"><i style="width:${n.duration ? Math.min(100, n.position / n.duration * 100) : 0}%"></i></div>
        <div class="npdev">${ic("tv", 26)}<div><b>${esc(n.app)}</b><span>${esc(n.device)}</span><span>${esc(n.ip)}</span></div></div>
        ${[["Stream", n.stream, n.streamHow], ["Video", n.video, n.videoHow], ["Audio", n.audio, n.audioHow]].filter((r) => r[1] || r[2]).map((r) => `<div class="nprow"><label>${r[0]}</label><div><span>${esc(r[1] || "")}</span>${r[2] ? how(r[2]) : ""}</div></div>`).join("")}
        <div class="npuser">${esc(n.user)}</div></div>`).join("")}</div>` : "") + `<div class="sech"><h2>Lately</h2><a href="#/admin/activity">All history ${ic("chev", 16)}</a></div>` + (x.activity.length ? `<div class="fxlist feed">${eventRows(groupEvents(x.activity).slice(0, 6), { dated: true })}</div>` : '<div class="panel quiet">Nothing has happened yet.</div>');
      const copyAddr = (t) => `<button class="crchip" data-copy="${esc(t)}" title="Copy this address">${esc(t.replace(/^https?:\/\//, ""))}${ic("copy", 14)}</button>`;
      const ra = d.remote, n0 = items.length;
      const heroLine = (n) => n ? `${n} ${n === 1 ? "thing needs" : "things need"} you` : "Everything is running smoothly";
      const recount = () => {
        const n = items.filter((x) => !x.gone).length, tone = n ? items.some((x) => !x.gone && x.tone === "bad") ? "bad" : "warn" : "ok";
        $("#herot").textContent = heroLine(n);
        $("#hero").className = "ovhero " + tone;
        $("#heroic").innerHTML = ic(n ? "warn" : "check", 30);
        $("#herop").textContent = n ? "Everything else is running normally. Each one has a button that sorts it out." : "Nothing needs you right now.";
      };
      const wire = () => {
        $$("[data-hide]").forEach((b) => b.onclick = () => {
          const x = items[+b.dataset.hide];
          hide(x.key);
          x.gone = true;
          b.closest(".fx").remove();
          recount();
        });
        $$("[data-do]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          const a = b.dataset.do;
          b.disabled = true;
          try {
            if (a === "install") {
              if (!confirm("Install the update now? Aurora restarts, and anyone watching is paused for a moment.")) {
                b.disabled = false;
                return;
              }
              toast("Downloading and checking the update…", { ms: 9e3 });
              yield api("/update/apply", "POST");
              updCache.r = null;
              toast("Updated. Restarting…");
              setTimeout(() => location.reload(), 6e3);
              return;
            }
            if (a === "scan") {
              yield Promise.all(ls.map((l) => api(`/libraries/${l.id}/scan`, "POST")));
              toast("Looking for new files…");
            } else if (a === "remote-retry") {
              yield api("/remote", "POST", { enabled: true });
              toast("Trying again…");
            } else if (a.startsWith("src:")) {
              yield api(`/live/sources/${a.slice(4)}/refresh`, "POST");
              toast("Refreshing the source…");
            } else if (a.startsWith("task:")) {
              yield api(`/tasks/${a.slice(5)}/run`, "POST");
              toast("Started. It shows here again if it does not work.");
            }
            navCache.v = null;
            const it = b.closest(".fx");
            if (it && it.dataset.fx) {
              items[+it.dataset.fx].gone = true;
              it.remove();
              recount();
            }
          } catch (e) {
            toast(e.message, { type: "error" });
            b.disabled = false;
          }
        }));
      };
      afterRender = () => {
        const t = setInterval(() => __async(this, null, function* () {
          if (nid !== navId || !$("#dashlive")) return clearInterval(t);
          if (document.hidden) return;
          try {
            $("#dashlive").innerHTML = live(yield api("/dashboard"));
          } catch (e) {
          }
        }), 5e3);
        wire();
        $$("[data-step]").forEach((b) => b.onclick = (e) => {
          e.preventDefault();
          hide("step:" + b.dataset.step);
          route();
        });
        if ($("#setuphide")) $("#setuphide").onclick = () => {
          hide("setup");
          $("#setup").remove();
        };
        $$("[data-copy]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          try {
            yield navigator.clipboard.writeText(b.dataset.copy);
            toast("Address copied");
          } catch (e) {
            toast(b.dataset.copy);
          }
        }));
        const rb = $("#dashrestart");
        if (rb) rb.onclick = () => __async(this, null, function* () {
          if (!confirm("Restart the Aurora server now? Anything playing stops for a few seconds.")) return;
          try {
            yield api("/restart", "POST");
            toast("Restarting…");
            setTimeout(() => location.reload(), 6e3);
          } catch (e) {
            toast(e.message, { type: "error" });
          }
        });
        const sb = $("#dashscan");
        if (sb) sb.onclick = () => __async(this, null, function* () {
          try {
            yield Promise.all(ls.map((l) => api(`/libraries/${l.id}/scan`, "POST")));
            toast(ls.length ? "Looking for new files…" : "Add a library first");
          } catch (e) {
            toast(e.message, { type: "error" });
          }
        });
        updateInfo().then((r) => {
          if (!r || !$("#fixes0") || nid !== navId) return;
          $("#upline").innerHTML = r.available ? `version <b>${esc(r.tag.replace(/^v/, ""))}</b> is ready` : "up to date";
          if (!r.available || hidden["update:" + r.tag]) return;
          items.unshift({ key: "update:" + r.tag, tone: "up", icon: "update", title: `Aurora ${r.tag.replace(/^v/, "")} is ready to install${r.required ? " (required)" : ""}`, text: r.manual || "It takes about a minute. Anyone watching is paused for a moment and carries on.", acts: r.manual ? [["How to update", "#/admin/updates", 1]] : [["Install now", "install", 1], ["What is new", "#/admin/updates"]] });
          $("#fixes0").innerHTML = draw();
          wire();
          recount();
        }).catch(() => {
        });
      };
      const page = head.replace(/<div class="admhead">[\s\S]*$/, "") + `<div class="ovhero ${n0 ? items.some((x) => x.tone === "bad") ? "bad" : "warn" : "ok"}" id="hero">
        <span class="ovic" id="heroic">${ic(n0 ? "warn" : "check", 30)}</span>
        <div class="ovt"><h1 id="herot">${heroLine(n0)}</h1><p id="herop">${n0 ? "Everything else is running normally. Each one has a button that sorts it out." : "Nothing needs you right now."}</p></div>
        <div class="ovmeta"><b>${esc(d.name)}</b><span>Version ${esc(d.version)} · <span id="upline">checking for updates…</span></span>
          <span class="ovbtns"><button class="ghost sm" id="dashscan">${ic("update", 15)}&nbsp; Look for new files</button>${d.canRestart ? `<button class="ghost sm" id="dashrestart">${ic("power", 15)}&nbsp; Restart</button>` : ""}</span></div></div>
      <div id="fixes0" class="fxlist">${draw()}</div>
      ${showSetup ? `<div id="setup"><div class="sech"><h2>Getting set up</h2><span class="mut">${done} of ${steps.length} done</span><button class="linkb" id="setuphide">Hide</button></div>
        <div class="setup"><p class="mut">Finish these and Aurora is ready for everyone in the house.</p><div class="sbar"><i style="width:${Math.round(done / steps.length * 100)}%"></i></div>
        <div class="steps3">${steps.map(([ok, t, href, act, skip2]) => `<div class="stp ${ok ? "done" : ""}"><span class="sc">${ok ? ic("check", 14) : ""}</span><span class="stt">${esc(t)}</span>${ok ? "" : `<a href="${href}">${esc(act)}</a>${skip2 ? `<button class="linkb skip" data-step="${skip2}" title="Mark as done">Skip</button>` : ""}`}</div>`).join("")}</div></div></div>` : ""}
      <div class="sech"><h2>At a glance</h2></div>
      <div class="glance">${glance("devices", d.nowPlaying.length, "watching now", watchers.length ? esc(watchers.join(", ")) : "Nobody right now")}${glance("libraries", ls.length, ls.length === 1 ? "library" : "libraries", what || "Add one to start")}${glance("users", ulist.length || 1, ulist.length === 1 ? "person" : "people", esc(people))}${glance("backup", newest ? esc(dayOf(newest.at)) : "None", "last backup", newest ? `${hm(newest.at)} · ${(bk.backups || []).length} kept` : "Make one now")}</div>
      <div class="crgrid"><div class="crmain"><div id="dashlive">${live(d)}</div></div>
        <aside class="crside"><div class="crcard"><h2>Ways to connect</h2>
          <div class="crway"><label>At home, on Wi-Fi</label>${d.lan.length ? d.lan.map(copyAddr).join("") : '<span class="err">No home-network address found</span>'}</div>
          <div class="crway"><label>Away from home</label>${!ra.enabled ? '<span class="mut">Switched off</span>' : ra.state === "ok" ? copyAddr(ra.url) : ra.state === "error" ? '<span class="err">Not working</span>' : '<span class="mut">Setting up…</span>'}</div>
          <div class="crway"><label>Ports</label><span>Web ${d.httpPort}${d.httpsPort ? " · Secure " + d.httpsPort : ""}</span></div>
          <a href="#/admin/remote"><button class="ghost sm">${ic("devices", 15)}&nbsp; Set up phones and TVs</button></a></div></aside></div>` + foot;
      return page;
    }
    if (tab === "activity") {
      const f = (location.hash.match(/\/activity\/(\w+)/) || [])[1] || "all";
      const FILTERS = [["all", "Everything"], ["alert", "Needs attention"], ["signins", "Sign-ins"], ["watching", "Watching"], ["changes", "Changes"], ["problems", "Problems reported"]];
      const kindsOf = { signins: ["signin", "signin_failed"], watching: ["play", "stop", "finish"], changes: ["library", "update", "server", "setup", "key", "user", "request"], problems: ["issue"] };
      const all = yield api("/activity?limit=500" + (f === "alert" ? "&level=alert" : ""));
      const list = kindsOf[f] ? all.filter((e) => kindsOf[f].includes(e.kind)) : all;
      const alerts = f === "alert" ? all.length : (yield api("/activity?limit=500&level=alert").catch(() => [])).filter((e) => Date.now() / 1e3 - e.at < 14 * 86400).length;
      const days = [];
      for (const g of groupEvents(list)) {
        const d = dayOf(g.items[0].at);
        if (!days.length || days[days.length - 1][0] !== d) days.push([d, []]);
        days[days.length - 1][1].push(g);
      }
      afterRender = () => wireEventRows();
      return head + `<div class="chips">${FILTERS.map(([k, n]) => `<a href="#/admin/activity${k === "all" ? "" : "/" + k}" class="${k === f ? "on" : ""}">${n}${k === "alert" && alerts ? `<em>${alerts}</em>` : ""}</a>`).join("")}</div>
    ${days.length ? days.map(([d, gs]) => `<div class="sech"><h2>${esc(d)}</h2></div><div class="fxlist feed">${eventRows(gs, { expand: true })}</div>`).join("") : `<div class="panel quiet">${f === "all" ? "Nothing has happened yet." : "Nothing like that has happened."}</div>`}` + foot;
    }
    if (tab === "libraries") {
      const ls = yield api("/libraries");
      libs = ls;
      if (ls.some((l) => l.scanning)) setTimeout(function again() {
        if (nid !== navId) return;
        if (editing()) return setTimeout(again, 2500);
        route();
      }, 2500);
      afterRender = () => {
        $("#browse").onclick = () => browse(val("#lp"));
        $("#addlib").onclick = () => __async(this, null, function* () {
          try {
            yield api("/libraries", "POST", { name: val("#ln"), kind: val("#lk"), path: val("#lp") });
            toast("Library added. Scanning…");
            yield boot();
            location.hash = "/admin/libraries";
          } catch (e) {
            flash($("#le"), e.message, "err");
          }
        });
        $$("[data-scan]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          yield api(`/libraries/${b.dataset.scan}/scan`, "POST");
          toast("Scan started");
          setTimeout(route, 800);
        }));
        $$("[data-rematch]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          yield api(`/libraries/${b.dataset.rematch}/scan?rematch=1`, "POST");
          toast("Looking up posters and descriptions again…");
          setTimeout(route, 800);
        }));
        $$("[data-addpath]").forEach((b) => b.onclick = () => {
          modal(`<h2 style="margin-top:0">Add a folder to ${esc(b.dataset.name)}</h2><p class="mut">A library can hold several folders, for example one on each drive. Everything in them shows up together.</p>
          <div class="frow"><input id="ap" type="text" placeholder="E:&#92;More Movies" style="flex:1"><button class="ghost" id="apbrowse">Browse…</button></div><div id="apbox"></div>
          <div class="frow"><button id="apgo">Add folder</button><button class="ghost" data-close>Cancel</button><span id="apm" class="err"></span></div>`);
          $("#apbrowse").onclick = () => browse(val("#ap"), "#ap", "#apbox");
          focusBox($("#ap"));
          $("#apgo").onclick = () => __async(this, null, function* () {
            try {
              yield api(`/libraries/${b.dataset.addpath}/paths`, "POST", { path: val("#ap") });
              closeModal();
              toast("Folder added. Scanning…");
              route();
            } catch (e) {
              $("#apm").textContent = e.message;
            }
          });
        });
        $$("[data-delpath]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          if (!confirm("Take this folder out of the library?  " + b.dataset.path + "  Its titles leave Aurora, along with their watch history. The files stay on the disk.")) return;
          try {
            yield api(`/libraries/${b.dataset.delpath}/paths?path=${enc(b.dataset.path)}`, "DELETE");
            toast("Folder taken out");
            route();
          } catch (e) {
            toast(e.message, { type: "error" });
          }
        }));
        $$("[data-dellib]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          if (confirm("Remove this library from Aurora? Your files stay on the disk.")) {
            yield api("/libraries/" + b.dataset.dellib, "DELETE");
            boot();
          }
        }));
      };
      return head + `<div class="libs">${ls.map((l) => {
        var _a2, _b;
        return `<div class="panel lib"><div class="libic">${ic(kindIcon[l.kind] || "folder", 26)}</div><div class="g"><b>${esc(l.name)}</b> ${l.scanning ? pill("warn", "Scanning…") : pill("ok", "Up to date")}<div class="mut">${kindName[l.kind] || esc(l.kind)} · ${(_a2 = l.items) != null ? _a2 : 0} ${l.kind === "music" ? "songs" : l.kind === "show" ? "episodes" : "films"}</div><div class="lpaths">${(((_b = l.paths) == null ? void 0 : _b.length) ? l.paths : [l.path]).map((f) => `<span class="lpath"><code>${esc(f)}</code>${(l.paths || []).length > 1 ? `<button class="ib" data-delpath="${l.id}" data-path="${esc(f)}" title="Take this folder out of the library" aria-label="Take folder ${esc(f)} out of the library">${ic("close", 16)}</button>` : ""}</span>`).join("")}</div></div>
      <div class="libact"><button class="ghost sm" data-addpath="${l.id}" data-name="${esc(l.name)}" title="Add another folder to this library, for example on a second drive">Add folder</button><button class="ghost sm" data-scan="${l.id}" title="Look for new, changed and deleted files now">Scan for new files</button>${l.kind === "music" ? "" : `<button class="ghost sm" data-rematch="${l.id}" title="Look up every poster and description again. Matches you fixed by hand are kept.">Refresh posters</button>`}<button class="danger sm" data-dellib="${l.id}">Remove</button></div></div>`;
      }).join("") || '<div class="panel"><p class="mut">No libraries yet. Add your first one below.</p></div>'}</div>
    <div class="panel"><h2>Add a library</h2><p class="mut">Pick a folder on this ${PC}. Aurora scans it now, and again by itself: every hour unless you choose another schedule under <a class="acc" href="#/admin/tasks">Automations</a>. You can add more folders to the library afterwards.</p>
    <div class="frow"><label>What is in it?</label><select id="lk"><option value="movie">Movies</option><option value="show">TV shows</option><option value="music">Music</option></select></div>
    <div class="frow"><label>Folder</label><input id="lp" type="text" placeholder="${egPath("D:\\Media\\Movies", "/srv/media/Movies")}"><button class="ghost" id="browse">Browse…</button></div><div id="fsbox"></div>
    <div class="frow"><label>Name</label><input id="ln" type="text" placeholder="Movies"><span class="mut">Shown in the menu</span></div>
    <div class="frow"><label></label><button id="addlib">Add library</button><span id="le"></span></div></div>` + foot;
    }
    if (tab === "users") {
      const users = yield api("/users");
      afterRender = () => {
        $("#adduser").onclick = () => __async(this, null, function* () {
          try {
            yield api("/users", "POST", { name: val("#nu"), password: val("#np"), admin: $("#na").checked });
            toast("User added");
            route();
          } catch (e) {
            flash($("#ue"), e.message, "err");
          }
        });
        $$("[data-resetpw]").forEach((b) => b.onclick = () => {
          modal(`<h2 style="margin-top:0">New password for ${esc(b.dataset.name)}</h2><p class="mut">Their devices are signed out and must sign in with the new password.</p><div class="frow"><input id="rp" type="password" placeholder="At least 6 characters" autocomplete="new-password" style="flex:1"></div><div class="frow"><button id="rpgo">Set password</button><button class="ghost" data-close>Cancel</button><span id="rpm" class="err"></span></div>`);
          focusBox($("#rp"));
          $("#rpgo").onclick = () => __async(this, null, function* () {
            try {
              yield api(`/users/${b.dataset.resetpw}/password`, "POST", { password: val("#rp") });
              closeModal();
              toast("Password changed");
            } catch (e) {
              $("#rpm").textContent = e.message;
            }
          });
        });
        $$("[data-deluser]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          if (confirm("Delete this user and their watch history?")) {
            yield api("/users/" + b.dataset.deluser, "DELETE");
            route();
          }
        }));
      };
      return head + `<div class="panel flush"><div class="health">${users.map((u) => `<div class="hrow"><span class="av">${esc(ini(u.name))}</span><div class="g"><b>${esc(u.name)}</b><span>${u.admin ? "Administrator: can change settings and manage users" : "Viewer: can watch and listen"}</span></div>${u.id === me.id ? pill("off", "You") + '<a href="#/admin/profile"><button class="ghost sm">Change password</button></a>' : `<div class="libact"><button class="ghost sm" data-resetpw="${u.id}" data-name="${esc(u.name)}">Reset password</button><button class="danger sm" data-deluser="${u.id}">Delete</button></div>`}</div>`).join("")}</div></div>
    <div class="panel"><h2>Add a user</h2>
    <div class="frow"><label>Username</label><input id="nu" type="text" placeholder="For example: Sam" autocomplete="off"></div>
    <div class="frow"><label>Password</label><input id="np" type="password" placeholder="At least 6 characters" autocomplete="new-password"></div>
    <div class="frow"><label></label>${sw("na", false, "Administrator (can change settings and manage users)")}</div>
    <div class="frow"><label></label><button id="adduser">Add user</button><span id="ue"></span></div></div>` + foot;
    }
    if (tab === "home") {
      const rows = [
        ["featured", "Featured banner", "The large rotating picture at the top."],
        ["continue", "Continue Watching", "Things you started and did not finish."],
        ["nextup", "Next Up", "The next episode of shows you are watching."],
        ["freetv", "More free TV", "Free apps such as Tubi and Pluto TV. In the Android and Fire TV app."],
        ["movies", "Recently Added Movies", ""],
        ["shows", "TV Shows", ""],
        ["episodes", "Recently Added Episodes", ""],
        ["browse", "Browse", "Shortcuts to each library and My List."]
      ];
      const hid = new Set(prefs.hideRows || []);
      afterRender = () => $$("[data-row]").forEach((c) => c.onchange = () => {
        c.checked ? hid.delete(c.dataset.row) : hid.add(c.dataset.row);
        savePrefs({ hideRows: [...hid] });
      });
      return head + `<div class="panel flush">${rows.map(([k, n, d]) => `<label class="hrow pick"><div class="g"><b>${n}</b>${d ? `<span>${d}</span>` : ""}</div><input type="checkbox" class="sw" data-row="${k}" ${hid.has(k) ? "" : "checked"} aria-label="${n}"></label>`).join("")}</div>
    <p class="mut">A row only appears when it has something in it.</p>` + foot;
    }
    if (tab === "playback") {
      const langs = (sel) => LANGS.map((l) => `<option value="${l[0]}" ${sel === l[0] ? "selected" : ""}>${l[1]}</option>`).join("");
      const mode = prefs.subMode || "remember";
      afterRender = () => {
        $("#pa").onchange = () => {
          store.set("alang", "");
          savePrefs({ audioLang: val("#pa") });
        };
        $("#pm").onchange = () => savePrefs({ subMode: val("#pm") });
        $("#pl").onchange = () => savePrefs({ subLang: val("#pl") });
        $("#pn").onchange = () => savePrefs({ autoNext: $("#pn").checked });
        const toApp = () => {
          if (window.AuroraApp && AuroraApp.setIntro) AuroraApp.setIntro(val("#pi"), $("#pis").checked);
        };
        $("#pi").onchange = () => {
          store.set("intro", val("#pi"));
          toApp();
        };
        $("#pis").onchange = () => {
          store.set("introSound", $("#pis").checked);
          toApp();
        };
        $("#piplay").onclick = () => {
          if (!window.auroraIntro || !auroraIntro()) toast("This device shows the Aurora logo instead of the animation.");
        };
      };
      const intro = store.get("intro", document.documentElement.dataset.intro || "always"), io = (v, n) => `<option value="${v}" ${intro === v ? "selected" : ""}>${n}</option>`;
      return head + `<div class="panel"><h2>Sound</h2>
    <div class="frow"><label>Preferred language</label><select id="pa"><option value="">The file's own default</option>${langs(prefs.audioLang || "")}</select></div>
    <p class="mut">When a film has more than one soundtrack, Aurora starts with this language if the film has it.</p></div>
    <div class="panel"><h2>Subtitles</h2>
    <div class="frow"><label>Show subtitles</label><select id="pm"><option value="remember" ${mode === "remember" ? "selected" : ""}>The way I left them last time</option><option value="on" ${mode === "on" ? "selected" : ""}>Always, when the film has them</option><option value="off" ${mode === "off" ? "selected" : ""}>Never, unless I turn them on</option></select></div>
    <div class="frow"><label>Preferred language</label><select id="pl">${langs(prefs.subLang || "eng")}</select></div></div>
    <div class="panel"><h2>TV shows</h2>${sw("pn", prefs.autoNext !== false, "Play the next episode automatically")}
    <p class="mut">When an episode ends, the next one starts after a short countdown.</p></div>
    <div class="panel"><h2>Opening animation</h2>
    <div class="frow"><label>Play it</label><select id="pi">${io("always", "Every time Aurora opens")}${io("update", "The first time after Aurora updates")}${io("off", "Never: show the logo only")}</select></div>
    ${sw("pis", store.get("introSound", true), "With sounds")}
    <p class="mut">A little robot writes Aurora's name with a laser while Aurora starts. Any button skips it. These choices are for this device only.</p>
    <p><button class="ghost" id="piplay">${ic("play", 18)}&nbsp;Play it now</button></p></div>` + foot;
    }
    if (tab === "subtitles") {
      const opt = (v, n, c) => `<option value="${v}" ${c === v ? "selected" : ""}>${n}</option>`;
      const show = () => {
        const b = $("#subdemo span");
        if (!b) return;
        const c = cueStyle();
        b.style.cssText = `font-size:${c.size * 0.22}px;color:${c.color};background:${c.bg};text-shadow:${c.shadow};padding:2px 8px;border-radius:4px`;
      };
      afterRender = () => {
        show();
        ["ss", "sc", "sb"].forEach((id) => $("#" + id).onchange = () => __async(this, null, function* () {
          yield savePrefs({ subSize: val("#ss"), subColor: val("#sc"), subBack: val("#sb") });
          show();
        }));
      };
      return head + `<div class="panel"><div id="subdemo"><span>This is how subtitles will look.</span></div>
    <div class="frow"><label>Text size</label><select id="ss">${opt("small", "Small", prefs.subSize)}${opt("normal", "Normal", prefs.subSize || "normal")}${opt("large", "Large", prefs.subSize)}${opt("huge", "Extra large", prefs.subSize)}</select></div>
    <div class="frow"><label>Text colour</label><select id="sc">${opt("white", "White", prefs.subColor || "white")}${opt("yellow", "Yellow", prefs.subColor)}</select></div>
    <div class="frow"><label>Behind the text</label><select id="sb">${opt("box", "A dark box", prefs.subBack || "box")}${opt("shadow", "A soft shadow only", prefs.subBack)}</select></div>
    <p class="mut">These choices apply in web browsers. The Android app uses the phone's or TV's own caption style. Subtitles that are pictures (from discs) cannot be restyled.</p></div>` + foot;
    }
    if (tab === "profile") {
      afterRender = () => {
        $("#pwgo").onclick = () => __async(this, null, function* () {
          if (val("#pw2") !== val("#pw3")) return flash($("#pwm"), "The two new passwords do not match.", "err");
          try {
            yield api("/me/password", "POST", { old: val("#pw1"), new: val("#pw2") });
            flash($("#pwm"), "Password changed.");
            ["pw1", "pw2", "pw3"].forEach((i) => $("#" + i).value = "");
          } catch (e) {
            flash($("#pwm"), e.message, "err");
          }
        });
        $("#out").onclick = () => __async(this, null, function* () {
          yield api("/logout", "POST");
          stopAll();
          me = null;
          boot();
        });
        if ($("#pemgo")) $("#pemgo").onclick = () => __async(this, null, function* () {
          try {
            yield api("/rq/me/email", "PUT", { email: val("#pem") });
            RQ.me.email = val("#pem").trim();
            flash($("#pemm"), "Saved.");
          } catch (e) {
            flash($("#pemm"), e.message, "err");
          }
        });
      };
      return head + `<div class="panel flush"><div class="hrow"><span class="av">${esc(ini(me.name))}</span><div class="g"><b>${esc(me.name)}</b><span>${me.admin ? "Administrator: can change settings and manage users" : "Viewer: can watch and listen"}</span></div><button class="ghost sm" id="out">Sign out</button></div></div>
    ${reqOn() ? `<div class="panel"><h2>Email for news</h2><p class="mut">When this server sends email, you hear here about your requests and the problems you report.</p>
    <div class="frow"><label>Email address</label><input id="pem" type="email" value="${esc(RQ.me && RQ.me.email || "")}" placeholder="you@example.com" autocomplete="email"><button id="pemgo">Save</button><span id="pemm"></span></div></div>` : ""}
    <div class="panel"><h2>Change password</h2>
    <div class="frow"><label>Current password</label><input id="pw1" type="password" autocomplete="current-password"></div>
    <div class="frow"><label>New password</label><input id="pw2" type="password" placeholder="At least 6 characters" autocomplete="new-password"></div>
    <div class="frow"><label>New password again</label><input id="pw3" type="password" autocomplete="new-password"></div>
    <div class="frow"><label></label><button id="pwgo">Change password</button><span id="pwm"></span></div></div>` + foot;
    }
    if (tab === "general") {
      const s = yield api("/settings");
      afterRender = () => {
        $("#save").onclick = () => __async(this, null, function* () {
          try {
            yield api("/settings", "PUT", __spreadProps(__spreadValues({}, s), { serverName: val("#sn").trim(), tmdbKey: val("#tm") }));
            flash($("#sv"), "");
            SaveBar.saved();
          } catch (e) {
            flash($("#sv"), e.message, "err");
            SaveBar.failed(e.message);
          }
        });
      };
      return head + `<div class="panel"><h2>Server name</h2>
    <div class="frow"><label>Name</label><input id="sn" type="text" maxlength="40" value="${esc(s.serverName)}" placeholder="This ${PC}'s name"></div>
    <p class="mut">Shown at the top of the dashboard. Leave it empty to use this ${PC}'s name.</p></div>
    <div class="panel"><h2>Posters and descriptions</h2>
    <p class="mut">Aurora looks up artwork and descriptions for your movies and shows from The Movie Database (TMDb).</p>
    <div class="frow"><label>Status</label>${s.tmdbKey ? pill("ok", "Working, with your own key") : s.tmdbBuiltin ? pill("ok", "Working") : pill("warn", "Off: no key")}</div>
    <div class="frow"><label>Your own TMDb key</label><input id="tm" type="text" value="${esc(s.tmdbKey)}" placeholder="${s.tmdbBuiltin ? "Not needed. Leave empty." : "Paste a TMDb API key to turn posters on"}"></div></div>
    <div class="panel"><h2>Finding new files</h2>
    <p class="mut">Aurora looks through your library folders by itself. Choose how often, or a time of day, under <a class="acc" href="#/admin/tasks">Automations</a> → “Scan all libraries”.</p></div>
    <div class="savebar"><button id="save">Save</button><span id="sv"></span></div>` + foot;
    }
    if (tab === "network") {
      const [s, d] = yield Promise.all([api("/settings"), api("/dashboard")]);
      const ra = d.remote;
      afterRender = () => {
        $("#save").onclick = () => __async(this, null, function* () {
          try {
            yield api("/settings", "PUT", __spreadProps(__spreadValues({}, s), { httpsPort: +val("#hp") || 0, tlsCert: val("#tc"), tlsKey: val("#tk") }));
            flash($("#sv"), "Saved. Restart the server (Restart, on the Overview) to use the new settings.", "mut");
            SaveBar.saved();
          } catch (e) {
            flash($("#sv"), e.message, "err");
            SaveBar.failed(e.message);
          }
        });
      };
      return head + `<div class="panel"><h2>Addresses</h2>
    <div class="frow"><label>At home (Wi-Fi)</label><div class="addr">${d.lan.map((t) => `<code>${esc(t)}</code>`).join("") || '<span class="err">No home-network address found on this ' + PC + ".</span>"}</div></div>
    <div class="frow"><label>Away from home</label>${!ra.enabled ? pill("off", "Off") : ra.state === "ok" ? pill("ok", "Working") + `<code>${esc(ra.url)}</code>` : ra.state === "error" ? pill("bad", "Not working") : pill("warn", "Setting up…")}<a href="#/admin/remote"><button class="ghost sm">${ra.enabled ? "Details" : "Turn on"}</button></a></div>
    <div class="frow"><label>Web port</label><b>${d.httpPort}</b><span class="mut">Chosen when Aurora was installed.</span></div></div>
    <div class="panel"><h2>Secure connection (https)</h2>
    <div class="frow"><label>Secure port</label><input id="hp" type="text" value="${s.httpsPort}" style="max-width:90px;flex:none"><span class="mut">Used by the phone app away from home and by Chromecast. 0 turns it off.</span></div>
    <div class="frow"><label>Certificate file</label><input id="tc" type="text" value="${esc(s.tlsCert)}" placeholder="Optional: your own certificate (.pem)"></div>
    <div class="frow"><label>Certificate key file</label><input id="tk" type="text" value="${esc(s.tlsKey)}" placeholder="Optional: its private key (.pem)"></div>
    <p class="mut">Without your own certificate, Aurora makes one itself. The connection is still encrypted, but browsers show a warning on the first visit.</p></div>
    <div class="savebar"><button id="save">Save</button><span id="sv"></span></div>` + foot;
    }
    if (tab === "transcoding") {
      const [s, encs, d] = yield Promise.all([api("/settings"), api("/encoders").catch(() => []), api("/dashboard")]);
      const busy = d.nowPlaying.filter((n) => /^Convert/.test(n.streamHow || "") || /^Convert/.test(n.videoHow || "") || /^Convert/.test(n.audioHow || "")).length;
      const names = { h264_nvenc: ["NVIDIA graphics card", "NVENC"], h264_qsv: ["Intel graphics", "Quick Sync"], h264_amf: ["AMD graphics card", "AMF"], h264_vaapi: ["Intel or AMD graphics", "VA-API"] };
      const cur3 = s.hwEncoder || "", locked = passLocked(), list = [...encs, ...cur3 && !encs.includes(cur3) ? [cur3] : []];
      afterRender = () => {
        $("#save").onclick = () => __async(this, null, function* () {
          try {
            yield api("/settings", "PUT", __spreadProps(__spreadValues({}, s), { ffmpegPath: val("#ff"), hwEncoder: val("#hw") }));
            flash($("#sv"), "");
            SaveBar.saved();
          } catch (e) {
            flash($("#sv"), e.message, "err");
            SaveBar.failed(e.message);
          }
        });
        $("#clean").onclick = () => __async(this, null, function* () {
          try {
            yield api("/tasks/cleanup/run", "POST");
            toast("Clearing temporary files…");
          } catch (e) {
            toast(e.message, { type: "error" });
          }
        });
        $$(".encs input").forEach((r) => r.onchange = () => {
          $("#hw").value = r.value;
          $$(".enc").forEach((c) => c.classList.toggle("on", c.contains(r)));
        });
        (() => __async(this, null, function* () {
          for (const e of list) {
            const out = $(`[data-et="${e}"]`);
            if (!out || locked) continue;
            let r = encTested[e];
            if (!r) {
              out.textContent = "Testing on this " + PC + "…";
              r = encTested[e] = yield api("/encoders/test", "POST", { encoder: e }).catch((x) => ({ ok: false, error: x.message }));
            }
            if (nid !== navId) return;
            out.className = "et " + (r.ok ? "ok" : "bad");
            out.innerHTML = r.ok ? `${ic("check", 15)} Tested: works on this ${PC}` : `Does not work on this ${PC}`;
            if (!r.ok) {
              const c = out.closest(".enc");
              c.classList.add("no");
              c.title = (r.error || "").slice(0, 300);
              if (e !== cur3) $("input", c).disabled = true;
            }
          }
        }))();
      };
      const dl = (s.ffmpegState || "").startsWith("downloading");
      const card = (v, title, text, extra = "") => `<label class="enc ${cur3 === v ? "on" : ""}"><input type="radio" name="enc" value="${esc(v)}" ${cur3 === v ? "checked" : ""} ${locked && v ? "disabled" : ""}><b><i class="rb"></i>${title}</b><span>${text}</span>${extra}</label>`;
      return head + `<div class="panel"><h2>Convert using</h2>
    ${locked ? `<div class="note warn">Converting with the graphics card is part of Aurora Pass, so Aurora is using the processor. <a class="acc" href="#/admin/pass">Enter your key</a></div>` : `<p class="mut">A graphics card converts faster and keeps the ${PC} quieter. Aurora tests each choice on this ${PC}, so you only pick one that works.</p>`}
    <div class="encs">${card("", "The processor", "Works on every " + PC + ". Slower with 4K films.")}${list.map((e) => card(e, esc((names[e] || [e])[0]), esc((names[e] || ["", e])[1] || e) + (names[e] ? "" : ""), `<em class="et" data-et="${esc(e)}"></em>`)).join("")}</div>
    ${list.length ? "" : `<p class="mut">This ${PC}'s converter has no graphics card choices.</p>`}
    <select id="hw" hidden data-nobar>${["", ...list].map((e) => `<option value="${esc(e)}" ${cur3 === e ? "selected" : ""}>${esc(e)}</option>`).join("")}</select></div>
    <div class="panel"><h2>Converter</h2>
    <div class="row2"><div class="g"><b>ffmpeg</b><span>${s.ffmpegFound ? "Installed and working" : dl ? "Downloading. Until it finishes, some films play without sound." : "Missing, so some films play without sound. Aurora retries the download by itself" + (s.ffmpegState ? " (last attempt: " + esc(s.ffmpegState) + ")" : "") + "."}</span></div>${s.ffmpegFound ? pill("ok", "Ready") : dl ? pill("warn", "Downloading…") : pill("bad", "Missing")}</div>
    <div class="row2"><div class="g"><b>Converting right now</b><span>${busy ? `${busy} ${busy === 1 ? "stream" : "streams"}. See who is watching on the <a class="acc" href="#/admin/overview">Overview</a>.` : "Nobody is watching a converted file."}</span></div><b class="big">${busy}</b></div>
    <div class="frow"><label>ffmpeg location</label><input id="ff" type="text" value="${esc(s.ffmpegPath)}" placeholder="Found automatically"></div></div>
    <div class="savebar"><button id="save">Save</button><span id="sv"></span></div>
    <div class="panel"><h2>Temporary files</h2><div class="row2"><div class="g"><b>Converted video</b><span>Kept for a short while so that skipping back is instant. Aurora clears it every day by itself.</span></div><button class="ghost" id="clean">Clear now</button></div></div>` + foot;
    }
    if (tab === "database") {
      const d = yield api("/database");
      afterRender = () => {
        $("#opt").onclick = () => __async(this, null, function* () {
          try {
            yield api("/tasks/optimize/run", "POST");
            toast("Tidying the database…");
            setTimeout(() => {
              if (nid === navId) route();
            }, 2500);
          } catch (e) {
            toast(e.message, { type: "error" });
          }
        });
      };
      return head + `<div class="panel"><h2>Where Aurora keeps its records</h2>
    <p class="mut">The database holds your library list, users, watch history and settings. It does not hold your films; those stay where they are.</p>
    <div class="frow"><label>File</label><code>${esc(d.path)}</code></div>
    <div class="frow"><label>Size</label><b>${bytes(d.size)}</b></div>
    <div class="frow"><label>Type</label><span>${esc(d.engine)}</span></div>
    <div class="frow"><label>Data folder</label><code>${esc(d.dataFolder)}</code></div></div>
    <div class="panel"><h2>What is in it</h2><div class="stats">${Object.entries(d.counts).map(([k, v]) => `<div class="stat"><b>${v.toLocaleString()}</b><span>${esc(k)}</span></div>`).join("")}</div></div>
    <div class="panel"><h2>Care</h2><p class="mut">Aurora tidies the database once a week and backs it up every day. You can do either now.</p>
    <div class="frow"><button class="ghost" id="opt">Tidy up now</button><a href="#/admin/backup"><button class="ghost">Backup &amp; restore</button></a></div></div>` + foot;
    }
    if (tab === "tasks") {
      const draw = (list2) => list2.map((t) => `<div class="hrow"><div class="libic">${ic("clock", 24)}</div><div class="g"><b>${esc(t.name)} ${t.running ? pill("warn", "Running…") : !t.lastAt ? pill("off", "Not run yet") : t.ok ? pill("ok", "OK") : pill("bad", "Failed")}</b><span>${esc(t.desc)}</span>
      <span><em class="sched">${schedText(t.schedule)}</em>${t.nextAt && !t.running ? ` · next run ${t.nextAt * 1e3 <= Date.now() + 3e4 ? "any moment now" : dayName(t.nextAt).replace(/^To/, "to") + " at " + hhmm(t.nextAt)}` : ""}</span>
      <span>${t.lastAt ? `Last run ${ago(t.lastAt)}${t.lastMs >= 1e3 ? `, took ${dur(t.lastMs / 1e3)}` : ""}${t.result ? " · " + esc(t.result) : ""}` : "Has not run yet"}</span></div>
      <div class="libact"><button class="ghost sm" data-sched="${t.id}">Change schedule</button><button class="ghost sm" data-run="${t.id}" ${t.running ? "disabled" : ""}>Run now</button></div></div>`).join("");
      const DAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
      const clock2 = (at) => {
        const [h, m] = at.split(":").map(Number);
        return new Date(2e3, 0, 1, h, m).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
      };
      const every = (n) => n % 1440 === 0 ? n === 1440 ? "day" : n / 1440 + " days" : n % 60 === 0 ? n === 60 ? "hour" : n / 60 + " hours" : n + " minutes";
      const schedText = (c) => c.mode === "interval" ? "Runs every " + every(c.minutes) : c.mode === "daily" ? "Runs every day at " + clock2(c.at) : c.mode === "weekly" ? `Runs on ${c.days.length === 7 ? "every day" : [...c.days].sort((a, b) => (a + 6) % 7 - (b + 6) % 7).map((d) => DAYS[d]).join(", ")} at ${clock2(c.at)}` : "Runs only when you press Run now";
      let tasks = [];
      const editSchedule = (id) => {
        const t = tasks.find((x) => x.id === id);
        if (!t) return;
        const c = t.schedule;
        const steps = [.../* @__PURE__ */ new Set([5, 10, 15, 30, 60, 120, 180, 360, 720, 1440, 2880, 10080, c.minutes || 60])].sort((a, b) => a - b);
        modal(`<h2>When should “${esc(t.name)}” run?</h2><p class="mut">${esc(t.desc)}</p>
        <div class="frow"><label>How often</label><select id="tsm"><option value="interval">Every so often</option><option value="daily">Every day at a set time</option><option value="weekly">On chosen days at a set time</option><option value="off">Only when I press “Run now”</option></select></div>
        <div class="frow" data-sm="interval"><label>Every</label><select id="tsi">${steps.map((n) => `<option value="${n}" ${n === (c.minutes || 60) ? "selected" : ""}>${every(n).replace(/^(hour|day)$/, "1 $1")}</option>`).join("")}</select></div>
        <div class="frow" data-sm="weekly"><label>Days</label><div class="daypick">${[1, 2, 3, 4, 5, 6, 0].map((d) => `<label><input type="checkbox" data-day="${d}" ${c.mode === "weekly" ? c.days.includes(d) ? "checked" : "" : "checked"}>${DAYS[d].slice(0, 3)}</label>`).join("")}</div></div>
        <div class="frow" data-sm="daily weekly"><label>Time</label><input id="tst" type="time" value="${esc(c.at || "03:00")}" required><span class="mut">This ${PC}'s clock.</span></div>
        <p class="mut" data-sm="daily weekly">If the ${PC} is off at that time, the task runs as soon as Aurora is back.</p>
        <div class="frow"><button id="tsgo">Save</button><button class="ghost" data-close>Cancel</button><span id="tsmsg" class="err"></span></div>`);
        const show = () => $$("[data-sm]").forEach((r) => r.hidden = !r.dataset.sm.split(" ").includes(val("#tsm")));
        $("#tsm").value = c.mode;
        $("#tsm").onchange = show;
        show();
        $("#tsgo").onclick = () => __async(this, null, function* () {
          const mode = val("#tsm"), body = { mode };
          if (mode === "interval") body.minutes = +val("#tsi");
          if (mode === "daily" || mode === "weekly") body.at = val("#tst");
          if (mode === "weekly") body.days = $$("[data-day]").filter((x) => x.checked).map((x) => +x.dataset.day);
          try {
            yield api(`/tasks/${id}/schedule`, "PUT", body);
            closeModal();
            toast("Schedule saved");
            refresh();
          } catch (e) {
            $("#tsmsg").textContent = e.message[0].toUpperCase() + e.message.slice(1) + ".";
          }
        });
      };
      const wire = () => {
        $$("[data-run]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          b.disabled = true;
          try {
            yield api(`/tasks/${b.dataset.run}/run`, "POST");
          } catch (e) {
            toast(e.message, { type: "error" });
          }
          refresh();
        }));
        $$("[data-sched]").forEach((b) => b.onclick = () => editSchedule(b.dataset.sched));
      };
      const refresh = () => __async(this, null, function* () {
        var _a2;
        const el = $("#tasklist");
        if (!el || nid !== navId) return false;
        try {
          tasks = yield api("/tasks");
          const f = document.activeElement, id = f && el.contains(f) ? [f.dataset.sched ? "sched" : "run", f.dataset.sched || f.dataset.run] : null;
          el.innerHTML = draw(tasks);
          wire();
          if (id) (_a2 = $(`[data-${id[0]}="${id[1]}"]`)) == null ? void 0 : _a2.focus();
        } catch (e) {
        }
        return true;
      });
      const list = tasks = yield api("/tasks");
      afterRender = () => {
        wire();
        const t = setInterval(() => __async(this, null, function* () {
          if (document.hidden) return;
          if (!(yield refresh())) clearInterval(t);
        }), 3e3);
      };
      return head + `<div class="panel flush" id="tasklist">${draw(list)}</div>` + foot;
    }
    if (tab === "logs") {
      const l = yield api("/logs?lines=500");
      afterRender = () => {
        const box = $("#logbox"), paint = () => {
          const q = val("#lq").toLowerCase();
          const rows = l.lines.filter((x) => !q || x.toLowerCase().includes(q));
          box.textContent = rows.join("\n") || (l.lines.length ? "No lines match." : "The log is empty.");
          box.scrollTop = box.scrollHeight;
        };
        paint();
        $("#lq").oninput = paint;
        $("#lref").onclick = () => route();
      };
      return head + `<div class="frow"><input id="lq" type="text" placeholder="Filter, for example: error" style="max-width:320px"><button class="ghost" id="lref">Refresh</button><a href="/api/logs?download=1" download="aurora.log"><button class="ghost">Download the whole log</button></a></div>
    <pre id="logbox" class="logbox" tabindex="0"></pre>
    <p class="mut">Showing the newest ${l.lines.length} lines of <code>${esc(l.path)}</code> (${bytes(l.size)}). If you ask for help, this file explains what the server was doing.</p>` + foot;
    }
    if (tab === "backup") {
      const b = yield api("/backups");
      afterRender = () => {
        $("#bknow").onclick = () => __async(this, null, function* () {
          flash($("#bkm"), "Backing up…", "mut");
          try {
            yield api("/backups", "POST");
            toast("Backup made");
            route();
          } catch (e) {
            flash($("#bkm"), e.message, "err");
          }
        });
        $$("[data-delbk]").forEach((x) => x.onclick = () => __async(this, null, function* () {
          if (confirm("Delete this backup?")) {
            yield api("/backups/" + x.dataset.delbk, "DELETE");
            route();
          }
        }));
        $$("[data-restore]").forEach((x) => x.onclick = () => __async(this, null, function* () {
          if (!confirm("Restore this backup?\n\nUsers, watch history, libraries and settings go back to how they were when it was made. Aurora restarts, and everyone has to sign in again. Your films are not touched.")) return;
          try {
            const r = yield api(`/backups/${x.dataset.restore}/restore`, "POST");
            if (r.restarting) {
              toast("Restoring. Aurora is restarting…", { ms: 9e3 });
              setTimeout(() => location.reload(), 8e3);
            } else flash($("#bkm"), "Ready. Restart Aurora to finish restoring.");
          } catch (e) {
            toast(e.message, { type: "error" });
          }
        }));
        $("#bkfile").onchange = (e) => __async(this, null, function* () {
          const f = e.target.files[0];
          if (!f) return;
          flash($("#bkum"), "Uploading…", "mut");
          const r = yield fetch("/api/backups/upload", { method: "POST", body: f });
          const j = yield r.json().catch(() => ({}));
          if (!r.ok) return flash($("#bkum"), j.error || "Upload failed", "err");
          toast("Backup added to the list");
          route();
        });
      };
      return head + `<div class="panel"><h2>Back up now</h2><p class="mut">A backup is one zip file with your users, watch history, libraries and settings. It does not include your films. Aurora also makes one by itself every day and keeps the newest seven.</p>
    <div class="frow"><button id="bknow">Back up now</button><span id="bkm"></span></div><p class="mut">Backups are kept in <code>${esc(b.folder)}</code></p></div>
    <div class="panel flush">${b.backups.map((x) => `<div class="hrow"><div class="libic">${ic("backup", 24)}</div><div class="g"><b>${new Date(x.at * 1e3).toLocaleString([], { dateStyle: "medium", timeStyle: "short" })} ${x.auto ? pill("off", "Automatic") : ""}</b><span>${esc(x.name)} · ${bytes(x.size)}</span></div>
      <div class="libact"><a href="/api/backups/${esc(x.name)}" download><button class="ghost sm">Download</button></a><button class="ghost sm" data-restore="${esc(x.name)}">Restore</button><button class="danger sm" data-delbk="${esc(x.name)}">Delete</button></div></div>`).join("") || '<div class="quiet" style="padding:22px">No backups yet.</div>'}</div>
    <div class="panel"><h2>Restore from a file</h2><p class="mut">Moving to a new ${PC}? Choose a backup zip you downloaded earlier. It is added to the list above, where you can restore it.</p>
    <div class="frow"><input type="file" id="bkfile" accept=".zip"><span id="bkum"></span></div></div>` + foot;
    }
    if (tab === "devices") {
      const list = yield api("/devices");
      afterRender = () => $$("[data-deldev]").forEach((b) => b.onclick = () => __async(this, null, function* () {
        if (confirm("Sign this device out? It has to sign in again to keep watching.")) {
          yield api("/devices/" + b.dataset.deldev, "DELETE");
          route();
        }
      }));
      return head + `<div class="panel flush">${list.map((d) => `<div class="hrow"><div class="libic">${ic(/TV/i.test(d.app + d.device) ? "tv" : "devices", 24)}</div><div class="g"><b>${esc(d.device || "Unknown device")}</b><span>${esc(d.app || "Unknown app")} · signed in as ${esc(d.user)}</span><span>Last used ${ago(d.lastSeen)}${d.ip ? " · " + esc(d.ip) : ""}</span></div>
      ${d.current ? pill("off", "This device") : `<button class="danger sm" data-deldev="${d.id}">Sign out</button>`}</div>`).join("")}</div>
    <p class="mut">Every browser, phone and TV that is signed in. Signing a device out does not change the password; to keep someone out for good, also change the user's password on the People page.</p>` + foot;
    }
    if (tab === "dlna") {
      const s = yield api("/settings");
      afterRender = () => {
        const save = () => __async(this, null, function* () {
          try {
            yield api("/settings", "PUT", __spreadProps(__spreadValues({}, s), { dlnaEnabled: $("#dlna").checked, dlnaName: val("#dn") || s.dlnaName }));
            toast("Saved");
            route();
          } catch (e) {
            toast(e.message, { type: "error" });
          }
        });
        $("#dlna").onchange = save;
        $("#dn").onchange = save;
      };
      return head + `<div class="panel"><h2>Smart TVs, consoles and VLC ${s.dlnaEnabled ? pill("ok", "On") : pill("off", "Off")}</h2>
    ${sw("dlna", s.dlnaEnabled, "Show Aurora in the source list of TVs and players on my network")}
    <div class="frow"><label>Name shown on the TV</label><input id="dn" type="text" value="${esc(s.dlnaName)}"></div>
    <p class="mut">DLNA is an older way of connecting that many TVs and consoles have built in. It has no sign-in: while it is on, anyone on your home network can browse and play the library. It is never reachable from the internet.</p></div>` + foot;
    }
    if (tab === "apikeys") {
      const keys = yield api("/apikeys");
      afterRender = () => {
        $("#kadd").onclick = () => __async(this, null, function* () {
          try {
            const r = yield api("/apikeys", "POST", { name: val("#kn") });
            modal(`<h2 style="margin-top:0">Your new key</h2><p>Copy it now. For safety, Aurora never shows it again.</p><div class="addr"><code id="knew">${esc(r.key)}</code></div><div class="frow"><button id="kcopy">Copy</button><button class="ghost" data-close>Done</button></div>`);
            $("#kcopy").onclick = () => {
              var _a2;
              return (_a2 = navigator.clipboard) == null ? void 0 : _a2.writeText(r.key).then(() => toast("Copied"), () => toast("Select the key and copy it by hand", { type: "error" }));
            };
            $("#modal").addEventListener("click", function f() {
              if ($("#modal").hidden) {
                $("#modal").removeEventListener("click", f);
                route();
              }
            });
          } catch (e) {
            flash($("#km"), e.message, "err");
          }
        });
        $$("[data-delkey]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          if (confirm("Delete this key? Anything that uses it stops working.")) {
            yield api("/apikeys/" + b.dataset.delkey, "DELETE");
            route();
          }
        }));
      };
      return head + `<div class="panel flush">${keys.map((k) => `<div class="hrow"><div class="libic">${ic("key", 24)}</div><div class="g"><b>${esc(k.name)}</b><span><code>${esc(k.hint)}</code> · made ${ago(k.created)} by ${esc(k.user)}</span><span>${k.lastUsed ? "Last used " + ago(k.lastUsed) : "Never used"}</span></div><button class="danger sm" data-delkey="${k.id}">Delete</button></div>`).join("") || '<div class="quiet" style="padding:22px">No keys yet.</div>'}</div>
    <div class="panel"><h2>Make a key</h2><p class="mut">A key lets a script or another program talk to Aurora without a password. It has full administrator access, so keep it secret.</p>
    <div class="frow"><label>What is it for?</label><input id="kn" type="text" maxlength="60" placeholder="For example: Home Assistant"><button id="kadd">Make key</button><span id="km"></span></div></div>
    <details class="panel adv"><summary><h2>How to use a key</h2></summary><p class="mut">Send it in a header named <code>X-Aurora-Key</code> with any request to this server's API. For example:</p>
    <pre class="logbox" style="height:auto">curl -H "X-Aurora-Key: aur_your_key" ${esc(location.origin)}/api/stats</pre></details>` + foot;
    }
    if (tab === "metadata") {
      const kind = location.hash.endsWith("/show") ? "show" : "movie";
      const draw = (list2) => list2.map((x) => `<div class="hrow">${x.poster ? `<img class="mdp" src="${esc(x.poster)}" alt="" loading="lazy">` : '<span class="mdp"></span>'}<div class="g"><b>${esc(x.title)}${x.year ? ` <span class="mut">(${x.year})</span>` : ""} ${x.manual ? pill("off", "Set by hand") : x.matched ? pill("ok", "Matched") : pill("warn", "No poster")}</b>
      <span>${kind === "show" ? x.episodes + " episodes" : esc(x.path)}</span></div><div class="libact"><button class="ghost sm" data-fix="${x.id}" data-name="${esc(x.title)}">Find match…</button>${kind === "movie" ? `<button class="ghost sm" data-edit="${x.id}">Edit…</button>` : ""}</div></div>`).join("") || '<div class="quiet" style="padding:22px">Nothing to show.</div>';
      let list = yield api("/metadata?kind=" + kind);
      const wire = () => {
        $$("[data-fix]").forEach((b) => b.onclick = () => fixMatch(+b.dataset.fix, kind, b.dataset.name));
        $$("[data-edit]").forEach((b) => b.onclick = () => {
          const x = list.find((i) => i.id === +b.dataset.edit);
          modal(`<h2 style="margin-top:0">Edit details</h2><div class="frow"><label>Title</label><input id="et" type="text" value="${esc(x.title)}"></div><div class="frow"><label>Year</label><input id="ey" type="text" value="${x.year || ""}" style="max-width:100px;flex:none"></div>
          <div class="frow"><label>Description</label><textarea id="eo" rows="5" style="flex:1;min-width:200px">${esc(x.overview)}</textarea></div><div class="frow"><button id="esave">Save</button><button class="ghost" data-close>Cancel</button><span id="em" class="err"></span></div>`);
          $("#esave").onclick = () => __async(this, null, function* () {
            try {
              yield api(`/media/${x.id}/meta`, "PUT", { title: val("#et"), year: +val("#ey") || 0, overview: val("#eo") });
              closeModal();
              toast("Saved");
              load();
            } catch (e) {
              $("#em").textContent = e.message;
            }
          });
        });
      };
      const load = () => __async(this, null, function* () {
        if (!$("#mdlist")) return;
        list = yield api(`/metadata?kind=${kind}&q=${enc(val("#mdq"))}${$("#mdun").checked ? "&unmatched=1" : ""}`);
        $("#mdlist").innerHTML = draw(list);
        $("#mdn").textContent = list.length + (kind === "show" ? " shows" : " films");
        wire();
      });
      let timer;
      afterRender = () => {
        wire();
        $("#mdq").oninput = () => {
          clearTimeout(timer);
          timer = setTimeout(load, 250);
        };
        $("#mdun").onchange = load;
      };
      return head + `<div class="seg"><a href="#/admin/metadata" class="${kind === "movie" ? "on" : ""}">Movies</a><a href="#/admin/metadata/show" class="${kind === "show" ? "on" : ""}">TV shows</a></div>
    <div class="frow"><input id="mdq" type="text" placeholder="Search by title" style="max-width:320px">${sw("mdun", false, "Only those without a poster")}<span class="mut" id="mdn">${list.length} ${kind === "show" ? "shows" : "films"}</span></div>
    <div class="panel flush" id="mdlist">${draw(list)}</div>
    <p class="mut">“Find match” looks the title up again and takes the poster and description you pick. Anything set by hand is kept when Aurora refreshes posters.</p>` + foot;
    }
    if (tab === "remote") {
      const [st, s, ft] = yield Promise.all([api("/remote"), api("/settings"), api("/freetv").catch(() => null)]);
      const lan = status.castTargets || [];
      const sec = `https://${location.hostname}:${status.httpsPort}/`;
      afterRender = () => {
        if ($("#ra")) $("#ra").onchange = () => __async(this, null, function* () {
          yield api("/remote", "POST", { enabled: $("#ra").checked }).catch((e) => alert(e.message));
          route();
        });
        const again = $("#raretry");
        if (again) again.onclick = () => __async(this, null, function* () {
          yield api("/remote", "POST", { enabled: true });
          route();
        });
        if (st.state === "working" && location.hash === "#/admin/remote") setTimeout(() => {
          if (location.hash === "#/admin/remote") route();
        }, 2500);
        const saveFree = () => api("/freetv", "PUT", { on: $("#fto").checked, hide: $$("[data-fta]").filter((c) => !c.checked).map((c) => c.dataset.fta) }).then(() => toast("Saved")).catch((e) => toast(e.message, { type: "error" }));
        if ($("#fto")) {
          $("#fto").onchange = saveFree;
          $$("[data-fta]").forEach((c) => c.onchange = saveFree);
        }
      };
      const box = st.state === "ok" ? `<div class="note ok"><b>It works.</b> ${esc(st.message)}</div><p>Address to use when you are away from home:</p><div class="addr"><a href="${esc(st.url)}"><code>${esc(st.url)}</code></a></div>
      <ul class="tips"><li>Test it with the phone's Wi-Fi <b>turned off</b>. Many routers do not allow this address from inside the home.</li>
      <li>In a browser, the first visit shows a “connection is not private” warning, because Aurora makes its own certificate. Choose <i>Advanced → Proceed</i>. The connection is still encrypted.</li>
      <li>If your internet provider changes your home's address, this address changes too. Check back here if it stops working.</li></ul>` : st.state === "error" ? `<div class="note bad"><b>Not working.</b> ${esc(st.message)}</div><button class="ghost" id="raretry">Try again</button>` : st.state === "working" ? `<div class="note warn">${esc(st.message || "Working…")}</div>` : "";
      return head + `<div class="panel"><h2><span class="step">1</span>At home, on the same Wi-Fi</h2>
    <p class="mut">Type one of these addresses into a browser, or into the Aurora app, then sign in.</p>
    <div class="addr">${lan.map((t) => `<code>${esc(t)}</code>`).join("") || '<span class="err">No home-network address found on this ' + PC + ".</span>"}</div></div>
    <div class="panel"><h2><span class="step">2</span>Android phone and Android TV app</h2>
    <p class="mut">The app plays more formats without conversion and updates itself. Download it on the phone or TV, install it, then enter this server's address and your username and password.</p>
    <p><a href="https://github.com/johnny4091-allstar/Aurora-Media-server/releases/latest/download/Aurora-android.apk"><button class="ghost">Download the Android app</button></a></p>
    <p class="mut">Android asks once for permission to install apps from your browser.</p></div>
    <div class="panel"><h2>More free TV</h2>
    <p class="mut">A row on the home screen of the Android and Fire TV app. Each tile opens a free app made by its own company, and the shows play there. If an app isn't on the TV yet, the tile offers to get it from the TV's app store (Google Play, or the Amazon Appstore on a Fire TV).</p>
    ${ft ? sw("fto", ft.on, "Show the More free TV row") + `<div class="panel flush">${FREE_TV.map((a) => `<label class="hrow pick"><div class="g"><b>${esc(a.name)}</b><span>${esc(a.about)}${a.app ? ", in " + esc(a.app) : ""}</span></div><input type="checkbox" class="sw" data-fta="${a.id}" ${(ft.hide || []).includes(a.id) ? "" : "checked"} aria-label="${esc(a.name)}"></label>`).join("")}</div>` : `<div class="note warn">Update Aurora on this ${PC} to choose these.</div>`}</div>
    <div class="panel"><h2><span class="step">3</span>Away from home</h2>
    ${passLocked() ? `<div class="note warn">Watching away from home is part of Aurora Pass. <a class="acc" href="#/admin/pass">Enter your key</a></div>` : sw("ra", st.enabled, "Let me reach Aurora from the internet")}
    <p class="mut">Aurora asks your router to pass the secure port (${status.httpsPort}) to this ${PC}. Anyone on the internet can then reach the sign-in page, so give every user a strong password. Sign-in locks for 15 minutes after 10 wrong passwords.</p>
    ${box}</div>
    <div class="panel"><h2>Chromecast</h2>
    <p class="mut">In Chrome or Edge, start a video and press the cast button in the player. The video moves to the TV and the page becomes the remote control.</p>
    <div class="frow"><label>This page</label>${isSecureContext ? pill("ok", "Ready to cast") : pill("warn", "Open the secure address to cast")}${isSecureContext ? "" : `<a href="${esc(sec)}"><code>${esc(sec)}</code></a>`}</div>
    <p class="mut">Chrome only allows casting from a secure (https) page. The Chromecast and this ${PC} must be on the same network.</p></div>
    <div class="panel"><h2>Smart TVs, consoles and VLC</h2>
    <div class="frow"><label>DLNA</label>${s.dlnaEnabled ? pill("ok", "On") : pill("off", "Off")}<a href="#/admin/dlna"><button class="ghost sm">Set up</button></a></div>
    <p class="mut">Many TVs and consoles can find Aurora by themselves, without the app.</p></div>` + foot;
    }
    if (tab === "livetv") {
      if (passLocked()) {
        afterRender = () => {
        };
        return head + passWall("Live TV and recording are") + foot;
      }
      const list = yield api("/live/sources"), dv = yield api("/live/dvr");
      const kinds = { m3u: "M3U playlist", xtream: "Xtream Codes account", hdhr: "HDHomeRun tuner" }, kicon = { m3u: "logs", xtream: "key", hdhr: "livetv" };
      if (list.some((x) => x.busy)) setTimeout(() => {
        if (nid === navId && location.hash === "#/admin/livetv" && !editing()) route();
      }, 3e3);
      afterRender = () => {
        const show = () => {
          const k = val("#lkind");
          $$("[data-for]").forEach((r) => r.hidden = !r.dataset.for.split(" ").includes(k));
          $("#lu").placeholder = { m3u: "http://provider.example/playlist.m3u  or  " + egPath("D:\\TV\\channels.m3u", "/srv/tv/channels.m3u"), xtream: "http://provider.example:8080", hdhr: "192.168.1.50  or  hdhomerun.local" }[k];
          $("#lulabel").textContent = { m3u: "Playlist address or file", xtream: "Server address", hdhr: "Tuner address" }[k];
        };
        $("#lkind").onchange = show;
        show();
        $("#ladd").onclick = () => __async(this, null, function* () {
          const b = $("#ladd");
          b.disabled = true;
          flash($("#lmsg2"), "Connecting and reading the channel list…", "mut");
          try {
            const r = yield api("/live/sources", "POST", { kind: val("#lkind"), name: val("#lname2"), url: val("#lu"), username: val("#luser"), password: val("#lpass"), epgUrl: val("#lepg") });
            toast(`${r.channels.toLocaleString()} channels added`);
            yield boot();
          } catch (e) {
            flash($("#lmsg2"), e.message, "err");
            b.disabled = false;
          }
        });
        $("#lfind").onclick = () => __async(this, null, function* () {
          flash($("#lfound"), "Looking for tuners on your network…", "mut");
          try {
            const t = yield api("/live/discover");
            if (!t.length) return flash($("#lfound"), "No tuner answered. Type its address by hand: the HDHomeRun app shows it.", "mut");
            $("#lfound").className = "";
            $("#lfound").innerHTML = t.map((x) => `<button class="ghost sm" data-tuner="${esc(x.url)}" data-tn="${esc(x.name)}">Use ${esc(x.name)} (${esc(x.url.replace(/^https?:\/\//, ""))})</button>`).join(" ");
            $$("[data-tuner]").forEach((b) => b.onclick = () => {
              $("#lu").value = b.dataset.tuner;
              if (!val("#lname2")) $("#lname2").value = b.dataset.tn;
            });
          } catch (e) {
            flash($("#lfound"), e.message, "err");
          }
        });
        $("#dvbrowse").onclick = () => browse(val("#dvf") || dv.folder, "#dvf", "#dvbox");
        $("#dvsave").onclick = () => __async(this, null, function* () {
          try {
            yield api("/live/dvr", "PUT", { folder: val("#dvf"), before: +val("#dvb"), after: +val("#dva"), allUsers: $("#dvall").checked });
            flash($("#dvmsg"), "", "");
            SaveBar.saved();
          } catch (e) {
            flash($("#dvmsg"), e.message, "err");
            SaveBar.failed(e.message);
          }
        });
        $$("[data-lref]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          yield api(`/live/sources/${b.dataset.lref}/refresh`, "POST");
          toast("Refreshing channels and guide…");
          setTimeout(route, 600);
        }));
        $$("[data-ldel]").forEach((b) => b.onclick = () => __async(this, null, function* () {
          if (confirm("Remove this source and all of its channels?")) {
            yield api("/live/sources/" + b.dataset.ldel, "DELETE");
            boot();
          }
        }));
      };
      return head + `<div class="panel flush">${list.map((x) => `<div class="hrow"><div class="libic">${ic(kicon[x.kind] || "livetv", 24)}</div><div class="g"><b>${esc(x.name)} ${x.busy ? pill("warn", "Refreshing…") : x.lastError ? pill("bad", "Problem") : pill("ok", "Working")}</b>
      <span>${kinds[x.kind]} · ${x.channels.toLocaleString()} channels · refreshed ${ago(x.lastAt)}</span>
      <span>${x.hasGuide ? x.guideError ? "TV guide: " + esc(x.guideError) : x.guideAt ? `TV guide: ${x.programs.toLocaleString()} programmes, updated ${ago(x.guideAt)}` : "TV guide: loading…" : "No TV guide for this source"}</span>
      ${x.lastError ? `<span class="err">Last refresh failed: ${esc(x.lastError)}. The channels from before are still listed.</span>` : ""}<code>${esc(x.url)}</code></div>
      <div class="libact"><button class="ghost sm" data-lref="${x.id}" ${x.busy ? "disabled" : ""}>Refresh</button><button class="danger sm" data-ldel="${x.id}">Remove</button></div></div>`).join("") || '<div class="quiet" style="padding:22px">No live TV sources yet. Add your first one below.</div>'}</div>
    <div class="panel"><h2>Add a source</h2><p class="mut">Bring your own channels. Aurora does not supply any: use a playlist or account from your TV provider, or a tuner connected to an antenna or cable.</p>
    <div class="frow"><label>Kind</label><select id="lkind"><option value="m3u">M3U playlist (a web address or a file)</option><option value="xtream">Xtream Codes account (server, username, password)</option><option value="hdhr">HDHomeRun tuner (antenna or cable)</option></select></div>
    <div class="frow" data-for="hdhr"><label></label><button class="ghost" id="lfind">Find tuners on my network</button><span id="lfound"></span></div>
    <div class="frow"><label id="lulabel">Address</label><input id="lu" type="text" autocomplete="off" spellcheck="false"></div>
    <div class="frow" data-for="xtream"><label>Username</label><input id="luser" type="text" autocomplete="off"></div>
    <div class="frow" data-for="xtream"><label>Password</label><input id="lpass" type="password" autocomplete="new-password"></div>
    <div class="frow" data-for="m3u hdhr"><label>TV guide address</label><input id="lepg" type="text" placeholder="Optional: an XMLTV guide (.xml or .xml.gz)" autocomplete="off" spellcheck="false"></div>
    <div class="frow"><label>Name</label><input id="lname2" type="text" maxlength="60" placeholder="For example: Living room antenna"></div>
    <div class="frow"><label></label><button id="ladd">Add source</button><span id="lmsg2"></span></div>
    <p class="mut" data-for="m3u">If the playlist names its own TV guide, Aurora uses it. Films and episodes inside a playlist are left out; this list is for live channels.</p>
    <p class="mut" data-for="xtream">The TV guide comes from the same account automatically.</p>
    <p class="mut" data-for="hdhr">HDHomeRun tuners do not publish a free TV guide. Channels work without one; add an XMLTV address above if you have one. Copy-protected channels are skipped.</p></div>
    <div class="panel"><h2>Recordings</h2><p class="mut">Record programmes from the guide or while watching, then play them back from Live TV → Recordings. ${dv.count ? `${dv.count} recorded so far, using ${fsize(dv.size)}.` : ""}</p>
    <div class="frow"><label>Save recordings in</label><input id="dvf" type="text" value="${esc(dv.custom ? dv.folder : "")}" placeholder="${esc(dv.folder)}" autocomplete="off" spellcheck="false"><button class="ghost" id="dvbrowse">Browse</button></div><div id="dvbox"></div>
    <div class="frow"><label>Start early by</label><select id="dvb">${[.../* @__PURE__ */ new Set([0, 1, 2, 3, 5, 10, dv.before])].sort((a, b) => a - b).map((n) => `<option value="${n}" ${n === dv.before ? "selected" : ""}>${n ? n + (n === 1 ? " minute" : " minutes") : "Not at all"}</option>`).join("")}</select></div>
    <div class="frow"><label>End late by</label><select id="dva">${[.../* @__PURE__ */ new Set([0, 1, 2, 3, 5, 10, 15, 30, 60, dv.after])].sort((a, b) => a - b).map((n) => `<option value="${n}" ${n === dv.after ? "selected" : ""}>${n ? n + (n === 1 ? " minute" : " minutes") : "Not at all"}</option>`).join("")}</select></div>
    ${sw("dvall", dv.allUsers, "Let everyone record, not only administrators")}
    <div class="frow"><label></label><button id="dvsave">Save</button><span id="dvmsg"></span></div>
    <p class="mut">A recording uses one connection to your provider or one tuner, the same as a person watching. Recordings are saved exactly as broadcast, about 1 to 4 GB per hour.</p></div>
    <p class="mut">Channel lists and guides refresh by themselves twice a day (see <a class="acc" href="#/admin/tasks">Automations</a>). Everyone who can sign in can watch these channels.</p>` + foot;
    }
    if (tab === "updates") {
      const s = yield api("/settings");
      const check = () => __async(this, null, function* () {
        const out = $("#upmsg");
        if (!out) return;
        out.className = "mut";
        out.textContent = "Checking…";
        try {
          const r = yield api("/update/check");
          const note = r.message ? `<div class="mut" style="margin-top:6px">${esc(r.message)}</div>` : "";
          if (r.waiting) {
            out.className = "";
            return out.innerHTML = pill("ok", "Up to date") + ' <span class="mut">No new version is being offered to this server right now.</span>' + note;
          }
          if (!r.available) {
            out.className = "";
            return out.innerHTML = r.tag ? pill("ok", "Up to date") + ` <span class="mut">The newest version is ${esc(r.tag)}.</span>` : '<span class="mut">No versions have been published yet.</span>';
          }
          if (r.manual) {
            out.className = "";
            return out.innerHTML = pill("warn", "Update available") + ` Version <b>${esc(r.tag)}</b> is ready.<div class="mut" style="margin-top:6px">${esc(r.manual)}</div>` + note;
          }
          out.className = "";
          out.innerHTML = pill("warn", r.required ? "Required update" : "Update available") + ` Version <b>${esc(r.tag)}</b> is ready. <button id="doup" class="sm">Install and restart</button>${note}${r.required ? '<div class="mut" style="margin-top:6px">This update is required. If you do not install it, Aurora installs it by itself within 6 hours.</div>' : ""}<details><summary class="mut">What is new</summary><pre style="white-space:pre-wrap;max-height:240px;overflow:auto" class="mut">${esc(r.notes || "")}</pre></details>`;
          $("#doup").onclick = () => __async(this, null, function* () {
            out.textContent = "Downloading and checking the update…";
            try {
              yield api("/update/apply", "POST");
              out.textContent = "Updated. Restarting…";
              setTimeout(() => location.reload(), 5e3);
            } catch (e) {
              flash(out, e.message, "err");
            }
          });
        } catch (e) {
          flash(out, "Could not check: " + e.message, "err");
        }
      });
      afterRender = () => {
        $("#auto").onchange = (e) => __async(this, null, function* () {
          yield api("/settings", "PUT", __spreadProps(__spreadValues({}, s), { autoUpdate: e.target.checked }));
          toast("Saved");
        });
        $("#chk").onclick = check;
      };
      return head + `<div class="panel"><h2>This server</h2>
    <div class="frow"><label>Installed version</label><b>${esc(status.version)}</b></div>
    <div class="frow"><label>Newest version</label><span id="upmsg" class="mut">Press “Check now”.</span></div>
    <div class="frow"><label></label><button id="chk">Check now</button></div></div>
    <div class="panel"><h2>Automatic updates</h2>${sw("auto", s.autoUpdate, "Install new versions automatically")}
    <p class="mut">Aurora checks every 6 hours, verifies the download, and restarts itself. Playback is interrupted for a few seconds. Updates marked as required install even when this is off.</p>
    <p class="mut">Updates come from <code>${esc(s.updateRepo)}</code>.</p></div>` + foot;
    }
    return head + foot;
  });
}
function browse(p, inp = "#lp", boxSel = "#fsbox") {
  return __async(this, null, function* () {
    const r = yield api("/fs?path=" + enc(p || "")), box = $(boxSel);
    box.innerHTML = `<div class="mut">${esc(r.path || "Drives")}</div><div class="fs">${r.path ? `<div data-fs="${esc(r.parent)}">${ic("left", 18)} Up one folder</div>` : ""}${r.dirs.map((d) => `<div data-fs="${esc(d.path)}">${ic("folder", 18)} ${esc(d.name)}</div>`).join("")}</div><button class="ghost" id="pick">Use this folder</button>`;
    $$("[data-fs]", box).forEach((d) => d.onclick = () => browse(d.dataset.fs, inp, boxSel));
    $("#pick").onclick = () => {
      $(inp).value = r.path;
      box.innerHTML = "";
      if (inp === "#lp" && !$("#ln").value) $("#ln").value = r.path.split(/[\\/]/).filter(Boolean).pop() || "";
    };
  });
}
document.addEventListener("DOMContentLoaded", () => __async(this, null, function* () {
  for (let i = 0; ; i++) {
    try {
      return yield boot();
    } catch (e) {
      hideSplash();
      $("#bar").hidden = $("#side").hidden = true;
      $("#app").innerHTML = empty("info", "Aurora is not answering yet", `<p class="mut">Trying again in a moment…</p><p class="mut" style="font-size:13px">${esc(e.message || "")}</p>`);
      yield new Promise((r) => setTimeout(r, Math.min(1e4, 2e3 + i * 1e3)));
    }
  }
}));
function modal(html) {
  if ($("#modal").hidden) modal.from = document.activeElement;
  $(".mbox").className = "mbox";
  $("#mbody").innerHTML = html;
  $("#modal").hidden = false;
  if (dpad) setTimeout(() => {
    const f = visibleFocusables().find((el) => !el.matches("[data-close]"));
    if (f) dpadFocus(f);
  }, 60);
}
const closeModal = () => {
  $("#modal").hidden = true;
  const f = modal.from;
  modal.from = null;
  if (f && f.isConnected && dpad) dpadFocus(f);
};
$("#modal").addEventListener("click", (e) => {
  if (e.target.id === "modal" || e.target.closest("[data-close]")) closeModal();
});
function fixMatch(id, kind, name) {
  modal(`<h2 style="margin-top:0">Fix match</h2><div class="frow"><input id="mq" type="text" value="${esc(name)}" style="flex:1"><button id="mgo">Search TMDb</button></div><div id="mres" class="mut">Search for the correct title.</div><div class="frow"><button class="ghost" data-close>Cancel</button></div>`);
  const go = () => __async(this, null, function* () {
    $("#mres").textContent = "Searching…";
    try {
      const r = yield api(`/match/search?kind=${kind}&q=${enc($("#mq").value)}`);
      $("#mres").innerHTML = r.length ? `<div class="mlist">${r.map((c, i) => `<div data-pick="${i}">${c.poster ? `<img src="${esc(c.poster)}" alt="">` : '<span class="ph2"></span>'}<div><b>${esc(c.title)}</b> <span class="mut">${c.year || ""}</span><div class="mut" style="font-size:13px">${esc((c.overview || "").slice(0, 160))}</div></div></div>`).join("")}</div>` : "No results.";
      $$("[data-pick]").forEach((el) => el.onclick = () => __async(this, null, function* () {
        const c = r[+el.dataset.pick];
        yield api(`/media/${id}/match`, "POST", { tmdbId: c.id || 0, title: c.title, year: c.year, overview: c.overview, poster: c.poster, backdrop: c.backdrop, genres: c.genres || "", rating: c.rating || 0, scope: kind === "show" ? "show" : "item" });
        closeModal();
        toast("Match updated");
        route();
      }));
    } catch (e) {
      $("#mres").innerHTML = `<span class="err">${esc(e.message)}</span>`;
    }
  });
  $("#mgo").onclick = go;
  $("#mq").onkeydown = (e) => {
    if (e.key === "Enter") go();
  };
  focusBox($("#mq"));
}
const RQ_DOWNLOAD = "https://github.com/johnny4091-allstar/Aurora-Media-server/releases/latest";
function requestServerPage(_0, _1, _2) {
  return __async(this, arguments, function* (head, foot, { sw, val, flash }) {
    const c = yield api("/requestserver");
    let how = "key";
    const after = (msg) => __async(this, null, function* () {
      if (msg) toast(msg);
      yield boot();
      location.hash = "/admin/requestserver";
    });
    afterRender = () => {
      const form = () => {
        $("#rshow").innerHTML = how === "key" ? `<div class="frow"><label>API key</label><input id="rk" type="text" placeholder="From Aurora Requests: Settings → General" autocomplete="off" spellcheck="false" style="font-family:ui-monospace,Consolas,monospace"></div>` : `<div class="frow"><label>Username</label><input id="rn" type="text" placeholder="An administrator" autocomplete="off"></div><div class="frow"><label>Password</label><input id="rp" type="password" autocomplete="new-password"></div>`;
        $$("[data-rhow]").forEach((a) => a.classList.toggle("on", a.dataset.rhow === how));
      };
      $$("[data-rhow]").forEach((a) => a.onclick = (e) => {
        e.preventDefault();
        how = a.dataset.rhow;
        form();
      });
      form();
      $("#rgo").onclick = () => __async(this, null, function* () {
        const body = { url: val("#ru") };
        if (how === "key") body.key = val("#rk");
        else {
          body.name = val("#rn");
          body.password = val("#rp");
        }
        flash($("#rm"), "Connecting…", "mut");
        try {
          yield api("/requestserver", "PUT", body);
          after("Aurora Requests is connected");
        } catch (e) {
          flash($("#rm"), e.message, "err");
        }
      });
      if ($("#ron")) $("#ron").onchange = (e) => __async(this, null, function* () {
        try {
          yield api("/requestserver", "PUT", { on: e.target.checked });
          after(e.target.checked ? "Discover and Requests are shown in Aurora" : "Hidden in Aurora");
        } catch (x) {
          toast(x.message, { type: "error" });
          e.target.checked = !e.target.checked;
        }
      });
      if ($("#roff")) $("#roff").onclick = () => __async(this, null, function* () {
        if (!confirm("Disconnect Aurora Requests? Discover and Requests disappear from Aurora. Aurora Requests itself keeps running.")) return;
        yield api("/requestserver", "DELETE");
        after("Disconnected");
      });
    };
    const linked = !!(c.url && c.hasKey);
    return head + `<div class="note ok"><b>Aurora Requests is a separate program.</b> People use it to find movies and series and ask for the ones that are not here yet, at its own address (port 2028).
    Install it on this ${PC} or another one, and connect it to this server. Once it is connected here too, Discover and Requests also show up inside Aurora, on every device. <a href="${RQ_DOWNLOAD}" target="_blank" rel="noopener">Download Aurora Requests</a></div>
    ${linked ? `<div class="panel"><h2>Connected</h2>
      <div class="frow"><label>Status</label>${c.problem ? `<span class="st bad">${ic("close", 14)}${esc(c.problem)}</span>` : `<span class="st ok">${ic("check", 14)}Working · version ${esc(c.version || "")}</span>`}</div>
      <div class="frow"><label>Address</label><code>${esc(c.url)}</code><a href="${esc(c.url)}" target="_blank" rel="noopener"><button class="ghost sm">Open Aurora Requests</button></a></div>
      <div class="frow"><label></label>${sw("ron", c.on, "Show Discover and Requests in Aurora")}</div>
      <div class="frow"><label></label><button class="danger sm" id="roff">Disconnect</button></div>
      <p class="mut">Requests, Radarr and Sonarr, notifications and who may ask for what are set in Aurora Requests itself, under its Settings.</p></div>` : ""}
    ${linked ? '<details class="panel recon"><summary>Connect again, or connect another one</summary>' : '<div class="panel"><h2>Connect Aurora Requests</h2>'}
      <div class="frow"><label>Address</label><input id="ru" type="url" value="${esc(c.url || "")}" placeholder="http://192.168.1.20:2028"></div>
      <div class="frow"><label>Sign in with</label><div class="seg rqhow"><a href="#" data-rhow="key">Its API key</a><a href="#" data-rhow="login">A username and password</a></div></div>
      <div id="rshow"></div>
      <div class="frow"><label></label><button id="rgo">Connect</button><span id="rm"></span></div>
      <p class="mut">Aurora Requests signs people in with this server's accounts, so an Aurora administrator's name and password work there too.</p>${linked ? "</details>" : "</div>"}` + foot;
  });
}
let installEvt = null;
window.addEventListener("beforeinstallprompt", (e) => {
  e.preventDefault();
  installEvt = e;
});
if ("serviceWorker" in navigator && /AuroraAndroid/.test(navigator.userAgent)) navigator.serviceWorker.getRegistrations().then((rs) => rs.forEach((r) => r.unregister())).catch(() => {
});
else if ("serviceWorker" in navigator && isSecureContext) navigator.serviceWorker.register("/sw.js").catch(() => {
});
const FOCUSABLE = "a.card, a[href], button:not([disabled]), input:not([type=hidden]):not([disabled]), select:not([disabled]), textarea:not([disabled]), [data-play], .chip[data-s], .mlist [data-pick], .tracks>div, .eplist>div, .chan, .sr[tabindex], .popup>div, [data-fs], summary, #sres [data-all], label.enc";
const INNER = ".eplist>div button";
const PRESS = "[data-play]:not(button):not(a[href]), [data-free], .tracks>div, .eplist>div, .chip[data-s], [data-pick], .chan, .popup>div, input[type=checkbox], input[type=radio], [data-fs], #sres [data-all], label.enc";
function visibleFocusables(free) {
  const box = free ? null : $(".popup") || (!$("#modal").hidden ? $("#modal") : $("#bellpanel"));
  const list = $$(FOCUSABLE).filter((el) => {
    if (box && !box.contains(el)) return false;
    if (el.closest("[hidden]") || el.closest("#player") && $("#player").hidden) return false;
    if (LV.ch && !el.closest("#livep")) return false;
    const r = el.getBoundingClientRect();
    if (r.width < 4 || r.height < 4) return false;
    if (el.checkVisibility) return el.checkVisibility({ opacityProperty: true, visibilityProperty: true });
    const cs = getComputedStyle(el);
    return cs.visibility !== "hidden" && cs.opacity !== "0";
  });
  if (box && !list.length) return visibleFocusables(true);
  const set = new Set(list);
  return list.filter((el) => {
    if (el.matches(INNER)) return true;
    for (let p = el.parentElement; p; p = p.parentElement) if (set.has(p)) return false;
    return true;
  });
}
const TV = matchMedia("(pointer: none)").matches || /\b(Android TV|GoogleTV|AFT[A-Z]\w*|BRAVIA|SMART-TV|SmartTV|Tizen|Web0S|webOS|HbbTV|CrKey|Philips|NetCast|AndroidTV|AuroraTV)\b/i.test(navigator.userAgent);
let dpad = TV;
document.documentElement.classList.toggle("tv", TV);
const TVOS = /\b(Tizen|Web0S|webOS|HbbTV|NetCast)\b/i.test(navigator.userAgent);
const KEYCODES = {
  37: "ArrowLeft",
  38: "ArrowUp",
  39: "ArrowRight",
  40: "ArrowDown",
  19: TVOS ? "MediaPause" : "ArrowUp",
  20: "ArrowDown",
  21: "ArrowLeft",
  22: "ArrowRight",
  13: "Enter",
  23: "Enter",
  66: "Enter",
  27: "Escape",
  4: "GoBack",
  10009: "GoBack",
  461: "GoBack",
  8: "Backspace",
  415: "MediaPlay",
  413: "MediaStop",
  417: "MediaFastForward",
  412: "MediaRewind",
  10252: "MediaPlayPause",
  179: "MediaPlayPause",
  85: "MediaPlayPause",
  126: "MediaPlay",
  127: "MediaPause",
  86: "MediaStop",
  90: "MediaFastForward",
  89: "MediaRewind"
};
const KEYNAMES = { Up: "ArrowUp", Down: "ArrowDown", Left: "ArrowLeft", Right: "ArrowRight", Esc: "Escape", OK: "Enter", Select: "Enter", Accept: "Enter", XF86Back: "GoBack", Back: "GoBack", Pause: "MediaPause", Play: "MediaPlay", XF86PlayBack: "MediaPlayPause" };
const keyOf = (e) => e.keyCode === 10009 || e.keyCode === 461 ? "GoBack" : e.key && e.key !== "Unidentified" ? KEYNAMES[e.key] || e.key : KEYCODES[e.keyCode] || "";
const BACKKEYS = ["Escape", "Backspace", "BrowserBack", "GoBack"];
const textBox = (el) => {
  var _a2;
  return (_a2 = el.matches) == null ? void 0 : _a2.call(el, "input:not([type=checkbox]):not([type=radio]):not([type=range]):not([type=button]):not([type=submit]):not([type=file]), textarea");
};
function dpadFocus(el, opts = { preventScroll: true }) {
  if (dpad && textBox(el) && !el.readOnly) {
    el.readOnly = true;
    el.dataset.tvro = "1";
  }
  el.focus(opts);
}
document.addEventListener("focusout", (e) => {
  const t = e.target;
  if (t.dataset && t.dataset.tvro) {
    t.readOnly = false;
    delete t.dataset.tvro;
  }
}, true);
window.focusBox = (el) => {
  if (!el) return;
  if (dpad && textBox(el)) dpadFocus(el, {});
  else el.focus();
};
document.addEventListener("keydown", (e) => {
  const t = e.target, k = keyOf(e);
  if (k !== "Enter" || e.ctrlKey || e.metaKey || e.altKey) return;
  if (t.dataset && t.dataset.tvro) {
    e.preventDefault();
    e.stopImmediatePropagation();
    t.readOnly = false;
    delete t.dataset.tvro;
    t.blur();
    t.focus({ preventScroll: true });
    try {
      t.select();
    } catch (e2) {
    }
    return;
  }
  if (t.tagName === "SELECT" && dpad && !t.disabled && !e.repeat) {
    e.preventDefault();
    e.stopImmediatePropagation();
    popup(t, [...t.options].filter((o) => !o.disabled && !o.hidden).map((o) => ({ label: o.textContent, on: o.selected, fn: () => {
      if (t.value === o.value) return;
      t.value = o.value;
      t.dispatchEvent(new Event("input", { bubbles: true }));
      t.dispatchEvent(new Event("change", { bubbles: true }));
    } })), t.closest(".frow, .livebar, .panel, .rqbar, div") || t.parentElement);
  }
}, true);
window.auroraBack = () => {
  const a = document.activeElement;
  if ($(".popup")) {
    const p = $(".popup"), an = p.anchor;
    p.remove();
    an == null ? void 0 : an.focus({ preventScroll: true });
    return true;
  }
  if ($("#bellpanel")) {
    $("#bellpanel").remove();
    $("#bell").focus();
    return true;
  }
  if (!$("#modal").hidden) {
    closeModal();
    return true;
  }
  if (a && textBox(a) && !a.readOnly && dpad) {
    a.blur();
    dpadFocus(a);
    return true;
  }
  return false;
};
const firstStop = (all) => all.find((el) => el.matches(".gp.live")) || all.find((el) => el.matches(".gp:not(.past):not(.none)")) || all.find((el) => el.matches(".chan")) || all.find((el) => el.matches("#a-play, .feat button.big")) || all.find((el) => el.closest("#app") && el.matches("a.card, .tracks>div, .eplist>div, .chan, .setnav a.on")) || all.find((el) => el.closest("#app") && el.matches("button")) || all.find((el) => el.closest("#app")) || all.find((el) => el.matches("#nav a.on")) || all[0];
const mark = () => {
  $$(FOCUSABLE).forEach((el) => {
    if (!el.hasAttribute("tabindex") && (el.tabIndex < 0 || el.matches("a:not([href])"))) el.tabIndex = 0;
  });
  if (!dpad) return;
  clearTimeout(mark.t);
  mark.t = setTimeout(() => {
    const a = document.activeElement;
    if (a && a !== document.body && a.isConnected) return;
    if ($("#app > .sk")) return;
    const all = visibleFocusables(), was = lastStop.hash === location.hash && lastStop.key && $(lastStop.key);
    const f = was && all.includes(was) ? was : firstStop(all);
    if (f) dpadFocus(f);
  }, 150);
};
const lastStop = { hash: "", key: null };
document.addEventListener("focusin", (e) => {
  const k = focusKey(e.target);
  if (k) {
    lastStop.hash = location.hash;
    lastStop.key = k;
  }
});
new MutationObserver(mark).observe($("#app"), { childList: true, subtree: true });
new MutationObserver(mark).observe($("#modal"), { childList: true, subtree: true });
document.addEventListener("mousedown", () => {
  dpad = false;
}, true);
document.addEventListener("touchstart", () => {
  dpad = false;
}, { capture: true, passive: true });
document.addEventListener("keydown", (e) => {
  var _a2, _b;
  if (!$("#player").hidden || e.ctrlKey || e.metaKey || e.altKey) return;
  const k = keyOf(e), t = e.target, typing = /INPUT|TEXTAREA|SELECT/.test(t.tagName) && t.type !== "range" && t.type !== "checkbox" && !t.readOnly;
  if (k === "Enter" && ((_a2 = t.matches) == null ? void 0 : _a2.call(t, PRESS))) {
    e.preventDefault();
    t.click();
    return;
  }
  if (typing) {
    if (k === "Escape") t.blur();
    if (!leaves(t, k)) return;
  }
  if (BACKKEYS.includes(k) && $(".popup") && !typing) {
    e.preventDefault();
    const p = $(".popup"), a = p.anchor;
    p.remove();
    a == null ? void 0 : a.focus({ preventScroll: true });
    return;
  }
  if (BACKKEYS.includes(k) && (!$("#modal").hidden || $("#bellpanel"))) {
    e.preventDefault();
    if ($("#bellpanel")) {
      $("#bellpanel").remove();
      $("#bell").focus();
    } else closeModal();
    return;
  }
  if ((k === "Backspace" || k === "BrowserBack" || k === "GoBack") && location.hash.length > 2) {
    e.preventDefault();
    history.back();
    return;
  }
  const d = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[k];
  if (!d || t.type === "range" && d[0]) return;
  dpad = true;
  const all = visibleFocusables(), cur2 = all.includes(t) ? t : all.find((el) => el.contains(t)) || null;
  e.preventDefault();
  if (!cur2) {
    const f = firstStop(all);
    if (f) {
      dpadFocus(f);
      f.scrollIntoView({ block: "nearest", inline: "nearest" });
    }
    return;
  }
  const best = nextStop(cur2, all, d);
  if (best) {
    dpadFocus(best);
    best.scrollIntoView({ block: d[1] ? "center" : "nearest", inline: "nearest", behavior: best.closest("#gwrap") ? "auto" : "smooth" });
    const names = best.matches(".gp") && ((_b = best.closest(".grow")) == null ? void 0 : _b.querySelector(".gch"));
    if (names && best.getBoundingClientRect().left < names.getBoundingClientRect().right - 2) best.scrollIntoView({ block: "nearest", inline: "start", behavior: "auto" });
  }
});
function leaves(t, key) {
  if (t.tagName === "SELECT") return key.startsWith("Arrow");
  let a = null, b = null;
  try {
    a = t.selectionStart;
    b = t.selectionEnd;
  } catch (e) {
  }
  const at0 = a === 0 && b === 0, atEnd = a != null && a === t.value.length && b === a;
  if (t.tagName === "TEXTAREA") return key === "ArrowUp" ? at0 : key === "ArrowDown" ? atEnd : false;
  return key === "ArrowUp" || key === "ArrowDown" || key === "ArrowLeft" && at0 || key === "ArrowRight" && atEnd;
}
function nextStop(cur2, all, d) {
  var _a2;
  const c = cur2.getBoundingClientRect();
  const mid = (r) => [r.left + r.width / 2, r.top + r.height / 2], cm = mid(c);
  const nr = $("#nav").getBoundingClientRect(), menuAt = nr.height >= nr.width ? "side" : nr.top < innerHeight / 2 ? "top" : "bottom";
  const zone = (el) => el.closest(".popup") ? "page" : el.closest("#side") ? menuAt : el.closest("#bar") ? "top" : "page";
  const zc = zone(cur2);
  if (zc === "bottom" && d[1] > 0) return null;
  if (zc === "top" && d[1] < 0) return null;
  const setnav = cur2.closest(".setnav"), alongSet = !!setnav && !!d[1] && getComputedStyle(setnav).position === "sticky";
  const topEdge = Math.max($("#bar").getBoundingClientRect().bottom, menuAt === "top" ? nr.bottom : 0);
  const best = { page: null, chrome: null };
  const earlier = cur2.matches(".gp") && d[0] < 0 && [...cur2.parentElement.children].some((x) => x !== cur2 && x.matches(".gp") && x.getBoundingClientRect().right <= c.left + 2);
  for (const el of all) {
    if (el === cur2 || el.contains(cur2)) continue;
    const ze = zone(el);
    if (zc === "page") {
      if (ze === "side" && !(d[0] < 0)) continue;
      if (ze === "top" && !(d[1] < 0)) continue;
      if (ze === "bottom" && !(d[1] > 0)) continue;
    } else if (zc === "side") {
      if (d[1] && ze !== "side") continue;
    } else if (zc === "bottom") {
      if (d[0] && ze !== "bottom") continue;
    } else {
      if (d[0] && ze !== "top" && ze !== "side") continue;
      if (d[1] > 0 && ze === "page" && el.getBoundingClientRect().top < topEdge - 4) continue;
    }
    if (alongSet && !el.closest(".setnav") && !(ze === "top" && d[1] < 0)) continue;
    if (earlier && !el.matches(".gp")) continue;
    const r = el.getBoundingClientRect(), m = mid(r);
    const ahead = d[0] ? (m[0] - cm[0]) * d[0] > 2 : (m[1] - cm[1]) * d[1] > 2;
    if (!ahead) continue;
    const gap = d[0] > 0 ? r.left - c.right : d[0] < 0 ? c.left - r.right : d[1] > 0 ? r.top - c.bottom : c.top - r.bottom;
    const lo = d[0] ? Math.max(c.top, r.top) : Math.max(c.left, r.left), hi = d[0] ? Math.min(c.bottom, r.bottom) : Math.min(c.right, r.right);
    const off = hi > lo ? 0 : lo - hi;
    const centre = d[0] ? Math.abs(m[1] - cm[1]) : Math.abs(m[0] - cm[0]);
    const sc = (off ? 1e5 + off * 4 : 0) + Math.max(0, gap) * 2 + centre * (d[1] ? 1 : 0.5);
    const group = zc === "page" && ze !== "page" ? "chrome" : "page";
    if (!best[group] || sc < best[group].sc) best[group] = { el, sc, inline: !off };
  }
  const p = best.page, ch = best.chrome;
  if (menuAt === "side" && ch && ch.inline && p && !p.inline && ch.el.closest("#side")) return ch.el;
  const to = ((_a2 = p || ch) == null ? void 0 : _a2.el) || null;
  if (to && zc === "page" && menuAt === "top" && zone(to) === "top") {
    const on = $$("#nav a.on").find((a) => all.includes(a));
    if (on) return on;
  }
  return to;
}
