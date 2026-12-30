/* Topic 19 (key): %w wrapping builds a chain; errors.Is / errors.As walk it; errors.Join branches it. */
GuideAnim.register("error-wrap-chain", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 330, "An error chain built by wrapping, searched by errors.Is and errors.As, and a joined error tree");

  const layerT = ["repository", "service", "handler"];
  const lay = layerT.map((t, k) => S.text(svg, 30, 64 + k * 70, t, "t-small", "start"));
  const box = (y, w) => {
    const r = S.rect(svg, 130, y, w, 44, "box");
    const t = S.text(svg, 146, y + 22, "", "t-small", "start");
    return { r, t };
  };
  const b0 = box(42, 330); // ErrNotFound
  const b1 = box(112, 400); // service wrap
  const b2 = box(182, 500); // handler wrap
  const u1 = S.arrow(svg, 200, 110, 200, 90, "accent");
  const u2 = S.arrow(svg, 200, 180, 200, 160, "accent");
  const uLab1 = S.text(svg, 210, 100, "Unwrap()", "t-small", "start");
  const uLab2 = S.text(svg, 210, 170, "Unwrap()", "t-small", "start");
  const probe = S.text(svg, 30, 260, "", "t-head", "start");
  const probe2 = S.text(svg, 30, 284, "", "t-small", "start");
  const probe3 = S.text(svg, 30, 306, "", "t-small", "start");

  // join tree
  const jt = S.g(svg);
  const jr = S.rect(jt, 215, 40, 250, 40, "box-accent");
  S.text(jt, 340, 60, "errors.Join(e1, e2, e3)", "t-small");
  const jk = ["email: required", "password: too short", "age: under 13"].map((t, k) => {
    const x = 30 + k * 215;
    const r = S.rect(jt, x, 140, 190, 40, "box");
    S.text(jt, x + 95, 160, t, "t-small");
    S.arrow(jt, 340, 82, x + 95, 136, "accent");
    return r;
  });
  S.text(jt, 340, 210, "Unwrap() []error → [e1, e2, e3]", "t-small");

  const st = [
    { b: 1, t0: "ErrNotFound  = errors.New(\"not found\")", p: ["return ErrNotFound", "a sentinel: a package-level error value", ""] },
    { b: 2, t1: "\"rename user 7: \" + %w → ErrNotFound", p: ["fmt.Errorf(\"rename user %d: %w\", id, err)", "%w wraps: the new error remembers the old one", "err.Error() = \"rename user 7: not found\""] },
    { b: 3, t2: "\"PUT /users/7: \" + %w → rename user…", p: ["each layer adds context, keeps the cause", "the chain: handler → service → ErrNotFound", ""] },
    { b: 3, walk: [2, 1, 0], hit: 0, p: ["errors.Is(err, ErrNotFound)  → true", "walks Unwrap() down the chain comparing with ==", "(or calling an Is method if the error defines one)"] },
    { b: 3, walk: [2, 1, 0], miss: true, p: ["errors.As(err, &verr)  → false", "looks for a value of type *ValidationError", "none in this chain, so verr stays nil"] },
    { b: 3, pct: true, p: ["fmt.Errorf(\"…: %v\", err)  ← %v, not %w", "same message, but the chain is cut", "errors.Is(err, ErrNotFound) → false: deliberately hidden"] },
    { b: 0, join: true, p: ["errors.Join → a tree, Unwrap() []error", "errors.Is / As search every branch", "Error() prints one line per error"] },
  ];
  const steps = [
    { caption: "The repository returns a <b>sentinel</b> error: a fixed, named error value like <code>ErrNotFound</code> that callers can compare against." },
    { caption: "The service <b>wraps</b> it with <code>fmt.Errorf(\"…: %w\", err)</code>. The new error adds context to the message <em>and</em> keeps a link to the original through <code>Unwrap()</code>." },
    { caption: "The handler wraps again. The message reads like a stack of context (<code>PUT /users/7: rename user 7: not found</code>) and the chain still ends at <code>ErrNotFound</code>." },
    { caption: "<code>errors.Is(err, ErrNotFound)</code> follows <code>Unwrap()</code> link by link until it finds a match, so wrapping never breaks the check. Comparing with <code>==</code> directly would fail." },
    { caption: "<code>errors.As(err, &amp;target)</code> walks the same chain looking for an error of the target's <b>type</b>, and assigns it so you can read its fields. Since Go 1.26, <code>errors.AsType[*T](err)</code> does the same without a target variable." },
    { caption: "Wrapping with <code>%v</code> instead of <code>%w</code> keeps the text but cuts the chain. Use it on purpose when you don't want callers to depend on an internal error (for example a database driver's error)." },
    { caption: "<code>errors.Join</code> (Go 1.20+) combines several errors into a tree, which is ideal for reporting every invalid field at once. <code>Is</code> and <code>As</code> search all branches." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      const showChain = !s.join;
      [b0, b1, b2].forEach((b, k) => { S.show(b.r, showChain && s.b > k); S.show(b.t, showChain && s.b > k); });
      lay.forEach((l, k) => S.show(l, showChain && s.b > k));
      S.setText(b0.t, "ErrNotFound = errors.New(\"not found\")");
      S.setText(b1.t, "\"rename user 7: \" + %w → ErrNotFound");
      S.setText(b2.t, s.pct ? "\"PUT /users/7: rename user 7: not found\"  (%v)" : "\"PUT /users/7: \" + %w → rename user…");
      S.show(u1, showChain && s.b > 1); S.show(uLab1, showChain && s.b > 1);
      S.show(u2, showChain && s.b > 2 && !s.pct); S.show(uLab2, showChain && s.b > 2 && !s.pct);
      [b0, b1, b2].forEach((b, k) => {
        let cls = "box";
        if (s.b - 1 === k && i <= 2) cls = "box-accent";
        if (s.walk) cls = s.hit === k ? "box-ok" : s.miss ? "box-warn" : "box-accent";
        if (s.pct) cls = k === 2 ? "box-red" : "box-soft";
        S.setClass(b.r, cls);
      });
      S.show(jt, !!s.join);
      S.setText(probe, s.p[0]); S.setText(probe2, s.p[1]); S.setText(probe3, s.p[2]);
      S.setClass(probe, s.miss || s.pct ? "t-head t-red" : "t-head t-accent");
      jk.forEach((r) => S.setClass(r, i === 6 ? "box" : "box"));
      S.setClass(jr, "box-accent");
    },
  };
});
