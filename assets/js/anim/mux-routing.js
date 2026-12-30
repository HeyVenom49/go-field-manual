/* Topic 34: requests matched against ServeMux patterns; most specific wins; 405 for wrong method; 404 otherwise. */
GuideAnim.register("mux-routing", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Incoming requests on the left matched against a list of ServeMux patterns on the right");

  S.text(svg, 110, 22, "request", "t-head");
  const req = S.rect(svg, 20, 120, 190, 44, "box-accent");
  const reqT = S.text(svg, 115, 146, "", "t-small");

  S.text(svg, 480, 22, "mux patterns", "t-head");
  const pats = [
    "GET /products/{id}",
    "GET /products/featured",
    "POST /products",
    "GET /files/{path...}",
    "GET /{$}",
  ].map((p, k) => {
    const y = 36 + k * 44;
    const r = S.rect(svg, 330, y, 300, 34, "box");
    const t = S.text(svg, 480, y + 18, p, "t-small");
    const a = S.arrow(svg, 212, 142, 328, y + 17, "accent");
    const ar = S.arrow(svg, 212, 142, 328, y + 17, "red");
    return { r, t, a, ar };
  });
  const result = S.text(svg, 115, 196, "", "t-accent");
  const result2 = S.text(svg, 115, 216, "", "t-small");
  const note = S.text(svg, 20, 278, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 300, "", "t-small", "start");

  const st = [
    { r: "GET /products/42", match: [0], win: 0, res: ["200", "PathValue(\"id\") = \"42\""], n: ["method + path pattern, wildcards in {braces}", "r.PathValue(\"id\") reads the matched segment"] },
    { r: "GET /products/featured", match: [0, 1], win: 1, res: ["200", "featured list"], n: ["two patterns match; the more specific one wins", "a literal segment beats a wildcard, regardless of order"] },
    { r: "DELETE /products/42", near: [0], res: ["405", "Allow: GET, HEAD"], bad: true, n: ["path matches, method doesn't → 405 Method Not Allowed", "with an Allow header listing what would work"] },
    { r: "GET /files/a/b/c.png", match: [3], win: 3, res: ["200", "path = \"a/b/c.png\""], n: ["{name...} at the end matches the rest of the path", ""] },
    { r: "GET /nope", match: [], res: ["404", "404 page not found"], bad: true, n: ["nothing matches → 404", "GET /{$} matches only \"/\", not every path"] },
  ];
  const steps = [
    { caption: "Since Go 1.22, <code>ServeMux</code> patterns include an optional <b>method</b> and <b>wildcards</b>. The handler reads matched segments with <code>r.PathValue(\"id\")</code>." },
    { caption: "When several patterns match, the <b>most specific</b> wins: <code>/products/featured</code> beats <code>/products/{id}</code>. Registration order doesn't matter, and patterns that are equally specific but overlap panic at startup." },
    { caption: "The path matched but the method didn't, so the mux answers <b>405 Method Not Allowed</b> with an <code>Allow</code> header, which is correct HTTP for free." },
    { caption: "A trailing <code>{path...}</code> wildcard captures the rest of the path, which is useful for file serving or proxies." },
    { caption: "No pattern matches, so the mux answers <b>404</b>. <code>{$}</code> anchors a pattern to exactly that path. Without it, <code>GET /</code> would match <em>everything</em>." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(reqT, s.r);
      pats.forEach((p, k) => {
        const m = (s.match || []).includes(k);
        const near = (s.near || []).includes(k);
        S.show(p.a, m); S.show(p.ar, near);
        S.setClass(p.r, k === s.win ? "box-ok" : near ? "box-red" : m ? "box-warn" : "box");
      });
      S.setText(result, s.res[0]); S.setText(result2, s.res[1]);
      S.setClass(result, s.bad ? "t-red" : "t-accent");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
