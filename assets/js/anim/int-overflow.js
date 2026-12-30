/* Topic 4: an int8 wrapping from 127 to -128 (two's complement), then float64 rounding vs integer cents. */
GuideAnim.register("int-overflow", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "An 8-bit integer overflowing, then floating point rounding compared with integer cents");

  const weights = [-128, 64, 32, 16, 8, 4, 2, 1];
  const title = S.text(svg, 250, 20, "var counter int8", "t-head");
  const weightLabels = [];
  const cells = weights.map((w, k) => {
    const x = 30 + k * 56;
    weightLabels.push(S.text(svg, x + 24, 44, String(w), "t-small" + (k === 0 ? " t-red" : "")));
    const box = S.rect(svg, x, 54, 48, 48, "box");
    const t = S.text(svg, x + 24, 78, "0", "t-head");
    return { box, t };
  });
  const signLabel = S.text(svg, 54, 118, "sign bit", "t-small t-red");
  const valueBox = S.rect(svg, 500, 54, 160, 48, "box-accent");
  const valueT = S.text(svg, 580, 78, "125", "t-head");
  S.text(svg, 580, 118, "decimal value", "t-small");

  // float panel
  const fl = S.g(svg);
  S.rect(fl, 30, 145, 300, 140, "box-warn");
  S.text(fl, 180, 163, "float64: 0.1 in binary", "t-head t-warn");
  S.text(fl, 180, 188, "0.0001100110011001100…", null);
  S.text(fl, 180, 208, "repeats forever, so it's rounded", "t-small");
  const flSum = S.text(fl, 180, 238, "0.1 + 0.2 = 0.30000000000000004", "t-small t-red");
  const flDrift = S.text(fl, 180, 262, "1000 × 0.10 = 99.9999999999986", "t-small t-red");

  const ct = S.g(svg);
  S.rect(ct, 350, 145, 310, 140, "box-ok");
  S.text(ct, 505, 163, "int64 cents: exact", "t-head");
  S.text(ct, 505, 188, "10 + 20 = 30 cents", null);
  S.text(ct, 505, 214, "1000 × 10 = 10000 cents", null);
  S.text(ct, 505, 240, "print as 100.00", "t-small");
  S.text(ct, 505, 262, "(or use a decimal library)", "t-small");

  const bits = (v, width) => {
    const u = ((v % 256) + 256) % 256;
    return Array.from({ length: width }, (_, k) => (u >> (width - 1 - k)) & 1);
  };
  const states = [
    { v: 125, label: "var counter int8", show: "125" },
    { v: 126, label: "counter++", show: "126" },
    { v: 127, label: "counter++  (max int8)", show: "127" },
    { v: -128, label: "counter++  overflow!", show: "-128" },
    { v: 255, label: "var stock uint8 = 0; stock--", show: "255", unsigned: true },
  ];
  const steps = [
    { caption: "An <code>int8</code> has 8 bits. The leftmost bit is the <b>sign bit</b>: it counts as −128. The value is the sum of the 1 bits: 64+32+16+8+4+1 = 125." },
    { caption: "<code>counter++</code> → 126. Just binary addition." },
    { caption: "127 is the maximum: every bit except the sign bit is 1." },
    { caption: "Add 1 more: the carry moves all the way into the sign bit, so the bits now read −128 + 0 = <b>−128</b>. Go does <b>not</b> stop with an error when a number gets too big. It quietly wraps around (this way of storing numbers is called two's complement)." },
    { caption: "Unsigned types wrap the other way. A <code>uint8</code> at 0 minus 1 becomes 255. A <code>uint</code> stock counter that goes \"below zero\" turns into a huge number." },
    { caption: "Floating point has a different problem. <code>float64</code> stores numbers in binary, and 0.1 is a repeating fraction in binary (like 1/3 in decimal), so it's stored slightly rounded." },
    { caption: "Those tiny errors show up: <code>0.1 + 0.2 != 0.3</code>, and adding 10 cents a thousand times drifts. Never compare floats with <code>==</code>, and never store money in floats." },
    { caption: "For money, count whole <b>minor units</b> (paise or cents) in an <code>int64</code>. Integer math is exact. Format to rupees or dollars only when displaying." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const st = states[Math.min(i, 4)];
      const b = bits(st.v, 8);
      S.setText(title, st.label);
      cells.forEach((c, k) => {
        S.setText(c.t, String(b[k]));
        const hot = i === 3 && k === 0;
        S.setClass(c.box, hot ? "box-red" : b[k] ? "box-accent" : "box");
      });
      S.setText(valueT, st.show);
      S.setClass(valueBox, i === 3 || i === 4 ? "box-red" : "box-accent");
      S.setText(weightLabels[0], st.unsigned ? "128" : "-128");
      S.setText(signLabel, st.unsigned ? "no sign bit" : "sign bit");
      S.show(fl, i >= 5);
      S.show(flSum, i >= 6);
      S.show(flDrift, i >= 6);
      S.show(ct, i >= 7);
      cells.forEach((c) => S.fade(c.box, i >= 5));
    },
  };
});
