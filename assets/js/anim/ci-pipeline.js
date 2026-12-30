/* Topic 48: push → checks → build → image → canary 5% → metrics OK → 100%; a failing check stops the line. */
GuideAnim.register("ci-pipeline", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A CI/CD pipeline: a push runs formatting, vet, lint, race tests and vulnerability checks, builds an image, deploys a 5% canary, and promotes to 100% only when metrics stay healthy");

  const stages = ["push", "fmt + vet", "lint", "test -race", "vulncheck", "build image"];
  const boxes = stages.map((name, k) => {
    const x = 20 + k * 108;
    const r = S.rect(svg, x, 40, 96, 44, "box");
    S.text(svg, x + 48, 67, name, "t-small");
    if (k > 0) S.arrow(svg, x - 12, 62, x - 2, 62, "");
    return r;
  });
  const canary = S.rect(svg, 120, 140, 200, 60, "box");
  S.text(svg, 220, 165, "canary: 5% of traffic", "t-head");
  const canT = S.text(svg, 220, 186, "", "t-small");
  const full = S.rect(svg, 400, 140, 200, 60, "box");
  S.text(svg, 500, 165, "rollout: 100%", "t-head");
  const fullT = S.text(svg, 500, 186, "", "t-small");
  const down = S.arrow(svg, 610, 86, 330, 138, "accent");
  const promote = S.arrow(svg, 322, 170, 398, 170, "accent");
  const back = S.arrow(svg, 220, 202, 220, 232, "red");
  const backT = S.text(svg, 230, 228, "", "t-red", "start");
  const note = S.text(svg, 20, 272, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 294, "", "t-small", "start");

  const st = [
    { done: 1, n: ["a push or pull request starts the pipeline", "same steps every time: no \"works on my laptop\""] },
    { done: 5, n: ["fast checks first: gofmt, vet, staticcheck", "then go test -race and govulncheck; any failure stops here"] },
    { done: 3, fail: 3, n: ["a data race in a test → the line stops", "the change never reaches an image, let alone production"] },
    { done: 6, down: true, can: "new version, watching", n: ["all green → build a versioned image (Topic 46)", "deploy it to a small slice of traffic first"] },
    { done: 6, down: true, can: "error rate 0.1%, p99 280ms", promote: true, full: "all pods on new version", n: ["canary metrics match the old version → promote", "the rollout proceeds gradually; old pods drain gracefully"] },
    { done: 6, down: true, can: "error rate 4% (!)", rollback: true, n: ["or: canary errors spike → automatic rollback", "only 5% of users saw it, for a few minutes"] },
  ];
  const steps = [
    { caption: "A push or pull request triggers CI. Every change gets the same checks, in the same clean environment." },
    { caption: "Cheap checks run first and fail fast: <code>gofmt</code>, <code>go vet</code>, <code>staticcheck</code>. Then <code>go test -race</code> with a real database, and <code>govulncheck</code> for known vulnerabilities in code you actually call." },
    { caption: "If a check fails (here the race detector found a data race), the pipeline <b>stops the line</b>. Nothing is built or deployed. The author fixes it on the branch." },
    { caption: "When everything is green, CI builds a versioned image and the deploy starts with a <b>canary</b>: a small share of traffic goes to the new version while it's watched." },
    { caption: "If the canary's error rate and latency match the old version, it's <b>promoted</b> step by step to 100%. Old pods shut down gracefully (Topic 39), so no requests drop." },
    { caption: "If the canary's metrics go bad, the deploy <b>rolls back</b> automatically. Canaries and feature flags turn a bad release into a small, short incident instead of an outage." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      boxes.forEach((b, k) => S.setClass(b, s.fail === k ? "box-red" : k < s.done ? "box-ok" : "box"));
      S.show(down, !!s.down); S.show(promote, !!s.promote); S.show(back, !!s.rollback);
      S.setText(backT, s.rollback ? "roll back to the previous version" : "");
      S.setClass(canary, s.rollback ? "box-red" : s.can ? "box-accent" : "box");
      S.setText(canT, s.can || "");
      S.setClass(full, s.full ? "box-ok" : "box");
      S.setText(fullT, s.full || "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
