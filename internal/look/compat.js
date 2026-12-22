// Older browser engines, as many TVs have (Android TV and Fire TV browsers that are not updated):
// what the styles use that such an engine does not understand is put right here. On an up-to-date
// browser this does nothing.
(function () {
  // Newer list, text and page helpers the interface uses, for engines that lack them.
  if (!Array.prototype.flatMap) Object.defineProperty(Array.prototype, 'flatMap', { configurable: true, writable: true, value: function (f, t) {
    var out = []; for (var i = 0; i < this.length; i++) { var v = f.call(t, this[i], i, this); if (Array.isArray(v)) out.push.apply(out, v); else out.push(v); } return out;
  } });
  if (!Object.fromEntries) Object.fromEntries = function (it) { var o = {}; Array.from(it, function (e) { o[e[0]] = e[1]; }); return o; };
  var def = function (o, name, f) { if (o && !o[name]) Object.defineProperty(o, name, { configurable: true, writable: true, value: f }); };
  // Filling numbers out to two digits ("1:05"), Chrome 57.
  var pad = function (s, n, f, start) {
    s = String(s); f = f === undefined ? ' ' : String(f); if (s.length >= n || !f) return s;
    var fill = ''; while (fill.length < n - s.length) fill += f; fill = fill.slice(0, n - s.length);
    return start ? fill + s : s + fill;
  };
  def(String.prototype, 'padStart', function (n, f) { return pad(this, n, f, true); });
  def(String.prototype, 'padEnd', function (n, f) { return pad(this, n, f, false); });
  def(Array.prototype, 'flat', function (d) {
    d = d === undefined ? 1 : d; var out = [];
    (function add(a, d) { for (var i = 0; i < a.length; i++) { if (Array.isArray(a[i]) && d > 0) add(a[i], d - 1); else out.push(a[i]); } })(this, d);
    return out;
  });
  def(Object, 'entries', function (o) { return Object.keys(o).map(function (k) { return [k, o[k]]; }); });
  def(Object, 'values', function (o) { return Object.keys(o).map(function (k) { return o[k]; }); });
  if (window.Promise) def(Promise.prototype, 'finally', function (f) {
    return this.then(function (v) { return Promise.resolve(f()).then(function () { return v; }); },
      function (e) { return Promise.resolve(f()).then(function () { throw e; }); });
  });
  if (window.NodeList) def(NodeList.prototype, 'forEach', Array.prototype.forEach);
  // Building the page: append, before, after, replaceWith (Chrome 54).
  var nodes = function (args) {
    var f = document.createDocumentFragment();
    Array.prototype.forEach.call(args, function (n) { f.appendChild(n instanceof Node ? n : document.createTextNode(String(n))); });
    return f;
  };
  [Element.prototype, DocumentFragment.prototype, Document.prototype].forEach(function (p) {
    def(p, 'append', function () { this.appendChild(nodes(arguments)); });
    def(p, 'prepend', function () { this.insertBefore(nodes(arguments), this.firstChild); });
  });
  [Element.prototype, CharacterData.prototype].forEach(function (p) {
    def(p, 'before', function () { if (this.parentNode) this.parentNode.insertBefore(nodes(arguments), this); });
    def(p, 'after', function () { if (this.parentNode) this.parentNode.insertBefore(nodes(arguments), this.nextSibling); });
    def(p, 'replaceWith', function () { if (this.parentNode) this.parentNode.replaceChild(nodes(arguments), this); });
  });
  if (!('isConnected' in Node.prototype)) Object.defineProperty(Node.prototype, 'isConnected', { configurable: true, get: function () { return document.documentElement.contains(this); } });
  // Scrolling a row or the page by an amount (Chrome 61): rows scroll with the arrows beside them.
  var scrollFn = function (by) {
    return function (a, b) {
      var x = a, y = b;
      if (a && typeof a === 'object') { x = a.left; y = a.top; }
      if (by) { this.scrollLeft += +x || 0; this.scrollTop += +y || 0; return; }
      if (x !== undefined && !isNaN(x)) this.scrollLeft = +x;
      if (y !== undefined && !isNaN(y)) this.scrollTop = +y;
    };
  };
  def(Element.prototype, 'scrollBy', scrollFn(true));
  def(Element.prototype, 'scrollTo', scrollFn(false));
  def(Element.prototype, 'scroll', Element.prototype.scrollTo);
  try { window.scrollBy({ top: 0 }); } catch (e) {
    ['scrollTo', 'scrollBy', 'scroll'].forEach(function (name) {
      var orig = window[name]; if (!orig) return;
      window[name] = function (a, b) {
        if (a && typeof a === 'object') return orig.call(window, a.left === undefined ? (name === 'scrollBy' ? 0 : pageXOffset) : a.left, a.top === undefined ? (name === 'scrollBy' ? 0 : pageYOffset) : a.top);
        return orig.call(window, a, b);
      };
    });
  }
  // Listeners that run once (Chrome 55): without this, an older engine runs them every time.
  var onceOK = false;
  try { var probe = Object.defineProperty({}, 'once', { get: function () { onceOK = true; return false; } }); window.addEventListener('aurora-probe', null, probe); window.removeEventListener('aurora-probe', null, probe); } catch (e) { }
  if (!onceOK && window.EventTarget) {
    var add = EventTarget.prototype.addEventListener, rem = EventTarget.prototype.removeEventListener;
    EventTarget.prototype.addEventListener = function (type, f, o) {
      if (!f || !o || typeof o !== 'object' || !o.once) return add.call(this, type, f, o);
      var self = this, cap = !!o.capture;
      var w = function (e) { rem.call(self, type, w, cap); return typeof f === 'function' ? f.call(this, e) : f.handleEvent(e); };
      return add.call(this, type, w, cap);
    };
  }

  var hasFocusVisible = false, hasRatio = false;
  try { hasFocusVisible = CSS.supports('selector(:focus-visible)'); } catch (e) { }
  try { hasRatio = CSS.supports('aspect-ratio', '1'); } catch (e) { }
  if (hasFocusVisible && hasRatio) return;
  document.documentElement.className += ' oldengine';

  // The highlight that shows where the remote is: an engine without :focus-visible drops every
  // rule that names it, so a copy of the styles says :focus instead.
  if (!hasFocusVisible) {
    var links = document.querySelectorAll('link[rel=stylesheet]');
    Array.prototype.forEach.call(links, function (l) {
      var x = new XMLHttpRequest();
      x.open('GET', l.href);
      x.onload = function () {
        if (x.status !== 200) return;
        var st = document.createElement('style');
        st.textContent = x.responseText.replace(/:focus-visible/g, ':focus');
        l.parentNode.insertBefore(st, l.nextSibling);
      };
      x.send();
    });
  }

  // Posters and pictures take their height from their width (aspect-ratio). Without it they
  // collapse to nothing, and the remote cannot land on them; so their height is set here.
  if (!hasRatio) {
    var RATIOS = [ // height ÷ width; the first that matches wins
      ['.card.w .thumb', 9 / 16], ['.card.sq .thumb, .album .thumb', 1], ['.thumb', 3 / 2],
      ['.hero .pic.w', 9 / 16], ['.hero .pic, .tp .pic, .pface, .rqbox .top .pp, .rqrow .pp', 3 / 2],
      ['.eplist .et, .ep .still, .trailer, .rqlogo, #castpanel img', 9 / 16], ['.rqtile', 8 / 16], ['.face', 1]];
    var size = function (el) { el.style.height = Math.round(el.getBoundingClientRect().width * el.__ratio) + 'px'; };
    // engines older still (before Chrome 64) cannot watch a size: sizes are set again when the window changes
    var sized = [], ro = window.ResizeObserver ? new ResizeObserver(function (es) { es.forEach(function (e) { size(e.target); }); })
      : { observe: function (el) { sized.push(el); size(el); } };
    if (!window.ResizeObserver) window.addEventListener('resize', function () { sized = sized.filter(function (el) { return el.isConnected !== false && document.contains(el); }); sized.forEach(size); });
    var pending = false;
    var apply = function () {
      pending = false;
      RATIOS.forEach(function (r) {
        Array.prototype.forEach.call(document.querySelectorAll(r[0]), function (el) {
          if (el.__ratio) return;
          el.__ratio = r[1]; ro.observe(el);
        });
      });
    };
    var soon = function () { if (!pending) { pending = true; requestAnimationFrame(apply); } };
    new MutationObserver(soon).observe(document.documentElement, { childList: true, subtree: true });
    soon();
  }
})();
