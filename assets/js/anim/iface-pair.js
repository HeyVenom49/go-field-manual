/* Topic 14 (key): an interface value is a (type, value) pair; dispatch, assertion, and the typed-nil gotcha. */
GuideAnim.register("iface-pair", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "An interface value drawn as two words: a type word and a value word");

  const title = S.text(svg, 30, 34, "", "t-head", "start");
  // the interface value: two words
  const typeBox = S.rect(svg, 30, 50, 190, 50, "box");
  const typeT = S.text(svg, 125, 75, "");
  const valBox = S.rect(svg, 230, 50, 190, 50, "box");
  const valT = S.text(svg, 325, 75, "");
  S.text(svg, 133, 122, "type word", "t-small", "start");
  S.text(svg, 333, 122, "value word", "t-small", "start");

  // method table (itab) and concrete data
  const itab = S.g(svg);
  S.rect(itab, 30, 150, 190, 74, "box-soft");
  const itabT1 = S.text(itab, 125, 172, "", "t-small");
  const itabT2 = S.text(itab, 125, 196, "", "t-small");
  const data = S.g(svg);
  const dataR = S.rect(data, 230, 150, 190, 74, "box-soft");
  const dataT = S.text(data, 325, 187, "", "t-small");
  const a1 = S.arrow(svg, 125, 102, 125, 146, "accent");
  const a2 = S.arrow(svg, 325, 102, 325, 146, "accent");

  const eq = S.text(svg, 450, 75, "", "t-head", "start");
  const note1 = S.text(svg, 450, 160, "", "t-accent", "start");
  const note2 = S.text(svg, 450, 184, "", "t-small", "start");
  const note3 = S.text(svg, 450, 204, "", "t-small", "start");
  const codeT = S.text(svg, 30, 270, "", "t-accent", "start");
  const codeT2 = S.text(svg, 30, 294, "", "t-small", "start");

  const st = [
    { title: "var s Shape", type: "nil", val: "nil", eq: "s == nil  ✓", ok: true, code: "var s Shape   // zero value of an interface" },
    { title: "s = Rect{3, 4}", type: "Rect", val: "→ {W:3 H:4}", itab: ["itab: Shape / Rect", "Area → Rect.Area"], data: "Rect{W:3, H:4}", eq: "s != nil", code: "s = Rect{3, 4}" },
    { title: "s.Area()", type: "Rect", val: "→ {W:3 H:4}", itab: ["itab: Shape / Rect", "Area → Rect.Area  ●"], data: "Rect{W:3, H:4}", eq: "= 12", code: "s.Area()   // looks up Area in the itab, calls Rect.Area", hiItab: true },
    { title: "s = Circle{1}", type: "Circle", val: "→ {R:1}", itab: ["itab: Shape / Circle", "Area → Circle.Area"], data: "Circle{R:1}", eq: "s != nil", code: "s = Circle{1}   // same variable, different dynamic type" },
    { title: "c, ok := s.(Circle)", type: "Circle", val: "→ {R:1}", itab: ["itab: Shape / Circle", "Area → Circle.Area"], data: "Circle{R:1}", eq: "ok == true", code: "c, ok := s.(Circle)   // compares the type word", code2: "r, ok := s.(Rect)   → zero Rect, ok == false (no panic)", hiType: true },
    { title: "var err error = verr   // verr is a nil *ValidationError", type: "*ValidationError", val: "nil", itab: ["itab: error / *VErr", "Error → (*VErr).Error"], data: "(no data: pointer is nil)", eq: "err != nil  ✗!", bad: true, code: "func check() error { var verr *ValidationError; return verr }", code2: "the type word is set, so the interface is NOT nil", hiType: true },
    { title: "return nil", type: "nil", val: "nil", eq: "err == nil  ✓", ok: true, code: "if noProblem { return nil }   // return a literal nil, not a typed nil pointer" },
  ];
  const notes = [
    ["Both words nil", "an interface is nil only when", "BOTH words are nil"],
    ["Dynamic type: Rect", "the type word points at a method", "table for (Shape, Rect)"],
    ["Dynamic dispatch", "one indirect call through", "the itab's function table"],
    ["Reassigned", "the type word now says Circle", ""],
    ["Type assertion", "checks the type word at run time", "single-value form panics on mismatch"],
    ["Typed nil gotcha", "type word ≠ nil, value word = nil", "err != nil is TRUE"],
    ["Fixed", "both words nil again", "callers' if err != nil works"],
  ];
  const steps = [
    { caption: "An interface variable holds <b>two words</b>: the dynamic <b>type</b> and a pointer to the <b>value</b>. Its zero value has both set to nil, so <code>s == nil</code>." },
    { caption: "Assigning a <code>Rect</code> sets the type word (pointing at an <b>itab</b>, the interface table: the type plus the list of its methods for this interface) and the value word (pointing at a copy of the data)." },
    { caption: "Calling <code>s.Area()</code> looks up <code>Area</code> in the itab and calls <code>Rect.Area</code> with the data. That's <b>dynamic dispatch</b>: the method is picked while the program runs, at the cost of one extra lookup." },
    { caption: "The same variable can hold a <code>Circle</code> later. Satisfaction is <b>implicit</b>: Circle never declared that it implements Shape, it just has an <code>Area()</code> method." },
    { caption: "A type assertion <code>s.(Circle)</code> compares the type word. Use the comma-ok form to avoid a panic when it doesn't match; a type switch does several checks at once." },
    { caption: "<b>The gotcha:</b> returning a nil <code>*ValidationError</code> as an <code>error</code> fills the type word. The value is nil, but the <b>interface isn't</b>, so the caller's <code>if err != nil</code> fires on success." },
    { caption: "The fix: when there's no error, <code>return nil</code> directly. Never return a typed nil pointer through an interface." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(title, s.title);
      S.setText(typeT, s.type);
      S.setText(valT, s.val);
      S.setClass(typeBox, s.bad ? "box-red" : s.hiType ? "box-accent" : s.type === "nil" ? "box-soft" : "box");
      S.setClass(valBox, s.val === "nil" ? (s.bad ? "box-warn" : "box-soft") : "box");
      S.show(itab, !!s.itab); S.show(a1, !!s.itab);
      S.show(data, !!s.itab && !s.bad); S.show(a2, !!s.itab && !s.bad);
      if (s.itab) { S.setText(itabT1, s.itab[0]); S.setText(itabT2, s.itab[1]); }
      S.setText(dataT, s.data || "");
      S.setClass(itab.firstChild, s.hiItab ? "box-accent" : "box-soft");
      S.setClass(dataR, s.hiItab ? "box-accent" : "box-soft");
      S.setText(eq, s.eq);
      S.setClass(eq, s.bad ? "t-head t-red" : s.ok ? "t-head t-accent" : "t-head");
      S.setText(note1, notes[i][0]); S.setText(note2, notes[i][1]); S.setText(note3, notes[i][2]);
      S.setClass(note1, s.bad ? "t-red" : "t-accent");
      S.setText(codeT, s.code); S.setText(codeT2, s.code2 || "");
    },
  };
});
