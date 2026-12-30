# Plain wording: rewrite the guide in easy English

## Why
The user: "I want an easy wording so any can learn from it." The reader is
someone who knows a little code (like the user, who knows some JS) but not
Go's jargon. Today much of the text is written for people who already know
the terms.

## Approaches considered
1. **Rewrite every explanation** (chosen by the user). All prose on all 60
   topics, interview answers, the animation captions, the cheatsheet notes,
   the practice page and the home page. Most work, one clear guide.
2. An "In plain words" box per topic, the original left alone. Quick, but the
   hard text is still there once you read past the box.
3. Rewrite only intro, Concept, Gotchas and Recap. Half the work, but the
   interview answers (what you revise most) stay dense.

## Rules for the new wording
- **Short sentences.** Aim for 20 words or fewer. One idea per sentence.
- **Explain a term the first time it appears on a page**, in everyday words,
  then use the real term. Keep the real terms: interviewers use them.
  Example: "a *deadline*: the time by which the work must finish."
- **Example first, rule second.** Say what happens in a concrete case, then
  the general rule.
- **Plain verbs**: "use", "stop", "pass", not "plumb", "propagate",
  "instantiate" (unless the term is then explained).
- **Talk to the reader**: "you". Active voice.
- **No unexplained abbreviations** (ctx is fine once explained; "O(depth)"
  gets a few words of explanation).
- **Interview answers**: start with a one- or two-sentence answer you could
  say out loud, then the detail. Keep every fact that was there.
- **Keep the facts.** A rewrite changes wording, never claims. If a sentence
  is dropped, the fact goes somewhere else on the page.

## What does not change
- Code, program output, tests, file paths, section ids and order, number of
  Q&As and their levels, links between topics.
- `./check.sh` must pass after every batch.

## How it's done
- Topic 25 first, as a sample for the user to approve.
- Then Part by Part, each Part a batch, with `./check.sh` after each.
- Then the cheatsheet notes, practice page, interview page intro and home.
