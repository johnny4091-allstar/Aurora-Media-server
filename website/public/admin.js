(function () {
  var app = document.getElementById("app"), pw = sessionStorage.getItem("aurora-admin") || "", q = "", timer;
  var tab = sessionStorage.getItem("aurora-admin-tab") || "licences";
  var REPO = "johnny4091-allstar/Aurora-Media-server";
  function head(title, sub, extra) {
    return '<div class="head"><img src="img/icon.svg" width="46" height="46" alt=""><div><h1>' + title + '</h1><p>' + sub + '</p></div>' +
      '<span class="sp"></span>' + (extra || "") + '<button class="btn sec sm" id="out">Sign out</button></div>' +
      '<div class="tabs" role="tablist"><button data-tab="licences" class="' + (tab === "licences" ? "on" : "") + '">Aurora Pass licences</button>' +
      '<button data-tab="updates" class="' + (tab === "updates" ? "on" : "") + '">Updates</button></div>';
  }
  function wire() {
    document.getElementById("out").onclick = function () { pw = ""; sessionStorage.removeItem("aurora-admin"); login(); };
    app.querySelectorAll("[data-tab]").forEach(function (b) {
      b.onclick = function () { tab = b.dataset.tab; sessionStorage.setItem("aurora-admin-tab", tab); load(); };
    });
  }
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
    app.innerHTML = '<div class="login"><img src="img/icon.svg" width="64" height="64" alt="" style="margin:0 auto 18px"><h1>Aurora admin</h1>' +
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
    app.innerHTML = '<div class="adm">' + head("Aurora Pass licences", "Every key, who has it and where it is running.", '<button class="btn pri sm" id="new">New licence</button>') +
      '<div class="tiles">' + tile(s.active, "Active passes") + tile(s.monthly, "Monthly") + tile(s.yearly, "Yearly") + tile(s.lifetime, "Lifetime") + tile(s.inUse, "Running on a server") + tile(s.expired + s.revoked, "Run out or cancelled") + '</div>' +
      '<div class="bar2"><input class="fld" id="q" placeholder="Search by e-mail, key or server name" value="' + esc(q) + '"></div>' +
      (j.licenses.length ? '<div class="tblw"><table class="tbl"><thead><tr><th>Key</th><th>Customer</th><th>Plan</th><th>Status</th><th>Paid until</th><th>Server</th><th>Made</th><th></th></tr></thead><tbody>' +
        j.licenses.map(row).join("") + '</tbody></table></div>' : '<div class="tbl empty">' + (q ? "Nothing matches that search." : "No licences yet. They appear here as people buy Aurora Pass.") + '</div>') +
      '</div><div class="ov" id="dlg"></div>';
    var qi = document.getElementById("q");
    if (keep) { qi.focus(); qi.setSelectionRange(q.length, q.length); }
    qi.oninput = function () { q = qi.value; clearTimeout(timer); timer = setTimeout(load, 250); };
    wire();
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
  // ---------------------------------------------------------------- updates
  var APPS = [["server", "Windows server", "Aurora Media Server on people's PCs. It asks every 6 hours."],
              ["android", "Android app", "Phones, tablets and Android TV. It asks when it starts, at most twice a day."],
              ["requests", "Aurora Requests", "The separate request server. It asks every 6 hours."]];
  var releases = null;
  function getReleases() {
    if (releases) return Promise.resolve(releases);
    return fetch("https://api.github.com/repos/" + REPO + "/releases?per_page=40").then(function (r) { return r.ok ? r.json() : []; })
      .then(function (l) { releases = (l || []).filter(function (x) { return !x.draft && !x.prerelease; }).map(function (x) { return x.tag_name.replace(/^v/, ""); }); return releases; })
      .catch(function () { releases = []; return releases; });
  }
  function modeText(r) {
    if (r.mode === "paused") return '<span class="tag revoked">Paused</span>';
    if (r.mode === "hold") return '<span class="tag expired">Held at ' + esc(r.version) + '</span>';
    return '<span class="tag active">Newest release</span>';
  }
  function verOpts(list, cur, none) {
    var have = list.indexOf(cur) >= 0 || !cur ? list : [cur].concat(list);
    return (none ? '<option value="">' + none + '</option>' : "") + have.map(function (v) { return '<option value="' + esc(v) + '"' + (v === cur ? " selected" : "") + '>' + esc(v) + '</option>'; }).join("");
  }
  function ucard(a, r, st, list) {
    var id = a[0], max = Math.max.apply(null, st.versions.map(function (v) { return v.n; }).concat([1]));
    var bars = st.versions.length ? st.versions.slice(0, 8).map(function (v) {
      return '<div class="vb"><span>' + esc(v.v) + '</span><i><b style="width:' + Math.max(3, v.n / max * 100) + '%"></b></i><em>' + v.n + '</em></div>';
    }).join("") : '<p class="dimp">No installs have checked in yet. They appear here once people run a version with the update controller (1.0.21 or newer).</p>';
    var latest = list[0] ? " (now " + esc(list[0]) + ")" : "";
    return '<section class="ucard" data-app="' + id + '"><div class="uh"><div><h2>' + a[1] + '</h2><p>' + a[2] + '</p></div>' + modeText(r) + '</div>' +
      '<div class="ugrid"><form class="uform">' +
      '<label class="cap">What installs are offered</label>' +
      '<label class="opt"><input type="radio" name="m-' + id + '" value="latest"' + (r.mode === "latest" ? " checked" : "") + '><span><b>The newest release' + latest + '</b><small>Every new version you publish goes out by itself.</small></span></label>' +
      '<label class="opt"><input type="radio" name="m-' + id + '" value="hold"' + (r.mode === "hold" ? " checked" : "") + '><span><b>Stay on one version</b><small>Nothing newer is offered until you change this. Installs already newer keep theirs.</small>' +
      '<select class="fld uver">' + verOpts(list, r.version || list[0] || "", list.length ? "" : "Type it below") + '</select></span></label>' +
      '<label class="opt"><input type="radio" name="m-' + id + '" value="paused"' + (r.mode === "paused" ? " checked" : "") + '><span><b>Pause all updates</b><small>For when a release has a problem. Nobody is offered anything.</small></span></label>' +
      '<label class="cap">Release to</label><div class="roll"><input type="range" class="urol" min="0" max="100" step="5" value="' + r.rollout + '"><b class="urolv">' + r.rollout + '%</b></div>' +
      '<p class="dimp">Of installs. Start small, raise it when nothing goes wrong: installs that already got it keep it.</p>' +
      '<label class="cap">Required update</label><select class="fld umin">' + verOpts(list, r.minimum, "Not required") + '</select>' +
      '<p class="dimp">Everyone on an older version than this gets it, whatever the rollout. The server installs it by itself; the app cannot skip it.</p>' +
      '<label class="cap">Message shown with the update (optional)</label><input class="fld umsg" maxlength="300" placeholder="For example: Fixes subtitles on Android TV" value="' + esc(r.message) + '">' +
      '<div class="urow"><button class="btn pri sm" type="submit">Save</button><span class="msg"></span></div></form>' +
      '<div class="ustats"><div class="un"><b>' + st.installs + '</b><span>installs in the last 30 days</span></div><div class="un"><b>' + st.week + '</b><span>in the last 7 days</span></div>' +
      '<label class="cap">Versions in use</label>' + bars + '</div></div></section>';
  }
  function drawUpdates(j, list) {
    app.innerHTML = '<div class="adm">' + head("Updates", "Decide which version the Aurora server, the Android app and Aurora Requests install, and when.") +
      APPS.map(function (a) { return ucard(a, j.policy[a[0]], j.stats[a[0]], list); }).join("") +
      '<p class="dimp">' + (j.updated ? "Last changed " + ago(j.updated) + ". " : "") + 'Changes reach servers within 6 hours and the app the next time it starts. If this website cannot be reached, installs follow the newest release.</p></div>';
    wire();
    app.querySelectorAll(".ucard").forEach(function (c) {
      var rol = c.querySelector(".urol");
      rol.oninput = function () { c.querySelector(".urolv").textContent = rol.value + "%"; };
      c.querySelector("form").onsubmit = function (e) {
        e.preventDefault();
        var m = c.querySelector("input[type=radio]:checked").value, msg = c.querySelector(".msg");
        var rule = { mode: m, version: c.querySelector(".uver").value, rollout: +rol.value, minimum: c.querySelector(".umin").value, message: c.querySelector(".umsg").value };
        if (m === "paused" && !confirm("Pause all updates for the " + c.querySelector("h2").textContent + "?")) return;
        msg.className = "msg"; msg.textContent = "Saving…";
        api("POST", "updates", { app: c.dataset.app, rule: rule }).then(function (r) {
          if (!r.ok) { msg.className = "msg bad"; msg.textContent = r.message; return; }
          msg.className = "msg ok"; msg.textContent = "Saved";
          c.querySelector(".uh .tag").outerHTML = modeText(r.rule);
        });
      };
    });
  }
  function load() {
    if (tab === "updates") {
      Promise.all([api("GET", "updates"), getReleases()]).then(function (x) {
        if (!x[0].ok) { sessionStorage.removeItem("aurora-admin"); return login(x[0].message); }
        sessionStorage.setItem("aurora-admin", pw); drawUpdates(x[0], x[1]);
      }).catch(function () { login("Could not reach the website's server."); });
      return;
    }
    api("GET", "licenses?q=" + encodeURIComponent(q)).then(function (j) {
      if (!j.ok) { sessionStorage.removeItem("aurora-admin"); return login(j.message); }
      sessionStorage.setItem("aurora-admin", pw); draw(j);
    }).catch(function () { login("Could not reach the licence server."); });
  }
  if (pw) load(); else login();
})();
