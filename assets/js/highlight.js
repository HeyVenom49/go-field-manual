/* A small Go syntax highlighter: one left-to-right scan, so tokens never nest.
   GuideHighlight.go(source) -> HTML-escaped source with <span class="tok-*"> tokens. */
(function (root) {
  const KEYWORDS = new Set(("break case chan const continue default defer else fallthrough for func go goto if " +
    "import interface map package range return select struct switch type var").split(" "));
  const TYPES = new Set(("bool byte complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune " +
    "string uint uint8 uint16 uint32 uint64 uintptr any comparable").split(" "));
  const BUILTINS = new Set(("append cap clear close complex copy delete imag len make max min new panic print " +
    "println real recover true false nil iota").split(" "));

  const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
  const span = (cls, s) => `<span class="tok-${cls}">${esc(s)}</span>`;
  const isIdStart = (c) => /[A-Za-z_\u00C0-\uFFFF]/.test(c);
  const isId = (c) => /[A-Za-z0-9_\u00C0-\uFFFF]/.test(c);
  const NUM = /^(?:0[xX][0-9a-fA-F_]+(?:\.[0-9a-fA-F_]*)?(?:[pP][+-]?\d+)?|0[bB][01_]+|0[oO][0-7_]+|(?:\d[\d_]*(?:\.[\d_]*)?|\.\d[\d_]*)(?:[eE][+-]?\d+)?)i?/;

  // quoted returns the index just past a string/rune starting at i with quote q.
  function quoted(src, i, q) {
    let j = i + 1;
    while (j < src.length) {
      const c = src[j];
      if (c === "\\" && q !== "`") { j += 2; continue; }
      if (c === q) return j + 1;
      if (c === "\n" && q !== "`") return j; // unterminated: stop at end of line
      j++;
    }
    return src.length;
  }

  function go(src) {
    let out = "";
    let i = 0;
    while (i < src.length) {
      const c = src[i];
      const next = src[i + 1];
      if (c === "/" && next === "/") {
        let j = src.indexOf("\n", i);
        if (j < 0) j = src.length;
        out += span("com", src.slice(i, j)); i = j;
      } else if (c === "/" && next === "*") {
        let j = src.indexOf("*/", i + 2);
        j = j < 0 ? src.length : j + 2;
        out += span("com", src.slice(i, j)); i = j;
      } else if (c === '"' || c === "'" || c === "`") {
        const j = quoted(src, i, c);
        out += span("str", src.slice(i, j)); i = j;
      } else if (/\d/.test(c) || (c === "." && /\d/.test(next || ""))) {
        const m = NUM.exec(src.slice(i));
        const len = m ? m[0].length : 1;
        out += span("num", src.slice(i, i + len)); i += len;
      } else if (isIdStart(c)) {
        let j = i + 1;
        while (j < src.length && isId(src[j])) j++;
        const word = src.slice(i, j);
        if (KEYWORDS.has(word)) out += span("kw", word);
        else if (TYPES.has(word)) out += span("type", word);
        else if (BUILTINS.has(word)) out += span("builtin", word);
        else if (src[j] === "(") out += span("fn", word);
        else out += esc(word);
        i = j;
      } else {
        out += esc(c); i++;
      }
    }
    return out;
  }

  const api = { go };
  root.GuideHighlight = api;
  if (typeof module !== "undefined") module.exports = api;
})(typeof window !== "undefined" ? window : globalThis);
