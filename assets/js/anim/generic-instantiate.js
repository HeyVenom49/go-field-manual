/* Topic 16: one generic definition, instantiated for several types; constraint check rejects a bad type. */
GuideAnim.register("generic-instantiate", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A generic Sum function definition being instantiated for int and Cents and rejecting string");

  const def = S.rect(svg, 30, 30, 300, 110, "box");
  S.text(svg, 46, 54, "func Sum[T Number](xs []T) T {", null, "start");
  S.text(svg, 46, 78, "    var total T", null, "start");
  S.text(svg, 46, 100, "    for … { total += x }", null, "start");
  S.text(svg, 46, 122, "}", null, "start");
  const cons = S.rect(svg, 380, 30, 270, 110, "box-soft");
  S.text(svg, 396, 54, "type Number interface {", null, "start");
  const consT = S.text(svg, 396, 82, "    ~int | ~int64 | ~float64", "t-accent", "start");
  S.text(svg, 396, 110, "}", null, "start");
  const consArrow = S.arrow(svg, 336, 54, 376, 54, "accent");

  const call = S.text(svg, 30, 176, "", "t-head", "start");
  const check = S.text(svg, 380, 176, "", "t-accent", "start");
  const inst = S.rect(svg, 30, 194, 300, 80, "box-accent");
  const instT1 = S.text(svg, 46, 218, "", null, "start");
  const instT2 = S.text(svg, 46, 242, "", "t-small", "start");
  const instT3 = S.text(svg, 46, 262, "", "t-small", "start");
  const note = S.text(svg, 380, 210, "", "t-small", "start");
  const note2 = S.text(svg, 380, 232, "", "t-small", "start");
  const note3 = S.text(svg, 380, 254, "", "t-small", "start");

  const st = [
    { call: "", check: "", inst: null, n: ["T is a type parameter.", "Number is its constraint:", "the allowed types + operations"] },
    { call: "Sum([]int{1, 2, 3})", check: "T = int  (inferred)", inst: ["Sum[int](xs []int) int", "int satisfies ~int ✓", ""], n: ["The compiler infers T", "from the argument type.", ""] },
    { call: "Sum([]float64{0.5, 0.25})", check: "T = float64 ✓", inst: ["Sum[float64](xs []float64) float64", "a separate instantiation", ""], n: ["Same source code,", "type-checked for float64.", ""] },
    { call: "Sum([]Cents{49900, 1250})", check: "T = Cents ✓ (via ~int64)", inst: ["Sum[Cents](xs []Cents) Cents", "type Cents int64", "~int64 means: underlying type int64"], n: ["Without the ~, only int64 itself", "would match. Named types like", "Cents need ~ in the constraint."] },
    { call: "Sum([]string{\"a\"})", check: "✗ compile error", bad: true, inst: ["string does not satisfy Number", "(string missing in ~int | ~int64 | ~float64)", ""], n: ["Errors appear at compile time,", "not at run time like with any", "and type assertions."] },
    { call: "How it compiles", check: "GC shape stenciling", inst: ["one copy per \"GC shape\"", "int, int64, Cents: one shape (8-byte int)", "all pointer types share one shape"], n: ["+ a dictionary passed at run time", "with type info. Fewer copies than", "C++ templates; calls can be indirect."] },
  ];
  const steps = [
    { caption: "A generic function declares <b>type parameters</b> in square brackets. The <b>constraint</b> (an interface) lists which types are allowed, and therefore which operations (like <code>+=</code>) the body may use." },
    { caption: "At the call site Go usually <b>infers</b> <code>T</code> from the arguments. Here <code>T = int</code>, so this call uses <code>Sum[int]</code>." },
    { caption: "Another call with <code>float64</code> makes another version of the function (an <b>instantiation</b>). No <code>any</code>, no wrapping values in interfaces, and no type assertions: the result is a real <code>float64</code>." },
    { caption: "A tilde <code>~int64</code> matches every type whose <b>underlying type</b> is <code>int64</code>, so your own <code>type Cents int64</code> works too." },
    { caption: "A type outside the constraint is rejected <b>at compile time</b>, with a message naming the missing type. That's the main win over <code>any</code>." },
    { caption: "Under the hood, Go compiles one version per <b>GC shape</b> (types with the same memory layout share code), and passes along a hidden table of type details. It's a balance between program size and speed." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(call, s.call); S.setText(check, s.check);
      S.setClass(check, s.bad ? "t-red" : "t-accent");
      S.show(inst, !!s.inst);
      S.setClass(inst, s.bad ? "box-red" : i === 5 ? "box-soft" : "box-accent");
      const t = s.inst || ["", "", ""];
      S.setText(instT1, t[0]); S.setText(instT2, t[1]); S.setText(instT3, t[2]);
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]); S.setText(note3, s.n[2]);
      S.setClass(cons, i === 0 || i === 3 || i === 4 ? "box-accent" : "box-soft");
      S.setClass(consT, i === 4 ? "t-red" : "t-accent");
      S.show(consArrow, i === 0 || i === 4);
      S.setClass(def, i === 0 ? "box-accent" : "box");
    },
  };
});
