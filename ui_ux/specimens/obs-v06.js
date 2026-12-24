/* arch_gm specimens, v0.6: builders for the observability components,
   drawn with ../ui_common.css's classes. REVIEW MATERIAL, NOT DESIGN
   SOURCE: where this disagrees with a handoff, the handoff is right.
   Every value, product and price is illustrative.                    */
(function () {
  "use strict";
  var NS = "http://www.w3.org/2000/svg", uid = 0;
  function btn(t, c, more) { return '<button type="button" class="btn ' + (c || "") + '"' + (more ? " " + more : "") + ">" + t + "</button>"; }
  function term(w) { return '<button type="button" class="term" aria-expanded="false">' + w + "</button>"; }
  function seg(label, opts, on, cls) {
    return '<div class="seg-control view-switch ' + (cls || "") + '" role="group" aria-label="' + label + '">' + opts.map(function (o) { return '<button type="button" class="seg-option" aria-pressed="' + (o.replace(/<.*/, "") === on) + '">' + o + "</button>"; }).join("") + "</div>";
  }
  function fig(state, text, o) {
    o = o || {};
    var w = { stopped: "■ stopped", waiting: "○ no reading yet", idle: "– no requests", unmonitored: "⊘ not monitored" }[state] || text;
    if (o.suffix) w += o.suffix;
    return '<span class="figure"' + (state ? ' data-state="' + state + '"' : "") + (o.alert ? ' data-alert="true"' : "") + (o.stale ? ' data-stale="true"' : "") + ">" + (o.stale ? "last known " : "") + w + "</span>";
  }

  /* ---- Charts ---- */
  function chart(o) { return '<svg class="chart" role="img" aria-label="' + (o.name || "Graph") + '" data-chart=\'' + JSON.stringify(o).replace(/'/g, "") + "'></svg>"; }
  function series(o) {
    var out = [], s = o.seed || 1, n = 144, v = 0;
    for (var i = 0; i < n; i++) {
      s = (s * 16807) % 2147483647; var r = s / 2147483647 - 0.5; v = v * 0.86 + r * (o.noise == null ? 10 : o.noise);
      var day = Math.max(0, Math.sin((i / n) * Math.PI * 2 - 1.2)), x = o.base + day * (o.day || 0) + v;
      if (o.flat) x = o.base + (o.rise || 0) * i / n;
      if (o.spike && i / n > o.spike) x += (o.spikeBy || 30) * Math.min(1, (i / n - o.spike) * 14);
      out.push(Math.max(0, Math.min(o.max || 100, x)));
    }
    return out;
  }
  function draw(svg) {
    var o = JSON.parse(svg.getAttribute("data-chart")), W = svg.clientWidth, H = svg.clientHeight;
    if (!W) return;
    svg.innerHTML = ""; svg.setAttribute("viewBox", "0 0 " + W + " " + H);
    function el(n, a, t) { var e = document.createElementNS(NS, n); for (var k in a) e.setAttribute(k, a[k]); if (t != null) e.textContent = t; svg.appendChild(e); return e; }
    var fs = parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--text-xs")), ax = !o.small;
    var L = ax ? Math.max(4, String(o.max || 100).length + (o.unit || "").length + 1) * fs * 0.62 + 4 : 0, B = ax ? fs + 6 : 0, T = ax ? 4 : 1, pw = W - L - 1, ph = H - B - T, max = o.max || 100, id = "h6" + (++uid);
    function X(f) { return L + f * pw; } function Y(v) { return T + ph - v / max * ph; }
    el("rect", { "class": "chart-plot", x: L, y: T, width: pw, height: ph });
    if (ax) [0, max / 2, max].forEach(function (v, i) {
      el("line", { "class": "chart-gridline", x1: L, x2: L + pw, y1: Y(v), y2: Y(v) });
      if (i !== 1 || ph > 50) el("text", { "class": "chart-axis-label", x: L - 4, y: Y(v) + (i === 0 ? 0 : i === 2 ? fs * 0.8 : fs * 0.35), "text-anchor": "end" }, (o.unit === "%" ? v + "%" : v + (i === 2 ? (o.unit || "") : "")));
    });
    if (ax) { el("text", { "class": "chart-axis-label", x: L, y: H - 2 }, o.x0 || "Mon 01-11 14:20 UTC"); el("text", { "class": "chart-axis-label", x: L + pw, y: H - 2, "text-anchor": "end" }, "14:20:00 UTC"); }
    if (o.state === "waiting") { el("text", { "class": "chart-before-label", x: L + pw / 2, y: T + ph / 2 + 4, "text-anchor": "middle" }, o.small ? "" : "No reading yet."); return; }
    var from = o.before || 0, to = o.after || 1;
    if (o.before) { el("rect", { "class": "chart-before", x: L, y: T, width: X(from) - L, height: ph }); if (ax) el("text", { "class": "chart-before-label", x: L + 6, y: T + fs + 4 }, o.beforeText || "not monitored before 02:10"); }
    if (o.after) { el("rect", { "class": "chart-before", x: X(to), y: T, width: L + pw - X(to), height: ph }); if (ax) el("text", { "class": "chart-before-label", x: L + pw - 6, y: T + fs + 4, "text-anchor": "end" }, "not monitored since 09:12"); }
    if (o.gap) {
      var df = el("defs", {}), p = document.createElementNS(NS, "pattern");
      p.setAttribute("id", id); p.setAttribute("width", 6); p.setAttribute("height", 6); p.setAttribute("patternUnits", "userSpaceOnUse"); p.setAttribute("patternTransform", "rotate(45)");
      p.innerHTML = '<rect width="3" height="6" fill="var(--color-unknown)"/>'; df.appendChild(p);
      o.gap.forEach(function (g) { el("rect", { "class": "chart-gap", x: X(g[0]), y: T, width: X(g[1]) - X(g[0]), height: ph, style: "fill:url(#" + id + ")" }); });
    }
    var holes = (o.gap || []).concat(o.idle || []), d = "", pen = false;
    series(o).forEach(function (v, i, a) { var f = i / (a.length - 1); if (f < from || f > to || holes.some(function (g) { return f >= g[0] && f <= g[1]; })) { pen = false; return; } d += (pen ? "L" : "M") + X(f).toFixed(1) + " " + Y(v).toFixed(1); pen = true; });
    el("path", { "class": "chart-line", d: d });
    var under = false;
    (o.th || []).slice().sort(function (a, b) { return b.v - a.v; }).forEach(function (t, i, all) {
      under = Y(t.v) < T + fs + 2 || (under && Y(t.v) - Y(all[i - 1].v) < 2 * fs + 4);
      el("line", { "class": "chart-threshold", "data-level": t.level, x1: L, x2: L + pw, y1: Y(t.v), y2: Y(t.v) }).setAttribute("data-draft", t.draft ? "true" : "false");
      if (ax) el("text", { "class": "chart-threshold-label", x: L + 4, y: Y(t.v) + (under ? fs : -3) }, (t.level === "warning" ? "! " : "▲ ") + (t.label || t.v + (o.unit || "")));
    });
    if (o.cursor) el("line", { "class": "chart-cursor", x1: X(o.cursor), x2: X(o.cursor), y1: T, y2: T + ph });
    if (o.stale) svg.setAttribute("data-stale", "true");
  }
  function drawAll() { [].forEach.call(document.querySelectorAll("svg[data-chart]"), draw); }

  /* ---- Figures of a box ---- */
  var F = {
    cpu: { name: "CPU", q: "How busy is its processor?", c: { unit: "%", base: 34, day: 34, seed: 7 }, v: "84%", s: "Last 24 h to 14:20:00 UTC: min 12%, max 91%, last 84%." },
    mem: { name: "Memory", q: "How full is its memory?", c: { unit: "%", base: 41, flat: 1, rise: 3, seed: 3 }, v: "44%", s: "Last 24 h to 14:20:00 UTC: min 41%, max 44%, last 44%." },
    disk: { name: "Disk usage", q: "How full is its disk?", c: { unit: "%", base: 58, flat: 1, rise: 4, seed: 4 }, v: "62%", s: "Last 24 h to 14:20:00 UTC: min 58%, max 62%, last 62%." },
    io: { name: "Disk busy share", q: "How much of its disk's working capacity is used?", c: { unit: "%", base: 22, day: 30, seed: 11 }, v: "35%", s: "Last 24 h to 14:20:00 UTC: min 4%, max 58%, last 35%." },
    resp: { name: "Response time", q: "How long does a request spend in this box, without the boxes it calls?", c: { unit: " ms", max: 500, base: 140, day: 90, noise: 34, seed: 21 }, v: "240 ms", s: "Last 24 h to 14:20:00 UTC: min 96 ms, max 310 ms, last 240 ms." },
    req: { name: "Requests", q: "How many requests arrive here?", c: { unit: "/s", max: 60, base: 8, day: 36, noise: 5, seed: 31 }, v: "41.2/s", s: "Last 24 h to 14:20:00 UTC: min 2.1/s, max 48.7/s, last 41.2/s." },
    err: { name: "Error rate", q: "What share of them does this box fail?", c: { unit: "%", max: 4, base: 0.3, noise: 0.35, seed: 41 }, v: "0.4%", s: "Last 24 h to 14:20:00 UTC: min 0%, max 1.1%, last 0.4%." },
    loge: { name: "Logged errors", q: "How many errors did its software log?", c: { unit: "/min", max: 40, base: 7, noise: 6, seed: 51 }, v: "12/min", s: "Last 24 h to 14:20:00 UTC: min 0/min, max 21/min, last 12/min." },
    jreq: { name: "Requests", q: "How many times is it asked for?", c: { unit: "/s", max: 10, base: 1, day: 5, noise: 1, seed: 61 }, v: "4.1/s", s: "Last 24 h to 14:20:00 UTC: min 0.2/s, max 6.3/s, last 4.1/s." },
    jerr: { name: "Error rate", q: "What share of customers' requests fail?", c: { unit: "%", max: 4, base: 0.4, noise: 0.4, seed: 71 }, v: "0.4%", s: "Last 24 h to 14:20:00 UTC: min 0%, max 1.3%, last 0.4%." },
    jresp: { name: "Response time", q: "How long do customers wait, every box included?", c: { unit: " ms", max: 800, base: 210, day: 140, noise: 40, seed: 81 }, v: "310 ms", s: "Last 24 h to 14:20:00 UTC: min 170 ms, max 430 ms, last 310 ms." },
    check: { name: "Outside check: response time", q: "How long does it take, seen from outside?", c: { unit: " ms", max: 800, base: 230, day: 130, noise: 40, seed: 91 }, v: "290 ms", s: "Last 24 h to 14:20:00 UTC: min 190 ms, max 440 ms, last 290 ms." }
  };
  function mix(a, b) { var o = {}, k; for (k in a) o[k] = a[k]; for (k in b || {}) o[k] = b[k]; return o; }

  /* o: state, value, chart (overrides), alert, alerts (html), form (html), pinned, full, target, summary, message */
  function card(key, o) {
    o = o || {}; var f = F[key], full = o.full && !o.pinned;
    return '<article class="graph-card"' + (o.target ? ' data-target="true"' : "") + '><div class="graph-card-head"><h4 class="graph-card-name">' + term(f.name) + "</h4>" + fig(o.state, o.value || f.v, { alert: o.alertStopped, stale: o.stale }) +
      (o.nopin ? "" : btn("Pin", "btn-sm", 'aria-pressed="' + !!o.pinned + '"' + (full ? ' aria-disabled="true"' : "") + ' aria-label="Pin ' + f.name + ' on App server"')) + "</div>" +
      '<p class="field-hint">' + f.q + "</p>" + (o.message || chart(mix(f.c, mix({ name: f.name }, o.chart)))) +
      '<p class="chart-summary">' + (o.summary || f.s) + "</p>" + (o.alerts || "") + (o.form || (o.noset ? "" : "<div>" + btn("Set an alert", "btn-sm") + "</div>")) + "</article>";
  }
  function pinned(key, o) {
    o = o || {}; var f = F[key];
    return '<div class="pinned-graph"><div class="pinned-graph-head"><button type="button" class="link" aria-label="Open the graph of ' + f.name + '">' + f.name + "</button>" + fig(o.state, o.value || f.v, { alert: o.alertStopped, stale: o.stale, suffix: o.suffix }) + "</div>" +
      (o.state === "unmonitored" ? "" : chart(mix(f.c, mix({ small: 1, name: f.name, state: o.state }, o.chart)))) + "</div>";
  }
  function pins(list, empty) {
    return '<div class="panel stack"><div class="panel-head"><h3>' + term("Pinned graphs") + "</h3>" + '<span class="cluster">' + (list ? '<span class="data ink-2 text-sm">24 h</span>' : "") + btn("All graphs", "btn-quiet btn-sm") + "</span></div>" + (list ? list : '<p class="ink-2">' + empty + "</p>") + "</div>";
  }
  function pinBar(o) {
    return '<div class="pin-bar"><span>' + o.lead + "</span>" + (o.chips ? '<ul class="pin-list">' + o.chips.map(function (c) { return '<li class="pin-chip">' + c + " " + btn("×", "btn-quiet btn-sm", 'aria-label="Unpin ' + c + '"') + "</li>"; }).join("") + "</ul>" + (/^3 of 3/.test(o.words) ? "" : '<span class="data">' + o.chips.length + " of 3</span>") : "") + (o.words ? "<span>" + o.words + "</span>" : "") + (o.actions ? '<span class="cluster">' + o.actions + "</span>" : "") + "</div>";
  }

  /* ---- Alerts ---- */
  var CHIP = {
    crit: '<span class="chip chip-alert">▲ CRITICAL · FIRING</span>', warn: '<span class="chip chip-warning">! WARNING · FIRING</span>',
    critack: '<span class="chip chip-warning">△ CRITICAL · ACKNOWLEDGED</span>', warnack: '<span class="chip chip-warning">△ WARNING · ACKNOWLEDGED</span>',
    ok: '<span class="chip chip-ok">● RESOLVED</span>', stopped: '<span class="chip chip-stopped">■ FIGURE STOPPED</span>',
    waiting: '<span class="chip chip-neutral">○ NO READING YET</span>', unjudged: '<span class="chip chip-neutral">○ NOT JUDGED YET</span>', off: '<span class="chip chip-neutral">⊘ NOT MONITORED</span>'
  };
  /* o: chips [..], level, id, words, raw, obs, hold, ack ("alert"|"plain"), confirm, nograph */
  function rule(o) {
    var acts = o.confirm ? "" : '<div class="cluster">' + (o.nograph ? "" : btn("Graph", "btn-quiet btn-sm")) + (o.ack ? btn("Acknowledge", (o.ack === "alert" ? "btn-alert " : "") + "btn-sm") : "") + btn("Delete", "btn-danger btn-sm") + "</div>";
    return '<li class="list-row"><div class="list-row-head"><div class="cluster">' + o.chips.map(function (c) { return CHIP[c]; }).join("") + (o.level ? '<span class="ink-2 text-sm">' + o.level + "</span>" : "") + '<h4 class="data">' + o.id + "</h4></div>" + acts + "</div>" +
      '<p>' + o.words + ' <span class="data ink-2 text-sm">' + o.raw + '</span></p><p class="data ink-2 text-sm">' + o.obs + "</p>" + (o.hold ? '<p class="ink-2 text-sm">‖ Holds speed at x1</p>' : "") + (o.confirm || "") + "</li>";
  }
  function alertRow(o) {
    return '<div class="alert-row"' + (o.fresh ? ' data-new="true"' : "") + '><span class="chip chip-alert">▲ CRITICAL</span><b class="data">' + o.id + '</b><span class="alert-row-condition">' + o.words + ' <span class="alert-row-meta">(' + o.raw + ')</span></span><span class="alert-row-meta">' + o.obs + '</span><span class="alert-row-meta">fired ' + (o.at || "14:12:00 UTC") + '</span><span class="alert-row-meta">‖ Holds speed at x1</span><span class="alert-row-actions">' + btn("Acknowledge", "btn-alert btn-sm") + (o.slot ? "" : btn("Graph", "btn-quiet btn-sm")) + "</span></div>";
  }
  function more(n) { return '<div class="alert-more">' + btn("+" + n + " more critical", "btn-quiet btn-sm") + "</div>"; }
  function warnLine(kind) {
    if (kind === "one") return '<div class="warnings-line"><span class="chip chip-warning">! WARNING ALERT</span><b>app-cpu-avg5-above-80</b><span class="alert-row-condition">App server CPU, average over 5 min, is above 80%</span><span class="ink-2">observed 84% on average</span><span class="ink-2">fired 14:05:00 UTC</span>' + btn("Acknowledge", "btn-sm") + btn("Graph", "btn-quiet btn-sm") + "</div>";
    if (kind === "many") return '<div class="warnings-line"><span class="chip chip-warning">! 3 WARNING ALERTS</span><span class="alert-row-condition">app-cpu-avg5-above-80, db-disk-above-70, box-svc-b-latency-above-300</span>' + btn("See alerts", "btn-quiet btn-sm") + "</div>";
    return '<div class="warnings-line" data-state="passed"><span class="alert-row-condition">! 1 warning alert fired and resolved since 14:12:00 UTC</span>' + btn("See alerts", "btn-quiet btn-sm") + btn("Dismiss", "btn-quiet btn-sm") + "</div>";
  }
  function strip(inner) { return '<section class="alert-strip" aria-label="Alerts">' + inner + "</section>"; }
  /* o: title, watch, warn, crit, nodata, error, busy, set2 */
  function form(o) {
    function level(k, w, v, does) { return '<div class="level-row"' + (v ? "" : ' data-empty="true"') + "><b>" + (k === "w" ? "! Warning" : "▲ Critical") + '</b><span class="input-suffix"><input class="input data" inputmode="decimal" size="5" aria-label="' + w + ' value" value="' + (v || "") + '"' + (o.err === k ? ' aria-invalid="true"' : "") + '><span aria-hidden="true">%</span></span><span>' + (o.done === k ? "Set" : does) + "</span>" + (o.err === k ? '<p class="field-error">' + o.errText + "</p>" : "") + "</div>"; }
    function sel(l, opts) { return '<div class="field"><label class="field-label">' + l + '</label><select class="select" aria-label="' + l + '">' + opts.map(function (x) { return "<option>" + x + "</option>"; }).join("") + "</select></div>"; }
    var prev = [];
    if (o.nodata) prev.push("▲ Critical when App server CPU has no data.");
    if (o.warn) prev.push("! Warning when App server CPU, average over 5 min, is above " + o.warn + "%.");
    if (o.crit) prev.push("▲ Critical when App server CPU, average over 5 min, is above " + o.crit + "%.");
    var n = (o.warn ? 1 : 0) + (o.crit ? 1 : 0);
    return '<form class="alert-form" onsubmit="return false"><h4 class="bold">' + (o.title || "New alert on App server CPU") + "</h4>" + (o.watch ? sel("Watch", [o.watch]) : "") +
      '<div class="cluster">' + (o.nodata ? "" : sel("Measure", ["average over 5 min", "each minute", "average over 15 min", "average over 60 min"])) + sel("Condition", o.nodata ? ["has no data"] : ["is above", "is at or above", "is below", "is at or below", "has no data"]) + "</div>" +
      (o.nodata ? '<fieldset class="stack"><legend class="visually-hidden">Level</legend><label class="choice"><input type="radio" name="l' + (++uid) + '"> ! Warning: notifies you. The speed does not change.</label><label class="choice"><input type="radio" checked name="l' + uid + '"> ▲ Critical: notifies you, drops the speed to x1 and holds it.</label><p class="field-hint">Fires while the figure has stopped arriving, whatever stopped it.</p></fieldset>'
        : '<div class="stack">' + level("w", "Warning", o.warn, "Notifies you. The speed does not change.") + level("c", "Critical", o.crit, "Notifies you, drops the speed to x1 and holds it.") + '<p class="field-hint">A whole number of percent, as the graphs show it.</p></div>') +
      '<div class="stack">' + (prev.length ? prev.map(function (p) { return "<p>" + p + "</p>"; }).join("") : '<p class="ink-2">Give a warning or a critical value.</p>') + '<p class="data ink-2 text-sm">Latest minute: 84%</p></div><details><summary>Rule ids</summary></details>' +
      '<div class="cluster">' + btn(n === 2 && !o.done ? "Set 2 alerts" : "Set alert", "btn-primary") + btn("Cancel", "btn-quiet") + "</div></form>";
  }

  /* ---- Monitoring ---- */
  function facts(rows) { return '<dl class="facts">' + rows.map(function (r) { return "<dt>" + r[0] + "</dt><dd>" + r[1] + "</dd>"; }).join("") + "</dl>"; }
  function figs(l) { return '<ul class="figure-list">' + l.map(function (x) { return "<li>" + x.replace("*", ' <span class="chip chip-neutral">new</span>') + "</li>"; }).join("") + "</ul>"; }
  function tool(o) {
    return '<li class="list-row tool-row"><div class="list-row-head"><div class="cluster"><span class="kind-tag">' + o.tag + '</span><h4 class="tool-name">' + o.name + "</h4>" + (o.chip || "") + (o.after ? '<span class="data ink-2 text-sm">' + o.after + "</span>" : "") + "</div>" + (o.free || o.confirm ? "" : btn("Cancel…", "btn-danger btn-sm", 'aria-label="Cancel ' + o.name + '"')) + "</div>" + figs(o.figs) + facts(o.facts) + (o.free ? "" : "<details" + (o.open ? " open" : "") + "><summary>Boxes watched</summary>" + (o.open || "") + "</details>") + (o.confirm || "") + "</li>";
  }
  function coverage(rows, h2) { return '<div class="coverage" tabindex="0"><table class="data-table"><thead><tr><th>Box</th><th>' + h2 + "</th></tr></thead><tbody>" + rows.map(function (r) { return '<tr data-path="' + (r[2] || "yes") + '"><th scope="row">' + r[0] + "</th><td>" + r[1] + "</td></tr>"; }).join("") + "</tbody></table></div>"; }
  function offer(o) { return '<article class="tool-offer"><div class="cluster"><span class="kind-tag">' + o.tag + '</span><h4 class="tool-name">' + o.name + "</h4></div><p>" + o.what + "</p>" + figs(o.figs) + (o.hint ? '<p class="field-hint">A journey\'s figures come with its first box.</p>' : "") + facts(o.facts) + btn(o.go, "btn-sm") + "</article>"; }

  var BASIC = { free: 1, tag: "HANDMADE", name: "Basic metrics", figs: ["CPU", "Memory", "Disk usage"], facts: [["Runs on", "every box, for itself: scripts already there"], ["Cost", "free"]] };
  var FIGS = ["Requests", "Error rate", "Response time", "Disk busy share", "Logged errors", "Logged warnings"];
  var ALLREAD = [["API gateway", "read"], ["Auth database", "read"], ["Service A", "read"], ["Service B", "read"], ["Service C", "read"], ["Main database", "read"]];
  function metrics(state, o) {
    var base = { tag: "SOFTWARE", name: "Metrics server", figs: FIGS };
    var link = '<button type="button" class="link">Service C</button>', w = "6 of 6 boxes", cost = "$180.00 paid on 2027-01-12, nothing each month";
    var S = {
      unread: { chip: '<span class="chip chip-neutral">○ NO READING YET</span>', facts: [["Runs on", link], ["Watches", w], ["Reading", "not yet"], ["Cost", cost]] },
      setup: { chip: '<span class="chip chip-info">○ SETTING UP</span>', after: "ready at Wed 01-13 14:20:00 UTC · 23 h left", facts: [["Runs on", link], ["Watches", w], ["Reading", "not yet"], ["Cost", cost]] },
      run: { chip: '<span class="chip chip-neutral">RUNNING</span>', facts: [["Runs on", link], ["Watches", w], ["Reading", "6 of 6 boxes in the last minute"], ["Cost", cost]] },
      part: { chip: '<span class="chip chip-neutral">RUNNING</span>', facts: [["Runs on", link], ["Watches", w], ["Reading", "4 of 6 boxes in the last minute"], ["Cost", cost]], open: coverage(ALLREAD.map(function (r, i) { return i === 1 || i === 3 ? [r[0], "■ stopped"] : r; }), "Reading") },
      stop: { chip: CHIP.stopped.replace("FIGURE ", "FIGURES "), facts: [["Runs on", link], ["Watches", w], ["Reading", "none since 14:18:00 UTC"], ["Cost", cost]] }
    }[state];
    return tool(mix(mix(base, S), o));
  }
  var SERVICE = { tag: "SERVICE", name: "Watchtower", figs: FIGS.concat(["Outside check"]), chip: '<span class="chip chip-neutral">RUNNING</span>', facts: [["Runs on", "the provider's own servers, outside yours"], ["Watches", "6 of 6 boxes"], ["Reading", "6 of 6 boxes in the last minute"], ["Cost", "$90.00 a month: 6 boxes at $15.00"]] };
  var SENSOR = { tag: "HARDWARE", name: "Hardware sensor", what: "A sensor in a site that reads its parts, its arrays and its power.", figs: ["Part status*", "Array state*", "Power*"], facts: [["Runs on", "the site itself"], ["Price", "$50.00 per site, once"], ["Ready", "1 day after you install it"], ["If it fails", "a site cut off: its figures stop"]], go: "Install…" };
  var OFFERS = [
    { tag: "SOFTWARE", name: "Metrics server", what: "A program on one of your boxes that reads every box it has a path to.", figs: FIGS.map(function (f) { return f + "*"; }), hint: 1, facts: [["Runs on", "a box you choose"], ["Price", "$180.00 once"], ["Ready", "1 day after you install it"], ["If it fails", "its box down, or cut off: every figure it gives stops"]], go: "Install…" },
    { tag: "SERVICE", name: "Watchtower", what: "A provider reads your boxes from its own servers, and tests your service from outside.", figs: FIGS.concat(["Outside check"]).map(function (f) { return f + "*"; }), hint: 1, facts: [["Runs on", "the provider's servers"], ["Price", "$15.00 a month per box"], ["Ready", "15 min after you subscribe"], ["If it fails", "the provider has outages too"]], go: "Subscribe…" }
  ];
  function yourMon(rows, total) { return '<section><div class="panel panel-head"><h3>Your monitoring</h3>' + (total ? '<span class="panel-figure">' + total + "</span>" : '<span class="panel-head-state">nothing to pay each month</span>') + "</div><ul>" + rows + "</ul></section>"; }
  function addMon(inner) { return '<section><div class="panel panel-head"><h3>Add monitoring</h3></div>' + inner + "</section>"; }
  function offers(all, owned) { return '<div class="tool-offers">' + OFFERS.concat(all ? [SENSOR] : []).map(function (x) { return owned ? mix(x, { figs: x.figs.map(function (f) { return f === "Outside check*" ? f : f.replace("*", ""); }) }) : x; }).map(offer).join("") + "</div>"; }
  function installForm(o) {
    o = o || {};
    var host = o.host, box = '<div class="field"><label class="field-label">Runs on</label><select class="select" aria-label="Runs on"><option>' + (host || "Choose a box…") + "</option></select></div>";
    var names = ["API gateway", "Auth database", "Service A", "Service B", "Service C", "Main database"].concat(o.alone ? ["Spare"] : []), n = o.alone ? 1 : 6;
    var body = host ? '<p>From ' + host + ': <b>' + n + " of " + names.length + " boxes" + (o.alone ? ", itself" : "") + '.</b> <span class="ink-2">It watches every box joined to this one by the map\'s lines, used by calls or not. Customers and third parties join nothing.</span></p>' + coverage(names.map(function (x) { return x === host ? [x, "● runs here"] : o.alone ? [x, "– no path", "no"] : [x, "● path"]; }), "Would be watched") + facts([["Now", o.price || "$180.00"], ["Each month", "nothing"], ["Ready", "Wed 01-13 14:20:00 UTC, in 1 day"], ["Uses", o.alone ? "3% of one core and 576 MB of its memory" : "8% of one core and 896 MB of " + host + "'s memory"], [host + " now", o.alone ? "vm-1 · 1 vCPU · 2 GB · CPU 1%, memory 9%" : "vm-2 · 2 vCPU · 4 GB · CPU 27%, memory 44%"]]) : "";
    return '<form class="tool-form" onsubmit="return false"><h4 class="tool-name">Install Metrics server</h4>' + box + body + (o.err ? '<p class="field-error">' + o.err + "</p>" : "") + '<div class="cluster">' + (host ? btn("Install on " + host + " for " + (o.price || "$180.00"), "btn-primary") : btn("Install for $180.00", "btn-primary", 'aria-disabled="true"') + '<span class="field-hint">Choose the box it runs on.</span>') + btn("Cancel", "btn-quiet") + "</div></form>";
  }
  function subscribeForm() {
    var b = ["API gateway", "Auth database", "Service A", "Service B", "Service C", "Main database"];
    return '<form class="tool-form" onsubmit="return false"><h4 class="tool-name">Subscribe to Watchtower</h4><fieldset class="stack"><legend class="field-label">Boxes to watch</legend><div class="cluster">' + b.map(function (x, i) { return '<label class="choice"><input type="checkbox"' + (i < 6 ? " checked" : "") + "> " + x + "</label>"; }).join("") + "</div><div class=\"cluster\">" + btn("All", "btn-quiet btn-sm") + btn("None", "btn-quiet btn-sm") + "</div></fieldset>" + facts([["Now", "$58.06, the rest of January"], ["Each month", "$90.00: 6 boxes at $15.00, on the 1st"], ["Ready", "today 14:35:00 UTC, in 15 min"], ["Uses", "nothing on your boxes"]]) + '<div class="cluster">' + btn("Subscribe for $90.00 a month", "btn-primary") + btn("Cancel", "btn-quiet") + "</div></form>";
  }
  function cancelAsk() { return '<div class="inline-confirm"><span>Cancel Metrics server? Requests, error rate, response time, disk busy share, logged errors and logged warnings stop being monitored on 6 boxes. 4 alert rules on them stop being judged. 2 pinned graphs will read not monitored. Past readings stay up to 14 days. The $180.00 paid is not returned.</span>' + btn("Cancel monitoring", "btn-danger btn-sm") + btn("Keep it", "btn-quiet btn-sm") + "</div>"; }

  /* ---- The specimen page's own ---- */
  function kase(o) { return '<figure class="spec-case' + (o.wide ? " spec-case-wide" : "") + '"' + (o.w ? ' style="width:' + o.w + '"' : "") + '><div class="' + (o.stage || "spec-stage-panel") + '">' + o.html + "</div><figcaption><b>" + o.t + "</b> " + (o.d || "") + '<span class="spec-ref">' + o.ref + "</span></figcaption></figure>"; }
  function put(id, cases) { document.getElementById(id).insertAdjacentHTML("beforeend", '<div class="spec-grid">' + cases.map(kase).join("") + "</div>"); }
  window.addEventListener("resize", drawAll);
  document.addEventListener("spec-change", function () { requestAnimationFrame(drawAll); });
  window.addEventListener("load", drawAll);

  window.Obs = { btn: btn, term: term, seg: seg, fig: fig, chart: chart, card: card, pinned: pinned, pins: pins, pinBar: pinBar, CHIP: CHIP, rule: rule, alertRow: alertRow, more: more, warnLine: warnLine, strip: strip, form: form, facts: facts, tool: tool, metrics: metrics, BASIC: BASIC, SERVICE: SERVICE, FIGS: FIGS, offers: offers, yourMon: yourMon, addMon: addMon, installForm: installForm, subscribeForm: subscribeForm, cancelAsk: cancelAsk, coverage: coverage, put: put, drawAll: drawAll, mix: mix, F: F };
})();
