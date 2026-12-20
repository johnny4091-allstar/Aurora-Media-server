(function () {
  var A = window.AURORA || { stripe: {}, prices: {}, repo: "" };
  var $ = function (s, r) { return (r || document).querySelector(s); };
  var $$ = function (s, r) { return Array.prototype.slice.call((r || document).querySelectorAll(s)); };

  // header
  var top = $(".top");
  function onScroll() { if (top) top.classList.toggle("scrolled", window.scrollY > 8); }
  window.addEventListener("scroll", onScroll, { passive: true }); onScroll();
  var menu = $(".menu"), nav = $(".nav");
  if (menu) menu.addEventListener("click", function () {
    var open = nav.classList.toggle("open");
    menu.setAttribute("aria-expanded", open ? "true" : "false");
  });

  // copy a command to the clipboard
  $$(".cp").forEach(function (b) {
    b.addEventListener("click", function () {
      var c = b.parentNode.querySelector("code"); if (!c || !navigator.clipboard) return;
      navigator.clipboard.writeText(c.textContent).then(function () {
        b.classList.add("done"); setTimeout(function () { b.classList.remove("done"); }, 1500);
      });
    });
  });

  // reveal on scroll
  var rv = $$(".rv");
  if ("IntersectionObserver" in window) {
    var io = new IntersectionObserver(function (es) {
      es.forEach(function (e) { if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); } });
    }, { rootMargin: "0px 0px -8% 0px" });
    rv.forEach(function (e) { io.observe(e); });
  } else rv.forEach(function (e) { e.classList.add("in"); });

  // latest version, shown next to the download buttons
  var vs = $$("[data-version]");
  if (vs.length && A.repo) {
    fetch("https://api.github.com/repos/" + A.repo + "/releases/latest")
      .then(function (r) { return r.ok ? r.json() : null; })
      .then(function (j) {
        if (!j || !j.tag_name) return;
        var d = new Date(j.published_at);
        var when = isNaN(d) ? "" : " · released " + d.toLocaleDateString(undefined, { year: "numeric", month: "long", day: "numeric" });
        vs.forEach(function (e) { e.textContent = "Version " + j.tag_name.replace(/^v/, "") + when; });
      }).catch(function () {});
  }

  // pricing: monthly / yearly / lifetime
  var plan = "yearly";
  var text = {
    monthly: { per: "/ month", note: "Pay month to month. Cancel whenever you like." },
    yearly: { per: "/ year", note: "Works out to about $2.08 a month. You save 30% compared with paying monthly." },
    lifetime: { per: "once", note: "Pay one time and keep Aurora Pass for good. No renewals." }
  };
  function showPlan(p) {
    plan = p;
    $$(".toggle button").forEach(function (b) {
      var on = b.dataset.plan === p;
      b.classList.toggle("on", on); b.setAttribute("aria-pressed", on ? "true" : "false");
    });
    var amt = $("#amt"), per = $("#per"), note = $("#pnote");
    if (amt) amt.textContent = "$" + A.prices[p];
    if (per) per.textContent = text[p].per;
    if (note) note.textContent = text[p].note;
    var buy = $("#buy");
    if (buy) buy.textContent = A.stripe[p] ? "Get Aurora Pass" : "Join the waiting list";
  }
  $$(".toggle button").forEach(function (b) { b.addEventListener("click", function () { showPlan(b.dataset.plan); }); });
  if ($(".toggle")) showPlan(plan);

  // checkout, or the waiting list until Stripe is connected
  var ov = $("#wait");
  function openWait() {
    if (!ov) return;
    $("#wplan").value = plan;
    ov.classList.add("show");
    var em = $("#wemail"); if (em) em.focus();
  }
  function closeWait() { if (ov) ov.classList.remove("show"); }
  $$("[data-buy]").forEach(function (b) {
    b.addEventListener("click", function (e) {
      e.preventDefault();
      var link = A.stripe[plan];
      if (link) window.location.href = link; else openWait();
    });
  });
  if (ov) {
    ov.addEventListener("click", function (e) { if (e.target === ov) closeWait(); });
    $(".x", ov).addEventListener("click", closeWait);
    document.addEventListener("keydown", function (e) { if (e.key === "Escape") closeWait(); });
    var form = $("form", ov), msg = $(".msg", ov);
    form.addEventListener("submit", function (e) {
      e.preventDefault();
      msg.className = "msg"; msg.textContent = "Adding you…";
      var body = new URLSearchParams(new FormData(form)).toString();
      fetch("/", { method: "POST", headers: { "Content-Type": "application/x-www-form-urlencoded" }, body: body })
        .then(function (r) {
          if (!r.ok) throw new Error();
          msg.className = "msg ok"; msg.textContent = "You're on the list. We'll e-mail you once, when Aurora Pass opens.";
          form.reset();
        })
        .catch(function () {
          msg.className = "msg bad"; msg.textContent = "That didn't go through. Please try again in a minute.";
        });
    });
  }
})();
