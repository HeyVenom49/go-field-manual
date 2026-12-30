/* Topic 49: stack vs heap. Values that stay in a function live on its stack frame (free); values that escape go to the heap, and the GC must find and free them. */
GuideAnim.register("escape-alloc", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Escape analysis: a value returned by value stays on the stack and is freed for free when the function returns; a value whose pointer escapes moves to the heap, where the garbage collector must later find and free it");

  S.text(svg, 150, 28, "goroutine stack", "t-head");
  S.text(svg, 500, 28, "heap (managed by the GC)", "t-head");
  S.rect(svg, 30, 40, 240, 200, "box-soft");
  S.rect(svg, 360, 40, 290, 200, "box-soft");

  const frameMain = S.rect(svg, 45, 190, 210, 40, "box");
  S.text(svg, 150, 215, "main()", "t-small");
  const frameF = S.rect(svg, 45, 140, 210, 40, "box");
  const fT = S.text(svg, 212, 165, "", "t-small");

  const valS = S.rect(svg, 60, 146, 110, 28, "box-accent");
  const valST = S.text(svg, 115, 165, "Point{1,2}", "t-small");
  const valH = S.rect(svg, 400, 70, 110, 28, "box-warn");
  const valHT = S.text(svg, 455, 89, "Point{1,2}", "t-small");
  const ptr = S.arrow(svg, 200, 210, 398, 86, "accent");
  const ptrT = S.text(svg, 250, 118, "", "t-small");

  const garbage = [0, 1, 2, 3, 4].map((k) => S.rect(svg, 380 + (k % 3) * 85, 120 + Math.floor(k / 3) * 46, 70, 30, "box-red"));
  const gc = S.text(svg, 505, 228, "", "t-red");

  const note = S.text(svg, 20, 272, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 294, "", "t-small", "start");

  const st = [
    { f: "MakePoint()", stack: true, n: ["return Point{x, y}: the value is copied to the caller", "it lives in MakePoint's stack frame: no allocation at all"] },
    { f: "", stack: false, n: ["MakePoint returns: its frame is simply popped", "stack memory is freed instantly, no GC involved (0 allocs/op)"] },
    { f: "NewPoint()", heap: true, ptr: true, n: ["return &Point{x, y}: the pointer outlives the function", "the compiler sees it escape → allocates it on the heap (1 alloc/op)"] },
    { f: "", heap: true, ptr: true, garbage: 5, n: ["a hot loop doing this leaves heap objects behind", "each allocation costs time now, and GC work later"] },
    { f: "", heap: true, garbage: 5, gc: true, n: ["the GC traces live objects and frees the rest", "GC CPU and pauses grow with the allocation rate"] },
    { f: "MakePoint()", stack: true, heap: false, calm: true, n: ["fix: return values, preallocate, reuse buffers (sync.Pool)", "go build -gcflags=-m shows what escapes; benchmarks prove the win"] },
  ];
  const steps = [
    { caption: "<code>MakePoint</code> returns a <b>value</b>. The compiler's escape analysis checks that nothing outlives the call, so the Point lives on the goroutine's <b>stack</b>." },
    { caption: "When the function returns, its stack frame is popped. Freeing stack memory costs nothing, and the garbage collector never sees it." },
    { caption: "<code>NewPoint</code> returns <code>&amp;Point{…}</code>. The pointer <b>escapes</b> the function, so the compiler must allocate the Point on the <b>heap</b>." },
    { caption: "In a hot path (per request, per item) these allocations pile up. Allocating is cheap but not free, and every object becomes future GC work." },
    { caption: "The <b>garbage collector</b> runs concurrently, marks what is still reachable and sweeps the rest. More allocation means more GC cycles, more CPU, and more latency." },
    { caption: "Performance work in Go is mostly <b>allocation work</b>: measure with <code>-benchmem</code> and pprof, check <code>-gcflags=-m</code>, then cut allocations where profiles say it matters." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(fT, s.f);
      S.show(frameF, !!s.f); S.show(fT, !!s.f);
      S.show(valS, !!s.stack); S.show(valST, !!s.stack);
      S.show(valH, !!s.heap); S.show(valHT, !!s.heap);
      S.show(ptr, !!s.ptr);
      S.setText(ptrT, s.ptr ? "pointer escapes" : "");
      garbage.forEach((g, k) => { S.show(g, k < (s.garbage || 0)); S.setClass(g, s.gc ? "box-soft" : "box-red"); });
      S.setText(gc, s.gc ? "GC: mark live, sweep the rest" : s.calm ? "less garbage → fewer GC cycles" : "");
      S.setClass(gc, s.calm ? "t-accent" : "t-red");
      S.setClass(frameMain, "box");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
