/* Topic 47: one request crossing gateway → orders → inventory with traceparent; spans nest on a timeline; the slow span is found. */
GuideAnim.register("trace-spans", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A distributed trace: a checkout request crosses three services carrying a traceparent header, and the spans form a waterfall that reveals the slow inventory query");

  const svc = [["gateway", 30], ["orders", 270], ["inventory", 510]].map(([name, x]) => {
    const r = S.rect(svg, x, 20, 140, 46, "box");
    S.text(svg, x + 70, 48, name, "t-head");
    return r;
  });
  const hop1 = S.arrow(svg, 172, 43, 268, 43, "accent");
  const hop2 = S.arrow(svg, 412, 43, 508, 43, "accent");
  const hdr = S.text(svg, 340, 86, "", "t-small");

  // timeline: x = 160 + ms * 0.22 (2000ms ≈ 440px)
  const X = (ms) => 160 + ms * 0.22;
  S.text(svg, 20, 112, "timeline", "t-small", "start");
  const rows = [
    { label: "gateway POST /checkout", s: 0, d: 1950, y: 124 },
    { label: "orders POST /orders", s: 10, d: 1940, y: 154 },
    { label: "orders db INSERT", s: 15, d: 30, y: 184 },
    { label: "inventory POST /reserve", s: 45, d: 1900, y: 214 },
  ].map((r) => ({
    ...r,
    bar: S.rect(svg, X(r.s), r.y, Math.max(6, r.d * 0.22), 22, "box-soft"),
    t: S.text(svg, 150, r.y + 15, r.label, "t-small", "end"),
    ms: S.text(svg, X(r.s) + Math.max(6, r.d * 0.22) + 6, r.y + 15, "", "t-small", "start"),
  }));
  const note = S.text(svg, 20, 272, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 294, "", "t-small", "start");

  const st = [
    { svc: 1, rows: 1, n: ["gateway starts a root span: new trace ID", "the span records start time, attributes, status"] },
    { svc: 2, hop1: true, rows: 2, h: "traceparent: 00-af1939dc…-<gateway span id>-01", n: ["outgoing call carries traceparent", "orders' span becomes a child: same trace ID, parent = gateway's span"] },
    { svc: 2, hop1: true, rows: 3, n: ["orders records a child span for its database insert", "spans can be in-process work, not only HTTP hops"] },
    { svc: 3, hop1: true, hop2: true, rows: 4, h: "traceparent: 00-af1939dc…-<orders span id>-01", n: ["inventory joins the same trace", "every service exports its spans to a collector"] },
    { svc: 3, rows: 4, slow: true, n: ["the waterfall shows where the 1.95 s went", "inventory spent 1.9 s itself: a missing index on the stock table"] },
  ];
  const steps = [
    { caption: "A checkout request reaches the <b>gateway</b>, which starts a <b>root span</b> with a new trace ID. A span is one timed operation with a name, attributes and a status." },
    { caption: "Calling <b>orders</b>, the gateway injects a W3C <code>traceparent</code> header: version, trace ID, its own span ID, flags. Orders' span becomes a <b>child</b> in the same trace." },
    { caption: "Inside orders, the database insert gets its own child span. Instrumented libraries (HTTP, SQL, gRPC clients) create these automatically with OpenTelemetry." },
    { caption: "Orders calls <b>inventory</b>, passing the header along. All spans, from all three processes, share one trace ID and are exported to a collector." },
    { caption: "The tracing UI rebuilds the <b>waterfall</b>. Metrics said \"p99 is 2 s\", but only the trace shows <em>where</em>: 1.9 s inside inventory. Its logs carry the same <code>trace_id</code>, so you jump straight to them." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      svc.forEach((r, k) => S.setClass(r, k < s.svc ? (s.slow && k === 2 ? "box-red" : "box-accent") : "box"));
      S.show(hop1, !!s.hop1); S.show(hop2, !!s.hop2);
      S.setText(hdr, s.h || "");
      rows.forEach((r, k) => {
        const on = k < s.rows;
        S.show(r.bar, on); S.show(r.t, on); S.show(r.ms, on);
        S.setClass(r.bar, s.slow && k === 3 ? "box-red" : "box-accent");
        S.setText(r.ms, on ? r.d + "ms" : "");
      });
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
