/* Topic 22 (key): unbuffered hand-off; buffered queue filling/blocking; close; receive from closed. */
GuideAnim.register("channel-buffer", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "A sender goroutine, a channel drawn as a pipe with buffer slots, and a receiver goroutine");

  const sender = S.rect(svg, 20, 90, 130, 60, "box");
  S.text(svg, 85, 112, "producer", "t-small");
  const sendT = S.text(svg, 85, 132, "", "t-small");
  const recv = S.rect(svg, 530, 90, 130, 60, "box");
  S.text(svg, 595, 112, "consumer", "t-small");
  const recvT = S.text(svg, 595, 132, "", "t-small");

  const pipe = S.rect(svg, 180, 84, 320, 72, "box-soft");
  const title = S.text(svg, 340, 70, "", "t-head");
  const slots = [0, 1, 2].map((k) => {
    const r = S.rect(svg, 215 + k * 90, 98, 70, 44, "box");
    const t = S.text(svg, 250 + k * 90, 120, "", "t-small");
    return { r, t };
  });
  const hand = S.arrow(svg, 154, 120, 526, 120, "accent");
  const handT = S.text(svg, 340, 112, "", "t-small");
  const closedT = S.text(svg, 340, 176, "", "t-head t-red");
  const note = S.text(svg, 20, 220, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 244, "", "t-small", "start");
  const code = S.text(svg, 20, 274, "", "t-small", "start");

  const st = [
    { title: "ch := make(chan Job)   // unbuffered", buf: false, sender: "ch <- job1", sCls: "box-warn", recv: "(not ready)", n: ["send blocks…", "no receiver yet: the producer waits"], code: "unbuffered = capacity 0" },
    { title: "ch := make(chan Job)   // unbuffered", buf: false, hand: "job1", sender: "ch <- job1  ✓", sCls: "box-ok", recv: "<-ch → job1", rCls: "box-ok", n: ["hand-off", "sender and receiver meet; both continue together"], code: "a send happens-before the matching receive completes" },
    { title: "ch := make(chan Job, 3)   // buffered", buf: true, items: ["job1", "", ""], sender: "ch <- job1  ✓", sCls: "box-ok", recv: "(busy)", n: ["buffered: send doesn't wait", "the value sits in the queue"], code: "len(ch) = 1, cap(ch) = 3" },
    { title: "ch := make(chan Job, 3)   // buffered", buf: true, items: ["job1", "job2", "job3"], full: true, sender: "ch <- job4  …", sCls: "box-warn", recv: "(busy)", n: ["buffer full: the 4th send blocks", "natural backpressure on a fast producer"], code: "len(ch) = 3 = cap(ch)" },
    { title: "ch := make(chan Job, 3)   // buffered", buf: true, items: ["job2", "job3", "job4"], sender: "ch <- job4  ✓", sCls: "box-ok", recv: "<-ch → job1", rCls: "box-ok", n: ["a receive frees a slot", "FIFO: job1 comes out first, job4 gets in"], code: "receives block only when the buffer is empty" },
    { title: "close(ch)", buf: true, items: ["job3", "job4", ""], closed: true, sender: "close(ch)", sCls: "box", recv: "range ch …", n: ["closed: no more sends", "buffered values are still delivered"], code: "ch <- x after close → panic: send on closed channel" },
    { title: "close(ch)", buf: true, items: ["", "", ""], closed: true, sender: "(done)", sCls: "box-soft", recv: "v, ok := <-ch", rCls: "box-accent", n: ["empty and closed", "receive returns the zero value and ok == false; range ends"], code: "receiving from a closed channel never blocks" },
  ];
  const steps = [
    { caption: "An <b>unbuffered</b> channel has no storage. <code>ch &lt;- job</code> blocks until another goroutine is ready to receive." },
    { caption: "When a receiver arrives, the value is handed over directly and <b>both</b> goroutines continue. That's synchronization: the sender knows the value was taken." },
    { caption: "A <b>buffered</b> channel <code>make(chan Job, 3)</code> is a queue. A send succeeds immediately while there's room, so the producer doesn't wait for the consumer." },
    { caption: "When the buffer is full, the next send <b>blocks</b> until a slot frees up. This naturally slows a producer that's faster than its consumers." },
    { caption: "Each receive takes the oldest value (FIFO) and frees a slot, so the blocked sender can proceed." },
    { caption: "<code>close(ch)</code> means \"no more values\". Only the sender should close. Values still in the buffer are delivered, but another send would panic." },
    { caption: "Once closed <b>and</b> empty, receives return immediately with the zero value and <code>ok == false</code>, and <code>for v := range ch</code> exits. A <b>nil</b> channel, in contrast, blocks forever on both send and receive." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(title, s.title);
      slots.forEach((sl, k) => {
        S.show(sl.r, s.buf); S.show(sl.t, s.buf);
        const v = s.items ? s.items[k] : "";
        S.setText(sl.t, v);
        S.setClass(sl.r, v ? (s.full ? "box-warn" : "box-accent") : "box");
      });
      S.setClass(pipe, s.closed ? "box-red" : "box-soft");
      S.show(hand, !!s.hand); S.setText(handT, s.hand || "");
      S.setText(sendT, s.sender); S.setText(recvT, s.recv);
      S.setClass(sender, s.sCls || "box"); S.setClass(recv, s.rCls || "box");
      S.setText(closedT, s.closed ? "closed" : "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]); S.setText(code, s.code);
    },
  };
});
