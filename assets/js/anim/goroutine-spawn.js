/* Topic 21 (key): main spawning goroutines on a timeline; concurrent progress; WaitGroup; main exit kills the rest. */
GuideAnim.register("goroutine-spawn", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Timeline lanes: main and three goroutines running concurrently, a WaitGroup counter, and main exiting");

  const lanes = ["main", "fetch users", "fetch orders", "fetch stock"];
  const Y = (k) => 50 + k * 50;
  lanes.forEach((l, k) => {
    S.text(svg, 20, Y(k) + 14, l, "t-small", "start");
    S.el("line", { x1: 120, y1: Y(k) + 14, x2: 640, y2: Y(k) + 14, class: "line dash" }, svg);
  });
  // spawn arrows are drawn first so the lane bars sit on top of them
  const spawn = [1, 2, 3].map((k) => S.arrow(svg, 0, Y(0) + 28, 0, Y(k) - 2, "accent"));
  const bar = (k) => S.rect(svg, 120, Y(k), 0, 28, k === 0 ? "box" : "box-accent");
  const bars = lanes.map((_, k) => bar(k));
  const wgBox = S.rect(svg, 470, 252, 170, 40, "box-soft");
  const wgT = S.text(svg, 555, 272, "", "t-head");
  const note = S.text(svg, 20, 272, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 294, "", "t-small", "start");
  const stack = S.text(svg, 20, 30, "", "t-small", "start");

  // bar extents per step: [x, w] for each lane (null = hidden)
  const st = [
    { b: [[120, 60], null, null, null], wg: "", n: ["main starts", "one goroutine: main"], spawn: 0 },
    { b: [[120, 100], [180, 30], [200, 20], null], wg: "wg = 2", n: ["go load(...)", "returns immediately; the new goroutine runs on its own"], spawn: 2 },
    { b: [[120, 120], [180, 120], [200, 100], [220, 60]], wg: "wg = 3", n: ["three goroutines running concurrently", "they interleave or run in parallel on several cores"], spawn: 3 },
    { b: [[120, 140], [180, 200], [200, 140], [220, 260]], wg: "wg = 3", wait: true, n: ["wg.Wait(): main blocks", "each Done() decrements the counter"], spawn: 3 },
    { b: [[120, 140], [180, 200], [200, 140], [220, 260]], wg: "wg = 0", done: true, n: ["counter hits 0: main resumes", "all results are ready"], spawn: 3 },
    { b: [[120, 400], [180, 200], [200, 140], [220, 260]], wg: "", n: ["main continues and returns", "program exits"], spawn: 3 },
    { b: [[120, 140], [180, 120], [200, 100], [220, 60]], wg: "", kill: true, n: ["without Wait: main returns early", "running goroutines are killed mid-work"], spawn: 3 },
  ];
  const steps = [
    { caption: "Every Go program starts with one goroutine running <code>main</code>." },
    { caption: "<code>go load(\"users\")</code> starts a new goroutine and returns <b>immediately</b>. <code>main</code> keeps going while the new goroutine runs. With a <code>WaitGroup</code>, each start bumps a counter." },
    { caption: "Three goroutines now run <b>concurrently</b> with main. The scheduler shares them out across OS threads, truly in parallel when several CPU cores are available (Topic 30)." },
    { caption: "<code>wg.Wait()</code> blocks main until the counter drops to zero. Each goroutine calls <code>Done()</code> (or uses <code>wg.Go</code>, which does it for you) when it finishes, in whatever order they finish." },
    { caption: "The last <code>Done()</code> brings the counter to 0 and main wakes up. Total time ≈ the <b>slowest</b> call, not the sum of all calls." },
    { caption: "main carries on and returns, ending the program. All goroutines had finished, so nothing is lost." },
    { caption: "<b>The classic bug:</b> without waiting, main returns while goroutines are still working. They don't get to finish, there's no error, and the work silently disappears. Each goroutine starts with a stack of just a few KB, so starting thousands is fine, but you must always know <b>how each one ends</b>." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      bars.forEach((b, k) => {
        const e = s.b[k];
        S.show(b, !!e);
        if (e) { b.setAttribute("x", e[0]); b.setAttribute("width", e[1]); }
        let cls = k === 0 ? "box" : "box-accent";
        if (k === 0 && s.wait) cls = "box-soft";
        if (k > 0 && (s.done || i === 5)) cls = "box-ok";
        if (k > 0 && s.kill) cls = "box-red";
        if (k === 0 && s.kill) cls = "box-warn";
        S.setClass(b, cls);
      });
      spawn.forEach((a, k) => {
        const x = [180, 200, 220][k];
        a.setAttribute("x1", x); a.setAttribute("x2", x);
        S.show(a, k < s.spawn);
      });
      S.show(wgBox, !!s.wg); S.setText(wgT, s.wg);
      S.setClass(wgBox, s.done ? "box-ok" : "box-soft");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
      S.setClass(note, s.kill ? "t-red" : "t-accent");
      S.setText(stack, i === 2 ? "each goroutine: own stack, starting at a few KB and growing as needed" : "");
    },
  };
});
