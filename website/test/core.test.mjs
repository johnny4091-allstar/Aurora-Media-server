import test from "node:test";
import assert from "node:assert/strict";
import crypto from "node:crypto";
import { handle, cleanKey, newKey, ipGroup } from "../netlify/lib/core.mjs";
import { memoryStore } from "../dev-server.mjs";

const DAY = 86400e3, T0 = Date.UTC(2027, 0, 10);
const env = { AURORA_ADMIN_PASSWORD: "correct-horse-battery", STRIPE_WEBHOOK_SECRET: "whsec_test" };

function rig() {
  const ctx = { store: memoryStore(), env, ip: "10.0.0.1", now: T0 };
  const call = async (method, path, body, headers = {}) => {
    const res = await handle(new Request("http://x/api/" + path, {
      method, headers: { "content-type": "application/json", ...headers },
      body: body === undefined ? undefined : typeof body === "string" ? body : JSON.stringify(body),
    }), ctx);
    return { status: res.status, ...(await res.json()) };
  };
  const adm = (method, path, body) => call(method, "admin/" + path, body, { authorization: "Bearer " + env.AURORA_ADMIN_PASSWORD });
  const stripe = (type, object, id = "evt_" + crypto.randomBytes(6).toString("hex")) => {
    const raw = JSON.stringify({ id, type, data: { object } });
    const t = Math.floor(ctx.now / 1000);
    const sig = crypto.createHmac("sha256", env.STRIPE_WEBHOOK_SECRET).update(t + "." + raw).digest("hex");
    return call("POST", "stripe/webhook", raw, { "stripe-signature": `t=${t},v1=${sig}` });
  };
  return { ctx, call, adm, stripe };
}
const S1 = "server-aaaaaaaa", S2 = "server-bbbbbbbb";

test("keys are tidy and forgiving of how they are typed", () => {
  const k = newKey();
  assert.match(k, /^AURA(-[A-HJ-NP-Z2-9]{5}){4}$/);
  assert.equal(cleanKey(k.toLowerCase().replace(/-/g, " ")), k);
  assert.equal(cleanKey("AURA-12345"), "");
});

test("a server activates and gets a token that checks out against the public key", async () => {
  const { call, adm } = rig();
  const { license } = await adm("POST", "licenses", { plan: "lifetime", email: "Sam@Example.com" });
  assert.equal(license.email, "sam@example.com");
  const a = await call("POST", "license/activate", { key: license.key, server: S1, name: "Den PC", version: "1.0.16" });
  assert.equal(a.status, 200);
  assert.equal(a.license.status, "active");
  const [payload, sig] = a.token.split(".");
  const pub = (await call("GET", "license/pubkey")).publicKey;
  const key = crypto.createPublicKey({ key: Buffer.concat([Buffer.from("302a300506032b6570032100", "hex"), Buffer.from(pub, "base64")]), format: "der", type: "spki" });
  assert.ok(crypto.verify(null, Buffer.from(payload), key, Buffer.from(sig, "base64url")));
  assert.ok(!crypto.verify(null, Buffer.from(payload + "x"), key, Buffer.from(sig, "base64url")));
  const p = JSON.parse(Buffer.from(payload, "base64url"));
  assert.equal(p.server, S1);
  assert.deepEqual(p.features, ["livetv", "dvr", "remote", "hwaccel"]);
  assert.equal(p.exp - p.iat, 14 * 86400);
});

test("wrong, unknown and badly typed keys are refused with a reason", async () => {
  const { call } = rig();
  assert.equal((await call("POST", "license/activate", { key: "hello", server: S1 })).error, "bad_key");
  assert.equal((await call("POST", "license/activate", { key: newKey(), server: S1 })).error, "unknown_key");
  assert.equal((await call("POST", "license/activate", { key: newKey() })).error, "bad_server");
});

test("one key runs one server; moving is allowed but not endlessly", async () => {
  const { call, adm } = rig();
  const key = (await adm("POST", "licenses", { plan: "yearly" })).license.key;
  assert.equal((await call("POST", "license/activate", { key, server: S1, name: "Den PC" })).status, 200);
  assert.equal((await call("POST", "license/activate", { key, server: S1 })).status, 200); // checking in again is fine
  const clash = await call("POST", "license/activate", { key, server: S2 });
  assert.equal(clash.error, "in_use");
  assert.match(clash.message, /Den PC/);
  for (const s of [S2, S1, S2]) assert.equal((await call("POST", "license/activate", { key, server: s, move: true })).status, 200);
  assert.equal((await call("POST", "license/activate", { key, server: S1, move: true })).error, "too_many_moves");
  assert.equal((await call("POST", "license/deactivate", { key, server: S2 })).status, 200);
  assert.equal((await call("POST", "license/activate", { key, server: S1 })).status, 200); // freed, so no move needed
});

