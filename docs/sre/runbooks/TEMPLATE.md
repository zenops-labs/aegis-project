# Runbook template

**Status:** Draft. This template is `Not run`. A runbook that has never been executed is a hypothesis, and must be labelled as one.

Copy this file to `<incident-name>.md` and fill every field. Delete no field — an empty field is information.

---

## Title
`<Signal> — <symptom> — <one-line action>`

**Severity:** SEV1 / SEV2 / SEV3 (define what each means for this project)
**Last rehearsed:** date and commit, or `Never — Draft`
**Owner:**
**Alert that triggers this:**

## 1. What the person being paged sees

The exact alert text, dashboard panel or user report. Include a screenshot path if one exists.

## 2. Impact

- Who or what is affected:
- What still works:
- What is degraded:
- Estimated blast radius:

## 3. First 5 minutes

```bash
# 1. Confirm the symptom, do not trust the alert alone
kubectl get pods -n <ns>
kubectl get events -n <ns> --sort-by=.lastTimestamp | tail -20

# 2. Check the most recent change first — most incidents are changes
argocd app history <app>          # or: git log -5 --oneline -- <env-dir>

# 3. Check the dependency that fails most often
kubectl exec -n <ns> deploy/<app> -- curl -s localhost:8080/readyz
```

State what each command tells you and what a healthy output looks like. A command with no expected output is not a runbook.

## 4. Diagnose

| Symptom | Likely cause | Confirm with | Then |
| --- | --- | --- | --- |
| | | | |

## 5. Mitigate

Prefer, in order:
1. Revert the last change (fastest, most reliable).
2. Scale or restart (buy time, does not fix).
3. Feature-flag off (does not exist yet — note it).
4. Manual intervention (last resort, write down what you did).

```bash
# rollback by digest revert
git revert <commit> && git push
# or, temporarily
kubectl rollout undo deploy/<app> -n <ns>
```

## 6. Verify recovery

The check must be the same one that failed. Include the expected output.

## 7. Communicate

- Who needs to know:
- What to say (three sentences, no speculation about cause):
- When to update:

## 8. Follow-up

- Postmortem required? (SEV1: yes, blameless, within 48 h)
- Detection gap:
- Design change proposed (with an ADR if material):
- Evidence paths:

## 9. Cost note

Does the mitigation cost money (extra replicas, extra nodes, longer retention)? Say so, and say when it is reverted.

---

## Rehearsal record

| Date | Who | Result | What broke in the runbook | Fixed |
| --- | --- | --- | --- | --- |
| | | | | |

A runbook is `Verified` only after a rehearsal produced the documented outcome. Until then it is `Draft`.
