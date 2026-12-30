/* Topic 43: closed → failures accumulate → open (fail fast) → half-open probe → closed. */
GuideAnim.register("circuit-breaker", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A circuit breaker between a checkout service and a flaky recommendations service, moving between closed, open and half-open states");

  const caller = S.rect(svg, 20, 40, 130, 70, "box");
  S.text(svg, 85, 70, "checkout", "t-head");
  S.text(svg, 85, 92, "caller", "t-small");
  const brk = S.rect(svg, 250, 30, 180, 90, "box-ok");
  S.text(svg, 340, 56, "circuit breaker", "t-head");
  const stT = S.text(svg, 340, 82, "", "t-accent");
  const failT = S.text(svg, 340, 104, "", "t-small");
  const dep = S.rect(svg, 530, 40, 130, 70, "box");
  S.text(svg, 595, 70, "recommendations", "t-head");
  const depT = S.text(svg, 595, 92, "", "t-small");
  const in1 = S.arrow(svg, 152, 75, 248, 75, "accent");
  const pass = S.arrow(svg, 432, 75, 528, 75, "accent");
  const fast = S.arrow(svg, 248, 100, 152, 100, "red");
  const fastT = S.text(svg, 200, 128, "", "t-red");

  // state diagram
  const sc = S.rect(svg, 60, 170, 140, 50, "box");
  S.text(svg, 130, 200, "closed", "t-head");
  const so = S.rect(svg, 270, 170, 140, 50, "box");
  S.text(svg, 340, 200, "open", "t-head");
  const sh = S.rect(svg, 480, 170, 140, 50, "box");
  S.text(svg, 550, 200, "half-open", "t-head");
  S.arrow(svg, 202, 188, 268, 188, "");
  S.text(svg, 235, 180, "N fails", "t-small");
  S.arrow(svg, 412, 188, 478, 188, "");
  S.text(svg, 445, 180, "cooldown", "t-small");
  S.arrow(svg, 480, 212, 412, 212, "");
  S.text(svg, 445, 232, "probe fails", "t-small");
  S.arrow(svg, 550, 222, 550, 244, "");
  S.arrow(svg, 550, 244, 130, 244, "");
  S.arrow(svg, 130, 244, 130, 224, "");
  S.text(svg, 340, 258, "probe succeeds", "t-small");
  const note = S.text(svg, 20, 290, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 310, "", "t-small", "start");

  const st = [
    { s: "closed", f: "failures: 0 / 3", box: "box-ok", d: "healthy", pass: true, n: ["closed: every call goes through", "normal operation"] },
    { s: "closed", f: "failures: 2 / 3", box: "box-warn", d: "503s, slow", dBad: true, pass: true, n: ["failures accumulate", "each failing call costs the caller a timeout"] },
    { s: "OPEN", f: "failures: 3 / 3", box: "box-red", d: "503s, slow", dBad: true, fast: true, n: ["threshold reached → open: fail fast", "no calls reach the sick service; fallback instead"] },
    { s: "half-open", f: "cooldown over: one probe", box: "box-warn", d: "recovering?", pass: true, n: ["after the cooldown, one trial request is let through", "the rest keep failing fast until it answers"] },
    { s: "closed", f: "failures: 0 / 3", box: "box-ok", d: "healthy again", pass: true, n: ["the probe succeeded → closed again", "if it had failed: back to open for another cooldown"] },
  ];
  const cur = ["closed", "closed", "open", "half", "closed"];
  const steps = [
    { caption: "Checkout calls recommendations through a <b>circuit breaker</b>. While <b>closed</b>, calls pass straight through and the breaker just counts failures." },
    { caption: "Recommendations starts returning 503s and timing out. Each failure is counted, and each one costs checkout a whole timeout while the user waits." },
    { caption: "At the threshold the breaker <b>opens</b>: calls fail <em>immediately</em> without touching the network. Checkout renders without recommendations, and the struggling service gets breathing room instead of a retry storm." },
    { caption: "After a cooldown the breaker goes <b>half-open</b> and lets one probe request through to test whether the dependency has recovered." },
    { caption: "The probe succeeds, so the breaker <b>closes</b> and traffic flows again. Had it failed, the breaker would reopen for another cooldown." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(stT, s.s); S.setText(failT, s.f);
      S.setClass(brk, s.box);
      S.setText(depT, s.d); S.setClass(dep, s.dBad ? "box-red" : "box");
      S.show(in1, true); S.show(pass, !!s.pass); S.show(fast, !!s.fast);
      S.setText(fastT, s.fast ? "ErrOpen in 0ms" : "");
      S.setClass(sc, cur[i] === "closed" ? "box-ok" : "box");
      S.setClass(so, cur[i] === "open" ? "box-red" : "box");
      S.setClass(sh, cur[i] === "half" ? "box-warn" : "box");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
