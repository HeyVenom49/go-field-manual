/* Topic 39: SIGTERM → readiness fails → stop accepting → drain in-flight → close DB → exit, within a deadline. */
GuideAnim.register("graceful-shutdown", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A load balancer, a Go server with in-flight requests and a database, going through the shutdown sequence after SIGTERM");

  const lb = S.rect(svg, 20, 70, 120, 120, "box");
  S.text(svg, 80, 92, "load balancer", "t-small");
  const lbT = S.text(svg, 80, 130, "", "t-small");
  const srv = S.rect(svg, 230, 50, 220, 170, "box");
  S.text(svg, 340, 72, "Go service", "t-head");
  const readyT = S.text(svg, 340, 94, "", "t-small");
  const reqs = [0, 1, 2].map((k) => {
    const r = S.rect(svg, 250, 108 + k * 34, 180, 26, "box-accent");
    const t = S.text(svg, 340, 121 + k * 34, ["GET /orders (in flight)", "POST /checkout (in flight)", "new request"][k], "t-small");
    return { r, t };
  });
  const db = S.rect(svg, 540, 90, 120, 80, "box");
  S.text(svg, 600, 125, "DB pool", "t-head");
  const dbT = S.text(svg, 600, 145, "", "t-small");
  const inA = S.arrow(svg, 142, 130, 228, 130, "accent");
  const inR = S.arrow(svg, 142, 130, 228, 130, "red");
  const dbA = S.arrow(svg, 452, 130, 538, 130, "");
  const sig = S.text(svg, 340, 246, "", "t-red");
  const note = S.text(svg, 20, 280, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 302, "", "t-small", "start");

  const st = [
    { sig: "", ready: "/readyz → 200", lb: "routing here", rq: [1, 1, 1], inOk: true, db: "open", n: ["normal operation: traffic flows, requests in flight", ""] },
    { sig: "SIGTERM (rollout / scale-down)", ready: "/readyz → 503", lb: "routing here", rq: [1, 1, 1], inOk: true, db: "open", n: ["1. on SIGTERM, fail readiness first", "signal.NotifyContext turns the signal into ctx.Done()"] },
    { sig: "", ready: "/readyz → 503", lb: "removed", rq: [1, 1, 0], inBad: true, db: "open", n: ["2. load balancer stops routing; srv.Shutdown(ctx)", "closes listeners: no new connections, idle ones closed"] },
    { sig: "", ready: "draining…", lb: "removed", rq: [0, 1, 0], db: "open", n: ["3. in-flight requests finish normally", "Shutdown waits for them, up to the context's deadline"] },
    { sig: "", ready: "drained", lb: "removed", rq: [0, 0, 0], db: "closing", n: ["4. then close resources in reverse order of creation", "DB pool, message consumers, flush logs and traces"] },
    { sig: "exit 0 (before the grace period ends)", ready: "stopped", lb: "removed", rq: [0, 0, 0], db: "closed", n: ["finish within terminationGracePeriodSeconds (default 30s)", "or the orchestrator sends SIGKILL and cuts everything off"] },
  ];
  const steps = [
    { caption: "Normal operation: the load balancer sends traffic, several requests are in flight, and handlers use the database pool." },
    { caption: "Kubernetes (or systemd, or Docker) sends <b>SIGTERM</b>. The service turns it into context cancellation with <code>signal.NotifyContext</code> and first makes <code>/readyz</code> fail so it gets taken out of rotation." },
    { caption: "<code>srv.Shutdown(ctx)</code> closes the listeners, so new connections are refused and idle keep-alive connections are closed, while active requests keep running." },
    { caption: "In-flight requests finish normally and clients get real responses, not connection resets. <code>Shutdown</code> returns once all handlers are done, or with an error when its context deadline passes." },
    { caption: "Only then close shared resources: the DB pool, queue consumers, telemetry exporters (flush them!). Closing the DB first would fail the requests still running." },
    { caption: "Exit before the orchestrator's grace period ends (30 seconds by default in Kubernetes). After that comes <b>SIGKILL</b>, which can't be caught, so make the shutdown timeout shorter than the grace period." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(sig, s.sig);
      S.setText(readyT, s.ready);
      S.setText(lbT, s.lb);
      S.setClass(lb, s.lb === "removed" ? "box-soft" : "box");
      S.show(inA, !!s.inOk); S.show(inR, !!s.inBad);
      reqs.forEach((r, k) => { S.show(r.r, !!s.rq[k]); S.show(r.t, !!s.rq[k]); });
      S.setClass(srv, i === 0 ? "box" : i === 5 ? "box-ok" : "box-warn");
      S.setText(dbT, s.db);
      S.setClass(db, s.db === "closed" ? "box-soft" : s.db === "closing" ? "box-warn" : "box");
      S.show(dbA, s.db === "open");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
