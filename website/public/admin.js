(function () {
  var app = document.getElementById("app"), pw = sessionStorage.getItem("aurora-admin") || "", q = "", timer;
  function esc(s) { var d = document.createElement("div"); d.textContent = s == null ? "" : s; return d.innerHTML; }
  function date(ms) { return ms ? new Date(ms).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" }) : ""; }
  function ago(ms) {
    var m = Math.round((Date.now() - ms) / 60000);
    return m < 2 ? "just now" : m < 60 ? m + " min ago" : m < 2880 ? Math.round(m / 60) + " hours ago" : Math.round(m / 1440) + " days ago";
  }
  function api(method, path, body) {
    return fetch("/api/admin/" + path, { method: method, headers: { authorization: "Bearer " + pw, "content-type": "application/json" }, body: body ? JSON.stringify(body) : undefined })
      .then(function (r) { return r.json(); });
  }
  function login(msg) {
    app.innerHTML = '<div class="login"><img src="img/icon.svg" width="64" height="64" alt="" style="margin:0 auto 18px"><h1>Aurora Pass licences</h1>' +
      '<form class="dlg"><label for="pw">Admin password</label><input class="fld" id="pw" type="password" autocomplete="current-password" required>' +
      '<button class="btn pri wide" type="submit">Sign in</button><div class="msg bad">' + esc(msg || "") + '</div></form></div>';
    app.querySelector("form").onsubmit = function (e) { e.preventDefault(); pw = document.getElementById("pw").value; load(); };
    document.getElementById("pw").focus();
  }
  function tile(n, label) { return '<div class="tile"><b>' + n + '</b><span>' + label + '</span></div>'; }
  function row(l) {
    var exp = l.plan === "lifetime" ? "Never" : date(l.expires) + (l.state === "active" ? '<small>' + (l.cancelled || l.source !== "stripe" ? "ends then" : "renews") + '</small>' : "");
    var srv = l.server ? esc(l.server.name || "Unnamed server") + '<small>' + (l.server.version ? "v" + esc(l.server.version) + " · " : "") + "seen " + ago(l.server.seen) + '</small>' : '<span style="color:var(--dim)">Not in use</span>';
    var acts = (l.state === "revoked" ? '<button class="lnk" data-a="restore">Restore</button>' : '<button class="lnk red" data-a="revoke">Cancel</button>') +
      (l.server ? '<button class="lnk" data-a="release">Free up</button>' : "") +
      (l.plan !== "lifetime" ? '<button class="lnk" data-a="extend">+30 days</button>' : "") +
      (l.source === "manual" ? '<button class="lnk red" data-a="delete">Delete</button>' : "");
    return '<tr data-k="' + l.key + '"><td class="mono" title="Click to copy">' + l.key + '</td><td>' + (esc(l.email) || '<span style="color:var(--dim)">No e-mail</span>') +
      (l.note ? '<small>' + esc(l.note) + '</small>' : "") + '</td><td><span class="tag plan">' + l.plan + '</span><small>' + (l.source === "stripe" ? "Paid by card" : "Made by hand") + '</small></td>' +
      '<td><span class="tag ' + l.state + '">' + ({ active: "Active", expired: "Run out", revoked: "Cancelled" })[l.state] + '</span></td><td>' + exp + '</td><td>' + srv + '</td><td>' + date(l.created) + '</td><td class="acts">' + acts + '</td></tr>';
  }
  function draw(j) {
    var s = j.stats, keep = document.activeElement && document.activeElement.id === "q";
    app.innerHTML = '<div class="adm"><div class="head"><img src="img/icon.svg" width="46" height="46" alt=""><div><h1>Aurora Pass licences</h1><p>Every key, who has it and where it is running.</p></div>' +
      '<span class="sp"></span><button class="btn pri sm" id="new">New licence</button><button class="btn sec sm" id="out">Sign out</button></div>' +
      '<div class="tiles">' + tile(s.active, "Active passes") + tile(s.monthly, "Monthly") + tile(s.yearly, "Yearly") + tile(s.lifetime, "Lifetime") + tile(s.inUse, "Running on a server") + tile(s.expired + s.revoked, "Run out or cancelled") + '</div>' +
      '<div class="bar2"><input class="fld" id="q" placeholder="Search by e-mail, key or server name" value="' + esc(q) + '"></div>' +
      (j.licenses.length ? '<div class="tblw"><table class="tbl"><thead><tr><th>Key</th><th>Customer</th><th>Plan</th><th>Status</th><th>Paid until</th><th>Server</th><th>Made</th><th></th></tr></thead><tbody>' +
        j.licenses.map(row).join("") + '</tbody></table></div>' : '<div class="tbl empty">' + (q ? "Nothing matches that search." : "No licences yet. They appear here as people buy Aurora Pass.") + '</div>') +
      '</div><div class="ov" id="dlg"></div>';
    var qi = document.getElementById("q");
    if (keep) { qi.focus(); qi.setSelectionRange(q.length, q.length); }
    qi.oninput = function () { q = qi.value; clearTimeout(timer); timer = setTimeout(load, 250); };
    document.getElementById("out").onclick = function () { pw = ""; sessionStorage.removeItem("aurora-admin"); login(); };
    document.getElementById("new").onclick = create;
    app.querySelectorAll(".mono").forEach(function (td) {
      td.onclick = function () { navigator.clipboard.writeText(td.textContent).then(function () { var t = td.textContent; td.textContent = "Copied"; setTimeout(function () { td.textContent = t; }, 900); }); };
    });
    app.querySelectorAll("[data-a]").forEach(function (b) {
      b.onclick = function () {
        var a = b.dataset.a, k = b.closest("tr").dataset.k;
        var ask = { revoke: "Cancel this pass? The extras switch off on that server.", delete: "Delete this licence for good?" }[a];
        if (ask && !confirm(ask)) return;
        api("POST", "licenses/" + k, { action: a, days: 30 }).then(load);
      };
    });
  }
  function create() {
    var d = document.getElementById("dlg");
    d.innerHTML = '<form class="dlg"><button type="button" class="x" aria-label="Close">&times;</button><h3>New licence</h3><p>For a gift, a tester or someone who paid another way.</p>' +
      '<label for="ne">E-mail (optional)</label><input class="fld" id="ne" type="email" placeholder="name@example.com">' +
      '<label for="np">Plan</label><select class="fld" id="np"><option value="lifetime">Lifetime</option><option value="yearly">Yearly (one year)</option><option value="monthly">Monthly (one month)</option></select>' +
      '<label for="nn">Note (optional)</label><input class="fld" id="nn" placeholder="Why this key was made">' +
      '<button class="btn pri wide" type="submit">Make the key</button><div class="msg"></div></form>';
    d.classList.add("show");
    d.querySelector(".x").onclick = function () { d.classList.remove("show"); };
    d.querySelector("form").onsubmit = function (e) {
      e.preventDefault();
      api("POST", "licenses", { email: document.getElementById("ne").value, plan: document.getElementById("np").value, note: document.getElementById("nn").value }).then(function (j) {
        if (!j.ok) { d.querySelector(".msg").className = "msg bad"; d.querySelector(".msg").textContent = j.message; return; }
        d.querySelector("form").innerHTML = '<h3>Key made</h3><p>Send this to the customer.</p><div class="keybox" style="padding:22px;margin-top:20px"><div class="k" style="font-size:1.05rem;margin:0">' + j.license.key + '</div></div><button type="button" class="btn pri wide" id="done">Done</button>';
        document.getElementById("done").onclick = load;
      });
    };
    document.getElementById("ne").focus();
  }
  function load() {
    api("GET", "licenses?q=" + encodeURIComponent(q)).then(function (j) {
      if (!j.ok) { sessionStorage.removeItem("aurora-admin"); return login(j.message); }
      sessionStorage.setItem("aurora-admin", pw); draw(j);
    }).catch(function () { login("Could not reach the licence server."); });
  }
  if (pw) load(); else login();
})();
