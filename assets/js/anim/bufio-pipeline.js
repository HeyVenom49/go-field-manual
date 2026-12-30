/* Topic 51: streaming a big file: os.File → bufio.Reader (4 KB chunks) → Scanner yields one line at a time → aggregate; memory stays flat. */
GuideAnim.register("bufio-pipeline", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Streaming a large log file: the file is read in buffered chunks, a scanner yields one line at a time, and only running totals are kept, so memory stays small however big the file is");

  // file on disk: a tall stack of line slots
  S.text(svg, 70, 26, "access.log (8 GB)", "t-head");
  const lines = [];
  for (let k = 0; k < 9; k++) lines.push(S.rect(svg, 20, 38 + k * 22, 100, 16, "box-soft"));
  S.text(svg, 70, 252, "⋮ 40 million lines", "t-small");

  const bufBox = S.rect(svg, 170, 60, 130, 90, "box");
  S.text(svg, 235, 52, "bufio buffer", "t-small");
  const bufT = S.text(svg, 235, 110, "", "t-small");
  const a1 = S.arrow(svg, 124, 100, 166, 100, "accent");

  const lineBox = S.rect(svg, 350, 80, 140, 50, "box");
  S.text(svg, 420, 72, "sc.Text()", "t-small");
  const lineT = S.text(svg, 420, 110, "", "t-small");
  const a2 = S.arrow(svg, 302, 105, 346, 105, "accent");

  const aggBox = S.rect(svg, 530, 60, 130, 90, "box");
  S.text(svg, 595, 52, "running totals", "t-small");
  const agg1 = S.text(svg, 595, 92, "", "t-small");
  const agg2 = S.text(svg, 595, 112, "", "t-small");
  const agg3 = S.text(svg, 595, 132, "", "t-small");
  const a3 = S.arrow(svg, 492, 105, 526, 105, "accent");

  // memory meter
  S.text(svg, 170, 196, "process memory", "t-small", "start");
  S.rect(svg, 170, 204, 490, 18, "box-soft");
  const mem = S.rect(svg, 170, 204, 10, 18, "box-ok");
  const memT = S.text(svg, 665, 236, "", "t-small", "end");

  const note = S.text(svg, 20, 280, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 302, "", "t-small", "start");

  const st = [
    { read: 0, mem: 490, memC: "box-red", memT: "os.ReadFile: 8 GB in RAM → OOM killed", n: ["the naive way: os.ReadFile loads the whole file", "fine for a config file; fatal for an 8 GB log in a 512 MB container"] },
    { read: 3, buf: "64 KB chunk\n(one read syscall)", a1: true, mem: 12, memT: "~64 KB", n: ["bufio reads a big chunk per system call", "instead of one tiny read per line"] },
    { read: 3, buf: "64 KB chunk", a1: true, a2: true, line: "GET /Abc2345 302", mem: 12, memT: "~64 KB", n: ["Scanner splits the buffer at newlines", "sc.Text() is one line; the next Scan reuses the memory"] },
    { read: 6, buf: "64 KB chunk", a1: true, a2: true, a3: true, line: "GET /healthz 200", agg: ["302: 1", "200: 1", "lines: 2"], mem: 14, memT: "~64 KB + totals", n: ["keep only what you need: counts, sums, top-N", "never append every line to a slice"] },
    { read: 9, buf: "next chunk", a1: true, a2: true, a3: true, line: "GET /api/links 201", agg: ["302: 19.9M", "200: 6.7M", "lines: 40M"], mem: 14, memT: "still ~64 KB", n: ["40 million lines later, memory hasn't grown", "time is linear, memory is constant: that's streaming"] },
    { read: 9, buf: "", a1: false, line: "", agg: ["302: 19.9M", "200: 6.7M", "lines: 40M"], mem: 14, memT: "done", err: true, n: ["after the loop: if err := sc.Err(); err != nil { … }", "a read error or a line over the buffer limit stops Scan silently"] },
  ];
  const steps = [
    { caption: "Reading the whole file with <code>os.ReadFile</code> puts all of it in memory. For a big log in a container, that's an out-of-memory kill." },
    { caption: "<code>bufio</code> reads the file in large chunks: one system call fills a buffer, instead of a syscall per tiny read." },
    { caption: "<code>bufio.Scanner</code> splits the buffer into lines. <code>sc.Text()</code> gives you one line at a time, and the buffer memory is reused for the next." },
    { caption: "Process each line as it arrives and keep only <b>aggregates</b> (counts, sums, top-N). Holding lines in a slice brings the memory problem back." },
    { caption: "However big the file gets, memory stays at roughly the buffer size. Time grows with the file, memory doesn't. The same pattern works for HTTP bodies, gzip streams and pipes, because they're all <code>io.Reader</code>s." },
    { caption: "Always check <code>sc.Err()</code> after the loop. A read error, or a line longer than the buffer (<code>token too long</code>), ends <code>Scan</code> just like end-of-file does." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      lines.forEach((l, k) => S.setClass(l, k < s.read ? "box-accent" : "box-soft"));
      S.show(a1, !!s.a1); S.show(a2, !!s.a2); S.show(a3, !!s.a3);
      S.setText(bufT, (s.buf || "").split("\n")[0]);
      S.setClass(bufBox, s.buf ? "box-accent" : "box");
      S.setText(lineT, s.line || "");
      S.setClass(lineBox, s.line ? "box-accent" : "box");
      const g = s.agg || ["", "", ""];
      S.setText(agg1, g[0]); S.setText(agg2, g[1]); S.setText(agg3, g[2]);
      S.setClass(aggBox, s.err ? "box-warn" : s.agg ? "box-ok" : "box");
      mem.setAttribute("width", s.mem);
      S.setClass(mem, s.memC || "box-ok");
      S.setText(memT, s.memT);
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
