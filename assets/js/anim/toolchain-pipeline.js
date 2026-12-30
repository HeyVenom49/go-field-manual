/* Topic 33: a change passes through gofmt → vet → lint → test -race → build; each stage catches a different bug. */
GuideAnim.register("toolchain-pipeline", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "A code change moving through a pipeline of five checks, each stopping a different kind of problem");

  const stages = [
    ["gofmt", "layout"],
    ["go vet", "suspicious code"],
    ["staticcheck", "bugs & dead code"],
    ["go test -race", "behavior, races"],
    ["go build", "the binary"],
  ];
  const boxes = stages.map(([name, what], k) => {
    const x = 20 + k * 132;
    const r = S.rect(svg, x, 110, 118, 56, "box");
    S.text(svg, x + 59, 133, name, "t-head");
    S.text(svg, x + 59, 153, what, "t-small");
    const a = k < stages.length - 1 ? S.arrow(svg, x + 119, 138, x + 131, 138, "") : null;
    const flag = S.text(svg, x + 59, 196, "", "t-red");
    return { r, flag, a };
  });
  const change = S.rect(svg, 20, 40, 150, 40, "box-accent");
  const changeT = S.text(svg, 95, 60, "your change", "t-small");
  const note = S.text(svg, 20, 250, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 272, "", "t-small", "start");

  const st = [
    { at: -1, flags: {}, n: ["every push runs the same checks, cheapest first", "locally (pre-commit / editor) and again in CI"] },
    { at: 0, flags: { 0: "rewritten" }, ok: [], n: ["gofmt doesn't fail, it formats", "CI fails only if `gofmt -l .` lists files"] },
    { at: 1, flags: { 1: "Printf %d / string" }, ok: [0], n: ["go vet: compiles fine, but almost certainly wrong", "format verbs, copied locks, bad struct tags"] },
    { at: 2, flags: { 2: "unused, deprecated" }, ok: [0, 1], n: ["linters go further: staticcheck, or golangci-lint running many", "unused code, ignored errors, deprecated APIs"] },
    { at: 3, flags: { 3: "DATA RACE" }, ok: [0, 1, 2], n: ["tests prove behavior; -race catches unsynchronized access", "only on code paths the tests actually run"] },
    { at: 4, flags: {}, ok: [0, 1, 2, 3, 4], n: ["all green → build the binary (often cross-compiled)", "GOOS=linux GOARCH=amd64 go build ./cmd/api"] },
  ];
  const steps = [
    { caption: "A Go team runs the same chain of checks on every change: in the editor or a pre-commit hook, then again in CI. Cheap checks go first so failures are fast." },
    { caption: "<code>gofmt</code> (or <code>goimports</code>, which also fixes imports) rewrites code into the one standard layout. Nobody argues about style. CI just fails if any file isn't formatted." },
    { caption: "<code>go vet</code> finds code that compiles but is almost certainly a bug: a <code>%d</code> verb given a string, a mutex copied by value, a malformed struct tag. <code>go test</code> runs a subset of vet automatically." },
    { caption: "Linters go further. <b>staticcheck</b> finds unused code, ignored errors, deprecated calls and many real bugs, and <b>golangci-lint</b> runs dozens of linters from one config file." },
    { caption: "Tests check behavior, and <code>-race</code> (Topic 27) catches data races, but only in the code paths the tests run." },
    { caption: "With everything green, CI builds the binary, often cross-compiled for Linux, and moves on to packaging (Docker image) and deploy." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      boxes.forEach((b, k) => {
        const flagged = s.flags[k] !== undefined;
        const ok = (s.ok || []).includes(k);
        S.setClass(b.r, flagged ? (k === 0 ? "box-warn" : "box-red") : ok ? "box-ok" : k === s.at ? "box-accent" : "box");
        S.setText(b.flag, s.flags[k] || "");
        S.setClass(b.flag, k === 0 ? "t-warn" : "t-red");
      });
      const dx = s.at < 0 ? 0 : s.at * 132 - 16;
      S.move(change, dx, 0); S.move(changeT, dx, 0);
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
