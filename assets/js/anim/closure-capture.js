/* Topic 7: a closure keeps its captured variable alive on the heap after the outer function returns. */
GuideAnim.register("closure-capture", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "A closure capturing a counter variable that moves to the heap");

  S.text(svg, 120, 18, "stack", "t-head");
  S.text(svg, 470, 18, "heap", "t-head");
  S.rect(svg, 10, 28, 230, 262, "box-soft");
  S.rect(svg, 290, 28, 380, 262, "box-soft");

  const mainF = S.g(svg);
  S.rect(mainF, 20, 220, 210, 60, "box");
  S.text(mainF, 125, 236, "main()", "t-head");
  const mainVars = S.text(mainF, 125, 260, "orderID = ?", "t-small");

  const frame = S.g(svg);
  S.rect(frame, 20, 140, 210, 70, "box-warn");
  S.text(frame, 125, 156, "newIDGenerator(\"ORD\")", "t-small");
  S.text(frame, 125, 180, "n := 0", null);
  S.text(frame, 125, 198, "return func(){ n++ }", "t-small");

  const heapN = S.g(svg);
  const nBox = S.rect(heapN, 320, 60, 140, 50, "box-accent");
  const nT = S.text(heapN, 390, 85, "n = 0");
  S.text(heapN, 390, 124, "escaped to heap", "t-small t-accent");

  const fn = S.g(svg);
  S.rect(fn, 500, 60, 150, 50, "box");
  S.text(fn, 575, 78, "closure", "t-head");
  S.text(fn, 575, 96, "code + ref to n", "t-small");
  S.arrow(fn, 500, 85, 464, 85, "accent");

  const ptr = S.path(svg, "M230 232 C270 140 480 145 572 114", "", true);

  const heapN2 = S.g(svg);
  const n2T = S.text(heapN2, 390, 195, "n = 0");
  S.rect(heapN2, 320, 170, 140, 50, "box-accent");
  heapN2.append(n2T);
  S.text(heapN2, 390, 234, "invoiceID's own n", "t-small t-accent");
  const fn2 = S.g(svg);
  S.rect(fn2, 500, 170, 150, 50, "box");
  S.text(fn2, 575, 195, "closure #2", "t-head");
  S.arrow(fn2, 500, 195, 464, 195, "accent");

  const out = S.text(svg, 20, 120, "", "t-accent", "start");

  const steps = [
    { caption: "<code>main()</code> calls <code>newIDGenerator(\"ORD\")</code>. A normal call gets a <b>stack frame</b> holding its local variables, here <code>n := 0</code>." },
    { caption: "The function returns an inner function that uses <code>n</code>. The compiler sees that <code>n</code> must live on after the call ends (escape analysis, Topic 28), so it puts <code>n</code> on the <b>heap</b>, not on the stack." },
    { caption: "The returned <b>closure</b> is code plus a reference to <code>n</code>. <code>newIDGenerator</code>'s frame is gone, but <code>n</code> lives on." },
    { caption: "<code>orderID()</code> runs <code>n++</code> on the captured variable: n = 1, returns <code>ORD-001</code>." },
    { caption: "Call it again: n = 2, <code>ORD-002</code>. The state persists between calls, like a private field." },
    { caption: "Calling <code>newIDGenerator(\"INV\")</code> creates a <b>separate</b> <code>n</code> with its own closure. The two counters never interfere." },
    { caption: "A closure keeps a <b>link to the variable</b>, not a copy: if code changes <code>n</code> after the closure is made, the closure sees the change. That's why goroutines sharing variables need care (Topic 27)." },
  ];
  return {
    svg,
    steps,
    render(i) {
      S.show(frame, i <= 1);
      S.fade(frame, i === 1);
      S.show(heapN, i >= 1);
      S.show(fn, i >= 2);
      S.show(ptr, i >= 2);
      const n = i >= 4 ? 2 : i === 3 ? 1 : 0;
      S.setText(nT, "n = " + n);
      S.setClass(nBox, i === 3 || i === 4 ? "box-ok" : "box-accent");
      S.setText(mainVars, i >= 5 ? "orderID, invoiceID" : i >= 2 ? "orderID = closure" : "orderID = ?");
      S.show(heapN2, i >= 5);
      S.show(fn2, i >= 5);
      S.setText(n2T, "n = 0");
      S.setText(out, i === 3 ? "orderID() → \"ORD-001\"" : i === 4 ? "orderID() → \"ORD-002\"" : "");
    },
  };
});
