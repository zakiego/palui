import Link from "next/link"
import { MARK_TILE, PaluiFace } from "@/components/palui-mark"
import { geistMono, inter } from "@/lib/landing-fonts"
import { appName } from "@/lib/shared"
import "@/components/landing/landing.css"

// The landing keeps its own chrome instead of Fumadocs' HomeLayout: a glass
// bar that stays at the top with the brand, Docs and GitHub, and a one-row
// footer (docs/style/ui.md, Header and Footer). It's always dark (`dark` keeps any shared token on the dark
// ramp, landing.css does the rest). Inter and Geist Mono load here, so the
// docs never fetch them.
export default function Layout({ children }: LayoutProps<"/">) {
  return (
    <div className={`${inter.variable} ${geistMono.variable} dark lp-root`}>
      <header className="lp-header">
        <div className="lp-header-in">
          <Link href="/" className="lp-brand">
            <svg viewBox="0 0 32 32" aria-hidden="true" className="lp-mark">
              <path d={MARK_TILE} className="lp-mark-tile" />
              <PaluiFace className="lp-mark-face" />
            </svg>
            {appName}
          </Link>
          <nav aria-label="Main" className="lp-navs">
            <Link href="/docs" className="lp-nav">
              Docs
            </Link>
            <a href="https://github.com/zakiego/palui" className="lp-nav lp-nav-out">
              GitHub <span aria-hidden="true">↗</span>
            </a>
          </nav>
        </div>
      </header>
      {children}
      <footer className="lp-footer">
        <p>
          <span className="lp-footer-domain">palui.zakiego.com</span> <span aria-hidden="true">·</span> built by{" "}
          <a href="https://zakiego.com" className="lp-credit">
            Zakiego
          </a>
        </p>
        <nav aria-label="Footer">
          <Link href="/docs">Docs</Link>
          <Link href="/docs/changelog">Changelog</Link>
          <a href="https://github.com/zakiego/palui">
            GitHub <span aria-hidden="true">↗</span>
          </a>
          <Link href="/brand">Brand</Link>
        </nav>
      </footer>
    </div>
  )
}
