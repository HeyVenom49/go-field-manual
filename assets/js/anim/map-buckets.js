/* Topic 10: how a Go map finds a key (hash → group → slot), why iteration order is random,
   growth, and why concurrent writes crash. Simplified view of the Swiss-table design (Go 1.24+). */
GuideAnim.register("map-buckets", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A hash map placing keys into groups of slots, looking them up, growing, and crashing on concurrent writes");
  const G = 4, SLOTS = 4;

  // key input + hash
  const keyBox = S.rect(svg, 20, 30, 120, 36, "box");
  const keyT = S.text(svg, 80, 48, "");
  const hashArrow = S.arrow(svg, 140, 48, 180, 48, "accent");
  const hashBox = S.rect(svg, 185, 30, 150, 36, "box-soft");
  const hashT = S.text(svg, 260, 48, "", "t-small");
  S.text(svg, 260, 20, "hash(key)", "t-small");

  // groups
  const groups = Array.from({ length: G }, (_, gi) => {
    const y = 110 + gi * 48;
    const lab = S.text(svg, 60, y + 20, "group " + gi, "t-small");
    const slots = Array.from({ length: SLOTS }, (_, si) => {
      const box = S.rect(svg, 110 + si * 108, y, 100, 38, "box-soft");
      const t = S.text(svg, 160 + si * 108, y + 19, "", "t-small");
      return { box, t };
    });
    return { lab, slots };
  });
  const picker = S.arrow(svg, 200, 68, 104, 129, "accent");
  const note = S.text(svg, 350, 48, "", "t-small", "start");
  const crash = S.g(svg);
  S.rect(crash, 120, 120, 440, 120, "box-red");
  S.text(crash, 340, 150, "goroutine A: m[k] = 1     goroutine B: m[k] = 2", "t-small");
  S.text(crash, 340, 185, "fatal error: concurrent map writes", "t-head t-red");
  S.text(crash, 340, 214, "the whole process exits (can't recover())", "t-small");

  const E = (k, v) => k + ": " + v;
  // contents per step: [group][slot] = text
  const empty = () => Array.from({ length: G }, () => Array(SLOTS).fill(""));
  const c1 = empty(); c1[2][0] = E("asha", 3);
  const c2 = empty(); c2[2][0] = E("asha", 3); c2[0][0] = E("ravi", 1);
  const c3 = empty(); c3[2][0] = E("asha", 3); c3[0][0] = E("ravi", 1); c3[2][1] = E("meera", 7);
  const order1 = empty(); order1[2][0] = E("asha", 3); order1[0][0] = E("ravi", 1); order1[2][1] = E("meera", 7); order1[3][2] = E("dev", 2);

  const st = [
    { c: empty(), key: "", hash: "", note: "" },
    { c: c1, key: "\"asha\"", hash: "…1110", g: 2, slot: [2, 0], note: "upper hash bits → group 2" },
    { c: c2, key: "\"ravi\"", hash: "…0100", g: 0, slot: [0, 0], note: "upper hash bits → group 0" },
    { c: c3, key: "\"meera\"", hash: "…0010", g: 2, slot: [2, 1], note: "group 2 again: next free slot" },
    { c: c3, key: "\"meera\"", hash: "…0010", g: 2, slot: [2, 1], probe: [2, 0], note: "check tags in group 2 → found 7" },
    { c: c3, key: "\"zoe\"", hash: "…0001", g: 1, note: "group 1 empty → zero value, ok=false" },
    { c: order1, key: "range m", hash: "", note: "start at a random group each time" },
    { c: order1, key: "", hash: "", grow: true, note: "too full → bigger table, rehash" },
    { c: order1, key: "", hash: "", crash: true, note: "" },
  ];
  const steps = [
    { caption: "A map is a <b>hash table</b>. Here, 4 groups with 4 slots each (Go 1.24+ uses \"Swiss tables\": groups of 8 slots plus a small control word per group)." },
    { caption: "<code>m[\"asha\"] = 3</code>: Go hashes the key with a per-map random seed. Part of the hash (the upper bits) chooses a <b>group</b>, and the entry lands in a free slot." },
    { caption: "<code>m[\"ravi\"] = 1</code> hashes to a different group." },
    { caption: "<code>m[\"meera\"] = 7</code> lands in group 2 too, a <b>collision</b>. It just takes the next free slot. The low 7 bits of the hash are stored as a tag, so lookups can skip non-matching slots quickly." },
    { caption: "Lookup <code>m[\"meera\"]</code>: hash, go to group 2, compare tags, then compare the full key only where the tag matches. On average this is O(1), independent of map size." },
    { caption: "Lookup a missing key: nothing matches, so you get the <b>zero value</b> (0). Use <code>v, ok := m[k]</code> to tell \"missing\" from \"stored 0\"." },
    { caption: "<code>for k, v := range m</code> starts at a <b>random</b> position on purpose, so code can't depend on order. Sort the keys if you need a stable order." },
    { caption: "When the table gets too full, Go makes a bigger one and moves the entries over (a bit at a time, to avoid long pauses). This is why you can't take the address of a map entry: <code>&amp;m[k]</code> won't compile, because entries move." },
    { caption: "Maps have <b>no lock inside</b>. If two goroutines write at once (or one writes while another reads), the runtime notices and kills the program with a fatal error. Protect shared maps with <code>sync.Mutex</code>/<code>RWMutex</code>, or use <code>sync.Map</code> for some read-mostly cases." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.setText(keyT, s.key);
      S.setText(hashT, s.hash ? "0x9f…" + s.hash : "");
      S.show(hashArrow, !!s.hash);
      S.show(picker, s.g !== undefined);
      if (s.g !== undefined) picker.setAttribute("y2", String(110 + s.g * 48 + 19));
      S.setText(note, s.note);
      groups.forEach((g, gi) => {
        S.setText(g.lab, s.grow ? "group " + gi + " (of 8)" : "group " + gi);
        g.slots.forEach((sl, si) => {
          const txt = s.c[gi][si];
          S.setText(sl.t, txt);
          let cls = txt ? "box" : "box-soft";
          if (s.g === gi && !txt) cls = "box-soft";
          if (s.slot && s.slot[0] === gi && s.slot[1] === si) cls = i === 4 ? "box-ok" : "box-accent";
          if (s.probe && s.probe[0] === gi && s.probe[1] === si) cls = "box-warn";
          if (i === 5 && gi === 1) cls = "box-warn";
          if (i === 6 && txt) cls = "box-accent";
          S.setClass(sl.box, cls);
          S.fade(sl.box, !!s.crash);
        });
        S.fade(g.lab, !!s.crash);
      });
      S.setClass(keyBox, s.key ? "box-accent" : "box");
      S.show(crash, !!s.crash);
    },
  };
});
