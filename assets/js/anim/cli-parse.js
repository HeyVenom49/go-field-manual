/* Topic 50: how a command line becomes a program run: os.Args → global flags → subcommand → its flags → positional args → stdout/stderr + exit code. */
GuideAnim.register("cli-parse", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "How linkctl parses a command line: the shell splits words into os.Args, global flags are parsed, the subcommand is chosen, its flags and positional arguments are parsed, and the result goes to stdout or stderr with an exit code");

  const words = ["linkctl", "-server", "http://api", "shorten", "-alias", "launch", "https://x.io"];
  const xs = [20, 112, 204, 316, 408, 500, 582];
  const ws = [84, 84, 104, 84, 84, 74, 90];
  S.text(svg, 20, 30, "$ linkctl -server http://api shorten -alias launch https://x.io", "t-small", "start");
  const boxes = words.map((w, k) => {
    const r = S.rect(svg, xs[k], 52, ws[k], 34, "box");
    S.text(svg, xs[k] + ws[k] / 2, 74, w, "t-small");
    return r;
  });
  const idx = words.map((_, k) => S.text(svg, xs[k] + ws[k] / 2, 102, "", "t-small"));

  const roleT = [
    S.text(svg, 20, 136, "", "t-small", "start"),
    S.text(svg, 20, 158, "", "t-small", "start"),
    S.text(svg, 20, 180, "", "t-small", "start"),
    S.text(svg, 20, 202, "", "t-small", "start"),
  ];
  const outBox = S.rect(svg, 400, 128, 260, 86, "box");
  const out1 = S.text(svg, 412, 152, "", "t-small", "start");
  const out2 = S.text(svg, 412, 174, "", "t-small", "start");
  const out3 = S.text(svg, 412, 198, "", "t-accent", "start");

  const note = S.text(svg, 20, 272, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 294, "", "t-small", "start");

  // per-step: classes for the 7 word boxes, role lines, output
  const C = (a) => [...a].map((c) => ({ n: "box", g: "box-soft", a: "box-accent", w: "box-warn", o: "box-ok" })[c]);
  const st = [
    { c: C("nnnnnnn"), idx: true, roles: ["the shell splits the line into words (quotes keep spaces)", "os.Args[0] is the program; os.Args[1:] goes to Run"], n: ["the shell does the splitting, not your program", "so main passes os.Args[1:] to a testable Run function"] },
    { c: C("gaannnn"), roles: ["global FlagSet parses -server http://api", "it stops at the first non-flag word: \"shorten\""], n: ["flags before the subcommand belong to the program", "flag.ContinueOnError: return errors instead of exiting"] },
    { c: C("gggwnnn"), roles: ["global flags: server = http://api", "subcommand = shorten → pick its handler (switch / map)"], n: ["the first remaining word chooses the subcommand", "unknown command → message on stderr, exit 2"] },
    { c: C("ggggaan"), roles: ["global flags: server = http://api", "subcommand = shorten", "shorten's FlagSet parses -alias launch"], n: ["each subcommand has its own FlagSet", "its flags come after its name: linkctl shorten -alias …"] },
    { c: C("ggggggo"), roles: ["global flags: server = http://api", "subcommand = shorten", "flags: alias = launch", "positional args: [\"https://x.io\"] → want exactly 1"], n: ["what's left are positional arguments: validate the count", "wrong count → usage error, exit 2"] },
    { c: C("ooooooo"), roles: ["global flags: server = http://api", "subcommand = shorten", "flags: alias = launch", "positional args: [\"https://x.io\"]"], out: ["stdout: https://sho.rt/launch", "stderr: (empty)", "exit status 0"], n: ["results to stdout, messages to stderr, meaning in the exit code", "so it composes: linkctl shorten - < urls.txt > short.txt"] },
  ];
  const steps = [
    { caption: "The <b>shell</b> splits the command line into words before Go sees it. <code>os.Args[0]</code> is the program name; <code>main</code> passes <code>os.Args[1:]</code> to a <code>Run</code> function that tests can call directly." },
    { caption: "A <b>global FlagSet</b> parses flags that apply to every command. Go's <code>flag</code> package stops at the first non-flag word, which is exactly where the subcommand begins." },
    { caption: "The first remaining word picks the <b>subcommand</b>. An unknown one is a <em>usage error</em>: print a short message to stderr and exit with status 2." },
    { caption: "The subcommand has its <b>own FlagSet</b> for its own options, parsed from the words after its name." },
    { caption: "Whatever is left are <b>positional arguments</b>. Check the count (here exactly one URL) and give a clear message when it's wrong." },
    { caption: "The result goes to <b>stdout</b>, diagnostics to <b>stderr</b>, and success or failure to the <b>exit code</b>. That's what makes a CLI work in pipes, scripts and CI." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      boxes.forEach((b, k) => S.setClass(b, s.c[k]));
      idx.forEach((t, k) => S.setText(t, s.idx ? (k === 0 ? "Args[0]" : "Args[" + k + "]") : ""));
      roleT.forEach((t, k) => S.setText(t, s.roles[k] || ""));
      S.show(outBox, !!s.out);
      S.setClass(outBox, s.out ? "box-ok" : "box");
      S.setText(out1, s.out ? s.out[0] : ""); S.setText(out2, s.out ? s.out[1] : ""); S.setText(out3, s.out ? s.out[2] : "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
