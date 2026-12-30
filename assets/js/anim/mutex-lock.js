/* Topic 24: lost update without a lock; Mutex serializing; RWMutex readers sharing, writer exclusive. */
GuideAnim.register("mutex-lock", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Two goroutines updating a shared counter, first without a lock losing an update, then with a mutex, then readers and a writer with RWMutex");

  const mem = S.rect(svg, 280, 30, 120, 56, "box");
  const memL = S.text(svg, 340, 22, "counter (shared)", "t-small");
  const memT = S.text(svg, 340, 58, "", "t-head");
  const lock = S.rect(svg, 230, 110, 220, 40, "box-soft");
  const lockT = S.text(svg, 340, 130, "", "t-small");

  const g = (x, name) => {
    const r = S.rect(svg, x, 180, 150, 80, "box");
    const nm = S.text(svg, x + 75, 198, name, "t-small");
    const l1 = S.text(svg, x + 12, 222, "", "t-small", "start");
    const l2 = S.text(svg, x + 12, 244, "", "t-small", "start");
    return { r, l1, l2, nm };
  };
  const A = g(40, "goroutine A");
  const B = g(490, "goroutine B");
  const readers = [0, 1, 2].map((k) => {
    const r = S.rect(svg, 40 + k * 110, 180, 96, 40, "box-accent");
    const t = S.text(svg, 88 + k * 110, 200, "reader " + (k + 1), "t-small");
    return { r, t };
  });
  const writer = S.rect(svg, 490, 180, 150, 40, "box-warn");
  const writerT = S.text(svg, 565, 200, "writer (waiting)", "t-small");
  const note = S.text(svg, 20, 292, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 312, "", "t-small", "start");

  const st = [
    { mem: "41", a: ["read  → 41", ""], b: ["read  → 41", ""], lock: "", race: true, n: ["no lock: both read 41", "counter++ is read, add, write: three steps"] },
    { mem: "42", a: ["read  → 41", "write ← 42"], b: ["read  → 41", "write ← 42"], lock: "", race: true, bad: true, n: ["both write 42: one increment lost", "a data race; -race would report it (Topic 27)"] },
    { mem: "41", a: ["mu.Lock() ✓", "read 41, write 42"], b: ["mu.Lock() …", "blocked"], lock: "held by A", n: ["with a Mutex: A holds the lock", "B waits; the critical section runs alone"] },
    { mem: "42", a: ["mu.Unlock()", "done"], b: ["mu.Lock() ✓", "read 42, write 43"], lock: "held by B", n: ["A unlocks, B gets it", "both increments counted: 43"], memAfter: "43" },
    { mem: "flags", rw: true, lock: "RLock × 3", n: ["RWMutex: RLock is shared", "many readers proceed at the same time"] },
    { mem: "flags", rw: true, writer: true, lock: "Lock: waits for readers", n: ["a writer's Lock waits for all readers", "and blocks new readers so it isn't starved"] },
  ];
  const steps = [
    { caption: "Two goroutines run <code>counter++</code> on a shared variable. It isn't one step: <b>read</b> the value, <b>add</b> one, <b>write</b> it back. Both read 41." },
    { caption: "Both write 42. One increment has vanished: a <b>lost update</b>. That's a data race, and with millions of requests the count drifts badly (see the <code>racy</code> example)." },
    { caption: "With <code>mu.Lock()</code> around the update, only one goroutine is inside the <b>critical section</b> at a time. B blocks at <code>Lock()</code> until A releases it." },
    { caption: "A calls <code>Unlock()</code> (usually via <code>defer</code>), B acquires the lock and sees the up-to-date value. Result 43: correct." },
    { caption: "<code>sync.RWMutex</code> adds a <b>shared</b> mode: any number of goroutines can hold <code>RLock()</code> at once, which is ideal for read-mostly data like flags or config." },
    { caption: "A writer's <code>Lock()</code> waits until current readers <code>RUnlock()</code>, and new readers queue behind it. Under heavy writes or tiny critical sections, a plain Mutex is often faster. Measure before choosing." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(memT, s.memAfter || s.mem);
      S.setText(memL, s.rw ? "feature flags (shared)" : "counter (shared)");
      S.setClass(mem, s.bad ? "box-red" : i === 3 ? "box-ok" : "box");
      S.setText(lockT, s.lock); S.show(lock, !!s.lock); S.show(lockT, !!s.lock);
      S.setClass(lock, s.lock ? "box-accent" : "box-soft");
      [A, B].forEach((g, k) => {
        S.show(g.r, !s.rw); S.show(g.nm, !s.rw); S.show(g.l1, !s.rw); S.show(g.l2, !s.rw);
        if (s.rw) return;
        const lines = k === 0 ? s.a : s.b;
        S.setText(g.l1, lines[0]); S.setText(g.l2, lines[1]);
        let cls = "box";
        if (s.race) cls = s.bad ? "box-red" : "box-warn";
        if (i === 2) cls = k === 0 ? "box-accent" : "box-soft";
        if (i === 3) cls = k === 1 ? "box-accent" : "box-ok";
        S.setClass(g.r, cls);
      });
      readers.forEach((r) => { S.show(r.r, !!s.rw); S.show(r.t, !!s.rw); });
      S.show(writer, !!s.writer); S.show(writerT, !!s.writer);
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
      S.setClass(note, s.bad ? "t-red" : "t-accent");
    },
  };
});
