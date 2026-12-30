/* Topic 57: Go layouts are written with one fixed reference time; each piece of it names a field. */
GuideAnim.register("time-layout", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Go formats dates with a reference time, Monday January 2 15:04:05 MST 2006. Each part of it stands for one field: 2006 is the year, 01 the month, 02 the day, 15 the hour. A layout is that reference time written the way you want your output to look");

  S.text(svg, 20, 26, "the reference time", "t-small", "start");
  // [text, field name, mnemonic number]
  const ref = [["Mon", "weekday", ""], ["Jan", "month", "1"], ["2", "day", "2"], ["15", "hour", "3"], ["04", "minute", "4"], ["05", "second", "5"], ["2006", "year", "6"], ["-0700", "zone", "7"]];
  const rw = [56, 56, 40, 48, 48, 48, 70, 70];
  const rBoxes = [], rNum = [], rName = [];
  let x = 20;
  ref.forEach(([t, name, num], k) => {
    rBoxes.push(S.rect(svg, x, 36, rw[k], 36, "box"));
    S.text(svg, x + rw[k] / 2, 59, t, "t-head");
    rName.push(S.text(svg, x + rw[k] / 2, 88, name, "t-small"));
    rNum.push(S.text(svg, x + rw[k] / 2, 106, num, "t-accent"));
    x += rw[k] + 8;
  });

  S.text(svg, 20, 150, "layout", "t-small", "start");
  const layout = S.text(svg, 110, 150, "", "t-head", "start");
  S.text(svg, 20, 190, "t.Format", "t-small", "start");
  const sample = S.text(svg, 110, 190, "", "t-small", "start");
  S.rect(svg, 100, 206, 540, 40, "box-soft");
  const out = S.text(svg, 112, 232, "", "t-head", "start");
  const note = S.text(svg, 20, 290, "", "t-small", "start");

  // [highlighted ref fields, show numbers, layout, output, red?, note]
  const st = [
    [[], false, "", "", false, "Mon Jan 2 15:04:05 MST 2006: one specific moment, not a pattern of codes"],
    [[1, 2, 3, 4, 5, 6, 7], true, "01/02 03:04:05PM '06 -0700", "", false, "in American order the fields count 1 2 3 4 5 6 7: an easy way to remember it"],
    [[6, 1, 2], false, "2006-01-02", "2026-03-07", false, "write the reference date the way your output should look"],
    [[2, 1, 6], false, "02/01/2006", "07/03/2026", false, "day/month/year: just reorder the pieces"],
    [[3, 4], false, "3:04 PM", "2:05 PM", false, "15 is the 24-hour clock; 3 is the 12-hour clock with PM"],
    [[], false, "YYYY-MM-DD", "YYYY-MM-DD", true, "letters that aren't part of the reference time are copied literally"],
    [[6, 2, 1], false, "2006-02-01", "2026-07-03", true, "02 is the day and 01 the month: swapping them gives a wrong date (go vet warns)"],
  ];
  const steps = [
    { caption: "Most languages format dates with codes like <code>YYYY-MM-DD</code>. Go uses one <b>reference time</b> instead: Monday, January 2, 15:04:05, 2006, in zone MST (-0700)." },
    { caption: "Written in American order it counts up: month <b>1</b>, day <b>2</b>, hour <b>3</b> (15 on a 24-hour clock), minute <b>4</b>, second <b>5</b>, year <b>6</b>, zone <b>-7</b>." },
    { caption: "To format, write the reference time the way you want the output to look. <code>2006-01-02</code> means year, month, day. Formatting March 7, 2026 gives <code>2026-03-07</code>." },
    { caption: "Want day/month/year? Reorder the pieces: <code>02/01/2006</code> gives <code>07/03/2026</code>." },
    { caption: "<code>15</code> is the hour on a 24-hour clock; <code>3</code> is the 12-hour clock, and <code>PM</code> adds AM/PM." },
    { caption: "<code>YYYY-MM-DD</code> contains no part of the reference time, so it's printed literally. This is the most common first mistake." },
    { caption: "The subtle one: <code>2006-02-01</code> swaps day and month. It still compiles and prints a real-looking (wrong) date. <code>go vet</code> flags exactly this layout." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const [hi, nums, l, o, red, n] = st[i];
      rBoxes.forEach((b, k) => S.setClass(b, hi.includes(k) ? (red ? "box-warn" : "box-accent") : "box"));
      rNum.forEach((t) => S.show(t, nums));
      S.setText(layout, l ? `"${l}"` : "");
      S.setText(sample, l ? "time.Date(2026, time.March, 7, 14, 5, 9, 0, time.UTC)" : "");
      S.setText(out, o);
      S.setClass(out, red ? "t-red" : "t-head");
      S.setText(note, n);
    },
  };
});
