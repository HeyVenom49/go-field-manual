/* Animation system. Every animation is a list of steps; the Stepper moves between them
   and the animation's render(index, step) redraws its SVG for that step.

   An animation file registers a factory:
     GuideAnim.register("slice-append", (el) => {
       const S = GuideAnim.S, svg = S.svg(640, 260);
       ...build shapes...
       return { svg, steps: [{ caption: "..." }, ...], render(i, step) { ...show/hide... } };
     });
   Captions may contain simple HTML such as <code>. */
(function (root) {
  const BASE_MS = 1600;
  const registry = {};

  function Stepper(steps, onChange) {
    let timer = null;
    let interval = BASE_MS;
    const last = () => Math.max(0, steps.length - 1);
    const s = {
      index: 0,
      playing: false,
      goto(i) {
        const n = Math.min(Math.max(0, i), last());
        const changed = n !== s.index;
        s.index = n;
        if (changed) onChange(s.index, steps[s.index]);
        return changed;
      },
      next() {
        if (s.index >= last()) return false;
        return s.goto(s.index + 1);
      },
      prev() { return s.goto(s.index - 1); },
      reset() { s.pause(); s.goto(0); },
      play(ms) {
        if (ms) interval = ms;
        if (!steps.length) return;
        if (s.index >= last()) s.goto(0);
        s.pause();
        s.playing = true;
        timer = setInterval(() => { s.next(); if (s.index >= last()) s.pause(); }, interval);
        if (s.onPlayState) s.onPlayState(true);
      },
      pause() {
        if (timer) clearInterval(timer);
        timer = null;
        const was = s.playing;
        s.playing = false;
        if (was && s.onPlayState) s.onPlayState(false);
      },
      setInterval(ms) {
        interval = ms;
        if (s.playing) { s.pause(); s.play(ms); }
      },
    };
    onChange(0, steps[0]);
    return s;
  }

  function controlsHTML() {
    return (
      '<div class="anim-caption" aria-live="polite"></div>' +
      '<div class="anim-controls">' +
      '<button type="button" class="anim-reset" aria-label="Reset" title="Reset">↺</button>' +
      '<button type="button" class="anim-prev" aria-label="Previous step" title="Previous step (←)">⏮</button>' +
      '<button type="button" class="anim-play" aria-label="Play" title="Play / pause (Space)">▶</button>' +
      '<button type="button" class="anim-next" aria-label="Next step" title="Next step (→)">⏭</button>' +
      '<span class="anim-counter"></span>' +
      '<label class="anim-speed">Speed <select aria-label="Animation speed">' +
      '<option value="0.5">0.5×</option><option value="1" selected>1×</option><option value="2">2×</option>' +
      "</select></label>" +
      "</div>"
    );
  }

  function register(name, factory) { registry[name] = factory; }

  function mount(el, opts) {
    const name = el.dataset.anim;
    const factory = registry[name];
    if (!factory) {
      el.innerHTML = '<p class="anim-missing">animation missing: ' + String(name).replace(/</g, "&lt;") + "</p>";
      return null;
    }
    const anim = factory(el);
    const stage = document.createElement("div");
    stage.className = "anim-stage";
    stage.append(anim.svg);
    el.innerHTML = "";
    el.append(stage);
    el.insertAdjacentHTML("beforeend", controlsHTML());
    el.tabIndex = 0;
    if (!el.getAttribute("role")) el.setAttribute("role", "group");
    if (opts && opts.reducedMotion) el.classList.add("reduced");

    const caption = el.querySelector(".anim-caption");
    const counter = el.querySelector(".anim-counter");
    const playBtn = el.querySelector(".anim-play");
    const s = Stepper(anim.steps, (i, step) => {
      anim.render(i, step);
      caption.innerHTML = step ? step.caption : "";
      counter.textContent = (i + 1) + " / " + anim.steps.length;
    });
    s.onPlayState = (on) => {
      playBtn.textContent = on ? "⏸" : "▶";
      playBtn.setAttribute("aria-label", on ? "Pause" : "Play");
    };
    const speed = el.querySelector("select");
    const ms = () => BASE_MS / Number(speed.value);
    const toggle = () => (s.playing ? s.pause() : s.play(ms()));
    playBtn.addEventListener("click", toggle);
    el.querySelector(".anim-next").addEventListener("click", () => { s.pause(); s.next(); });
    el.querySelector(".anim-prev").addEventListener("click", () => { s.pause(); s.prev(); });
    el.querySelector(".anim-reset").addEventListener("click", () => s.reset());
    speed.addEventListener("change", () => s.setInterval(ms()));
    el.addEventListener("keydown", (e) => {
      if (e.target !== el) return; // let buttons and the select handle their own keys
      if (e.key === "ArrowRight") { e.preventDefault(); s.pause(); s.next(); }
      else if (e.key === "ArrowLeft") { e.preventDefault(); s.pause(); s.prev(); }
      else if (e.key === " ") { e.preventDefault(); toggle(); }
    });
    return s;
  }

  function mountAll(rootEl, opts) {
    const doc = rootEl || document;
    return [...doc.querySelectorAll(".anim[data-anim]")].map((el) => mount(el, opts || {}));
  }

  /* ---------- SVG helpers for animation files ---------- */
  const NS = "http://www.w3.org/2000/svg";
  let uid = 0;
  const S = {
    el(tag, attrs, parent) {
      const e = document.createElementNS(NS, tag);
      for (const [k, v] of Object.entries(attrs || {})) if (v != null) e.setAttribute(k, v);
      if (parent) parent.append(e);
      return e;
    },
    svg(w, h, label) {
      const id = "a" + (++uid);
      const svg = S.el("svg", { viewBox: `0 0 ${w} ${h}`, role: "img", "aria-label": label || "animation", "data-uid": id });
      const defs = S.el("defs", {}, svg);
      for (const [suffix, cls] of [["", "arrowhead"], ["-accent", "arrowhead-accent"], ["-red", "arrowhead-red"]]) {
        const m = S.el("marker", { id: id + suffix, viewBox: "0 0 10 10", refX: 9, refY: 5, markerWidth: 7, markerHeight: 7, orient: "auto-start-reverse" }, defs);
        S.el("path", { d: "M0,0 L10,5 L0,10 z", class: cls }, m);
      }
      return svg;
    },
    g(parent, attrs) { return S.el("g", attrs, parent); },
    rect(parent, x, y, w, h, cls, rx) { return S.el("rect", { x, y, width: w, height: h, rx: rx == null ? 3 : rx, class: cls || "box" }, parent); },
    text(parent, x, y, str, cls, anchor) {
      const t = S.el("text", { x, y, class: cls || null, "text-anchor": anchor || "middle", "dominant-baseline": "middle" }, parent);
      t.textContent = str;
      return t;
    },
    // arrow draws a line (or path when d is a string) with an arrowhead; variant "" | "accent" | "red".
    arrow(parent, x1, y1, x2, y2, variant) {
      const svg = parent.ownerSVGElement || parent;
      const id = svg.dataset.uid + (variant ? "-" + variant : "");
      return S.el("line", { x1, y1, x2, y2, class: variant ? "line-" + variant : "line", "marker-end": `url(#${id})` }, parent);
    },
    path(parent, d, variant, withHead) {
      const svg = parent.ownerSVGElement || parent;
      const id = svg.dataset.uid + (variant ? "-" + variant : "");
      return S.el("path", { d, class: variant ? "line-" + variant : "line", "marker-end": withHead === false ? null : `url(#${id})` }, parent);
    },
    show(el, on) { el.classList.toggle("hide", !on); return el; },
    fade(el, on) { el.classList.toggle("fade", !!on); return el; },
    // setClass swaps the style class but keeps visibility flags set by show()/fade().
    setClass(el, cls) {
      const keep = ["hide", "fade"].filter((c) => el.classList.contains(c));
      el.setAttribute("class", [cls, ...keep].join(" "));
      return el;
    },
    move(el, x, y) { el.setAttribute("data-move", ""); el.style.transform = `translate(${x}px, ${y}px)`; return el; },
    setText(el, str) { el.textContent = str; return el; },
  };

  const api = { Stepper, controlsHTML, register, registry, mount, mountAll, S, BASE_MS };
  root.GuideAnim = api;
  if (typeof module !== "undefined") module.exports = api;
})(typeof window !== "undefined" ? window : globalThis);
