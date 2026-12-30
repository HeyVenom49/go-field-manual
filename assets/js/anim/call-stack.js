/* Topic 58: each recursive call pushes a stack frame that waits; the base case starts the unwinding. */
GuideAnim.register("call-stack", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Calling fact(4) pushes a frame for fact(4), which calls fact(3), then fact(2), then fact(1). fact(1) is the base case and returns 1. Then each waiting frame multiplies and returns, popping off the stack, until fact(4) returns 24");

  S.text(svg, 20, 28, "func fact(n int) int {", "t-small", "start");
  const l1 = S.text(svg, 36, 48, "if n <= 1 { return 1 }      // base case", "t-small", "start");
  const l2 = S.text(svg, 36, 68, "return n * fact(n-1)        // recursive case", "t-small", "start");
  S.text(svg, 20, 88, "}", "t-small", "start");

  S.text(svg, 520, 74, "the call stack", "t-small");
  const frames = [], fText = [], fWait = [];
  for (let k = 0; k < 4; k++) {
    const y = 240 - k * 42;
    frames.push(S.rect(svg, 430, y - 26, 180, 38, "box"));
    fText.push(S.text(svg, 520, y - 3, "", "t-head"));
    fWait.push(S.text(svg, 330, y - 3, "", "t-small"));
  }
  const note = S.text(svg, 20, 284, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 304, "", "t-small", "start");

  // [frames on stack (n values), waiting texts by depth, active line, returned label, notes]
  const st = [
    [[4], ["4 * fact(3) = ?"], 2, "", ["main calls fact(4): one frame is pushed", "n=4 isn't the base case, so it calls fact(3) and waits"]],
    [[4, 3], ["4 * fact(3) = ?", "3 * fact(2) = ?"], 2, "", ["each call gets its own frame with its own n", "fact(4) is still waiting for an answer"]],
    [[4, 3, 2], ["4 * fact(3) = ?", "3 * fact(2) = ?", "2 * fact(1) = ?"], 2, "", ["three frames are waiting now", "memory grows with the depth of the recursion"]],
    [[4, 3, 2, 1], ["4 * fact(3) = ?", "3 * fact(2) = ?", "2 * fact(1) = ?", "base case"], 1, "", ["n=1: the base case, no further call", "without it, frames would pile up until the stack overflows"]],
    [[4, 3, 2], ["4 * fact(3) = ?", "3 * fact(2) = ?", "2 * 1 = 2"], 1, "fact(1) returned 1", ["fact(1) returns 1 and its frame is popped", "now the waiting frames can finish, newest first"]],
    [[4, 3], ["4 * fact(3) = ?", "3 * 2 = 6"], 2, "fact(2) returned 2", ["fact(2) computes 2 * 1 and returns 2", ""]],
    [[4], ["4 * 6 = 24"], 2, "fact(3) returned 6", ["fact(3) computes 3 * 2 and returns 6", ""]],
    [[], [], -1, "fact(4) returned 24", ["the stack is empty again: main gets 24", "the answers were built on the way back up"]],
  ];
  const steps = [
    { caption: "<code>fact(4)</code> is called. Go pushes a <b>stack frame</b> holding its <code>n</code>. Since 4 isn't the base case, it calls <code>fact(3)</code> and waits for the answer." },
    { caption: "<code>fact(3)</code> gets its own frame, with its own <code>n = 3</code>, and calls <code>fact(2)</code>." },
    { caption: "Three frames are waiting. Every level of recursion costs one frame of memory until it returns." },
    { caption: "<code>fact(1)</code> hits the <b>base case</b> and returns without calling anything. Without a base case, frames would keep piling up until Go reports a stack overflow." },
    { caption: "The frame for <code>fact(1)</code> is popped and its answer, 1, goes to the frame below, which can now compute <code>2 * 1</code>." },
    { caption: "<code>fact(2)</code> returns 2 and is popped. <code>fact(3)</code> computes <code>3 * 2</code>." },
    { caption: "<code>fact(3)</code> returns 6. <code>fact(4)</code> computes <code>4 * 6</code>." },
    { caption: "<code>fact(4)</code> returns 24 and the stack is empty. The work happened on the way back up, newest frame first: <b>last in, first out</b>." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const [ns, waits, line, r, n] = st[i];
      for (let k = 0; k < 4; k++) {
        const on = k < ns.length;
        S.show(frames[k], on);
        S.setText(fText[k], on ? `fact(${ns[k]})  n=${ns[k]}` : "");
        S.setClass(frames[k], on && k === ns.length - 1 ? (ns[k] === 1 ? "box-ok" : "box-accent") : "box");
        S.setText(fWait[k], on ? waits[k] : "");
      }
      S.setClass(l1, line === 1 ? "t-accent" : "t-small");
      S.setClass(l2, line === 2 ? "t-accent" : "t-small");
      S.setText(note, n[0]);
      S.setText(note2, n[1]);
    },
  };
});