test("a pass that has run out or been cancelled stops working", async () => {
  const { ctx, call, adm } = rig();
  const key = (await adm("POST", "licenses", { plan: "monthly", days: 10 })).license.key;
  const a = await call("POST", "license/activate", { key, server: S1 });
  const p = JSON.parse(Buffer.from(a.token.split(".")[0], "base64url"));
  assert.equal(p.exp * 1000, T0 + 13 * DAY); // token never outlives the paid time plus 3 days
  ctx.now = T0 + 12 * DAY;
  assert.equal((await call("POST", "license/activate", { key, server: S1 })).status, 200);
  ctx.now = T0 + 14 * DAY;
  assert.equal((await call("POST", "license/activate", { key, server: S1 })).error, "expired");
  await adm("POST", "licenses/" + key, { action: "extend", days: 30 });
  assert.equal((await call("POST", "license/activate", { key, server: S1 })).status, 200);
  await adm("POST", "licenses/" + key, { action: "revoke" });
  assert.equal((await call("POST", "license/activate", { key, server: S1 })).error, "revoked");
  await adm("POST", "licenses/" + key, { action: "restore" });
  assert.equal((await call("POST", "license/activate", { key, server: S1 })).status, 200);
});

test("Stripe: only genuine messages are accepted", async () => {
  const { call, ctx } = rig();
  const raw = JSON.stringify({ id: "evt_1", type: "x", data: { object: {} } });
  const t = Math.floor(ctx.now / 1000);
  const bad = await call("POST", "stripe/webhook", raw, { "stripe-signature": `t=${t},v1=${"0".repeat(64)}` });
  assert.equal(bad.error, "bad_signature");
  const old = t - 4000, sig = crypto.createHmac("sha256", env.STRIPE_WEBHOOK_SECRET).update(old + "." + raw).digest("hex");
  assert.equal((await call("POST", "stripe/webhook", raw, { "stripe-signature": `t=${old},v1=${sig}` })).error, "bad_signature");
  assert.equal((await call("POST", "stripe/webhook", raw)).error, "bad_signature");
});

test("Stripe: a payment makes a key, the buyer collects it, renewals extend it", async () => {
  const { ctx, call, stripe, adm } = rig();
  const sess = { id: "cs_test_a1b2c3d4e5f6", payment_status: "paid", mode: "subscription", amount_total: 299, customer: "cus_1", subscription: "sub_1", customer_details: { email: "Pat@Example.com" } };
  assert.equal((await call("GET", "license/claim?session_id=" + sess.id)).error, "not_ready");
  assert.equal((await stripe("checkout.session.completed", sess, "evt_a")).result, "created");
  assert.equal((await stripe("checkout.session.completed", sess, "evt_a")).result, "seen");   // Stripe repeats itself
  assert.equal((await stripe("checkout.session.completed", sess, "evt_b")).result, "ignored"); // never two keys
  const c = await call("GET", "license/claim?session_id=" + sess.id);
  assert.equal(c.email, "pat@example.com");
  assert.equal(c.license.plan, "monthly");
  assert.equal(c.license.renews, true);
  assert.equal((await adm("GET", "licenses")).stats.total, 1);

  const end = Math.floor((T0 + 61 * DAY) / 1000);
  assert.equal((await stripe("invoice.paid", { subscription: "sub_1", lines: { data: [{ period: { end } }] } })).result, "renewed");
  ctx.now = T0 + 50 * DAY;
  assert.equal((await call("POST", "license/activate", { key: c.key, server: S1 })).status, 200);

  assert.equal((await stripe("customer.subscription.updated", { id: "sub_1", cancel_at_period_end: true })).result, "updated");
  assert.equal((await call("GET", "license/claim?session_id=" + sess.id)).license.renews, false);
  assert.equal((await stripe("customer.subscription.deleted", { id: "sub_1", ended_at: Math.floor(ctx.now / 1000) })).result, "ended");
  assert.equal((await call("POST", "license/activate", { key: c.key, server: S1 })).error, "expired");
});

