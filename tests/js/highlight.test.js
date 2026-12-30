import { test, expect } from "bun:test";
const { go } = require("../../assets/js/highlight.js");

const strip = (h) => h.replace(/<[^>]+>/g, "")
  .replace(/&lt;/g, "<").replace(/&gt;/g, ">").replace(/&quot;/g, '"').replace(/&amp;/g, "&");
const spans = (h, cls) => [...h.matchAll(new RegExp(`<span class="tok-${cls}">([\\s\\S]*?)</span>`, "g"))].map((m) => m[1]);

test("escapes HTML special characters", () => {
  const out = go("a < b && c > d");
  expect(out).toContain("&lt;");
  expect(out).toContain("&amp;&amp;");
  expect(out).toContain("&gt;");
  expect(out.replace(/<\/?span[^>]*>/g, "")).not.toMatch(/[<>]/);
});

test("comment markers inside strings stay strings", () => {
  const out = go('s := "// not a comment"');
  expect(spans(out, "str")).toEqual(["&quot;// not a comment&quot;"]);
  expect(spans(out, "com")).toEqual([]);
});

test("escaped quote does not end an interpreted string", () => {
  const out = go('s := "say \\"hi\\"" + x');
  expect(spans(out, "str").length).toBe(1);
});

test("raw string spanning lines is one token", () => {
  const out = go('q := `SELECT "id" // x\nFROM users`');
  expect(spans(out, "str")).toEqual(["`SELECT &quot;id&quot; // x\nFROM users`"]);
  expect(spans(out, "com")).toEqual([]);
});

test("rune literal containing a quote", () => {
  const out = go("r := '\"'");
  expect(spans(out, "str")).toEqual(["'&quot;'"]);
});

test("block comment is one token", () => {
  expect(spans(go("/* a\n b */ x"), "com")).toEqual(["/* a\n b */"]);
});

test("line comment ends at newline", () => {
  const out = go("x := 1 // one\ny := 2");
  expect(spans(out, "com")).toEqual(["// one"]);
  expect(spans(out, "num")).toEqual(["1", "2"]);
});

test("keywords, functions, types and builtins", () => {
  const out = go("func main() { var n int = len(xs); fmt.Println(n) }");
  expect(spans(out, "kw")).toEqual(["func", "var"]);
  expect(spans(out, "fn")).toEqual(["main", "Println"]);
  expect(spans(out, "type")).toEqual(["int"]);
  expect(spans(out, "builtin")).toEqual(["len"]);
});

test("numbers with underscores, hex, binary, floats", () => {
  const out = go("a := 1_000 + 0x1F + 0b1010 + 3.14e-2 + 2i");
  expect(spans(out, "num")).toEqual(["1_000", "0x1F", "0b1010", "3.14e-2", "2i"]);
});

test("identifiers containing digits are not numbers", () => {
  expect(spans(go("var x2 int8"), "num")).toEqual([]);
});

test("unterminated string does not hang or drop text", () => {
  const src = 's := "oops\nnext := 1';
  expect(strip(go(src))).toBe(src);
});

test("round-trips a realistic program", () => {
  const src = `package main

import (
	"fmt"
	"strings"
)

// User is a customer account.
type User struct {
	ID    int64  \`json:"id"\`
	Email string \`json:"email"\`
}

/* totals sums order amounts in cents. */
func totals(orders []int64) (sum int64) {
	for _, o := range orders {
		sum += o
	}
	return
}

func main() {
	u := User{ID: 1, Email: "a@b.co"}
	if len(u.Email) > 0 && u.ID != 0 {
		fmt.Println(strings.ToUpper(u.Email), totals([]int64{100, 250}), 'x', 0o755)
	}
	ch := make(chan<- int, 3)
	_ = ch
}
`;
  expect(strip(go(src))).toBe(src);
});
