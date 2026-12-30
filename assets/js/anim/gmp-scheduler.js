/* Topic 30: G-M-P — local run queues, global queue, work stealing, syscall handoff, netpoller. */
GuideAnim.register("gmp-scheduler", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 330, "Two processors P0 and P1, each with an OS thread M and a local run queue of goroutines, plus a global run queue and the network poller");

  const global = S.rect(svg, 200, 12, 280, 40, "box-soft");
  const globalT = S.text(svg, 340, 32, "", "t-small");

  const mkP = (x, name) => {
    const m = S.rect(svg, x, 72, 190, 36, "box"); // spans P + its running slot
    const mT = S.text(svg, x + 95, 90, "", "t-small");
    const p = S.rect(svg, x, 118, 120, 40, "box-accent");
    S.text(svg, x + 60, 138, name, "t-head");
    const run = S.rect(svg, x + 130, 118, 60, 40, "box-ok");
    const runT = S.text(svg, x + 160, 138, "", "t-small");
    const q = [0, 1, 2, 3].map((k) => {
      const r = S.rect(svg, x + k * 48, 172, 42, 30, "box");
      const t = S.text(svg, x + k * 48 + 21, 187, "", "t-small");
      return { r, t };
    });
    const qL = S.text(svg, x, 216, "local run queue", "t-small", "start");
    return { m, mT, p, run, runT, q, qL };
  };
  const P0 = mkP(30, "P0");
  const P1 = mkP(370, "P1");
  const steal = S.arrow(svg, 222, 187, 366, 187, "accent");
  const stealT = S.text(svg, 294, 176, "steal half", "t-small");
  const sys = S.rect(svg, 30, 232, 190, 36, "box-warn");
  const sysT = S.text(svg, 125, 250, "", "t-small");
  const net = S.rect(svg, 370, 232, 190, 36, "box-soft");
  const netT = S.text(svg, 465, 250, "", "t-small");
  const note = S.text(svg, 20, 294, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 316, "", "t-small", "start");

  const st = [
    { g: "global run queue: (empty)", m0: "M0 (OS thread)", m1: "M1 (OS thread)", r0: "G1", r1: "G5", q0: ["G2", "G3", "G4", ""], q1: ["G6", "", "", ""], n: ["G = goroutine, M = OS thread, P = processor (GOMAXPROCS of them)", "an M must hold a P to run Go code; each P has its own run queue"] },
    { g: "global run queue: (empty)", m0: "M0", m1: "M1", r0: "G2", r1: "G6", q0: ["G3", "G4", "G7", ""], q1: ["", "", "", ""], new: true, n: ["go f() puts the new G on the current P's local queue", "every ~10ms a running G is preempted and requeued (fairness)"] },
    { g: "global run queue: (empty)", m0: "M0", m1: "M1", r0: "G2", r1: "G3", q0: ["G4", "", "", ""], q1: ["G7", "", "", ""], steal: true, n: ["P1 ran out of work: it steals half of P0's queue", "idle Ps also check the global queue and the netpoller"] },
    { g: "global run queue: (empty)", m0: "M0 blocked in syscall", m1: "M1", r0: "", r1: "G3", q0: ["G4", "", "", ""], q1: ["G7", "", "", ""], sys: "G2: file read (syscall)", m2: true, n: ["G2 makes a blocking syscall: M0 is stuck in the kernel", "the P is handed to another M (M2) so G4 keeps running"] },
    { g: "global run queue: G2", m0: "M2 (took over P0)", m1: "M1", r0: "G4", r1: "G3", q0: ["", "", "", ""], q1: ["G7", "", "", ""], sys: "M0: syscall done, no P", n: ["when the syscall returns, G2 needs a P again", "if none is free, G2 goes to the global queue and M0 sleeps"] },
    { g: "global run queue: (empty)", m0: "M2", m1: "M1", r0: "G4", r1: "G3", q0: ["G2", "", "", ""], q1: ["G7", "", "", ""], net: "G8, G9 waiting on sockets", n: ["network I/O doesn't block threads at all", "Gs park on the netpoller (epoll/kqueue); ready ones are requeued"] },
  ];
  const steps = [
    { caption: "The Go scheduler shares many <b>G</b>oroutines out across a few OS threads (<b>M</b>). A <b>P</b> (processor) is the right to run Go code. There are <code>GOMAXPROCS</code> Ps, and each has a local run queue of runnable Gs." },
    { caption: "<code>go f()</code> creates a G and puts it on the current P's local queue, a cheap operation with no global lock. Gs that run too long are interrupted (with a signal, since Go 1.14) so others get a turn." },
    { caption: "When a P's queue is empty, it <b>steals</b> half of another P's queue. It also checks the global run queue and the network poller. This keeps all cores busy without central coordination." },
    { caption: "If a G makes a <b>blocking system call</b> (like a file read), its M blocks in the kernel. The runtime detaches the P and hands it to another M, so the other goroutines on that P don't wait." },
    { caption: "When the syscall returns, the G needs a P to continue. If there isn't a free one, it goes to the <b>global run queue</b>, and the old thread is put aside to be reused." },
    { caption: "Network I/O is different: sockets are non-blocking, and goroutines waiting on them are parked in the <b>netpoller</b> (epoll, kqueue or IOCP) without holding any thread. That's how one Go server handles 100k connections with a handful of threads." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(globalT, s.g);
      S.setClass(global, s.g.endsWith("G2") ? "box-warn" : "box-soft");
      S.setText(P0.mT, s.m0); S.setText(P1.mT, s.m1);
      S.setClass(P0.m, s.sys && i === 3 ? "box-warn" : "box");
      S.setText(P0.runT, s.r0); S.setText(P1.runT, s.r1);
      S.setClass(P0.run, s.r0 ? "box-ok" : "box-soft");
      [[P0, s.q0], [P1, s.q1]].forEach(([P, q]) => P.q.forEach((c, k) => {
        S.setText(c.t, q[k]);
        S.setClass(c.r, q[k] ? (s.new && q[k] === "G7" ? "box-accent" : "box") : "box-soft");
      }));
      S.show(steal, !!s.steal); S.show(stealT, !!s.steal);
      S.show(sys, !!s.sys); S.show(sysT, !!s.sys); S.setText(sysT, s.sys || "");
      S.show(net, !!s.net); S.show(netT, !!s.net); S.setText(netT, s.net ? "netpoller: " + s.net : "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
