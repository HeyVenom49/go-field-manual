/* Topic 44: malicious input vs string-concatenated SQL and a parameterized query; then the same for HTML with html/template. */
GuideAnim.register("owasp-attack", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A malicious input hitting string-concatenated SQL versus a parameterized query, then an XSS payload rendered by text/template versus html/template");

  const atk = S.rect(svg, 20, 30, 640, 50, "box-red");
  S.text(svg, 40, 50, "attacker input", "t-small", "start");
  const atkT = S.text(svg, 40, 70, "", "t-red", "start");

  const left = S.rect(svg, 20, 110, 310, 120, "box");
  const lH = S.text(svg, 175, 132, "", "t-head");
  const l1 = S.text(svg, 36, 162, "", "t-small", "start");
  const l2 = S.text(svg, 36, 184, "", "t-small", "start");
  const lR = S.text(svg, 175, 214, "", "t-red");
  const right = S.rect(svg, 350, 110, 310, 120, "box");
  const rH = S.text(svg, 505, 132, "", "t-head");
  const r1 = S.text(svg, 366, 162, "", "t-small", "start");
  const r2 = S.text(svg, 366, 184, "", "t-small", "start");
  const rR = S.text(svg, 505, 214, "", "t-accent");
  const aL = S.arrow(svg, 175, 82, 175, 108, "red");
  const aR = S.arrow(svg, 505, 82, 505, 108, "accent");
  const note = S.text(svg, 20, 270, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 292, "", "t-small", "start");

  const sqlIn = "nobody@example.com' OR '1'='1";
  const xssIn = '<img src=x onerror="steal(document.cookie)">';
  const st = [
    { a: sqlIn, lh: "", rh: "", n: ["user input is attacker-controlled: a login or search box", "the quote is the trick: it ends the SQL string literal"] },
    { a: sqlIn, lh: '"… WHERE email = \'" + input + "\'"', l: ["WHERE email = 'nobody@example.com'", "   OR '1'='1'      ← now SQL!"], lr: "2 rows: every user leaked", bad: true, n: ["concatenation: the database can't tell code from data", "OR '1'='1' is true for every row"] },
    { a: sqlIn, lh: '"… WHERE email = \'" + input + "\'"', l: ["WHERE email = 'nobody@example.com'", "   OR '1'='1'      ← now SQL!"], lr: "2 rows: every user leaked", bad: true, rh: 'Query(ctx, "… WHERE email = $1", input)', r: ["SQL text:  WHERE email = $1", "value $1:  the whole string, as data"], rr: "0 rows: no such email", good: true, n: ["placeholders send SQL and values separately", "the input can only ever be compared, never executed"] },
    { a: xssIn, lh: "text/template / string building", l: ['<p>Review by <img src=x', '  onerror="steal(document.cookie)"></p>'], lr: "browser runs the script", bad: true, rh: "html/template", r: ["<p>Review by &lt;img src=x", "  onerror=&#34;steal(…)&#34;&gt;</p>"], rr: "shown as harmless text", good: true, n: ["the same idea for HTML: never mix untrusted data into markup raw", "html/template escapes by context: text, attribute, URL, JS"] },
  ];
  const steps = [
    { caption: "The attacker types a value with a <b>single quote</b> into a search box. To your code it's just a string, but the quote has meaning in SQL." },
    { caption: "With <b>string concatenation</b> the quote closes the literal and <code>OR '1'='1'</code> becomes part of the query. It's true for every row, so the query returns every user. Data and code got mixed." },
    { caption: "With a <b>placeholder</b> (<code>$1</code>) the SQL text and the value travel separately. The database compares the whole input as one string, so injection is impossible. Topic 37 ran this against real Postgres: 2 rows vs 0." },
    { caption: "<b>XSS</b> is the same mistake in HTML. Raw output turns the input into a live <code>&lt;img onerror&gt;</code> that steals cookies. <code>html/template</code> escapes it for its exact context, so the browser shows it as text." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(atkT, s.a);
      S.setText(lH, s.lh || ""); S.setText(l1, s.l ? s.l[0] : ""); S.setText(l2, s.l ? s.l[1] : ""); S.setText(lR, s.lr || "");
      S.setText(rH, s.rh || ""); S.setText(r1, s.r ? s.r[0] : ""); S.setText(r2, s.r ? s.r[1] : ""); S.setText(rR, s.rr || "");
      S.setClass(left, s.bad ? "box-red" : "box-soft");
      S.setClass(right, s.good ? "box-ok" : "box-soft");
      S.show(aL, !!s.bad); S.show(aR, !!s.good);
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
