// Aurora Pass licence server. All the logic lives here so it can run on
// Netlify (see ../functions/api.mjs) and in tests (see ../../test).
//
// A "store" is anything with get(key), set(key, value), del(key) and
// list(prefix) -> [keys]. Records:
//   lic/<KEY>            one licence
//   idx/session/<id>     Stripe checkout session  -> KEY
//   idx/sub/<id>         Stripe subscription      -> KEY
//   idx/pi/<id>          Stripe payment           -> KEY
//   idx/cust/<id>        Stripe customer          -> KEY
//   evt/<id>             Stripe events already handled
//   sys/signing          the signing key pair (the private half never leaves)
//   sys/fail/<ip>        wrong admin passwords, for the lockout
//   upd/policy           the update controller's rules for each app
//   upd/seen/<app>/<id>  the version one install last reported (anonymous id)
//   upd/new/<address>    how many new installs one address added today (made-up ids are capped)
import crypto from "node:crypto";

const DAY = 86400e3;
export const FEATURES = ["livetv", "dvr", "remote", "hwaccel"];
export const PLANS = { monthly: 32, yearly: 367, lifetime: 0 }; // days a payment covers
const TOKEN_DAYS = 14;      // how long a server may run without checking in
const GRACE_DAYS = 3;       // slack after a subscription's paid time ends
const MOVES = 3, MOVE_WINDOW = 30 * DAY; // server changes allowed per 30 days
const ALPHA = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"; // no I, O, 0 or 1

const b64u = (b) => Buffer.from(b).toString("base64url");
const json = (status, body) =>
  new Response(JSON.stringify(body), { status, headers: { "content-type": "application/json", "cache-control": "no-store" } });
const fail = (status, error, message) => json(status, { ok: false, error, message });

export function newKey() {
  const b = crypto.randomBytes(20);
  let s = "";
  for (let i = 0; i < 20; i++) s += ALPHA[b[i] & 31];
  return "AURA-" + s.match(/.{5}/g).join("-");
}

// Accepts a key however it was typed (lower case, spaces, no dashes).
export function cleanKey(v) {
  let s = String(v || "").toUpperCase().replace(/[^A-Z0-9]/g, "");
  if (s.startsWith("AURA")) s = s.slice(4);
  if (s.length !== 20 || [...s].some((c) => !ALPHA.includes(c))) return "";
  return "AURA-" + s.match(/.{5}/g).join("-");
}

export function stateOf(rec, now) {
  if (rec.status === "revoked") return "revoked";
  if (rec.expires && now > rec.expires + GRACE_DAYS * DAY) return "expired";
  return "active";
}

async function signing(store, now) {
  let k = await store.get("sys/signing");
  if (!k) {
    const { publicKey, privateKey } = crypto.generateKeyPairSync("ed25519");
    k = {
      private: privateKey.export({ type: "pkcs8", format: "pem" }),
      public: publicKey.export({ type: "spki", format: "der" }).subarray(-32).toString("base64"),
      created: now,
    };
    await store.set("sys/signing", k);
  }
  return k;
}

// The token an Aurora server keeps. It is "<payload>.<signature>", both
// base64url; the signature is Ed25519 over the payload text.
async function token(store, rec, now) {
  const k = await signing(store, now);
  let exp = now + TOKEN_DAYS * DAY;
  if (rec.expires) exp = Math.min(exp, rec.expires + GRACE_DAYS * DAY);
  const payload = b64u(JSON.stringify({
    v: 1, id: crypto.createHash("sha256").update(rec.key).digest("hex").slice(0, 12),
    plan: rec.plan, server: rec.server, features: FEATURES,
    iat: Math.floor(now / 1000), exp: Math.floor(exp / 1000),
  }));
  const sig = crypto.sign(null, Buffer.from(payload), crypto.createPrivateKey(k.private));
  return payload + "." + b64u(sig);
}

