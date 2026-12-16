// Runs the website and the licence server on your own computer for trying
// things out: node dev-server.mjs [port]. Records are kept in memory only.
import http from "node:http";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { handle } from "./netlify/lib/core.mjs";

export function memoryStore() {
  const m = new Map();
  return {
    get: async (k) => (m.has(k) ? JSON.parse(m.get(k)) : null),
    set: async (k, v) => void m.set(k, JSON.stringify(v)),
    del: async (k) => void m.delete(k),
    list: async (p) => [...m.keys()].filter((k) => k.startsWith(p)),
  };
}

const TYPES = { ".html": "text/html", ".css": "text/css", ".js": "text/javascript", ".svg": "image/svg+xml", ".jpg": "image/jpeg", ".png": "image/png" };

export function serve(port, env, store = memoryStore()) {
  const root = path.join(path.dirname(fileURLToPath(import.meta.url)), "public");
  const srv = http.createServer(async (q, r) => {
    const url = new URL(q.url, "http://" + q.headers.host);
    if (url.pathname.startsWith("/api/")) {
      const chunks = [];
      for await (const c of q) chunks.push(c);
      const res = await handle(new Request(url, { method: q.method, headers: q.headers, body: chunks.length ? Buffer.concat(chunks) : undefined }),
        { store, env, ip: q.socket.remoteAddress });
      r.writeHead(res.status, Object.fromEntries(res.headers));
      return r.end(await res.text());
    }
    let f = path.join(root, path.normalize(url.pathname));
    if (!f.startsWith(root)) { r.writeHead(403); return r.end(); }
    if (fs.existsSync(f) && fs.statSync(f).isDirectory()) f = path.join(f, "index.html");
    if (!fs.existsSync(f) && fs.existsSync(f + ".html")) f += ".html";
    if (!fs.existsSync(f)) { r.writeHead(404); return r.end("not found"); }
    r.writeHead(200, { "content-type": TYPES[path.extname(f)] || "application/octet-stream" });
    fs.createReadStream(f).pipe(r);
  });
  srv.listen(port);
  return { srv, store };
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const port = Number(process.argv[2]) || 8888;
  serve(port, { AURORA_ADMIN_PASSWORD: process.env.AURORA_ADMIN_PASSWORD || "", STRIPE_WEBHOOK_SECRET: process.env.STRIPE_WEBHOOK_SECRET || "", AURORA_PASS_ON_SALE: process.env.AURORA_PASS_ON_SALE || "" });
  console.log("http://localhost:" + port);
}
