// Checks the built Aurora Guide (python3 website/build.py): every link and picture leads somewhere,
// every mark drawn on a picture is inside it, and search knows every article.
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const PUB = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "public");
const GUIDE = path.join(PUB, "guide");
const pages = fs.readdirSync(GUIDE).filter((f) => f.endsWith(".html"));
const read = (f) => fs.readFileSync(path.join(GUIDE, f), "utf8");

test("the guide has its front page and its articles", () => {
  assert.ok(pages.includes("index.html"));
  assert.ok(pages.length > 20, `only ${pages.length} pages`);
});

test("every link and picture in the guide leads somewhere", () => {
  const missing = [];
  for (const p of pages) {
    const html = read(p);
    for (const [, url] of html.matchAll(/(?:href|src)="([^"]+)"/g)) {
      if (/^(https?:|mailto:|#)/.test(url)) continue;
      let [file, anchor] = url.split("#");
      let target = path.normalize(path.join(GUIDE, file));
      if (file.endsWith("/")) target = path.join(target, "index.html");
      if (!fs.existsSync(target)) { missing.push(`${p}: ${url}`); continue; }
      if (anchor && target.endsWith(".html")) {
        const other = fs.readFileSync(target, "utf8");
        if (!other.includes(`id="${anchor}"`)) missing.push(`${p}: ${url} (no part called ${anchor})`);
      }
    }
  }
  assert.deepEqual(missing, []);
});

test("every mark is drawn inside its picture", () => {
  const shots = JSON.parse(fs.readFileSync(path.join(GUIDE, "img", "shots.json"), "utf8"));
  const bad = [];
  for (const [id, s] of Object.entries(shots)) {
    assert.ok(fs.existsSync(path.join(GUIDE, "img", id + ".jpg")), `${id}.jpg is missing`);
    for (const m of s.marks) {
      const [x, y, w, h] = m.box;
      if (x < -2 || y < -2 || x + w > s.w + 2 || y + h > s.h + 2 || w <= 0 || h <= 0) bad.push(`${id}: ${JSON.stringify(m.box)} in ${s.w}x${s.h}`);
    }
  }
  assert.deepEqual(bad, []);
});

test("search knows every article", () => {
  const index = JSON.parse(fs.readFileSync(path.join(GUIDE, "search.json"), "utf8"));
  const slugs = new Set(index.map((a) => a.s));
  for (const p of pages) if (p !== "index.html") assert.ok(slugs.has(p.replace(/\.html$/, "")), `${p} is not in search.json`);
  for (const a of index) assert.ok(a.t && a.c && a.d && a.x, `${a.s} has an empty field`);
});

test("the site's menu links to the guide", () => {
  for (const f of ["index.html", "download.html", "support.html"]) {
    assert.match(fs.readFileSync(path.join(PUB, f), "utf8"), /href="guide\/"/, `${f} has no Guide link`);
  }
});
