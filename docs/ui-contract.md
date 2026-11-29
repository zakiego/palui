# Palui dashboard: design contract

The contract for the dashboard (`apps/app`). It comes from `docs/PLAN.md` section 11, written before building, and the finish gate checks against it. Paths are relative to `apps/app`.

## Audience and task

- Audience: one technical owner, often on a phone between other things.
- Primary task: see that Palui is alive, and flip a connector in seconds.

## Category default and its opposite

- Category default: a chatbot SaaS dashboard. Predictable opposite: a raw settings list.
- What's specific: health and control are the same element. Every connector shows on, paused or broken, and it's one tap from off.

## Shell

- Shell: the `sidebar-07` layout (collapses to icons, a Sheet on a phone), a 48px sticky header with the page title, the global status and a "Search ⌘K" pill. The sidebar shows the mark and name only; rows are 32px, 13px at 510, the active one a raised hairline plate.

## Rules (counted at the finish gate)

- Finish counts: 1 accent hue, radius only from `--radius` steps, 0 emoji in chrome, 0 gradients, 0 inert controls.

### Foundations (PLAN 11.2)

- Linear's look (TASTE.md "Reference look: Linear"): ui-sdk components (`src/components/ui`) on the token file `src/styles/app.css`. Linear's neutrals (`#08090a` chrome and `#0f1011` panels at night, near white by day), Inter at weights 510 and 590 with `cv01` and `ss03`, Geist Mono for machine values, `--radius: 0.5rem` (4, 6, 8, 12 px steps), the `emphasized` and `drawer` easings.
- One indigo, `--brand` (`#5e6ad2`): the focus ring, an "on" Switch, text selection at night and the caret. Never a button fill, gradient or tinted surface. Primary buttons are ink by day and an inverted light pill at night.
- Buttons are 32px pills with 13px labels at 510 on every pointer (TASTE.md). Cards are a 1px hairline ring with no soft shadow and 24px padding from `sm` up.
- Machine-written values (ids, model names, token counts, RRULEs, times) are Geist Mono with tabular numbers.
- Status is always a word plus an icon: on = green + check, paused = zinc + pause, error = red + alert, connecting = Spinner, not set up = dashed circle. See `src/components/connector-status.tsx`.
- Copy: English UI strings through `src/lib/i18n` (`en`, `id`). No em dashes anywhere.

### Interaction (PLAN 11.5)

- Pause never asks: the Switch moves at once and a Sonner toast offers Undo. Remove always asks, in an AlertDialog that names the consequence (`manifest.removeWarning`).
- Test, Connect and Run now use `toast.promise`.
- Sheets become Drawers under 768 px (`src/components/responsive-sheet.tsx`).
- The connect wizard keeps progress as a `not_set_up` draft when the sheet closes.
- The header status is live over SSE and announced through `aria-live="polite"` once per change, never on load.

## States per page

- Required states per page: loading (Skeleton in the final layout), empty (Empty with the one next step), error (Alert with cause and fix), long content, 390 px.

## Motion

From PLAN 11.6.

| Element | Decision |
|---|---|
| Connector Switch | track color 150 ms; the white thumb slides in 200 ms on `cubic-bezier(0.16, 1, 0.3, 1)`, a transition so it retargets |
| Sidebar and table rows | hover shows at once and fades out over 150 ms |
| Status change | `.status-tone`: 150 ms color crossfade, no movement |
| Sheet / Drawer | Sheet slides 2.5rem and fades; Drawer is ui-sdk's, drags to dismiss and moves itself. `ResponsiveSheet` opens one commit after mount so a sheet that mounts open still slides in, and pages keep the last content while it closes so the exit plays |
| Home connector map | `.map-trunk` / `.map-branch`: the wires draw once ever behind a localStorage flag (40 ms linear trunk per row, chained, then a 120 ms branch), then static. Busy means a Spinner badge, no pulses |
| Rows chevron | 150 ms rotate on the emphasized curve, a CSS transition so it retargets |
| Accordion panel | height 200 ms open, 150 ms close, emphasized curve, a CSS transition so a quick second tap turns it around; chevron as Rows. Used by the agent Tools tab |
| Login and invite | `.stagger-in`: 300 ms rise of 8 px, 60 ms apart, mount only (rare screens) |
| Agent reply | `.agent-in`: 150 ms opacity once when its text starts streaming. The owner's own messages never animate |
| Command menu (⌘K) | none: opened from the keyboard many times a day, so it appears at once, 13vh from the top |
| Tables, lists | none |
| Skeletons | `.skeleton-shimmer`: one band of `--skeleton-highlight` crosses the viewport (gradient fixed to the viewport, `background-position` -100vw to 100vw in the first half of 1800 ms, linear, then rests), so every block lights up as one sweep. Static under reduced motion. Each page's skeleton is built from its real Card, Table, Item and Field pieces (`src/components/page-pending.tsx`) |
| Slow page load | `PagePending` (every route's pendingComponent, shown after 300 ms): the skeleton fades in over 200 ms, and when it leaves `#main-content` fades from 0.4 to 1 in 200 ms (WAAPI), both on the emphasized curve. A fast switch never shows a skeleton, so it never fades: there's still no route entrance. "Loading <page>…" goes to the shell's `#page-status` live region |
| Navigation wait | `RouteProgress`: a 2 px `--foreground` bar on the header's bottom edge, only after 150 ms and only when the URL changed (not `router.invalidate()` refreshes). Runs to 85% over 4 s on the emphasized curve, fills in 200 ms, fades 150 ms later |
| Toasts | Sonner default |
| Reduced motion | everything instant (the global rule in `app.css`); spinners keep turning; skeletons stay still and the page doesn't fade |
