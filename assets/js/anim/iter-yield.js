/* Topic 18: range-over-func — the iterator calls yield; the loop body runs inside yield; break makes yield return false. */
GuideAnim.register("iter-yield", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "An iterator function calling yield for each order while the loop body runs and finally breaks");

  S.text(svg, 30, 30, "iterator: AllOrders", "t-head", "start");
  const itBox = S.rect(svg, 30, 42, 230, 170, "box");
  const itLines = [
    "for page := 1; ; page++ {",
    "  batch := fetchPage(page)",
    "  for _, o := range batch {",
    "    if !yield(o) {",
    "      return   // stop",
    "    }",
    "  }",
    "}",
  ].map((l, k) => S.text(svg, 44, 62 + k * 19, l, "t-small", "start"));

  S.text(svg, 370, 30, "caller: for o := range AllOrders()", "t-head", "start");
  const bodyBox = S.rect(svg, 370, 42, 280, 110, "box");
  const bodyLines = [
    "{",
    "  if o.Total > 4000 {",
    "    break",
    "  }",
    "}",
  ].map((l, k) => S.text(svg, 384, 64 + k * 19, l, "t-small", "start"));

  const call = S.path(svg, "M262 119 C310 110 330 80 366 70", "accent", true);
  const ret = S.path(svg, "M366 140 C330 152 300 140 264 128", "accent", true);
  const callLab = S.text(svg, 312, 82, "", "t-small");
  const retLab = S.text(svg, 312, 166, "", "t-small");

  const pagesLab = S.text(svg, 30, 240, "pages fetched:", "t-small", "start");
  const pageBoxes = [1, 2, 3].map((p) => {
    const r = S.rect(svg, 130 + (p - 1) * 70, 226, 60, 28, "box-soft");
    const t = S.text(svg, 160 + (p - 1) * 70, 240, "page " + p, "t-small");
    return { r, t };
  });
  const cur = S.text(svg, 370, 190, "", "t-accent", "start");
  const cur2 = S.text(svg, 370, 212, "", "t-small", "start");
  const foot = S.text(svg, 30, 290, "", "t-small", "start");

  const st = [
    { it: [0], body: [], pages: 0, cur: "", cur2: "", foot: "An iter.Seq[V] is just func(yield func(V) bool)." },
    { it: [1], body: [], pages: 1, cur: "fetch page 1", cur2: "lazy: nothing is fetched until the loop starts", foot: "" },
    { it: [3], body: [0, 1, 4], pages: 1, call: "o = #1", ret: "true", cur: "yield(#1) runs the loop body", cur2: "Total 1000: no break, so yield returns true", foot: "The loop body is compiled into the yield function." },
    { it: [3], body: [0, 1, 4], pages: 1, call: "o = #2, #3", ret: "true", cur: "#2 and #3: no break", cur2: "batch exhausted, back to the outer loop", foot: "" },
    { it: [1, 3], body: [0, 1, 4], pages: 2, call: "o = #4", ret: "true", cur: "fetch page 2, yield(#4)", cur2: "Total 4000: still no break", foot: "" },
    { it: [3], body: [1, 2], pages: 2, call: "o = #5", ret: "false", bad: true, cur: "yield(#5): body hits break", cur2: "so yield returns false", foot: "" },
    { it: [3, 4], body: [], pages: 2, cur: "iterator returns: page 3 never fetched", cur2: "only 2 of the pages were loaded", foot: "Keep calling yield after false → runtime panic" },
  ];
  const steps = [
    { caption: "A range-over-func iterator (Go 1.23+) is a function that takes a <code>yield</code> callback. <code>for o := range AllOrders()</code> passes the loop body in as <code>yield</code>." },
    { caption: "Nothing happens until the loop starts. Then the iterator fetches page 1. That's <b>lazy</b> streaming: work happens only when the loop asks for the next value, and no big slice is built first." },
    { caption: "The iterator calls <code>yield(o)</code>. The <b>loop body runs inside that call</b>, and when it finishes normally, <code>yield</code> returns <code>true</code>: \"give me more\"." },
    { caption: "Orders 2 and 3 flow the same way. When the batch runs out, the iterator goes back to its outer loop." },
    { caption: "It fetches page 2 only now, because the caller still wants values." },
    { caption: "Order 5's total is over 4000, so the body executes <code>break</code>. Go makes <code>yield</code> return <b><code>false</code></b>. Likewise for <code>return</code>, <code>goto</code> or a panic leaving the loop." },
    { caption: "A correct iterator checks <code>if !yield(o) { return }</code> and stops, so page 3 is never requested and its <code>defer</code>s run. Ignoring the false is a bug the runtime catches with a panic." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      itLines.forEach((t, k) => S.setClass(t, s.it.includes(k) ? (s.bad && k === 3 ? "t-red" : "t-accent") : "t-small"));
      bodyLines.forEach((t, k) => S.setClass(t, s.body.includes(k) ? (s.bad && k === 2 ? "t-red" : "t-accent") : "t-small"));
      S.setClass(bodyBox, s.body.length ? (s.bad ? "box-warn" : "box-accent") : "box");
      S.setClass(itBox, i === 6 ? "box-ok" : "box");
      S.show(call, !!s.call); S.show(ret, !!s.ret);
      S.setText(callLab, s.call || ""); S.setText(retLab, s.ret ? "returns " + s.ret : "");
      S.setClass(retLab, s.ret === "false" ? "t-small t-red" : "t-small");
      pageBoxes.forEach((p, k) => {
        S.setClass(p.r, k < s.pages ? "box-accent" : i === 6 && k === 2 ? "box-red" : "box-soft");
        S.setText(p.t, i === 6 && k === 2 ? "skipped" : "page " + (k + 1));
      });
      S.setText(cur, s.cur); S.setText(cur2, s.cur2); S.setText(foot, s.foot);
      S.setClass(cur, s.bad ? "t-red" : "t-accent");
      S.show(pagesLab, true);
    },
  };
});