const summary = (rec, now) => ({
  plan: rec.plan, status: stateOf(rec, now), expires: rec.expires || 0,
  renews: !!rec.expires && !rec.cancelled && rec.source === "stripe",
});

// ------------------------------------------------------------- servers
async function activate(store, body, now) {
  const key = cleanKey(body.key), server = String(body.server || "").slice(0, 80);
  if (!key) return fail(400, "bad_key", "That does not look like an Aurora Pass key. It starts with AURA and has four groups of five characters.");
  if (!/^[A-Za-z0-9_-]{8,80}$/.test(server)) return fail(400, "bad_server", "The server did not say who it is.");
  const rec = await store.get("lic/" + key);
  if (!rec) return fail(404, "unknown_key", "We could not find that key. Please check it for typing mistakes.");
  const st = stateOf(rec, now);
  if (st === "revoked") return fail(403, "revoked", "This Aurora Pass has been cancelled.");
  if (st === "expired") return fail(403, "expired", "This Aurora Pass has run out. Renew it to switch the extras back on.");
  if (rec.server && rec.server !== server) {
    if (!body.move) return fail(409, "in_use", "This key is already in use on another Aurora server" + (rec.serverName ? " (" + rec.serverName + ")" : "") + ".");
    rec.moves = (rec.moves || []).filter((t) => now - t < MOVE_WINDOW);
    if (rec.moves.length >= MOVES) return fail(429, "too_many_moves", "This key has been moved to a new server too many times this month. Please try again later or contact support.");
    rec.moves.push(now);
  }
  if (rec.server !== server) { rec.activated = now; rec.serverName = ""; rec.version = ""; }
  rec.server = server;
  if (body.name) rec.serverName = String(body.name).slice(0, 60);
  if (body.version) rec.version = String(body.version).slice(0, 20);
  rec.seen = now;
  await store.set("lic/" + key, rec);
  return json(200, { ok: true, token: await token(store, rec, now), license: summary(rec, now) });
}

async function deactivate(store, body, now) {
  const key = cleanKey(body.key);
  const rec = key && (await store.get("lic/" + key));
  if (!rec) return fail(404, "unknown_key", "We could not find that key.");
  if (rec.server && rec.server === body.server) {
    rec.server = null; rec.serverName = ""; rec.seen = now;
    await store.set("lic/" + key, rec);
  }
  return json(200, { ok: true });
}

// ------------------------------------------------------------- Stripe
export function stripeSignatureOK(raw, header, secret, now) {
  const parts = Object.fromEntries(String(header || "").split(",").map((p) => p.split("=").map((x) => x.trim())).filter((p) => p.length === 2).map(([a, b]) => [a + (a === "v1" ? ":" + b : ""), b]));
  const t = Number(parts.t);
  if (!secret || !t || Math.abs(now / 1000 - t) > 300) return false;
  const want = crypto.createHmac("sha256", secret).update(t + "." + raw).digest("hex");
  return Object.keys(parts).some((k) => k.startsWith("v1:") && parts[k].length === want.length &&
    crypto.timingSafeEqual(Buffer.from(parts[k]), Buffer.from(want)));
}

function planOf(s) {
  const m = s.metadata && s.metadata.plan;
  if (m && m in PLANS) return m;
  if (s.mode === "payment") return "lifetime";
  return (s.amount_total || 0) >= 1500 ? "yearly" : "monthly";
}

async function byIndex(store, kind, id) {
  if (!id) return null;
  const key = await store.get("idx/" + kind + "/" + id);
  return key ? await store.get("lic/" + key) : null;
}

