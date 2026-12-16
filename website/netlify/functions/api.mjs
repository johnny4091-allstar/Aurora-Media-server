// Runs the licence server on Netlify, keeping its records in Netlify Blobs.
import { getStore } from "@netlify/blobs";
import { handle } from "../lib/core.mjs";

export default async (req, context) => {
  const blobs = getStore({ name: "aurora-pass", consistency: "strong" });
  const store = {
    get: (k) => blobs.get(k, { type: "json" }),
    set: (k, v) => blobs.setJSON(k, v),
    del: (k) => blobs.delete(k),
    list: async (prefix) => (await blobs.list({ prefix })).blobs.map((b) => b.key),
  };
  return handle(req, {
    store, ip: context.ip,
    env: {
      AURORA_ADMIN_PASSWORD: Netlify.env.get("AURORA_ADMIN_PASSWORD"),
      AURORA_PASS_ON_SALE: Netlify.env.get("AURORA_PASS_ON_SALE"),
      STRIPE_WEBHOOK_SECRET: Netlify.env.get("STRIPE_WEBHOOK_SECRET"),
    },
  });
};

export const config = { path: "/api/*" };