test("Stripe: plans are told apart, and a refund cancels the pass", async () => {
  const { ctx, call, stripe } = rig();
  await stripe("checkout.session.completed", { id: "cs_test_yearly00001", payment_status: "paid", mode: "subscription", amount_total: 2499, subscription: "sub_y", customer: "cus_y" });
  await stripe("checkout.session.completed", { id: "cs_test_lifetime001", payment_status: "paid", mode: "payment", amount_total: 7999, payment_intent: "pi_l", customer: "cus_l" });
  await stripe("checkout.session.completed", { id: "cs_test_tagged00001", payment_status: "paid", mode: "subscription", amount_total: 1, metadata: { plan: "yearly" } });
  await stripe("checkout.session.completed", { id: "cs_test_unpaid00001", payment_status: "unpaid", mode: "payment" });
  assert.equal((await call("GET", "license/claim?session_id=cs_test_yearly00001")).license.plan, "yearly");
  assert.equal((await call("GET", "license/claim?session_id=cs_test_tagged00001")).license.plan, "yearly");
  assert.equal((await call("GET", "license/claim?session_id=cs_test_unpaid00001")).error, "not_ready");
  const life = await call("GET", "license/claim?session_id=cs_test_lifetime001");
  assert.equal(life.license.plan, "lifetime");
  assert.equal(life.license.expires, 0);
  assert.equal((await stripe("charge.refunded", { payment_intent: "pi_l", refunded: false })).result, "ignored"); // part refund
  assert.equal((await stripe("charge.refunded", { payment_intent: "pi_l", refunded: true })).result, "revoked");
  assert.equal((await call("POST", "license/activate", { key: life.key, server: S1 })).error, "revoked");
  assert.equal((await stripe("charge.refunded", { customer: "cus_y", refunded: true })).result, "revoked");
  // paid by bank: the checkout completes unpaid, and the key comes when the money does
  const bank = { id: "cs_test_bank0000001", payment_status: "unpaid", mode: "payment", payment_intent: "pi_bank" };
  assert.equal((await stripe("checkout.session.completed", bank)).result, "ignored");
  assert.equal((await stripe("checkout.session.async_payment_succeeded", { ...bank, payment_status: "paid" })).result, "created");
  // a refunded renewal finds its own pass by the payment, not the customer's newest
  await stripe("checkout.session.completed", { id: "cs_test_twopass0001", payment_status: "paid", mode: "subscription", amount_total: 2499, subscription: "sub_a", customer: "cus_2" });
  await stripe("invoice.paid", { subscription: "sub_a", payment_intent: "pi_renew_a", lines: { data: [{ period: { end: Math.floor(ctx.now / 1000) + 400 * 86400 } }] } });
  await stripe("checkout.session.completed", { id: "cs_test_twopass0002", payment_status: "paid", mode: "subscription", amount_total: 2499, subscription: "sub_b", customer: "cus_2" });
  assert.equal((await stripe("charge.refunded", { payment_intent: "pi_renew_a", customer: "cus_2", refunded: true })).result, "revoked");
  const lic = async (sid) => ctx.store.get("lic/" + (await ctx.store.get("idx/sub/" + sid)));
  assert.equal((await lic("sub_a")).status, "revoked");
  assert.equal((await lic("sub_b")).status, "active"); // the customer's other pass is untouched
});

test("admin: needs the password, locks after repeated wrong ones, and is off until set", async () => {
  const { ctx, call, adm } = rig();
  assert.equal((await call("GET", "admin/licenses")).error, "wrong_password");
  for (let i = 0; i < 9; i++) await call("GET", "admin/licenses", undefined, { authorization: "Bearer nope" });
  assert.equal((await adm("GET", "licenses")).error, "locked"); // even the right one, while locked
  ctx.ip = "10.0.0.2";
  assert.equal((await adm("GET", "licenses")).status, 200);
  ctx.ip = "10.0.0.1"; ctx.now = T0 + 16 * 60e3;
  assert.equal((await adm("GET", "licenses")).status, 200);
  ctx.env = { AURORA_ADMIN_PASSWORD: "short" };
  assert.equal((await adm("GET", "licenses")).error, "not_set_up");
  assert.equal((await call("POST", "stripe/webhook", "{}")).error, "not_set_up");
});

