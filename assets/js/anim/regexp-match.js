/* Topic 59: how FindStringSubmatch matches ORD-(\d{4})-(\d+) and fills capture groups. */
GuideAnim.register("regexp-match", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "The pattern ORD-(\\d{4})-(\\d+) is matched against the text 'Refund ORD-2026-0042 now'. Each piece of the pattern matches part of the text; the parenthesized groups are captured, so FindStringSubmatch returns the whole match and each group");

  S.text(svg, 20, 30, "pattern", "t-small", "start");
  const pat = ["ORD-", "(\\d{4})", "-", "(\\d+)"];
  const pw = [70, 90, 30, 74];
  const pBoxes = [];
  let x = 100;
  pat.forEach((p, k) => { pBoxes.push(S.rect(svg, x, 12, pw[k], 30, "box")); S.text(svg, x + pw[k] / 2, 32, p, "t-small"); x += pw[k] + 6; });

  S.text(svg, 20, 92, "text", "t-small", "start");
  const text = "Refund ORD-2026-0042 now";
  const cw = 22, tx = 100;
  const cBoxes = [];
  [...text].forEach((c, k) => {
    cBoxes.push(S.rect(svg, tx + k * cw, 72, cw - 2, 30, "box", 2));
    S.text(svg, tx + k * cw + (cw - 2) / 2, 92, c === " " ? "·" : c, "t-small");
  });

  const g = [S.text(svg, 100, 150, "", "t-head", "start"), S.text(svg, 100, 176, "", "t-head", "start"), S.text(svg, 100, 202, "", "t-head", "start")];
  const res = S.text(svg, 20, 244, "", "t-accent", "start");
  const note = S.text(svg, 20, 282, "", "t-small", "start");
  const note2 = S.text(svg, 20, 302, "", "t-small", "start");

  // ranges are [start, end) indexes into text
  const R = { ord: [7, 11], g1: [11, 15], dash: [15, 16], g2: [16, 20] };
  const st = [
    { p: -1, hi: [], g: [], res: "", n: ["the regexp engine looks for the leftmost place the whole pattern matches", ""] },
    { p: 0, hi: [R.ord], g: [], res: "", n: ["no match at 'R', 'e', 'f'... the first match of ORD- starts at index 7", "literal characters must match exactly"] },
    { p: 1, hi: [R.ord, R.g1], g: ["group 1: \"2026\""], res: "", n: ["\\d{4} means exactly four digits; the parentheses capture them", ""] },
    { p: 2, hi: [R.ord, R.g1, R.dash], g: ["group 1: \"2026\""], res: "", n: ["a literal dash", ""] },
    { p: 3, hi: [R.ord, R.g1, R.dash, R.g2], g: ["group 1: \"2026\"", "group 2: \"0042\""], res: "", n: ["\\d+ means one or more digits, as many as possible", "it stops at the space: not a digit"] },
    { p: -2, hi: [R.ord, R.g1, R.dash, R.g2], g: ['m[0] = "ORD-2026-0042"  (whole match)', 'm[1] = "2026"', 'm[2] = "0042"'], res: "re.FindStringSubmatch(text)", n: ["the result is a slice: the whole match first, then each group in order", "nil means no match: check before indexing"] },
    { p: -2, hi: [R.ord, R.g1, R.dash, R.g2], g: ['ReplaceAllString(text, "ORD-****-$2")', '"Refund ORD-****-0042 now"'], res: "", n: ["$2 in the replacement means 'whatever group 2 matched'", "use ${name} with named groups (?P<name>...)"] },
    { p: -1, hi: [], g: ["RE2: no backreferences, no lookaround", "in exchange: time grows linearly with input size"], res: "safe to run on user input", n: ["backtracking engines (PCRE, JavaScript) can take exponential time on patterns like (a+)+$", "Go's engine can't: a hostile string can't hang your server (ReDoS)"] },
  ];
  const steps = [
    { caption: "A regular expression describes a pattern. The engine searches the text for the <b>leftmost</b> place the whole pattern matches." },
    { caption: "Literal characters match themselves. <code>ORD-</code> first matches at index 7." },
    { caption: "<code>\\d{4}</code> matches exactly four digits. The parentheses make it <b>capture group 1</b>: <code>\"2026\"</code>." },
    { caption: "A literal <code>-</code>." },
    { caption: "<code>\\d+</code> matches one or more digits, as many as it can, and stops at the space. That's <b>group 2</b>: <code>\"0042\"</code>." },
    { caption: "<code>FindStringSubmatch</code> returns <code>[]string{whole, group1, group2}</code>, or <code>nil</code> when there's no match." },
    { caption: "Replacements can refer to groups: <code>$2</code> (or <code>${name}</code> for named groups) inserts what that group matched." },
    { caption: "Go uses <b>RE2</b>: no backreferences or lookaround, but matching time is <b>linear</b> in the input, so no input can make a regexp hang. That's why it's safe for user-supplied text." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      pBoxes.forEach((b, k) => S.setClass(b, k === s.p ? "box-accent" : s.p === -2 || k < s.p ? "box-ok" : "box"));
      cBoxes.forEach((b, k) => {
        const inR = s.hi.findIndex(([a, z]) => k >= a && k < z);
        const last = s.hi.length - 1;
        S.setClass(b, inR < 0 ? "box" : inR === last && s.p >= 0 ? "box-accent" : inR === 1 || inR === 3 ? "box-warn" : "box-ok");
      });
      g.forEach((t, k) => S.setText(t, s.g[k] || ""));
      S.setText(res, s.res);
      S.setText(note, s.n[0]);
      S.setText(note2, s.n[1]);
    },
  };
});
