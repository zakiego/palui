# Palui site: design contract

The contract for `apps/site`: the landing page and the docs. Written before building (anti-ui-slop step 1), and the finish gate checks against it. The shared look is in `docs/style/ui.md`. This file only holds what is specific to Palui. Paths are relative to `apps/site`.

## Audience and task

- Audience: engineers who land on palui.zakiego.com, mostly curious about what the maintainer built, a few who want to read how it works.
- Primary task: understand in one screen what Palui is and what it does for you, see it do those things further down, then read the docs.

## Category default and its opposite

- Category default: an "AI agent" SaaS landing with a purple gradient hero, a feature grid of icons and paragraphs, a chat screenshot and "Join the waitlist".
- Predictable opposite: a README rendered as a page.
- Neither. The page is quiet in color and busy in content: it shows the product working instead of describing it. The hero is Palui itself, a block mascot behind the three things it keeps for you (notes, an alarm clock, a toolbox). An ask types into a box above it, the matching thing acts, and Palui answers, with the tools it can reach wired around it. Below, every box is a working demo of something only this product does: a tool that waits for Approve or Deny, a reminder with Done and its three snoozes, the five connector kinds on switches, a scheduled job, the two real install commands. No box is an icon with a paragraph.

## Landing page shape

The section order is the one in `docs/style/ui.md`. For Palui:

- The page is a hero (headline, one sentence, two calls to action, the stage), seven boxes under one heading, and a closing line with two calls to action, split by full-width hairlines.

## Content rules

- Every box is a title of five words or fewer, one line of about ten words, and a demo. No screenshots, no sign-up, no pricing, no testimonials, no invented numbers or customers, and no tag or pill above the headline. The headline is one plain sentence with no period, "An agent friend you host yourself", set in the text color (never a gradient), and never a two-part tagline. No channel is named anywhere on the page (WhatsApp is not the main feature), and no third-party service is named or drawn: demos say Calendar, Memory, Web. Every command shown is copied from the getting started page.
- Public copy: no secrets, no home paths, no internal hostnames or IPs, no machine names. Say "the Docker host" and "your tunnel".

## Look

Follows `docs/style/ui.md`. Specific to Palui:

