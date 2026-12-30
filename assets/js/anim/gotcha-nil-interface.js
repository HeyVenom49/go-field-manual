/* Topic 55: an interface value is a (type, value) pair; storing a nil *MyErr gives (type=*MyErr, value=nil), which is != nil. */
GuideAnim.register("gotcha-nil-interface", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "An interface value has two parts, a type and a value. A nil error has both empty. Returning a nil *MyErr pointer as an error fills in the type, so err != nil is true even though the pointer is nil");

  S.text(svg, 170, 30, "var e *MyErr", "t-head");
  const ptr = S.rect(svg, 100, 44, 140, 50, "box");
  const ptrT = S.text(svg, 170, 74, "", "t-small");

  S.text(svg, 470, 30, "err (an error interface)", "t-head");
  const tBox = S.rect(svg, 360, 44, 110, 50, "box");
  S.text(svg, 415, 110, "type", "t-small");
  const tT = S.text(svg, 415, 74, "", "t-small");
  const vBox = S.rect(svg, 480, 44, 110, 50, "box");
  S.text(svg, 535, 110, "value", "t-small");
  const vT = S.text(svg, 535, 74, "", "t-small");
  const arrow = S.arrow(svg, 242, 69, 356, 69, "accent");
  const arrowT = S.text(svg, 300, 60, "", "t-small");

  const code = [0, 1, 2].map((k) => S.text(svg, 40, 150 + k * 22, "", "t-small", "start"));
  const verdict = S.text(svg, 340, 230, "", "t-head");

  const note = S.text(svg, 20, 278, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 300, "", "t-small", "start");

  const st = [
    { ptr: "nil", t: "nil", v: "nil", code: ["var err error", "", "err == nil  →"], verdict: "true", vc: "box-ok", n: ["a nil interface: both halves empty", "this is the only state where err == nil"] },
    { ptr: "nil", code: ["var e *MyErr        // nil pointer", "", ""], n: ["a nil pointer of a concrete type", "e == nil is true: it's just a pointer"] },
    { ptr: "nil", t: "*MyErr", v: "nil", arrow: "return e", tc: "box-red", code: ["func validate() error {", "    return e          // e is a nil *MyErr", "}"], n: ["returning e as an error boxes it into the interface", "the type half is now filled in: *MyErr"] },
    { ptr: "nil", t: "*MyErr", v: "nil", tc: "box-red", code: ["err := validate()", "", "err == nil  →"], verdict: "false!", vcRed: true, n: ["err != nil, even though the pointer inside is nil", "callers see an error that isn't one (and may call err.Error() on nil)"] },
    { ptr: "", t: "nil", v: "nil", code: ["if bad { return &MyErr{...} }", "return nil            // a literal nil", "err == nil  →"], verdict: "true", n: ["fix: return a literal nil, never a typed nil pointer", "same trap with any: var x any = (*int)(nil); x != nil"] },
  ];
  const steps = [
    { caption: "An interface value is a pair: (<b>dynamic type</b>, <b>value</b>). A nil interface has <em>both</em> halves nil, and only then is <code>err == nil</code>." },
    { caption: "Here <code>e</code> is a nil pointer of the concrete type <code>*MyErr</code>. As a plain pointer, it's nil." },
    { caption: "Returning <code>e</code> from a function whose result type is <code>error</code> stores it in an interface. The value half is nil, but the type half is now <code>*MyErr</code>." },
    { caption: "So <code>err != nil</code> is <b>true</b>. The caller thinks something failed, and the bug is hard to spot because printing the pointer shows nil." },
    { caption: "The fix: when there's no error, <code>return nil</code> literally. Don't declare a typed error variable and return it. The same rule applies to any interface, including <code>any</code>." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.show(ptr, s.ptr !== ""); S.setText(ptrT, s.ptr ? "pointer: " + s.ptr : "");
      S.setText(tT, s.t || ""); S.setText(vT, s.v || "");
      S.setClass(tBox, s.tc || (s.t ? "box-ok" : "box")); S.setClass(vBox, s.v ? "box-ok" : "box");
      S.show(arrow, !!s.arrow); S.setText(arrowT, s.arrow || "");
      code.forEach((t, k) => S.setText(t, s.code[k] || ""));
      S.setText(verdict, s.verdict ? "err == nil is " + s.verdict : "");
      S.setClass(verdict, s.vcRed ? "t-red" : "t-head");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
