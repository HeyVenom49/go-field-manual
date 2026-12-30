/* Interview page logic: filtering, quiz picking, and "know it / review again" marks.
   Plain script (no modules) so it works from file://. Data comes from interview-data.js. */
(function (root) {
  const MARKS_KEY = "goguide:qa";
  const MARKS = ["know", "review"];
  const LEVELS = ["fresher", "mid", "experienced"];
  const STATUSES = ["all", "review", "unmarked"];

  const GuideInterview = {
    /* filter returns the questions matching every active criterion.
       Empty or missing sets mean "no restriction"; status is all | review | unmarked. */
    filter(data, f, marks) {
      const levels = f.levels && f.levels.size ? f.levels : null;
      const slugs = f.slugs && f.slugs.size ? f.slugs : null;
      const status = f.status || "all";
      return data.filter((x) => {
        if (levels && !levels.has(x.level)) return false;
        if (slugs && !slugs.has(x.slug)) return false;
        if (status === "review") return marks[x.id] === "review";
        if (status === "unmarked") return !marks[x.id];
        return true;
      });
    },

    pickRandom(list, rng) {
      if (!list.length) return null;
      return list[Math.min(list.length - 1, Math.floor(rng() * list.length))];
    },

    loadMarks(storage) {
      try {
        const v = JSON.parse((storage && storage.getItem(MARKS_KEY)) || "{}");
        if (!v || typeof v !== "object" || Array.isArray(v)) return {};
        const out = {};
        for (const [id, m] of Object.entries(v)) if (MARKS.includes(m)) out[id] = m;
        return out;
      } catch (e) { return {}; }
    },

    setMark(storage, id, mark) {
      const marks = GuideInterview.loadMarks(storage);
      if (MARKS.includes(mark)) marks[id] = mark; else delete marks[id];
      try { storage.setItem(MARKS_KEY, JSON.stringify(marks)); } catch (e) { /* private mode */ }
      return marks;
    },

    /* counts only marks whose question still exists. */
    counts(data, marks) {
      const c = { know: 0, review: 0 };
      for (const x of data) if (marks[x.id]) c[marks[x.id]]++;
      return c;
    },

    /* orderTopics returns topics ({slug, n}) in curriculum order: their position in
       the nav, so Part 1B (topics 56-60) comes right after Part 1. Topics the nav
       doesn't list go last, by number; with no nav it's plain number order. */
    orderTopics(topics, nav) {
      const pos = new Map();
      (nav || []).forEach((p) => (p.topics || []).forEach((t) => pos.set(t.slug, pos.size)));
      const key = (t) => (pos.has(t.slug) ? pos.get(t.slug) : Infinity);
      return [...topics].sort((a, b) => key(a) - key(b) || a.n - b.n);
    },

    /* parseHash turns "#level=mid&topic=34-http-server&status=review&mode=quiz" into
       filters. Unknown values are dropped (an old bookmark never empties the list). */
    parseHash(hash, knownSlugs) {
      const f = { levels: new Set(), slugs: new Set(), status: "all", mode: "list" };
      const known = new Set(knownSlugs || []);
      let params;
      try { params = new URLSearchParams(String(hash || "").replace(/^#/, "")); } catch (e) { return f; }
      const list = (k) => (params.get(k) || "").split(",").filter(Boolean);
      for (const l of list("level")) if (LEVELS.includes(l)) f.levels.add(l);
      for (const s of list("topic")) if (known.has(s)) f.slugs.add(s);
      if (STATUSES.includes(params.get("status"))) f.status = params.get("status");
      if (params.get("mode") === "quiz") f.mode = "quiz";
      return f;
    },

    /* toHash is the inverse of parseHash; defaults are left out, so no filter is "". */
    toHash(f) {
      const parts = [];
      const sorted = (set) => [...(set || [])].sort();
      if (f.levels && f.levels.size) parts.push("level=" + LEVELS.filter((l) => f.levels.has(l)).join(","));
      if (f.slugs && f.slugs.size) parts.push("topic=" + sorted(f.slugs).join(","));
      if (f.status && f.status !== "all") parts.push("status=" + f.status);
      if (f.mode === "quiz") parts.push("mode=quiz");
      return parts.length ? "#" + parts.join("&") : "";
    },

    /* render draws one question with a "Show answer" toggle into container.
       The answer HTML comes from the guide's own pages (same origin, generated). */
    render(container, item, doc) {
      doc = doc || root.document;
      const el = (tag, cls, txt) => {
        const e = doc.createElement(tag);
        if (cls) e.className = cls;
        if (txt !== undefined) e.textContent = txt;
        return e;
      };
      if (!item) {
        container.replaceChildren(el("p", "quiz-empty", "No questions match these filters. Clear a filter to see more."));
        return;
      }
      const meta = el("p", "quiz-meta", `${item.title || item.slug} · ${item.level}`);
      const q = el("p", "quiz-q", item.q);
      const ans = el("div", "answer");
      ans.innerHTML = item.a;
      ans.hidden = true;
      const btn = el("button", "btn", "Show answer");
      btn.setAttribute("type", "button");
      btn.setAttribute("data-action", "reveal");
      btn.setAttribute("aria-expanded", "false");
      btn.addEventListener("click", () => {
        ans.hidden = !ans.hidden;
        btn.setAttribute("aria-expanded", String(!ans.hidden));
        btn.textContent = ans.hidden ? "Show answer" : "Hide answer";
      });
      container.replaceChildren(meta, q, btn, ans);
    },
  };

  root.GuideInterview = GuideInterview;
  if (typeof module !== "undefined") module.exports = { GuideInterview };
})(typeof window !== "undefined" ? window : globalThis);
