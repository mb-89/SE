// A link to a part or a row opens what holds it: a folded part hides its rows.
(function () {
  function show() {
    var id = location.hash.slice(1);
    try { id = decodeURIComponent(id); } catch (e) { return; }
    var at = id && document.getElementById(id);
    if (!at) return;
    for (var p = at; p; p = p.parentElement) if (p.tagName === 'DETAILS') p.open = true;
    at.scrollIntoView();
  }
  document.addEventListener('click', function (e) {
    var a = e.target.closest && e.target.closest('a[href^="#"]');
    if (a && a.getAttribute('href') === location.hash) show();
  });
  addEventListener('hashchange', show);
  show();
})();
