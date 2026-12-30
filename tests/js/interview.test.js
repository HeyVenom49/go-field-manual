import { test, expect, describe } from "bun:test";
const { GuideInterview } = require("../../assets/js/interview.js");

function memStorage(init = {}) {
  const m = new Map(Object.entries(init));
  return { getItem: (k) => (m.has(k) ? m.get(k) : null), setItem: (k, v) => m.set(k, String(v)) };
}

// A tiny fake DOM: enough for render() (createElement, append, innerHTML, hidden, click).
function fakeDoc() {
  const make = (tag) => {
    const el = {
      tagName: tag.toUpperCase(), children: [], attrs: {}, hidden: false, textContent: "", innerHTML: "", listeners: {},
      className: "",
      append(...kids) { this.children.push(...kids); },
      replaceChildren(...kids) { this.children = kids; },
      setAttribute(k, v) { this.attrs[k] = String(v); },
      addEventListener(type, fn) { (this.listeners[type] ||= []).push(fn); },
      click() { (this.listeners.click || []).forEach((fn) => fn({ preventDefault() {} })); },
    };
    return el;
  };
  return { createElement: make };
}
const find = (el, pred) => { if (pred(el)) return el; for (const k of el.children) { const r = find(k, pred); if (r) return r; } return null; };

const data = [
  { id: "01-a:1", slug: "01-a", part: "P0", level: "fresher", q: "Q1", a: "<p>A1</p>" },
  { id: "01-a:2", slug: "01-a", part: "P0", level: "mid", q: "Q2", a: "<p>A2</p>" },
  { id: "02-b:3", slug: "02-b", part: "P1", level: "experienced", q: "Q3", a: "<p>A3</p>" },
  { id: "02-b:4", slug: "02-b", part: "P1", level: "mid", q: "Q4", a: "<pre><code>x := 1</code></pre><ul><li>one</li></ul>" },
];

describe("GuideInterview.filter", () => {
  test("by level", () => {
    const r = GuideInterview.filter(data, { levels: new Set(["mid"]) }, {});
    expect(r.map((x) => x.id)).toEqual(["01-a:2", "02-b:4"]);
  });
  test("by topic", () => {
    const r = GuideInterview.filter(data, { slugs: new Set(["02-b"]) }, {});
    expect(r.map((x) => x.id)).toEqual(["02-b:3", "02-b:4"]);
  });
  test("empty sets mean no restriction", () => {
    expect(GuideInterview.filter(data, { levels: new Set(), slugs: new Set() }, {}).length).toBe(4);
  });
  test("status review and unmarked", () => {
    const marks = { "01-a:1": "review", "02-b:3": "know", "gone:9": "review" };
    expect(GuideInterview.filter(data, { status: "review" }, marks).map((x) => x.id)).toEqual(["01-a:1"]);
    expect(GuideInterview.filter(data, { status: "unmarked" }, marks).map((x) => x.id)).toEqual(["01-a:2", "02-b:4"]);
  });
});

describe("GuideInterview.pickRandom", () => {
  test("empty list gives null", () => expect(GuideInterview.pickRandom([], () => 0.5)).toBeNull());
  test("uses the rng", () => {
    expect(GuideInterview.pickRandom(data, () => 0)).toBe(data[0]);
    expect(GuideInterview.pickRandom(data, () => 0.99)).toBe(data[3]);
  });
});

describe("GuideInterview marks", () => {
  test("corrupt JSON loads as empty", () => {
    expect(GuideInterview.loadMarks(memStorage({ "goguide:qa": "{nope" }))).toEqual({});
    expect(GuideInterview.loadMarks(memStorage({ "goguide:qa": "[1,2]" }))).toEqual({});
  });
  test("set, change and clear a mark", () => {
    const s = memStorage();
    GuideInterview.setMark(s, "01-a:1", "know");
    GuideInterview.setMark(s, "02-b:3", "review");
    GuideInterview.setMark(s, "01-a:1", null);
    expect(GuideInterview.loadMarks(s)).toEqual({ "02-b:3": "review" });
  });
  test("ignores invalid mark values", () => {
    const s = memStorage({ "goguide:qa": JSON.stringify({ a: "know", b: "maybe" }) });
    expect(GuideInterview.loadMarks(s)).toEqual({ a: "know" });
  });
  test("counts known and to-review among existing ids only", () => {
    const marks = { "01-a:1": "know", "02-b:3": "review", "gone:9": "know" };
    expect(GuideInterview.counts(data, marks)).toEqual({ know: 1, review: 1 });
  });
});

