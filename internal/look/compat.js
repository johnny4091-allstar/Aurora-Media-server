// Older browser engines, as many TVs have (Android TV and Fire TV browsers that are not updated):
// what the styles use that such an engine does not understand is put right here. On an up-to-date
// browser this does nothing.
(function () {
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
  if (!hasRatio && window.ResizeObserver) {
    var RATIOS = [ // height ÷ width; the first that matches wins
      ['.card.w .thumb', 9 / 16], ['.card.sq .thumb, .album .thumb', 1], ['.thumb', 3 / 2],
      ['.hero .pic.w', 9 / 16], ['.hero .pic, .tp .pic, .pface, .rqbox .top .pp, .rqrow .pp', 3 / 2],
      ['.eplist .et, .ep .still, .trailer, .rqlogo, #castpanel img', 9 / 16], ['.rqtile', 8 / 16], ['.face', 1]];
    var ro = new ResizeObserver(function (es) {
      es.forEach(function (e) { var el = e.target; el.style.height = Math.round(el.getBoundingClientRect().width * el.__ratio) + 'px'; });
    });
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
