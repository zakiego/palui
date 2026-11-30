type Props = { name: string; alt: string; width?: number; height?: number }

// A dashboard screenshot in both themes, from scripts/docs-screenshots.sh.
// docs.css shows the one that matches the `.dark` class on <html>; the other
// is display: none and, being lazy, is never downloaded. The default size is
// the script's capture viewport.
export function Screenshot({ name, alt, width = 1280, height = 800 }: Props) {
  const base = `/docs/screenshots/${name}`
  return (
    <figure className="docs-shot not-prose">
      <img
        className="docs-shot-light"
        src={`${base}-light.png`}
        alt={alt}
        width={width}
        height={height}
        loading="lazy"
        decoding="async"
      />
      <img
        className="docs-shot-dark"
        src={`${base}-dark.png`}
        alt={alt}
        width={width}
        height={height}
        loading="lazy"
        decoding="async"
      />
    </figure>
  )
}