async function stripeEvent(store, ev, now) {
  if (!ev || !ev.id || !ev.data) return "ignored";
  if (await store.get("evt/" + ev.id)) return "seen";
  const o = ev.data.object || {};
  let did = "ignored";
  // A payment by bank (SEPA, ACH…) completes the checkout unpaid, and is paid days later.
  const checkout = ev.type === "checkout.session.completed" || ev.type === "checkout.session.async_payment_succeeded";
  if (checkout && (o.payment_status === "paid" || o.payment_status === "no_payment_required")) {
    if (!(await store.get("idx/session/" + o.id))) {
      const plan = planOf(o);
      const rec = {
        key: newKey(), email: ((o.customer_details && o.customer_details.email) || o.customer_email || "").toLowerCase(),
        plan, status: "active", source: "stripe", created: now,
        expires: PLANS[plan] ? now + PLANS[plan] * DAY : 0,
        session: o.id, customer: o.customer || "", subscription: o.subscription || "", payment: o.payment_intent || "",
        server: null, moves: [],
      };
      await store.set("lic/" + rec.key, rec);
      await store.set("idx/session/" + o.id, rec.key);
      if (rec.subscription) await store.set("idx/sub/" + rec.subscription, rec.key);
      if (rec.payment) await store.set("idx/pi/" + rec.payment, rec.key);
      if (rec.customer) await store.set("idx/cust/" + rec.customer, rec.key);
      did = "created";
    }
  } else if (ev.type === "invoice.paid") {
    const sub = o.subscription || (o.parent && o.parent.subscription_details && o.parent.subscription_details.subscription);
    const rec = await byIndex(store, "sub", sub);
    const ends = ((o.lines && o.lines.data) || []).map((l) => (l.period && l.period.end) || 0);
    if (rec && ends.length) {
      rec.expires = Math.max(rec.expires || 0, Math.max(...ends) * 1000);
      rec.cancelled = false;
      await store.set("lic/" + rec.key, rec); did = "renewed";
      // each payment of the subscription, so refunding one finds this pass and no other
      const pi = typeof o.payment_intent === "string" ? o.payment_intent : "";
      if (pi) await store.set("idx/pi/" + pi, rec.key);
    }
  } else if (ev.type === "customer.subscription.updated") {
    const rec = await byIndex(store, "sub", o.id);
    if (rec) { rec.cancelled = !!o.cancel_at_period_end; await store.set("lic/" + rec.key, rec); did = "updated"; }
  } else if (ev.type === "customer.subscription.deleted") {
    const rec = await byIndex(store, "sub", o.id);
    if (rec) {
      rec.cancelled = true;
      rec.expires = Math.min(rec.expires || now, (o.ended_at || 0) * 1000 || now) - GRACE_DAYS * DAY - 1000;
      await store.set("lic/" + rec.key, rec); did = "ended";
    }
  } else if (ev.type === "charge.refunded" && o.refunded) {
    // By the payment refunded; by the customer only for payments from before those were noted.
    const rec = (await byIndex(store, "pi", o.payment_intent)) || (await byIndex(store, "cust", o.customer));
    if (rec) { rec.status = "revoked"; rec.note = "Refunded"; await store.set("lic/" + rec.key, rec); did = "revoked"; }
  }
  await store.set("evt/" + ev.id, { at: now, type: ev.type, did });
  return did;
}

// ------------------------------------------------------------- updates
// The update controller. Aurora servers and the Android app ask /api/updates/check before
// they update. The owner sets, per app: follow the newest release, hold at one version, or
// pause; how many installs get it so far (a gradual rollout); a version everyone below must
// leave (a required update); and a message shown with the update.
export const APPS = ["server", "android", "requests"];
const VER = /^\d{1,4}\.\d{1,4}\.\d{1,4}$/;
const DEFAULT_RULE = { mode: "latest", version: "", rollout: 100, minimum: "", message: "" };
export function cmpVer(a, b) {
  const x = String(a || "0").replace(/^v/, "").split("."), y = String(b || "0").replace(/^v/, "").split(".");
  for (let i = 0; i < 3; i++) { const d = (parseInt(x[i], 10) || 0) - (parseInt(y[i], 10) || 0); if (d) return d; }
  return 0;
}
async function policy(store) {
  const p = (await store.get("upd/policy")) || {};
  return Object.fromEntries(APPS.map((a) => [a, { ...DEFAULT_RULE, ...(p[a] || {}) }]));
}
// Which of 100 buckets an install falls in. The same install always lands in the same one,
// so raising the rollout from 10% to 50% only adds installs, never swaps them.
export const bucket = (id) => crypto.createHash("sha256").update(String(id)).digest().readUInt32BE(0) % 100;

