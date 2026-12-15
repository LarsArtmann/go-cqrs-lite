globalThis.Lineage = (() => {
  const esc = (s) =>
    String(s).replace(
      /[&<>"']/g,
      (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c],
    );
  const UNGROUPED = "ungrouped";
  const PALETTE = {
    light: ["#7c8f6f", "#5e7a9b", "#b8915a", "#9c6b50", "#6e6479", "#bfc0c0"],
    dark: ["#9db08c", "#7f9cc0", "#d4ab72", "#bd8667", "#958aa8", "#bfc0c0"],
  };
  let graphSeq = 0;
  const KINDS = { command: "cmd", event: "evt", query: "qry" };
  const unique = (xs) => [...new Set(xs)];

  function buildIndex(catalog) {
    const service = catalog.services[0] || {
      id: "service",
      name: "Service",
      commands: [],
      events: [],
      queries: [],
    };
    const all = [...service.commands, ...service.events, ...service.queries];
    const byId = new Map(all.map((m) => [m.id, m]));
    const declared = (catalog.domains || []).map((d, i) => ({
      id: d.id,
      name: d.name,
      summary: d.summary || "",
      order: i,
    }));
    const declaredOf = new Map();
    for (const d of catalog.domains || [])
      for (const p of d.dataProducts || []) declaredOf.set(p, d.id);
    const entities = new Map((catalog.entities || []).map((e) => [e.id, e]));
    const objects = (catalog.dataProducts || [])
      .filter((p) => !p.hidden)
      .map((p) => ({
        id: p.id,
        name: p.name,
        summary: p.summary || "",
        entity: entities.get(p.name) || {},
        declared: declaredOf.has(p.id),
        domain: declaredOf.get(p.id) || UNGROUPED,
        feeds: (p.inputs || []).map((r) => r.id).filter((id) => byId.get(id)?.kind === "event"),
        queries: (p.outputs || []).map((r) => r.id).filter((id) => byId.get(id)?.kind === "query"),
      }));
    const objOf = new Map(objects.map((o) => [o.id, o]));
    const colorOf = (id) => {
      const i =
        id === UNGROUPED
          ? PALETTE.light.length - 1
          : declared.findIndex((d) => d.id === id) % (PALETTE.light.length - 1);
      return { light: PALETTE.light[i], dark: PALETTE.dark[i] };
    };
    const commandsOf = () => all.filter((m) => m.kind === "command");
    const evtHome = new Map();
    const events = all
      .filter((m) => m.kind === "event")
      .map((e) => {
        const feeds = objects.filter((o) => o.feeds.includes(e.id)).map((o) => o.id);
        const tally = new Map();
        for (const id of feeds)
          tally.set(objOf.get(id).domain, (tally.get(objOf.get(id).domain) || 0) + 1);
        const best = [...tally.entries()].sort((a, b) => b[1] - a[1] || rank(a[0]) - rank(b[0]));
        const sent = (catalog.domains || []).find((d) =>
          (d.sends || []).some((r) => r.id === e.id),
        )?.id;
        const sibling = commandsOf()
          .flatMap((c) => (c.triggers || []).map((r) => r.id))
          .find((id) => id !== e.id && evtHome.get(id) && evtHome.get(id) !== UNGROUPED);
        const home =
          best[0] && best[0][0] !== UNGROUPED
            ? best[0][0]
            : sent || evtHome.get(sibling) || UNGROUPED;
        evtHome.set(e.id, home);
        return {
          id: e.id,
          raw: e,
          home,
          feeds,
          crossing: feeds.some((id) => objOf.get(id).domain !== home),
          triggers: (e.triggers || [])
            .map((r) => r.id)
            .filter((id) => byId.get(id)?.kind === "command"),
        };
      });
    function rank(id) {
      return id === UNGROUPED ? 99 : declared.findIndex((d) => d.id === id);
    }
    const evtOf = new Map(events.map((e) => [e.id, e]));
    const commands = all
      .filter((m) => m.kind === "command")
      .map((c) => {
        const emits = (c.triggers || []).map((r) => r.id).filter((id) => evtOf.has(id));
        return {
          id: c.id,
          raw: c,
          emits,
          home: evtOf.get(emits[0])?.home || UNGROUPED,
          visible: emits.some((id) => evtOf.get(id).feeds.length > 0),
          reaction: false,
        };
      });
    const cmdOf = new Map(commands.map((c) => [c.id, c]));
    for (const e of events) e.triggers = e.triggers.filter((id) => cmdOf.has(id));
    for (const e of events) for (const id of e.triggers) cmdOf.get(id).reaction = true;
    for (const e of events)
      e.emittedBy = commands.filter((c) => c.emits.includes(e.id)).map((c) => c.id);
    const queries = all
      .filter((m) => m.kind === "query")
      .map((q) => {
        const object = objects.find((o) => o.queries.includes(q.id));
        return {
          id: q.id,
          raw: q,
          object: object?.id || "",
          domain: object?.domain || UNGROUPED,
          linked: !!object,
        };
      });
    const domains = [...declared];
    domains.push({
      id: UNGROUPED,
      name: "Ungrouped",
      summary: "No business domain claims these objects or events yet.",
      order: declared.length,
    });
    for (const d of domains) {
      d.color = colorOf(d.id);
      d.objects = objects.filter((o) => o.domain === d.id);
      d.queries = queries.filter((q) => q.domain === d.id);
      d.events = events.filter((e) => e.home === d.id);
      d.commands = commands.filter((c) => c.home === d.id);
      d.incoming = unique(d.objects.flatMap((o) => o.feeds)).filter(
        (id) => evtOf.get(id).home !== d.id,
      );
    }
    const labels = (id) => byId.get(id)?.labels || {};
    return {
      service,
      all,
      byId,
      labels,
      objects,
      objOf,
      events,
      evtOf,
      commands,
      cmdOf,
      queries,
      domains,
      domainOf: (id) => domains.find((d) => d.id === id),
    };
  }

  const kindOf = (idx, id) =>
    idx.cmdOf.has(id)
      ? "cmd"
      : idx.evtOf.has(id)
        ? "evt"
        : idx.objOf.has(id)
          ? "obj"
          : idx.queries.some((q) => q.id === id)
            ? "qry"
            : "dom";
  const hrefOf = (idx, id) => {
    const k = kindOf(idx, id);
    return `#/${k === "qry" ? "query" : k === "dom" ? "domain" : k === "obj" ? "object" : k === "evt" ? "event" : "command"}/${id}`;
  };
  const href = (kind, id) =>
    `#/${kind === "qry" ? "query" : kind === "obj" ? "object" : kind === "evt" ? "event" : kind === "dom" ? "domain" : "command"}/${id}`;
  const ref = (kind, id, extra = "") =>
    `<a class="ref k-${kind}" href="${href(kind, id)}"${extra}>${esc(id)}</a>`;
  const textW = (s, per) =>
    [...String(s)].reduce(
      (w, ch) =>
        w +
        (ch === "i" || ch === "l" || ch === "." || ch === ":" || ch === "'"
          ? per - 2.4
          : ch === "m" || ch === "W"
            ? per + 3
            : per),
      0,
    );
  const accessOf = (idx, id) => idx.labels(id).access || "";

  function size(n, idx) {
    if (n.rows) {
      const w = Math.max(
        textW(n.name || n.id, 7.4) + 28,
        ...n.rows.map(
          (id) =>
            textW(id, 7.3) + 26 + (accessOf(idx, id) ? textW(accessOf(idx, id), 5.9) + 22 : 0),
        ),
      );
      return { w: Math.ceil(Math.max(170, w)), h: n.rows.length ? 27 + 19 * n.rows.length : 30 };
    }
    return {
      w: Math.ceil(
        Math.max(
          n.min ?? 120,
          textW(n.label || n.id, 7.3) + 32 + (n.badge ? textW(n.badge, 5.9) + 22 : 0),
        ),
      ),
      h: 28,
    };
  }

  function layout(idx, nodes, edges, titles, opt = {}) {
    const G = opt.gutter ?? 0,
      HEAD = 36,
      BACK = edges.some((e) => e.back) ? 46 : 0,
      GAP = opt.colGap ?? 56,
      RG = 10,
      PAD = 14,
      PADB = 14;
    const byId = new Map(nodes.map((n) => [n.id, n]));
    for (const n of nodes) Object.assign(n, size(n, idx));
    const cols = titles.map((title, i) => ({
      title,
      nodes: nodes.filter((n) => n.col === i),
      width: 0,
    }));
    const pos = new Map(nodes.map((n, i) => [n.id, i]));
    const mean = (n, dir) => {
      const xs = edges
        .filter((e) => (dir > 0 ? e.to === n.id : e.from === n.id))
        .map((e) => pos.get(dir > 0 ? e.from : e.to));
      return xs.length ? xs.reduce((a, b) => a + b) / xs.length : pos.get(n.id);
    };
    const sortBand = (list, dir) =>
      list.sort(
        (a, b) =>
          (a.band ?? 0) - (b.band ?? 0) ||
          (a.ext ? 1 : 0) - (b.ext ? 1 : 0) ||
          mean(a, dir) - mean(b, dir) ||
          pos.get(a.id) - pos.get(b.id),
      );
    for (let round = 0; round < 2; round++) {
      for (const c of cols) sortBand(c.nodes, 1);
      nodes.forEach((n, i) => pos.set(n.id, i));
      cols.forEach((c) => c.nodes.forEach((n, i) => pos.set(n.id, i)));
      for (const c of [...cols].reverse()) sortBand(c.nodes, -1);
      cols.forEach((c) => c.nodes.forEach((n, i) => pos.set(n.id, i)));
    }
    for (const c of cols) {
      sortBand(c.nodes, 1);
      c.nodes.forEach((n, i) => pos.set(n.id, i));
    }
    let H;
    const bands = [...new Set(nodes.map((n) => n.band ?? 0))].map((b) => ({
      band: b,
      top: 0,
      h: 0,
    }));
    if (opt.bands) {
      let y = HEAD + BACK;
      for (const b of bands) {
        b.top = y;
        const ns = nodes.filter((n) => (n.band ?? 0) === b.band);
        b.h = Math.max(
          34,
          ...cols.map((c) =>
            c.nodes.filter((n) => (n.band ?? 0) === b.band).reduce((s, n) => s + n.h + RG, -RG),
          ),
        );
        for (const c of cols) {
          const list = c.nodes.filter((n) => (n.band ?? 0) === b.band);
          const total = list.reduce((s, n) => s + n.h + RG, -RG);
          const gap = list.length > 1 ? Math.min(46, (b.h - total) / (list.length - 1)) : 0;
          let cy = b.top + (b.h - total - gap * (list.length - 1)) / 2;
          for (const n of list) {
            n.y = cy;
            cy += n.h + RG + gap;
          }
        }
        y += b.h + 30;
      }
      H = y - 30 + PADB;
      let bx = G || PAD;
      for (const c of cols) {
        c.width = Math.max(...c.nodes.map((n) => n.w), 100);
        c.x = bx;
        bx += c.width + GAP;
        c.nodes.forEach((n) => {
          n.x = c.x;
        });
      }
    } else {
      H = 0;
      let x = G;
      for (const c of cols) {
        c.width = Math.max(...c.nodes.map((n) => n.w), 100);
        c.x = x;
        x += c.width + GAP;
        let y = HEAD + BACK;
        let seenExt = false;
        for (const n of c.nodes) {
          if (n.ext && !seenExt && c.nodes.some((m) => !m.ext)) {
            y += 34;
            n.sep = y - 16;
          }
          seenExt = seenExt || n.ext;
          n.x = c.x;
          n.y = y;
          y += n.h + RG;
        }
        c.bottom = y - RG;
        H = Math.max(H, c.bottom + PADB);
      }
    }
    const W = Math.round(
      (G ? G : PAD) + cols.reduce((s, c) => s + c.width, 0) + GAP * (cols.length - 1) + PADB,
    );
    const side = (id, dir) => edges.filter((e) => (dir > 0 ? e.from === id : e.to === id));
    const offs = new Map();
    for (const n of nodes)
      for (const dir of [1, -1]) {
        const list = side(n.id, dir)
          .filter((e) => !e.back)
          .sort(
            (a, b) =>
              (byId.get(dir > 0 ? a.to : a.from)?.y ?? 0) -
              (byId.get(dir > 0 ? b.to : b.from)?.y ?? 0),
          );
        const spread = Math.min(n.h - 14, Math.max(0, list.length - 1) * 13);
        list.forEach((e, i) =>
          offs.set(
            e,
            n.y + n.h / 2 - spread / 2 + (list.length > 1 ? (i * spread) / (list.length - 1) : 0),
          ),
        );
      }
    let back = 0;
    edges.forEach((e, i) => {
      if (e.back) {
        const dy = byId.get(e.to).y - byId.get(e.from).y;
        e.lift = (Math.max(0, dy) / 2 + 26) / 0.75 + (i % 4) * 9;
        back = Math.max(back, 12 - ((byId.get(e.from).y + byId.get(e.to).y) / 2 - 0.75 * e.lift));
      }
    });
    for (const n of nodes) n.y += back;
    const paths = edges.map((e, i) => {
      const a = byId.get(e.from),
        b = byId.get(e.to);
      if (e.back) {
        const m = (a.y + b.y) / 2 - e.lift;
        const d = [
          `M${a.x + a.w / 2 - 6},${a.y}`,
          `C${a.x + a.w / 2 - 6},${m},${b.x + b.w / 2 + 6},${m},${b.x + b.w / 2 + 6},${b.y - 1}`,
        ];
        return { ...e, d: d.join(" "), marker: "down" };
      }
      const x1 = a.x + a.w,
        y1 = offs.get(e) ?? a.y + a.h / 2,
        x2 = b.x,
        y2 = offs.get(e) ?? b.y + b.h / 2;
      const dx = Math.max(24, (x2 - x1) / 2);
      return {
        ...e,
        d: `M${x1},${y1}C${x1 + dx},${y1} ${x2 - dx},${y2} ${x2},${y2}`,
        marker: "right",
      };
    });
    return { W, H: H + back, cols, nodes, edges: paths, bands: opt.bands ? bands : [] };
  }

  function svg(idx, spec, opt = {}) {
    const { W, H, cols, nodes, edges, bands } = spec;
    const sid = "g" + ++graphSeq;
    const out = [
      `<svg class="graph" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" role="group" aria-labelledby="${sid}-t"><title id="${sid}-t">${esc(opt.title)}</title>`,
      `<defs><marker id="${sid}-r" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0 0L10 5L0 10z" class="mk"/></marker><marker id="${sid}-d" viewBox="0 0 10 10" refX="5" refY="9" markerWidth="7" markerHeight="7" orient="0"><path d="M0 0L10 0L5 10z" class="mk"/></marker></defs>`,
    ];
    const G = opt.gutter ?? 0;
    for (const b of bands) {
      const d = idx.domains[b.band];
      if (!d) continue;
      out.push(
        `<g class="band"><rect x="${G - 18}" y="${b.top}" width="3" height="${b.h}" rx="1.5" style="--dom:${d.color.light};--dom-dark:${d.color.dark}"/><text x="${G - 28}" y="${b.top + b.h / 2}" class="band-name">${esc(d.name)}</text><text x="${G - 28}" y="${b.top + b.h / 2 + 17}" class="band-meta">${d.objects.length} ${d.objects.length === 1 ? "object" : "objects"}</text></g>`,
      );
    }
    cols.forEach((c, i) => {
      out.push(
        `<text x="${c.x}" y="${24}" class="col-title">${esc(c.title)}</text><text x="${c.x + c.width}" y="${24}" class="col-count">${c.nodes.length}</text>`,
      );
      const sep = c.nodes.find((n) => n.sep !== undefined);
      if (sep)
        out.push(
          `<line x1="${c.x - 8}" x2="${c.x + c.width + 8}" y1="${sep.sep}" y2="${sep.sep}" class="sep"/><text x="${c.x}" y="${sep.sep - 5}" class="sep-label">in another domain</text>`,
        );
    });
    for (const e of edges)
      out.push(
        `<g class="edge e-${e.kind}${e.back ? " e-back" : ""}" data-from="${esc(e.from)}" data-to="${esc(e.to)}"><path d="${e.d}" class="line" marker-end="url(#${sid}-${e.marker})"/><path d="${e.d}" class="hit"/></g>`,
      );
    for (const n of nodes) {
      const d = idx.domainOf(n.domain);
      const color = d ? `${d.color.light};--dom-dark:${d.color.dark}` : "#bfc0c0";
      const g = [
        `<g class="node k-${n.kind}${n.focal ? " focal" : ""}${n.ext ? " ext" : ""}" data-node="${esc(n.id)}" data-href="${href(n.kind === "qry" ? "qry" : n.kind, n.id)}" tabindex="0"><title>${esc(n.tip || n.id)}</title>`,
      ];
      g.push(
        `<rect x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" rx="7" class="box"/>`,
        `<rect x="${n.x + 0.5}" y="${n.y + 6}" width="3" height="${Math.max(8, n.h - 12)}" rx="1.5" class="bar" style="--dom:${color}"/>`,
      );
      if (n.rows) {
        g.push(
          `<text x="${n.x + 15}" y="${n.y + 18}" class="n-name">${esc(n.name || n.id)}</text>`,
        );
        n.rows.forEach((id, i) => {
          const y = n.y + 27 + i * 19;
          const acc = accessOf(idx, id);
          if (i)
            g.push(
              `<line x1="${n.x + 12}" x2="${n.x + n.w - 10}" y1="${y}" y2="${y}" class="rowline"/>`,
            );
          if (id === opt.focal)
            g.push(
              `<rect x="${n.x + 4}" y="${y + 0.5}" width="${n.w - 8}" height="18" rx="4" class="row-focal"/>`,
            );
          g.push(
            `<text x="${n.x + 15}" y="${y + 13.5}" class="n-row${id === opt.focal ? " is-focal" : ""}">${esc(id)}</text>`,
          );
          if (acc)
            g.push(
              `<text x="${n.x + n.w - 12}" y="${y + 13.5}" class="n-acc" text-anchor="end">${esc(acc)}</text>`,
            );
        });
      } else {
        g.push(
          `<text x="${n.x + 15}" y="${n.y + n.h / 2 + 4}" class="n-label">${esc(n.label || n.id)}</text>`,
        );
        if (n.badge)
          g.push(
            `<text x="${n.x + n.w - 12}" y="${n.y + n.h / 2 + 4}" class="n-acc" text-anchor="end">${esc(n.badge)}</text>`,
          );
      }
      g.push("</g>");
      out.push(g.join(""));
    }
    out.push("</svg>");
    return out.join("");
  }

  function related(dom, id) {
    const up = new Set([id]),
      down = new Set([id]);
    const walk = (set, dir) => {
      const q = [id];
      while (q.length) {
        const c = q.pop();
        for (const e of dom.querySelectorAll(
          `.edge[data-${dir > 0 ? "from" : "to"}="${CSS.escape(c)}"]`,
        )) {
          const o = dir > 0 ? e.dataset.to : e.dataset.from;
          if (!set.has(o)) {
            set.add(o);
            q.push(o);
          }
        }
      }
    };
    walk(up, -1);
    walk(down, 1);
    return { all: new Set([...up, ...down]), up, down };
  }

  function highlight(svgEl, id) {
    const r = related(svgEl, id);
    const cap = [];
    svgEl.querySelectorAll(".node").forEach((n) => {
      const on = r.all.has(n.dataset.node);
      n.classList.toggle("off", !on);
      n.classList.toggle("src", r.up.has(n.dataset.node) && n.dataset.node !== id);
    });
    svgEl.querySelectorAll(".edge").forEach((e) => {
      const on = r.all.has(e.dataset.from) && r.all.has(e.dataset.to);
      e.classList.toggle("off", !on);
      if (on && (e.dataset.from === id || e.dataset.to === id)) cap.push(e);
    });
    return cap.length;
  }

  const bandOf = (idx, n) => idx.domains.findIndex((d) => d.id === n.domain);
  const sentence = (parts) => {
    const p = parts.filter(([, , n]) => n).map(([k, w, n]) => `${n} ${n === 1 ? w[0] : w[1]}`);
    return p.reduce(
      (s, w, i) => (i === 0 ? w : i === p.length - 1 ? `${s} and ${w}` : `${s}, ${w}`),
      "",
    );
  };
  const count = (k, a, b) => (Array.isArray(a) ? [k, a, b] : [k, [k, `${k}s`], a]);
  const objNode = (idx, o, extra = {}) => ({
    id: o.id,
    kind: "obj",
    name: o.name,
    rows: o.queries,
    domain: o.domain,
    tip: `${o.name}, read model fed by ${sentence([count("event", o.feeds.length)])}. Open it for its queries.`,
    ...extra,
  });
  const cmdNode = (idx, c, extra = {}) => ({
    id: c.id,
    kind: "cmd",
    domain: c.home,
    tip: `${c.id} emits ${c.emits.join(", ") || "nothing"}.`,
    ...extra,
  });
  const evtNode = (idx, e, extra = {}) => ({
    id: e.id,
    kind: "evt",
    domain: e.home,
    tip: `${e.id} feeds ${e.feeds.join(", ") || "no object"}.`,
    ...extra,
  });

  function overviewGraph(idx) {
    const nodes = [
      ...idx.commands.map((c) =>
        cmdNode(idx, c, { col: 0, band: bandOf(idx, { domain: c.home }) }),
      ),
      ...idx.events.map((e) => evtNode(idx, e, { col: 1, band: bandOf(idx, { domain: e.home }) })),
      ...idx.objects.map((o) => objNode(idx, o, { col: 2, band: bandOf(idx, o) })),
    ];
    const edges = [];
    for (const c of idx.commands)
      for (const id of c.emits) edges.push({ from: c.id, to: id, kind: "emits" });
    for (const e of idx.events)
      for (const id of e.feeds)
        edges.push({
          from: e.id,
          to: id,
          kind: idx.objOf.get(id).domain === e.home ? "feeds" : "cross",
        });
    return svg(
      idx,
      layout(idx, nodes, edges, ["Commands", "Events", "Objects and queries"], {
        bands: true,
        gutter: 214,
      }),
      {
        title:
          "Every command, the events it emits and the objects those events feed, banded by business domain",
        gutter: 214,
      },
    );
  }

  function domainGraph(idx, d) {
    const inDom = (id) => idx.evtOf.get(id)?.home === d.id;
    const evts = unique([...d.objects.flatMap((o) => o.feeds), ...d.events.map((e) => e.id)]);
    const cmds = unique(evts.flatMap((id) => idx.evtOf.get(id).emittedBy));
    const trig = unique(evts.flatMap((id) => idx.evtOf.get(id).triggers)).filter(
      (id) => !cmds.includes(id),
    );
    const objs = unique([
      ...d.objects.map((o) => o.id),
      ...evts.flatMap((id) => idx.evtOf.get(id).feeds),
    ]);
    const nodes = [
      ...cmds.map((id) =>
        cmdNode(idx, idx.cmdOf.get(id), {
          col: 0,
          ext: idx.cmdOf.get(id).home !== d.id,
          badge: idx.cmdOf.get(id).reaction ? "reaction" : "",
        }),
      ),
      ...evts.map((id) => evtNode(idx, idx.evtOf.get(id), { col: 1, ext: !inDom(id) })),
      ...trig.map((id) =>
        cmdNode(idx, idx.cmdOf.get(id), {
          col: 2,
          ext: idx.cmdOf.get(id).home !== d.id,
          badge: "triggered",
          tip: `${id} runs as a reaction. It emits ${idx.cmdOf.get(id).emits.join(", ")}.`,
        }),
      ),
      ...objs.map((id) => {
        const o = idx.objOf.get(id);
        return objNode(
          idx,
          o,
          o.domain === d.id
            ? { col: 2 }
            : {
                col: 2,
                ext: true,
                rows: o.queries.slice(0, 1),
                tip: `${o.name} belongs to ${idx.domainOf(o.domain).name}.`,
              },
        );
      }),
    ];
    const edges = [];
    for (const id of cmds)
      for (const e of idx.cmdOf.get(id).emits)
        if (evts.includes(e)) edges.push({ from: id, to: e, kind: "emits" });
    for (const id of evts) {
      const e = idx.evtOf.get(id);
      for (const o of e.feeds)
        if (objs.includes(o))
          edges.push({
            from: id,
            to: o,
            kind: idx.objOf.get(o).domain === e.home ? "feeds" : "cross",
          });
      for (const c of e.triggers)
        if (trig.includes(c)) edges.push({ from: id, to: c, kind: "react" });
    }
    return svg(
      idx,
      layout(idx, nodes, edges, ["Commands", "Events", "Objects, queries and reactions"], {
        gutter: 56,
      }),
      { title: `How ${d.name} is changed and read` },
    );
  }

  function upstreamGraph(idx, o, focal) {
    const nodes = [
      ...unique(o.feeds.flatMap((id) => idx.evtOf.get(id).emittedBy)).map((id) =>
        cmdNode(idx, idx.cmdOf.get(id), { col: 0 }),
      ),
      ...o.feeds.map((id) => evtNode(idx, idx.evtOf.get(id), { col: 1 })),
      objNode(idx, o, { col: 2 }),
    ];
    const edges = [];
    for (const id of o.feeds) {
      const e = idx.evtOf.get(id);
      for (const c of e.emittedBy) edges.push({ from: c, to: id, kind: "emits" });
      edges.push({ from: id, to: o.id, kind: e.home === o.domain ? "feeds" : "cross" });
    }
    return svg(
      idx,
      layout(idx, nodes, edges, ["Commands", "Events", "Object and its queries"], {}),
      { title: "Everything upstream of " + o.name, focal },
    );
  }

  function commandGraph(idx, c) {
    const objs = unique(c.emits.flatMap((id) => idx.evtOf.get(id).feeds));
    const nodes = [
      cmdNode(idx, c, { col: 0, focal: true }),
      ...c.emits.map((id) => evtNode(idx, idx.evtOf.get(id), { col: 1 })),
      ...objs.map((id) => objNode(idx, idx.objOf.get(id), { col: 2 })),
    ];
    const edges = [];
    for (const id of c.emits) {
      const e = idx.evtOf.get(id);
      edges.push({ from: c.id, to: id, kind: "emits" });
      for (const o of e.feeds)
        edges.push({
          from: id,
          to: o,
          kind: e.home === idx.objOf.get(o).domain ? "feeds" : "cross",
        });
    }
    return svg(
      idx,
      layout(idx, nodes, edges, ["Command", "Events it emits", "Objects those events feed"], {}),
      { title: "What " + c.id + " changes" },
    );
  }

  function eventGraph(idx, e) {
    const nodes = [
      ...e.emittedBy.map((id) => cmdNode(idx, idx.cmdOf.get(id), { col: 0 })),
      evtNode(idx, e, { col: 1, focal: true }),
      ...e.feeds.map((id) => objNode(idx, idx.objOf.get(id), { col: 2 })),
      ...e.triggers.map((id) => cmdNode(idx, idx.cmdOf.get(id), { col: 2, badge: "triggered" })),
    ];
    const edges = [];
    for (const c of e.emittedBy) edges.push({ from: c, to: e.id, kind: "emits" });
    for (const o of e.feeds)
      edges.push({
        from: e.id,
        to: o,
        kind: idx.objOf.get(o).domain === e.home ? "feeds" : "cross",
      });
    for (const c of e.triggers) edges.push({ from: e.id, to: c, kind: "react" });
    return svg(
      idx,
      layout(
        idx,
        nodes,
        edges,
        ["Emitted by", "Event", "Objects it feeds, commands it triggers"],
        {},
      ),
      { title: "The neighbourhood of " + e.id },
    );
  }

  const graphBlock = (svgHtml, title) =>
    `<div class="graph-wrap" tabindex="0" aria-label="${esc(title)}">${svgHtml}</div><p class="caption" aria-live="polite">Hover or focus a node to trace its lineage.</p>`;
  const table = (head, rows, cls = "") =>
    `<table class="tbl ${cls}"><thead><tr>${head.map((h) => `<th scope="col">${h}</th>`).join("")}</tr></thead><tbody>${rows.map((r) => `<tr>${r.map((c) => `<td>${c}</td>`).join("")}</tr>`).join("")}</tbody></table>`;
  const filterable = (idx, name, head, rows) =>
    `<div class="tbl-tool"><input type="search" class="tbl-search" placeholder="Filter ${name}" data-filter aria-label="Filter ${name}"><span class="tbl-count" aria-live="polite" data-count>${rows.length} of ${rows.length}</span></div>${table(head, rows, "filterable")}`;
  const fact = (k, v) => `<div class="fact"><dt>${k}</dt><dd>${v}</dd></div>`;
  const section = (title, body, id = "") =>
    `<section class="panel"${id ? ` id="${id}"` : ""}><h2>${title}</h2>${body}</section>`;
  const tag = (kind, id) => `<span class="tag t-${kind}">${kind}</span>`;

  function signals(idx) {
    const out = [];
    const add = (id, title, lede, head, rows) => {
      if (rows.length) out.push({ id, title, lede, head, rows });
    };
    add(
      "between",
      "Objects fed by more than one domain",
      "Their state depends on another domain. A change there changes what these objects return.",
      ["Object", "Domain", "Fed from"],
      idx.objects
        .filter((o) => new Set(o.feeds.map((id) => idx.evtOf.get(id).home)).size > 1)
        .map((o) => [
          ref("obj", o.id),
          idx.domainOf(o.domain).name,
          [...new Set(o.feeds.map((id) => idx.evtOf.get(id).home))]
            .filter((x) => x !== o.domain)
            .map((x) => idx.domainOf(x).name)
            .join(", "),
        ]),
    );
    add(
      "cross",
      "Events that cross a domain",
      "Emitted in one domain and folded into an object of another.",
      ["Event", "Home domain", "Feeds"],
      idx.events
        .filter((e) => e.crossing)
        .map((e) => [
          ref("evt", e.id),
          idx.domainOf(e.home).name,
          e.feeds.map((id) => ref("obj", id)).join(", "),
        ]),
    );
    add(
      "dead",
      "Events that feed nothing",
      "Recorded, but no query can see them. Either an object is missing or the event is only an audit fact.",
      ["Event", "Home domain", "Emitted by"],
      idx.events
        .filter((e) => !e.feeds.length)
        .map((e) => [
          ref("evt", e.id),
          idx.domainOf(e.home).name,
          e.emittedBy.map((id) => ref("cmd", id)).join(", "),
        ]),
    );
    add(
      "blind",
      "Commands that change nothing visible",
      "Every event they emit feeds no object, so no query reflects them.",
      ["Command", "Emits"],
      idx.commands
        .filter((c) => !c.visible)
        .map((c) => [ref("cmd", c.id), c.emits.map((id) => ref("evt", id)).join(", ")]),
    );
    add(
      "ungrouped",
      "Objects without a domain",
      "No business domain claims them, so they sit outside every domain view.",
      ["Object", "Queries"],
      idx.objects
        .filter((o) => !o.declared)
        .map((o) => [ref("obj", o.id), o.queries.map((id) => ref("qry", id)).join(", ")]),
    );
    add(
      "orphan",
      "Queries without lineage",
      "Not listed as an output of any object. Nothing in the catalog says which events affect them.",
      ["Query", "Access"],
      idx.queries.filter((q) => !q.linked).map((q) => [ref("qry", q.id), nw(accessOf(idx, q.id))]),
    );
    add(
      "unfed",
      "Objects no event feeds",
      "Declared as a data product but with no inputs, so their queries cannot be rebuilt from events.",
      ["Object", "Queries"],
      idx.objects
        .filter((o) => !o.feeds.length)
        .map((o) => [ref("obj", o.id), o.queries.map((id) => ref("qry", id)).join(", ")]),
    );
    add(
      "react",
      "Reactions",
      "Events that trigger a command. The reaction runs asynchronously and can fail on its own.",
      ["Event", "Triggers"],
      idx.events
        .filter((e) => e.triggers.length)
        .map((e) => [ref("evt", e.id), e.triggers.map((id) => ref("cmd", id)).join(", ")]),
    );
    add(
      "unreached",
      "Queries no command reaches",
      "No upstream command path ends here; check that the object lists all events that change it.",
      ["Query", "Object"],
      idx.queries
        .filter((q) => q.linked && !(idx.objOf.get(q.object)?.feeds.length || 0))
        .map((q) => [ref("qry", q.id), ref("obj", q.object)]),
    );
    return out;
  }

  const stage = (id) => {
    const s = id.split(".").pop();
    return /created|added|registered|opened|started|assigned/.test(s)
      ? 0
      : /restored|reenabled|reopened/.test(s)
        ? 3
        : /deleted|removed|cancel|disabled|archived|closed|completed/.test(s)
          ? 2
          : 1;
  };
  const stageName = ["Created by", "Changed by", "Closed by", "Brought back by"];
  const resultFields = (idx, q) => {
    const s = q.raw.responses?.[0]?.schema;
    const p = (s?.type === "array" ? s.items : s)?.properties || {};
    return Object.entries(p).map(([name, v]) => ({
      name,
      type: v.type || "object",
      required: !(v.nullable ?? true),
    }));
  };
  const domLink = (idx, id, plain) =>
    idx.domainOf(id)
      ? `<a class="dom-link" href="${href("dom", id)}"${plain ? "" : ' style="--dom:' + idx.domainOf(id).color.light + ";--dom-dark:" + idx.domainOf(id).color.dark + '"'}>${esc(idx.domainOf(id).name)}</a>`
      : "";
  const nw = (t) => `<span class="nw">${esc(t)}</span>`;
  const empty = (what) => `<p class="empty">None recorded in the catalog.</p>`;

  const views = {};

  views.overview = (idx) => {
    const s = idx.service,
      sig = signals(idx),
      n = sig.reduce((a, g) => a + g.rows.length, 0);
    const cards = idx.domains
      .map(
        (d) =>
          `<a class="card dom-card" href="${href("dom", d.id)}" style="--dom:${d.color.light};--dom-dark:${d.color.dark}"><h3>${esc(d.name)}</h3><p>${esc(d.summary)}</p><p class="muted">${sentence([count("object", d.objects.length), count("quer", ["query", "queries"], d.queries.length), count("event", d.events.length), count("command", d.commands.length)])}</p><ul class="chips">${d.objects.map((o) => `<li>${esc(o.name)}</li>`).join("")}</ul></a>`,
      )
      .join("");
    const sigCards = sig
      .map(
        (g) =>
          `<a class="card sig-card" href="#/signals"><h3><span class="sig-n">${g.rows.length}</span>${esc(g.title)}</h3><p>${g.rows
            .slice(0, 3)
            .map((r) => strip(r[0]))
            .join(", ")}${g.rows.length > 3 ? ` and ${g.rows.length - 3} more` : ""}</p></a>`,
      )
      .join("");
    return {
      title: "Lineage",
      html: `<header class="page-head"><h1 tabindex="-1">What changes what in ${esc(s.name)}</h1><p class="lede">${esc(s.summary || "")} Commands emit events, events feed objects, and objects serve queries.</p><dl class="facts">${fact("Business domains", idx.domains.filter((d) => d.id !== UNGROUPED).length)}${fact("Objects", idx.objects.length)}${fact("Queries", idx.queries.length)}${fact("Events", idx.events.length)}${fact("Commands", idx.commands.length)}</dl></header>
${section("The whole picture", graphBlock(overviewGraph(idx), "Lineage map") + `<p class="note">Darker connectors cross a business domain. Reactions are on each domain page.</p>`)}
${section("Business domains", `<div class="grid cards">${cards}</div>`)}
${section("Worth a look", `<div class="grid cards">${sigCards}</div><p class="note"><a href="#/signals">${n} ${n === 1 ? "finding" : "findings"} in total, with the full lists.</a></p>`)}`,
    };
  };
  const strip = (h) => esc(h.replace(/<[^>]+>/g, ""));

  views.domain = (idx, id) => {
    const d = idx.domainOf(id);
    if (!d) return views.missing(idx, "domain", id);
    const body =
      graphBlock(domainGraph(idx, d), `Lineage of ${d.name}`) +
      `<div class="grid two">
${section(
  "Objects",
  table(
    ["Object", "Queries", "Fed by", "From elsewhere"],
    d.objects.map((o) => [
      ref("obj", o.id),
      o.queries.map((q) => ref("qry", q)).join(", ") || '<span class="muted">none</span>',
      sentence([count("event", o.feeds.length)]),
      o.feeds
        .filter((e) => idx.evtOf.get(e).home !== d.id)
        .map((e) => ref("evt", e))
        .join(", ") || '<span class="muted">nothing</span>',
    ]),
  ),
)}
${section(
  "Commands",
  table(
    ["Command", "Stream", "Emits"],
    d.commands.map((c) => [
      ref("cmd", c.id),
      esc(idx.labels(c.id).stream || ""),
      c.emits.map((e) => ref("evt", e)).join(", ") || '<span class="muted">nothing</span>',
    ]),
  ),
)}
${section(
  "Events",
  table(
    ["Event", "Feeds", "Triggers"],
    d.events.map((e) => [
      ref("evt", e.id),
      e.feeds.map((o) => ref("obj", o)).join(", ") || '<span class="muted">nothing</span>',
      e.triggers.map((c) => ref("cmd", c)).join(", ") || '<span class="muted">nothing</span>',
    ]),
  ),
)}
${section(
  "Queries",
  table(
    ["Query", "Object", "Access", "Filters", "Sort"],
    d.queries.map((q) => [
      ref("qry", q.id),
      ref("obj", q.object),
      nw(accessOf(idx, q.id)),
      esc(idx.labels(q.id).filters || ""),
      esc(idx.labels(q.id).sort || ""),
    ]),
  ),
)}</div>`;
    return {
      title: d.name,
      html: `<header class="page-head"><h1 tabindex="-1" class="dom" style="--dom:${d.color.light};--dom-dark:${d.color.dark}">${esc(d.name)}</h1><p class="lede">${esc(d.summary)}</p><dl class="facts">${fact("Objects", d.objects.length)}${fact("Queries", d.queries.length)}${fact("Events", d.events.length)}${fact("Commands", d.commands.length)}${d.incoming.length ? fact("Events arriving from elsewhere", d.incoming.map((e) => ref("evt", e)).join(", ")) : ""}</dl></header>${section("How it is changed and read", body)}`,
    };
  };

  views.object = (idx, id) => {
    const o = idx.objOf.get(id);
    if (!o) return views.missing(idx, "object", id);
    const from = new Set(o.feeds.map((e) => idx.evtOf.get(e).home));
    const props = o.entity.properties || [];
    const incoming = idx.objects.filter((x) =>
      (x.entity.properties || []).some((p) => p.references === o.name),
    );
    const lifecycle = [0, 1, 2, 3].map((st) => ({
      st,
      ids: o.feeds.filter((e) => stage(e) === st),
    }));
    const life = `<ol class="life">${lifecycle.map(({ st, ids }) => `<li class="${ids.length ? "" : "none"}"><h3>${stageName[st]}</h3>${ids.length ? `<span>${ids.map((e) => ref("evt", e)).join(", ")}</span>` : '<span class="muted">no event</span>'}</li>`).join("")}</ol>`;
    const rels = [
      ...props.filter((p) => p.references).map((p) => ({ ...p, owner: o.name, dir: "out" })),
      ...incoming.flatMap((x) =>
        (x.entity.properties || [])
          .filter((p) => p.references === o.name)
          .map((p) => ({ ...p, owner: x.name, dir: "in" })),
      ),
    ];
    const feedRows = o.feeds.map((e) => {
      const ev = idx.evtOf.get(e);
      return [
        ref("evt", e),
        domLink(idx, ev.home),
        ev.emittedBy.map((c) => ref("cmd", c)).join(", "),
        ev.feeds
          .filter((x) => x !== o.id)
          .map((x) => ref("obj", x))
          .join(", ") || '<span class="muted">only this</span>',
      ];
    });
    return {
      title: o.name,
      html: `<header class="page-head"><h1 tabindex="-1" class="obj">${esc(o.name)}</h1><p class="lede">${esc(o.summary)}</p><dl class="facts">${fact("Domain", o.declared ? domLink(idx, o.domain, true) : '<span class="warn">none declared</span>')}${fact("Queries", o.queries.length)}${fact("Fed by", sentence([count("event", o.feeds.length)]))}${from.size > 1 ? fact("Across domains", [...from].map((x) => esc(idx.domainOf(x).name)).join(", ")) : ""}${fact("Identity", esc(o.entity.identifier || "id"))}</dl></header>
${section("Where its data comes from", graphBlock(upstreamGraph(idx, o), `What feeds ${o.name}`))}
${section("Lifecycle", life)}
<div class="grid two">
${section(
  "Queries",
  o.queries.length
    ? table(
        ["Query", "Access", "Result", "Filters", "Sort"],
        o.queries.map((q) => [
          ref("qry", q),
          nw(accessOf(idx, q)),
          esc(idx.labels(q).result || ""),
          esc(idx.labels(q).filters || ""),
          esc(idx.labels(q).sort || ""),
        ]),
      )
    : empty("queries"),
)}
${section("Events it folds", o.feeds.length ? table(["Event", "Home domain", "Emitted by", "Also feeds"], feedRows) : empty("events"))}
${section(
  "Fields",
  props.length
    ? table(
        ["Field", "Type", "Required"],
        props.map((p) => [esc(p.name), esc(p.type), p.required ? "yes" : "no"]),
      )
    : empty("fields"),
)}
${section(
  "Relations",
  rels.length
    ? table(
        ["Field", "Direction", "Relation", "Other object", "Required"],
        rels.map((r) => [
          esc(r.name),
          r.dir === "out" ? "points to" : "points here from",
          esc(r.relationType || "reference"),
          esc(r.dir === "out" ? r.references : r.owner),
          r.required ? "yes" : "no",
        ]),
      )
    : empty("relations"),
)}</div>`,
    };
  };

  views.query = (idx, id) => {
    const q = idx.queries.find((x) => x.id === id);
    if (!q) return views.missing(idx, "query", id);
    const o = idx.objOf.get(q.object),
      L = idx.labels(id);
    const rows = (o?.feeds || []).map((e) => {
      const ev = idx.evtOf.get(e);
      return [
        ev.emittedBy.map((c) => ref("cmd", c)).join(", "),
        ref("evt", e),
        ev.home === o.domain
          ? domLink(idx, ev.home)
          : `<span class="warn">${domLink(idx, ev.home)}</span>`,
        ev.triggers.map((c) => ref("cmd", c)).join(", ") || '<span class="muted">nothing</span>',
      ];
    });
    const sib = o
      ? o.queries.filter((x) => x !== id)
      : idx.queries.filter((x) => x.domain === q.domain && x !== id);
    return {
      title: id,
      html: `<header class="page-head"><h1 tabindex="-1" class="mono">${esc(id)}</h1><p class="lede">${o ? `A ${nw(accessOf(idx, id) || "query")} on <a href="${href("obj", o.id)}">${esc(o.name)}</a>. ${o.feeds.length ? `${sentence([count("command", new Set(o.feeds.flatMap((e) => idx.evtOf.get(e).emittedBy)).size)])} can change what it returns.` : "No event is recorded as feeding it."}` : "The catalog does not say which object serves it."}</p><dl class="facts">${fact("Access", esc(L.access || "query"))}${fact("Returns", esc(L.result || ""))}${L.filters ? fact("Filters", esc(L.filters)) : ""}${L.sort ? fact("Sorts by", esc(L.sort)) : ""}${L.group ? fact("Groups by", esc(L.group)) : ""}${fact("Domain", domLink(idx, q.domain, true))}</dl></header>
${o ? section("What affects it", graphBlock(upstreamGraph(idx, o, id), `What affects ${id}`)) : ""}
${o && rows.length ? section("Every path that reaches it", table(["Command", "emits", "Home domain", "which triggers"], rows)) : ""}
${section(
  "Result fields",
  resultFields(idx, q).length
    ? table(
        ["Field", "Type"],
        resultFields(idx, q).map((f) => [esc(f.name), esc(f.type)]),
      )
    : empty("fields"),
)}
${section("Queries on the same object", sib.length ? `<ul class="chips links">${sib.map((x) => `<li>${ref("qry", x)}</li>`).join("")}</ul>` : empty("queries"))}`,
    };
  };

  views.command = (idx, id) => {
    const c = idx.cmdOf.get(id);
    if (!c) return views.missing(idx, "command", id);
    const reach = unique(
      c.emits.flatMap((e) => idx.evtOf.get(e).feeds).flatMap((o) => idx.objOf.get(o).queries),
    );
    const warn = !c.visible
      ? `<p class="callout">Every event this command emits feeds no object, so no query reflects it.</p>`
      : "";
    return {
      title: id,
      html: `<header class="page-head"><h1 tabindex="-1" class="mono">${esc(id)}</h1><p class="lede">${reach.length ? `${sentence([count("quer", ["query", "queries"], reach.length)])} reflect this command.` : "No query reflects this command."}${c.reaction ? " It also runs as a reaction to events." : ""}</p><dl class="facts">${fact("Stream", esc(idx.labels(id).stream || ""))}${fact("Domain", domLink(idx, c.home, true))}${fact("Emits", sentence([count("event", c.emits.length)]) || "nothing")}${fact("Reaches", sentence([count("object", unique(c.emits.flatMap((e) => idx.evtOf.get(e).feeds)).length)]) || "no object")}</dl></header>
${section("What it changes", graphBlock(commandGraph(idx, c), `What ${id} changes`) + warn)}
<div class="grid two">${section(
        "Events it emits",
        c.emits.length
          ? table(
              ["Event", "Home domain", "Feeds", "Triggers"],
              c.emits.map((e) => {
                const ev = idx.evtOf.get(e);
                return [
                  ref("evt", e),
                  domLink(idx, ev.home),
                  ev.feeds.map((x) => ref("obj", x)).join(", ") ||
                    '<span class="muted">nothing</span>',
                  ev.triggers.map((x) => ref("cmd", x)).join(", ") ||
                    '<span class="muted">nothing</span>',
                ];
              }),
            )
          : empty("events"),
      )}
${section("Queries that reflect it", reach.length ? `<ul class="chips links">${reach.map((r) => `<li>${ref("qry", r)}</li>`).join("")}</ul>` : empty("queries"))}</div>`,
    };
  };

  views.event = (idx, id) => {
    const e = idx.evtOf.get(id);
    if (!e) return views.missing(idx, "event", id);
    const reach = unique(e.feeds.flatMap((o) => idx.objOf.get(o).queries));
    return {
      title: id,
      html: `<header class="page-head"><h1 tabindex="-1" class="mono">${esc(id)}</h1><p class="lede">${sentence([count("object", e.feeds.length)])} ${e.feeds.length === 1 ? "folds" : "fold"} this event, serving ${sentence([count("quer", ["query", "queries"], reach.length)]) || "no query"}.${e.crossing ? " It crosses a business domain." : ""}</p><dl class="facts">${fact("Home domain", domLink(idx, e.home, true))}${fact("Emitted by", sentence([count("command", e.emittedBy.length)]) || "nothing recorded")}${fact("Triggers", sentence([count("command", e.triggers.length)]) || "no command")}</dl></header>
${section("Its neighbourhood", graphBlock(eventGraph(idx, e), `Neighbourhood of ${id}`))}
<div class="grid two">${section("Emitted by", e.emittedBy.length ? `<ul class="chips links">${e.emittedBy.map((c) => `<li>${ref("cmd", c)}</li>`).join("")}</ul>` : empty("commands"))}
${section(
  "Objects that fold it",
  e.feeds.length
    ? table(
        ["Object", "Domain", "Queries"],
        e.feeds.map((x) => {
          const o = idx.objOf.get(x);
          return [
            ref("obj", x),
            domLink(idx, o.domain),
            o.queries.map((r) => ref("qry", r)).join(", "),
          ];
        }),
      )
    : empty("objects"),
)}</div>`,
    };
  };

  views.list = (idx, what) => {
    const spec = {
      objects: [
        "Objects",
        "An object is a read model. Its rows come from folding events, and its queries read it.",
        ["Object", "Domain", "Queries", "Fed by"],
        idx.objects.map((o) => [
          ref("obj", o.id),
          domLink(idx, o.domain),
          sentence([count("quer", ["query", "queries"], o.queries.length)]),
          o.feeds.map((e) => ref("evt", e)).join(", ") || '<span class="muted">nothing</span>',
        ]),
      ],
      queries: [
        "Queries",
        "Every query reads one object. Open one to see which commands can change its answer.",
        ["Query", "Object", "Access", "Filters", "Sort"],
        idx.queries.map((q) => [
          ref("qry", q.id),
          q.object ? ref("obj", q.object) : '<span class="warn">unknown</span>',
          nw(accessOf(idx, q.id)),
          esc(idx.labels(q.id).filters || ""),
          esc(idx.labels(q.id).sort || ""),
        ]),
      ],
      events: [
        "Events",
        "Facts that have happened. Each one feeds objects or triggers commands.",
        ["Event", "Home domain", "Emitted by", "Feeds", "Triggers"],
        idx.events.map((e) => [
          ref("evt", e.id),
          domLink(idx, e.home),
          e.emittedBy.map((c) => ref("cmd", c)).join(", "),
          e.feeds.map((o) => ref("obj", o)).join(", ") || '<span class="muted">nothing</span>',
          e.triggers.map((c) => ref("cmd", c)).join(", ") || '<span class="muted">nothing</span>',
        ]),
      ],
      commands: [
        "Commands",
        "Intents to change something. Each one emits events.",
        ["Command", "Domain", "Stream", "Emits", "Reaches"],
        idx.commands.map((c) => [
          ref("cmd", c.id),
          domLink(idx, c.home),
          esc(idx.labels(c.id).stream || ""),
          c.emits.map((e) => ref("evt", e)).join(", "),
          unique(c.emits.flatMap((e) => idx.evtOf.get(e).feeds))
            .map((o) => ref("obj", o))
            .join(", ") || '<span class="muted">nothing</span>',
        ]),
      ],
    }[what];
    return {
      title: spec[0],
      html: `<header class="page-head"><h1 tabindex="-1">${spec[0]}</h1><p class="lede">${spec[1]}</p></header>${section("All " + spec[0].toLowerCase(), filterable(idx, spec[0].toLowerCase(), spec[2], spec[3]))}`,
    };
  };

  views.signals = (idx) => {
    const sig = signals(idx),
      n = sig.reduce((a, g) => a + g.rows.length, 0);
    return {
      title: "Worth a look",
      html: `<header class="page-head"><h1 tabindex="-1">Worth a look</h1><p class="lede">${n} ${n === 1 ? "finding" : "findings"} derived from the catalog alone. Each is a question for the owners, not a defect.</p><nav class="toc" aria-label="Findings">${sig.map((g) => `<a href="#s-${g.id}">${esc(g.title)} <span class="sig-n">${g.rows.length}</span></a>`).join("")}</nav></header>${sig.map((g) => section(`<span class="sig-n">${g.rows.length}</span>${esc(g.title)}`, `<p class="note">${esc(g.lede)}</p>${table(g.head, g.rows)}`, `s-${g.id}`)).join("")}`,
    };
  };

  views.missing = (idx, kind, id) => ({
    title: "Not found",
    html: `<header class="page-head"><h1 tabindex="-1">No ${esc(kind)} called ${esc(id)}</h1><p class="lede">The catalog does not contain it. Nothing was changed.</p><p><a class="ref" href="#/">Back to the overview</a></p></header>`,
  });

  const ROUTES = [
    ["domain", "domain"],
    ["object", "object"],
    ["query", "query"],
    ["event", "event"],
    ["command", "command"],
  ];
  views.resolve = (idx, hash) => {
    const path = String(hash || "")
        .replace(/^#\/?/, "")
        .replace(/\/+$/, ""),
      [head, arg] = path.split("/");
    if (!head) return views.overview(idx);
    if (head === "signals") return views.signals(idx);
    if (["objects", "queries", "events", "commands"].includes(head)) return views.list(idx, head);
    const r = ROUTES.find(([, k]) => k === head);
    if (r) return views[r[0]](idx, decodeURIComponent(arg || ""));
    return views.missing(idx, "page", path);
  };

  function sidebar(idx) {
    const sig = signals(idx),
      n = sig.reduce((a, g) => a + g.rows.length, 0);
    return `<form class="search" role="search" onsubmit="return false"><input id="q" type="search" placeholder="Search commands, events, queries, objects" aria-label="Search" autocomplete="off"><div id="search-results" class="search-results" hidden></div></form>
<nav class="nav" aria-label="Catalog"><a href="#/" data-nav="home">Overview</a>
<p class="nav-h">Business domains</p>${idx.domains.map((d) => `<a class="nav-dom" href="${href("dom", d.id)}" data-nav="domain/${d.id}" style="--dom:${d.color.light};--dom-dark:${d.color.dark}">${esc(d.name)}<span class="n">${d.objects.length}</span></a><div class="nav-objs">${d.objects.map((o) => `<a href="${href("obj", o.id)}" data-nav="object/${o.id}">${esc(o.name)}</a>`).join("")}</div>`).join("")}
<p class="nav-h">Catalog</p><a href="#/queries" data-nav="queries">Queries<span class="n">${idx.queries.length}</span></a><a href="#/events" data-nav="events">Events<span class="n">${idx.events.length}</span></a><a href="#/commands" data-nav="commands">Commands<span class="n">${idx.commands.length}</span></a><a href="#/objects" data-nav="objects">Objects<span class="n">${idx.objects.length}</span></a>
<p class="nav-h">Review</p><a href="#/signals" data-nav="signals">Worth a look<span class="n">${n}</span></a></nav>`;
  }
  return { buildIndex, views, sidebar, signals, layout, svg, related, highlight };
})();
