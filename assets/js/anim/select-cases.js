/* Topic 23: select blocks on several cases; picks a ready one (random among several); default; timeout. */
GuideAnim.register("select-cases", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 310, "A select statement with three channel cases and a timeout case, highlighting which one runs");

  const sel = S.rect(svg, 250, 110, 180, 70, "box");
  S.text(svg, 340, 138, "select {", "t-head");
  const selT = S.text(svg, 340, 160, "", "t-small");
  const cases = [
    { y: 30, label: "case r := <-paymentResp" },
    { y: 96, label: "case <-ctx.Done()" },
    { y: 162, label: "case <-time.After(2s)" },
    { y: 228, label: "default:" },
  ].map((c) => {
    const r = S.rect(svg, 20, c.y, 200, 40, "box-soft");
    const t = S.text(svg, 120, c.y + 20, c.label, "t-small");
    const a = S.arrow(svg, 222, c.y + 20, 248, 145, "accent");
    return { r, t, a, y: c.y };
  });
  const out = S.rect(svg, 470, 110, 190, 70, "box-soft");
  const outT = S.text(svg, 565, 136, "", "t-small");
  const outT2 = S.text(svg, 565, 158, "", "t-small");
  const outA = S.arrow(svg, 432, 145, 466, 145, "accent");
  const note = S.text(svg, 250, 222, "", "t-accent", "start");
  const note2 = S.text(svg, 250, 244, "", "t-small", "start");
  const note3 = S.text(svg, 250, 264, "", "t-small", "start");

  // per step: which cases exist (show), which are ready, which is chosen
  const st = [
    { show: [1, 1, 1, 0], ready: [], chosen: -1, sel: "blocked: nothing ready", out: ["", ""], n: ["select with no ready case blocks", "the goroutine parks; no CPU used", ""] },
    { show: [1, 1, 1, 0], ready: [0], chosen: 0, sel: "1 case ready", out: ["charge ok", "handle the response"], n: ["the payment API answered first", "only that case's body runs", "the other cases are abandoned"] },
    { show: [1, 1, 1, 0], ready: [0, 1], chosen: 1, sel: "2 cases ready", random: true, out: ["ctx canceled", "stop work, return ctx.Err()"], n: ["two cases ready at once", "select picks one uniformly at random", "no case order or priority"] },
    { show: [1, 1, 1, 0], ready: [2], chosen: 2, sel: "timer fired", out: ["timed out after 2s", "return ErrTimeout"], timeout: true, n: ["time.After(d) is a channel", "that delivers once after d", "since Go 1.23 unstopped timers are GC-able"] },
    { show: [1, 1, 1, 1], ready: [], chosen: 3, sel: "nothing ready", out: ["default runs at once", "never blocks"], n: ["with default, select never blocks", "try-send / try-receive", "careful: in a loop it busy-spins"] },
    { show: [1, 0, 1, 0], ready: [], chosen: -1, sel: "ctx case disabled", nil: true, out: ["", ""], n: ["a nil channel is never ready", "set a channel var to nil to switch", "off its case (e.g. after it closes)"] },
  ];
  const steps = [
    { caption: "<code>select</code> waits on several channel operations at once. If none is ready (and there's no <code>default</code>), the goroutine <b>blocks</b> until one becomes ready." },
    { caption: "The first case to become ready <b>wins</b>: its body runs, and the other operations are simply not performed." },
    { caption: "If <b>several</b> cases are ready at the same time, Go picks one <b>at random</b>, not top to bottom. Never rely on case order for priority." },
    { caption: "A timeout is just another case: <code>time.After(2*time.Second)</code> returns a channel that receives once when the time is up. In real services, prefer <code>ctx.Done()</code> with a context deadline (Topic 25)." },
    { caption: "Adding <code>default</code> makes <code>select</code> non-blocking: if nothing is ready right now, <code>default</code> runs immediately. Good for \"try\" operations, bad inside a tight loop (100% CPU)." },
    { caption: "Receiving from a <b>nil</b> channel blocks forever, so a case on a nil channel is never chosen. Setting a channel variable to nil is the idiomatic way to disable a case, for example after that channel closes." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      cases.forEach((c, k) => {
        const shown = !!s.show[k] || (s.nil && k === 1);
        S.show(c.r, shown); S.show(c.t, shown);
        let cls = "box-soft";
        if (s.ready.includes(k)) cls = "box-accent";
        if (s.chosen === k) cls = s.timeout ? "box-warn" : "box-ok";
        if (s.nil && k === 1) cls = "box-red";
        S.setClass(c.r, cls);
        S.setText(c.t, s.nil && k === 1 ? "case <-nilCh  (never)" : ["case r := <-paymentResp", "case <-ctx.Done()", "case <-time.After(2s)", "default:"][k]);
        S.show(c.a, shown && (s.ready.includes(k) || s.chosen === k));
      });
      S.setText(selT, s.sel);
      S.setClass(sel, s.chosen >= 0 ? "box-accent" : "box");
      S.show(out, !!s.out[0]); S.show(outA, !!s.out[0]);
      S.setText(outT, s.out[0]); S.setText(outT2, s.out[1]);
      S.setClass(out, s.timeout ? "box-warn" : "box-ok");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]); S.setText(note3, s.n[2]);
    },
  };
});
