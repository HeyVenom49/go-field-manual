/* Topic 26: worker pool — producer → jobs channel → N workers → results → collector; close cascade. */
GuideAnim.register("worker-pool", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "A producer feeding a jobs channel, three workers pulling from it, and a results channel feeding a collector");

  const prod = S.rect(svg, 10, 110, 100, 56, "box");
  S.text(svg, 60, 132, "producer", "t-small");
  const prodT = S.text(svg, 60, 150, "", "t-small");

  const jobsBox = S.rect(svg, 140, 104, 120, 68, "box-soft");
  S.text(svg, 200, 96, "jobs", "t-small");
  const jobsT = S.text(svg, 200, 142, "", "t-small");

  const workers = [0, 1, 2].map((k) => {
    const y = 40 + k * 76;
    const r = S.rect(svg, 300, y, 120, 52, "box");
    S.text(svg, 360, y + 20, "worker " + (k + 1), "t-small");
    const t = S.text(svg, 360, y + 38, "", "t-small");
    const a1 = S.arrow(svg, 262, 138, 298, y + 26, "");
    const a2 = S.arrow(svg, 422, y + 26, 458, 138, "");
    return { r, t, a1, a2 };
  });

  const resBox = S.rect(svg, 460, 104, 100, 68, "box-soft");
  S.text(svg, 510, 96, "results", "t-small");
  const resT = S.text(svg, 510, 142, "", "t-small");
  const coll = S.rect(svg, 580, 104, 90, 68, "box");
  S.text(svg, 625, 126, "collector", "t-small");
  const collT = S.text(svg, 625, 148, "", "t-small");
  S.arrow(svg, 112, 138, 138, 138, "");
  S.arrow(svg, 562, 138, 578, 138, "");

  const note = S.text(svg, 10, 268, "", "t-accent", "start");
  const note2 = S.text(svg, 10, 290, "", "t-small", "start");

  const st = [
    { prod: "7 images", jobs: "", w: ["idle", "idle", "idle"], res: "", coll: "0 / 7", n: ["start N workers first", "each runs: for job := range jobs { … }"] },
    { prod: "sending…", jobs: "img 1 2 3", w: ["img 1", "img 2", "img 3"], busy: [1, 1, 1], res: "", coll: "0 / 7", n: ["each job goes to exactly ONE free worker", "at most 3 resizes at a time, however many images"] },
    { prod: "sending…", jobs: "img 4 5", w: ["img 4", "img 2", "img 5"], busy: [1, 1, 1], res: "t1 t3", coll: "2 / 7", n: ["finished workers immediately pull the next job", "results arrive in completion order, not input order"] },
    { prod: "close(jobs)", closed: "jobs", jobs: "", w: ["img 7", "done", "img 6"], busy: [1, 0, 1], res: "t2 t4 t5", coll: "5 / 7", n: ["producer closes jobs when it has sent everything", "each worker's range loop ends after the queue drains"] },
    { prod: "done", closed: "both", jobs: "", w: ["exited", "exited", "exited"], res: "", coll: "7 / 7 ✓", n: ["wg.Wait() then close(results)", "the collector's range ends; results reordered by index"] },
  ];
  const steps = [
    { caption: "A <b>worker pool</b> starts a fixed number of goroutines that all <code>range</code> over one <code>jobs</code> channel. That number caps concurrency: CPU, DB connections or partner API limits." },
    { caption: "The producer sends jobs. Each value is received by exactly one worker, so the channel load-balances automatically: whoever is free takes the next job." },
    { caption: "Workers send results to a <code>results</code> channel as they finish. Completion order is unpredictable, so carry an index in the job if you need input order back." },
    { caption: "When all jobs are sent, the producer runs <code>close(jobs)</code>. Workers finish their current job, find the channel drained and closed, and their loops exit." },
    { caption: "A separate goroutine runs <code>wg.Wait()</code> and then <code>close(results)</code>, which ends the collector's loop. This <b>close cascade</b> is what lets every goroutine exit: no leaks." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(prodT, s.prod); S.setText(collT, s.coll);
      S.setText(jobsT, s.closed ? "closed" : s.jobs);
      S.setText(resT, s.closed === "both" ? "closed" : s.res);
      S.setClass(jobsBox, s.closed ? "box-red" : s.jobs ? "box-accent" : "box-soft");
      S.setClass(resBox, s.closed === "both" ? "box-red" : s.res ? "box-accent" : "box-soft");
      S.setClass(coll, i === 4 ? "box-ok" : "box");
      workers.forEach((w, k) => {
        S.setText(w.t, s.w[k]);
        const busy = s.busy && s.busy[k];
        S.setClass(w.r, busy ? "box-accent" : s.w[k] === "exited" ? "box-soft" : "box");
        S.show(w.a1, !!busy); S.show(w.a2, !!busy && i >= 2);
      });
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
