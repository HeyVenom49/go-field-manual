/* Topic 20: panic unwinds frames running defers LIFO; recover in a deferred func stops it; other goroutines can't recover it. */
GuideAnim.register("panic-unwind", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 330, "A call stack unwinding during a panic, running deferred calls until recover stops it");

  S.text(svg, 30, 28, "goroutine 1: call stack", "t-head", "start");
  const frame = (y, name, defers) => {
    const g = S.g(svg);
    const r = S.rect(g, 30, y, 330, 64, "box");
    S.text(g, 46, y + 20, name, null, "start");
    const ds = defers.map((d, k) => S.text(g, 60, y + 40 + k * 16, "defer " + d, "t-small", "start"));
    return { g, r, ds };
  };
  // drawn top = innermost
  const fHandler = frame(40, "handler()  ← discounts[\"X\"] = 10", ["unlock()"]);
  const fServe = frame(116, "recoverer middleware", ["func(){ recover() … }"]);
  const fMain = frame(192, "server loop", []);
  const boom = S.text(svg, 372, 62, "", "t-head t-red", "start");
  const msg = S.text(svg, 390, 140, "", "t-accent", "start");
  const msg2 = S.text(svg, 390, 162, "", "t-small", "start");
  const msg3 = S.text(svg, 390, 182, "", "t-small", "start");
  const down = S.arrow(svg, 372, 80, 372, 140, "red");

  const g2 = S.g(svg);
  S.rect(g2, 30, 272, 330, 44, "box-soft");
  const g2t = S.text(g2, 46, 294, "goroutine 7: background job (no recover)", "t-small", "start");
  const fatal = S.text(svg, 390, 294, "", "t-head t-red", "start");

  const steps = [
    { caption: "A request arrives. The server loop calls the recovery middleware, which calls the handler. Each frame may have registered <code>defer</code>s." },
    { caption: "The handler writes to a nil map, so the runtime <b>panics</b>. Normal execution stops right there." },
    { caption: "The panic <b>unwinds</b> the stack, leaving one function at a time. The handler's defers run first (LIFO), so <code>unlock()</code> still executes: deferred cleanup survives panics." },
    { caption: "The panic reaches the middleware frame, whose deferred function calls <code>recover()</code>. It returns the panic value, and the panic <b>stops</b>." },
    { caption: "The middleware logs the value and stack, writes a 500, and returns normally. The server loop never notices, and other requests are unaffected." },
    { caption: "<code>recover</code> only works <b>in a deferred call in the panicking goroutine</b>. A panic in a background goroutine with no recover of its own isn't caught by anyone: it crashes the whole process, every request included." },
  ];
  return {
    svg,
    steps,
    render(i) {
      S.setClass(fHandler.r, i === 1 ? "box-red" : i === 2 ? "box-warn" : i >= 3 ? "box-soft" : "box");
      S.fade(fHandler.g, i >= 3 && i <= 4);
      fHandler.ds.forEach((d) => S.setClass(d, i === 2 ? "t-accent" : "t-small"));
      S.setClass(fServe.r, i === 3 ? "box-accent" : i === 4 ? "box-ok" : "box");
      fServe.ds.forEach((d) => S.setClass(d, i === 3 ? "t-accent" : "t-small"));
      S.fade(fServe.g, i === 5); S.fade(fMain.g, i === 5);
      S.setClass(fMain.r, i === 4 ? "box-ok" : "box");
      S.fade(fHandler.g, i === 5 || (i >= 3 && i <= 4));
      S.setText(boom, i === 1 ? "panic!" : i === 2 ? "unwinding ↓" : "");
      S.show(down, i === 2);
      const m = [
        ["", "", ""],
        ["panic: assignment to entry in nil map", "a runtime.Error", ""],
        ["defers run in LIFO order", "as each frame unwinds", ""],
        ["recover() → the panic value", "only non-nil while panicking", "called directly in a deferred func"],
        ["500 sent, error logged", "process healthy", ""],
        ["", "", ""],
      ][i];
      S.setText(msg, m[0]); S.setText(msg2, m[1]); S.setText(msg3, m[2]);
      S.setClass(msg, i === 1 ? "t-red" : "t-accent");
      S.show(g2, i === 5);
      S.setClass(g2.firstChild, i === 5 ? "box-red" : "box-soft");
      S.setText(fatal, i === 5 ? "panic → exit status 2" : "");
      S.setText(g2t, "goroutine 7: background job (no recover)");
    },
  };
});
