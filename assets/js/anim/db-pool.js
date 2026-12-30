/* Topic 37: request goroutines borrow connections from a pool; they wait when it's exhausted; a transaction holds one until commit. */
GuideAnim.register("db-pool", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Request goroutines on the left borrowing connections from a pool of three, connected to Postgres on the right");

  S.text(svg, 90, 22, "request goroutines", "t-head");
  const reqs = ["GET /products", "GET /orders/7", "POST /checkout", "GET /cart"].map((name, k) => {
    const y = 40 + k * 52;
    const r = S.rect(svg, 20, y, 150, 40, "box");
    S.text(svg, 95, y + 21, name, "t-small");
    return { r, y: y + 20 };
  });
  S.text(svg, 340, 22, "*sql.DB / pgxpool (max 3)", "t-head");
  const conns = [0, 1, 2].map((k) => {
    const y = 56 + k * 62;
    const r = S.rect(svg, 280, y, 120, 44, "box-soft");
    const t = S.text(svg, 340, y + 23, "idle", "t-small");
    return { r, t, y: y + 22 };
  });
  const pg = S.rect(svg, 520, 70, 140, 150, "box");
  S.text(svg, 590, 140, "Postgres", "t-head");
  S.text(svg, 590, 160, "a process per conn", "t-small");
  const links = reqs.map((q) => conns.map((c) => S.arrow(svg, 172, q.y, 278, c.y, "accent")));
  const pgLinks = conns.map((c) => S.arrow(svg, 402, c.y, 518, c.y, ""));
  const waitT = S.text(svg, 20, 262, "", "t-red", "start");
  const note = S.text(svg, 20, 288, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 310, "", "t-small", "start");

  // use: list of [requestIndex, connIndex]
  const st = [
    { use: [], lbl: ["idle", "idle", "idle"], n: ["*sql.DB is not a connection: it's a pool", "connections open lazily and are reused"] },
    { use: [[0, 0]], lbl: ["query", "idle", "idle"], n: ["a query borrows a connection, runs, returns it", "as soon as rows are closed / Scan is done"] },
    { use: [[0, 0], [1, 1], [2, 2]], tx: 2, lbl: ["query", "query", "TX (locked)"], n: ["a transaction keeps ITS connection until Commit/Rollback", "every statement in the tx must use tx, not db"] },
    { use: [[0, 0], [1, 1], [2, 2]], tx: 2, wait: 3, lbl: ["query", "query", "TX (locked)"], n: ["pool exhausted: the 4th request waits", "ctx deadline → gives up instead of hanging"] },
    { use: [[1, 1], [2, 2], [3, 0]], tx: 2, lbl: ["query", "query", "TX (locked)"], n: ["a connection comes back → the waiter gets it", "leaked rows or long transactions starve everyone"] },
    { use: [[3, 0]], lbl: ["query", "idle", "idle"], n: ["Commit returns the tx connection to the pool", "size the pool for the DB, not for the request count"] },
  ];
  const steps = [
    { caption: "<code>sql.Open</code> and <code>pgxpool.New</code> create a <b>pool</b>, not a connection. Connections open only when first needed, are reused across requests, and the pool is safe for concurrent use. Create it once at startup." },
    { caption: "Each query <b>borrows</b> a connection and returns it when done: after <code>Scan</code> for a single row, or when <code>rows.Close()</code> is called. Forgetting <code>rows.Close</code> leaks the connection." },
    { caption: "A <b>transaction</b> holds on to one connection from <code>Begin</code> until <code>Commit</code> or <code>Rollback</code>. <code>SELECT … FOR UPDATE</code> inside it locks rows, so concurrent checkouts queue up instead of overselling." },
    { caption: "With all connections in use, the next request <b>waits</b>. Pass a context with a deadline so it fails fast (and the API returns 503) instead of hanging." },
    { caption: "As soon as a connection is released, the waiting request gets it. Long transactions, slow queries and leaked rows are the usual causes of pool starvation." },
    { caption: "Commit releases the transaction's connection. Size <code>MaxOpenConns</code>/<code>MaxConns</code> for what Postgres can handle across <em>all</em> your instances, typically tens, not thousands." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      links.forEach((row, q) => row.forEach((a, c) => S.show(a, s.use.some(([uq, uc]) => uq === q && uc === c))));
      conns.forEach((c, k) => {
        const busy = s.use.some(([, uc]) => uc === k);
        S.setClass(c.r, k === s.tx && busy ? "box-warn" : busy ? "box-accent" : "box-soft");
        S.setText(c.t, busy ? s.lbl[k] : "idle");
        S.show(pgLinks[k], busy);
      });
      reqs.forEach((q, k) => S.setClass(q.r, k === s.wait ? "box-red" : s.use.some(([uq]) => uq === k) ? "box-accent" : "box"));
      S.setText(waitT, s.wait !== undefined ? "waiting for a connection…" : "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
