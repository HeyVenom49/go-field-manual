# Plain Wording Rewrite Implementation Plan

> Executed inline (superpowers:executing-plans), approved by the user: "yeah this level is good, do the rest".

**Goal:** Rewrite all prose in the guide to the level of the approved Topic 25 sample.
**Spec:** docs/superpowers/specs/2026-12-30-plain-wording-design.md
**Reference sample:** topics/25-context.html (approved 2026-12-30).

## Global Constraints
- Wording changes only. Code, outputs, tests, section ids/order, Q&A count and levels, links, figures: unchanged.
- Every interview answer starts with "<b>Short answer:</b> …".
- Animation captions reworded to the same level; SVG labels left alone unless they're jargon-heavy.
- `./check.sh` exits 0 after every batch; `--browser` at the end.

## Tool (scratchpad, throwaway)
`rw.py extract <slug>` prints the page's <main> with every <figure> and every <pre> replaced by a numbered marker, so only prose is rewritten.
`rw.py apply <slug> <file>` puts the markers back and refuses to write unless: every marker is used exactly once; Q&A count and levels are identical; section ids identical and in order; the set of hrefs identical; an aside.js-note is present; "Short answer:" appears in every answer.

## Tasks (one per Part)
1. Part 0–1: topics 01–12
2. Part 1B: topics 56–60
3. Part 2: topics 13–18
4. Part 3: topics 19–20
5. Part 4: topics 21–24, 26–27 (25 done)
6. Part 5: topics 28–30
7. Part 6: topics 31–33
8. Part 7: topics 34–45
9. Part 8: topics 46–48
10. Part 9: topics 49–52
11. Part 10: topics 53–55
12. Cheatsheet notes, practice page text, interview page intro, home page; `./check.sh --browser`; review; memory; report.

Each task: per topic extract → rewrite → apply → captions; `./check.sh` at the end of the batch; ledger line.
