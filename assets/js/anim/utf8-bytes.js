/* Topic 11: a string's characters vs its UTF-8 bytes; len, indexing, range and unsafe slicing. */
GuideAnim.register("utf8-bytes", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "The string héllo 世 shown as characters and as UTF-8 bytes");
  const chars = [
    { c: "h", bytes: ["68"] }, { c: "é", bytes: ["c3", "a9"] }, { c: "l", bytes: ["6c"] },
    { c: "l", bytes: ["6c"] }, { c: "o", bytes: ["6f"] }, { c: "␠", bytes: ["20"] },
    { c: "世", bytes: ["e4", "b8", "96"] },
  ];
  const BW = 56, X0 = 60;
  S.text(svg, 20, 52, "runes", "t-small", "start");
  S.text(svg, 20, 140, "bytes", "t-small", "start");
  const byteCells = [];
  const charEls = [];
  let bi = 0;
  chars.forEach((ch, ci) => {
    const x = X0 + bi * BW;
    const w = ch.bytes.length * BW - 6;
    const box = S.rect(svg, x, 30, w, 44, "box");
    const t = S.text(svg, x + w / 2, 52, ch.c, "t-head");
    charEls.push({ box, t, start: bi, ci });
    ch.bytes.forEach((b) => {
      const bx = X0 + bi * BW;
      const bbox = S.rect(svg, bx, 118, BW - 6, 44, "box-soft");
      const bt = S.text(svg, bx + (BW - 6) / 2, 140, b);
      S.text(svg, bx + (BW - 6) / 2, 176, String(bi), "t-small");
      byteCells.push({ box: bbox, t: bt, ci });
      bi++;
    });
  });
  const links = charEls.map((c) => {
    const n = chars[c.ci].bytes.length;
    const x = X0 + c.start * BW + (n * BW - 6) / 2;
    return S.el("line", { x1: x, y1: 76, x2: x, y2: 114, class: "line dash" }, svg);
  });
  const info = S.text(svg, 20, 214, "", "t-accent", "start");
  const info2 = S.text(svg, 20, 238, "", null, "start");
  const info3 = S.text(svg, 20, 262, "", "t-small", "start");

  const steps = [
    { caption: "The string <code>\"héllo 世\"</code> as you read it: 7 characters. In Go, a character (a Unicode code point) is a <b>rune</b>." },
    { caption: "In memory a string is <b>bytes</b>, encoded as UTF-8. ASCII letters take 1 byte, <code>é</code> takes 2, and <code>世</code> takes 3. Total: 10 bytes." },
    { caption: "<code>len(s)</code> counts <b>bytes</b>, not characters: 10. Use <code>utf8.RuneCountInString(s)</code> for 7." },
    { caption: "Indexing gives a <b>byte</b>: <code>s[1]</code> is <code>0xc3</code> (195), the first half of <code>é</code>, not the character." },
    { caption: "<code>for i, r := range s</code> decodes UTF-8 for you: each round gives the <b>byte position</b> <code>i</code> (0, 1, 3, 4, 5, 6, 7) and the whole rune <code>r</code>." },
    { caption: "Danger: <code>s[:2]</code> cuts by bytes and splits <code>é</code> in half. The broken UTF-8 shows as <code>�</code> in a browser, or causes a database error. Cut between runes instead." },
    { caption: "<code>[]rune(s)</code> turns it into one int32 per character (7 × 4 bytes), so indexing by character works, but it costs a memory allocation. Strings can't be changed: <code>s[0] = 'H'</code> won't compile, and <code>[]byte(s)</code> makes a copy you can change." },
  ];
  return {
    svg,
    steps,
    render(i) {
      charEls.forEach((c, k) => {
        let cls = "box";
        if (i === 4) cls = "box-accent";
        if (i === 5 && k === 1) cls = "box-red";
        if (i === 3 && k === 1) cls = "box-warn";
        if (i === 6) cls = "box-ok";
        S.setClass(c.box, cls);
      });
      byteCells.forEach((b, k) => {
        S.show(b.box, i >= 1); S.show(b.t, i >= 1);
        let cls = "box-soft";
        if (i >= 1) cls = "box";
        if (i === 2) cls = "box-accent";
        if (i === 3 && k === 1) cls = "box-red";
        if (i === 4 && charEls.some((c) => c.start === k)) cls = "box-accent";
        if (i === 5 && k < 2) cls = k === 1 ? "box-red" : "box-accent";
        S.setClass(b.box, cls);
      });
      links.forEach((l) => S.show(l, i >= 1));
      const texts = [
        ["7 runes", "", ""],
        ["10 bytes", "é = c3 a9 (2 bytes)   世 = e4 b8 96 (3 bytes)", ""],
        ["len(s) == 10", "utf8.RuneCountInString(s) == 7", ""],
        ["s[1] == 0xc3  (byte 195)", "a byte, not 'é'", ""],
        ["for i, r := range s", "0:h 1:é 3:l 4:l 5:o 6:␠ 7:世", "offsets jump where characters are wider"],
        ["s[:2] == \"h\\xc3\"  → shows as \"h�\"", "invalid UTF-8", "truncate by runes: for i := range s { … s[:i] }"],
        ["[]rune(s) → 7 × int32", "s[0] = 'H'  // compile error: strings are immutable", "b := []byte(s) gives a mutable copy"],
      ][i];
      S.setText(info, texts[0]); S.setText(info2, texts[1]); S.setText(info3, texts[2]);
      S.setClass(info, i === 5 ? "t-red" : "t-accent");
    },
  };
});
