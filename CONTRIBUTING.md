# Working in this project: the paper trail

This project keeps a written record of what it builds and why, next to the
code. You can work with whatever tools and method you like. What we ask is
that the record stays true: a change is finished when the code, its tests
and the documents that describe it agree, in the same branch or pull
request. When you can't make them agree, because you don't know or it isn't
your call, say so in the pull request instead of picking a side quietly.

## The records

Only the records present in this repository apply. Each one is optional
except dependencies.

| Record | Where | What it holds |
|---|---|---|
| Spec tree | `specs/` | What to build, per version: `master-spec.md`, `access-model.md` (who may do what), `personas.md`, `build-plan.md` (chunks grouped into waves), `decisions.md`, `open-questions.md` |
| UI/UX tree | `ui_ux/` | Flows, screens (`intent.md` + `handoff.md` each), design tokens in `ui_common.css`, its own `decisions.md` and `open-questions.md` |
| Declared intent | `intent/` (plain register) or `docs/*.atom.md` with a `.atd` file (ATD atoms) | What the product must do, why, and the architectural decisions that serve it. `Vision` is the scope; `Contract` lists guarantees that change only with the owner's agreement |
| Data register | `data-register/` | What data the product holds, how sensitive, why it is processed, where it flows, who may access it, and which protections it requires |
| Dependencies | `.tech`, `SECURITY_TODO.md`, the lockfiles | Platform versions the lockfiles don't pin, and known vulnerabilities found by a daily scan |
| Issues | `issues/` | Problems: bugs, regressions, risks. One file per issue, indexed in `issues/README.md` |

Each tree's `README.md` is its index; start there.

## Where things go

| You have | It goes in |
|---|---|
| A question about what the product should do | the open-questions register (`O<n>` in `specs/`, `Q<n>` in `ui_ux/`) |
| A settled answer | the decisions log (`D<n>`), plus the edit to the document it changes |
| A bug or risk you found | `issues/` |
| A rule the product now follows | the intent record |
| New or changed personal or sensitive data | the data register |

Register IDs are permanent: never reuse, renumber or rename one, since other
documents and code cite them. Take the next free number; if two branches
took the same one, the branch merged second renumbers its entry and every
citation of it.

## Code links

Code points to the records with comment tags directly above the symbol
concerned, in the language's comment syntax:

```python
# @intent guest-checkout          (intent register)
# @spec-link [[rule_guest_checkout]]   (ATD; tests use @test-link)
# @data customer-email            (data register)
def create_guest_order(email, payment): ...
```

- Tag the function, class, route, component or test that implements or
  tests an entry; tag data where it is defined (model, migration) or moved
  (a call to a third party, a copy into another store), not every read.
- A tag carries only an ID. Never restate the rule in a comment: the record
  says it once, and a copy goes stale.
- A tag must name an entry that exists and isn't retired.

## Expectations for a change

1. **Before coding**, find the entries that govern the area (`git grep` the
   tags, read the entries). If the change contradicts one, or touches the
   `Vision` or `Contract`, stop and ask the project owner.
2. **Building from a plan**: build what the approved spec and build plan
   say. Don't settle an open question in code; raise it.
3. **While coding**, add tags to what you write, follow the access model,
   and use the design tokens and documented states rather than inventing
   screens or values.
4. **New dependency or version change**: check it for known
   vulnerabilities, and update `.tech` if it is a platform (runtime,
   database, server, base image).
5. **New data, a new third party, or a new use of existing data**: add or
   update the data register entry, including the protections it requires.
6. **Before you open the pull request**, make the records match the code:
   update the entries your change affects, close or update the issues it
   fixes, tick plan items it completes. A new entry you write starts as
   `draft` (intent) or `DRAFT` (atoms); only the owner confirms one.

## Things not to do

- Don't edit a `confirmed` intent entry or `STABLE` atom's meaning, a
  `Contract` line, or an accepted risk in `.tech` without the owner's
  agreement.
- Don't rewrite a record to match the code, or the code to match a record,
  when they disagree: report the drift (an intent entry takes a `Drift:`
  line) and let the owner decide which is right.
- Don't rewrite past entries in a decisions log; it is append-only.
- Don't edit or remove the `<!-- cve-watch:… -->` markers in
  `SECURITY_TODO.md`; add triage notes on indented lines under an item.
- Don't delete history to tidy up: retired entries keep their ID, closed
  milestones move to `archive/`.

Questions about the records go to the project owner.
