import { test, expect, describe } from "bun:test";
const { GuideProgress, GuideTheme, GuideNav } = require("../../assets/js/core.js");
const GUIDE_NAV = require("../../assets/js/nav-data.js");

function memStorage(init = {}) {
  const m = new Map(Object.entries(init));
  return {
    getItem: (k) => (m.has(k) ? m.get(k) : null),
    setItem: (k, v) => m.set(k, String(v)),
    removeItem: (k) => m.delete(k),
  };
}
const throwing = {
  getItem() { throw new Error("denied"); },
  setItem() { throw new Error("denied"); },
  removeItem() { throw new Error("denied"); },
};

const nav = [
  { part: "P0", phase: 1, topics: [
    { n: 1, slug: "01-a", title: "A", ready: true },
    { n: 2, slug: "02-b", title: "B", ready: false },
  ] },
  { part: "P1", phase: 2, topics: [{ n: 3, slug: "03-c", title: "C", ready: true }] },
];

describe("GuideProgress", () => {
  test("toggle flips state and load reflects it", () => {
    const s = memStorage();
    expect(GuideProgress.toggle(s, "01-a")).toBe(true);
    expect(GuideProgress.load(s).has("01-a")).toBe(true);
    expect(GuideProgress.toggle(s, "01-a")).toBe(false);
    expect(GuideProgress.load(s).has("01-a")).toBe(false);
  });
  test("corrupt JSON loads as empty", () => {
    expect(GuideProgress.load(memStorage({ "goguide:done": "not json" })).size).toBe(0);
  });
  test("non-array JSON loads as empty", () => {
    expect(GuideProgress.load(memStorage({ "goguide:done": '{"a":1}' })).size).toBe(0);
  });
  test("throwing storage never throws", () => {
    expect(GuideProgress.load(throwing).size).toBe(0);
    expect(GuideProgress.toggle(throwing, "01-a")).toBe(true);
  });
  test("null storage never throws", () => {
    expect(GuideProgress.load(null).size).toBe(0);
  });
  test("count reports done among ready topics", () => {
    const s = memStorage({ "goguide:done": JSON.stringify(["01-a", "02-b"]) });
    expect(GuideProgress.count(s, nav)).toEqual({ done: 1, ready: 2, total: 3 });
  });
});

describe("GuideTheme", () => {
  test("falls back to system preference", () => {
    expect(GuideTheme.get(memStorage(), true)).toBe("dark");
    expect(GuideTheme.get(memStorage(), false)).toBe("light");
  });
  test("stored choice wins", () => {
    const s = memStorage();
    GuideTheme.set(s, "dark");
    expect(GuideTheme.get(s, false)).toBe("dark");
  });
  test("ignores junk values", () => {
    expect(GuideTheme.get(memStorage({ "goguide:theme": "purple" }), false)).toBe("light");
  });
  test("throwing storage falls back", () => {
    expect(GuideTheme.get(throwing, true)).toBe("dark");
    expect(() => GuideTheme.set(throwing, "dark")).not.toThrow();
  });
});

describe("GuideNav", () => {
  test("flat lists every topic in order", () => {
    expect(GuideNav.flat(nav).map((t) => t.slug)).toEqual(["01-a", "02-b", "03-c"]);
  });
  test("neighbors skip topics that are not ready", () => {
    expect(GuideNav.neighbors(nav, "01-a")).toEqual({ prev: null, next: nav[1].topics[0] });
    expect(GuideNav.neighbors(nav, "03-c").prev.slug).toBe("01-a");
    expect(GuideNav.neighbors(nav, "03-c").next).toBe(null);
  });
  test("unknown slug has no neighbors", () => {
    expect(GuideNav.neighbors(nav, "zz")).toEqual({ prev: null, next: null });
  });
  test("partOf finds the part and its topic", () => {
    expect(GuideNav.find(nav, "03-c")).toEqual({ part: nav[1], topic: nav[1].topics[0] });
    expect(GuideNav.find(nav, "zz")).toBe(null);
  });
});

describe("GUIDE_NAV curriculum", () => {
  const all = GuideNav.flat(GUIDE_NAV);
  test("has 60 topics numbered 1..60 (Part 1B's 56-60 sit after Part 1)", () => {
    expect(all.length).toBe(60);
    expect(all.map((t) => t.n).sort((a, b) => a - b)).toEqual(Array.from({ length: 60 }, (_, i) => i + 1));
    expect(all.slice(12, 17).map((t) => t.n)).toEqual([56, 57, 58, 59, 60]);
    expect(all[17].n).toBe(13);
  });
  test("slugs are unique, well formed and prefixed by their number", () => {
    expect(new Set(all.map((t) => t.slug)).size).toBe(60);
    for (const t of all) {
      expect(t.slug).toMatch(/^\d\d-[a-z0-9-]+$/);
      expect(Number(t.slug.slice(0, 2))).toBe(t.n);
    }
  });
  test("12 parts, each with a phase 1..6", () => {
    expect(GUIDE_NAV.length).toBe(12);
    expect(GUIDE_NAV[2].part).toBe("Part 1B — Everyday Basics");
    for (const p of GUIDE_NAV) expect([1, 2, 3, 4, 5, 6]).toContain(p.phase);
  });
  test("phase 1 topic slugs match the plan", () => {
    expect(all.slice(0, 12).map((t) => t.slug)).toEqual([
      "01-setup", "02-program-structure", "03-variables", "04-types", "05-operators",
      "06-control-flow", "07-functions", "08-defer", "09-slices", "10-maps", "11-strings", "12-pointers",
    ]);
  });
});

