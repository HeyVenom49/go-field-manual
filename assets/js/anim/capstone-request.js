/* Topic 45: one POST /api/links traced through middleware → handler → service → store and back, then the redirect. */
GuideAnim.register("capstone-request", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "One POST /api/links request travelling through the middleware stack, handler, service and store of the link shortener, then a GET redirect");

  const client = S.rect(svg, 10, 120, 90, 60, "box");
  S.text(svg, 55, 146, "client", "t-head");
  const cT = S.text(svg, 55, 166, "", "t-small");
  const layers = [
    ["req ID", 120],
    ["logging", 190],
    ["recover", 260],
  ].map(([name, x]) => {
    const r = S.rect(svg, x, 60, 60, 180, "box-soft");
    S.text(svg, x + 30, 80, name, "t-small");
    return r;
  });
  const handler = S.rect(svg, 340, 110, 100, 80, "box");
  S.text(svg, 390, 136, "httpapi", "t-head");
  const hT = S.text(svg, 390, 160, "", "t-small");
  const service = S.rect(svg, 460, 110, 100, 80, "box");
  S.text(svg, 510, 136, "link.Service", "t-head");
  const sT = S.text(svg, 510, 160, "", "t-small");
  const sT2 = S.text(svg, 510, 178, "", "t-small");
  const store = S.rect(svg, 580, 110, 90, 80, "box");
  S.text(svg, 625, 136, "Store", "t-head");
  const stT = S.text(svg, 625, 160, "", "t-small");

  const dot = S.rect(svg, 96, 204, 14, 14, "box-accent"); // travels on a lane below the boxes
  const resp = S.text(svg, 340, 268, "", "t-accent");
  const note = S.text(svg, 20, 292, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 312, "", "t-small", "start");

  const xs = [80, 143, 213, 283, 383, 503, 618, 80, 618]; // dot x for each step
  const st = [
    { c: "POST", l: -1, n: ["POST /api/links {\"url\":\"https://go.dev/doc\"}", "the request enters the outermost middleware first"] },
    { c: "POST", l: 0, n: ["requestID: reuse X-Request-ID or create one", "stored in the context: every log line can include it"] },
    { c: "POST", l: 1, n: ["logging: wraps the rest, records status and duration", "it logs after the inner handlers return"] },
    { c: "POST", l: 2, n: ["recover: a panic below becomes a 500, not a crash", "the client never sees panic details"] },
    { c: "POST", l: 2, h: ["decode JSON", "4 KiB limit"], n: ["handler: MaxBytesReader, DisallowUnknownFields", "HTTP concerns only: no business rules here"] },
    { c: "POST", l: 2, h: ["decode JSON", ""], s: ["validate URL", "new code"], n: ["service: validates the URL, generates a code", "pure Go: tested with a fake store, no HTTP"] },
    { c: "POST", l: 2, h: ["", ""], s: ["", ""], t: ["INSERT", "unique code"], n: ["store: memstore or Postgres behind one interface", "a duplicate code → ErrCodeTaken → retried or 409"] },
    { c: "201", l: -1, back: true, r: "201 Created  {\"code\":\"Kp7wQ2m\", \"short_url\":\"https://sho.rt/Kp7wQ2m\"}", n: ["the response unwinds through the same layers", "logging records status=201 with the request ID"] },
    { c: "GET", l: 2, h: ["redirect", ""], s: ["Resolve", "+1 hit"], t: ["SELECT", "UPDATE hits"], r: "GET /Kp7wQ2m  →  302 Location: https://go.dev/doc", n: ["later, GET /Kp7wQ2m: the hot path", "302 so every visit is counted (301 would be cached by browsers)"] },
  ];
  const steps = [
    { caption: "A client creates a short link. The request will pass through three middleware layers, the HTTP handler, the domain service and the store, the same layering as Topics 34–37." },
    { caption: "<b>Request ID</b> middleware runs first, so even errors and panics further in can be traced to one ID in the logs." },
    { caption: "<b>Logging</b> wraps everything inside it. It records the final status and duration after the response is written (Topic 39)." },
    { caption: "<b>Recover</b> turns any panic in a handler into a clean 500 problem response, and the server keeps running (Topic 20)." },
    { caption: "The <b>handler</b> deals only with HTTP: size-limited, strict JSON decoding, then a call into the service with <code>r.Context()</code>." },
    { caption: "The <b>service</b> holds the rules: only absolute http(s) URLs, alias format, reserved words, and generating a code and retrying on collision. It knows nothing about HTTP or SQL." },
    { caption: "The <b>store</b> is an interface. The demo uses the in-memory store and the Postgres store is a drop-in replacement. Duplicate codes surface as <code>link.ErrCodeTaken</code>." },
    { caption: "The result unwinds back out: <b>201 Created</b> with a <code>Location</code> header and JSON body. Domain errors would map to 400, 404 or 409 problem details." },
    { caption: "Later, a visitor hits <code>GET /Kp7wQ2m</code>, the hot path: one lookup, an atomic hit increment, and a <b>302</b> redirect." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(cT, s.c);
      layers.forEach((r, k) => S.setClass(r, k <= s.l ? "box-accent" : "box-soft"));
      S.setText(hT, s.h ? s.h[0] : ""); S.setClass(handler, s.h && s.h[0] ? "box-ok" : "box");
      S.setText(sT, s.s ? s.s[0] : ""); S.setText(sT2, s.s ? s.s[1] : ""); S.setClass(service, s.s && s.s[0] ? "box-ok" : "box");
      S.setText(stT, s.t ? s.t[0] : ""); S.setClass(store, s.t ? "box-ok" : "box");
      S.setText(resp, s.r || "");
      S.setClass(client, s.back ? "box-ok" : "box");
      S.move(dot, xs[i] - 96, 0); // translate is relative to the dot's original x
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
