/* The interview page: filters (level, topic, status), list mode and quiz mode.
   Filters live in the URL hash so a filtered view can be bookmarked over file://.
   Logic that can be tested without a browser lives in interview.js (GuideInterview). */
(function () {
  "use strict";
  const GI = window.GuideInterview;
  const DATA = window.INTERVIEW_DATA || [];
  const LEVELS = [["fresher", "Fresher"], ["mid", "Mid"], ["experienced", "Experienced"]];
  const STATUSES = [["all", "All"], ["review", "Review again"], ["unmarked", "Not marked yet"]];

  function storage() { try { return window.localStorage; } catch (e) { return null; } }

  function h(tag, attrs, ...kids) {
    const el = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v == null || v === false) continue;
      if (k === "class") el.className = v;
      else if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
      else el.setAttribute(k, v === true ? "" : String(v));
    }
    for (const k of kids.flat()) if (k != null) el.append(k);
    return el;
  }

  // Topics in guide order, with their Part, from the data itself.
  const topics = [];
  const bySlug = new Map();
  for (const x of DATA) {
    if (!bySlug.has(x.slug)) {
      const t = { slug: x.slug, title: x.title, part: x.part, n: parseInt(x.slug, 10), count: 0 };
      bySlug.set(x.slug, t);
      topics.push(t);
    }
    bySlug.get(x.slug).count++;
  }
  topics.splice(0, topics.length, ...GI.orderTopics(topics, window.GUIDE_NAV));
  const parts = [];
  for (const t of topics) {
    let p = parts[parts.length - 1];
    if (!p || p.name !== t.part) parts.push((p = { name: t.part, topics: [] }));
    p.topics.push(t);
  }

  let state = GI.parseHash(location.hash, topics.map((t) => t.slug));
  let marks = GI.loadMarks(storage());
  let current = null; // the quiz question on screen

  const $ = (id) => document.getElementById(id);

  /* ---------- filters ---------- */
  function writeHash() {
    const hash = GI.toHash(state);
    if (hash === location.hash || (!hash && !location.hash)) return;
    try { history.replaceState(null, "", hash || location.pathname + location.search); }
    catch (e) { location.hash = hash; }
  }

  function changed() { writeHash(); paintControls(); renderResults(); }

  function levelChips() {
    return LEVELS.map(([lv, label]) => h("button", {
      type: "button", class: "chip", "data-level": lv,
      onclick() { state.levels.has(lv) ? state.levels.delete(lv) : state.levels.add(lv); changed(); },
    }, label + " ", h("span", { class: "chip-n" }, String(DATA.filter((x) => x.level === lv).length))));
  }

  function statusChips() {
    return STATUSES.map(([st, label]) => h("button", {
      type: "button", class: "chip", "data-status": st,
      onclick() { state.status = st; changed(); },
    }, label));
  }

  function topicPicker() {
    const groups = parts.map((p) => {
      const partBox = h("input", { type: "checkbox", "data-part": p.name,
        onchange(e) { p.topics.forEach((t) => (e.target.checked ? state.slugs.add(t.slug) : state.slugs.delete(t.slug))); changed(); } });
      return h("fieldset", { class: "iv-part" },
        h("legend", null, h("label", null, partBox, " " + p.name)),
        p.topics.map((t) => h("label", { class: "iv-topic" },
          h("input", { type: "checkbox", value: t.slug,
            onchange(e) { e.target.checked ? state.slugs.add(t.slug) : state.slugs.delete(t.slug); changed(); } }),
          " ", h("span", { class: "iv-tn" }, String(t.n).padStart(2, "0")), " " + t.title,
          h("span", { class: "chip-n" }, " " + t.count))));
    });
    return h("details", { class: "iv-topics", id: "iv-topics" },
      h("summary", { id: "iv-topics-summary" }, "All topics"),
      h("div", { class: "iv-topics-body" },
        h("button", { type: "button", class: "chip", onclick() { state.slugs.clear(); changed(); } }, "All topics"),
        groups));
  }

  function paintControls() {
    document.querySelectorAll("[data-level]").forEach((b) => {
      if (b.closest("#iv-controls")) b.setAttribute("aria-pressed", String(state.levels.has(b.dataset.level)));
    });
    document.querySelectorAll("#iv-controls [data-status]").forEach((b) => b.setAttribute("aria-pressed", String(state.status === b.dataset.status)));
    document.querySelectorAll("#iv-controls [data-mode]").forEach((b) => b.setAttribute("aria-pressed", String(state.mode === b.dataset.mode)));
    document.querySelectorAll(".iv-topic input").forEach((c) => { c.checked = state.slugs.has(c.value); });
    document.querySelectorAll(".iv-part input[data-part]").forEach((c) => {
      const p = parts.find((x) => x.name === c.dataset.part);
      const on = p.topics.filter((t) => state.slugs.has(t.slug)).length;
      c.checked = on === p.topics.length;
      c.indeterminate = on > 0 && on < p.topics.length;
    });
    const n = state.slugs.size;
    $("iv-topics-summary").textContent = n === 0 ? "All topics" : n === 1 ? "1 topic: " + bySlug.get([...state.slugs][0]).title : n + " topics";
    $("iv-clear").hidden = !GI.toHash({ ...state, mode: "list" });
  }

  /* ---------- marks ---------- */
  function setMark(id, mark) {
    marks = GI.setMark(storage(), id, marks[id] === mark ? null : mark); // pressing again clears it
    paintMarks(id);
    paintCounts();
  }

  function markButtons(id) {
    return h("div", { class: "iv-marks", role: "group", "aria-label": "Mark this question" },
      h("button", { type: "button", class: "chip iv-know", "data-mark": "know", "data-id": id, onclick() { setMark(id, "know"); } }, "Know it"),
      h("button", { type: "button", class: "chip iv-review", "data-mark": "review", "data-id": id, onclick() { setMark(id, "review"); } }, "Review again"));
  }

  function paintMarks(id) {
    document.querySelectorAll(`[data-id="${CSS.escape(id)}"]`).forEach((b) => b.setAttribute("aria-pressed", String(marks[id] === b.dataset.mark)));
    document.querySelectorAll(`[data-qid="${CSS.escape(id)}"]`).forEach((el) => { el.dataset.mark = marks[id] || ""; });
  }

  function paintCounts() {
    const c = GI.counts(DATA, marks);
    $("iv-progress").textContent = `Known ${c.know} · To review ${c.review}`;
  }

  /* ---------- results ---------- */
  function renderResults() {
    const list = GI.filter(DATA, state, marks);
    $("iv-count").textContent = list.length === 1 ? "1 question matches" : `${list.length} questions match`;
    paintCounts();
    $("iv-list").hidden = state.mode !== "list";
    $("iv-quiz").hidden = state.mode !== "quiz";
    if (state.mode === "list") renderList(list); else renderQuiz(list, false);
  }

  const topicPos = new Map(topics.map((t, i) => [t.slug, i]));
  function renderList(list) {
    list = [...list].sort((a, b) => topicPos.get(a.slug) - topicPos.get(b.slug)); // stable: keeps page order within a topic
    const box = $("iv-list");
    if (!list.length) { box.replaceChildren(emptyNote()); return; }
    const out = [];
    let group = null;
    for (const x of list) {
      if (!group || group.slug !== x.slug) {
        const t = bySlug.get(x.slug);
        group = { slug: x.slug, body: h("div", { class: "iv-group-body" }) };
        out.push(h("section", { class: "iv-group" },
          h("h2", null, h("span", { class: "iv-tn" }, String(t.n).padStart(2, "0")), " ",
            h("a", { href: "topics/" + x.slug + ".html#interview" }, t.title)),
          group.body));
      }
      const ans = h("div", { class: "answer" });
      ans.innerHTML = x.a; // generated from the guide's own topic pages
      group.body.append(h("details", { class: "qa", "data-level": x.level, "data-qid": x.id, "data-mark": marks[x.id] || "" },
        h("summary", null, x.q), ans, markButtons(x.id)));
      paintMarksInto(group.body.lastChild, x.id);
    }
    box.replaceChildren(...out);
  }

  function paintMarksInto(el, id) {
    el.querySelectorAll("[data-mark][data-id]").forEach((b) => b.setAttribute("aria-pressed", String(marks[id] === b.dataset.mark)));
  }

  function emptyNote() {
    return h("p", { class: "iv-empty" }, state.status === "review"
      ? "Nothing marked \u201cReview again\u201d matches these filters. Mark questions while you practise and they collect here."
      : "No questions match these filters. Clear a filter to see more.");
  }

  function renderQuiz(list, next) {
    const card = $("iv-card");
    if (!list.length) { current = null; card.replaceChildren(emptyNote()); return; }
    // Keep the question on screen when it still matches; otherwise (or on Next) pick another.
    if (next || !current || !list.some((x) => x.id === current.id)) {
      const pool = list.length > 1 && current ? list.filter((x) => x.id !== current.id) : list;
      current = GI.pickRandom(pool, Math.random);
    }
    GI.render(card, current);
    card.dataset.qid = current.id;
    card.dataset.mark = marks[current.id] || "";
    const meta = card.querySelector(".quiz-meta");
    if (meta) {
      const t = bySlug.get(current.slug);
      meta.replaceChildren(h("a", { href: "topics/" + current.slug + ".html#interview" }, String(t.n).padStart(2, "0") + " " + t.title),
        h("span", { class: "iv-level", "data-level": current.level }, current.level));
    }
    const reveal = card.querySelector('[data-action="reveal"]');
    const bar = h("div", { class: "iv-quiz-actions" },
      reveal,
      h("button", { type: "button", class: "btn iv-know", "data-mark": "know", "data-id": current.id, onclick() { setMark(current.id, "know"); } }, "Know it"),
      h("button", { type: "button", class: "btn iv-review", "data-mark": "review", "data-id": current.id, onclick() { setMark(current.id, "review"); } }, "Review again"),
      h("button", { type: "button", class: "btn btn-primary", id: "iv-next", onclick: nextQuestion }, "Next question"));
    card.querySelector(".answer").before(bar);
    paintMarksInto(card, current.id);
  }

  function nextQuestion() { renderQuiz(GI.filter(DATA, state, marks), true); }

  /* ---------- keyboard (quiz mode) ---------- */
  function onKey(e) {
    if (state.mode !== "quiz" || e.altKey || e.ctrlKey || e.metaKey) return;
    const t = e.target instanceof Element ? e.target : null; // the target can be document itself
    if (t && t.closest("input, textarea, select, [contenteditable]")) return;
    const k = e.key.toLowerCase();
    if (e.key === " ") {
      if (t && t.closest("button, a, summary")) return; // native activation of the focused control
      const r = document.querySelector('#iv-card [data-action="reveal"]');
      if (r) { e.preventDefault(); r.click(); }
    } else if (k === "k" && current) { setMark(current.id, "know"); }
    else if (k === "r" && current) { setMark(current.id, "review"); }
    else if (k === "n") { nextQuestion(); }
  }

  /* ---------- mount ---------- */
  function mount() {
    const root = $("iv-app");
    if (!root || !GI) return;
    $("iv-total").textContent = String(DATA.length);
    $("iv-topic-total").textContent = String(topics.length);
    root.replaceChildren(
      h("div", { class: "iv-controls", id: "iv-controls" },
        h("div", { class: "iv-row" },
          h("span", { class: "iv-label", id: "lbl-mode" }, "Mode"),
          h("div", { class: "iv-seg", role: "group", "aria-labelledby": "lbl-mode" },
            h("button", { type: "button", class: "chip", "data-mode": "list", onclick() { state.mode = "list"; changed(); } }, "List"),
            h("button", { type: "button", class: "chip", "data-mode": "quiz", onclick() { state.mode = "quiz"; changed(); } }, "Quiz"))),
        h("div", { class: "iv-row" },
          h("span", { class: "iv-label", id: "lbl-level" }, "Level"),
          h("div", { class: "iv-seg", role: "group", "aria-labelledby": "lbl-level" }, levelChips())),
        h("div", { class: "iv-row" },
          h("span", { class: "iv-label", id: "lbl-status" }, "Show"),
          h("div", { class: "iv-seg", role: "group", "aria-labelledby": "lbl-status" }, statusChips())),
        h("div", { class: "iv-row" },
          h("span", { class: "iv-label" }, "Topics"),
          topicPicker()),
        h("p", { class: "iv-summary", "aria-live": "polite" },
          h("strong", { id: "iv-count" }), h("span", { id: "iv-progress", class: "iv-progress" }),
          h("button", { type: "button", class: "chip", id: "iv-clear",
            onclick() { state = { levels: new Set(), slugs: new Set(), status: "all", mode: state.mode }; changed(); } }, "Clear filters"))),
      h("div", { id: "iv-list", class: "iv-list" }),
      h("div", { id: "iv-quiz", class: "iv-quiz", hidden: true },
        h("article", { id: "iv-card", class: "iv-card" }),
        h("p", { class: "iv-keys" }, "Keyboard: ", h("kbd", null, "Space"), " shows the answer, ", h("kbd", null, "K"), " know it, ",
          h("kbd", null, "R"), " review again, ", h("kbd", null, "N"), " next question.")));
    document.addEventListener("keydown", onKey);
    window.addEventListener("hashchange", () => {
      state = GI.parseHash(location.hash, topics.map((t) => t.slug));
      paintControls(); renderResults();
    });
    window.addEventListener("storage", (e) => { if (e.key === "goguide:qa") { marks = GI.loadMarks(storage()); renderResults(); } });
    writeHash(); // normalise a hand-edited hash
    paintControls();
    renderResults();
  }

  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", mount); else mount();
})();
