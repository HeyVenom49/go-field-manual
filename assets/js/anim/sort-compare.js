/* Topic 60: a multi-key comparator with cmp.Or tries each key in turn; the first non-zero result decides. */
GuideAnim.register("sort-compare", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "slices.SortFunc calls a compare function on pairs of players. cmp.Or tries the keys in order: score, then join order, then name. The first comparison that isn't zero decides which player comes first");

  const lines = [
    "slices.SortFunc(players, func(a, b Player) int {",
    "    return cmp.Or(",
    "        cmp.Compare(b.Score, a.Score),       // 1. score, high first",
    "        cmp.Compare(a.JoinedAt, b.JoinedAt), // 2. joined earlier",
    "        cmp.Compare(a.Name, b.Name),         // 3. name A-Z",
    "    )",
    "})",
  ];
  const code = lines.map((l, k) => S.text(svg, 20, 24 + k * 18, l, "t-small", "start"));

  const card = (x, label) => {
    const r = S.rect(svg, x, 150, 200, 74, "box");
    const t1 = S.text(svg, x + 100, 172, "", "t-head");
    const t2 = S.text(svg, x + 100, 194, "", "t-small");
    const t3 = S.text(svg, x + 100, 212, "", "t-small");
    S.text(svg, x + 100, 142, label, "t-small");
    return { r, t1, t2, t3 };
  };
  const A = card(40, "a"), B = card(300, "b");
  const verdict = S.text(svg, 600, 190, "", "t-head");
  const result = S.text(svg, 20, 254, "", "t-accent", "start");
  const note = S.text(svg, 20, 290, "", "t-small", "start");

  const P = { ravi: ["ravi", 90, 3], zoe: ["zoe", 90, 1], ben: ["ben", 90, 3], asha: ["asha", 120, 5] };
  // [a, b, active code line, result text, verdict, note]
  const st = [
    ["ravi", "zoe", -1, "", "", "the sort repeatedly asks: should a come before b? (negative = yes, positive = no, 0 = tie)"],
    ["ravi", "zoe", 2, "key 1: Compare(90, 90) = 0  (a tie: try the next key)", "0", "cmp.Or skips results that are zero"],
    ["ravi", "zoe", 3, "key 2: Compare(3, 1) = +1  (a joined later: a goes after b)", "+1", "the first non-zero result is returned; key 3 is never checked"],
    ["ravi", "zoe", -1, "zoe comes before ravi", "+1", "same score, but zoe joined earlier"],
    ["ben", "ravi", 4, "keys 1 and 2 tie; key 3: Compare(\"ben\", \"ravi\") = -1", "-1", "the last key breaks the remaining ties, so the order is fully determined"],
    ["asha", "zoe", 2, "key 1: Compare(90, 120) = -1  (b, a swapped: high scores first)", "-1", "for descending order, compare b to a instead of a to b"],
    ["", "", -1, "result: li 150, asha 120, zoe 90, ben 90, ravi 90, omar 10", "", "a deterministic order: two runs, two machines, same leaderboard"],
  ];
  const steps = [
    { caption: "<code>slices.SortFunc</code> sorts by calling your function on pairs of elements. It returns a negative number if <code>a</code> comes first, positive if <code>b</code> does, and 0 for a tie." },
    { caption: "<code>cmp.Or</code> tries its arguments in order. Key 1 compares scores: 90 vs 90 is a tie, <code>0</code>, so it moves on." },
    { caption: "Key 2 compares join order: ravi joined at 3, zoe at 1, giving <code>+1</code>. <code>cmp.Or</code> returns the first non-zero value, so ravi goes after zoe. Key 3 isn't evaluated." },
    { caption: "So zoe ranks above ravi: same score, joined earlier." },
    { caption: "ben and ravi tie on score <em>and</em> join order. Key 3, the name, decides: <code>\"ben\" &lt; \"ravi\"</code>." },
    { caption: "Scores are compared as <code>Compare(b.Score, a.Score)</code>, with the arguments swapped, so higher scores come first. That's how you sort descending on one key while other keys stay ascending." },
    { caption: "With enough keys to break every tie, the order is <b>deterministic</b>: the leaderboard looks the same on every request and in every test." },
  ];
  const fill = (c, name) => {
    const p = P[name];
    S.show(c.r, !!p);
    S.setText(c.t1, p ? p[0] : "");
    S.setText(c.t2, p ? `Score ${p[1]}` : "");
    S.setText(c.t3, p ? `JoinedAt ${p[2]}` : "");
  };
  return {
    svg,
    steps,
    render(i) {
      const [a, b, line, r, v, n] = st[i];
      fill(A, a); fill(B, b);
      code.forEach((t, k) => S.setClass(t, k === line ? "t-accent" : "t-small"));
      S.setText(result, r);
      S.setText(verdict, v);
      S.setClass(verdict, v === "0" ? "t-warn" : "t-head");
      S.setText(note, n);
    },
  };
});
