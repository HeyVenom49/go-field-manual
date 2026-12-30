/* Topic 2: what happens between launching a Go binary and main() running. */
GuideAnim.register("program-start", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 310, "Go program start-up order: runtime, imported packages, package variables, init functions, main");

  // runtime bar
  const rt = S.rect(svg, 20, 14, 270, 30, "box");
  S.text(svg, 155, 29, "Go runtime: memory, scheduler, GC", "t-small");

  // package boxes
  const pk = (y, name, lines) => {
    const g = S.g(svg);
    const box = S.rect(g, 40, y, 230, 62, "box");
    S.text(g, 155, y + 16, "package " + name, "t-head");
    lines.forEach((l, i) => S.text(g, 155, y + 36 + i * 15, l, "t-small"));
    return { g, box };
  };
  const reg = pk(230, "registry", ["var drivers = map{}", "func Register(...)"]);
  const pg = pk(140, "postgres", ["init() → Register(\"postgres\")"]);
  const mn = pk(56, "main", ["var config = load()", "func init() · func main()"]);

  // import arrows (main → postgres → registry, main → registry)
  S.arrow(svg, 155, 118, 155, 138);
  S.arrow(svg, 155, 202, 155, 228);
  S.path(svg, "M270 87 C320 110 320 230 272 255", "", true);
  S.text(svg, 340, 150, "imports", "t-small");

  // registration arrow
  const regArrow = S.path(svg, "M270 170 C300 185 300 225 272 240", "accent", true);

  // execution log
  S.rect(svg, 370, 14, 295, 280, "box-soft");
  S.text(svg, 517, 32, "what runs, in order", "t-head");
  const logLines = [
    "runtime starts",
    "registry: drivers = map{}",
    "postgres: init() → Register",
    "main: var config = load()",
    "main: init() #1, then #2",
    "main() runs",
    "main returns → process exits",
  ];
  const logs = logLines.map((l, i) => {
    const g = S.g(svg);
    S.rect(g, 385, 48 + i * 34, 265, 26, "box");
    S.text(g, 400, 61 + i * 34, (i + 1) + ". " + l, null, "start");
    return g;
  });

  const steps = [
    { caption: "You run <code>./orders-api</code>. Before any of your code runs, the <b>Go runtime</b> gets ready: it sets up memory, the goroutine scheduler and the garbage collector." },
    { caption: "Packages are set up <b>dependencies first</b>. <code>registry</code> doesn't import anything, so it goes first: its package-level variable <code>drivers</code> gets its value." },
    { caption: "Next <code>postgres</code>: its variables, then its <code>init()</code>. Here <code>init()</code> calls <code>registry.Register</code>. This is how database drivers plug themselves in." },
    { caption: "Now the <code>main</code> package. Its package-level variables get their values in <b>dependency order</b>: a variable that uses another one waits for it. So it isn't strictly top to bottom." },
    { caption: "Then every <code>init()</code> in <code>main</code> runs, in the order they appear in the source (files are processed in the order the compiler is given them, usually alphabetical)." },
    { caption: "Finally <code>main()</code> runs. Each package is initialized exactly once, even if it's imported by many packages." },
    { caption: "When <code>main()</code> returns, the program ends at once. Any goroutines still running are killed without warning. That's why servers wait for unfinished requests before stopping (graceful shutdown, Topic 39)." },
  ];
  return {
    svg,
    steps,
    render(i) {
      S.setClass(rt, i === 0 ? "box-accent" : "box");
      S.setClass(reg.box, i === 1 ? "box-accent" : i > 1 ? "box-ok" : "box");
      S.setClass(pg.box, i === 2 ? "box-accent" : i > 2 ? "box-ok" : "box");
      S.setClass(mn.box, i >= 3 && i <= 5 ? "box-accent" : i > 5 ? "box-ok" : "box");
      S.show(regArrow, i >= 2);
      logs.forEach((g, k) => {
        S.show(g, k <= i);
        S.setClass(g.firstChild, k === i ? "box-accent" : "box");
      });
    },
  };
});
