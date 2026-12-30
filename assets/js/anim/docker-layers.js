/* Topic 46: multi-stage build — build stage → binary copied into a tiny runtime stage; layer cache hit vs miss. */
GuideAnim.register("docker-layers", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A multi-stage Docker build: a build stage with the Go toolchain produces a binary that is copied alone into a small runtime image, and the layer cache is reused when only source code changes");

  S.text(svg, 170, 26, "build stage (golang:1.27)", "t-head");
  S.text(svg, 520, 26, "runtime stage (distroless / scratch)", "t-head");
  const rows = ["FROM golang:1.27", "COPY go.mod; go mod download", "COPY . .", "go build → /out/shortener"];
  const layers = rows.map((t, k) => {
    const r = S.rect(svg, 30, 200 - k * 44, 280, 36, "box-soft");
    const tx = S.text(svg, 46, 223 - k * 44, t, "t-small", "start");
    const st = S.text(svg, 296, 223 - k * 44, "", "t-small", "end");
    return { r, tx, st };
  });
  const rt = [S.rect(svg, 380, 200, 280, 36, "box-soft"), S.rect(svg, 380, 156, 280, 36, "box-soft")];
  const rtT = [S.text(svg, 396, 223, "", "t-small", "start"), S.text(svg, 396, 179, "", "t-small", "start")];
  const copy = S.arrow(svg, 312, 74, 378, 170, "accent");
  const size = S.text(svg, 520, 270, "", "t-accent");
  const note = S.text(svg, 20, 292, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 312, "", "t-small", "start");

  const st = [
    { on: 1, n: ["FROM golang:1.27: the full toolchain, hundreds of MB", "only used to compile; it will not be shipped"] },
    { on: 2, n: ["copy go.mod first, then download modules", "this layer is cached until dependencies change"] },
    { on: 4, built: true, n: ["copy the source and build a static binary", "CGO_ENABLED=0 -trimpath -ldflags \"-s -w -X main.version=…\""] },
    { on: 4, built: true, copy: true, rt: 2, n: ["COPY --from=build: only the binary crosses over", "the runtime image has no compiler, no shell, no source"] },
    { on: 4, built: true, copy: true, rt: 2, size: true, n: ["result: one ~6.5 MB binary, a ~9 MB image (the real build below)", "smaller pulls, faster deploys, far less attack surface"] },
    { on: 4, cache: true, copy: true, rt: 2, size: true, n: ["edit main.go and rebuild: layers 1–2 are cache hits", "only COPY . . and go build rerun; modules aren't downloaded again"] },
  ];
  const steps = [
    { caption: "The <b>build stage</b> starts from the official Go image: the compiler and tools, far too big to ship." },
    { caption: "Copy <code>go.mod</code>/<code>go.sum</code> and run <code>go mod download</code> <b>before</b> copying the source. Docker caches each layer, so this one is reused until dependencies change." },
    { caption: "Copy the source and build a <b>static binary</b>: <code>CGO_ENABLED=0</code> removes the libc dependency, <code>-trimpath</code> drops local paths, <code>-s -w</code> strips debug info, and <code>-X</code> stamps the version." },
    { caption: "The <b>runtime stage</b> starts fresh from <code>distroless/static</code> or <code>scratch</code> and copies in <em>only</em> the binary. The toolchain and source stay behind in the build stage." },
    { caption: "The real build in this topic produced a <b>9.32 MB</b> image holding the 6.5 MB capstone binary. Smaller images pull faster, start faster, and contain nothing an attacker can use." },
    { caption: "Change one line of code and rebuild: the <b>layer cache</b> reuses the base and dependency layers, so only the last steps run. Ordering layers from least to most frequently changing is the trick." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      layers.forEach((l, k) => {
        const active = k < s.on;
        const cached = s.cache && k < 2;
        S.setClass(l.r, !active ? "box-soft" : cached ? "box-ok" : k === 3 && s.built ? "box-accent" : s.cache ? "box-warn" : "box");
        S.setText(l.st, !active ? "" : cached ? "CACHED" : s.cache ? "rebuild" : "");
      });
      S.show(copy, !!s.copy);
      rt.forEach((r, k) => S.setClass(r, s.rt > k ? "box-ok" : "box-soft"));
      S.setText(rtT[0], s.rt ? "FROM distroless/static:nonroot" : "");
      S.setText(rtT[1], s.rt ? "COPY --from=build /out/shortener /" : "");
      S.setText(size, s.size ? "scratch image built below: 9.32 MB" : "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
