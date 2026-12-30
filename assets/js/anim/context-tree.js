/* Topic 25: a context tree for one HTTP request; cancellation flows down, never up. */
GuideAnim.register("context-tree", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A tree of contexts for one HTTP request: background, request, and child contexts for a database query, a cache lookup and a payment call");

  const nodes = {
    bg: { x: 260, y: 16, w: 160, label: "Background()" },
    req: { x: 260, y: 86, w: 160, label: "r.Context()" },
    db: { x: 30, y: 176, w: 180, label: "WithTimeout(2s)" },
    cache: { x: 250, y: 176, w: 180, label: "WithCancel" },
    pay: { x: 470, y: 176, w: 180, label: "WithTimeout(5s)" },
  };
  const sub = { db: "db query", cache: "cache lookup", pay: "payment API" };
  const N = {};
  Object.entries(nodes).forEach(([k, n]) => {
    const r = S.rect(svg, n.x, n.y, n.w, 46, "box");
    const t = S.text(svg, n.x + n.w / 2, n.y + 18, n.label, "t-small");
    const t2 = S.text(svg, n.x + n.w / 2, n.y + 36, sub[k] || "", "t-small");
    N[k] = { r, t, t2, n };
  });
  const edge = (a, b, v) => S.arrow(svg, nodes[a].x + nodes[a].w / 2, nodes[a].y + 46, nodes[b].x + nodes[b].w / 2, nodes[b].y - 2, v);
  const pairs = { req: ["bg", "req"], db: ["req", "db"], cache: ["req", "cache"], pay: ["req", "pay"] };
  const E = {}, R = {}; // normal edges and red "cancellation" edges; toggled, never re-classed
  Object.entries(pairs).forEach(([k, [a, b]]) => { E[k] = edge(a, b, ""); R[k] = edge(a, b, "red"); });
  const note = S.text(svg, 30, 262, "", "t-accent", "start");
  const note2 = S.text(svg, 30, 284, "", "t-small", "start");
  const note3 = S.text(svg, 30, 304, "", "t-small", "start");

  // state per step: which nodes are shown, which are cancelled and why
  const st = [
    { show: ["bg", "req"], done: {}, n: ["every request gets a context", "net/http cancels r.Context() when the client disconnects", "or when ServeHTTP returns"] },
    { show: ["bg", "req", "db", "cache", "pay"], done: {}, n: ["derive children for each piece of work", "each With… returns a new ctx + a cancel func", "values and deadlines are inherited"] },
    { show: ["bg", "req", "db", "cache", "pay"], done: { db: "DeadlineExceeded" }, n: ["the db query exceeds its 2s timeout", "only that branch is done: ctx.Err() = DeadlineExceeded", "siblings and the parent keep going"] },
    { show: ["bg", "req", "db", "cache", "pay"], done: { db: "DeadlineExceeded", cache: "Canceled" }, n: ["the handler calls cancelCache()", "cancelling a child never cancels its parent", ""] },
    { show: ["bg", "req", "db", "cache", "pay"], done: { req: "Canceled", db: "DeadlineExceeded", cache: "Canceled", pay: "Canceled" }, down: true, n: ["the client disconnects: request ctx cancelled", "cancellation flows DOWN to every descendant", "the payment call aborts too"] },
    { show: ["bg", "req", "db", "cache", "pay"], done: { req: "Canceled", db: "DeadlineExceeded", cache: "Canceled", pay: "Canceled" }, down: true, err: true, n: ["each goroutine sees <-ctx.Done() close", "and returns ctx.Err(); deferred cancel() frees timers", "Background() itself is never cancelled"] },
  ];
  const steps = [
    { caption: "Every request that reaches your server comes with a context, <code>r.Context()</code>. The server cancels it when the user goes away or the handler finishes." },
    { caption: "The handler makes a <b>child</b> context for each job, such as <code>context.WithTimeout(ctx, 2*time.Second)</code>, and passes it as the <b>first argument</b> to the database, cache and payment calls." },
    { caption: "When a time limit runs out, only that context and its own children stop. <code>ctx.Err()</code> now returns <code>context.DeadlineExceeded</code>." },
    { caption: "Calling a child's <code>cancel()</code> stops only that branch. Cancelling never goes <b>up</b> to the parent or <b>sideways</b> to the other children." },
    { caption: "If the <b>parent</b> is cancelled (the user closed the tab), everything below it stops at once. No wasted database work or payment calls for an answer nobody will read." },
    { caption: "Code doing the work watches <code>&lt;-ctx.Done()</code> (or calls a library that does) and returns <code>ctx.Err()</code> when it closes. After making a context, always <code>defer cancel()</code> so it gets cleaned up." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      Object.entries(N).forEach(([k, o]) => {
        const shown = s.show.includes(k);
        S.show(o.r, shown); S.show(o.t, shown); S.show(o.t2, shown);
        const d = s.done[k];
        S.setClass(o.r, d ? (d === "DeadlineExceeded" ? "box-warn" : "box-red") : k === "bg" ? "box-soft" : "box-accent");
        S.setText(o.t2, d ? (s.err && k !== "req" ? "return ctx.Err()" : d) : sub[k] || (k === "req" ? "GET /checkout" : "root"));
      });
      Object.entries(E).forEach(([k, a]) => {
        const red = !!s.down && k !== "req";
        S.show(a, s.show.includes(k) && !red);
        S.show(R[k], s.show.includes(k) && red);
      });
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]); S.setText(note3, s.n[2]);
    },
  };
});
