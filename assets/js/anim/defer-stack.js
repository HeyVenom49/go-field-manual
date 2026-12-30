/* Topic 8: defer pushes calls on a per-function stack; they run LIFO after return (or during a panic). */
GuideAnim.register("defer-stack", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "Deferred calls pushed onto a stack and run in reverse order when the function returns");

  const code = [
    "func transfer() (err error) {",
    "    conn := open(\"db\")",
    "    defer conn.Close()",
    "    mu.Lock()",
    "    defer mu.Unlock()",
    "    defer timeTrack(time.Now())",
    "    ...",
    "    return ErrFunds",
    "}",
  ];
  const lines = code.map((l, k) => {
    const g = S.g(svg);
    const hl = S.rect(g, 14, 18 + k * 28, 330, 24, "box-soft", 2);
    S.text(g, 24, 30 + k * 28, l, null, "start");
    return hl;
  });

  S.text(svg, 510, 18, "defer stack", "t-head");
  S.rect(svg, 400, 30, 220, 200, "box-soft");
  const cardTexts = ["conn.Close()", "mu.Unlock()", "timeTrack(t=10:00:00.000)"];
  const cards = cardTexts.map((t, k) => {
    const g = S.g(svg);
    const box = S.rect(g, 412, 186 - k * 50, 196, 38, "box-accent");
    S.text(g, 510, 205 - k * 50, t, k === 2 ? "t-small" : null);
    return { g, box };
  });
  const ran = S.text(svg, 400, 252, "", "t-accent", "start");
  const ran2 = S.text(svg, 400, 274, "", "t-small", "start");

  const steps = [
    { caption: "Each function call gets its own <b>defer stack</b>. It starts empty." },
    { caption: "<code>defer conn.Close()</code> doesn't run <code>Close</code> now. It <b>pushes</b> the call onto the stack. Setup and cleanup sit side by side in the code." },
    { caption: "<code>defer mu.Unlock()</code> is pushed on top." },
    { caption: "<code>defer timeTrack(time.Now())</code>: the <b>arguments are worked out straight away</b>, so <code>time.Now()</code> is saved as 10:00:00.000. Only the call waits." },
    { caption: "<code>return ErrFunds</code> first sets the result <code>err</code>, then the deferred calls run. Because <code>err</code> is a <em>named</em> result, a deferred closure could still change it." },
    { caption: "Last in, first out: <code>timeTrack</code> runs first and measures the whole function." },
    { caption: "Then <code>mu.Unlock()</code>: the lock is released on every return path, even the early error return." },
    { caption: "Finally <code>conn.Close()</code>: the first thing opened is the last one closed, which is the right order for cleanup. Deferred calls also run while a <b>panic</b> travels back up the stack, which is what makes <code>recover</code> possible." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const active = [0, 2, 4, 5, 7, 7, 7, 7][i];
      lines.forEach((hl, k) => S.setClass(hl, k === active ? (i >= 4 ? "box-warn" : "box-accent") : "box-soft"));
      const pushed = [0, 1, 2, 3, 3, 3, 3, 3][i];
      const popped = Math.max(0, i - 4); // how many have run
      cards.forEach((c, k) => {
        const isPushed = k < pushed;
        const hasRun = k >= 3 - popped;
        S.show(c.g, isPushed && !hasRun);
        S.setClass(c.box, isPushed && k === 3 - popped - 1 && i >= 4 ? "box-warn" : "box-accent");
      });
      const order = ["timeTrack", "mu.Unlock", "conn.Close"].slice(0, popped);
      S.setText(ran, popped ? "ran: " + order.join(" → ") : i === 4 ? "err = ErrFunds (result set)" : "");
      S.setText(ran2, i === 7 ? "then the caller receives err" : "");
    },
  };
});