const NEW_PER_DAY = 30; // a household or office has a few installs; a script making up ids has thousands
// newInstallOK counts a first check-in from an address and says whether it may be recorded.
async function newInstallOK(store, ip, now) {
  const k = "upd/new/" + crypto.createHash("sha256").update(ip || "?").digest("hex").slice(0, 24), day = Math.floor(now / DAY);
  const c = await store.get(k);
  const n = c && c.day === day ? c.n : 0;
  if (n >= NEW_PER_DAY) return false;
  await store.set(k, { day, n: n + 1 });
  return true;
}

// A server that asks again and again within minutes is stuck. An Aurora before 1.0.27 run as a
// plain program (not as a service) starts its old version again after installing an update, and
// that asks for the update again, downloading it each time. "Paused" stops it doing anything;
// restarting Aurora by hand once then starts the new version. A healthy server asks when it
// starts and then every 6 hours. The Android app is left out: it asks each time it is opened.
const LOOP_CHECKS = 8, LOOP_WINDOW = 10 * 60e3;
async function stuck(store, app, id, now) {
  if (app === "android" || !/^[A-Za-z0-9_-]{8,64}$/.test(id)) return false;
  const k = "upd/rate/" + app + "/" + crypto.createHash("sha256").update(id).digest("hex").slice(0, 32);
  const r = await store.get(k);
  const w = r && now - r.since < LOOP_WINDOW ? { since: r.since, n: r.n + 1 } : { since: now, n: 1 };
  await store.set(k, w);
  return w.n > LOOP_CHECKS;
}

async function updateCheck(store, url, now, ip) {
  const app = url.searchParams.get("app") || "";
  const version = (url.searchParams.get("version") || "").replace(/^v/, "");
  const id = (url.searchParams.get("id") || "").slice(0, 64);
  if (!APPS.includes(app)) return fail(400, "bad_app", "Unknown app.");
  const rule = (await policy(store))[app];
  // remember what this install runs, at most twice a day per install, for the version counts
  if (/^[A-Za-z0-9_-]{8,64}$/.test(id) && VER.test(version)) {
    const k = "upd/seen/" + app + "/" + crypto.createHash("sha256").update(id).digest("hex").slice(0, 32);
    const was = await store.get(k);
    if (was ? was.v !== version || now - was.at > 12 * 3600e3 : await newInstallOK(store, ip, now)) await store.set(k, { v: version, at: now });
  }
  if (await stuck(store, app, id, now)) return json(200, { ok: true, app, mode: "paused", version: "", required: false, minimum: rule.minimum || "", message: "" });
  const inRollout = !id || bucket(id) < rule.rollout;
  const required = !!(rule.minimum && VER.test(version) && cmpVer(version, rule.minimum) < 0);
  let mode = rule.mode;
  // a required update reaches everyone, whatever the rollout says
  if (mode !== "paused" && !inRollout && !required) mode = "wait";
  return json(200, {
    ok: true, app, mode,                       // latest | hold | paused | wait
    version: mode === "hold" ? rule.version : "",
    required, minimum: rule.minimum || "", message: rule.message || "",
  });
}

