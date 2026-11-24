# Lab template

**Status:** template. Copy to `docs/learning/labs/NNN-name.md`. A lab is `Draft` until it has been executed and its "expected result" section has been corrected from reality.

Every field is required. An empty field is a signal, not a formatting problem.

---

## Lab <NNN> — <name>

**Status:** Draft
**Day:** 1–4
**Timebox:** <minutes>
**Prerequisite labs:** <NNN, or none>
**Requirement / decision:** R-xxx, D-xxx

### 1. Concept

What mechanism is being taught, in three to five sentences, at the level of *what the computer is actually doing*. Not what the tool is called.

### 2. Why it exists

The problem this mechanism solves, and what breaks without it. If you cannot state a failure mode, the concept is not understood yet.

### 3. Internals

The parts, how they interact, and where state lives. Include a small diagram if the interaction is not obvious in one sentence.

### 4. Prerequisites

- Tools and versions (verified, not assumed).
- Cluster or cloud state required.
- Anything the learner must have read first.

### 5. Minimal steps

```bash
# every command, with the reason for any non-obvious flag as a comment
```

Explain each command in one line *below* the block, not inside it. A learner should be able to say what each flag does before running it.

### 6. Expected observable result

The exact output, status or shape of the system. Verbatim where possible.

### 7. Verification

```bash
# a command that either passes or fails, not a human judgement
```

### 8. Common failures

| Symptom | Cause | Fix |
| --- | --- | --- |

This section is why the lab is worth writing. It should grow every time someone runs it.

### 9. Security and cost notes

- What this teaches an attacker, or what it would cost if left running.
- Any default that is unsafe outside the lab, stated explicitly.

### 10. Alternatives and trade-offs

One paragraph. What else could solve this, why it was not chosen, and when it would be the better choice.

### 11. Cleanup

```bash
# exactly what to remove, and how to confirm it is gone
```

### 12. Practice question

One question that cannot be answered by remembering a command.

### 13. Evidence to capture

- What to save, where (`coordination/reports/<task-id>/`), and in what form.
- What must be sanitised.

### 14. Execution record

| Date | Who | Result | Deviations | Fixed in this file |
| --- | --- | --- | --- | --- |
| | | | | |

---

## Quality bar

A lab passes review only when:

- a person who did not write it completed it from the text alone;
- every command was run and its output matched, or the text was corrected;
- the "Common failures" table contains at least one entry found by actually failing;
- cleanup returns the system to the documented starting state;
- the practice question has no single-word answer.
