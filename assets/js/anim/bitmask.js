/* Topic 5: permission bit flags with |, &, &^ and ^. */
GuideAnim.register("bitmask", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 280, "Permission flags stored as bits, changed with bitwise operators");
  const names = ["Admin", "Delete", "Write", "Read"];
  const X0 = 250, W = 70;

  names.forEach((n, k) => S.text(svg, X0 + k * W + 30, 24, n, "t-small"));
  const row = (y, label) => {
    const lab = S.text(svg, 230, y + 22, label, null, "end");
    const cells = names.map((_, k) => {
      const box = S.rect(svg, X0 + k * W, y, 60, 44, "box");
      const t = S.text(svg, X0 + k * W + 30, y + 22, "0", "t-head");
      return { box, t };
    });
    return { lab, cells };
  };
  const perms = row(40, "editor");
  const mask = row(110, "mask");
  const res = row(180, "result");
  S.rect(svg, X0 - 8, 168, 4 * W + 6, 2, "box-soft", 0);
  const verdict = S.text(svg, 540, 202, "", "t-head", "start");
  const opText = S.text(svg, 20, 262, "", "t-accent", "start");

  const st = [
    { b: 0b0000, p: 0b0000, op: "var editor Perm  // zero value: no permissions" },
    { b: 0b0000, p: 0b0011, op: "editor := Read | Write", m: 0b0011, mLab: "Read|Write", r: 0b0011, rLab: "|" },
    { b: 0b0011, p: 0b0011, op: "editor & Write != 0 ?", m: 0b0010, mLab: "Write", r: 0b0010, rLab: "&", v: "≠ 0 → true" },
    { b: 0b0011, p: 0b0011, op: "editor & Delete != 0 ?", m: 0b0100, mLab: "Delete", r: 0b0000, rLab: "&", v: "= 0 → false" },
    { b: 0b0011, p: 0b0111, op: "editor |= Delete   // grant", m: 0b0100, mLab: "Delete", r: 0b0111, rLab: "|" },
    { b: 0b0111, p: 0b0101, op: "editor &^= Write   // revoke (AND NOT)", m: 0b0010, mLab: "Write", r: 0b0101, rLab: "&^" },
    { b: 0b0101, p: 0b1101, op: "editor ^= Admin    // toggle", m: 0b1000, mLab: "Admin", r: 0b1101, rLab: "^" },
  ];
  const steps = [
    { caption: "Four permissions, one byte. Each permission is one bit: <code>Read = 1 &lt;&lt; iota</code> gives 0001, 0010, 0100, 1000. A zero <code>Perm</code> has no permissions." },
    { caption: "<b>OR</b> (<code>|</code>) combines flags: a bit is 1 if it's 1 in either side. <code>Read | Write</code> = 0011." },
    { caption: "<b>AND</b> (<code>&amp;</code>) checks a flag: a bit is 1 only if it's 1 in both. 0011 &amp; 0010 = 0010, not zero, so the user can write." },
    { caption: "Same check for Delete: 0011 &amp; 0100 = 0000, so no delete permission." },
    { caption: "<code>|=</code> grants a permission without touching the others: 0011 | 0100 = 0111." },
    { caption: "<b>AND NOT</b> (<code>&amp;^</code>, called \"bit clear\") removes a flag: wherever the mask has a 1, the result gets a 0. 0111 &amp;^ 0010 = 0101. Few other languages have this as one operator." },
    { caption: "<b>XOR</b> (<code>^</code>) flips the bits in the mask: 0101 ^ 1000 = 1101. Unix file modes like <code>0o755</code> and <code>os.O_CREATE|os.O_WRONLY</code> use exactly this pattern." },
  ];
  const paint = (r, v, hi) => r.cells.forEach((c, k) => {
    const bit = (v >> (3 - k)) & 1;
    S.setText(c.t, String(bit));
    S.setClass(c.box, bit ? (hi ? "box-accent" : "box-ok") : "box");
  });
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      paint(perms, s.b, false);
      const showOps = s.m !== undefined;
      [mask, res].forEach((r) => { S.show(r.lab, showOps); r.cells.forEach((c) => { S.show(c.box, showOps); S.show(c.t, showOps); }); });
      if (showOps) {
        paint(mask, s.m, true);
        paint(res, s.r, false);
        S.setText(mask.lab, s.mLab);
        S.setText(res.lab, "editor " + s.rLab + " mask");
      }
      S.setText(verdict, s.v || "");
      S.setClass(verdict, s.v && s.v.includes("true") ? "t-head t-accent" : "t-head t-red");
      S.setText(opText, s.op);
    },
  };
});
