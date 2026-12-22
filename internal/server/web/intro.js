// The opening animation: a little robot writes "Aurora" with a laser while Aurora starts, with
// sounds made on the spot (no sound files). It plays each time Aurora opens; a person can choose
// only the first time after an update, or never, under My preferences, Playback, where "Play it
// now" shows it again. Otherwise, and on engines too old for it, the finished picture shows while
// Aurora starts. Any key, click or tap skips it. Written for old TV browsers too: no newer
// JavaScript.
//
// The Android app carries a copy of this (scripts/app-intro.py) and plays it as its own start
// screen, whatever the server's version: there it tells the app when it is done (AuroraIntro). The
// server's page inside such an app (AuroraIntro in its user agent) then shows only the logo.
(function () {
  var first = document.getElementById('splash');
  if (!first) return;
  var blank = first.cloneNode(true); // for "Play it now"
  var app = !!(window.auroraAppIntro && window.AuroraIntro); // the Android app's own start screen
  var appPlays = /\bAuroraIntro\//.test(navigator.userAgent); // the server's page, in an app that plays its own
  var get = function (k, d) { try { var v = JSON.parse(localStorage.getItem('aurora.' + k)); return v === null || v === undefined ? d : v; } catch (e) { return d; } };
  var put = function (k, v) { try { localStorage.setItem('aurora.' + k, JSON.stringify(v)); } catch (e) { } };
  // What the animation needs (Chrome 64 on). A TV's browser must also be a recent one (Chrome 84 on),
  // to spare older TV sets; the Android app's own copy plays on Android's web engine from 64 on.
  var modern = !!(window.CSS && CSS.supports && CSS.supports('transform-box', 'fill-box') && (document.getAnimations || window.auroraAppIntro));
  var calm = !!(window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches);
  // a phone's hint says tap; a TV's and a computer's say press
  var tv = /\b(Android TV|GoogleTV|AFT[A-Z]\w*|BRAVIA|SMART-TV|SmartTV|Tizen|Web0S|webOS|AuroraTV)\b/i.test(navigator.userAgent);
  var hint = first.querySelector('.sp-skip');
  if (hint && !tv && window.matchMedia && window.matchMedia('(pointer: coarse)').matches) hint.textContent = 'Tap to skip';

  // The animation is drawn on a 1280x720 stage, scaled so the word fits any screen, phone or TV.
  var fit = function () {
    var sp = document.getElementById('splash');
    if (sp) sp.style.setProperty('--k', String(Math.min(window.innerHeight / 720, window.innerWidth / 920)));
  };
  window.addEventListener('resize', fit);

  function run(sp, now) {
    fit();
    var d = document.documentElement, mode = get('intro', d.getAttribute('data-intro') || 'always'), ver = d.getAttribute('data-version') || '';
    var full = app ? modern : modern && (now || (!appPlays && !calm && (mode === 'always' || (mode === 'update' && get('introSeen', '') !== ver))));
    var S = window.auroraSplash = { full: full, ready: !!now, ended: !full, go: function () { } };
    if (!full) {
      sp.className = 'still';
      if (app) setTimeout(function () { AuroraIntro.done(); }, 1200); // the logo for a moment, then the app goes on
      return;
    }
    var started = false, timer = 0, audio = null;
    S.go = function () {
      if (started || S.ended) return;
      started = true;
      if (!app) put('introSeen', ver); // seen once it plays: a page loaded behind the app's start screen, or reloaded, does not count
      sp.className = 'play';
      if (app ? AuroraIntro.sound() : get('introSound', true)) audio = sounds();
      timer = setTimeout(end, 11200);
    };
    function end() {
      if (S.ended) return;
      S.ended = true;
      clearTimeout(timer);
      document.removeEventListener('keydown', skip, true);
      if (app) { try { AuroraIntro.done(); } catch (e) { } return; }
      // Aurora is ready behind it: away it goes. Not yet: the finished picture stays until it is.
      if (S.ready && window.hideSplash) window.hideSplash();
    }
    function skip(e) {
      if (e && e.type === 'keydown') { e.preventDefault(); e.stopImmediatePropagation(); }
      if (audio) audio.stop();
      sp.className = 'still';
      end();
    }
    document.addEventListener('keydown', skip, true);
    sp.addEventListener('click', skip);
    sp.addEventListener('touchstart', skip);
    // The Android app shows its own start screen first and says when it is gone; an older app
    // does not, so the animation starts by itself a moment later.
    if (!now && !app && /AuroraAndroid/.test(navigator.userAgent)) setTimeout(S.go, 4000);
    else S.go();
  }
  run(first, false);

  // "Play it now", from My preferences: the whole animation again, over the page.
  window.auroraIntro = function () {
    if (!modern) return false;
    var old = document.getElementById('splash');
    if (old) old.parentNode.removeChild(old);
    var sp = blank.cloneNode(true);
    document.body.appendChild(sp);
    run(sp, true);
    return true;
  };

  // ---- the sounds, in time with the animation (the times are its seconds) ----
  function sounds() {
    var AC = window.AudioContext || window.webkitAudioContext;
    if (!AC) return null;
    var ctx;
    try { ctx = new AC(); } catch (e) { return null; }
    if (ctx.state === 'suspended' && ctx.resume) ctx.resume(); // a browser may keep it silent until a tap
    var t0 = ctx.currentTime + 0.04, out = ctx.createGain();
    out.gain.value = 0.3;
    out.connect(ctx.destination);
    var env = function (g, at, peak, len) {
      g.gain.setValueAtTime(0.0001, at);
      g.gain.exponentialRampToValueAtTime(peak, at + 0.012);
      g.gain.exponentialRampToValueAtTime(0.0001, at + len);
    };
    var note = function (f, t, len, type, vol, f2) {
      var o = ctx.createOscillator(), g = ctx.createGain(), at = t0 + t;
      o.type = type; o.frequency.setValueAtTime(f, at);
      if (f2) o.frequency.exponentialRampToValueAtTime(f2, at + len);
      env(g, at, vol, len);
      o.connect(g); g.connect(out); o.start(at); o.stop(at + len + 0.05);
    };
    var noise = ctx.createBuffer(1, ctx.sampleRate, ctx.sampleRate), nd = noise.getChannelData(0);
    for (var i = 0; i < nd.length; i++) nd[i] = Math.random() * 2 - 1;
    var whoosh = function (t, len, f1, f2, vol) {
      var n = ctx.createBufferSource(), bp = ctx.createBiquadFilter(), g = ctx.createGain(), at = t0 + t;
      n.buffer = noise; n.loop = true;
      bp.type = 'bandpass'; bp.Q.value = 1.4;
      bp.frequency.setValueAtTime(f1, at); bp.frequency.exponentialRampToValueAtTime(f2, at + len);
      g.gain.setValueAtTime(0.0001, at); g.gain.exponentialRampToValueAtTime(vol, at + len * 0.4); g.gain.exponentialRampToValueAtTime(0.0001, at + len);
      n.connect(bp); bp.connect(g); g.connect(out); n.start(at); n.stop(at + len + 0.05);
    };
    var laser = function (t, len, f) { // a buzzing beam that wobbles a little
      var o = ctx.createOscillator(), lfo = ctx.createOscillator(), depth = ctx.createGain(), lp = ctx.createBiquadFilter(), g = ctx.createGain(), at = t0 + t;
      o.type = 'sawtooth'; o.frequency.setValueAtTime(f, at);
      lfo.frequency.value = 26; depth.gain.value = f * 0.03;
      lfo.connect(depth); depth.connect(o.frequency);
      lp.type = 'lowpass'; lp.frequency.value = 2600;
      g.gain.setValueAtTime(0.0001, at); g.gain.exponentialRampToValueAtTime(0.05, at + 0.03);
      g.gain.setValueAtTime(0.05, at + len - 0.05); g.gain.exponentialRampToValueAtTime(0.0001, at + len);
      o.connect(lp); lp.connect(g); g.connect(out);
      o.start(at); lfo.start(at); o.stop(at + len + 0.05); lfo.stop(at + len + 0.05);
    };
    var DO = [523.25, 587.33, 659.25, 783.99, 880, 1046.5]; // do re mi so la do: one for each letter
    whoosh(0.3, 0.9, 300, 1600, 0.16);                             // the robot flies in
    for (var k = 0; k < 6; k++) {
      var s = 1.7 + 0.55 * k;
      note(DO[k], s, 0.13, 'triangle', 0.22);                     // "do"
      laser(s + 0.02, 0.46, 1250 + k * 70);                      // the laser draws the letter
      note(DO[k] * 2, s + 0.53, 0.35, 'sine', 0.07);              // it fills in
    }
    whoosh(5.15, 0.45, 900, 300, 0.1);                            // down under the word
    note(700, 5.6, 0.9, 'sine', 0.05, 1400);                      // MEDIA SERVER slides in
    whoosh(6.55, 0.8, 300, 1200, 0.08);                           // up and over the top
    var CH = [1046.5, 1174.66, 1318.51, 1567.98, 1760, 2093];
    for (var c = 0; c < 6; c++) note(CH[c], 7.75 + 0.13 * c, 0.5, 'sine', 0.08); // the colours sweep through
    note(880, 9.1, 0.12, 'square', 0.035, 1320);                  // a happy beep-boop as it waves
    note(1320, 9.26, 0.14, 'square', 0.035, 990);
    note(990, 9.55, 0.16, 'square', 0.03, 1480);
    whoosh(10.25, 0.7, 500, 2400, 0.16);                          // and off it flies
    note(400, 10.25, 0.5, 'sine', 0.04, 1200);
    return {
      stop: function () {
        try { out.gain.setTargetAtTime(0.0001, ctx.currentTime, 0.04); } catch (e) { }
        setTimeout(function () { try { ctx.close(); } catch (e) { } }, 400);
      }
    };
  }
})();
