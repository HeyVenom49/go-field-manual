/* Topic 1: from source files to one static binary, compared with shipping a Node app. */
GuideAnim.register("go-toolchain", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "How go build turns source code into a single binary");

  // Source files
  const src = S.g(svg);
  S.text(src, 70, 22, "your project", "t-head");
  ["main.go", "orders.go", "go.mod"].forEach((f, i) => {
    S.rect(src, 20, 40 + i * 38, 100, 28, i === 2 ? "box-soft" : "box");
    S.text(src, 70, 54 + i * 38, f);
  });

  // go build arrow
  const build = S.g(svg);
  S.arrow(build, 128, 92, 178, 92, "accent");
  S.text(build, 153, 78, "go build", "t-small t-accent");

  // Compiler pipeline
  const stages = ["parse", "type-check", "optimize (SSA)", "machine code"];
  const comp = S.g(svg);
  S.rect(comp, 185, 30, 170, 170, "box-soft");
  S.text(comp, 270, 46, "compiler", "t-head");
  const stageEls = stages.map((st, i) => {
    const g = S.g(comp);
    S.rect(g, 200, 62 + i * 33, 140, 24, "box");
    S.text(g, 270, 74 + i * 33, st, "t-small");
    return g;
  });

  // Linker + runtime
  const link = S.g(svg);
  S.arrow(link, 355, 115, 395, 115);
  S.rect(link, 400, 70, 110, 90, "box");
  S.text(link, 455, 90, "linker", "t-head");
  S.text(link, 455, 112, "+ Go runtime", "t-small");
  S.text(link, 455, 128, "GC, scheduler", "t-small");
  S.text(link, 455, 144, "+ std library", "t-small");

  // Binary
  const bin = S.g(svg);
  S.arrow(bin, 510, 115, 545, 115, "accent");
  S.rect(bin, 550, 80, 115, 70, "box-accent");
  S.text(bin, 607, 104, "orders-api", "t-head");
  S.text(bin, 607, 126, "one file, ~8 MB", "t-small");

  // Deploy target
  const deploy = S.g(svg);
  S.arrow(deploy, 607, 150, 607, 200, "accent");
  S.rect(deploy, 535, 205, 145, 70, "box-ok");
  S.text(deploy, 607, 225, "Linux server", "t-head");
  S.text(deploy, 607, 245, "no Go install needed", "t-small");
  S.text(deploy, 607, 261, "just ./orders-api", "t-small");

  // Node comparison
  const node = S.g(svg);
  S.rect(node, 10, 210, 370, 70, "box-warn");
  S.text(node, 195, 228, "Shipping a Node.js app instead", "t-head t-warn");
  S.text(node, 195, 248, "needs: node runtime + node_modules + your .js files", "t-small");
  S.text(node, 195, 264, "and the server must have the right Node version", "t-small");

  const steps = [
    { caption: "A Go project is plain text files: your <code>.go</code> source and a <code>go.mod</code> that names the module and lists dependencies." },
    { caption: "You run <code>go build</code>. The Go toolchain compiles everything ahead of time. Nothing is interpreted when the program runs." },
    { caption: "The compiler parses the code and <b>type-checks</b> it. Type errors stop the build here, long before a user ever hits the bug." },
    { caption: "It improves the code to make it faster, then writes machine code for the chosen operating system and processor." },
    { caption: "The linker packs your code, the parts of the standard library you use, and the <b>Go runtime</b> (the garbage collector and the goroutine scheduler) into one file." },
    { caption: "The result is a single file with everything inside. Nothing else needs to be installed to run it." },
    { caption: "Copy that one file to a Linux server, or into a tiny container image, and run it. Use <code>GOOS=linux go build</code> to build it from a Mac." },
    { caption: "Compare with Node.js: the server needs the runtime, <code>node_modules</code>, and a matching Node version. This simple deployment story is one reason so many backends and cloud tools (Docker, Kubernetes) are written in Go." },
  ];
  const parts = [src, build, comp, link, bin, deploy, node];
  return {
    svg,
    steps,
    render(i) {
      S.show(src, true);
      S.show(build, i >= 1);
      S.show(comp, i >= 2);
      stageEls.forEach((g, k) => {
        S.show(g, i >= 2 && (k < 2 || i >= 3));
        S.setClass(g.firstChild, (i === 2 && k < 2) || (i === 3 && k >= 2) ? "box-accent" : "box");
      });
      S.show(link, i >= 4);
      S.show(bin, i >= 5);
      S.show(deploy, i >= 6);
      S.show(node, i >= 7);
      parts.forEach((p) => S.fade(p, false));
    },
  };
});
