// Older browser engines, as many TVs have (Android TV and Fire TV browsers that are not updated):
// what the styles use that such an engine does not understand is put right here. On an up-to-date
// browser this does nothing.
(function () {
  // Two newer list and object helpers the interface uses (Chrome 69 and 73).
  if (!Array.prototype.flatMap) Object.defineProperty(Array.prototype, 'flatMap', { configurable: true, writable: true, value: function (f, t) {
    var out = []; for (var i = 0; i < this.length; i++) { var v = f.call(t, this[i], i, this); if (Array.isArray(v)) out.push.apply(out, v); else out.push(v); } return out;
  } });
  if (!Object.fromEntries) Object.fromEntries = function (it) { var o = {}; Array.from(it, function (e) { o[e[0]] = e[1]; }); return o; };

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
