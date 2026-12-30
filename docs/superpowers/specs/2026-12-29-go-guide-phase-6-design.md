# Go Field Manual — Phase 6 design: fill the basic gaps

## Why
The user read the finished guide and said it "is missing a lot of basic things". When asked, they said "you pick". An audit of Topics 1–18 found these gaps:
- Reading input is never taught.
- fmt verbs are used everywhere but never explained.
- Dates and times are missing.
- Recursion is never taught.
- Defined types vs aliases, and anonymous structs, are not covered.
- strconv, regexp, sorting, math and random numbers are scattered or missing.
- There are no practice exercises.

## Goals
- Five new topics (56–60) in a new **Part 1B — Everyday Basics**, placed in the nav right after Part 1, so a learner following Next meets them after Pointers (12) and before Structs (13):
  - 56 Printing, Formatting & Reading Input
  - 57 Dates, Times & Durations
  - 58 Recursion
  - 59 Text Processing: strconv, regexp & unicode
  - 60 Sorting, Math & Random Numbers
- New sections in existing topics for gaps that belong there:
  - Topic 04 gains "Defined types and aliases".
  - Topic 13 gains "Anonymous structs".
- `practice.html`: 40 exercises across Parts 1, 1B, 2, 3 and 4.
  - Each exercise has a statement, a starter file, the tests, a hint and a solution.
  - The learner edits a starter under `code/practice/` and runs `go test` until it passes.
  - A "Solved" checkbox is saved in localStorage.
- Each new topic meets the same quality bar as Topics 1–55:
  - an animation;
  - runnable examples with captured output;
  - a real-world use case;
  - gotchas;
  - 10–12 interview questions;
  - a recap.

## Non-goals
- No renumbering of Topics 1–55.
  - Slugs key the "done" progress, quiz marks and every "Topic N" reference.
- No new dependencies, downloads or Docker.
- Parts 5–10 get no exercises (they're operational, and hard to test as small functions).

## Anti-goals
- Exercises whose tests pass on the untouched starter: those teach nothing.
- Solutions on the page that differ from the code that's tested.
- A topic order that puts the new basics at the end of the guide.

## Approaches considered
1. **Renumber and insert** (e.g. new 04, old 04 becomes 05). Truest order, but it breaks saved progress, marks, every cross-reference and all slugs. Rejected.
2. **Append as Part 11 at the end.** Safe, but the basics would come after system design. Rejected (anti-goal).
3. **New Part 1B, placed after Part 1 in the nav, numbered 56–60 (chosen).** Prev/Next follow the nav array order, so reading order is right, and nothing existing changes. The cost: numbers 56–60 sit between 12 and 13 in the sidebar. The part is labelled "Part 1B" so the jump is clearly deliberate.

Exercises: starters live in a nested module `code/practice` (its own go.mod, so the main `go test ./...` skips it). Solutions and the same tests live in `code/exercises` (the main module, tested by check.sh). Guards keep the two halves honest:
- the test files must be byte-identical in both places;
- every starter must fail its own tests.

## Left to the builder
The exact prose, the animation designs, which examples to run, and the Q&A wording, all at the existing quality bar. Version claims must be verified against `$GOROOT/api` or by compiling them.
