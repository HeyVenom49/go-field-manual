/* Topic 13: value receiver works on a copy (change lost); pointer receiver works on the original. */
GuideAnim.register("method-receivers", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 300, "Calling a value-receiver method copies the struct; a pointer-receiver method edits the original");

  const block = (x, y, title, cls) => {
    const g = S.g(svg);
    S.text(g, x, y - 10, title, "t-head", "start");
    const r = S.rect(g, x, y, 220, 72, cls || "box");
    const l1 = S.text(g, x + 14, y + 26, "", null, "start");
    const l2 = S.text(g, x + 14, y + 50, "", null, "start");
    return { g, r, l1, l2 };
  };
  const caller = block(30, 50, "o  (in main)");
  const frame = block(400, 50, "");
  const arrow = S.arrow(svg, 252, 86, 396, 86, "accent");
  const arrowLab = S.text(svg, 324, 74, "", "t-small");
  const back = S.path(svg, "M400 112 C340 160 300 160 252 112", "accent", true);
  const code = S.text(svg, 30, 190, "", "t-accent", "start");
  const res = S.text(svg, 30, 218, "", null, "start");
  const res2 = S.text(svg, 30, 242, "", "t-small", "start");

  const steps = [
    { caption: "An <code>Order</code> value lives in <code>main</code> with <code>paid: false</code>." },
    { caption: "<code>o.BrokenMarkPaid()</code> has a <b>value receiver</b> <code>(o Order)</code>. Calling it copies the whole struct into the method's own variable." },
    { caption: "The method sets <code>paid = true</code>, but only on its <b>copy</b>." },
    { caption: "The method returns and the copy is thrown away. The caller's order is still <code>paid: false</code>: the change is silently lost. <code>go vet</code> won't warn you." },
    { caption: "<code>o.MarkPaid()</code> has a <b>pointer receiver</b> <code>(o *Order)</code>. Only the 8-byte address is copied, and Go takes <code>&amp;o</code> for you automatically." },
    { caption: "Writing <code>o.paid = true</code> goes through the pointer and changes the caller's order. Use pointer receivers when a method mutates the struct, when the struct is large, or when it contains a mutex." },
    { caption: "<b>Method sets:</b> a <code>*Order</code> can call both kinds of method, but a plain <code>Order</code> value stored in an interface only has the value-receiver methods. So <code>*Order</code> satisfies an interface needing <code>MarkPaid</code>, and <code>Order</code> doesn't (Topic 14). Rule of thumb: if any method needs a pointer, make them all pointer receivers." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const callerPaid = i >= 5 ? "true" : "false";
      S.setText(caller.l1, "ID: 42   Items: [2]");
      S.setText(caller.l2, "paid: " + callerPaid);
      S.setClass(caller.r, i === 5 ? "box-ok" : i === 3 ? "box-warn" : "box");
      const valueCall = i >= 1 && i <= 3;
      const ptrCall = i === 4 || i === 5;
      S.show(frame.g, valueCall || ptrCall);
      S.setText(frame.g.querySelector("text"), valueCall ? "o  (copy inside BrokenMarkPaid)" : "o  *Order (inside MarkPaid)");
      if (valueCall) {
        S.setText(frame.l1, "ID: 42   Items: [2]");
        S.setText(frame.l2, "paid: " + (i >= 2 ? "true" : "false"));
        S.setClass(frame.r, i === 3 ? "box-soft" : i === 2 ? "box-accent" : "box");
        S.fade(frame.g, i === 3);
      } else if (ptrCall) {
        S.setText(frame.l1, "address of main's o");
        S.setText(frame.l2, i === 5 ? "o.paid = true  ✓" : "");
        S.setClass(frame.r, "box-accent");
        S.fade(frame.g, false);
      }
      S.show(arrow, valueCall || ptrCall);
      S.setText(arrowLab, valueCall ? "copy struct" : ptrCall ? "copy address" : "");
      S.show(back, i === 5);
      S.setText(code, ["o := NewOrder(42)", "o.BrokenMarkPaid()   // func (o Order)", "o.paid = true   // on the copy", "fmt.Println(o.paid)   // false", "o.MarkPaid()   // func (o *Order)", "fmt.Println(o.paid)   // true", "var _ Payable = &Order{}   // ok;  Order{} wouldn't compile"][i]);
      S.setText(res, ["", "value receiver = copy", "", "change lost", "pointer receiver = shared", "change kept", "method set of Order: value methods only"][i]);
      S.setText(res2, ["", "", "", "the copy is discarded on return", "", "", "method set of *Order: value + pointer methods"][i]);
      S.setClass(res, i === 3 ? "t-red" : "");
    },
  };
});
