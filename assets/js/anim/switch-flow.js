/* Topic 6: how a switch picks one case (no fall-through), and why a range value is a copy. */
GuideAnim.register("switch-flow", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "A switch evaluating cases top to bottom, then a range loop copying elements");

  // ---- scene 1: switch ----
  const sw = S.g(svg);
  S.text(sw, 20, 20, "classify(429)", "t-head", "start");
  const lines = [
    "switch {",
    "case status >= 500:",
    "    return \"server error\"",
    "case status == 429:",
    "    return \"rate limited\"",
    "case status >= 400:",
    "    return \"client error\"",
    "default:",
    "    return \"unexpected\"",
    "}",
  ];
  const lineEls = lines.map((l, k) => {
    const g = S.g(sw);
    const hl = S.rect(g, 30, 34 + k * 25, 300, 22, "box-soft", 2);
    S.text(g, 40, 45 + k * 25, l, null, "start");
    return { g, hl };
  });
  const verdict = S.text(sw, 360, 120, "", "t-head", "start");
  const note = S.text(sw, 360, 145, "", "t-small", "start");
  const note2 = S.text(sw, 360, 165, "", "t-small", "start");

  // ---- scene 2: range copy ----
  const rc = S.g(svg);
  S.text(rc, 20, 20, "for _, o := range orders { o.Status = \"shipped\" }", "t-head", "start");
  S.text(rc, 20, 60, "orders (slice)", "t-small", "start");
  const slots = [0, 1, 2].map((k) => {
    const g = S.g(rc);
    const box = S.rect(g, 120 + k * 170, 40, 150, 50, "box");
    S.text(g, 195 + k * 170, 56, "Order " + (k + 1), "t-small");
    const t = S.text(g, 195 + k * 170, 76, "pending");
    return { box, t };
  });
  S.text(rc, 20, 175, "o (loop var)", "t-small", "start");
  const copyG = S.g(rc);
  const copyBox = S.rect(copyG, 120, 150, 150, 50, "box-warn");
  const copyLab = S.text(copyG, 195, 166, "copy of Order 1", "t-small");
  const copyT = S.text(copyG, 195, 186, "pending");
  const copyArrow = S.arrow(rc, 195, 92, 195, 146, "");
  const rcNote = S.text(rc, 20, 240, "", null, "start");
  const rcNote2 = S.text(rc, 20, 264, "", "t-small t-accent", "start");

  const steps = [
    { caption: "A <code>switch</code> with no tag tests each <code>case</code> condition from top to bottom. We call <code>classify(429)</code>." },
    { caption: "<code>429 &gt;= 500</code> is false, so move on." },
    { caption: "<code>429 == 429</code> is true. This case's body runs." },
    { caption: "After the body, the switch <b>ends</b>. Go has no implicit fall-through and no <code>break</code> needed. The later cases are never checked, even though <code>429 &gt;= 400</code> is also true, so order your cases from most to least specific." },
    { caption: "Writing <code>fallthrough</code> at the end of a case runs the <em>next</em> case's body without checking its condition. It's rare in real code." },
    { caption: "Scene two: a <code>range</code> loop over a slice of structs. On each iteration Go <b>copies</b> the element into the loop variable <code>o</code>." },
    { caption: "<code>o.Status = \"shipped\"</code> changes the copy. The slice still says <code>pending</code>. This is a very common bug when \"updating\" items in a loop." },
    { caption: "The fix: index into the slice, <code>orders[i].Status = \"shipped\"</code>, which writes to the real element. (Or loop over a slice of pointers, <code>[]*Order</code>.)" },
  ];
  return {
    svg,
    steps,
    render(i) {
      const scene1 = i <= 4;
      S.show(sw, scene1);
      S.show(rc, !scene1);
      lineEls.forEach((l, k) => {
        let cls = "box-soft";
        if (i === 1 && k === 1) cls = "box-red";
        if (i >= 2 && k === 3) cls = "box-ok";
        if (i >= 3 && k === 4) cls = "box-accent";
        if (i === 4 && (k === 5 || k === 6)) cls = "box-warn";
        if (i === 0 && k === 0) cls = "box-accent";
        S.setClass(l.hl, cls);
        S.fade(l.g, i === 3 && k > 4);
      });
      S.setText(verdict, i >= 3 ? "→ \"rate limited\"" : "");
      S.setClass(verdict, "t-head t-accent");
      S.setText(note, i === 3 ? "later cases are skipped:" : i === 4 ? "with fallthrough after line 5," : "");
      S.setText(note2, i === 3 ? "no fall-through, no break needed" : i === 4 ? "the next body runs unchecked" : "");

      // scene 2
      slots.forEach((s, k) => {
        const shipped = i === 7;
        S.setText(s.t, shipped ? "shipped" : "pending");
        S.setClass(s.box, shipped ? "box-ok" : k === 0 && i >= 5 ? "box-accent" : "box");
      });
      S.show(copyG, i === 5 || i === 6);
      S.show(copyArrow, i === 5 || i === 6);
      S.setText(copyT, i === 6 ? "shipped" : "pending");
      S.setClass(copyBox, i === 6 ? "box-red" : "box-warn");
      S.setText(copyLab, "copy of Order 1");
      S.setText(rcNote, i === 6 ? "orders[0].Status is still \"pending\"" : i === 7 ? "for i := range orders { orders[i].Status = \"shipped\" }" : "");
      S.setText(rcNote2, i === 7 ? "writes go straight into the slice's backing array" : "");
    },
  };
});