describe("GuideCore.roadmapModel", () => {
  const { GuideCore } = require("../../assets/js/core.js");
  test("marks each topic done, ready or soon, and parts complete when all done", () => {
    const m = GuideCore.roadmapModel(nav, new Set(["01-a", "02-b"]));
    expect(m.map((p) => p.topics.map((t) => t.state))).toEqual([["done", "soon"], ["ready"]]);
    expect(m.map((p) => p.complete)).toEqual([false, false]);
    const all = GuideCore.roadmapModel(nav, new Set(["01-a", "03-c"]));
    expect(all[1].complete).toBe(true);
    expect(all[0].complete).toBe(false); // 02-b is not ready yet, so part 0 is not complete
  });
  test("keeps part metadata", () => {
    const m = GuideCore.roadmapModel(nav, new Set());
    expect(m[1]).toMatchObject({ part: "P1", phase: 2 });
  });
});

describe("GuideNav.extraLinks", () => {
  test("hidden until the page exists", () => {
    expect(GuideNav.extraLinks({ cheatsheet: false, interview: false }, "../")).toEqual([]);
    expect(GuideNav.extraLinks(undefined, "")).toEqual([]);
  });
  test("relative to the page depth", () => {
    const pages = { cheatsheet: true, interview: true };
    expect(GuideNav.extraLinks(pages, "../")).toEqual([
      { key: "cheatsheet", href: "../cheatsheet.html", label: "Cheatsheet" },
      { key: "interview", href: "../interview.html", label: "Interview prep" },
    ]);
    expect(GuideNav.extraLinks({ interview: true }, "")).toEqual([
      { key: "interview", href: "interview.html", label: "Interview prep" },
    ]);
  });
  test("the shop's project page comes right after Practice", () => {
    expect(GuideNav.extraLinks({ practice: true, project: true }, "").map((x) => x.key)).toEqual(["practice", "project"]);
    expect(GuideNav.extraLinks({ project: true }, "../")).toEqual([
      { key: "project", href: "../project.html", label: "Your project" },
    ]);
  });
});

describe("Part 1B placement (Phase 6)", () => {
  const nav = [{ part: "P1", topics: [{ n: 12, slug: "12-a", ready: true }] },
               { part: "P1B", topics: [{ n: 56, slug: "56-b", ready: true }, { n: 60, slug: "60-c", ready: true }] },
               { part: "P2", topics: [{ n: 13, slug: "13-d", ready: true }] }];
  test("neighbors follow array order, not topic numbers", () => {
    expect(GuideNav.neighbors(nav, "12-a").next.slug).toBe("56-b");
    expect(GuideNav.neighbors(nav, "60-c").next.slug).toBe("13-d");
    expect(GuideNav.neighbors(nav, "13-d").prev.slug).toBe("60-c");
  });
  test("extraLinks lists Practice after Interview prep", () => {
    expect(GuideNav.extraLinks({ cheatsheet: true, interview: true, practice: true }, "").map((x) => x.key))
      .toEqual(["cheatsheet", "interview", "practice"]);
    expect(GuideNav.extraLinks({ practice: true }, "../")).toEqual([{ key: "practice", href: "../practice.html", label: "Practice" }]);
  });
});

describe("GuideFigures", () => {
  const { GuideFigures } = require("../../assets/js/core.js");
  test("shop paths drop the checkpoint folder", () => {
    expect(GuideFigures.path("shop/part-00/cmd/dukaan/main.go")).toBe("cmd/dukaan/main.go");
    expect(GuideFigures.path("shop/part-01b/go.mod")).toBe("go.mod");
    expect(GuideFigures.path("09-slices/append/main.go")).toBe("code/09-slices/append/main.go");
  });
  test("commands match what you type in the project", () => {
    expect(GuideFigures.command({ run: "shop/part-00/cmd/dukaan" })).toBe("$ go run ./cmd/dukaan");
    expect(GuideFigures.command({ test: "shop/part-02/money" })).toBe("$ go test -v ./money");
    expect(GuideFigures.command({ test: "shop/part-02/money", testRun: "TestA|TestB" })).toBe("$ go test -v -run 'TestA|TestB' ./money");
    expect(GuideFigures.command({ test: "shop/part-02" })).toBe("$ go test -v .");
    expect(GuideFigures.command({ run: "01-setup/hello" })).toBe("$ go run .");
    expect(GuideFigures.command({ test: "31-testing/discount" })).toBe("$ go test -v .");
    expect(GuideFigures.command({})).toBe("$ go run .");
  });
});
