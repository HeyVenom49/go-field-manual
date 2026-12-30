import { test, expect, describe } from "bun:test";
const { GuidePractice: P } = require("../../assets/js/practice.js");

function memStorage(init = {}) {
  const m = new Map(Object.entries(init));
  return { getItem: (k) => (m.has(k) ? m.get(k) : null), setItem: (k, v) => m.set(k, String(v)), m };
}

describe("solved storage", () => {
  test("reads a saved list", () => {
    const s = memStorage({ "goguide:solved": '["ex01","ex21"]' });
    expect([...P.loadSolved(s)].sort()).toEqual(["ex01", "ex21"]);
  });
  test("missing, corrupt or wrong-shaped data gives an empty set", () => {
    expect(P.loadSolved(memStorage()).size).toBe(0);
    expect(P.loadSolved(memStorage({ "goguide:solved": "{nope" })).size).toBe(0);
    expect(P.loadSolved(memStorage({ "goguide:solved": '{"ex01":true}' })).size).toBe(0);
    expect([...P.loadSolved(memStorage({ "goguide:solved": '["ex02", 5, null]' }))]).toEqual(["ex02"]);
  });
  test("storage that throws (private mode) is survivable", () => {
    const bad = { getItem() { throw new Error("denied"); }, setItem() { throw new Error("denied"); } };
    expect(P.loadSolved(bad).size).toBe(0);
    expect(() => P.saveSolved(bad, new Set(["ex01"]))).not.toThrow();
  });
  test("saves sorted, round-trips", () => {
    const s = memStorage();
    P.saveSolved(s, new Set(["ex10", "ex02"]));
    expect(s.m.get("goguide:solved")).toBe('["ex02","ex10"]');
    expect([...P.loadSolved(s)]).toEqual(["ex02", "ex10"]);
  });
});

describe("count label", () => {
  test("wording", () => {
    expect(P.countLabel(0, 40)).toBe("0 of 40 solved");
    expect(P.countLabel(1, 40)).toBe("1 of 40 solved");
    expect(P.countLabel(40, 40)).toBe("All 40 solved");
  });
});

describe("visibility", () => {
  const ex = { id: "ex15", part: "Part 1B" };
  test("all parts, everything shown", () => {
    expect(P.isVisible(ex, { part: "all", unsolvedOnly: false }, new Set())).toBe(true);
  });
  test("part filter", () => {
    expect(P.isVisible(ex, { part: "Part 1B", unsolvedOnly: false }, new Set())).toBe(true);
    expect(P.isVisible(ex, { part: "Part 1", unsolvedOnly: false }, new Set())).toBe(false);
  });
  test("unsolved only hides solved exercises", () => {
    const solved = new Set(["ex15"]);
    expect(P.isVisible(ex, { part: "all", unsolvedOnly: true }, solved)).toBe(false);
    expect(P.isVisible(ex, { part: "all", unsolvedOnly: false }, solved)).toBe(true);
  });
});

describe("parts in page order", () => {
  test("unique, first-seen order", () => {
    const exs = [{ part: "Part 1" }, { part: "Part 1" }, { part: "Part 1B" }, { part: "Part 2" }, { part: "Part 1B" }];
    expect(P.partsInOrder(exs)).toEqual(["Part 1", "Part 1B", "Part 2"]);
  });
});