async function updateAdmin(store, req, now) {
  if (req.method === "GET") {
    const p = await policy(store);
    const seen = await seenInstalls(store, now);
    const stats = {};
    for (const a of APPS) {
      const recent = seen.filter(([app, r]) => app === a && now - r.at < 30 * DAY);
      const by = {};
      for (const [, r] of recent) by[r.v] = (by[r.v] || 0) + 1;
      stats[a] = { installs: recent.length, week: recent.filter(([, r]) => now - r.at < 7 * DAY).length,
        versions: Object.entries(by).sort((x, y) => cmpVer(y[0], x[0])).map(([v, n]) => ({ v, n })) };
    }
    const saved = (await store.get("upd/policy")) || {};
    return json(200, { ok: true, policy: p, stats, updated: saved.updated || 0, log: (await store.get("upd/log")) || [] });
  }
  if (req.method === "POST") {
    const b = await req.json().catch(() => ({}));
    const app = b.app;
    if (!APPS.includes(app)) return fail(400, "bad_app", "Unknown app.");
    const r = b.rule || {};
    if (!["latest", "hold", "paused"].includes(r.mode)) return fail(400, "bad_mode", "Choose newest, hold or pause.");
    const version = String(r.version || "").replace(/^v/, "").trim();
    if (r.mode === "hold" && !VER.test(version)) return fail(400, "bad_version", "Pick the version to hold at.");
    const minimum = String(r.minimum || "").replace(/^v/, "").trim();
    if (minimum && !VER.test(minimum)) return fail(400, "bad_minimum", "The required version should look like 1.0.20.");
    if (minimum && r.mode === "hold" && cmpVer(minimum, version) > 0) return fail(400, "bad_minimum", "The required version cannot be newer than the version you hold at.");
    const rollout = Math.min(100, Math.max(0, Math.round(Number(r.rollout))));
    if (!Number.isFinite(rollout)) return fail(400, "bad_rollout", "Rollout is a percentage from 0 to 100.");
    const saved = (await store.get("upd/policy")) || {};
    const before = { ...DEFAULT_RULE, ...(saved[app] || {}) };
    saved[app] = { mode: r.mode, version: r.mode === "hold" ? version : "", rollout, minimum, message: String(r.message || "").slice(0, 300).trim() };
    saved.updated = now;
    await store.set("upd/policy", saved);
    // a short history of what was changed, newest first
    const what = describeChange(before, saved[app]);
    if (what) {
      const log = (await store.get("upd/log")) || [];
      log.unshift({ at: now, app, what });
      await store.set("upd/log", log.slice(0, 30));
    }
    return json(200, { ok: true, rule: saved[app] });
  }
  return fail(405, "bad_method", "Not allowed.");
}

// seenInstalls reads every install's last check-in, a batch at a time so a large number of
// installs cannot overwhelm the store, and removes installs not heard from in 90 days.
async function seenInstalls(store, now) {
  const keys = (await store.list("upd/seen/")).slice(0, 50000), out = [], stale = [];
  for (let i = 0; i < keys.length; i += 100) {
    const part = await Promise.all(keys.slice(i, i + 100).map(async (k) => [k, await store.get(k)]));
    for (const [k, r] of part) {
      if (!r) continue;
      if (now - r.at > 90 * DAY) stale.push(k); else out.push([k.split("/")[2], r]);
    }
  }
  // the daily counts of new installs only matter for today
  for (const k of await store.list("upd/new/")) { const c = await store.get(k); if (!c || c.day < Math.floor(now / DAY)) stale.push(k); }
  for (let i = 0; i < stale.length; i += 100) await Promise.all(stale.slice(i, i + 100).map((k) => store.del(k)));
  return out;
}

// describeChange says in a few words what an owner changed, for the history list.
function describeChange(a, b) {
  const parts = [];
  if (a.mode !== b.mode || a.version !== b.version) {
    parts.push(b.mode === "hold" ? "held at " + b.version : b.mode === "paused" ? "paused" : "newest release");
  }
  if (a.rollout !== b.rollout) parts.push("rollout " + a.rollout + "% → " + b.rollout + "%");
  if (a.minimum !== b.minimum) parts.push(b.minimum ? "required: " + b.minimum : "nothing required");
  if (a.message !== b.message) parts.push(b.message ? "new message" : "message removed");
  return parts.join(", ");
}

