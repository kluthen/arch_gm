/* arch_gm specimens: the review toolbar. Review material only.
   - Projection: sets data-display="projection" on <html>, as the game's
     own toggle does (ui_common.css §1.13).
   - Reduced motion: sets data-motion="reduced" on <html>; specimens.css
     mirrors ui_common.css §7 under it, and pages stop their dots.
   - Replay: re-runs the entering and attention animations on the page.
   Choices are kept across pages (localStorage, or the URL's ?display= and
   ?motion= when storage is unavailable from disk) and passed to framed
   windows (<iframe data-spec-frame>) through their URL.              */
(function () {
  var root = document.documentElement;
  var params = new URLSearchParams(location.search);
  function load(key) {
    if (params.has(key)) return params.get(key);
    try { return localStorage.getItem("archgm-spec-" + key); } catch (e) { return null; }
  }
  function save(key, value) {
    try { localStorage.setItem("archgm-spec-" + key, value); } catch (e) { /* from disk without storage */ }
  }
  function apply() {
    var display = load("display") === "projection";
    var reduced = load("motion") === "reduced";
    if (display) root.setAttribute("data-display", "projection"); else root.removeAttribute("data-display");
    if (reduced) root.setAttribute("data-motion", "reduced"); else root.removeAttribute("data-motion");
    document.querySelectorAll("[data-spec-toggle]").forEach(function (b) {
      var on = b.getAttribute("data-spec-toggle") === "display" ? display : reduced;
      b.setAttribute("aria-pressed", on ? "true" : "false");
    });
    document.querySelectorAll("iframe[data-spec-frame]").forEach(function (f) {
      var base = f.getAttribute("data-spec-frame");
      var src = base + "?display=" + (display ? "projection" : "default") + "&motion=" + (reduced ? "reduced" : "full");
      if (f.getAttribute("src") !== src) f.setAttribute("src", src);
    });
    document.querySelectorAll("a[data-spec-carry]").forEach(function (a) {
      var base = a.getAttribute("href").split("?")[0];
      a.setAttribute("href", base + "?display=" + (display ? "projection" : "default") + "&motion=" + (reduced ? "reduced" : "full"));
    });
    document.dispatchEvent(new CustomEvent("spec-change", { detail: { projection: display, reduced: reduced } }));
  }
  function toggle(key, onValue, offValue) {
    var next = load(key) === onValue ? offValue : onValue;
    params.set(key, next);
    save(key, next);
    apply();
  }
  function replay() {
    document.querySelectorAll("[data-new='true']").forEach(function (el) {
      el.setAttribute("data-new", "false");
      void el.getBoundingClientRect();
      el.setAttribute("data-new", "true");
    });
  }
  function toolbar() {
    var bar = document.getElementById("spec-toolbar");
    if (!bar) return;
    bar.classList.add("spec-toolbar");
    bar.innerHTML =
      '<button type="button" class="btn btn-sm" data-spec-toggle="display">Projection mode</button>' +
      '<button type="button" class="btn btn-sm" data-spec-toggle="motion">Reduced motion</button>' +
      '<button type="button" class="btn btn-sm" data-spec-replay>Replay animations</button>';
    bar.querySelector('[data-spec-toggle="display"]').addEventListener("click", function () { toggle("display", "projection", "default"); });
    bar.querySelector('[data-spec-toggle="motion"]').addEventListener("click", function () { toggle("motion", "reduced", "full"); });
    bar.querySelector("[data-spec-replay]").addEventListener("click", replay);
  }
  document.addEventListener("DOMContentLoaded", function () { toolbar(); apply(); });
  window.archgmSpec = { apply: apply, replay: replay,
    reduced: function () { return root.getAttribute("data-motion") === "reduced" || matchMedia("(prefers-reduced-motion: reduce)").matches; } };
})();
