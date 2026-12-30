/* Topic 42: producer → broker → consumer; ack; crash before ack → redelivery; idempotency key makes the duplicate a no-op. */
GuideAnim.register("queue-delivery", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A checkout producer, a message broker queue and a receipt consumer, showing ack, a crash before ack, redelivery and an idempotent duplicate");

  const prod = S.rect(svg, 20, 90, 120, 80, "box");
  S.text(svg, 80, 115, "checkout", "t-head");
  S.text(svg, 80, 138, "producer", "t-small");
  const broker = S.rect(svg, 220, 70, 220, 120, "box");
  S.text(svg, 330, 90, "broker (queue)", "t-head");
  const slots = [0, 1, 2].map((k) => {
    const r = S.rect(svg, 236 + k * 66, 110, 58, 34, "box-soft");
    const t = S.text(svg, 265 + k * 66, 127, "", "t-small");
    return { r, t };
  });
  const flightT = S.text(svg, 330, 170, "", "t-small");
  const cons = S.rect(svg, 520, 70, 140, 120, "box");
  S.text(svg, 590, 92, "receipt mailer", "t-head");
  const consT = S.text(svg, 590, 128, "", "t-small");
  const consT2 = S.text(svg, 590, 148, "", "t-small");
  const pub = S.arrow(svg, 142, 130, 218, 130, "accent");
  const deliver = S.arrow(svg, 442, 115, 518, 115, "accent");
  const ack = S.arrow(svg, 518, 155, 442, 155, "");
  const ackLbl = S.text(svg, 480, 172, "", "t-small");
  const emails = S.text(svg, 590, 220, "", "t-accent");
  const note = S.text(svg, 20, 272, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 294, "", "t-small", "start");

  const st = [
    { q: ["A1"], pub: true, n: ["checkout publishes order.paid {id: A1}", "and returns immediately: email is async"] },
    { q: [], fl: "in flight: A1", del: true, c: ["handling A1", "sending email…"], n: ["delivered to a consumer, but not removed yet", "the broker waits for an ack"] },
    { q: [], ack: true, c: ["A1 done", "recorded A1"], e: 1, n: ["ack → the broker deletes the message", "at-least-once: delete only after success"] },
    { q: [], fl: "in flight: B2", del: true, crash: true, c: ["sent B2 email…", "CRASH before ack"], e: 2, n: ["the consumer crashes after sending but before acking", "the broker never hears back"] },
    { q: [], fl: "B2 redelivered (timeout)", del: true, c: ["B2 again?", "key B2 already done"], e: 2, n: ["visibility timeout → B2 is redelivered", "the idempotency key turns the duplicate into a no-op"] },
    { q: [], ack: true, c: ["skip duplicate", "ack B2"], e: 2, n: ["2 orders, 2 emails, even with a crash", "at-least-once delivery + idempotent consumer = effectively once"] },
  ];
  const steps = [
    { caption: "Checkout <b>publishes</b> an event to a broker and returns to the user right away. Sending the receipt happens asynchronously, so a slow mail provider no longer slows checkout." },
    { caption: "The broker <b>delivers</b> the message to a consumer but keeps it as \"in flight\" (unacknowledged) instead of deleting it." },
    { caption: "After the work succeeds, the consumer <b>acks</b> and the broker deletes the message. Acking only after success is what makes delivery <b>at-least-once</b>." },
    { caption: "Now the consumer sends B2's email and <b>crashes before acking</b>. From the broker's point of view the message was never handled." },
    { caption: "After a timeout with no ack (a visibility timeout), the broker <b>redelivers</b> B2. The consumer checks its idempotency record (keyed by order ID), sees B2 is done, and does nothing." },
    { caption: "Result: no lost receipts and no duplicate emails. True exactly-once delivery isn't achievable across a network, so you get the same effect from at-least-once delivery plus <b>idempotent consumers</b>." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      slots.forEach((sl, k) => { S.setText(sl.t, s.q[k] || ""); S.setClass(sl.r, s.q[k] ? "box-accent" : "box-soft"); });
      S.setText(flightT, s.fl || "");
      S.show(pub, !!s.pub); S.show(deliver, !!s.del); S.show(ack, !!s.ack);
      S.setText(ackLbl, s.ack ? "ack" : "");
      S.setText(consT, s.c ? s.c[0] : ""); S.setText(consT2, s.c ? s.c[1] : "");
      S.setClass(cons, s.crash ? "box-red" : s.c ? "box-accent" : "box");
      S.setText(emails, s.e ? "emails sent: " + s.e : "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
