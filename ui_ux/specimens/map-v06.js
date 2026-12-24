/* arch_gm specimens: the map with v0.6's pinned figures (from v0.5's
   map-v05.js; used by map-v06.html and screen-v06.html). REVIEW MATERIAL, NOT DESIGN SOURCE:
   where this script and screens/game/handoff.md (Map) or
   screens/lanes/handoff.md disagree, the handoffs are right.

   It lays a map out as screens/game says (Columns: call depth, order by
   the callers' mean row; Waypoints; Third party; Site frames: Band rows;
   Several entry boxes; Line; Back line), draws it in the full or compact
   form (ui_common.css 5.1 to 5.7), or as the Lanes view's strands (5.8),
   and fits it in a scroller (5.9). Every length is read from the tokens,
   so Projection mode redraws at its own sizes.                        */
(function () {
  "use strict";
  var SVG = "http://www.w3.org/2000/svg";
  var T;

  /* ---------- Tokens ------------------------------------------------ */
  function tok(n) { return parseFloat(getComputedStyle(document.documentElement).getPropertyValue(n)); }
  function len(n) {
    var p = document.createElement("div");
    p.style.cssText = "position:absolute;visibility:hidden;width:0;height:var(" + n + ")";
    document.body.appendChild(p);
    var v = p.getBoundingClientRect().height;
    p.remove();
    return v;
  }
  function readTokens() {
    T = { w: len("--map-box-w"), wc: len("--map-box-w-compact"), col: len("--map-col-gap"), colC: len("--map-col-gap-compact"),
      colFan: len("--map-col-gap-fan"), row: len("--map-row-gap"), rowC: len("--map-row-gap-compact"), pad: len("--map-pad"),
      head: len("--map-head-h"), headC: len("--map-head-h-compact"), npad: len("--map-node-pad"), focusOff: len("--map-focus-offset"),
      attOff: len("--map-attention-offset"), selOff: len("--map-select-offset"), selArm: len("--map-select-arm"),
      lift: len("--map-tag-lift"), fanX: len("--map-fan-x"), groupGap: len("--map-group-gap"), wpH: len("--map-waypoint-h"),
      backLift: len("--map-back-lift"), radius: len("--map-line-radius"),
      sitePad: len("--map-site-pad"), siteHead: len("--map-site-head-h"), siteGap: len("--map-site-gap"),
      laneW: len("--lane-w"), laneGap: len("--lane-gap"), routeW: len("--lane-route-w"), swatchW: len("--lane-swatch-w"),
      s1: tok("--space-1"), s2: tok("--space-2"), s3: tok("--space-3"), s4: tok("--space-4"), s6: tok("--space-6"),
      xs: tok("--text-xs"), md: tok("--text-md"), lead: tok("--leading-tight"), rsm: tok("--radius-sm"), rmd: tok("--radius-md"),
      dotGap: tok("--flow-dot-gap"), dotR: tok("--flow-dot-r"), speed: tok("--flow-dot-speed"), minScale: tok("--map-scale-min") };
  }

  /* ---------- Helpers ----------------------------------------------- */
  function el(name, attrs, parent, text) {
    var e = document.createElementNS(SVG, name);
    for (var k in attrs) e.setAttribute(k, attrs[k]);
    if (text != null) e.textContent = text;
    if (parent) parent.appendChild(e);
    return e;
  }
  function h(tag, cls, parent, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text != null) e.textContent = text;
    if (parent) parent.appendChild(e);
    return e;
  }
  function brackets(x0, y0, x1, y1) {
    var L = T.selArm;
    return "M" + x0 + " " + (y0 + L) + "V" + y0 + "H" + (x0 + L) + "M" + (x1 - L) + " " + y0 + "H" + x1 + "V" + (y0 + L) +
      "M" + x1 + " " + (y1 - L) + "V" + y1 + "H" + (x1 - L) + "M" + (x0 + L) + " " + y1 + "H" + x0 + "V" + (y1 - L);
  }
  function cut(t, room) {
    var full = t.textContent;
    if (t.getComputedTextLength() <= room) return;
    while (full.length > 1 && t.getComputedTextLength() > room) { full = full.slice(0, -1); t.textContent = full.replace(/\s+$/, "") + "…"; }
  }
  function copy(base, more) { var o = {}, k; for (k in base) o[k] = base[k]; for (k in more || {}) o[k] = more[k]; return o; }

  /* ---------- Fixtures ---------------------------------------------- */
  function gg(label, last, min, max) { return { label: label, last: last, min: min, max: max }; }
  function seg(id, label, kind, count, local, offset) {
    return { type: "segment", id: id, label: label, kindTag: kind === "contract" ? "CONTRACT" : "SELF-SERVE", kindWord: kind === "contract" ? "contract" : "self-serve", count: count, local: local, offset: offset };
  }
  function third(id, label) { return { type: "third", id: id, label: label }; }
  function server(id, label, size, g, more) { return copy({ type: "box", id: id, label: label, kind: "server", kindTag: "SERVER", kindWord: "server", sub: size + " · 1 vCPU · 2 GB", size: size, gauges: g }, more); }
  function database(id, label, size, g, more) { return copy({ type: "box", id: id, label: label, kind: "database", kindTag: "DATABASE", kindWord: "database", sub: size + " · 2 vCPU · 4 GB", size: size, gauges: g }, more); }
  function objectCloud(id, label, more) { return copy({ type: "box", id: id, label: label, kind: "object_storage", kindTag: "OBJECT STORAGE", kindWord: "object storage", sub: "$0.023 per GB-month", gauges: null }, more); }
  function nas(id, label, g, more) { return copy({ type: "box", id: id, label: label, kind: "object_storage", kindTag: "NAS", kindWord: "NAS", sub: "nas-2 · 8 TB", size: "nas-2", gauges: g }, more); }

  var G_SRV = [gg("CPU", 23, 18, 31), gg("MEM", 41, 41, 41)];
  var G_DB = [gg("CPU", 12, 8, 17), gg("MEM", 38, 38, 39), gg("DISK", 62, 61, 62)];

  /* The v0.5 example (screens/game, the v0.5 example game). Journeys as
     call trees, each call [from, to, depth]; the first call is the
     source's. Trees, gauges and sizes are illustrative. */
  function example() {
    var S = {
      segments: [seg("bakeries", "Bakeries", "self_serve", "10 customers", "15:20", "UTC+01:00"),
                 seg("accounting", "Accounting firms", "contract", "3 accounts", "00:20", "UTC+10:00")],
      thirds: [third("payment", "Payment provider")],
      boxes: [server("api-gateway-1", "API gateway", "vm-2", G_SRV),
              database("db-auth-1", "Auth database", "db-1", [gg("CPU", 9, 6, 14), gg("MEM", 33, 33, 34), gg("DISK", 41, 41, 41)]),
              server("service-a-1", "Service A", "vm-1", [gg("CPU", 31, 22, 44), gg("MEM", 47, 46, 48)]),
              server("service-b-1", "Service B", "vm-1", [gg("CPU", 18, 12, 26), gg("MEM", 40, 40, 41)]),
              server("service-c-1", "Service C", "vm-1", [gg("CPU", 27, 20, 35), gg("MEM", 44, 43, 44)]),
              database("db-main-1", "Main database", "db-2", G_DB),
              objectCloud("backups-1", "Backups")],
      workloads: [{ id: "nightly-export", label: "Nightly export", start: "db-main-1" }],
      lanes: [
        { id: "bakeries/log-in", seg: "bakeries", label: "Log in", calls: [["bakeries", "api-gateway-1", 0], ["api-gateway-1", "db-auth-1", 1], ["api-gateway-1", "service-b-1", 1], ["service-b-1", "db-main-1", 2]] },
        { id: "bakeries/checkout", seg: "bakeries", label: "Checkout", calls: [["bakeries", "api-gateway-1", 0], ["api-gateway-1", "db-auth-1", 1], ["api-gateway-1", "service-c-1", 1], ["api-gateway-1", "db-auth-1", 1]] },
        { id: "bakeries/catalogue", seg: "bakeries", label: "Catalogue images", calls: [["bakeries", "backups-1", 0]] },
        { id: "accounting/log-in", seg: "accounting", label: "Log in", calls: [["accounting", "api-gateway-1", 0], ["api-gateway-1", "db-auth-1", 1], ["api-gateway-1", "service-b-1", 1], ["service-b-1", "db-main-1", 2]] },
        { id: "accounting/reports", seg: "accounting", label: "Reports", calls: [["accounting", "api-gateway-1", 0], ["api-gateway-1", "service-a-1", 1], ["service-a-1", "db-main-1", 2], ["service-a-1", "api-gateway-1", 2]] },
        { id: "nightly-export", workload: "nightly-export", label: "Nightly export", calls: [[null, "db-main-1", 0]] },
        { id: "payment/events", third: "payment", label: "Payment provider: inbound events", calls: [["payment", "api-gateway-1", 0], ["api-gateway-1", "service-c-1", 1], ["service-c-1", "db-main-1", 2]] }
      ],
      status: "running"
    };
    return S;
  }
  /* Illustrative variant: the circular dependency drawn as a back line.
     In the example the call back from Service A runs over the same pair
     API gateway calls forward, so screens/game (Line: One line per pair)
     draws it as one line used both ways. Here Service A sits behind
     Service B, so its call back to API gateway is the pair's only call. */
  function backVariant() {
    var S = example();
    S.lanes = S.lanes.map(function (l) {
      if (l.id !== "accounting/reports") return l;
      return copy(l, { calls: [["accounting", "api-gateway-1", 0], ["api-gateway-1", "service-b-1", 1], ["service-b-1", "service-a-1", 2], ["service-a-1", "db-main-1", 3], ["service-a-1", "api-gateway-1", 3]] });
    });
    return S;
  }
  /* Band rows (illustrative): three sites and the cloud. The office spans
     column 1, Hartley incubator column 3: one band row, side by side.
     Dock 5 coworking spans columns 2 and 3: a band row of its own. The
     cloud spans columns 1 and 2: last, a third band row. */
  function bands() {
    var S = example();
    function on(b, site) { return copy(b, { site: site }); }
    var bx = {};
    S.boxes.forEach(function (b) { bx[b.id] = b; });
    S.boxes = [on(bx["api-gateway-1"], "office"), on(bx["service-a-1"], "dock"), on(server("service-b-1", "Service B", "vm-1", bx["service-b-1"].gauges), "cloud"),
      on(bx["db-main-1"], "hartley"), on(nas("nas-1", "File store", [gg("DISK", 48, 48, 48)]), "dock"), on(bx["backups-1"], "cloud")];
    S.boxes.forEach(function (b) { b.sub = b.kind === "server" && b.site !== "cloud" ? "tower-1 · 4 vCPU · 16 GB" : b.sub; });
    S.sites = [
      { id: "office", label: "The office", kindTag: "OFFICE", local: "15:20", power: "on", here: true, gear: [{ word: "Switch", status: "working" }, { word: "Line", status: "working" }] },
      { id: "hartley", label: "Hartley incubator", kindTag: "SHARED PREMISES", local: "15:20", power: null, gear: [{ word: "Switch", status: "unknown" }, { word: "Line", status: "unknown" }] },
      { id: "dock", label: "Dock 5 coworking", kindTag: "SHARED PREMISES", local: "15:20", power: null, gear: [{ word: "Switch", status: "unknown" }, { word: "Line", status: "unknown" }] }
    ];
    S.thirds = [];
    S.workloads = [];
    S.lanes = [
      { id: "b/1", seg: "bakeries", label: "Log in", calls: [["bakeries", "api-gateway-1", 0], ["api-gateway-1", "service-a-1", 1], ["service-a-1", "db-main-1", 2], ["service-a-1", "nas-1", 2], ["api-gateway-1", "db-main-1", 1]] },
      { id: "b/2", seg: "bakeries", label: "Catalogue images", calls: [["bakeries", "backups-1", 0]] },
      { id: "a/1", seg: "accounting", label: "Reports", calls: [["accounting", "api-gateway-1", 0], ["api-gateway-1", "service-b-1", 1], ["service-b-1", "db-main-1", 2]] }
    ];
    return S;
  }
  /* A larger map, about 30 boxes (illustrative), for the compact form and
     the scroller. */
  function large() {
    var S = example(), boxes = [], lanes = [], i;
    function g3() { return [gg("CPU", 10 + (boxes.length * 7) % 60, 8, 30 + (boxes.length * 5) % 50), gg("MEM", 30 + (boxes.length * 3) % 40, 30, 40 + (boxes.length * 3) % 40)]; }
    function gd() { return g3().concat([gg("DISK", 20 + (boxes.length * 11) % 70, 20, 25 + (boxes.length * 11) % 70)]); }
    boxes.push(server("edge-1", "Edge proxy", "vm-2", g3()));
    boxes.push(objectCloud("assets-1", "Static assets"));
    boxes.push(server("gw-1", "API gateway", "vm-2", g3()));
    for (i = 1; i <= 6; i++) boxes.push(server("svc-" + i, "Service " + String.fromCharCode(64 + i), "vm-1", g3()));
    for (i = 1; i <= 8; i++) boxes.push(server("wrk-" + i, "Worker " + i, "vm-1", g3()));
    for (i = 1; i <= 6; i++) boxes.push(database("db-" + i, "Database " + i, "db-1", gd()));
    for (i = 1; i <= 4; i++) boxes.push(database("cache-" + i, "Cache " + i, "db-1", gd()));
    boxes.push(objectCloud("archive-1", "Archive"));
    boxes.push(server("report-1", "Report builder", "vm-1", g3()));
    var calls = [["bakeries", "edge-1", 0], ["edge-1", "gw-1", 1]];
    for (i = 1; i <= 6; i++) calls.push(["gw-1", "svc-" + i, 2]);
    for (i = 1; i <= 8; i++) calls.push(["svc-" + (1 + (i - 1) % 6), "wrk-" + i, 3]);
    for (i = 1; i <= 8; i++) calls.push(["wrk-" + i, "db-" + (1 + (i - 1) % 6), 4]);
    for (i = 1; i <= 4; i++) calls.push(["svc-" + i, "cache-" + i, 3]);
    calls.push(["gw-1", "db-1", 2]);           /* skips two columns: waypoints */
    calls.push(["edge-1", "cache-4", 1]);      /* skips three */
    calls.push(["wrk-8", "archive-1", 4]);
    calls.push(["wrk-3", "gw-1", 4]);          /* a call back: an arc */
    lanes.push({ id: "big/b", seg: "bakeries", label: "Browse", calls: calls });
    lanes.push({ id: "big/c", seg: "bakeries", label: "Catalogue images", calls: [["bakeries", "assets-1", 0]] });
    lanes.push({ id: "big/a", seg: "accounting", label: "Reports", calls: [["accounting", "gw-1", 0], ["gw-1", "report-1", 1], ["report-1", "db-6", 2]] });
    lanes.push({ id: "big/p", third: "payment", label: "Payment provider: inbound events", calls: [["payment", "gw-1", 0], ["gw-1", "svc-5", 1]] });
    S.boxes = boxes; S.lanes = lanes; S.workloads = [];
    return S;
  }

  /* ---------- Layout (screens/game, Map: Columns ... Band rows) ------ */
  function layout(S) {
    var nodes = {}, order = {}, i;
    S.segments.forEach(function (n, k) { nodes[n.id] = n; order[n.id] = k; });
    S.thirds.forEach(function (n, k) { nodes[n.id] = n; order[n.id] = 100 + k; });
    S.boxes.forEach(function (n, k) { nodes[n.id] = n; order[n.id] = 1000 + k; });
    /* calls, as pairs of distinct directions */
    var calls = [], seen = {};
    S.lanes.forEach(function (l) { l.calls.forEach(function (c) { if (!c[0]) return; var k = c[0] + ">" + c[1]; if (!seen[k]) { seen[k] = 1; calls.push([c[0], c[1]]); } }); });
    /* back edges: a call that closes a cycle, found depth first from the
       outside nodes, then the boxes, in the engine's order */
    var state = {}, back = {}, adj = {};
    calls.forEach(function (c) { (adj[c[0]] = adj[c[0]] || []).push(c[1]); });
    function dfs(u) { state[u] = 1; (adj[u] || []).forEach(function (v) { if (state[v] === 1) back[u + ">" + v] = 1; else if (!state[v]) dfs(v); }); state[u] = 2; }
    S.segments.concat(S.thirds, S.boxes).forEach(function (n) { if (!state[n.id]) dfs(n.id); });
    var col = {};
    S.segments.concat(S.thirds).forEach(function (n) { col[n.id] = 0; });
    S.boxes.forEach(function (n) { col[n.id] = 1; });
    for (i = 0; i < S.boxes.length + 2; i++) calls.forEach(function (c) { if (!back[c[0] + ">" + c[1]] && col[c[1]] < col[c[0]] + 1) col[c[1]] = col[c[0]] + 1; });
    /* lines: one per pair */
    var pairs = {}, lines = [];
    calls.forEach(function (c) {
      var a = c[0], b = c[1], fwd = col[a] < col[b], k = fwd ? a + "|" + b : b + "|" + a;
      if (col[a] === col[b]) k = a + "|" + b;
      var p = pairs[k];
      if (!p) { p = pairs[k] = { key: k, a: fwd || col[a] === col[b] ? a : b, b: fwd || col[a] === col[b] ? b : a, fwd: false, rev: false, same: col[a] === col[b] }; lines.push(p); }
      if (fwd) p.fwd = true; else p.rev = true;
    });
    lines.forEach(function (p) {
      p.back = p.same || !p.fwd;          /* every call runs back */
      p.both = p.fwd && p.rev;
      if (p.back) { var t = p.a; if (!p.same) { p.a = p.b; p.b = t; } }  /* a: caller, b: callee */
      p.entry = nodes[p.a].type !== "box";
    });
    /* columns: items (boxes and waypoints), band rows, order */
    var maxCol = 0;
    S.boxes.forEach(function (n) { if (col[n.id] > maxCol) maxCol = col[n.id]; });
    var cols = [];
    for (i = 0; i <= maxCol; i++) cols.push([]);
    S.boxes.forEach(function (n) { cols[col[n.id]].push({ id: n.id, node: n }); });
    lines.forEach(function (p) {
      if (p.back) return;
      p.wps = [];
      for (var c = col[p.a] + 1; c < col[p.b]; c++) { var w = { wp: true, line: p, id: "wp:" + p.key + ":" + c }; p.wps.push(w); cols[c].push(w); }
    });
    /* band rows (Site frames: Band rows) */
    var siteOf = function (id) { return nodes[id] && nodes[id].site; };
    var bandsList = null, bandOf = {};
    if (S.sites) {
      var spans = [], sitesOrdered = S.sites.map(function (s) { return s.id; }).concat(["cloud"]);
      sitesOrdered.forEach(function (sid) {
        var cs = S.boxes.filter(function (b) { return b.site === sid; }).map(function (b) { return col[b.id]; });
        if (!cs.length) return;
        spans.push({ site: sid, first: Math.min.apply(null, cs), last: Math.max.apply(null, cs) });
      });
      bandsList = [];
      spans.forEach(function (sp) {
        var placed = false;
        for (var r = 0; r < bandsList.length && !placed; r++) {
          if (bandsList[r].every(function (o) { return o.last < sp.first || o.first > sp.last; })) { bandsList[r].push(sp); sp.band = r; placed = true; }
        }
        if (!placed) { sp.band = bandsList.length; bandsList.push([sp]); }
        bandOf[sp.site] = sp.band;
      });
    }
    /* order: band row, then the callers' mean row; ties in engine order.
       A waypoint takes its line's earlier end's row and band (the later
       end is not yet placed in a one-pass order: see the index page). */
    var rowIdx = {};
    S.segments.forEach(function (n, k) { rowIdx[n.id] = k; });
    S.thirds.forEach(function (n, k) { rowIdx[n.id] = S.segments.length + k; });
    var callersOf = {};
    lines.forEach(function (p) { if (!p.back) (callersOf[p.b] = callersOf[p.b] || []).push(p.wps.length ? p.wps[p.wps.length - 1].id : p.a); });
    lines.forEach(function (p) { if (!p.back) p.wps.forEach(function (w, k) { callersOf[w.id] = [k ? p.wps[k - 1].id : p.a]; }); });
    var bandOfItem = function (it) {
      if (!bandsList) return 0;
      if (!it.wp) return bandOf[it.node.site];
      var a = nodes[it.line.a];
      return a.type === "box" ? bandOf[a.site] : bandOf[nodes[it.line.b].site];
    };
    for (var c = 1; c <= maxCol; c++) {
      cols[c].forEach(function (it) {
        var cs = (callersOf[it.id] || []).filter(function (x) { return rowIdx[x] != null; });
        it.key = cs.length ? cs.reduce(function (s, x) { return s + rowIdx[x]; }, 0) / cs.length : 1e6;
        it.band = bandOfItem(it);
        it.ord = it.wp ? 5000 : order[it.id];
      });
      cols[c].sort(function (x, y) { return (x.band - y.band) || (x.key - y.key) || (x.ord - y.ord); });
      cols[c].forEach(function (it, k) { rowIdx[it.id] = k; });
    }
    return { nodes: nodes, col: col, cols: cols, lines: lines, bands: bandsList, bandOf: bandOf, maxCol: maxCol };
  }

  /* ---------- Names (screens/game, Map: Box accessible name) --------- */
  function boxName(n, st) {
    st = st || {};
    if (n.type === "segment") return n.label + ", " + n.kindWord + " segment, " + n.count + ", local time " + n.local + ". Opens the Customers tab.";
    var where = n.site ? (n.site === "cloud" ? ", in the cloud" : ", on " + n.siteLabel) : "";
    var s = n.label + ", " + n.kindWord + where + (n.size ? ", size " + n.size : "") + (n.kind === "server" || n.kind === "database" ? ", " + n.sub.split(" · ").slice(1).join(", ") : "") + ".";
    if (n.kind === "object_storage" && n.kindTag === "OBJECT STORAGE") s = n.label + ", object storage" + where + ", $0.023 per GB-month.";
    if (n.kindTag === "NAS") s = n.label + ", NAS" + where + ", size nas-2, 8 TB.";
    var gs = gaugesOf(n, st);
    if (!gs) s += " Not monitored.";
    else gs.forEach(function (g) {
      var pre = st.stale ? "Last known " : "";
      s += g.last == null ? " " + pre + g.label + " no data." : " " + pre + g.label + " " + g.last + "%, range " + g.min + " to " + g.max + "%.";
    });
    if (st.busy) s += " Restarting, up at 10:42:30 UTC.";
    return s + (st.alert === "firing" ? " Alert firing: " + n.id.split("-")[0] + "-disk-high." : st.alert === "acknowledged" ? " Alert acknowledged: " + n.id.split("-")[0] + "-disk-high." : " No alert.");
  }
  function gaugesOf(n, st) {
    if (!n.gauges) return null;
    if (st && st.nodata) return n.gauges.map(function (g) { return { label: g.label, last: null, state: "stopped" }; });
    return n.gauges;
  }

  /* ---------- Nodes ------------------------------------------------- */
  function gaugeEl(g, mini, st) {
    var d = h("div", mini ? "gauge gauge-mini" : "gauge"), nodata = g.last == null;
    if (g.state && (g.state !== "stopped" || g.form) || g.text) {     /* v0.6: no track */
      if (g.state && g.state !== "stopped") d.setAttribute("data-state", g.state); else d.setAttribute("data-form", "text");
      h("span", "gauge-label", d, g.label);
      if (g.state === "waiting") h("div", "gauge-track", d);
      h("span", "gauge-value", d, g.text || (mini ? { stopped: "■", waiting: "○", idle: "–", unmonitored: "⊘" } : { stopped: "■ stopped", waiting: "○ none yet", idle: "– no requests", unmonitored: "⊘ not monitored" })[g.state]);
      return d;
    }
    if (g.state === "stopped") nodata = true;
    if (nodata) d.setAttribute("data-state", "nodata");
    else if (g.alert || st.alert && st.alertGauge === g.label) d.setAttribute("data-state", "alert");
    if (st.stale) d.setAttribute("data-stale", "true");
    h("span", "gauge-label", d, g.label);
    var tr = h("div", "gauge-track", d), f = h("div", "gauge-fill", tr), wk = h("div", "gauge-whisker", tr);
    if (!nodata) { f.style.width = g.last + "%"; wk.style.left = g.min + "%"; wk.style.width = Math.max(1, g.max - g.min) + "%"; }
    var val = (g.alert ? "! " : st.alert && st.alertGauge === g.label ? ({ firing: "▲ ", warning: "! ", acknowledged: "△ " })[st.alert] : "") + (nodata ? "■ stopped" : g.last + "%");
    h("span", "gauge-value", d, val);
    return d;
  }
  /* A node: box (full or compact), segment or third party. */
  function drawNode(parent, n, form, st) {
    st = st || {};
    var isBox = n.type === "box", compact = isBox && form === "compact";
    var w = compact ? T.wc : T.w, P = T.npad, y;
    var outer = el("g", isBox ? { "data-box": n.id } : {}, parent);
    var grp;
    if (n.type === "third") {
      grp = el("g", { "class": "map-third-party-node" }, outer);
    } else {
      grp = el("g", { "class": isBox ? "map-box-hit" : "map-segment-hit", role: "button", tabindex: "-1", "aria-label": boxName(n, st) }, outer);
      if (isBox) grp.setAttribute("aria-pressed", st.selected ? "true" : "false");
    }
    if (compact) grp.setAttribute("data-form", "compact");
    if (st.selected) grp.setAttribute("data-selected", "true");
    if (st.alert) grp.setAttribute("data-alert", st.alert);
    if (st.alert === "firing" && st.pulse) grp.setAttribute("data-new", "true");
    if (st.busy) grp.setAttribute("data-busy", "true");
    if (st.stale) grp.setAttribute("data-stale", "true");
    if (st.force) grp.classList.add(st.force);
    var att = isBox ? el("rect", { "class": "map-attention", rx: T.rsm }, grp) : null;
    var foc = n.type !== "third" ? el("rect", { "class": "map-focus", rx: T.rmd }, grp) : null;
    var sel = isBox ? el("path", { "class": "map-select" }, grp) : null;
    var body = el("rect", { "class": isBox ? "map-box" : n.type === "third" ? "map-third-party" : "map-segment", width: w, rx: T.rsm }, grp);
    var words = el("g", { "aria-hidden": "true", "pointer-events": "none" }, outer);
    if (isBox) {
      var HH = compact ? T.headC : T.head;
      el("rect", { "class": "map-box-head", x: 1, y: 1, width: w - 2, height: HH - 1 }, grp);
      var kt = el("text", { "class": "map-kind", x: P, y: HH / 2, "dominant-baseline": "central" }, words, n.kindTag);
      if (st.alert) {
        var ga = el("text", { "class": "map-glyph-alert", x: w - P, y: HH / 2, "dominant-baseline": "central", "text-anchor": "end" }, words, ({ firing: "▲", warning: "!", acknowledged: "△" })[st.alert]);
        cut(kt, w - 2 * P - ga.getComputedTextLength() - T.s1);
      } else cut(kt, w - 2 * P);
      y = HH + (compact ? T.s1 : T.s2);
      var nm = el("text", { "class": "map-name", x: P, y: y + T.md * 0.85 }, words, n.label);
      cut(nm, w - 2 * P);
      y += T.md * T.lead + T.s1;
      var gs = gaugesOf(n, st);
      if (!compact) {
        el("text", { "class": "map-sub", x: P, y: y + T.xs * 0.85 }, words, n.sub);
        y += T.xs * T.lead + T.s2;
      } else y += T.s1;
      var fo = el("foreignObject", { x: P, y: y, width: w - 2 * P, height: 1000 }, words);
      var stk = h("div", "stack"); fo.appendChild(stk);
      if (!gs) {
        /* No metric: "⊘ not monitored" in the gauges' place (Map: Gauges;
           Compact form). Drawn in the foreignObject as a text line of the
           map-sub look, so the box keeps one geometry; a text.map-sub in
           the handoff. */
        fo.remove();
        /* v0.6: backup storage has no figure and no mark; its room stays. */
        y += T.xs * T.lead;
        if (compact) { y += T.s2; }
        fo = null;
      } else if (compact) {
        var row = h("div", "gauge-mini-row", stk);
        gs.forEach(function (g) { row.appendChild(gaugeEl(g, true, st)); });
      } else gs.forEach(function (g) { stk.appendChild(gaugeEl(g, false, st)); });
      if (fo) {
        if (st.row && !compact) {
          /* v0.5 durability: a row whose end never cuts (screens/game,
             Map: Restore row, Encrypted row; 5.1's data-row="array"
             hook). st.row: { words, end, fill (null: no bar), paused }.
             The end's span holds its own " · ", so a wrapped end never
             leaves a separator hanging on the first line. */
          var rr = h("div", "map-progress", stk), rl = h("div", "map-progress-label", rr);
          rl.setAttribute("data-row", "array");
          rl.appendChild(document.createTextNode(st.row.words + (st.row.end ? " " : "")));
          if (st.row.end) h("span", "map-progress-end", rl, "· " + st.row.end);
          if (st.row.fill != null) {
            var rb = h("div", "progress", rr);
            if (st.row.paused) rb.setAttribute("data-paused", "true");
            h("div", "progress-fill", rb).style.width = st.row.fill + "%";
          }
        } else if (st.busy) {
          if (compact) { h("div", "progress", stk); stk.lastChild.appendChild(h("div", "progress-fill")).style.width = "40%"; }
          else { var pr = h("div", "map-progress", stk); h("div", "map-progress-label", pr, "Restarting"); var bar = h("div", "progress", pr); h("div", "progress-fill", bar).style.width = "40%"; }
        } else if (compact) {
          /* the bar's room is kept, so the layout never moves with a state */
          var keep = h("div", "progress", stk); keep.style.visibility = "hidden";
        }
        var fh = stk.getBoundingClientRect().height;
        fo.setAttribute("height", fh);
        y += fh;
      }
      y += compact ? T.s2 : P;
    } else if (n.type === "segment") {
      y = P;
      el("text", { "class": "map-kind", x: P, y: y + T.xs * 0.85 }, words, n.kindTag);
      y += T.xs * T.lead + T.s1;
      el("text", { "class": "map-name", x: P, y: y + T.md * 0.85 }, words, n.label);
      y += T.md * T.lead + T.s1;
      el("text", { "class": "map-sub", x: P, y: y + T.xs * 0.85 }, words, n.count);
      y += T.xs * T.lead + T.s1;
      el("text", { "class": "map-sub", x: P, y: y + T.xs * 0.85 }, words, n.local + " local (" + n.offset + ")");
      y += T.xs * T.lead + P;
    } else {
      y = P;
      el("text", { "class": "map-kind", x: P, y: y + T.xs * 0.85 }, words, "THIRD PARTY");
      y += T.xs * T.lead + T.s1;
      el("text", { "class": "map-name", x: P, y: y + T.md * 0.85 }, words, n.label);
      y += T.md * T.lead + T.s1;
      el("text", { "class": "map-sub", x: P, y: y + T.xs * 0.85 }, words, "Inbound events");
      y += T.xs * T.lead + P;
    }
    var hh = Math.round(y), f = T.focusOff;
    body.setAttribute("height", hh);
    if (foc) { foc.setAttribute("x", -f); foc.setAttribute("y", -f); foc.setAttribute("width", w + 2 * f); foc.setAttribute("height", hh + 2 * f); }
    if (att) { var a = T.attOff; att.setAttribute("x", -a); att.setAttribute("y", -a); att.setAttribute("width", w + 2 * a); att.setAttribute("height", hh + 2 * a); }
    if (sel) sel.setAttribute("d", brackets(-T.selOff, -T.selOff, w + T.selOff, hh + T.selOff));
    return { g: outer, hit: grp, w: w, h: hh, node: n };
  }
  function place(d, x, y) { d.x = x; d.y = y; d.g.setAttribute("transform", "translate(" + x + " " + y + ")"); }

  /* ---------- Frames (screens/game, Map: Frame head; 5.4) ------------ */
  function drawFrame(parent, s, x, y, w, hgt) {
    var isCloud = s === "cloud";
    var grp = el("g", isCloud ? { "class": "map-site", "data-kind": "cloud" } : { "class": "map-site", "data-site": s.id }, parent);
    el("rect", { "class": "map-site", x: x, y: y, width: w, height: hgt, rx: T.rsm }, grp);
    var P = T.sitePad, f = T.focusOff;
    if (!isCloud) {
      var hit = el("g", { "class": "map-site-hit", role: "button", tabindex: "-1", "aria-pressed": "false", "aria-label": s.label + ". Opens the Site tab." }, grp);
      el("rect", { "class": "map-focus", x: x - f, y: y - f, width: w + 2 * f, height: hgt + 2 * f, rx: T.rmd }, hit);
      el("path", { "class": "map-select", d: brackets(x - T.selOff, y - T.selOff, x + w + T.selOff, y + hgt + T.selOff) }, hit);
      el("rect", { "class": "map-site-head", x: x, y: y, width: w, height: T.siteHead }, hit);
    }
    var words = el("g", { "aria-hidden": "true", "pointer-events": "none" }, grp);
    var ty = y + T.s2;
    var kind = el("text", { "class": "map-site-kind", x: x + P, y: ty + T.xs * 0.85 }, words, isCloud ? "CLOUD" : s.kindTag);
    if (isCloud) return;
    if (s.here) {
      var here = el("text", { "class": "map-site-here", x: x + w - P, y: ty + T.xs * 0.85, "text-anchor": "end" }, words, "◉ YOU ARE HERE");
      cut(kind, w - 2 * P - here.getComputedTextLength() - T.s2);
    } else cut(kind, w - 2 * P);
    ty += T.xs * T.lead + T.s1;
    cut(el("text", { "class": "map-site-name", x: x + P, y: ty + T.md * 0.85 }, words, s.label), w - 2 * P);
    ty += T.md * T.lead + T.s1;
    var sub = el("text", { "class": "map-site-sub", x: x + P, y: ty + T.xs * 0.85 }, words, s.local + " local" + (s.power ? " ·" : ""));
    if (s.power) el("text", { "class": "map-power", "data-power": s.power, x: x + P + sub.getComputedTextLength() + T.s1, y: ty + T.xs * 0.85 }, words, "Power on");
    ty += T.xs * T.lead + T.s1;
    var cx = x + P;
    s.gear.forEach(function (gr) { var t = el("text", { "class": "map-gear", "data-status": gr.status, x: cx, y: ty + T.xs * 0.85 }, words, gr.word); cx += t.getComputedTextLength() + T.s3; });
  }

  /* ---------- Paths -------------------------------------------------- */
  /* An orthogonal polyline with its turns rounded by --map-line-radius. */
  function rounded(pts, r) {
    var d = "M" + pts[0][0] + " " + pts[0][1];
    for (var i = 1; i < pts.length - 1; i++) {
      var p = pts[i], a = pts[i - 1], b = pts[i + 1];
      var la = Math.hypot(p[0] - a[0], p[1] - a[1]), lb = Math.hypot(b[0] - p[0], b[1] - p[1]);
      var rr = Math.min(r, la / 2, lb / 2);
      if (rr < 0.5) { d += "L" + p[0] + " " + p[1]; continue; }
      var p1 = [p[0] - (p[0] - a[0]) / la * rr, p[1] - (p[1] - a[1]) / la * rr], p2 = [p[0] + (b[0] - p[0]) / lb * rr, p[1] + (b[1] - p[1]) / lb * rr];
      d += "L" + p1[0] + " " + p1[1] + "Q" + p[0] + " " + p[1] + " " + p2[0] + " " + p2[1];
    }
    var e = pts[pts.length - 1];
    return d + "L" + e[0] + " " + e[1];
  }
  function clean(pts) {
    var out = [pts[0]];
    for (var i = 1; i < pts.length; i++) { var q = out[out.length - 1]; if (Math.abs(q[0] - pts[i][0]) > 0.01 || Math.abs(q[1] - pts[i][1]) > 0.01) out.push(pts[i]); }
    var o2 = [out[0]];
    for (var j = 1; j < out.length - 1; j++) {
      var a = o2[o2.length - 1], p = out[j], b = out[j + 1];
      if ((Math.abs(a[0] - p[0]) < 0.01 && Math.abs(p[0] - b[0]) < 0.01) || (Math.abs(a[1] - p[1]) < 0.01 && Math.abs(p[1] - b[1]) < 0.01)) continue;
      o2.push(p);
    }
    o2.push(out[out.length - 1]);
    return o2;
  }
  /* The same polyline moved d sideways (left of travel is +). */
  function offset(pts, d) {
    if (!d) return pts;
    var n = [];
    for (var i = 0; i < pts.length - 1; i++) { var dx = pts[i + 1][0] - pts[i][0], dy = pts[i + 1][1] - pts[i][1], l = Math.hypot(dx, dy) || 1; n.push([dy / l, -dx / l]); }
    return pts.map(function (p, i) {
      var a = n[Math.max(0, i - 1)], b = n[Math.min(n.length - 1, i)];
      if (i === 0) return [p[0] + b[0] * d, p[1] + b[1] * d];
      if (i === pts.length - 1) return [p[0] + a[0] * d, p[1] + a[1] * d];
      return [p[0] + (a[0] + b[0]) * d, p[1] + (a[1] + b[1]) * d];
    });
  }
  function arrowD(P, Q) {
    var dx = P[0] - Q[0], dy = P[1] - Q[1], l = Math.hypot(dx, dy) || 1, ux = dx / l, uy = dy / l;
    var B = [P[0] - ux * T.s2, P[1] - uy * T.s2];
    return { d: "M" + P[0] + " " + P[1] + "L" + (B[0] - uy * T.s1) + " " + (B[1] + ux * T.s1) + "L" + (B[0] + uy * T.s1) + " " + (B[1] - ux * T.s1) + "Z", B: B };
  }

  /* ---------- Dots (5.3; motion.md, Decorative Dots) ----------------- */
  var trains = [], raf = null;
  function reduced() { return window.archgmSpec ? archgmSpec.reduced() : matchMedia("(prefers-reduced-motion: reduce)").matches; }
  function moving(L) { return L.running && !document.hidden && !reduced() && L.svg.isConnected; }
  function addTrain(parent, pts, cls, group, running, rev, phase0) {
    var segs = [], total = 0;
    if (rev) pts = pts.slice().reverse();
    for (var i = 1; i < pts.length; i++) { var sl = Math.hypot(pts[i][0] - pts[i - 1][0], pts[i][1] - pts[i - 1][1]); segs.push({ a: pts[i - 1], b: pts[i], l: sl, s: total }); total += sl; }
    var n = Math.floor(total / T.dotGap) + 1, circles = [];
    for (var k = 0; k < n; k++) { var c = el("circle", { "class": cls, r: T.dotR }, parent); if (group) c.setAttribute("data-group", group); circles.push(c); }
    var L = { segs: segs, len: total, circles: circles, running: running, svg: parent, phase0: phase0 || 0 };
    trains.push(L); placeDots(L, 0);
  }
  function at(L, d) {
    for (var i = 0; i < L.segs.length; i++) { var s = L.segs[i]; if (d <= s.s + s.l || i === L.segs.length - 1) { var t = s.l ? (d - s.s) / s.l : 0; return [s.a[0] + (s.b[0] - s.a[0]) * t, s.a[1] + (s.b[1] - s.a[1]) * t]; } }
  }
  function placeDots(L, phase) {
    L.circles.forEach(function (c, k) {
      var d = (phase + L.phase0) % T.dotGap + k * T.dotGap;
      if (d > L.len) { c.setAttribute("visibility", "hidden"); return; }
      c.removeAttribute("visibility"); var q = at(L, d); c.setAttribute("cx", q[0]); c.setAttribute("cy", q[1]);
    });
  }
  function frame(ts) {
    var any = false, phase = (ts / 1000 * T.speed) % T.dotGap;
    trains.forEach(function (L) { if (moving(L)) { any = true; placeDots(L, phase); } });
    raf = any ? requestAnimationFrame(frame) : null;
  }
  function startDots() { if (!raf && trains.some(moving)) raf = requestAnimationFrame(frame); }
  document.addEventListener("visibilitychange", startDots);

  /* ---------- Groups of lanes (screens/lanes, Strands: Groups) ------- */
  function groupsOf(S, by) {
    var g = {}, names = [], slot = {};
    function take(key, name) {
      if (slot[key] == null) { var k = names.length; slot[key] = k < 3 ? String(k + 1) : "other"; names.push({ key: key, name: name, group: slot[key] }); }
      return slot[key];
    }
    if (by === "journey") {
      S.segments.forEach(function (sg) { S.lanes.forEach(function (l) { if (l.seg === sg.id) g[l.id] = take("j:" + l.label, l.label); }); });
    } else {
      S.segments.forEach(function (sg) { S.lanes.forEach(function (l) { if (l.seg === sg.id) g[l.id] = take("s:" + sg.id, sg.label); }); });
    }
    S.lanes.forEach(function (l) { if (l.workload) g[l.id] = "internal"; if (l.third) g[l.id] = "third"; });
    var legend = [], seenG = {};
    names.forEach(function (n) { if (n.group !== "other") { legend.push(n); seenG[n.group] = 1; } });
    if (names.some(function (n) { return n.group === "other"; })) legend.push({ group: "other", name: "Other customers" });
    if (S.lanes.some(function (l) { return l.workload; })) legend.push({ group: "internal", name: "Internal traffic" });
    if (S.lanes.some(function (l) { return l.third; })) legend.push({ group: "third", name: "Third parties" });
    return { of: g, legend: legend };
  }
  var GROUP_ORDER = ["1", "2", "3", "other", "internal", "third"];

  /* ---------- A whole map ------------------------------------------- */
  /* opts: form ("full" | "compact"), view ("boxes" | "lanes"), by
     ("segment" | "journey"), route (a lane id), filter (a box id),
     states ({box id: {selected, alert, nodata, busy, stale, force}}),
     scroller ({w, h}: fit into a .map-scroller of that size), still. */
  function render(host, S, opts) {
    readTokens();
    opts = opts || {};
    var form = opts.view === "lanes" ? "compact" : (opts.form || "full"), compact = form === "compact";
    var Lay = layout(S), states = opts.states || {};
    host.innerHTML = "";
    var holder = host;
    if (opts.scroller) {
      holder = h("div", "map-scroller", host);
      holder.style.width = opts.scroller.w + "px"; holder.style.height = opts.scroller.h + "px";
    }
    var svg = el("svg", { "class": "map-canvas", role: "group", "aria-label": "Map" }, null);
    var desc = el("desc", {}, svg);
    desc.id = "mapdesc-" + Math.random().toString(36).slice(2);
    svg.setAttribute("aria-describedby", desc.id);
    holder.appendChild(svg);
    var defs = el("defs", {}, svg), pid = "grid-" + desc.id;
    var pat = el("pattern", { id: pid, width: T.s6, height: T.s6, patternUnits: "userSpaceOnUse" }, defs);
    el("circle", { "class": "map-grid-dot", cx: T.s6, cy: T.s6, r: 1 }, pat);
    var gridR = el("rect", { fill: "url(#" + pid + ")", "aria-hidden": "true" }, svg);
    var frameG = el("g", {}, svg), lineG = el("g", {}, svg), backG = el("g", {}, svg), tagG = el("g", { "aria-hidden": "true" }, svg), nodeG = el("g", {}, svg), markG = el("g", {}, svg);
    if (S.sites) S.boxes.forEach(function (b) { var s = S.sites.filter(function (x) { return x.id === b.site; })[0]; b.siteLabel = s ? s.label : ""; });
    var d = {};
    var col0 = S.segments.map(function (n) { return d[n.id] = drawNode(nodeG, n, form, states[n.id]); });
    var col0t = S.thirds.map(function (n) { return d[n.id] = drawNode(nodeG, n, form, states[n.id]); });
    S.boxes.forEach(function (n) { d[n.id] = drawNode(nodeG, n, form, states[n.id]); });
    var cw = compact ? T.wc : T.w, gapBase = compact ? T.colC : T.col, SP = S.sites ? T.sitePad : 0, rowGap = compact ? T.rowC : T.row;
    /* entries: which boxes the segments fan in to (Several entry boxes) */
    var entryLines = Lay.lines.filter(function (p) { return p.entry; });
    var segCallers = {};
    entryLines.forEach(function (p) { if (Lay.nodes[p.a].type === "segment") (segCallers[p.b] = segCallers[p.b] || []).push(p.a); });
    var trunks = Object.keys(segCallers).filter(function (b) { return segCallers[b].length > 1; });
    trunks.sort(function (x, y) { return Lay.cols[1].indexOf(Lay.cols[1].filter(function (i) { return i.id === x; })[0]) - Lay.cols[1].indexOf(Lay.cols[1].filter(function (i) { return i.id === y; })[0]); });
    var ownLines = entryLines.filter(function (p) { return trunks.indexOf(p.b) < 0 || Lay.nodes[p.a].type === "third"; });
    /* x: columns, a frame edge in a gap adds that frame's pad */
    var frameSpans = [];
    if (Lay.bands) Lay.bands.forEach(function (row) { row.forEach(function (sp) { frameSpans.push(sp); }); });
    var xs = [T.pad], x = T.pad + T.w;
    for (var c = 1; c <= Lay.maxCol; c++) {
      var gap = gapBase;
      if (c === 1 && trunks.length) gap = compact ? T.colC + (trunks.length + ownLines.length) * T.fanX : T.colFan + (trunks.length - 1) * T.fanX;
      if (c === 1 && !trunks.length && ownLines.length > 1 && compact) gap = T.colC + ownLines.length * T.fanX;
      if (frameSpans.some(function (sp) { return sp.last === c - 1; })) gap += SP;
      if (frameSpans.some(function (sp) { return sp.first === c; })) gap += SP;
      x += gap; xs.push(x); x += cw;
    }
    var W = x + SP + T.pad;
    /* y: stacks; with sites, band rows */
    function itemH(it) { return it.wp ? T.wpH : d[it.id].h; }
    function stackH(items) { return items.reduce(function (s, it) { return s + itemH(it); }, 0) + Math.max(0, items.length - 1) * rowGap; }
    var col0H = col0.reduce(function (s, n) { return s + n.h; }, 0) + Math.max(0, col0.length - 1) * T.row +
      (col0t.length ? T.groupGap + col0t.reduce(function (s, n) { return s + n.h; }, 0) + (col0t.length - 1) * T.row : 0);
    var wpY = {}, bottom = T.pad, frames = [];
    if (!Lay.bands) {
      var maxH = col0H;
      for (c = 1; c <= Lay.maxCol; c++) maxH = Math.max(maxH, stackH(Lay.cols[c]));
      for (c = 1; c <= Lay.maxCol; c++) {
        var yy = T.pad + (maxH - stackH(Lay.cols[c])) / 2;
        Lay.cols[c].forEach(function (it) { if (it.wp) wpY[it.id] = yy + T.wpH / 2; else place(d[it.id], xs[c], yy); yy += itemH(it) + rowGap; });
      }
      var y0 = T.pad + (maxH - col0H) / 2;
      col0.forEach(function (n) { place(n, T.pad, y0); y0 += n.h + T.row; });
      if (col0t.length) { y0 += T.groupGap - T.row; col0t.forEach(function (n) { place(n, T.pad, y0); y0 += n.h + T.row; }); }
      bottom = T.pad + maxH;
    } else {
      var top = T.pad;
      Lay.bands.forEach(function (row, r) {
        var inner = 0;
        for (c = 1; c <= Lay.maxCol; c++) inner = Math.max(inner, stackH(Lay.cols[c].filter(function (it) { return it.band === r; })));
        var by = top + T.siteHead + SP;
        for (c = 1; c <= Lay.maxCol; c++) {
          var items = Lay.cols[c].filter(function (it) { return it.band === r; }), yy2 = by + (inner - stackH(items)) / 2;
          items.forEach(function (it) { if (it.wp) wpY[it.id] = yy2 + T.wpH / 2; else place(d[it.id], xs[c], yy2); yy2 += itemH(it) + rowGap; });
        }
        var fh = T.siteHead + SP + inner + SP;
        row.forEach(function (sp) {
          var fx = xs[sp.first] - SP, fw = xs[sp.last] + cw + SP - fx;
          frames.push({ site: sp.site, x: fx, y: top, w: fw, h: fh, first: sp.first, last: sp.last });
        });
        top += fh + T.siteGap;
      });
      bottom = top - T.siteGap;
      var y1 = T.pad + T.siteHead + SP;
      col0.forEach(function (n) { place(n, T.pad, y1); y1 += n.h + T.row; });
      if (col0t.length) { y1 += T.groupGap - T.row; col0t.forEach(function (n) { place(n, T.pad, y1); y1 += n.h + T.row; }); }
      bottom = Math.max(bottom, y1 - T.row);
      frames.forEach(function (f) { drawFrame(frameG, f.site === "cloud" ? "cloud" : S.sites.filter(function (s) { return s.id === f.site; })[0], f.x, f.y, f.w, f.h); });
    }
    if (col0t.length || col0.length) bottom = Math.max(bottom, Math.max.apply(null, col0.concat(col0t).map(function (n) { return n.y + n.h; })));
    function mid(id) { var n = d[id]; return n.y + n.h / 2; }
    function outside(xa, xb) {
      /* the stretch [xa, xb] minus every frame's span */
      var a = xa, b = xb;
      frames.forEach(function (f) { if (f.x <= a && f.x + f.w > a) a = f.x + f.w; if (f.x < b && f.x + f.w >= b) b = f.x; });
      return b > a ? [a, b] : [xa, xb];
    }
    /* routes: each line's polyline (screens/game, Map: Line; Waypoints;
       Fan-in; Several entry boxes; Back line) */
    var routes = [];
    var ownIdx = 0;
    var segRight = T.pad + T.w;
    Lay.lines.forEach(function (p) {
      var R = { line: p, a: p.a, b: p.b };
      if (p.back) {
        var A = d[p.a], B = d[p.b], ca = Lay.col[p.a], cb = Lay.col[p.b], lo = Math.min(ca, cb), hi = Math.max(ca, cb), ymin = Infinity;
        S.boxes.forEach(function (n) { var cn = Lay.col[n.id]; if (cn >= lo && cn <= hi) ymin = Math.min(ymin, d[n.id].y); });
        frames.forEach(function (f) { if (f.first <= hi && f.last >= lo) ymin = Math.min(ymin, f.y); });
        /* leaves the caller's right edge, rises in the gap after its column,
           descends in the gap before the callee's, enters its left edge:
           never over a node, whatever stands above either box */
        var ytop = ymin - T.backLift, aR = A.x + A.w;
        var gapAfter = ca < Lay.maxCol ? xs[ca + 1] - aR : gapBase;
        var gapBefore = B.x - (cb - 1 === 0 ? xs[0] + T.w : xs[cb - 1] + cw);
        var rx = aR + gapAfter / 2 + T.s3, bx = B.x - gapBefore / 2;
        /* below the middle: a tag stands above its line, so the stretches
           beside a box stay clear of the tags of the lines at its middle;
           below a third party's shared entry when there is one */
        var shared = Lay.lines.some(function (q) { return q.entry && q.b === p.b && Lay.nodes[q.a].type === "third"; }) && trunks.indexOf(p.b) >= 0;
        var ay = mid(p.a) + T.s3, by = mid(p.b) + T.s3 * (shared ? 2 : 1);
        R.pts = [[aR, ay], [rx, ay], [rx, ytop], [bx, ytop], [bx, by], [B.x, by]];
        R.arc = true; R.tag = [(rx + bx) / 2, ytop];
        if (rx + T.pad > W) W = rx + T.pad;
      } else if (p.entry && !(p.wps && p.wps.length)) {
        var S0 = d[p.a], tgt = d[p.b], sx = S0.x + S0.w, sy = mid(p.a), ty = mid(p.b), tx = tgt.x;
        var ti = trunks.indexOf(p.b);
        if (ti >= 0 && Lay.nodes[p.a].type === "segment") {
          var vx = segRight + T.fanX * (ti + 1);
          R.pts = [[sx, sy], [vx, sy], [vx, ty], [tx, ty]]; R.fan = true;
          R.tagStretch = outside(vx, tx - T.s2); R.tagY = ty; R.tagOnce = p.b;
        } else {
          var vx2 = segRight + T.fanX * (trunks.length + 1 + ownIdx++);
          if (!compact && trunks.length === 0) vx2 = segRight + (tx - segRight) / 2;
          R.pts = [[sx, sy], [vx2, sy], [vx2, ty], [tx, ty]];
          R.tagStretch = outside(vx2, tx - T.s2); R.tagY = ty;
        }
      } else {
        var A2 = d[p.a], pts = [[A2.x + A2.w, mid(p.a)]];
        p.wps.forEach(function (w) { var c2 = Lay.col[p.a] + 1 + p.wps.indexOf(w); pts.push([xs[c2], wpY[w.id]], [xs[c2] + cw, wpY[w.id]]); });
        pts.push([d[p.b].x, mid(p.b)]);
        var full = [pts[0]];
        for (var i = 1; i < pts.length; i++) {
          var q = full[full.length - 1], nx = pts[i];
          if (i % 2 === 1 && Math.abs(q[1] - nx[1]) > 0.5) {
            /* a turn in the gap: near the earlier end, clear of its frame's pad */
            var inFrame = frames.some(function (f) { return q[0] >= f.x && q[0] <= f.x + f.w; });
            var tx2 = q[0] + (inFrame ? SP + T.s2 : T.fanX);
            if (i === 1 && p.entry) tx2 = segRight + T.fanX * (trunks.length + 1 + ownIdx++);
            full.push([tx2, q[1]], [tx2, nx[1]]);
          }
          full.push(nx);
        }
        R.pts = full;
        /* tag: on the first stretch between two columns outside every frame */
        var gx0 = full[0][0], last = full[full.length - 1];
        var gx1 = p.wps.length ? xs[Lay.col[p.a] + 1] : last[0];
        var st2 = outside(gx0, gx1 - T.s2);
        var turnX = full.length > 2 && Math.abs(full[1][1] - full[0][1]) < 0.5 && full[1][0] < gx1 ? full[1][0] : null;
        if (turnX != null && full[2] && Math.abs(full[2][0] - turnX) < 0.5) st2 = [Math.max(st2[0], turnX), st2[1]];
        R.tagStretch = st2; R.tagY = turnX != null ? full[2][1] : full[0][1];
      }
      R.pts = clean(R.pts);
      routes.push(R);
    });
    /* arcs and tags above the drawing: move its origin up */
    var minY = 0;
    routes.forEach(function (R) { if (R.arc) minY = Math.min(minY, R.tag[1] - T.md * 2 - T.pad / 2); });
    var H = bottom + T.pad;
    var vy = minY;
    /* lines first, back lines after them, both under the nodes */
    var words = [], tagsDrawn = {};
    var lanesOn = opts.view === "lanes", G = lanesOn ? groupsOf(S, opts.by || "segment") : null;
    function tag(parent, cx, yLine, text, backGlyph) {
      var bg = el("rect", { "class": "map-line-tag-bg" }, parent);
      var tx = el("text", { "class": "map-line-tag", x: cx, y: yLine, "text-anchor": "middle", "dominant-baseline": "central" }, parent);
      if (backGlyph) { el("tspan", { "class": "map-line-tag-back" }, tx, "↺ "); }
      el("tspan", {}, tx, compact ? "⊘" : "⊘ not monitored");
      var bb = tx.getBBox(), bh = bb.height + 2, bot = yLine - T.lift;
      tx.setAttribute("y", bot - bh / 2);
      bb = tx.getBBox();
      bg.setAttribute("x", bb.x - T.s1); bg.setAttribute("y", bot - bh); bg.setAttribute("width", bb.width + 2 * T.s1); bg.setAttribute("height", bh);
    }
    function label(id) { return Lay.nodes[id].label; }
    /* lanes: which groups use which line */
    var useBy = {};
    if (lanesOn) {
      S.lanes.forEach(function (l) {
        l.calls.forEach(function (c) {
          if (!c[0]) return;
          var R = routes.filter(function (r) { return (r.a === c[0] && r.b === c[1]) || (r.a === c[1] && r.b === c[0]); })[0];
          if (!R) return;
          (useBy[R.line.key] = useBy[R.line.key] || {})[G.of[l.id]] = (useBy[R.line.key][G.of[l.id]] || []).concat([l.id]);
        });
      });
    }
    var routeLane = lanesOn && opts.route ? S.lanes.filter(function (l) { return l.id === opts.route || l.seg === opts.route; }) : [];
    var filterLanes = lanesOn && opts.filter ? S.lanes.filter(function (l) { return l.calls.some(function (c) { return c[1] === opts.filter; }); }).map(function (l) { return l.id; }) : null;
    /* a fan-in's lines share one strand order, so their strands lie side by side on the trunk */
    var fanGroups = {};
    if (lanesOn) routes.forEach(function (R) { if (R.fan) { var gs = Object.keys(useBy[R.line.key] || {}); (fanGroups[R.b] = fanGroups[R.b] || {}); gs.forEach(function (g) { fanGroups[R.b][g] = 1; }); } });
    routes.forEach(function (R) {
      var p = R.line, parent = R.arc ? backG : lineG, gL = el("g", { "aria-hidden": "true", "class": lanesOn ? "lane-line" : null }, parent);
      if (!lanesOn) gL.removeAttribute("class");
      var pts = R.pts, end = pts[pts.length - 1], prev = pts[pts.length - 2];
      var ar = arrowD(end, prev), body = pts.slice(0, -1).concat([ar.B]);
      var startTrim = null;
      if (p.both) { var ar2 = arrowD(pts[0], pts[1]); startTrim = ar2; body = [ar2.B].concat(body.slice(1)); }
      if (!lanesOn) {
        var path = el("path", { "class": "map-line", d: rounded(body, T.radius) }, gL);
        if (R.fan) path.setAttribute("data-fan", "true");
        if (R.arc) path.setAttribute("data-back", "true");
        if (p.both) path.setAttribute("data-both", "true");
      } else {
        var used = useBy[p.key] || {}, gs = GROUP_ORDER.filter(function (g) { return used[g]; });
        var allG = R.fan ? GROUP_ORDER.filter(function (g) { return fanGroups[R.b][g]; }) : gs;
        var step = T.laneW + T.laneGap;
        gs.forEach(function (g) {
          var k = allG.indexOf(g), off = (k - (allG.length - 1) / 2) * step;
          var sp = offset(pts, off);
          var s = el("path", { "class": "lane-strand", "data-group": g, d: rounded(sp, T.radius) }, gL);
          var lanesHere = used[g];
          var dim = (routeLane.length && true) || (filterLanes && !lanesHere.some(function (id) { return filterLanes.indexOf(id) >= 0; }));
          if (dim) s.setAttribute("data-dim", "true");
          else addTrain(gL, sp, "lane-dot", g, S.status === "running" && !opts.still, false);
        });
      }
      el("path", { "class": "map-line-arrow", d: ar.d }, gL);
      if (startTrim) el("path", { "class": "map-line-arrow", "data-end": "start", d: startTrim.d }, gL);
      if (!lanesOn) {
        addTrain(gL, body, "map-dot", null, S.status === "running" && !opts.still, !!R.arc && false);
        if (p.both) addTrain(gL, body, "map-dot", null, S.status === "running" && !opts.still, true, T.dotGap / 2);
      }
      /* tag ("⊘" alone in the compact form; none in the Lanes view) */
      if (!lanesOn) {
        /* tags after every line, back lines included: a line crossing a tag passes under it */
        if (R.arc) tag(tagG, R.tag[0], R.tag[1], null, true);
        else if (!(R.tagOnce && tagsDrawn[R.tagOnce])) { tag(tagG, (R.tagStretch[0] + R.tagStretch[1]) / 2, R.tagY, null, false); if (R.tagOnce) tagsDrawn[R.tagOnce] = 1; }
      }
    });
    /* entry stubs of internal traffic (Strands: Entry stubs) */
    if (lanesOn) S.lanes.forEach(function (l) {
      if (!l.workload) return;
      var b = d[l.calls[0][1]], y = b.y + b.h / 2 + (T.laneW + T.laneGap) * 2;
      var sp = [[b.x - T.s4, y], [b.x, y]];
      var s = el("path", { "class": "lane-strand", "data-group": "internal", d: rounded(sp, 0) }, lineG);
      if (routeLane.length && routeLane[0].id !== l.id || (filterLanes && filterLanes.indexOf(l.id) < 0)) s.setAttribute("data-dim", "true");
    });
    /* a shown route, over the strands, with its order marks (Route on the Map) */
    if (routeLane.length) {
      var places = {}, n = 0;
      routeLane.forEach(function (l) {
        l.calls.forEach(function (c) {
          n++;
          (places[c[1]] = places[c[1]] || []).push(l.calls.indexOf(c) + 1);
          if (!c[0]) { var b = d[c[1]], y = b.y + b.h / 2 + (T.laneW + T.laneGap) * 2; el("path", { "class": "lane-strand", "data-route": "true", d: "M" + (b.x - T.s4) + " " + y + "H" + b.x }, lineG); return; }
          var R = routes.filter(function (r) { return (r.a === c[0] && r.b === c[1]) || (r.a === c[1] && r.b === c[0]); })[0];
          el("path", { "class": "lane-strand", "data-route": "true", d: rounded(R.pts, T.radius) }, lineG);
        });
      });
      if (routeLane.length === 1) Object.keys(places).forEach(function (id) {
        var b = d[id], txt = places[id].join(" · ");
        var gO = el("g", { "class": "lane-order", "aria-hidden": "true" }, markG);
        var r = el("rect", { rx: T.rsm }, gO);
        var t = el("text", { "class": "lane-order-text", x: b.x + T.s1, y: b.y - T.s1, "dominant-baseline": "auto" }, gO, txt);
        var bb = t.getBBox();
        t.setAttribute("x", b.x); t.setAttribute("y", b.y - T.s1 - 2);
        bb = t.getBBox();
        r.setAttribute("x", bb.x - T.s1); r.setAttribute("y", bb.y - 1); r.setAttribute("width", bb.width + 2 * T.s1); r.setAttribute("height", bb.height + 2);
      });
    }
    /* description (Map: Line description) */
    routes.filter(function (R) { return R.line.entry; }).sort(function (x, y) { return (Lay.nodes[x.a].type === "third") - (Lay.nodes[y.a].type === "third"); }).forEach(function (R) {
      words.push(Lay.nodes[R.a].type === "third" ? label(R.a) + ", third party, to " + label(R.b) + ", not monitored." : label(R.a) + " to " + label(R.b) + ", not monitored.");
    });
    routes.filter(function (R) { return !R.line.entry; }).forEach(function (R) {
      var p = R.line;
      words.push(p.back ? label(p.a) + " calls back to " + label(p.b) + ", a circular dependency, not monitored." : p.both ? label(p.a) + " to " + label(p.b) + ", and back, not monitored." : label(p.a) + " to " + label(p.b) + ", not monitored.");
    });
    desc.textContent = "Lines, in the direction of requests: " + words.join(" ");
    var VH = H - vy;
    gridR.setAttribute("x", 0); gridR.setAttribute("y", vy); gridR.setAttribute("width", W); gridR.setAttribute("height", VH);
    svg.setAttribute("viewBox", "0 " + vy + " " + W + " " + VH);
    var scale = 1;
    if (opts.scroller) {
      scale = Math.max(T.minScale, Math.min(1, opts.scroller.w / W, opts.scroller.h / VH));
      if (W * scale > opts.scroller.w + 1 || VH * scale > opts.scroller.h + 1) { holder.setAttribute("data-pannable", "true"); pan(holder); }
    }
    svg.setAttribute("width", W * scale); svg.setAttribute("height", VH * scale);
    var order = [].slice.call(svg.querySelectorAll(".map-site-hit, .map-segment-hit, .map-box-hit"));
    if (order.length) order[0].setAttribute("tabindex", "0");
    startDots();
    return { svg: svg, W: W, H: VH, scale: scale, description: desc.textContent, names: function (id) { return boxName(Lay.nodes[id], states[id]); }, groups: G, layout: Lay, d: d, hasBack: routes.some(function (R) { return R.arc; }) };
  }
  /* Press and drag on the canvas, not on a node, pans (Map: Fit: Pan). */
  function pan(sc) {
    var start = null;
    sc.addEventListener("pointerdown", function (e) {
      if (e.target.closest(".map-box-hit, .map-segment-hit, .map-site-hit")) return;
      start = { x: e.clientX, y: e.clientY, l: sc.scrollLeft, t: sc.scrollTop }; sc.setAttribute("data-panning", "true"); sc.setPointerCapture(e.pointerId);
    });
    sc.addEventListener("pointermove", function (e) { if (!start) return; sc.scrollLeft = start.l - (e.clientX - start.x); sc.scrollTop = start.t - (e.clientY - start.y); });
    function end() { start = null; sc.removeAttribute("data-panning"); }
    sc.addEventListener("pointerup", end); sc.addEventListener("pointercancel", end);
  }
  /* One box alone, for a state's case. */
  function renderBox(host, n, form, st) {
    readTokens();
    host.innerHTML = "";
    var svg = el("svg", { "class": "map-canvas", role: "group", "aria-label": "Map" }, null);
    host.appendChild(svg);
    var g = el("g", {}, svg), dn = drawNode(g, n, form, st), m = T.selOff + T.s4;
    place(dn, m, m);
    svg.setAttribute("width", dn.w + 2 * m); svg.setAttribute("height", dn.h + 2 * m);
    svg.setAttribute("viewBox", "0 0 " + (dn.w + 2 * m) + " " + (dn.h + 2 * m));
    return boxName(n, st);
  }
  /* A strand's sample (4.41: .lane-swatch, an inline SVG). */
  function swatch(group) {
    var s = document.createElementNS(SVG, "svg");
    s.setAttribute("class", "lane-swatch"); s.setAttribute("aria-hidden", "true");
    s.setAttribute("viewBox", "0 0 24 8"); s.setAttribute("preserveAspectRatio", "none");
    el("path", { "class": "lane-strand", "data-group": group, d: "M0 4H24" }, s);
    return s;
  }

  /* The map bar (screens/game, Map: Map key; ui_common.css 4.41).
     o: view ("boxes" | "lanes"), form ("full" | "compact"), back (the
     map has a back line), legend (the Lanes view's groups), dots
     (pressed), force ({selector: class}).                              */
  function term(w) { return '<button type="button" class="term" aria-expanded="false">' + w + "</button>"; }
  function mapBar(o) {
    var bar = document.createElement("div");
    bar.className = "map-bar";
    var lg = '<p class="map-bar-legend" id="' + (o.id || "mb") + '-legend">';
    if (o.view === "obs") lg += "";
    else if (o.view === "lanes") {
      lg += o.legend.map(function (g) {
        var name = g.group === "internal" || g.group === "third" ? term(g.name) : g.name;
        return '<span class="legend-item"><span data-swatch="' + g.group + '"></span>' + name + "</span>";
      }).join("") + " · ⊘ " + term("not monitored");
    } else {
      lg += "■ " + term("stopped") + " · ⊘ " + term("not monitored") + " · ▲ " + term("critical") + " · ! " + term("warning") + " · △ " + term("acknowledged") + (o.back ? " · ↺ " + term("calls back") : "");
    }
    lg += "</p>";
    var ctl = '<div class="map-bar-controls">' +
      '<div class="seg-control view-switch" role="group" aria-label="Map view"><button type="button" class="seg-option" aria-pressed="' + (!o.view || o.view === "boxes") + '">Boxes</button><button type="button" class="seg-option" aria-pressed="' + (o.view === "lanes") + '">Lanes</button><button type="button" class="seg-option" aria-pressed="' + (o.view === "obs") + '">Observability' + (o.badge || "") + "</button></div>" +
      (o.view === "lanes" || o.view === "obs" ? "" : '<div class="seg-control view-switch" role="group" aria-label="Box form"><button type="button" class="seg-option" aria-pressed="' + (o.form !== "compact") + '">Full</button><button type="button" class="seg-option" aria-pressed="' + (o.form === "compact") + '">Compact</button></div>') +
      (o.view === "obs" ? "" : '<button type="button" class="btn btn-quiet btn-sm" aria-pressed="true">Moving dots</button>') + "</div>";
    bar.innerHTML = lg + ctl;
    [].forEach.call(bar.querySelectorAll("[data-swatch]"), function (s) { s.replaceWith(swatch(s.getAttribute("data-swatch"))); });
    if (o.force) Object.keys(o.force).forEach(function (sel) { var e = bar.querySelector(sel); if (e) e.classList.add(o.force[sel]); });
    return bar;
  }

  window.MapV06 = { render: render, mapBar: mapBar, term: term, renderBox: renderBox, swatch: swatch, groupsOf: groupsOf, layout: layout, boxName: boxName,
    fixtures: { example: example, backVariant: backVariant, bands: bands, large: large },
    make: { server: server, database: database, objectCloud: objectCloud, nas: nas, gg: gg },
    restart: function () { trains = trains.filter(function (L) { return L.svg.isConnected; }); startDots(); } };
})();
