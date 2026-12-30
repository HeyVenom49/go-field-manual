/* Topic 41: client stub → protobuf bytes → HTTP/2 stream → server handler → response with grpc-status; then a server stream. */
GuideAnim.register("grpc-call", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A gRPC call from an orders service client stub, encoded as protobuf bytes, sent over an HTTP/2 stream to an inventory service handler");

  const cli = S.rect(svg, 20, 60, 150, 130, "box");
  S.text(svg, 95, 82, "orders service", "t-head");
  const cliT = S.text(svg, 95, 112, "", "t-small");
  const cliT2 = S.text(svg, 95, 132, "", "t-small");
  const srv = S.rect(svg, 510, 60, 150, 130, "box");
  S.text(svg, 585, 82, "inventory service", "t-head");
  const srvT = S.text(svg, 585, 112, "", "t-small");
  const srvT2 = S.text(svg, 585, 132, "", "t-small");
  const pipe = S.rect(svg, 190, 100, 300, 50, "box-soft");
  S.text(svg, 340, 86, "HTTP/2 connection (one TCP, many streams)", "t-small");
  const bytes = S.text(svg, 340, 130, "", "t-small");
  const out = S.arrow(svg, 172, 115, 508, 115, "accent");
  const back = S.arrow(svg, 508, 140, 172, 140, "accent");
  const backR = S.arrow(svg, 508, 140, 172, 140, "red");
  const streamA = [0, 1, 2].map((k) => S.arrow(svg, 508, 160 + k * 12, 172, 160 + k * 12, "accent"));
  const note = S.text(svg, 20, 270, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 292, "", "t-small", "start");

  const st = [
    { c: ["client.Reserve(", "ctx, req)"], s: ["", ""], b: "", n: ["you call a typed Go method generated from the .proto", "ctx carries the deadline and metadata"] },
    { c: ["marshal request", "0a 08 4b 45 … 10 03"], s: ["", ""], b: "0a 08 KETTLE-1 10 03 1a 02 A1", out: true, n: ["protobuf: tag (field number + wire type), then value", "16 bytes vs 47 as JSON; names never go on the wire"] },
    { c: ["", ""], s: ["POST /inventory.v1.", "Inventory/Reserve"], b: "headers: grpc-timeout: 2S", out: true, n: ["sent as an HTTP/2 request on its own stream", "path = /package.Service/Method; deadline in grpc-timeout"] },
    { c: ["resp.Remaining = 7", "err == nil"], s: ["Reserve(ctx, req)", "→ status OK"], b: "data + trailer grpc-status: 0", back: true, n: ["the handler returns a message or a status error", "status travels in HTTP/2 trailers after the body"] },
    { c: ["status.Code(err)", "== codes.NotFound"], s: ["status.Error(", "codes.NotFound, …)"], b: "trailer grpc-status: 5", backBad: true, n: ["errors are typed status codes, not HTTP statuses", "NotFound, InvalidArgument, Unavailable, DeadlineExceeded…"] },
    { c: ["stream.Recv() …", "loop until io.EOF"], s: ["WatchStock:", "Send() per change"], b: "many messages, one stream", stream: true, n: ["streaming RPCs keep the stream open", "server, client or bidirectional streams over the same connection"] },
  ];
  const steps = [
    { caption: "The orders service calls <code>client.Reserve(ctx, req)</code>, a <b>typed method generated</b> from <code>inventory.proto</code>. The context carries the deadline, cancellation and metadata." },
    { caption: "The request is marshaled to <b>protobuf</b>: each field is a tag (field number and wire type) followed by its value. Field <em>numbers</em>, not names, go on the wire, which is why it's compact and why numbers must never change." },
    { caption: "gRPC sends it as an <b>HTTP/2</b> POST to <code>/inventory.v1.Inventory/Reserve</code> on its own stream. Many concurrent calls share one TCP connection. The deadline travels as the <code>grpc-timeout</code> header." },
    { caption: "The server's handler runs with the propagated context and returns a response message. The <b>status</b> (<code>grpc-status: 0</code> = OK) comes back in HTTP/2 trailers after the body." },
    { caption: "Failures are <b>status codes</b> such as <code>codes.NotFound</code>, <code>codes.InvalidArgument</code>, <code>codes.Unavailable</code> and <code>codes.DeadlineExceeded</code>, which clients inspect with <code>status.Code(err)</code> to decide whether to retry." },
    { caption: "<b>Streaming</b> RPCs keep the stream open: the server sends stock updates as they happen (server streaming), the client uploads a stream, or both talk at once (bidirectional)." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(cliT, s.c[0]); S.setText(cliT2, s.c[1]);
      S.setText(srvT, s.s[0]); S.setText(srvT2, s.s[1]);
      S.setText(bytes, s.b);
      S.show(out, !!s.out); S.show(back, !!s.back); S.show(backR, !!s.backBad);
      streamA.forEach((a) => S.show(a, !!s.stream));
      S.setClass(pipe, s.out || s.back || s.backBad || s.stream ? "box-accent" : "box-soft");
      S.setClass(srv, s.backBad ? "box-red" : s.s[0] ? "box-ok" : "box");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
