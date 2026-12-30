/* Topic 36: a request travels in through nested middleware layers to the handler and the response travels back out. */
GuideAnim.register("middleware-onion", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 330, "Nested middleware layers drawn as concentric boxes, with a request moving inward to the handler and back out");

  const layers = [
    ["requestID", 20, 30, 640, 240],
    ["accessLog", 60, 56, 560, 188],
    ["recover", 100, 82, 480, 136],
    ["auth", 140, 108, 400, 84],
  ].map(([name, x, y, w, h]) => ({
    r: S.rect(svg, x, y, w, h, "box-soft"),
    t: S.text(svg, x + 8, y + 16, name, "t-small", "start"),
  }));
  const handler = S.rect(svg, 270, 132, 140, 36, "box");
  S.text(svg, 340, 150, "handler", "t-head");
  const dot = S.rect(svg, -6, 144, 12, 12, "box-accent");
  const dotT = S.text(svg, 0, 186, "", "t-small");
  const note = S.text(svg, 20, 296, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 318, "", "t-small", "start");

  const st = [
    { x: 40, act: 0, lbl: "request", n: ["requestID: reuse X-Request-ID or create one, put it in the context", "outermost, so every later layer (and the logs) can use it"] },
    { x: 80, act: 1, lbl: "", n: ["accessLog: note the start time, wrap the ResponseWriter", "to capture the status code and bytes on the way out"] },
    { x: 120, act: 2, lbl: "", n: ["recover: defer a recover() around everything inside", "a panic becomes a logged 500, not a dropped connection"] },
    { x: 160, act: 3, lbl: "", n: ["auth: no valid token? write 401 and return", "the request never reaches the handler"] },
    { x: 254, act: 4, lbl: "200 OK", n: ["the handler only does business logic", "cross-cutting concerns live in middleware"] },
    { x: 640, act: -1, out: true, lbl: "", n: ["on the way out each layer runs its 'after' code, in reverse", "accessLog now logs status=200 bytes=13 with the request id"] },
  ];
  const steps = [
    { caption: "Middleware is a function <code>func(http.Handler) http.Handler</code>. Wrapping handlers inside each other builds an onion. The <b>outermost</b> layer runs first. Here, request ID is outermost so everything else can log it." },
    { caption: "The access logger records the start time and wraps the <code>ResponseWriter</code> in a recorder, because the plain interface has no way to read back the status code." },
    { caption: "Recovery defers a <code>recover()</code>. Placed <em>inside</em> the logger, a panic still produces a logged 500 line with the request ID." },
    { caption: "Auth can <b>short-circuit</b>: it writes 401 and returns without calling <code>next</code>. Order matters, because auth must run before anything expensive." },
    { caption: "The handler sees an authenticated request with an ID in its context, and contains only business logic." },
    { caption: "Each layer's code <em>after</em> <code>next.ServeHTTP</code> runs as the stack unwinds, in reverse order: the logger now knows the status, size and duration." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      layers.forEach((l, k) => S.setClass(l.r, k === s.act ? "box-accent" : k < s.act || s.out ? "box-ok" : "box-soft"));
      S.setClass(handler, s.act === 4 ? "box-ok" : "box");
      S.move(dot, s.x, 0); S.move(dotT, s.x, 0);
      S.setText(dotT, s.lbl);
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
