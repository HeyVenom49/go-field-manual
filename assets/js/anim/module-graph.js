/* Topic 17: module → packages tree; internal/ import rule; MVS picking dependency versions. */
GuideAnim.register("module-graph", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 330, "A module containing packages, the internal import rule, and minimal version selection");

  // Part A: package tree
  const tree = S.g(svg);
  const mod = S.rect(tree, 20, 20, 400, 290, "box-soft");
  S.text(tree, 34, 40, "module example.com/shop   (go.mod)", "t-small", "start");
  const pk = (x, y, w, label) => {
    const r = S.rect(tree, x, y, w, 34, "box");
    const t = S.text(tree, x + w / 2, y + 17, label, "t-small");
    return { r, t, x, y, w };
  };
  const cmd = pk(40, 60, 160, "cmd/api  (main)");
  const svc = pk(40, 120, 160, "service");
  const intl = pk(60, 176, 200, "service/internal/pricing");
  const rep = pk(240, 60, 160, "reports");
  const order = pk(240, 120, 160, "order");
  const okArrow = S.arrow(tree, 120, 156, 150, 172, "accent");
  const badArrow = S.path(tree, "M400 84 C452 110 444 196 264 193", "red", true);
  const badX = S.text(tree, 431, 128, "✗", "t-head t-red");
  const cyc1 = S.path(tree, "M200 132 C220 120 220 120 238 132", "red", true);
  const cyc2 = S.path(tree, "M238 148 C220 160 220 160 200 148", "red", true);
  const treeNote = S.text(tree, 40, 250, "", "t-accent", "start");
  const treeNote2 = S.text(tree, 40, 274, "", "t-small", "start");
  const treeNote3 = S.text(tree, 40, 294, "", "t-small", "start");

  // Part B: MVS
  const mvs = S.g(svg);
  const node = (x, y, label, cls) => {
    S.rect(mvs, x, y, 150, 34, cls || "box");
    return S.text(mvs, x + 75, y + 17, label, "t-small");
  };
  node(450, 20, "your module", "box-accent");
  node(450, 80, "requires A v1.2");
  node(450, 140, "requires B v1.1");
  S.arrow(mvs, 525, 56, 525, 76, "accent");
  S.path(mvs, "M600 37 C660 70 660 140 602 157", "accent", true);
  const aNeeds = node(450, 200, "A needs C ≥ v1.3");
  const bNeeds = node(450, 248, "B needs C ≥ v1.5");
  const pick = S.text(svg, 450, 304, "", "t-head t-accent", "start");

  const steps = [
    { caption: "A <b>module</b> is a tree of packages released together, defined by a <code>go.mod</code> file at its root. Every directory with <code>.go</code> files is one <b>package</b>, imported by <i>module path + directory</i>." },
    { caption: "<code>cmd/api</code> holds <code>package main</code>, one directory per binary. It imports domain packages like <code>order</code> and <code>service</code>. Exported (capitalized) names are visible to importers; lowercase names aren't." },
    { caption: "<code>internal/</code> is enforced by the compiler: <code>service/internal/pricing</code> can be imported only by code inside <code>service/</code> (its parent tree)." },
    { caption: "<code>reports</code> sits outside <code>service/</code>, so importing the internal package fails: <code>use of internal package … not allowed</code>. That's how you keep code private across a large repo or a public library." },
    { caption: "Imports must form a graph without cycles. If <code>service</code> imports <code>order</code> and <code>order</code> imports <code>service</code>, the build fails with <code>import cycle not allowed</code>. Fix it by moving shared types into a third package, or by defining an interface on one side." },
    { caption: "Dependencies are listed with <code>require</code> in <code>go.mod</code>, and <code>go.sum</code> records their checksums. Your module needs A and B, which both depend on C at different minimum versions." },
    { caption: "<b>Minimal Version Selection:</b> Go picks the <i>highest of the minimums</i> anyone requires, here C v1.5, never \"latest\". Builds are reproducible without a lock file, and only an explicit <code>go get</code> upgrades anything." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const showTree = i <= 4;
      S.fade(tree, !showTree);
      S.fade(mvs, i < 5);
      [cmd, svc, intl, rep, order].forEach((p) => S.setClass(p.r, "box"));
      if (i === 1) { S.setClass(cmd.r, "box-accent"); S.setClass(order.r, "box-ok"); S.setClass(svc.r, "box-ok"); }
      if (i === 2) { S.setClass(intl.r, "box-accent"); S.setClass(svc.r, "box-ok"); }
      if (i === 3) { S.setClass(intl.r, "box-accent"); S.setClass(rep.r, "box-red"); }
      if (i === 4) { S.setClass(svc.r, "box-warn"); S.setClass(order.r, "box-warn"); }
      S.show(okArrow, i === 2);
      S.show(badArrow, i === 3); S.show(badX, i === 3);
      S.show(cyc1, i === 4); S.show(cyc2, i === 4);
      const tn = [
        ["import \"example.com/shop/order\"", "package = directory, module = tree with go.mod", ""],
        ["order.New(1)  ✓     order.sum(...)  ✗", "Capitalized = exported", "lowercase = private to the package"],
        ["service → service/internal/pricing  ✓", "allowed: importer is inside service/", ""],
        ["reports → service/internal/pricing  ✗", "use of internal package … not allowed", ""],
        ["service ⇄ order", "import cycle not allowed", "fix: extract shared types, or use an interface"],
        ["", "", ""], ["", "", ""],
      ][i];
      S.setText(treeNote, tn[0]); S.setText(treeNote2, tn[1]); S.setText(treeNote3, tn[2]);
      S.setClass(treeNote, i === 3 || i === 4 ? "t-red" : "t-accent");
      S.setClass(aNeeds.previousSibling, i === 6 ? "box-soft" : "box");
      S.setClass(bNeeds.previousSibling, i === 6 ? "box-ok" : "box");
      S.setText(pick, i === 6 ? "selected: C v1.5" : "");
    },
  };
});