// ------------------------------------------------------------- admin
// ipGroup is the address wrong passwords are counted under: an IPv6 address by its /64, which
// one home (or one attacker) normally has whole.
export function ipGroup(ip) {
  if (!ip || !ip.includes(":")) return ip || "?";
  let [head, tail] = ip.split("::");
  const h = head ? head.split(":") : [], t = tail !== undefined && tail ? tail.split(":") : [];
  const full = tail === undefined ? h : [...h, ...Array(Math.max(0, 8 - h.length - t.length)).fill("0"), ...t];
  return full.slice(0, 4).map((x) => (parseInt(x, 16) || 0).toString(16)).join(":") + "::/64";
}

// Wrong passwords, each a record of its own (counting records loses none, as adding to one
// counter would when many arrive at once): per address group, and for everyone together.
async function failures(store, prefix, since) {
  const keys = await store.list(prefix);
  let n = 0;
  for (const k of keys) {
    const t = Number(k.slice(prefix.length).split("-")[0]);
    if (t >= since) n++;
    else if (store.del && n < 50) await store.del(k); // tidy as it goes
  }
  return n;
}

async function adminOK(store, req, env, ip, now) {
  const want = env.AURORA_ADMIN_PASSWORD || "";
  if (want.length < 12) return fail(503, "not_set_up", "The admin password has not been set yet. Add AURORA_ADMIN_PASSWORD (12 characters or more) in the hosting settings.");
  const mine = "sys/fails/" + crypto.createHash("sha256").update(ipGroup(ip)).digest("hex").slice(0, 24) + "/";
  const all = "sys/failsall/";
  if (await failures(store, mine, now - 15 * 60e3) >= 10) return fail(429, "locked", "Too many wrong passwords. Try again in 15 minutes.");
  if (await failures(store, all, now - 60 * 60e3) >= 50) return fail(429, "locked", "Too many wrong passwords from everywhere. The admin page is closed for up to an hour.");
  const got = (req.headers.get("authorization") || "").replace(/^Bearer /, "");
  const h = (s) => crypto.createHash("sha256").update(s).digest();
  if (!crypto.timingSafeEqual(h(got), h(want))) {
    const id = now + "-" + crypto.randomBytes(4).toString("hex");
    await Promise.all([store.set(mine + id, 1), store.set(all + id, 1)]);
    return fail(401, "wrong_password", "That password is not right.");
  }
  return null;
}

async function allLicences(store) {
  const keys = await store.list("lic/");
  return (await Promise.all(keys.map((k) => store.get(k)))).filter(Boolean);
}

const view = (r, now) => ({
  key: r.key, email: r.email || "", plan: r.plan, state: stateOf(r, now), cancelled: !!r.cancelled,
  source: r.source, created: r.created, expires: r.expires || 0, note: r.note || "",
  server: r.server ? { name: r.serverName || "", version: r.version || "", seen: r.seen || 0 } : null,
});

