/* Topic 29: tri-color concurrent mark: white/grey/black over an object graph, write barrier, sweep. */
GuideAnim.register("gc-tricolor", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "An object graph being marked by the garbage collector in white, grey and black, with a write barrier and a sweep phase");

  const roots = S.rect(svg, 6, 120, 112, 60, "box-soft");
  S.text(svg, 62, 144, "roots", "t-small");
  S.text(svg, 62, 162, "stacks, globals", "t-small");
  // colour key: the diagram draws "black" (scanned) as the solid accent colour
  [["box", "white"], ["box-warn", "grey"], ["box-accent", "black"]].forEach(([c, label], k) => {
    S.rect(svg, 470 + k * 68, 4, 16, 14, c);
    S.text(svg, 490 + k * 68, 12, label, "t-small", "start");
  });

  const P = {
    A: [170, 60], B: [170, 190], C: [320, 40], D: [320, 140], E: [320, 230], F: [480, 90], G: [480, 210], X: [600, 150],
  };
  const edges = [["R", "A"], ["R", "B"], ["A", "C"], ["A", "D"], ["B", "E"], ["D", "F"], ["G", "X"]];
  const N = {};
  const center = (k) => (k === "R" ? [118, 150] : [P[k][0] + 30, P[k][1] + 20]);
  const E = {};
  edges.forEach(([a, b]) => {
    const [x1, y1] = center(a), [x2, y2] = center(b);
    E[a + b] = S.arrow(svg, a === "R" ? x1 : x1 + 30, y1, x2 - 32, y2, "");
  });
  // the edge added during marking (write barrier demo)
  const newEdge = S.arrow(svg, center("C")[0] + 30, center("C")[1], center("G")[0] - 32, center("G")[1] - 6, "accent");
  Object.entries(P).forEach(([k, [x, y]]) => {
    const r = S.rect(svg, x, y, 60, 40, "box");
    const t = S.text(svg, x + 30, y + 20, k, "t-small");
    N[k] = { r, t };
  });
  const legend = S.text(svg, 20, 280, "", "t-small", "start");
  const note = S.text(svg, 20, 300, "", "t-accent", "start");

  // colors per step: w = white (box), g = grey (box-warn), b = black (box-accent), f = freed (hidden)
  const st = [
    { c: { A: "w", B: "w", C: "w", D: "w", E: "w", F: "w", G: "w", X: "w" }, l: "white = not yet seen (candidate garbage)", n: "start of a cycle: everything is white" },
    { c: { A: "g", B: "g", C: "w", D: "w", E: "w", F: "w", G: "w", X: "w" }, l: "grey = reachable, children not scanned yet", n: "mark roots: objects they point to turn grey" },
    { c: { A: "b", B: "b", C: "g", D: "g", E: "g", F: "w", G: "w", X: "w" }, l: "black = reachable and fully scanned", n: "scan a grey object: children grey, object black" },
    { c: { A: "b", B: "b", C: "b", D: "b", E: "b", F: "g", G: "g", X: "w" }, edge: true, l: "your goroutines keep running while marking", n: "program stores C.ptr = G: the write barrier greys G" },
    { c: { A: "b", B: "b", C: "b", D: "b", E: "b", F: "b", G: "b", X: "g" }, edge: true, l: "invariant: a black object never points to a white one", n: "keep scanning until no grey objects remain" },
    { c: { A: "b", B: "b", C: "b", D: "b", E: "b", F: "b", G: "b", X: "b" }, edge: true, extra: true, l: "everything reachable is black", n: "mark done: whatever is still white is garbage" },
  ];
  const steps = [
    { caption: "Go's GC is a concurrent <b>mark and sweep</b> collector. At the start of a cycle, think of every heap object as <b>white</b>: not yet known to be in use." },
    { caption: "Marking starts from the <b>roots</b>: goroutine stacks, globals and registers. Objects they point to turn <b>grey</b>: known to be in use, but their own pointers aren't checked yet." },
    { caption: "Workers take grey objects, scan their pointers (greying white children), and turn them <b>black</b>. About 25% of CPU is reserved for this, and allocating goroutines may be asked to help (mark assist)." },
    { caption: "Your code keeps running during marking. When it writes a pointer, the <b>write barrier</b> shades the target grey, so the collector can't miss an object that was just linked from an already-scanned one." },
    { caption: "Marking continues until no grey objects remain. The rule that no black object may point to a white one guarantees every object still in use ends up black." },
    { caption: "Marking is finished: every reachable object is black, and anything still white is garbage. Here nothing is white, because the write barrier rescued G (and through it, X)." },
  ];
  // add a final sweep step showing white objects freed
  st.push({ c: { A: "b", B: "b", C: "b", D: "b", E: "f", F: "b", G: "b", X: "b" }, edge: true, sweep: true, l: "sweep: white objects' memory is reused for new allocations", n: "next cycle: B dropped its pointer to E, E stayed white and is freed" });
  steps.push({ caption: "In a later cycle where <code>B</code> no longer points to <code>E</code>, E is never reached, stays white and is <b>swept</b>: its memory is reused. Go's GC doesn't move objects, so pointers stay valid. Pauses are only the short stop-the-world phases at the start and end of marking." });

  const cls = { w: "box", g: "box-warn", b: "box-accent", f: "box-red" };
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      Object.entries(N).forEach(([k, o]) => {
        S.setClass(o.r, cls[s.c[k]]);
        S.setText(o.t, s.c[k] === "f" ? k + " freed" : k);
        S.fade(o.r, s.c[k] === "f"); S.fade(o.t, s.c[k] === "f");
      });
      S.show(newEdge, !!s.edge);
      S.show(E.BE, !s.sweep); // in the sweep step, B no longer points to E
      S.setText(legend, s.l); S.setText(note, s.n);
      S.setClass(note, s.sweep ? "t-red" : "t-accent");
    },
  };
});
