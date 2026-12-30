/* Topic 32: stack samples become a flame graph; width = time; find the widest frame, fix, re-measure. */
GuideAnim.register("pprof-flame", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Stack samples collected by the profiler being merged into a flame graph, with the widest frame highlighted as the hot spot");

  // left: sampled stacks (bottom = caller)
  const sampT = S.text(svg, 110, 20, "samples (every 10ms)", "t-small");
  const samples = [
    ["main", "handle", "Naive", "compile"],
    ["main", "handle", "Naive", "Split"],
    ["main", "handle", "Naive", "Split"],
    ["main", "handle", "encode", ""],
  ].map((stack, k) => {
    const x = 20 + k * 50;
    return stack.map((fn, d) => {
      if (!fn) return null;
      const r = S.rect(svg, x, 196 - d * 34, 44, 28, "box-soft");
      const t = S.text(svg, x + 22, 210 - d * 34, fn, "t-small");
      return { r, t, hot: d >= 2 && fn !== "encode" };
    }).filter(Boolean);
  });

  // right: flame graph (width ∝ samples)
  const X0 = 260, W = 400;
  const bar = (x, w, depth, label) => {
    const r = S.rect(svg, X0 + x * W, 196 - depth * 34, w * W - 2, 28, "box");
    const t = S.text(svg, X0 + (x + w / 2) * W, 210 - depth * 34, label, "t-small");
    return { r, t };
  };
  const F = {
    main: bar(0, 1, 0, "main (100%)"),
    handler: bar(0, 1, 1, "handler (100%)"),
    naive: bar(0, 0.75, 2, "slug.Naive (75%)"),
    json: bar(0.75, 0.25, 2, "encodeJSON"),
    split: bar(0.25, 0.5, 3, "regexp.Split (50%)"),
    compile: bar(0, 0.25, 3, "MustCompile"),
  };
  const fixed = bar(0, 0.12, 2, "Fast");
  const fixedJson = bar(0.12, 0.25, 2, "encodeJSON");
  const flameT = S.text(svg, 460, 20, "flame graph", "t-small");
  const note = S.text(svg, 20, 270, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 292, "", "t-small", "start");

  const st = [
    { samp: 1, flame: [], n: ["the profiler interrupts the program ~100 times/second", "and records the current call stack"] },
    { samp: 4, flame: [], n: ["after many samples, some stacks repeat a lot", "those are where the time goes"] },
    { samp: 4, flame: ["main", "handler", "naive", "json", "split", "compile"], n: ["merge identical stack prefixes: a flame graph", "width = share of samples; x order is alphabetical, not time"] },
    { samp: 4, flame: ["main", "handler", "naive", "json", "split", "compile"], hot: true, n: ["look for wide frames high up the stack", "Naive spends its time in regexp work it repeats every call"] },
    { samp: 0, flame: ["main", "handler"], fixed: true, n: ["fix: compile once / avoid regexp, pre-size the builder", "re-profile and re-benchmark: the frame shrank"] },
  ];
  const steps = [
    { caption: "A CPU profiler <b>samples</b>: about 100 times per second it interrupts the program and records the call stack of what's running (callers at the bottom)." },
    { caption: "Over a few seconds you get thousands of samples. Functions that appear in many of them are where the CPU time is spent." },
    { caption: "A <b>flame graph</b> merges the samples: each box is a function, its <b>width</b> is the share of samples it appears in, and boxes stack on their callers. <code>go tool pprof -http=:8080 cpu.out</code> draws this for you." },
    { caption: "Read it by looking for <b>wide boxes near the top</b>: that's where time is spent. Here <code>Naive</code> takes 75%, mostly in regexp work it redoes on every call." },
    { caption: "After the fix (no per-call regexp, a pre-sized <code>strings.Builder</code>), the profile and the benchmark both confirm it. Profile, fix the biggest thing, measure again, and repeat." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      samples.forEach((stack, k) => stack.forEach((b) => {
        S.show(b.r, k < s.samp); S.show(b.t, k < s.samp);
        S.setClass(b.r, s.hot && b.hot ? "box-warn" : "box-soft");
      }));
      Object.entries(F).forEach(([k, b]) => {
        const on = s.flame.includes(k);
        S.show(b.r, on); S.show(b.t, on);
        const hot = s.hot && (k === "naive" || k === "split" || k === "compile");
        S.setClass(b.r, hot ? (k === "split" ? "box-red" : "box-warn") : "box-accent");
      });
      [fixed, fixedJson].forEach((b) => { S.show(b.r, !!s.fixed); S.show(b.t, !!s.fixed); });
      S.setClass(fixed.r, "box-ok"); S.setClass(fixedJson.r, "box-accent");
      S.show(flameT, s.flame.length > 0);
      S.show(sampT, s.samp > 0);
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