test("admin: wrong passwords count per IPv6 /64, and for everyone together", async () => {
  assert.equal(ipGroup("2001:db8:1:2:aaaa::1"), "2001:db8:1:2::/64");
  assert.equal(ipGroup("2001:db8:1:2:bbbb:cccc:dddd:eeee"), "2001:db8:1:2::/64");
  assert.equal(ipGroup("2001:db8::1"), "2001:db8:0:0::/64");
  assert.equal(ipGroup("10.0.0.1"), "10.0.0.1");
  const { ctx, call, adm } = rig();
  for (let i = 0; i < 10; i++) { ctx.ip = "2001:db8:1:2::" + (i + 1).toString(16); await call("GET", "admin/licenses", undefined, { authorization: "Bearer nope" }); }
  ctx.ip = "2001:db8:1:2::99";
  assert.equal((await adm("GET", "licenses")).error, "locked"); // a new address in the same /64
  ctx.ip = "2001:db8:9:9::1";
  assert.equal((await adm("GET", "licenses")).status, 200);
  for (let i = 0; i < 40; i++) { ctx.ip = "10.1." + i + ".1"; await call("GET", "admin/licenses", undefined, { authorization: "Bearer nope" }); }
  ctx.ip = "10.200.0.1";
  assert.equal((await adm("GET", "licenses")).error, "locked"); // 50 wrong in the hour, from anywhere
  ctx.now = T0 + 61 * 60e3;
  assert.equal((await adm("GET", "licenses")).status, 200);
});

test("nothing is locked until the pass is put on sale", async () => {
  const { ctx, call } = rig();
  assert.equal((await call("GET", "license/status")).onSale, false);
  ctx.env = { ...env, AURORA_PASS_ON_SALE: "yes" };
  assert.equal((await call("GET", "license/status")).onSale, true);
});

test("admin: search, free up a server, delete", async () => {
  const { call, adm } = rig();
  const a = (await adm("POST", "licenses", { plan: "lifetime", email: "one@example.com" })).license.key;
  await adm("POST", "licenses", { plan: "monthly", email: "two@example.com" });
  await call("POST", "license/activate", { key: a, server: S1, name: "Attic box" });
  assert.equal((await adm("GET", "licenses?q=attic")).licenses.length, 1);
  assert.equal((await adm("GET", "licenses?q=two@")).licenses.length, 1);
  const all = await adm("GET", "licenses");
  assert.deepEqual([all.stats.total, all.stats.active, all.stats.inUse, all.stats.lifetime], [2, 2, 1, 1]);
  await adm("POST", "licenses/" + a, { action: "release" });
  assert.equal((await call("POST", "license/activate", { key: a, server: S2 })).status, 200);
  await adm("POST", "licenses/" + a, { action: "delete" });
  assert.equal((await call("POST", "license/activate", { key: a, server: S2 })).error, "unknown_key");
  assert.equal((await adm("POST", "licenses", { plan: "weekly" })).error, "bad_plan");
});

test("update controller: a server stuck asking again and again is told to pause", async () => {
  const { call, adm, ctx } = rig();
  const chk = (app, version, id) => call("GET", `updates/check?app=${app}&version=${version}&id=${id}`);
  await adm("POST", "updates", { app: "server", rule: { mode: "latest", rollout: 100, minimum: "1.0.26" } });
  for (let i = 1; i <= 8; i++) {
    const r = await chk("server", "1.0.25", "stuck-server-1");
    assert.equal(r.required, true, "check " + i);
    ctx.now += 30e3;                                   // every 30 seconds, as a stuck one does
  }
  let r = await chk("server", "1.0.25", "stuck-server-1");
  assert.equal(r.mode, "paused");
  assert.equal(r.required, false);
  // another server is not affected, nor are phones opening the app often
  assert.equal((await chk("server", "1.0.25", "healthy-server")).required, true);
  for (let i = 0; i < 12; i++) assert.notEqual((await chk("android", "1.0.25", "phone-often")).mode, "paused");
  // once it stops asking so often, it is answered as usual
  ctx.now += 11 * 60e3;
  r = await chk("server", "1.0.25", "stuck-server-1");
  assert.equal(r.mode, "latest");
  assert.equal(r.required, true);
});

