// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react"
import { afterEach, expect, test } from "vitest"

import { ChatNotice } from "./chat-notice"

afterEach(cleanup)

test("labels the text as a Palui notice and renders its Markdown", () => {
  const { container } = render(<ChatNotice text="Model lagi off. Nyalakan: `/connectors on cliproxy`" at={Date.now() - 60_000} />)
  expect(screen.getByText("Palui notice")).toBeTruthy()
  expect(container.querySelector("code")?.textContent).toBe("/connectors on cliproxy")
  expect(container.querySelector("time")).toBeTruthy()
})

test("leaves the time out when it has none", () => {
  const { container } = render(<ChatNotice text="Sesi baru" />)
  expect(screen.getByText("Sesi baru")).toBeTruthy()
  expect(container.querySelector("time")).toBeNull()
})
