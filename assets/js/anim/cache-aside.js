/* Topic 40: cache-aside miss → DB → set with TTL; hit; a stampede of misses collapsing into one DB call with singleflight. */
GuideAnim.register("cache-aside", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "The API checking Redis first, falling back to the database on a miss, and many concurrent misses sharing one database query");

  const reqs = [0, 1, 2, 3, 4].map((k) => {
    const r = S.rect(svg, 20, 40 + k * 40, 110, 30, "box");
    S.text(svg, 75, 56 + k * 40, "GET /p/42", "t-small");
    return r;
  });
  const api = S.rect(svg, 200, 100, 120, 70, "box");
  S.text(svg, 260, 125, "API", "t-head");
  const apiT = S.text(svg, 260, 150, "", "t-small");
  const cache = S.rect(svg, 420, 40, 160, 70, "box");
  S.text(svg, 500, 64, "Redis", "t-head");
  const cacheT = S.text(svg, 500, 88, "", "t-small");
  const db = S.rect(svg, 420, 170, 160, 70, "box");
  S.text(svg, 500, 194, "Postgres", "t-head");
  const dbT = S.text(svg, 500, 218, "", "t-small");
  const inA = reqs.map((_, k) => S.arrow(svg, 132, 55 + k * 40, 198, 135, "accent"));
  const toCache = S.arrow(svg, 322, 120, 418, 80, "accent");
  const toCacheR = S.arrow(svg, 322, 120, 418, 80, "red");
  const toDb = S.arrow(svg, 322, 150, 418, 200, "accent");
  const fill = S.arrow(svg, 500, 168, 500, 112, "");
  const note = S.text(svg, 20, 280, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 302, "", "t-small", "start");

  const st = [
    { in: [0], cache: "product:42 → (none)", miss: true, db: "SELECT … (1 query)", toDb: true, fill: true, api: "miss", n: ["miss: read the DB, then SET the key with a TTL", "SET product:42 {json} EX 600"] },
    { in: [0], cache: "product:42 → {json}", hit: true, db: "idle", api: "hit", n: ["hit: served from memory in ~0.2ms", "the database isn't touched"] },
    { in: [0], cache: "product:42 → {new json}", hit: true, db: "UPDATE price", api: "write", n: ["on write: update the DB, then DEL the key", "the next read repopulates it (stale reads stay short)"] },
    { in: [0, 1, 2, 3, 4], cache: "product:42 expired", miss: true, db: "5 identical queries!", toDb: true, api: "5 misses", bad: true, n: ["stampede: a hot key expires, every request misses at once", "the DB gets N identical queries and can fall over"] },
    { in: [0, 1, 2, 3, 4], cache: "product:42 → {json}", miss: true, db: "1 query", toDb: true, fill: true, api: "singleflight", n: ["singleflight: one loader per key, the rest wait for its result", "plus jittered TTLs so hot keys don't expire together"] },
  ];
  const steps = [
    { caption: "<b>Cache-aside</b>: the application checks Redis first. On a <b>miss</b> it queries the database, stores the result in Redis with a TTL, and returns it." },
    { caption: "Later requests are <b>hits</b>, served from memory without touching the database. A small cache in front of a hot query can remove most of the read load." },
    { caption: "When the data changes, write the database first, then <b>delete</b> the cache key (not update it). The next read repopulates it. The TTL caps how long anything stale can survive." },
    { caption: "The danger is a <b>stampede</b> (thundering herd): a popular key expires and hundreds of concurrent requests all miss and run the same expensive query at once." },
    { caption: "<code>singleflight.Group</code> lets only one goroutine per key run the loader while the others wait and share the result. Across many instances, add TTL jitter, early refresh, or a short Redis lock." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      reqs.forEach((r, k) => { S.setClass(r, s.in.includes(k) ? "box-accent" : "box-soft"); S.show(inA[k], s.in.includes(k)); });
      S.setText(apiT, s.api);
      S.setClass(api, s.bad ? "box-red" : "box-accent");
      S.show(toCache, !!s.hit); S.show(toCacheR, !!s.miss);
      S.show(toDb, !!s.toDb); S.show(fill, !!s.fill);
      S.setText(cacheT, s.cache); S.setText(dbT, s.db);
      S.setClass(cache, s.hit ? "box-ok" : "box-warn");
      S.setClass(db, s.bad ? "box-red" : s.toDb ? "box-accent" : "box");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
