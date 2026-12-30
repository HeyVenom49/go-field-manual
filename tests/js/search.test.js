import { test, expect } from "bun:test";
const { query, normalize, hrefFor } = require("../../assets/js/search.js");

const idx = [
  { slug: "09-slices", title: "Arrays & Slices", kind: "question", text: "How does append grow a slice's capacity?", anchor: "interview" },
  { slug: "09-slices", title: "Arrays & Slices", kind: "topic", text: "Arrays & Slices", anchor: "" },
  { slug: "09-slices", title: "Arrays & Slices", kind: "heading", text: "Slice header: ptr, len, cap", anchor: "concept" },
  { slug: "10-maps", title: "Maps", kind: "heading", text: "Writing to a nil map panics", anchor: "gotchas" },
  { slug: "11-strings", title: "Strings", kind: "heading", text: "Résumé parsing with runes", anchor: "concept" },
];

test("empty or blank query returns nothing", () => {
  expect(query(idx, "")).toEqual([]);
  expect(query(idx, "   ")).toEqual([]);
});

test("regex metacharacters are treated literally", () => {
  expect(() => query(idx, "(*[")).not.toThrow();
  expect(query(idx, "(*[")).toEqual([]);
  expect(query(idx, "&")[0].kind).toBe("topic");
});

test("all terms must match", () => {
  const r = query(idx, "slice cap");
  expect(r.length).toBe(2);
  expect(r.every((e) => e.slug === "09-slices")).toBe(true);
  expect(query(idx, "slice panics")).toEqual([]);
});

test("title matches rank above questions", () => {
  const r = query(idx, "Slice");
  expect(r[0].kind).toBe("topic");
  expect(r[r.length - 1].kind).toBe("question");
});

test("case and accent insensitive", () => {
  expect(query(idx, "RESUME")[0].slug).toBe("11-strings");
  expect(normalize("Résumé")).toBe("resume");
});

test("limit caps results", () => {
  expect(query(idx, "a", 2).length).toBe(2);
});

test("hrefFor depends on page depth", () => {
  expect(hrefFor(idx[2], true)).toBe("../topics/09-slices.html#concept");
  expect(hrefFor(idx[1], false)).toBe("topics/09-slices.html");
});
