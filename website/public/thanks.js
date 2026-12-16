(function () {
  var box = document.getElementById("thanks");
  var id = new URLSearchParams(location.search).get("session_id") || "";
  var tries = 0;
  function esc(s) { var d = document.createElement("div"); d.textContent = s; return d.innerHTML; }
  function date(ms) { return new Date(ms).toLocaleDateString(undefined, { year: "numeric", month: "long", day: "numeric" }); }
  function show(j) {
    var l = j.license, plan = { monthly: "Monthly", yearly: "Yearly", lifetime: "Lifetime" }[l.plan];
    var when = l.plan === "lifetime" ? "Yours for good, with no renewals." : (l.renews ? "Renews on " : "Runs until ") + date(l.expires) + ".";
    box.innerHTML = '<span class="eyebrow">Thank you</span><h1>Welcome to <span class="grad">Aurora Pass</span></h1>' +
      '<p class="lead">Here is your key. Keep it somewhere safe; you will need it again if you move Aurora to a new computer.</p>' +
      '<div class="keybox"><div class="lbl">Your Aurora Pass key</div><div class="k" id="key">' + esc(j.key) + '</div>' +
      '<button class="btn pri" id="copy">Copy key</button>' +
      '<div class="meta">' + plan + " pass" + (j.email ? " for " + esc(j.email) : "") + ". " + when + '</div></div>' +
      '<div class="steps" style="text-align:left;margin-top:44px"><div class="card"><h3>Open Aurora</h3><p>On any device, sign in to your server as the admin.</p></div>' +
      '<div class="card"><h3>Go to Settings</h3><p>Choose "Aurora Pass" in the settings menu.</p></div>' +
      '<div class="card"><h3>Paste your key</h3><p>Press "Activate". The extras switch on straight away.</p></div></div>';
    document.getElementById("copy").onclick = function () {
      var b = this;
      navigator.clipboard.writeText(j.key).then(function () { b.textContent = "Copied"; setTimeout(function () { b.textContent = "Copy key"; }, 2000); });
    };
  }
  function sorry(h, p) {
    box.innerHTML = '<h1>' + h + '</h1><p class="lead">' + p + '</p><div class="cta"><a class="btn sec" href="support.html">Get help</a></div>';
  }
  function ask() {
    fetch("/api/license/claim?session_id=" + encodeURIComponent(id)).then(function (r) { return r.json(); }).then(function (j) {
      if (j.ok) return show(j);
      if (++tries < 20) return setTimeout(ask, 2000);
      sorry("Still working on it", "Your payment went through, but your key is taking longer than usual. Refresh this page in a minute. If it still is not here, contact support and we will sort it out.");
    }).catch(function () { if (++tries < 20) setTimeout(ask, 2000); else sorry("We could not reach the server", "Check your connection and refresh this page."); });
  }
  if (!id) sorry("Nothing to show here", "This page shows your key right after you buy Aurora Pass.");
  else ask();
})();
