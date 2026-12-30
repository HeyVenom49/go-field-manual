import { test, expect, describe, beforeEach, afterEach, jest } from "bun:test";
const { Stepper, controlsHTML, register, registry } = require("../../assets/js/stepper.js");

const steps = [{ caption: "a" }, { caption: "b" }, { caption: "c" }];

describe("Stepper", () => {
  test("starts at 0 and calls onChange once on creation", () => {
    const seen = [];
    const s = Stepper(steps, (i) => seen.push(i));
    expect(s.index).toBe(0);
    expect(seen).toEqual([0]);
  });
  test("next advances and returns false at the end", () => {
    const s = Stepper(steps, () => {});
    expect(s.next()).toBe(true);
    expect(s.next()).toBe(true);
    expect(s.index).toBe(2);
    expect(s.next()).toBe(false);
    expect(s.index).toBe(2);
  });
  test("prev at 0 stays at 0 without calling onChange", () => {
    let calls = 0;
    const s = Stepper(steps, () => calls++);
    s.prev();
    expect(s.index).toBe(0);
    expect(calls).toBe(1);
  });
  test("goto clamps into range", () => {
    const s = Stepper(steps, () => {});
    s.goto(99); expect(s.index).toBe(2);
    s.goto(-5); expect(s.index).toBe(0);
  });
  test("reset returns to 0 and stops playing", () => {
    const s = Stepper(steps, () => {});
    s.goto(2); s.play(1000); s.reset();
    expect(s.index).toBe(0);
    expect(s.playing).toBe(false);
  });
  test("onChange receives the step object", () => {
    let got = null;
    const s = Stepper(steps, (i, step) => { got = step; });
    s.next();
    expect(got).toBe(steps[1]);
  });
  test("empty steps does not throw", () => {
    const s = Stepper([], () => {});
    expect(s.next()).toBe(false);
    expect(s.index).toBe(0);
  });
});

describe("Stepper play", () => {
  beforeEach(() => jest.useFakeTimers());
  afterEach(() => jest.useRealTimers());

  test("advances on each tick and stops at the end", () => {
    const s = Stepper(steps, () => {});
    s.play(100);
    expect(s.playing).toBe(true);
    jest.advanceTimersByTime(100); expect(s.index).toBe(1);
    jest.advanceTimersByTime(100); expect(s.index).toBe(2);
    jest.advanceTimersByTime(100);
    expect(s.playing).toBe(false);
    expect(s.index).toBe(2);
  });
  test("stops playing as soon as the last step is reached", () => {
    const s = Stepper(steps, () => {});
    let states = [];
    s.onPlayState = (on) => states.push(on);
    s.play(100);
    jest.advanceTimersByTime(200);
    expect(s.index).toBe(2);
    expect(s.playing).toBe(false);
    expect(states).toEqual([true, false]);
  });
  test("play from the last step restarts from 0", () => {
    const s = Stepper(steps, () => {});
    s.goto(2); s.play(100);
    expect(s.index).toBe(0);
    s.pause();
  });
  test("pause stops advancing", () => {
    const s = Stepper(steps, () => {});
    s.play(100); s.pause();
    jest.advanceTimersByTime(500);
    expect(s.index).toBe(0);
  });
  test("manual next while playing keeps playing", () => {
    const s = Stepper(steps, () => {});
    s.play(100); s.next();
    expect(s.playing).toBe(true);
    s.pause();
  });
});

describe("controls", () => {
  test("every control has an accessible label and the caption is live", () => {
    const html = controlsHTML();
    for (const label of ["Play", "Next step", "Previous step", "Reset"]) {
      expect(html).toContain(`aria-label="${label}"`);
    }
    expect(html).toContain('aria-live="polite"');
    expect(html).toContain("<select");
  });
  test("register stores factories by name", () => {
    const f = () => ({ steps: [], render() {} });
    register("demo-x", f);
    expect(registry["demo-x"]).toBe(f);
  });
});

describe("S.setClass", () => {
  test("keeps hide and fade flags when changing the style class", () => {
    const { S } = require("../../assets/js/stepper.js");
    const classes = new Set(["box", "hide", "fade"]);
    const el = {
      classList: { contains: (c) => classes.has(c) },
      setAttribute: (k, v) => { classes.clear(); v.split(" ").filter(Boolean).forEach((c) => classes.add(c)); },
    };
    S.setClass(el, "box-accent");
    expect([...classes].sort()).toEqual(["box-accent", "fade", "hide"]);
  });
});
