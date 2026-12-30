/* Topic 3: declared variables get zero values; := in an inner scope shadows the outer variable. */
GuideAnim.register("zero-values", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Zero values filling memory, then variable shadowing with :=");

  S.text(svg, 190, 18, "memory after each declaration", "t-head");
  const rows = [
    ["var count int", "0"],
    ["var name string", "\"\""],
    ["var active bool", "false"],
    ["var u *User", "nil"],
    ["var tags []string", "nil  len 0  cap 0"],
    ["var cfg Config", "{Port:0 Host:\"\" Timeout:0s}"],
  ];
  const rowEls = rows.map(([decl, val], i) => {
    const y = 34 + i * 44;
    const g = S.g(svg);
    S.text(g, 20, y + 16, decl, null, "start");
    const box = S.rect(g, 170, y, 200, 32, "box");
    const t = S.text(g, 270, y + 16, val, i === 5 ? "t-small" : null);
    return { g, box, t };
  });

  // shadowing scene
  const scene = S.g(svg);
  S.text(scene, 530, 18, "shadowing with :=", "t-head");
  S.rect(scene, 400, 30, 265, 270, "box-soft");
  S.text(scene, 412, 46, "func buggy() error {", "t-small", "start");
  S.text(scene, 425, 70, "var err error", null, "start");
  const outer = S.rect(scene, 535, 56, 125, 28, "box");
  const outerT = S.text(scene, 597, 70, "nil", "t-small");

  const inner = S.g(scene);
  S.rect(inner, 415, 100, 240, 120, "box-warn");
  S.text(inner, 425, 116, "if amount > 0 {", "t-small", "start");
  const innerLine = S.text(inner, 435, 142, "id, err := charge()", null, "start");
  const innerBox = S.rect(inner, 470, 160, 175, 28, "box-red");
  const innerT = S.text(inner, 557, 174, "err = \"invalid amount\"", "t-small t-red");
  S.text(inner, 425, 206, "}", "t-small", "start");

  const ret = S.text(scene, 425, 250, "return err", null, "start");
  const retVal = S.text(scene, 560, 250, "→ nil (bug!)", "t-red", "start");
  const fixLine = S.text(scene, 412, 285, "fix: id, err = charge()  (plain =)", "t-small t-accent", "start");

  const steps = [
    { caption: "<code>var count int</code> without a value doesn't leave garbage. Go fills it with the type's <b>zero value</b>: <code>0</code> for numbers." },
    { caption: "Strings start as <code>\"\"</code>, the empty string. Never <code>undefined</code> or <code>null</code>." },
    { caption: "Booleans start as <code>false</code>." },
    { caption: "Pointers start as <code>nil</code>: they point at nothing. Dereferencing a nil pointer panics (Topic 12)." },
    { caption: "Slices and maps start as <code>nil</code>, but you can still read them. <code>len</code> is 0, <code>append</code> works on a nil slice, and reading a nil map gives zero values. Writing to a nil map panics." },
    { caption: "A struct's zero value is every field at its own zero value. Good Go types make the zero value useful, like <code>sync.Mutex</code> or <code>bytes.Buffer</code>. Watch for <code>Timeout: 0</code>, which usually means <em>no</em> timeout." },
    { caption: "Now a scope trap. The function declares <code>var err error</code> in its outer scope. It is <code>nil</code>." },
    { caption: "Inside the <code>if</code> block, <code>id, err := charge()</code> uses <code>:=</code>, which <b>makes a new <code>err</code></b> just for that block. The error goes into this inner variable." },
    { caption: "The block ends and the inner <code>err</code> is gone. <code>return err</code> returns the outer one, which is still <code>nil</code>. The failure is quietly lost." },
    { caption: "The fix: declare <code>id</code> separately and use plain <code>=</code> so the outer <code>err</code> is assigned. Linters such as the <code>shadow</code> analyzer in golangci-lint can flag this." },
  ];
  return {
    svg,
    steps,
    render(i) {
      rowEls.forEach((r, k) => {
        S.show(r.g, k <= i || i >= 6);
        S.setClass(r.box, k === i ? "box-accent" : "box");
        S.fade(r.g, i >= 6);
      });
      S.show(scene, i >= 6);
      S.show(inner, i === 7 || i === 9);
      S.fade(inner, i === 9);
      S.show(ret, i >= 8);
      S.show(retVal, i >= 8);
      S.setText(retVal, i === 9 ? "→ \"invalid amount\"" : "→ nil (bug!)");
      S.setClass(retVal, i === 9 ? "t-accent" : "t-red");
      S.setText(innerLine, i === 9 ? "id, err = charge()" : "id, err := charge()");
      S.show(innerBox, i === 7);
      S.show(innerT, i === 7);
      S.setText(outerT, i === 9 ? "\"invalid amount\"" : "nil");
      S.setClass(outer, i === 9 ? "box-accent" : i === 7 ? "box" : "box");
      S.show(fixLine, i === 9);
    },
  };
});