- Dark and developer-plain, after the Linear reference in the owner's taste log, in the dashboard's night tokens (`apps/app/src/styles/app.css`), so the landing and the dashboard read as one product. Neutrals do all the work: `#08090a` page, `#0f1011` surface, `#141516` raised, `#23252a` lines, text `#f7f8f8`, muted `#8a8f98`, and white for anything you press (`#e5e5e6` at rest). One indigo, `#5e6ad2`, as in the dashboard: the focus ring, text selection and a switch that's on, never a fill bigger than that. No colored glow, no gradient text, no violet or purple. A gradient only fades a hairline or lights the top of the hero's frame, in white at a low alpha. Hairlines over boxes: the seven boxes are cells of one frame split by 1px rules, and only real objects (a chat, a task, a note, a terminal) get a filled panel. The header is a blurred glass bar. Status in the demos is drawn the dashboard's way, an icon with a word next to it: a gray ring while a step waits, a turning ring while it works, a green check (`#4cb782`) once it's done, and an indigo switch when a connector is on. Inter at 510 for headlines and 590 for titles (never 700), with `cv01` and `ss03`, Geist Mono for values a machine wrote (times, schedules, tool classes, commands), and a two-tone heading in place of a subtitle. Both load only on the landing (`lib/landing-fonts.ts`). Buttons are compact pills (32px tall, 13px label), 44px only on the closing pair. The landing is always dark; the docs open dark, can switch to light, and wear the same tokens and faces (see Docs below). English copy, kept simple, no Banjar text. Every text color clears WCAG AA on dark (muted text 6.1:1). 0 emoji, and panels take the dashboard's radius steps (6, 8, 12px); buttons, the nav link and switches are pills.
- Mark: an original geometric drawing inspired by Si Palui (a kopiah over two dots and a smile, on a plain tile: white with an ink face on dark, ink with a white face on light). Not the comic's art. Paths live in `components/palui-mark.tsx` and `lib/og.tsx`. The landing mascot (`components/landing/mascot-scene.tsx`, drawn with the kit in `iso.tsx`) is the same character in 3D: the tile extruded into a head with the mark's own eyes and smile on its front, and the kopiah as a real box on top. It is real SVG, every solid is three flat grays (top, left, right), and there are no gradients. The home social card draws the same scene. The favicons (`app/icon.svg`, `favicon.ico`, `apple-icon.png` and the app's `public/app/favicon.svg`) are the mascot's head with its kopiah on an ink tile, built by `scripts/brand-icons.mjs`, which also writes the `/brand` downloads to `public/brand` (seven profile pictures, each dark and light, as 1024 px PNG and SVG, and the mark on dark and on light). Rerun it after changing the head or the mark.
- Social card: `lib/og.tsx` pads the card 64px, not the 72px in `docs/style/ui.md`. That is Palui's own and stays.

## Docs

The docs under /docs: the docs chrome and how MDX renders.

### Contract

- Audience: engineers reading how Palui works, often from a link in the dashboard or a chat.
- Primary task: read one page, then find the next one (sidebar, contents, search).
- Category default: stock Fumadocs, which is what the docs were.
- What's specific: the docs read like the Palui dashboard (`docs/ui-contract.md`, Linear redesign), with the same faces, neutrals and radius steps, so the product feels like one thing.
- Content rule: the pages' words are not this section's business. Only the chrome and how content renders: headings, code, callouts, tables, sidebar, contents, search.
- Required states: a long page with tables and code, the changelog, search open, 390 px, light and dark.

### Foundations

- Theme: `app/docs/docs.css`, imported only by the docs layout and scoped to `:root:has(#nd-docs-layout)`, so the landing (`.lp-root`) and the shared tokens in `app/global.css` stay as they are. `:root` rather than a wrapper class because the search dialog renders outside the layout.
- Faces: Inter (variable, opsz) at 510 and 590 with `cv01` and `ss03`, Geist Mono for code. The docs reuse the landing's next/font instances (`lib/landing-fonts.ts`) through `lib/docs-fonts.ts`, set on `:root` only on docs routes. The root layout keeps IBM Plex for everything else.
- Palette: the dashboard's. Night: `#08090a` page and sidebar, `#0f1011` cards, `#141516` popovers, `#1c1c1f` code and callouts, `#23252a` lines, text `#f7f8f8`, `#d0d6e0`, `#8a8f98`, faint `#62666d`. Day: `#fcfcfd` page, `#ffffff` cards, `#f2f2f4` fill, `#e6e6e9` lines, text `#1f2023`, `#3c4149`, `#6f6e77`. Indigo `#5e6ad2` only for the focus ring, the caret and selection. The docs open dark and can switch to light.
- Radius: 4 (inline code), 6 (sidebar rows), 8 (code, callouts, search rows), 12 (cards, the search dialog), pills for the search trigger, page actions and theme switch.
- Sidebar: Linear's, 14 px at 510, muted text, hover lifts the text only, the current page is full-strength text with no plate and no bar.
- Prose: 15/1.65 in the secondary text tier, headings 590 in ink with 56 px above an h2, links in ink with a faint underline.
- Code: the fill step, a 5% hairline, radius 8, Geist Mono 13 px, the copy button only on hover for a mouse.
- Tables: no card and no vertical rules, a 590 head over a hairline, quieter row rules.
- Callouts: shadcn `Alert` (`components/docs/callout.tsx`, `role="note"`). A flat 16 px icon, hued only for warning, error and success; info and idea stay neutral. No colored bar or fill.
- Changelog: each release groups its entries by feature (h3: Breaking first, then Chat, Agents, Tools, Automations, Dashboard, API, Self-hosting, Site), and its contents list only the releases. An entry's `Added:`, `Changed:` or `Fixed:` prefix renders as a label column (`components/docs/changelog-item.tsx`): a 6 px dot (green, blue, amber) and 13 px muted text, so the label carries the meaning and the dot only helps scanning.
- Screenshots: docs pages use `<Screenshot name alt>`, which shows `/docs/screenshots/<name>-light.png` or `-dark.png` to match the theme. The files live in `apps/site/public/docs/screenshots/` and come only from `bash scripts/docs-screenshots.sh`, which boots a throwaway instance on seed data. No screenshots on the landing page.

### Motion

- Hover: color only, 150 ms ease-out. Sidebar rows light up at once and fade back over 150 ms.
- Press: cards and page actions scale to 0.98 and 0.97, 150 ms.
- Code copy button: fades in over 200 ms on hover or focus, fine pointers only; always shown on touch.
- Search: none. Opened from the keyboard many times a visit, so it appears and leaves at once, like the dashboard's ⌘K menu (Fumadocs scales it in from 1.06 over 300 ms).
- Everything else Fumadocs does (the drawer slide, folder open) stays. Reduced motion is handled by `app/global.css`.

## States and sizes

- Static page, so no loading or error states. Works at 390, 768, 1024 and 1440 wide. On a phone the copy and the whole mascot sit in the first screen, copy first, and the tools around Palui only show from 940px, where there is room on both sides. From 1024px the headline sits on the left with the sentence and the buttons low on the right. The boxes are one column on a phone, six columns from 640px and twelve from 1024px.

## Motion

- The headline's entrance and the demos, and nothing else, both behind `prefers-reduced-motion: no-preference`. The headline comes into focus once on load, and the demos loop. Nothing reveals on scroll, nothing drifts in the background, and nothing moves on hover (hover brightens, a press scales to 0.97). Headline: each word goes from opacity 0, 10px of blur and 20% down to clear over 1000 ms (`cubic-bezier(0.25, 0.1, 0.25, 1)`), 40 ms after the word before it. Every looping demo runs on one hook (`components/landing/use-player.ts`): it starts from its first step, never the finished picture, holds while it's offscreen or the tab is hidden, and with reduced motion shows one finished step. The hero demo opens with its own entrance, which is part of the demo: Palui and its slab rise as one piece (260 ms, after 120 ms), then the three things land one after another (280 ms each, at 300, 390 and 470 ms, from 14, 12 and 10 px up). The hero loop is in `lib/mascot.ts`: an ask is typed at 55 ms a character with no caret, 350 ms later the matching thing has the stage for 2.4 s while Palui's eyes and head turn to it, its tool tile brightens and a light runs down that tool's line (1.2 s, linear), the answer shows for 1.9 s, and the box clears, so a round takes about 20 s. The acts are unchanged: a sheet drops and its two lines are written, the clock rattles in two bursts with three ring marks, the lid slides back and a hammer taps twice. Palui blinks every 4.6 s and its eyes follow a mouse between acts. In the boxes, messages and steps rise in (240 ms), a working step spins (700 ms a turn), a check pops in (200 ms, from 0.9), a pressed button scales to 0.97, switches slide (240 ms), and the bell swings. There is no pause control (see `apps/site/DESIGN.md`, 2026-11-11), which leaves WCAG 2.2.2 unmet for anyone without reduced motion set. UI motion is ease-out (`cubic-bezier(0.23, 1, 0.32, 1)`) and 300 ms or less; swings use easeInOutSine. Transform and opacity only, except the headline's one-time blur, the `clip-path` wipe for the written lines and the dash offset of the one line whose tool is in use.
