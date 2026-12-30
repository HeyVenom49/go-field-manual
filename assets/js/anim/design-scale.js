/* Topic 53: the shortener scaling up: 1 box → LB + N app instances → Redis cache → async click queue → sharded DB; each step highlights the bottleneck it removes. */
GuideAnim.register("design-scale", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "The link shortener scaling step by step: one server, then a load balancer with several Go instances, a Redis cache for redirects, an asynchronous queue for click counting, and finally a sharded database; each step removes the current bottleneck");

  const users = S.rect(svg, 10, 110, 70, 40, "box-soft");
  S.text(svg, 45, 135, "users", "t-small");

  const lb = S.rect(svg, 110, 110, 60, 40, "box");
  S.text(svg, 140, 135, "LB", "t-small");
  const aU = S.arrow(svg, 82, 130, 106, 130, "");

  const apps = [0, 1, 2].map((k) => {
    const r = S.rect(svg, 210, 50 + k * 60, 100, 40, "box");
    const t = S.text(svg, 260, 75 + k * 60, k === 0 ? "Go app" : "Go app " + (k + 1), "t-small");
    return { r, t };
  });
  const aLB = [0, 1, 2].map((k) => S.arrow(svg, 172, 130, 206, 70 + k * 60, ""));
  const aDirect = S.arrow(svg, 82, 125, 206, 75, "");

  const cache = S.rect(svg, 360, 30, 120, 40, "box");
  const cacheT = S.text(svg, 420, 55, "Redis cache", "t-small");
  const aCache = S.arrow(svg, 312, 65, 356, 52, "accent");

  const queue = S.rect(svg, 360, 190, 120, 40, "box");
  const queueT = S.text(svg, 420, 215, "click queue", "t-small");
  const aQueue = S.arrow(svg, 312, 175, 356, 205, "accent");
  const worker = S.rect(svg, 520, 190, 140, 40, "box");
  const workerT = S.text(svg, 590, 215, "batch workers", "t-small");
  const aWorker = S.arrow(svg, 482, 210, 516, 210, "");

  const dbs = [0, 1, 2].map((k) => {
    const r = S.rect(svg, 520 + (k % 3) * 0, 90 + k * 30, 140, 26, "box");
    const t = S.text(svg, 590, 108 + k * 30, k === 0 ? "Postgres" : "shard " + (k + 1), "t-small");
    return { r, t };
  });
  const aDB = S.arrow(svg, 312, 110, 516, 103, "");
  const aWDB = S.arrow(svg, 590, 188, 590, 178, "");

  const bott = S.text(svg, 20, 262, "", "t-red", "start");
  const note = S.text(svg, 20, 284, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 304, "", "t-small", "start");

  const st = [
    { apps: 1, db: 1, direct: true, hot: { app0: "box-warn" }, b: "bottleneck: one process, one machine, no redundancy", n: ["start simple: one Go binary + one Postgres", "Go handles thousands of req/s here, but one crash = full outage"] },
    { apps: 3, db: 1, lb: true, hot: { db0: "box-red" }, b: "bottleneck: every redirect is a database read", n: ["load balancer + stateless instances: scale out, survive crashes", "10k redirects/s now hammer a single database"] },
    { apps: 3, db: 1, lb: true, cache: true, hot: { db0: "box-warn" }, b: "bottleneck: every redirect also writes a hit counter", n: ["read-heavy (100:1) → cache code → URL in Redis (cache-aside)", "~99% of redirects never touch Postgres"] },
    { apps: 3, db: 1, lb: true, cache: true, queue: true, hot: {}, b: "next bottleneck: data size / write volume on one primary", n: ["clicks go to a queue; workers batch-update counts", "redirect latency no longer waits on a write"] },
    { apps: 3, db: 3, lb: true, cache: true, queue: true, hot: {}, b: "", n: ["shard links by hash(code) across databases (consistent hashing)", "each step fixed the bottleneck measured, nothing more"] },
  ];
  const steps = [
    { caption: "Design interviews start simple: one Go service and one Postgres. Go's goroutine-per-request model gets you surprisingly far, but there's no redundancy." },
    { caption: "Put a <b>load balancer</b> in front of several <b>stateless</b> instances: horizontal scale and fault tolerance. Now the database is the bottleneck, since every redirect reads it." },
    { caption: "Redirects are read-heavy and links rarely change, so add a <b>cache</b> (Redis, cache-aside with a TTL). Most redirects never reach Postgres." },
    { caption: "Each redirect still <em>writes</em> a hit count. Make it <b>asynchronous</b>: publish a click event to a queue, and batch-update counts in workers. Redirects get faster and the database calmer." },
    { caption: "At hundreds of millions of links, <b>shard</b> the data by <code>hash(code)</code> across databases. Each step answered a measured bottleneck. That reasoning is what interviewers look for." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      apps.forEach((a, k) => { S.show(a.r, k < s.apps); S.show(a.t, k < s.apps); S.setClass(a.r, (k === 0 && s.hot.app0) || "box-ok"); });
      S.show(lb, !!s.lb); S.show(aU, !!s.lb);
      aLB.forEach((a) => S.show(a, !!s.lb));
      S.show(aDirect, !!s.direct);
      [cache, cacheT, aCache].forEach((e) => S.show(e, !!s.cache));
      S.setClass(cache, "box-accent");
      [queue, queueT, aQueue, worker, workerT, aWorker, aWDB].forEach((e) => S.show(e, !!s.queue));
      S.setClass(queue, "box-accent"); S.setClass(worker, "box-ok");
      dbs.forEach((d, k) => { S.show(d.r, k < s.db); S.show(d.t, k < s.db); S.setClass(d.r, (k === 0 && s.hot.db0) || "box-ok"); });
      S.setText(dbs[0].t, s.db > 1 ? "shard 1" : "Postgres");
      S.show(aDB, true);
      S.setText(bott, s.b); S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
