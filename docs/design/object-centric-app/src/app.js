(() => {
  const idx = Lineage.buildIndex(JSON.parse(document.getElementById("catalog-data").textContent));
  const main = document.getElementById("main");
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const pathOf = () => location.hash.replace(/^#\/?/, "").replace(/\/+$/, "");
  const searchIndex = [
    ...idx.commands.map((c) => [c.id, "command", "#/command/" + c.id]),
    ...idx.events.map((e) => [e.id, "event", "#/event/" + e.id]),
    ...idx.queries.map((q) => [q.id, "query", "#/query/" + q.id]),
    ...idx.objects.map((o) => [o.id, "object", "#/object/" + o.id]),
    ...idx.objects.map((o) => [o.name, "object", "#/object/" + o.id]),
  ];

  function update() {
    const view = Lineage.views.resolve(idx, pathOf());
    main.innerHTML = view.html;
    document.title = view.title + " · " + idx.service.name + " lineage";
    const path = pathOf();
    for (const a of document.querySelectorAll("[data-nav]")) {
      const key = a.dataset.nav;
      if (key === "home" ? !path : path === key || path.startsWith(key + "/"))
        a.setAttribute("aria-current", "page");
      else a.removeAttribute("aria-current");
    }
    document.body.classList.remove("nav-open");
  }

  function settle() {
    window.scrollTo(0, 0);
    const h = main.querySelector("h1");
    if (h) h.focus({ preventScroll: true });
  }

  function render() {
    if (!reduce && document.startViewTransition && main.querySelector("h1")) {
      document.startViewTransition(() => {
        update();
        settle();
      });
    } else {
      update();
      settle();
    }
  }

  const verbs = {
    emits: "emits",
    feeds: "feeds",
    cross: "feeds, across a domain",
    react: "triggers",
  };
  function captionFor(el, svg) {
    const cap = svg.parentElement.parentElement.querySelector(".caption");
    if (el.classList.contains("node")) {
      const id = el.dataset.node,
        r = Lineage.related(svg, id),
        list = (s) => [...s].filter((x) => x !== id);
      const up = list(r.up),
        down = list(r.down);
      cap.textContent =
        id +
        (up.length ? ". Behind it: " + up.join(", ") + "." : " is a starting point.") +
        (down.length ? " Ahead of it: " + down.join(", ") + "." : " ends here.");
    } else {
      const e = el.parentElement;
      cap.textContent =
        e.dataset.from +
        " " +
        verbs[
          e.classList.contains("e-cross")
            ? "cross"
            : e.classList.contains("e-react")
              ? "react"
              : "feeds"
        ] +
        " " +
        e.dataset.to +
        ".";
    }
    return cap;
  }

  main.addEventListener("mouseover", (ev) => {
    const t = ev.target.closest(".node, .edge .hit");
    if (!t) return;
    const svg = t.closest("svg");
    if (t.classList.contains("node")) Lineage.highlight(svg, t.dataset.node);
    else {
      const e = t.parentElement;
      const r = Lineage.related(svg, e.dataset.from);
      svg
        .querySelectorAll(".node")
        .forEach((n) =>
          n.classList.toggle(
            "off",
            !(n.dataset.node === e.dataset.from || n.dataset.node === e.dataset.to),
          ),
        );
      svg.querySelectorAll(".edge").forEach((x) => x.classList.toggle("off", x !== e));
    }
    captionFor(t, svg);
  });
  main.addEventListener("mouseout", (ev) => {
    const t = ev.target.closest(".node, .edge .hit");
    if (!t) return;
    const svg = t.closest("svg");
    svg.querySelectorAll(".off").forEach((n) => n.classList.remove("off"));
    svg.parentElement.parentElement.querySelector(".caption").textContent =
      "Hover or focus a node to trace its lineage.";
  });
  main.addEventListener("focusin", (ev) => {
    const t = ev.target.closest(".node");
    if (t) {
      const svg = t.closest("svg");
      Lineage.highlight(svg, t.dataset.node);
      captionFor(t, svg);
    }
  });
  main.addEventListener("click", (ev) => {
    const n = ev.target.closest(".node");
    if (n && n.dataset.href) location.hash = n.dataset.href;
  });
  main.addEventListener("keydown", (ev) => {
    const n = ev.target.closest(".node");
    if (n && (ev.key === "Enter" || ev.key === " ") && ev.target === n) {
      ev.preventDefault();
      location.hash = n.dataset.href;
    }
  });
  main.addEventListener("input", (ev) => {
    const input = ev.target.closest("[data-filter]");
    if (!input) return;
    const table = input.closest(".tbl-tool").nextElementSibling;
    const needle = input.value.trim().toLowerCase();
    let shown = 0;
    for (const row of table.tBodies[0].rows) {
      const on = !needle || row.textContent.toLowerCase().includes(needle);
      row.classList.toggle("hidden", !on);
      if (on) shown++;
    }
    const total = table.tBodies[0].rows.length;
    input.closest(".tbl-tool").querySelector("[data-count]").textContent = shown + " of " + total;
  });

  const search = document.getElementById("q"),
    results = document.getElementById("search-results");
  search.addEventListener("input", () => {
    const needle = search.value.trim().toLowerCase();
    if (needle.length < 2) {
      results.hidden = true;
      return;
    }
    const hits = searchIndex.filter(([label]) => label.toLowerCase().includes(needle)).slice(0, 14);
    results.innerHTML = hits.length
      ? hits
          .map(([label, kind, url]) => `<a href="${url}"><span>${kind}</span>${label}</a>`)
          .join("")
      : "<p>No match.</p>";
    results.hidden = false;
  });
  search.addEventListener("keydown", (ev) => {
    if (ev.key === "Escape") {
      results.hidden = true;
      search.blur();
    }
    if (ev.key === "Enter") {
      const first = results.querySelector("a");
      if (first) {
        location.hash = first.getAttribute("href");
        results.hidden = true;
        search.blur();
      }
      ev.preventDefault();
    }
  });
  document.addEventListener("click", (ev) => {
    if (!ev.target.closest(".search")) results.hidden = true;
  });

  document.getElementById("theme").addEventListener("click", () => {
    const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    try {
      localStorage.setItem("lineage-theme", next);
    } catch {}
  });
  document.getElementById("svc-name").textContent = idx.service.name;
  document
    .getElementById("menu")
    .addEventListener("click", () => document.body.classList.toggle("nav-open"));
  document.querySelector("[data-skip]").addEventListener("click", () => {
    main.setAttribute("tabindex", "-1");
    main.focus();
  });
  addEventListener("hashchange", render);
  update();
})();