async function admin(store, req, path, now) {
  const m = req.method;
  if (path === "licenses" && m === "GET") {
    const q = (new URL(req.url).searchParams.get("q") || "").toLowerCase().trim();
    const all = (await allLicences(store)).map((r) => view(r, now));
    const act = all.filter((r) => r.state === "active");
    const n = (p) => act.filter((r) => r.plan === p).length;
    const stats = {
      total: all.length, active: act.length, monthly: n("monthly"), yearly: n("yearly"), lifetime: n("lifetime"),
      expired: all.filter((r) => r.state === "expired").length, revoked: all.filter((r) => r.state === "revoked").length,
      inUse: act.filter((r) => r.server).length,
    };
    const list = all.filter((r) => !q || r.key.toLowerCase().includes(q) || r.email.includes(q) || (r.server && r.server.name.toLowerCase().includes(q)))
      .sort((a, b) => b.created - a.created).slice(0, 500);
    return json(200, { ok: true, stats, licenses: list });
  }
  if (path === "licenses" && m === "POST") {
    const b = await req.json().catch(() => ({}));
    if (!(b.plan in PLANS)) return fail(400, "bad_plan", "Choose monthly, yearly or lifetime.");
    const days = b.plan === "lifetime" ? 0 : Math.min(Math.max(parseInt(b.days, 10) || PLANS[b.plan], 1), 3660);
    const rec = {
      key: newKey(), email: String(b.email || "").toLowerCase().slice(0, 120), plan: b.plan, status: "active", source: "manual",
      created: now, expires: days ? now + days * DAY : 0, note: String(b.note || "").slice(0, 200), server: null, moves: [],
    };
    await store.set("lic/" + rec.key, rec);
    return json(200, { ok: true, license: view(rec, now) });
  }
  const mm = path.match(/^licenses\/(AURA-[A-Z0-9-]+)$/);
  if (mm && m === "POST") {
    const rec = await store.get("lic/" + mm[1]);
    if (!rec) return fail(404, "unknown_key", "No such licence.");
    const b = await req.json().catch(() => ({}));
    if (b.action === "delete") { await store.del("lic/" + rec.key); return json(200, { ok: true }); }
    if (b.action === "revoke") rec.status = "revoked";
    else if (b.action === "restore") rec.status = "active";
    else if (b.action === "release") { rec.server = null; rec.serverName = ""; rec.moves = []; }
    else if (b.action === "extend" && rec.expires) rec.expires = Math.max(rec.expires, now) + Math.min(Math.max(parseInt(b.days, 10) || 30, 1), 3660) * DAY;
    else return fail(400, "bad_action", "That cannot be done to this licence.");
    await store.set("lic/" + rec.key, rec);
    return json(200, { ok: true, license: view(rec, now) });
  }
  if (path === "updates") return updateAdmin(store, req, now);
  return fail(404, "not_found", "No such page.");
}

// ------------------------------------------------------------- entry
export async function handle(req, ctx) {
  const { store, env = {}, ip = "" } = ctx;
  const now = ctx.now || Date.now();
  const path = new URL(req.url).pathname.replace(/^\/api\//, "").replace(/\/+$/, "");
  try {
    if (path === "license/pubkey" && req.method === "GET")
      return json(200, { ok: true, algorithm: "ed25519", publicKey: (await signing(store, now)).public });
    if (path === "license/status" && req.method === "GET")
      return json(200, { ok: true, onSale: /^(1|yes|true|on)$/i.test(env.AURORA_PASS_ON_SALE || "") });
    if (path === "updates/check" && req.method === "GET")
      return updateCheck(store, new URL(req.url), now, ip);
    if (path === "license/activate" && req.method === "POST")
      return activate(store, await req.json().catch(() => ({})), now);
    if (path === "license/deactivate" && req.method === "POST")
      return deactivate(store, await req.json().catch(() => ({})), now);
    if (path === "license/claim" && req.method === "GET") {
      const id = new URL(req.url).searchParams.get("session_id") || "";
      const rec = /^cs_[A-Za-z0-9_]{10,200}$/.test(id) ? await byIndex(store, "session", id) : null;
      if (!rec) return fail(404, "not_ready", "Your key is not ready yet.");
      return json(200, { ok: true, key: rec.key, email: rec.email, license: summary(rec, now) });
    }
    if (path === "stripe/webhook" && req.method === "POST") {
      const raw = await req.text();
      if (!env.STRIPE_WEBHOOK_SECRET) return fail(503, "not_set_up", "Stripe is not connected yet.");
      if (!stripeSignatureOK(raw, req.headers.get("stripe-signature"), env.STRIPE_WEBHOOK_SECRET, now))
        return fail(400, "bad_signature", "This did not come from Stripe.");
      return json(200, { ok: true, result: await stripeEvent(store, JSON.parse(raw), now) });
    }
    if (path.startsWith("admin/")) {
      const no = await adminOK(store, req, env, ip, now);
      return no || admin(store, req, path.slice(6), now);
    }
    return fail(404, "not_found", "No such page.");
  } catch (e) {
    console.error(e);
    return fail(500, "server_error", "Something went wrong on our side. Please try again.");
  }
}
