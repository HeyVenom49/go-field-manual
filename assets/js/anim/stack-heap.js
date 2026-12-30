/* Topic 28: stack frames push/pop; a returned pointer forces a heap allocation; GC reclaims heap later. */
GuideAnim.register("stack-heap", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A goroutine stack with frames on the left and the heap on the right, showing which values escape");

  S.text(svg, 130, 22, "goroutine stack", "t-head");
  S.text(svg, 480, 22, "heap (managed by the GC)", "t-head");
  S.rect(svg, 30, 34, 200, 230, "box-soft");
  S.rect(svg, 300, 34, 360, 230, "box-soft");

  const frame = (y, title) => {
    const r = S.rect(svg, 40, y, 180, 60, "box");
    const t = S.text(svg, 130, y + 18, title, "t-small");
    const v = S.text(svg, 130, y + 40, "", "t-small");
    return { r, t, v };
  };
  const fMain = frame(196, "main()");
  const fCall = frame(126, "");
  const heapObj = S.rect(svg, 360, 120, 200, 56, "box-accent");
  const heapT = S.text(svg, 460, 140, "Order{ID: 2, Total: 2500}", "t-small");
  const heapT2 = S.text(svg, 460, 160, "", "t-small");
  const ptr = S.arrow(svg, 222, 226, 358, 150, "accent");
  const sp = S.text(svg, 30, 282, "", "t-small", "start");
  const note = S.text(svg, 300, 282, "", "t-accent", "start");
  const note2 = S.text(svg, 300, 304, "", "t-small", "start");

  const st = [
    { call: null, main: "", heap: false, n: ["each goroutine starts with a small stack", "a few KB, grown by copying when needed"] },
    { call: ["totalWithTax(o)", "o, tax: on the stack"], main: "", heap: false, n: ["a call pushes a frame with its locals", "nothing outlives the call: stack only"] },
    { call: null, main: "x := 1180", heap: false, n: ["return pops the frame: memory freed instantly", "no GC work at all"] },
    { call: ["newOrder(2, 2500)", "return &o"], main: "", heap: true, heapState: "escapes: moved to heap", n: ["&o is returned: o must outlive the frame", "compiler: \"moved to heap: o\""] },
    { call: null, main: "o *Order ───", heap: true, ptr: true, heapState: "reachable from main", n: ["the frame is gone, the pointer is still valid", "the GC keeps it while something references it"] },
    { call: null, main: "(o no longer used)", heap: true, garbage: true, heapState: "unreachable → reclaimed by GC", n: ["no references left: it's garbage", "freed by the next GC cycle (Topic 29)"] },
  ];
  const steps = [
    { caption: "Every goroutine has its own <b>stack</b>, starting at a few KB and growing as needed. Locals usually live here: allocation is just moving a pointer, and freeing is free." },
    { caption: "Calling <code>totalWithTax(o)</code> pushes a <b>frame</b> holding its parameters and locals. Values that never outlive the call stay on the stack." },
    { caption: "Returning pops the frame. Its memory is reused by the next call, and the garbage collector never has to look at it." },
    { caption: "<code>newOrder</code> returns <code>&amp;o</code>. A pointer to it will outlive the frame, so <b>escape analysis</b> at compile time places <code>o</code> on the <b>heap</b> instead. In Go this is always safe: a pointer can never point to memory that's been freed." },
    { caption: "After the call returns, <code>main</code> holds a pointer to the heap object. As long as something reachable points to it, it stays alive." },
    { caption: "When nothing references it anymore, the <b>garbage collector</b> reclaims it in a later cycle. Heap allocations cost allocation time plus GC work, which is why hot paths try to avoid unnecessary ones." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.show(fCall.r, !!s.call); S.show(fCall.t, !!s.call); S.show(fCall.v, !!s.call);
      if (s.call) { S.setText(fCall.t, s.call[0]); S.setText(fCall.v, s.call[1]); }
      S.setClass(fCall.r, s.heap ? "box-warn" : "box-accent");
      S.setText(fMain.v, s.main);
      S.show(heapObj, s.heap); S.show(heapT, s.heap); S.show(heapT2, s.heap);
      S.setText(heapT2, s.heapState || "");
      S.setClass(heapObj, s.garbage ? "box-red" : "box-accent");
      S.show(ptr, !!s.ptr);
      S.setText(sp, s.call ? "↑ stack grows with each call" : "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
