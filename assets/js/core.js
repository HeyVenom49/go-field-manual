/* Core site behavior: progress, theme, navigation, and page chrome.
   Plain script (no modules) so the guide works when opened from file://. */
(function (root) {
  const DONE_KEY = "goguide:done";
  const THEME_KEY = "goguide:theme";

  /* ---------- storage that never throws ---------- */
  function safeGet(storage, key) {
    try { return storage ? storage.getItem(key) : null; } catch (e) { return null; }
  }
  function safeSet(storage, key, value) {
    try { if (storage) storage.setItem(key, value); } catch (e) { /* private mode etc. */ }
  }

  /* ---------- progress ---------- */
  const GuideProgress = {
    load(storage) {
      try {
        const v = JSON.parse(safeGet(storage, DONE_KEY) || "[]");
        return new Set(Array.isArray(v) ? v.filter((s) => typeof s === "string") : []);
      } catch (e) { return new Set(); }
    },
    toggle(storage, slug) {
      const done = GuideProgress.load(storage);
      const now = !done.has(slug);
      if (now) done.add(slug); else done.delete(slug);
      safeSet(storage, DONE_KEY, JSON.stringify([...done]));
      return now;
    },
    count(storage, nav) {
      const done = GuideProgress.load(storage);
      const all = GuideNav.flat(nav);
      const ready = all.filter((t) => t.ready);
      return { done: ready.filter((t) => done.has(t.slug)).length, ready: ready.length, total: all.length };
    },
  };

  /* ---------- theme ---------- */
  const GuideTheme = {
    get(storage, prefersDark) {
      const v = safeGet(storage, THEME_KEY);
      if (v === "light" || v === "dark") return v;
      return prefersDark ? "dark" : "light";
    },
    set(storage, theme) {
      safeSet(storage, THEME_KEY, theme);
      if (typeof document !== "undefined") document.documentElement.dataset.theme = theme;
    },
  };

  /* ---------- navigation ---------- */
  const GuideNav = {
    flat(nav) { return nav.flatMap((p) => p.topics); },
    find(nav, slug) {
      for (const part of nav) {
        const topic = part.topics.find((t) => t.slug === slug);
        if (topic) return { part, topic };
      }
      return null;
    },
    neighbors(nav, slug) {
      const all = GuideNav.flat(nav);
      const i = all.findIndex((t) => t.slug === slug);
      if (i < 0) return { prev: null, next: null };
      let prev = null, next = null;
      for (let j = i - 1; j >= 0; j--) if (all[j].ready) { prev = all[j]; break; }
      for (let j = i + 1; j < all.length; j++) if (all[j].ready) { next = all[j]; break; }
      return { prev, next };
    },
    /* extraLinks lists the site-wide pages that exist yet (flags in nav-data.js). */
    extraLinks(pages, base) {
      const all = [["cheatsheet", "Cheatsheet"], ["interview", "Interview prep"], ["practice", "Practice"], ["project", "Your project"]];
      return all.filter(([k]) => pages && pages[k]).map(([key, label]) => ({ key, href: base + key + ".html", label }));
    },
  };

  /* ---------- DOM helpers ---------- */
  function h(tag, attrs, ...children) {
    const el = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v == null || v === false) continue;
      if (k === "class") el.className = v;
      else if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
      else el.setAttribute(k, v === true ? "" : v);
    }
    for (const c of children.flat()) {
      if (c == null || c === false) continue;
      el.append(c.nodeType ? c : document.createTextNode(String(c)));
    }
    return el;
  }

  function storage() {
    try { return root.localStorage; } catch (e) { return null; }
  }
  function prefersDark() {
    try { return root.matchMedia("(prefers-color-scheme: dark)").matches; } catch (e) { return false; }
  }
  function reducedMotion() {
    try { return root.matchMedia("(prefers-reduced-motion: reduce)").matches; } catch (e) { return false; }
  }

  const SECTION_LABELS = {
    concept: "Concept", animation: "Animation", "use-case": "Use case", code: "Code",
    gotchas: "Gotchas", build: "Build the shop", interview: "Interview", recap: "Recap",
  };
  const LEVELS = [
    ["fresher", "Fresher"], ["mid", "Mid"], ["experienced", "Experienced"],
  ];

  /* ---------- code figures: caption path and the command above output ---------- */
  // Shop figures (code/shop/part-NN/...) show paths and commands as you type
  // them inside your own dukaan project, not the guide's folder.
  const SHOP = /^shop\/part-[0-9]{2}b?(?:\/(.*))?$/;
  const GuideFigures = {
    path(src) {
      const m = SHOP.exec(src);
      return m ? m[1] || "." : "code/" + src;
    },
    command({ run, test, testRun } = {}) {
      const pkg = run || test || "";
      const m = SHOP.exec(pkg);
      const dir = m ? (m[1] ? "./" + m[1] : ".") : ".";
      if (test) return "$ go test -v " + (testRun ? "-run '" + testRun + "' " : "") + dir;
      return "$ go run " + dir;
    },
  };

  /* ---------- page chrome ---------- */
  const GuideCore = {
    base() { return document.body.dataset.slug ? "../" : ""; },
    topicHref(slug) { return GuideCore.base() + "topics/" + slug + ".html"; },

    topbar() {
      const theme = document.documentElement.dataset.theme || "light";
      const toggle = h("button", {
        class: "icon-btn theme-toggle", type: "button",
        "aria-label": "Toggle dark mode", "aria-pressed": String(theme === "dark"),
        onclick() {
          const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
          GuideTheme.set(storage(), next);
          toggle.setAttribute("aria-pressed", String(next === "dark"));
        },
      }, h("span", { class: "sun", "aria-hidden": "true" }, "☀"), h("span", { class: "moon", "aria-hidden": "true" }, "☾"));
      const menu = h("button", {
        class: "icon-btn menu-btn", type: "button", "aria-label": "Open topic list", "aria-expanded": "false",
        onclick() {
          const open = document.body.classList.toggle("nav-open");
          menu.setAttribute("aria-expanded", String(open));
        },
      }, "☰");
      return h("header", { class: "topbar" },
        menu,
        h("a", { class: "brand", href: GuideCore.base() + "index.html" },
          h("span", { class: "brand-mark", "aria-hidden": "true" }, "go"),
          h("span", { class: "brand-name" }, "Field Manual")),
        h("div", { id: "search", class: "search" }),
        toggle);
    },

    sidebar(nav, slug) {
      const done = GuideProgress.load(storage());
      const parts = nav.map((part) => h("div", { class: "nav-part" },
        h("p", { class: "nav-part-title" }, part.part),
        h("ol", { class: "nav-topics" }, part.topics.map((t) => {
          const num = h("span", { class: "nav-n" }, String(t.n).padStart(2, "0"));
          if (!t.ready) {
            return h("li", { class: "soon" }, num, h("span", { class: "nav-title" }, t.title),
              h("span", { class: "nav-soon" }, "Phase " + part.phase));
          }
          return h("li", { class: done.has(t.slug) ? "done" : null },
            h("a", { href: GuideCore.topicHref(t.slug), "aria-current": t.slug === slug ? "page" : null },
              num, h("span", { class: "nav-title" }, t.title),
              h("span", { class: "nav-check", "aria-label": done.has(t.slug) ? "done" : null }, done.has(t.slug) ? "✓" : "")));
        }))));
      const extra = GuideNav.extraLinks(root.GUIDE_PAGES, GuideCore.base());
      const page = document.body.dataset.page || "";
      if (extra.length) {
        parts.unshift(h("div", { class: "nav-part nav-extra" },
          h("ul", { class: "nav-topics" }, extra.map((x) => h("li", null,
            h("a", { href: x.href, "aria-current": x.key === page ? "page" : null }, h("span", { class: "nav-title" }, x.label)))))));
      }
      return h("nav", { class: "sidebar", id: "sidebar", "aria-label": "Topics" }, parts);
    },

    doneButton(slug) {
      const btn = h("button", { class: "done-btn", type: "button" });
      const paint = () => {
        const on = GuideProgress.load(storage()).has(slug);
        btn.setAttribute("aria-pressed", String(on));
        btn.textContent = on ? "✓ Done — nice work" : "Mark topic as done";
      };
      btn.addEventListener("click", () => {
        GuideProgress.toggle(storage(), slug);
        document.querySelectorAll(".done-btn").forEach((b) => b.dispatchEvent(new Event("repaint")));
        const li = document.querySelector('.sidebar a[aria-current="page"]');
        if (li) {
          const on = GuideProgress.load(storage()).has(slug);
          li.parentElement.classList.toggle("done", on);
          li.querySelector(".nav-check").textContent = on ? "✓" : "";
        }
      });
      btn.addEventListener("repaint", paint);
      paint();
      return btn;
    },

    sectionJumps(main) {
      const links = [...main.querySelectorAll(":scope > section[id]")]
        .filter((s) => SECTION_LABELS[s.id])
        .map((s) => h("a", { href: "#" + s.id }, SECTION_LABELS[s.id]));
      return h("nav", { class: "jumps", "aria-label": "On this page" }, links);
    },

    pager(nav, slug) {
      const { prev, next } = GuideNav.neighbors(nav, slug);
      const card = (t, dir) => t
        ? h("a", { class: "pager-" + dir, href: GuideCore.topicHref(t.slug) },
            h("span", { class: "pager-dir" }, dir === "prev" ? "← Previous" : "Next →"),
            h("span", { class: "pager-title" }, String(t.n).padStart(2, "0") + " · " + t.title))
        : h("span", { class: "pager-" + dir + " pager-empty" });
      return h("nav", { class: "pager", "aria-label": "Previous and next topic" }, card(prev, "prev"), card(next, "next"));
    },

    interviewTools(section) {
      const qas = [...section.querySelectorAll("details.qa")];
      if (!qas.length) return;
      let level = "all";
      const buttons = [];
      const apply = () => {
        qas.forEach((q) => { q.hidden = level !== "all" && q.dataset.level !== level; });
        buttons.forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.level === level)));
      };
      const mk = (lv, label) => {
        const n = lv === "all" ? qas.length : qas.filter((q) => q.dataset.level === lv).length;
        const b = h("button", { type: "button", class: "chip chip-" + lv, "data-level": lv,
          onclick() { level = lv; apply(); } }, label + " ", h("span", { class: "chip-n" }, String(n)));
        buttons.push(b);
        return b;
      };
      let expanded = false;
      const expand = h("button", { type: "button", class: "chip chip-expand",
        onclick() {
          expanded = !expanded;
          qas.forEach((q) => { q.open = expanded; });
          expand.textContent = expanded ? "Collapse all" : "Expand all";
        } }, "Expand all");
      const slug = document.body.dataset.slug || "";
      const practice = root.GUIDE_PAGES && root.GUIDE_PAGES.interview && slug
        ? h("a", { class: "chip chip-practice", href: GuideCore.base() + "interview.html#topic=" + slug + "&mode=quiz" }, "Quiz me on these")
        : null;
      const bar = h("div", { class: "qa-tools", role: "toolbar", "aria-label": "Filter questions by level" },
        mk("all", "All"), LEVELS.map(([lv, label]) => mk(lv, label)), expand, practice);
      const heading = section.querySelector("h2");
      (heading || section.firstChild).after(bar);
      apply();
    },

    copyButtons() {
      document.querySelectorAll("figure.code").forEach((fig) => {
        const code = fig.querySelector("code");
        if (!code) return;
        const btn = h("button", { type: "button", class: "copy-btn", "aria-label": "Copy code" }, "Copy");
        btn.addEventListener("click", async () => {
          const txt = code.textContent;
          let ok = false;
          try { await navigator.clipboard.writeText(txt); ok = true; } catch (e) {
            const ta = h("textarea", { class: "sr-only" });
            ta.value = txt; document.body.append(ta); ta.select();
            try { ok = document.execCommand("copy"); } catch (e2) { ok = false; }
            ta.remove();
          }
          btn.textContent = ok ? "Copied" : "Press ⌘C";
          setTimeout(() => { btn.textContent = "Copy"; }, 1600);
        });
        fig.prepend(btn);
        const src = fig.dataset.src || fig.dataset.in || fig.dataset.file;
        if (src) fig.prepend(h("figcaption", { class: "code-path" }, GuideFigures.path(src)));
        fig.querySelectorAll("pre.output").forEach((out) => {
          out.dataset.cmd = GuideFigures.command({ run: out.dataset.run, test: out.dataset.test, testRun: out.dataset.testRun });
        });
      });
    },

    highlight() {
      if (!root.GuideHighlight) return;
      document.querySelectorAll("code.language-go").forEach((c) => {
        c.innerHTML = root.GuideHighlight.go(c.textContent);
      });
    },

    roadmapModel(nav, done) {
      return nav.map((p) => {
        const topics = p.topics.map((t) => ({ ...t, state: !t.ready ? "soon" : done.has(t.slug) ? "done" : "ready" }));
        return { part: p.part, phase: p.phase, topics, complete: topics.every((t) => t.state === "done") };
      });
    },

    initHome(nav) {
      const done = GuideProgress.load(storage());
      const prog = document.getElementById("progress");
      if (prog) {
        const c = GuideProgress.count(storage(), nav);
        const pct = c.ready ? Math.round((c.done / c.ready) * 100) : 0;
        prog.append(
          h("div", { class: "progress-bar", role: "progressbar", "aria-valuemin": "0", "aria-valuemax": String(c.ready),
            "aria-valuenow": String(c.done), "aria-label": "Topics finished" }, h("span", { style: `width:${pct}%` })),
          h("p", {}, c.ready === c.total
            ? (c.done
              ? `You've finished ${c.done} of the ${c.total} topics.`
              : `Nothing marked done yet. Start with Topic 1 and press "Mark topic as done" at the end of each topic.`)
            : (c.done
              ? `You've finished ${c.done} of the ${c.ready} topics written so far (${c.total} in the full guide).`
              : `Nothing marked done yet. ${c.ready} of ${c.total} topics are written. Start with Topic 1 and press "Mark topic as done" at the end.`)));
      }
      const map = document.getElementById("roadmap");
      if (!map) return;
      for (const p of GuideCore.roadmapModel(nav, done)) {
        const anyReady = p.topics.some((t) => t.state !== "soon");
        map.append(h("section", { class: "station" + (p.complete ? " complete" : "") },
          h("h3", {}, p.part, anyReady ? null : h("span", { class: "station-phase" }, "coming in phase " + p.phase)),
          h("ol", { class: "stops" }, p.topics.map((t) => h("li", { class: t.state },
            h("span", { class: "nav-n" }, String(t.n).padStart(2, "0")),
            t.state === "soon" ? h("span", {}, t.title) : h("a", { href: GuideCore.topicHref(t.slug) }, t.title),
            h("span", { class: "stop-mark", "aria-label": t.state === "done" ? "done" : null }, t.state === "done" ? "✓" : ""))))));
      }
    },

    init() {
      const nav = root.GUIDE_NAV || [];
      const slug = document.body.dataset.slug || "";
      document.documentElement.dataset.theme = GuideTheme.get(storage(), prefersDark());

      const main = document.querySelector("main");
      if (main && !main.id) main.id = "main";
      document.body.prepend(
        h("a", { class: "skip-link", href: "#main" }, "Skip to content"),
        GuideCore.topbar(),
        GuideCore.sidebar(nav, slug));
      document.body.classList.add("has-chrome");

      if (slug && main) {
        const header = main.querySelector(":scope > header");
        const meta = h("div", { class: "topic-meta" }, GuideCore.doneButton(slug), GuideCore.sectionJumps(main));
        if (header) header.after(meta); else main.prepend(meta);
        const end = h("footer", { class: "topic-end" }, GuideCore.doneButton(slug), GuideCore.pager(nav, slug));
        main.append(end);
        const interview = document.getElementById("interview");
        if (interview) GuideCore.interviewTools(interview);
      } else if (document.body.dataset.page === "project") {
        const interview = document.getElementById("interview");
        if (interview) GuideCore.interviewTools(interview);
      }

      GuideCore.highlight();
      GuideCore.copyButtons();
      if (root.GuideAnim) root.GuideAnim.mountAll(document, { reducedMotion: reducedMotion() });
      if (root.GuideSearch) root.GuideSearch.mount(document.getElementById("search"), root.SEARCH_INDEX || []);
      if (!slug && !document.body.dataset.page) GuideCore.initHome(nav);

      // Printing: open every answer so the printout is a complete study sheet.
      root.addEventListener("beforeprint", () => {
        document.querySelectorAll("details.qa").forEach((d) => {
          d.dataset.wasOpen = d.open ? "1" : ""; d.open = true; d.hidden = false;
        });
      });
      root.addEventListener("afterprint", () => {
        document.querySelectorAll("details.qa").forEach((d) => { d.open = d.dataset.wasOpen === "1"; });
      });

      // Close the mobile nav after choosing a topic or pressing Escape.
      document.addEventListener("keydown", (e) => {
        if (e.key === "Escape" && document.body.classList.contains("nav-open")) {
          document.body.classList.remove("nav-open");
          document.querySelector(".menu-btn").setAttribute("aria-expanded", "false");
        }
      });
    },
  };

  const api = { GuideProgress, GuideTheme, GuideNav, GuideCore, GuideFigures };
  Object.assign(root, api);
  if (typeof module !== "undefined") module.exports = api;

  if (typeof document !== "undefined" && typeof module === "undefined") {
    if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", GuideCore.init);
    else GuideCore.init();
  }
})(typeof window !== "undefined" ? window : globalThis);
