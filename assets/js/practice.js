/* Practice page: Solved checkboxes saved in localStorage, a solved count,
   a filter by Part and an "unsolved only" toggle. Pure helpers are exported
   for tests; mount() wires them to practice.html. */
(function (root) {
  const KEY = "goguide:solved";

  const GuidePractice = {
    /* loadSolved returns the saved exercise ids as a Set. Anything unreadable
       (missing, corrupt JSON, the wrong shape, storage that throws) is an empty set. */
    loadSolved(storage) {
      try {
        const v = JSON.parse(storage.getItem(KEY) || "[]");
        return new Set(Array.isArray(v) ? v.filter((x) => typeof x === "string") : []);
      } catch (e) {
        return new Set();
      }
    },

    saveSolved(storage, solved) {
      try {
        storage.setItem(KEY, JSON.stringify([...solved].sort()));
      } catch (e) {
        /* private mode or full storage: ticks last until the page closes */
      }
    },

    countLabel(n, total) {
      return n >= total ? `All ${total} solved` : `${n} of ${total} solved`;
    },

    /* isVisible: ex is {id, part}; filter is {part: "all" | part name, unsolvedOnly}. */
    isVisible(ex, filter, solved) {
      if (filter.part !== "all" && ex.part !== filter.part) return false;
      if (filter.unsolvedOnly && solved.has(ex.id)) return false;
      return true;
    },

    partsInOrder(exs) {
      return [...new Set(exs.map((e) => e.part))];
    },

    mount(doc, storage) {
      const articles = [...doc.querySelectorAll("article.ex")];
      const controls = doc.getElementById("px-controls");
      if (!articles.length || !controls) return;
      const exs = articles.map((a) => ({ id: a.id, part: a.dataset.part, el: a }));
      const solved = GuidePractice.loadSolved(storage);
      const filter = { part: "all", unsolvedOnly: false };

      const count = doc.createElement("p");
      count.className = "px-count";
      count.setAttribute("aria-live", "polite");

      const seg = doc.createElement("div");
      seg.className = "px-seg";
      seg.setAttribute("role", "group");
      seg.setAttribute("aria-label", "Show exercises from");
      const chip = (label, pressed) => {
        const b = doc.createElement("button");
        b.type = "button";
        b.className = "chip";
        b.textContent = label;
        b.setAttribute("aria-pressed", String(pressed));
        return b;
      };
      const partButtons = [["all", chip("All parts", true)]];
      for (const p of GuidePractice.partsInOrder(exs)) partButtons.push([p, chip(p, false)]);
      for (const [p, b] of partButtons) {
        b.dataset.part = p;
        b.addEventListener("click", () => {
          filter.part = p;
          for (const [q, c] of partButtons) c.setAttribute("aria-pressed", String(q === p));
          render();
        });
        seg.append(b);
      }
      const unsolved = chip("Unsolved only", false);
      unsolved.classList.add("px-unsolved");
      unsolved.addEventListener("click", () => {
        filter.unsolvedOnly = !filter.unsolvedOnly;
        unsolved.setAttribute("aria-pressed", String(filter.unsolvedOnly));
        render();
      });

      const empty = doc.createElement("p");
      empty.className = "px-empty";
      empty.textContent = "Every exercise here is solved. Choose another part, or turn off “Unsolved only”.";

      controls.replaceChildren(count, seg, unsolved, empty);
      controls.hidden = false;

      function render() {
        let shown = 0;
        for (const ex of exs) {
          const vis = GuidePractice.isVisible(ex, filter, solved);
          ex.el.hidden = !vis;
          ex.el.classList.toggle("is-solved", solved.has(ex.id));
          if (vis) shown++;
        }
        for (const sec of doc.querySelectorAll("section.px-part")) {
          sec.hidden = ![...sec.querySelectorAll("article.ex")].some((a) => !a.hidden);
        }
        empty.hidden = shown > 0;
        count.textContent = GuidePractice.countLabel(exs.filter((e) => solved.has(e.id)).length, exs.length);
      }

      for (const ex of exs) {
        const box = ex.el.querySelector(".ex-solved input");
        if (!box) continue;
        box.checked = solved.has(ex.id);
        box.addEventListener("change", () => {
          if (box.checked) solved.add(ex.id);
          else solved.delete(ex.id);
          GuidePractice.saveSolved(storage, solved);
          render();
        });
      }
      render();

      // A link to #exNN shows that exercise even if a filter would hide it.
      const reveal = () => {
        const target = root.location && root.location.hash ? doc.getElementById(root.location.hash.slice(1)) : null;
        if (!target || !target.matches("article.ex")) return;
        if (target.hidden) {
          filter.part = "all";
          filter.unsolvedOnly = false;
          for (const [q, c] of partButtons) c.setAttribute("aria-pressed", String(q === "all"));
          unsolved.setAttribute("aria-pressed", "false");
          render();
        }
        target.scrollIntoView();
      };
      root.addEventListener("hashchange", reveal);
      reveal();
    },
  };

  root.GuidePractice = GuidePractice;
  if (typeof module !== "undefined") module.exports = { GuidePractice };

  if (typeof document !== "undefined" && typeof module === "undefined") {
    const start = () => {
      let storage;
      try { storage = root.localStorage; } catch (e) { storage = { getItem: () => null, setItem() {} }; }
      GuidePractice.mount(document, storage);
    };
    if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
    else start();
  }
})(typeof window !== "undefined" ? window : globalThis);
