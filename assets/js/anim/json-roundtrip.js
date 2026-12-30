/* Topic 35: a Go struct becoming JSON field by field (rename, omitempty, omitzero, "-"), then decoding with an unknown field rejected. */
GuideAnim.register("json-roundtrip", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 330, "A Go struct on the left with tagged fields, and the JSON object on the right that each field becomes");

  S.text(svg, 150, 22, "Go struct Order", "t-head");
  S.text(svg, 520, 22, "JSON", "t-head");
  const fields = [
    ["ID  string `json:\"id\"`", "\"id\": \"A1\"", "A1"],
    ["Customer `json:\"customer_id\"`", "\"customer_id\": \"c-9\"", "c-9"],
    ["Note `json:\"note,omitempty\"`", "(omitted: \"\")", ""],
    ["ShippedAt `json:\",omitzero\"`", "(omitted: zero time)", ""],
    ["CardToken `json:\"-\"`", "(never sent)", ""],
  ].map(([go, js], k) => {
    const y = 36 + k * 42;
    const l = S.rect(svg, 20, y, 260, 32, "box");
    S.text(svg, 150, y + 17, go, "t-small");
    const r = S.rect(svg, 400, y, 240, 32, "box-soft");
    const rt = S.text(svg, 520, y + 17, "", "t-small");
    const a = S.arrow(svg, 282, y + 16, 398, y + 16, "accent");
    const ar = S.arrow(svg, 282, y + 16, 398, y + 16, "red");
    const ab = S.arrow(svg, 398, y + 16, 282, y + 16, "accent");
    return { l, r, rt, a, ar, ab, js };
  });
  const extra = S.rect(svg, 400, 248, 240, 32, "box-red");
  const extraT = S.text(svg, 520, 264, "\"coupon\": \"FREE\"  ← unknown", "t-small");
  const note = S.text(svg, 20, 302, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 322, "", "t-small", "start");

  const st = [
    { upto: 2, dir: 1, n: ["json tags name the keys: id, customer_id", "without a tag the key is the Go field name (ID, Customer)"] },
    { upto: 3, dir: 1, n: ["omitempty drops \"\", 0, false, nil, empty slices/maps", "…but never a struct like time.Time"] },
    { upto: 4, dir: 1, n: ["omitzero drops the zero value of any type (or IsZero() == true)", "the right choice for time.Time and other structs"] },
    { upto: 5, dir: 1, n: ["json:\"-\" keeps secrets out; unexported fields are invisible too", ""] },
    { upto: 2, dir: -1, extra: true, n: ["decoding: v1 ignores unknown keys by default", "dec.DisallowUnknownFields() turns a typo into a 400"] },
  ];
  const steps = [
    { caption: "<code>json.Marshal</code> walks the exported fields. The <code>json:\"…\"</code> tag sets the key name, so the API can use <code>snake_case</code> while Go code uses <code>CamelCase</code>." },
    { caption: "<code>omitempty</code> leaves out empty values (<code>\"\"</code>, 0, false, nil, empty slice or map), but it never omits a struct, so a zero <code>time.Time</code> would still appear as <code>\"0001-01-01T00:00:00Z\"</code>." },
    { caption: "<code>omitzero</code> omits the <b>zero value of any type</b> (or a value whose <code>IsZero()</code> returns true), which is what you want for times and nested structs." },
    { caption: "<code>json:\"-\"</code> means \"never put this in the JSON\", which is essential for secrets like tokens and password hashes. Unexported (lowercase) fields are ignored automatically." },
    { caption: "Decoding goes the other way. By default v1 <b>silently ignores unknown keys</b>, so a client's typo goes unnoticed. A <code>Decoder</code> with <code>DisallowUnknownFields()</code> rejects them, and the API can answer 400." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      fields.forEach((f, k) => {
        const on = k < s.upto;
        const omitted = f.js.startsWith("(");
        S.show(f.a, on && !omitted && s.dir === 1); S.show(f.ab, on && !omitted && s.dir === -1); S.show(f.ar, on && omitted && s.dir === 1);
        S.setText(f.rt, on && (s.dir === 1 || !omitted) ? f.js : "");
        S.setClass(f.r, on ? (omitted ? "box-warn" : "box-ok") : "box-soft");
        S.setClass(f.l, on && k === s.upto - 1 && s.dir === 1 ? "box-accent" : "box");
      });
      S.show(extra, !!s.extra); S.show(extraT, !!s.extra);
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
