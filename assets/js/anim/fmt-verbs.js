/* Topic 56: Printf walks its format string left to right; each verb takes the next argument and formats it. */
GuideAnim.register("fmt-verbs", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Printf reads the format string from left to right. Plain text is copied to the output. Each verb, like %-8s or %5.2f, takes the next argument and formats it using its flags, width and precision");

  S.text(svg, 20, 28, 'fmt.Printf("%-8s|%5.2f|%03d\\n", "tea", 3.14159, 7)', "t-head", "start");

  S.text(svg, 20, 72, "format", "t-small", "start");
  const pieces = ["%-8s", "|", "%5.2f", "|", "%03d", "\\n"];
  const pw = [92, 40, 100, 40, 92, 48];
  const fBoxes = [], fx = [];
  let x = 80;
  pieces.forEach((p, k) => {
    fx.push(x);
    fBoxes.push(S.rect(svg, x, 52, pw[k], 34, "box"));
    S.text(svg, x + pw[k] / 2, 74, p, "t-small");
    x += pw[k] + 8;
  });

  S.text(svg, 20, 136, "args", "t-small", "start");
  const args = ['"tea"', "3.14159", "7"];
  const aBoxes = args.map((a, k) => { const r = S.rect(svg, 80 + k * 150, 116, 120, 34, "box"); S.text(svg, 140 + k * 150, 138, a, "t-small"); return r; });

  const arrow = S.arrow(svg, 0, 0, 0, 0, "accent");
  const rule = S.text(svg, 340, 190, "", "t-accent");

  S.text(svg, 20, 238, "output", "t-small", "start");
  S.rect(svg, 80, 214, 560, 40, "box-soft");
  const out = S.text(svg, 92, 240, "", "t-head", "start");
  out.setAttribute("xml:space", "preserve");
  out.style.whiteSpace = "pre";
  const note = S.text(svg, 20, 296, "", "t-small", "start");

  // [format piece, arg index or -1, rule text, output so far, note]
  const st = [
    [-1, -1, "", "", "the format string is a template; the args fill it in, in order"],
    [0, 0, '%-8s: string, width 8, "-" = pad on the right', "tea·····", "· marks a padding space"],
    [1, -1, "plain text is copied as is", "tea·····|", ""],
    [2, 1, "%5.2f: 2 decimals (rounded), total width 5", "tea·····|·3.14", "precision rounds, width pads on the left"],
    [3, -1, "plain text is copied as is", "tea·····|·3.14|", ""],
    [4, 2, "%03d: integer, width 3, 0 = pad with zeros", "tea·····|·3.14|007", "the usual way to print order numbers or times"],
    [5, -1, "\\n ends the line: Printf never adds one itself", "tea·····|·3.14|007⏎", "Println adds a newline; Printf and Sprintf don't"],
    [-1, -1, 'Printf("%d", "seven")  →', "%!d(string=seven)", "a wrong type prints a %!-message instead of crashing; go vet catches it first"],
  ];
  const steps = [
    { caption: "<code>Printf</code> takes a <b>format string</b> and a list of arguments. It reads the format from left to right." },
    { caption: "A <b>verb</b> starts with <code>%</code>. <code>%-8s</code> takes the next argument (<code>\"tea\"</code>) and prints it as a string padded to 8 characters, on the right because of the <code>-</code> flag." },
    { caption: "Anything that isn't a verb, like <code>|</code>, is copied to the output unchanged." },
    { caption: "<code>%5.2f</code> takes <code>3.14159</code>: <b>.2</b> keeps two decimals (rounding), and <b>5</b> pads the result to five characters on the left." },
    { caption: "Another literal <code>|</code>." },
    { caption: "<code>%03d</code> takes <code>7</code>: an integer padded to width 3 with zeros, so <code>007</code>." },
    { caption: "<code>\\n</code> ends the line. <code>Printf</code> never adds a newline itself, which is why every format above ends in <code>\\n</code>." },
    { caption: "If an argument doesn't match its verb, fmt doesn't crash. It prints a <code>%!</code> message showing the verb and the value. <code>go vet</code> reports these before you run the program." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const [f, a, r, o, n] = st[i];
      fBoxes.forEach((b, k) => S.setClass(b, k === f ? (a >= 0 ? "box-accent" : "box-ok") : (f >= 0 && k < f ? "box-soft" : "box")));
      const used = f >= 0 ? [0, 1, 1, 2, 2, 3][f] : 0; // args consumed before this piece
      aBoxes.forEach((b, k) => S.setClass(b, k === a ? "box-accent" : k < used ? "box-soft" : "box"));
      if (f >= 0 && a >= 0) {
        S.show(arrow, true);
        const ax = fx[f] + pw[f] / 2, bx = 140 + a * 150;
        arrow.setAttribute("x1", bx); arrow.setAttribute("y1", 116); arrow.setAttribute("x2", ax); arrow.setAttribute("y2", 90);
      } else S.show(arrow, false);
      S.setText(rule, r);
      S.setText(out, o);
      S.setClass(out, i === 7 ? "t-red" : "t-head");
      S.setText(note, n);
    },
  };
});