test("update controller: newest by default, then hold, pause, rollout and required updates", async () => {
  const { call, adm, ctx } = rig();
  const chk = (app, version, id) => call("GET", `updates/check?app=${app}&version=${version}&id=${id}`);
  let r = await chk("server", "1.0.19", "install-0001");
  assert.equal(r.ok, true);
  assert.equal(r.mode, "latest");
  assert.equal(r.required, false);
  assert.equal((await call("GET", "updates/check?app=toaster&version=1.0.0")).status, 400);

  // only the owner may change the rules
  assert.equal((await call("POST", "admin/updates", { app: "server", rule: { mode: "paused" } })).status, 401);
  assert.equal((await adm("POST", "updates", { app: "server", rule: { mode: "hold", version: "" } })).status, 400);
  assert.equal((await adm("POST", "updates", { app: "server", rule: { mode: "hold", version: "1.0.20", rollout: 100, minimum: "1.0.21" } })).status, 400);
  r = await adm("POST", "updates", { app: "server", rule: { mode: "hold", version: "v1.0.20", rollout: 100, message: " Fixes playback " } });
  assert.equal(r.ok, true);
  assert.deepEqual(r.rule, { mode: "hold", version: "1.0.20", rollout: 100, minimum: "", message: "Fixes playback" });
  r = await chk("server", "1.0.19", "install-0001");
  assert.equal(r.mode, "hold");
  assert.equal(r.version, "1.0.20");
  assert.equal(r.message, "Fixes playback");
  // the Android app has its own rules
  assert.equal((await chk("android", "1.0.19", "phone-0001")).mode, "latest");

  await adm("POST", "updates", { app: "server", rule: { mode: "paused", rollout: 100 } });
  assert.equal((await chk("server", "1.0.19", "install-0001")).mode, "paused");

  // a 30% rollout: about 30 of 100 installs get it, and raising it only adds installs
  await adm("POST", "updates", { app: "server", rule: { mode: "latest", rollout: 30 } });
  const ids = Array.from({ length: 200 }, (_, i) => "install-" + String(i).padStart(4, "0"));
  const at30 = new Set();
  for (const [i, id] of ids.entries()) { ctx.ip = "10.2." + (i >> 8) + "." + (i & 255); if ((await chk("server", "1.0.19", id)).mode === "latest") at30.add(id); }
  ctx.ip = "10.0.0.1";
  assert.ok(at30.size > 30 && at30.size < 100, "rollout 30% gave " + at30.size + " of 200");
  await adm("POST", "updates", { app: "server", rule: { mode: "latest", rollout: 60 } });
  for (const id of at30) assert.equal((await chk("server", "1.0.19", id)).mode, "latest");

  // a required update reaches installs outside the rollout too
  await adm("POST", "updates", { app: "server", rule: { mode: "latest", rollout: 0, minimum: "1.0.20" } });
  r = await chk("server", "1.0.18", "install-0001");
  assert.equal(r.mode, "latest");
  assert.equal(r.required, true);
  r = await chk("server", "1.0.20", "install-0001");
  assert.equal(r.mode, "wait");
  assert.equal(r.required, false);

  // the owner sees how many installs run which version (last 30 days)
  ctx.now += 40 * DAY;
  await chk("android", "1.0.20", "phone-0002");
  const g = await adm("GET", "updates");
  assert.equal(g.ok, true);
  assert.equal(g.policy.server.minimum, "1.0.20");
  assert.equal(g.stats.android.installs, 1);
  assert.deepEqual(g.stats.android.versions, [{ v: "1.0.20", n: 1 }]);
  assert.equal(g.stats.server.installs, 0);
  // and what was changed, newest first
  assert.equal(g.log[0].app, "server");
  assert.equal(g.log[0].what, "rollout 60% → 0%, required: 1.0.20");
  assert.equal(g.log[g.log.length - 1].what, "held at 1.0.20, new message");
  assert.equal(g.log.length, 5);
  // one address cannot fill the counts with made-up installs
  ctx.ip = "203.0.113.9";
  for (let i = 0; i < 50; i++) await chk("android", "1.0.20", "made-up-" + String(i).padStart(4, "0"));
  ctx.ip = "10.0.0.1";
  assert.equal((await adm("GET", "updates")).stats.android.installs, 31);
  assert.equal((await ctx.store.list("upd/seen/android/")).length, 32); // and the phone from 40 days ago
  // installs not heard from in 90 days are forgotten
  const before = (await ctx.store.list("upd/seen/")).length;
  ctx.now += 60 * DAY;
  await adm("GET", "updates");
  assert.ok(before > 100, "install records: " + before);
  assert.equal((await ctx.store.list("upd/seen/")).length, 31); // only the phones seen 60 days ago are left
  assert.equal((await ctx.store.list("upd/new/")).length, 0); // and yesterday's counts are gone
});