describe("GuideInterview.render", () => {
  test("renders answer HTML, hidden until the toggle is clicked", () => {
    const doc = fakeDoc();
    const box = doc.createElement("div");
    GuideInterview.render(box, data[3], doc);
    const q = find(box, (e) => e.className === "quiz-q");
    const ans = find(box, (e) => e.className === "answer");
    const btn = find(box, (e) => e.tagName === "BUTTON" && e.attrs["data-action"] === "reveal");
    expect(q.textContent).toBe("Q4");
    expect(ans.hidden).toBe(true);
    expect(ans.innerHTML).toContain("<pre><code>x := 1</code></pre>");
    expect(ans.innerHTML).toContain("<li>one</li>");
    btn.click();
    expect(ans.hidden).toBe(false);
    expect(btn.attrs["aria-expanded"]).toBe("true");
  });
  test("null item renders an empty-state message", () => {
    const doc = fakeDoc();
    const box = doc.createElement("div");
    GuideInterview.render(box, null, doc);
    expect(find(box, (e) => /No questions match/.test(e.textContent))).not.toBeNull();
  });
});

describe("URL hash filters", () => {
  const known = ["01-a", "02-b"];

  test("parseHash reads levels, topics, status and mode", () => {
    const f = GuideInterview.parseHash("#level=mid,experienced&topic=02-b&status=review&mode=quiz", known);
    expect([...f.levels].sort()).toEqual(["experienced", "mid"]);
    expect([...f.slugs]).toEqual(["02-b"]);
    expect(f.status).toBe("review");
    expect(f.mode).toBe("quiz");
  });

  test("parseHash drops unknown values instead of filtering everything out", () => {
    const f = GuideInterview.parseHash("#level=guru,mid&topic=99-nope,01-a&status=bogus&mode=x", known);
    expect([...f.levels]).toEqual(["mid"]);
    expect([...f.slugs]).toEqual(["01-a"]);
    expect(f.status).toBe("all");
    expect(f.mode).toBe("list");
  });

  test("parseHash of an empty or garbage hash is the unfiltered list", () => {
    for (const h of ["", "#", "#%E0%A4%A", "#=&&="]) {
      const f = GuideInterview.parseHash(h, known);
      expect(f.levels.size).toBe(0);
      expect(f.slugs.size).toBe(0);
      expect(f.status).toBe("all");
      expect(f.mode).toBe("list");
    }
  });

  test("toHash round-trips through parseHash and omits defaults", () => {
    const f = { levels: new Set(["experienced"]), slugs: new Set(["02-b", "01-a"]), status: "unmarked", mode: "quiz" };
    const h = GuideInterview.toHash(f);
    expect(h).toBe("#level=experienced&topic=01-a,02-b&status=unmarked&mode=quiz");
    const back = GuideInterview.parseHash(h, known);
    expect([...back.slugs]).toEqual(["01-a", "02-b"]);
    expect(GuideInterview.toHash({ levels: new Set(), slugs: new Set(), status: "all", mode: "list" })).toBe("");
  });
});

describe("topic order follows the nav (Part 1B sits after Part 1)", () => {
  const topics = [{ slug: "13-d", n: 13 }, { slug: "56-b", n: 56 }, { slug: "12-a", n: 12 }, { slug: "99-x", n: 99 }];
  const nav = [{ topics: [{ slug: "12-a" }] }, { topics: [{ slug: "56-b" }] }, { topics: [{ slug: "13-d" }] }];
  test("orderTopics sorts by nav position, unknown topics last by number", () => {
    expect(GuideInterview.orderTopics(topics, nav).map((t) => t.slug)).toEqual(["12-a", "56-b", "13-d", "99-x"]);
  });
  test("orderTopics without a nav falls back to number order", () => {
    expect(GuideInterview.orderTopics(topics, undefined).map((t) => t.slug)).toEqual(["12-a", "13-d", "56-b", "99-x"]);
  });
});
