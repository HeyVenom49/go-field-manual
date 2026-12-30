/* Topic 12: values vs pointers — copying a struct, sharing through an address, and nil. */
GuideAnim.register("pointer-boxes", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "Memory boxes showing a struct, a pointer to it, a copy, and a nil pointer");

  const box = (x, y, w, name, addr) => {
    const g = S.g(svg);
    S.text(g, x, y - 10, name, "t-head", "start");
    const r = S.rect(g, x, y, w, 56, "box");
    const t = S.text(g, x + w / 2, y + 22, "");
    const t2 = S.text(g, x + w / 2, y + 42, "", "t-small");
    if (addr) S.text(g, x + w, y - 10, addr, "t-small", "end");
    return { g, r, t, t2 };
  };
  const u = box(30, 40, 230, "u  User", "addr 0xc000010");
  const p = box(380, 40, 170, "p  *User", "");
  const c = box(30, 170, 230, "c := u  (copy)", "addr 0xc000040");
  const fnFrame = box(380, 170, 270, "normalize(u *User)", "");
  const nilB = box(380, 170, 170, "var q *User", "");

  const pArrow = S.path(svg, "M380 68 C330 68 310 68 264 68", "accent", true);
  const fnArrow = S.path(svg, "M380 198 C330 150 300 110 264 92", "accent", true);
  const nilMark = S.text(svg, 600, 198, "→ nothing", "t-red", "start");
  const msg = S.text(svg, 30, 272, "", "t-accent", "start");

  const steps = [
    { caption: "<code>u := User{Email: \"Asha@X.io\"}</code>: the struct's fields live in one block of memory at some address." },
    { caption: "<code>p := &amp;u</code>: <code>p</code> is a <b>pointer</b>. It stores only u's <b>address</b> (8 bytes), not a copy of the data." },
    { caption: "<code>p.Email = \"asha@x.io\"</code> (shorthand for <code>(*p).Email</code>) follows the address and changes <code>u</code> itself." },
    { caption: "<code>c := u</code> copies the <b>whole struct</b> into a new block. Changing <code>c</code> doesn't affect <code>u</code>, and the reverse is also true." },
    { caption: "Calling <code>normalize(&amp;u)</code> copies only the 8-byte address into the function's parameter. The function edits the caller's struct through it, cheaply, even for big structs." },
    { caption: "A pointer's zero value is <code>nil</code>: it points at nothing. Reading <code>q.Email</code> follows nothing and <b>panics</b> with \"invalid memory address or nil pointer dereference\". Check <code>if q != nil</code> first." },
  ];
  return {
    svg,
    steps,
    render(i) {
      S.setText(u.t, i >= 2 ? "Email: \"asha@x.io\"" : "Email: \"Asha@X.io\"");
      S.setText(u.t2, "ID: 1");
      S.setClass(u.r, i === 2 || i === 4 ? "box-accent" : "box");
      S.show(p.g, i >= 1 && i <= 3);
      S.setText(p.t, "0xc000010");
      S.setText(p.t2, "8 bytes");
      S.show(pArrow, i >= 1 && i <= 3);
      S.show(c.g, i === 3);
      S.setText(c.t, "Email: \"asha@x.io\"");
      S.setText(c.t2, "independent copy");
      S.show(fnFrame.g, i === 4);
      S.setText(fnFrame.t, "u = 0xc000010");
      S.setText(fnFrame.t2, "only the address was copied");
      S.show(fnArrow, i === 4);
      S.show(nilB.g, i === 5);
      S.setText(nilB.t, "nil");
      S.setClass(nilB.r, "box-red");
      S.show(nilMark, i === 5);
      S.setText(msg, ["", "p == &u", "*p and u are the same memory", "c is separate: c.Email = \"x\" leaves u alone", "normalize(&u) modifies u", "q.Email → panic: nil pointer dereference"][i]);
      S.setClass(msg, i === 5 ? "t-red" : "t-accent");
    },
  };
});
