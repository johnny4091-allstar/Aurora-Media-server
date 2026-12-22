// The Aurora Guide: search, the "On this page" list, bigger pictures and "Did this help?".
(function () {
  var $ = function (s, r) { return (r || document).querySelector(s); };
  var $$ = function (s, r) { return Array.prototype.slice.call((r || document).querySelectorAll(s)); };
  var esc = function (s) { return String(s).replace(/[&<>"]/g, function (c) { return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]; }); };

  // ---------------------------------------------------------------- search
  var index = null, loading = null;
  function load() {
    if (index) return Promise.resolve(index);
    if (!loading) loading = fetch("search.json").then(function (r) { return r.json(); }).then(function (j) { index = j; return j; });
    return loading;
  }
  function words(q) { return q.toLowerCase().split(/[^a-z0-9]+/).filter(function (w) { return w.length > 1; }); }
  function find(q) {
    var ws = words(q); if (!ws.length) return [];
    return index.map(function (a) {
      var t = a.t.toLowerCase(), h = a.h.join(" ").toLowerCase(), d = a.d.toLowerCase(), x = a.x.toLowerCase(), sc = 0;
      for (var i = 0; i < ws.length; i++) {
        var w = ws[i], s = 0;
        if (t.indexOf(w) >= 0) s += 12;
        if (h.indexOf(w) >= 0) s += 5;
        if (d.indexOf(w) >= 0) s += 4;
        if (x.indexOf(w) >= 0) s += 1 + Math.min(3, x.split(w).length - 2);
        if (!s) return null; // every word must be somewhere
        sc += s;
      }
      return { a: a, s: sc };
    }).filter(Boolean).sort(function (p, q) { return q.s - p.s; }).slice(0, 8).map(function (r) { return r.a; });
  }
  function snippet(a, ws) {
    var x = a.x, lx = x.toLowerCase(), at = -1;
    for (var i = 0; i < ws.length && at < 0; i++) at = lx.indexOf(ws[i]);
    if (at < 0) return esc(a.d);
    var from = Math.max(0, at - 50), s = (from ? "…" : "") + x.slice(from, from + 150) + "…";
    var out = esc(s);
    ws.forEach(function (w) { out = out.replace(new RegExp("(" + w.replace(/[^a-z0-9]/g, "") + ")", "ig"), "<mark>$1</mark>"); });
    return out;
  }
  $$("[data-gsearch]").forEach(function (input) {
    var box = input.closest(".gsearch"), res = $(".gres", box), sel = -1;
    function show() {
      var q = input.value.trim();
      if (!q) { res.hidden = true; return; }
      load().then(function () {
        var found = find(q), ws = words(q); sel = -1;
        res.innerHTML = found.length ? found.map(function (a) {
          return '<a href="' + a.s + '.html"><small>' + esc(a.c) + "</small><b>" + esc(a.t) + "</b><span>" + snippet(a, ws) + "</span></a>";
        }).join("") : "<p>Nothing found for “" + esc(q) + "”. Try another word, such as “TV”, “subtitles” or “backup”.</p>";
        res.hidden = false;
      });
    }
    input.addEventListener("input", show);
    input.addEventListener("focus", function () { load(); if (input.value.trim()) show(); });
    input.addEventListener("keydown", function (e) {
      var links = $$("a", res);
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        if (!links.length) return;
        e.preventDefault();
        sel = (sel + (e.key === "ArrowDown" ? 1 : -1) + links.length) % links.length;
        links.forEach(function (l, i) { l.classList.toggle("on", i === sel); });
        links[sel].scrollIntoView({ block: "nearest" });
      } else if (e.key === "Enter") {
        var go = links[sel >= 0 ? sel : 0]; if (go) { e.preventDefault(); location.href = go.getAttribute("href"); }
      } else if (e.key === "Escape") { res.hidden = true; input.blur(); }
    });
    document.addEventListener("click", function (e) { if (!box.contains(e.target)) res.hidden = true; });
  });
  document.addEventListener("keydown", function (e) {
    if (e.key !== "/" || /input|textarea|select/i.test(document.activeElement.tagName)) return;
    var s = $("[data-gsearch]"); if (s) { e.preventDefault(); s.focus(); }
  });

  // ---------------------------------------------------------------- "On this page"
  var toc = $$(".gtoc a");
  if (toc.length && "IntersectionObserver" in window) {
    var parts = toc.map(function (a) { return document.getElementById(a.getAttribute("href").slice(1)); });
    var on = function () {
      var y = window.innerHeight * 0.3, cur = 0;
      parts.forEach(function (p, i) { if (p && p.getBoundingClientRect().top < y) cur = i; });
      toc.forEach(function (a, i) { a.classList.toggle("on", i === cur); });
    };
    window.addEventListener("scroll", on, { passive: true }); on();
  }

  // ---------------------------------------------------------------- pictures, bigger
  $$("figure.shot .zoom").forEach(function (b) {
    b.addEventListener("click", function () {
      var img = $("img", b), ov = document.createElement("div");
      ov.className = "glight"; ov.setAttribute("role", "dialog"); ov.setAttribute("aria-label", img.alt || "Picture");
      ov.style.setProperty("--ar", img.getAttribute("width") / img.getAttribute("height"));
      ov.innerHTML = '<div class="zoom">' + b.innerHTML + "</div>";
      var close = function () { ov.remove(); document.removeEventListener("keydown", key); b.focus(); };
      var key = function (e) { if (e.key === "Escape") close(); };
      ov.addEventListener("click", close); document.addEventListener("keydown", key);
      document.body.appendChild(ov);
    });
  });

  // ---------------------------------------------------------------- did this help?
  $$("[data-help]").forEach(function (h) {
    var pick = function (good) { $$("button", h).forEach(function (b) { b.disabled = true; }); $(good ? ".ok" : ".no", h).hidden = false; };
    $("[data-yes]", h).addEventListener("click", function () { pick(true); });
    $("[data-no]", h).addEventListener("click", function () { pick(false); });
  });
})();
