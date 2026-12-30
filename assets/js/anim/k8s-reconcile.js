/* Topic 52: the reconcile loop: desired state (spec) vs actual pods; the controller observes, diffs, acts; a crash is healed. */
GuideAnim.register("k8s-reconcile", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A Kubernetes controller's reconcile loop: it compares the desired state, three replicas of version 2, with the actual pods, creates or removes pods one step at a time, and heals a crashed pod the same way");

  const spec = S.rect(svg, 20, 30, 170, 96, "box-accent");
  S.text(svg, 105, 54, "desired (spec)", "t-head");
  const specT1 = S.text(svg, 105, 80, "", "t-small");
  const specT2 = S.text(svg, 105, 102, "", "t-small");

  const ctl = S.rect(svg, 250, 30, 170, 96, "box");
  S.text(svg, 335, 54, "controller", "t-head");
  const ctlT1 = S.text(svg, 335, 80, "", "t-small");
  const ctlT2 = S.text(svg, 335, 102, "", "t-small");
  S.arrow(svg, 192, 78, 248, 78, "");
  const actArrow = S.arrow(svg, 335, 128, 335, 168, "accent");

  S.rect(svg, 20, 170, 640, 76, "box-soft");
  S.text(svg, 30, 188, "actual (pods in the cluster)", "t-small", "start");
  const pods = [0, 1, 2, 3].map((k) => {
    const r = S.rect(svg, 40 + k * 150, 198, 130, 38, "box");
    const t = S.text(svg, 105 + k * 150, 222, "", "t-small");
    return { r, t };
  });
  const loopT = S.text(svg, 560, 80, "", "t-small");

  const note = S.text(svg, 20, 276, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 298, "", "t-small", "start");

  const st = [
    { spec: ["replicas: 3", "image: v1"], ctl: ["observe", "3 wanted, 0 exist"], act: true, pods: [["v1 starting", "box"], ["v1 starting", "box"], ["v1 starting", "box"], null], n: ["you declare what you want; you don't run commands", "the controller sees 0 of 3 and creates pods"] },
    { spec: ["replicas: 3", "image: v1"], ctl: ["observe", "in sync: nothing to do"], pods: [["v1 ready", "box-ok"], ["v1 ready", "box-ok"], ["v1 ready", "box-ok"], null], n: ["readiness probes pass: pods receive traffic", "running reconcile again changes nothing (idempotent)"] },
    { spec: ["replicas: 3", "image: v2"], ctl: ["diff: image changed", "surge 1 new pod"], act: true, specHot: true, pods: [["v1 ready", "box-ok"], ["v1 ready", "box-ok"], ["v1 ready", "box-ok"], ["v2 starting", "box-accent"]], n: ["kubectl set image: only the desired state changes", "maxSurge 1: one extra v2 pod starts first"] },
    { spec: ["replicas: 3", "image: v2"], ctl: ["v2 ready → remove", "one old pod"], act: true, pods: [null, ["v1 ready", "box-ok"], ["v1 ready", "box-ok"], ["v2 ready", "box-ok"]], n: ["only when the new pod is ready does an old one go", "maxUnavailable 0: ready capacity never drops below 3"] },
    { spec: ["replicas: 3", "image: v2"], ctl: ["repeat until", "actual = desired"], pods: [["v2 ready", "box-ok"], ["v2 ready", "box-ok"], null, ["v2 ready", "box-ok"]], n: ["step by step, the loop converges", "this is a rolling update: no big-bang, no downtime"] },
    { spec: ["replicas: 3", "image: v2"], ctl: ["observe: 2 of 3", "create a replacement"], act: true, crash: true, pods: [["v2 ready", "box-ok"], ["CRASHED", "box-red"], null, ["v2 starting", "box-accent"]], n: ["a pod is OOM-killed: nobody needs to notice", "same loop, same logic: actual ≠ desired → fix it"] },
  ];
  const steps = [
    { caption: "You give Kubernetes a <b>desired state</b> (3 replicas of image v1). A controller <b>observes</b> the actual state, finds 0 pods, and creates 3." },
    { caption: "When the actual state matches the spec, reconciling does nothing. Controllers are <b>idempotent</b>, so running the loop often is safe." },
    { caption: "Changing the image only edits the desired state. The Deployment controller notices the <b>difference</b> and, with <code>maxSurge: 1</code>, starts one v2 pod." },
    { caption: "Once the v2 pod's <b>readiness probe</b> passes, the controller removes one v1 pod. Ready capacity never goes below 3 (<code>maxUnavailable: 0</code>)." },
    { caption: "The loop repeats until actual equals desired. That's a rolling update: many small corrective steps instead of one big command." },
    { caption: "A pod crashes. Nobody runs a command: the controller sees 2 of 3 and creates a replacement. This <b>level-triggered</b> design (act on the current state, not on events) is what makes Kubernetes self-healing." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(specT1, s.spec[0]); S.setText(specT2, s.spec[1]);
      S.setClass(spec, s.specHot ? "box-warn" : "box-accent");
      S.setText(ctlT1, s.ctl[0]); S.setText(ctlT2, s.ctl[1]);
      S.setClass(ctl, s.act ? "box-accent" : "box-ok");
      S.show(actArrow, !!s.act);
      S.setText(loopT, "↻ loop forever");
      pods.forEach((p, k) => {
        const d = s.pods[k];
        S.show(p.r, !!d); S.show(p.t, !!d);
        if (d) { S.setText(p.t, d[0]); S.setClass(p.r, d[1]); }
      });
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
