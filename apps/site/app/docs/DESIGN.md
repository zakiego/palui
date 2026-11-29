# Palui docs design

The docs under /docs. The contract is the Docs section of `docs/site-contract.md`. `apps/site/DESIGN.md` records the landing and brand page calls; this file records docs calls. It lives next to `docs.css` so a docs change and a landing change never edit the same file.

## Decisions

- 2026-11-13, docs in the dashboard's Linear look (the agent's pick, the owner wasn't watching the run). The owner named Linear's docs and the dashboard redesign (PR #93) as the reference, which counted as a clear brief, so no variants were built behind a picker. Three directions were weighed. 1 Linear docs on Fumadocs' own layout, restyled through tokens and scoped CSS (axis: closest to the taste log, no fight with Fumadocs). 2 Dark only, like the landing, dropping the light theme (axis: one mood). 3 Fumadocs' Notebook layout with a top bar and breadcrumbs, closer to Linear's docs shell (axis: structure). Kept 1. Why: it keeps the light theme readers already use, keeps every route and Fumadocs behavior, and touched no shared token or font file, so it merged cleanly beside the landing redesign (#95). 2 would remove a working theme. 3 is the runner-up if the docs ever get a top-level nav, but it moves the search, sidebar and theme switch, and on a phone it adds a second bar.
