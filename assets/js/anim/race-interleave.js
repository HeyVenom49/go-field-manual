/* Topic 27: instruction interleaving of s.active++ in two goroutines; what -race sees; leak picture. */
GuideAnim.register("race-interleave", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Two goroutines' instructions interleaved over time on a shared variable, then a leaked goroutine blocked forever");

  const labA = S.text(svg, 60, 41, "goroutine A", "t-small");
  const labB = S.text(svg, 60, 121, "goroutine B", "t-small");
  const mem = S.rect(svg, 560, 60, 100, 50, "box");
  const memL = S.text(svg, 610, 52, "s.active", "t-small");
  const memT = S.text(svg, 610, 86, "", "t-head");

  const slot = (lane, col, label) => {
    const x = 120 + col * 104, y = lane === 0 ? 24 : 104;
    const r = S.rect(svg, x, y, 96, 34, "box-soft");
    const t = S.text(svg, x + 48, y + 17, label, "t-small");
    return { r, t };
  };
  // the interleaving: A load, B load, A store, B store
  const ops = [slot(0, 0, "LOAD  → 0"), slot(1, 1, "LOAD  → 0"), slot(0, 2, "STORE ← 1"), slot(1, 3, "STORE ← 1")];
  const timeA = S.arrow(svg, 120, 160, 530, 160, "");
  const timeL = S.text(svg, 120, 178, "time →", "t-small", "start");
  const raceBox = S.rect(svg, 130, 196, 400, 34, "box-red");
  const raceT = S.text(svg, 330, 213, "WARNING: DATA RACE  (write by B, previous write by A)", "t-small");

  const leakG = S.rect(svg, 130, 196, 180, 50, "box-warn");
  const leakT = S.text(svg, 220, 214, "worker goroutine", "t-small");
  const leakT2 = S.text(svg, 220, 232, "ch <- result  (blocked)", "t-small");
  const leakCaller = S.rect(svg, 400, 196, 180, 50, "box-soft");
  const leakC = S.text(svg, 490, 214, "caller", "t-small");
  const leakC2 = S.text(svg, 490, 232, "returned early", "t-small");
  const leakA = S.arrow(svg, 312, 221, 398, 221, "red");

  const note = S.text(svg, 20, 282, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 304, "", "t-small", "start");

  const st = [
    { upto: 0, mem: "0", n: ["s.active++ compiles to LOAD, ADD, STORE", "A loads 0"] },
    { upto: 1, mem: "0", n: ["the scheduler or another core runs B", "B also loads 0: it can't see A's pending update"] },
    { upto: 2, mem: "1", n: ["A stores 1", ""] },
    { upto: 3, mem: "1", bad: true, n: ["B stores 1: A's increment is lost", "two increments, final value 1"] },
    { upto: 3, mem: "1", bad: true, race: true, n: ["go run -race / go test -race", "detects unsynchronized accesses at runtime, with both stacks"] },
    { leak: true, n: ["a different bug: a goroutine leak", "nothing will ever receive, so the worker waits forever"] },
  ];
  const steps = [
    { caption: "<code>s.active++</code> is three machine steps: <b>load</b> the value, add one, <b>store</b> it. Goroutine A loads 0." },
    { caption: "Before A stores, goroutine B (on another core, or after a context switch) also loads <b>0</b>." },
    { caption: "A stores 1." },
    { caption: "B stores 1 too. Two increments ran, but the value went up by one. Whether this happens depends on timing, so tests pass 99 times and production fails on the 100th." },
    { caption: "The <b>race detector</b> watches every memory access. It reports two accesses from different goroutines, at least one of them a write, with nothing (like a lock or a channel) forcing one to happen before the other. It only finds races on code paths that actually execute, so run your tests with <code>-race</code> in CI." },
    { caption: "A <b>leak</b> is a different bug: a goroutine blocked forever, on a send nobody receives, a receive nobody sends, or a lock never released. It holds its stack and everything it references. The race detector won't catch this; goroutine counts and <code>pprof</code> goroutine dumps do." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      ops.forEach((o, k) => {
        const on = !s.leak && k <= s.upto;
        S.show(o.r, !s.leak); S.show(o.t, !s.leak);
        S.setClass(o.r, on ? (s.bad && k === 3 ? "box-red" : "box-accent") : "box-soft");
        S.fade(o.t, !on);
      });
      [mem, memT, memL, timeA, timeL, labA, labB].forEach((e) => S.show(e, !s.leak));
      S.setText(memT, s.mem || "");
      S.setClass(mem, s.bad ? "box-red" : "box");
      S.show(raceBox, !!s.race); S.show(raceT, !!s.race);
      [leakG, leakT, leakT2, leakCaller, leakC, leakC2, leakA].forEach((e) => S.show(e, !!s.leak));
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
      S.setClass(note, s.bad || s.leak ? "t-red" : "t-accent");
    },
  };
});
