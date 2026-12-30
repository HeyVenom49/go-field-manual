/* Topic 31: table-driven test rows run as subtests through one function; a failure; a fake dependency. */
GuideAnim.register("test-table", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A table of test cases on the left, the function under test in the middle, and pass or fail results on the right");

  const head = S.text(svg, 130, 22, "tests := []struct{…}", "t-head");
  const rows = [
    ["regular, no coupon", "500 → 500"],
    ["gold gets 10% off", "500 → 450"],
    ["coupon after tier", "500 → 350"],
    ["never below zero", "50 → 0"],
  ].map(([name, io], k) => {
    const y = 40 + k * 50;
    const r = S.rect(svg, 20, y, 220, 40, "box");
    const t1 = S.text(svg, 130, y + 15, name, "t-small");
    const t2 = S.text(svg, 130, y + 31, io, "t-small");
    const res = S.rect(svg, 500, y, 160, 40, "box-soft");
    const resT = S.text(svg, 580, y + 20, "", "t-small");
    const a1 = S.arrow(svg, 242, y + 20, 298, 140, "accent");
    const a2 = S.arrow(svg, 422, 140, 498, y + 20, "accent");
    return { r, t1, t2, res, resT, a1, a2, name };
  });
  const fn = S.rect(svg, 288, 110, 144, 60, "box-accent");
  const fnT = S.text(svg, 360, 134, "Price()", "t-head");
  const fnT2 = S.text(svg, 360, 154, "", "t-small");
  const dep = S.rect(svg, 300, 200, 120, 40, "box-warn");
  const depT = S.text(svg, 360, 220, "", "t-small");
  const depA = S.arrow(svg, 360, 172, 360, 198, "");
  const note = S.text(svg, 20, 280, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 302, "", "t-small", "start");

  const st = [
    { run: -1, res: [], n: ["one table, one loop, many cases", "adding a case is one line, not a new test function"] },
    { run: 0, res: ["PASS"], n: ["t.Run(tt.name, …) makes each row a subtest", "named in output: TestPrice/regular,_no_coupon"] },
    { run: 1, res: ["PASS", "PASS"], n: ["rows run in order through the same code", ""] },
    { run: 2, res: ["PASS", "PASS", "FAIL"], fail: true, n: ["t.Errorf reports the row's inputs and the mismatch", "Price(50000, 1, \"SAVE100\") = 36000, want 35000"] },
    { run: 3, res: ["PASS", "PASS", "FAIL", "PASS"], fail: true, n: ["a failing row doesn't stop the others", "go test -run 'TestPrice/coupon' reruns just that one"] },
    { run: -1, res: [], dep: "real DB (slow, flaky)", n: ["code that talks to a database or API…", "is slow and non-deterministic to test"] },
    { run: -1, res: [], dep: "fakeStore (a map)", fake: true, n: ["…so depend on a small interface and pass a fake in tests", "fast, deterministic, no network"] },
  ];
  const steps = [
    { caption: "A <b>table-driven test</b> lists cases as data (name, inputs, expected output) and loops over them. It's the standard Go testing style." },
    { caption: "Each row runs inside <code>t.Run(tt.name, …)</code>, which makes it a <b>subtest</b>: it gets its own name, pass/fail status and line in the output." },
    { caption: "The same function is exercised with different inputs. The table reads like a specification of the behavior." },
    { caption: "When a row fails, <code>t.Errorf</code> prints the inputs, what came back and what was wanted. Good messages mean you rarely need a debugger." },
    { caption: "<code>Errorf</code> marks the failure and keeps going (<code>Fatalf</code> stops that subtest), so one run shows every broken case. <code>-run</code> with a subtest name reruns just one." },
    { caption: "Code that calls a database or an external API is slow and flaky to test directly…" },
    { caption: "…so the handler depends on a small <b>interface</b> (<code>Store</code>), and tests pass a <b>fake</b>: a tiny working implementation like a map. No mocking framework needed." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      const tableMode = !s.dep;
      rows.forEach((r, k) => {
        S.setClass(r.r, k === s.run ? "box-accent" : "box");
        [r.r, r.t1, r.t2, r.res, r.resT].forEach((e) => S.show(e, tableMode)); // the fake steps are about the handler only
        S.show(r.a1, tableMode && k === s.run); S.show(r.a2, tableMode && k === s.run);
        const res = s.res[k] || "";
        S.setText(r.resT, res ? r.name.split(",")[0] + ": " + res : "");
        S.setClass(r.res, res === "FAIL" ? "box-red" : res ? "box-ok" : "box-soft");
      });
      S.show(head, tableMode);
      S.setText(fnT, tableMode ? "Price()" : "Handler()");
      S.setText(fnT2, s.fail && i === 3 ? "bug: coupon first" : "");
      S.show(dep, !!s.dep); S.show(depT, !!s.dep); S.show(depA, !!s.dep);
      S.setText(depT, s.dep || "");
      S.setClass(dep, s.fake ? "box-ok" : "box-warn");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
      S.setClass(note, i === 3 ? "t-red" : "t-accent");
    },
  };
});
