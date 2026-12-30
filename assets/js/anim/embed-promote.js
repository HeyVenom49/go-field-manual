/* Topic 15: embedded struct nested inside the outer struct; promotion of fields/methods; shadowing; no virtual dispatch. */
GuideAnim.register("embed-promote", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A User struct containing an embedded BaseModel; selectors resolving to promoted fields and methods");

  S.text(svg, 30, 34, "User", "t-head", "start");
  const outer = S.rect(svg, 30, 46, 330, 200, "box");
  S.text(svg, 50, 74, "BaseModel  (embedded)", "t-small", "start");
  const inner = S.rect(svg, 50, 84, 290, 96, "box-soft");
  const fId = S.text(svg, 66, 108, "ID         int", null, "start");
  const fCr = S.text(svg, 66, 132, "CreatedAt  time.Time", null, "start");
  const mAge = S.text(svg, 66, 160, "Age()      method", "t-accent", "start");
  const fEm = S.text(svg, 50, 212, "Email      string", null, "start");
  const outerM = S.text(svg, 50, 234, "", "t-accent", "start");

  const sel = S.text(svg, 390, 70, "", "t-head", "start");
  const res1 = S.text(svg, 390, 100, "", "t-accent", "start");
  const res2 = S.text(svg, 390, 124, "", "t-small", "start");
  const res3 = S.text(svg, 390, 146, "", "t-small", "start");
  const path = S.path(svg, "M386 70 C370 70 360 108 344 108", "accent", true);
  const cap = S.text(svg, 30, 280, "", "t-small", "start");

  const st = [
    { sel: "type User struct {", r: ["  BaseModel", "  Email string", "}"], hi: [] },
    { sel: "u.ID", r: ["→ u.BaseModel.ID", "promoted field", ""], hi: [fId], y: 108 },
    { sel: "u.Age(now)", r: ["→ u.BaseModel.Age(now)", "promoted method", "receiver is the BaseModel"], hi: [mAge], y: 160 },
    { sel: "u.Email", r: ["→ User's own field", "depth 0 beats depth 1", ""], hi: [fEm], y: 212 },
    { sel: "u.Channel()", r: ["→ User.Channel  (shadows)", "outer method wins;", "u.BaseModel.Channel() still works"], hi: [], outerM: "Channel()  method (outer)", y: 234 },
    { sel: "u.Send()  // promoted", r: ["Send calls b.Channel() inside", "→ BaseModel.Channel, not User's!", "no virtual dispatch"], hi: [mAge], outerM: "Channel()  method (outer)", bad: true, y: 160 },
    { sel: "var _ Ager = u", r: ["✓ User satisfies Ager", "promoted methods count toward", "the outer type's method set"], hi: [mAge], y: 160 },
  ];
  const steps = [
    { caption: "Embedding = a field with only a type, no name. The <code>User</code> struct literally <b>contains</b> a <code>BaseModel</code> value." },
    { caption: "<code>u.ID</code> is shorthand for <code>u.BaseModel.ID</code>. The field is <b>promoted</b> to the outer type." },
    { caption: "Methods are promoted too. <code>u.Age(now)</code> calls <code>BaseModel.Age</code>, and the receiver is the <b>inner BaseModel</b>, not the User." },
    { caption: "When you write <code>u.Name</code>, Go looks at the <b>shallowest level</b> first. User's own fields are level 0; promoted ones are level 1. Two promoted names at the same depth are ambiguous: a compile error, but only if you use the name." },
    { caption: "If <code>User</code> defines its own <code>Channel()</code>, it <b>shadows</b> the promoted one. The inner method is still reachable explicitly." },
    { caption: "This is <b>not inheritance</b>: a promoted method calling <code>b.Channel()</code> runs BaseModel's version, because its receiver is a BaseModel, and Go never looks up an override on the outer type (no virtual methods). Use an interface field if you need that kind of hook." },
    { caption: "Promoted methods are part of the outer type's method set, so <code>User</code> satisfies interfaces that <code>BaseModel</code> satisfies. Embed a <code>*T</code> to promote its pointer methods too." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(sel, s.sel);
      S.setText(res1, s.r[0]); S.setText(res2, s.r[1]); S.setText(res3, s.r[2]);
      S.setClass(res1, s.bad ? "t-red" : "t-accent");
      [fId, fCr, mAge, fEm].forEach((t) => S.setClass(t, s.hi.includes(t) ? "t-head t-accent" : t === mAge ? "t-accent" : ""));
      S.setText(mAge, i === 4 || i === 5 ? "Channel(), Send()  methods" : "Age()      method");
      S.setText(outerM, s.outerM || "");
      S.setClass(outerM, i === 4 ? "t-head t-accent" : "t-accent");
      S.setClass(inner, i === 1 || i === 2 || i === 6 ? "box-accent" : i === 5 ? "box-warn" : "box-soft");
      S.setClass(outer, i === 6 ? "box-ok" : "box");
      S.show(path, !!s.y);
      if (s.y) path.setAttribute("d", "M386 70 C366 70 360 " + s.y + " 344 " + s.y);
      S.setText(cap, ["", "u.ID == u.BaseModel.ID", "", "Logger.Prefix + Metrics.Prefix → ambiguous svc.Prefix", "", "embedding ≠ subclassing", ""][i]);
    },
  };
});
