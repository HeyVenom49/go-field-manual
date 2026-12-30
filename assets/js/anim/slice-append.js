/* Topic 9 (key): slice headers, shared backing arrays, append within capacity, and reallocation. */
GuideAnim.register("slice-append", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 350, "Slice headers pointing into backing arrays as append fills capacity and reallocates");
  const CW = 46;

  // --- arrays ---
  const makeArray = (y, n, label, x0) => {
    const g = S.g(svg);
    S.text(g, x0 - 10, y + 20, label, "t-small", "end");
    const cells = Array.from({ length: n }, (_, k) => {
      const box = S.rect(g, x0 + k * CW, y, CW - 4, 40, "box");
      const t = S.text(g, x0 + k * CW + (CW - 4) / 2, y + 20, "");
      S.text(g, x0 + k * CW + (CW - 4) / 2, y + 52, String(k), "t-small");
      return { box, t };
    });
    return { g, cells };
  };
  const oldArr = makeArray(30, 5, "array #1", 200);
  const newArr = makeArray(250, 10, "array #2", 200);

  // --- headers ---
  const header = (y, name) => {
    const g = S.g(svg);
    S.text(g, 22, y + 17, name, "t-head", "start");
    const box = S.rect(g, 44, y, 156, 34, "box");
    const lab = S.text(g, 122, y + 17, "", "t-small");
    return { g, box, lab };
  };
  const hs = header(120, "s");
  const ht = header(180, "t");
  const sOld = S.path(svg, "M200 137 C 215 120 215 95 222 74", "accent", true);
  const sNew = S.path(svg, "M200 137 C 230 170 215 230 222 248", "accent", true);
  const tOld = S.path(svg, "M200 197 C 260 190 250 110 230 74", "", true);

  const codeT = S.text(svg, 470, 140, "", "t-accent", "start");
  const noteT = S.text(svg, 470, 166, "", "t-small", "start");
  const noteT2 = S.text(svg, 470, 184, "", "t-small", "start");

  // state per step: old array values, len/cap of s and t, which array s uses
  const N = null;
  const st = [
    { code: "s := make([]int, 3, 5)", old: [0, 0, 0, N, N], s: [3, 5, "old"], t: N, hot: [0, 1, 2] },
    { code: "s = append(s, 7)", old: [0, 0, 0, 7, N], s: [4, 5, "old"], t: N, hot: [3], n1: "fits in cap: same array" },
    { code: "t := s[0:2]", old: [0, 0, 0, 7, N], s: [4, 5, "old"], t: [2, 5], hot: [0, 1], n1: "t shares array #1", n2: "len 2, but cap 5" },
    { code: "t[0] = 99", old: [99, 0, 0, 7, N], s: [4, 5, "old"], t: [2, 5], hot: [0], n1: "s[0] is now 99 too" },
    { code: "t = append(t, 42)", old: [99, 0, 42, 7, N], s: [4, 5, "old"], t: [3, 5], hot: [2], red: [2], n1: "t had room, so it wrote", n2: "over s[2]! (aliasing bug)" },
    { code: "s = append(s, 1)", old: [99, 0, 42, 7, 1], s: [5, 5, "old"], t: [3, 5], hot: [4], n1: "s is now full: len = cap" },
    { code: "s = append(s, 2)", old: [99, 0, 42, 7, 1], s: [5, 5, "old"], t: [3, 5], copy: true, n1: "no room: allocate a bigger", n2: "array and copy elements" },
    { code: "s = append(s, 2)", old: [99, 0, 42, 7, 1], s: [6, 10, "new"], t: [3, 5], copy: true, newHot: [5], n1: "s now points at array #2", n2: "len 6, cap 10" },
    { code: "t[1] = 5", old: [99, 5, 42, 7, 1], s: [6, 10, "new"], t: [3, 5], copy: true, hot: [1], n1: "s and t no longer share.", n2: "array #1 stays alive for t" },
  ];
  const steps = [
    { caption: "<code>make([]int, 3, 5)</code> allocates a <b>backing array</b> of 5 ints and returns a slice <b>header</b>: a pointer to element 0, <b>len</b> 3 (usable now) and <b>cap</b> 5 (room in the array)." },
    { caption: "<code>append</code> has spare capacity, so it writes element 3 into the <em>same</em> array and returns a header with len 4. Always assign the result: <code>s = append(s, …)</code>." },
    { caption: "Slicing doesn't copy. <code>t := s[0:2]</code> is a new header pointing at the same array, with len 2 and cap 5 (counted from its start to the array's end)." },
    { caption: "Writing through <code>t</code> changes the shared array, so <code>s</code> sees it too." },
    { caption: "Danger: <code>t</code> has capacity, so <code>append(t, 42)</code> writes into index 2, overwriting <code>s[2]</code> without any error. Prevent it with <code>s[0:2:2]</code> (cap 2) or <code>slices.Clone</code>." },
    { caption: "Another append fills the last slot. Now <code>len(s) == cap(s)</code>." },
    { caption: "The next append doesn't fit. Go allocates a <b>new, larger array</b> and copies the existing elements across. Growth doubles small slices, then slows to about 1.25× for large ones, rounded up to memory size classes." },
    { caption: "The new element is written into array #2 and <code>s</code>'s header now points there: len 6, cap 10. This copy is why pre-allocating with <code>make([]T, 0, n)</code> matters in hot paths." },
    { caption: "<code>t</code> still points at the old array, so the two slices are independent now. Array #1 can't be garbage collected while <code>t</code> references it." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      oldArr.cells.forEach((c, k) => {
        const v = s.old[k];
        S.setText(c.t, v === N ? "" : String(v));
        const inLen = (s.s[2] === "old" && k < s.s[0]) || (s.t && k < s.t[0]);
        let cls = v === N ? "box-soft" : inLen ? "box" : "box-soft";
        if (s.hot && s.hot.includes(k) && !(s.s[2] === "new" && k >= 5)) cls = "box-accent";
        if (s.red && s.red.includes(k)) cls = "box-red";
        S.setClass(c.box, cls);
      });
      S.show(newArr.g, !!s.copy);
      const copiedVals = [99, 0, 42, 7, 1]; // array #2 got these values when it was created
      newArr.cells.forEach((c, k) => {
        const val = k < 5 ? copiedVals[k] : k === 5 && s.s[2] === "new" ? 2 : N;
        S.setText(c.t, val === N ? "" : String(val));
        let cls = k < 5 ? "box" : k === 5 && s.s[2] === "new" ? "box" : "box-soft";
        if (i === 6 && k < 5) cls = "box-ok";
        if (s.newHot && s.newHot.includes(k)) cls = "box-accent";
        S.setClass(c.box, cls);
      });

      S.setText(hs.lab, `ptr · len ${s.s[0]} · cap ${s.s[1]}`);
      S.show(sOld, s.s[2] === "old");
      S.show(sNew, s.s[2] === "new");
      S.show(ht.g, !!s.t);
      S.show(tOld, !!s.t);
      if (s.t) S.setText(ht.lab, `ptr · len ${s.t[0]} · cap ${s.t[1]}`);
      S.setText(codeT, s.code);
      S.setText(noteT, s.n1 || "");
      S.setText(noteT2, s.n2 || "");
    },
  };
});
