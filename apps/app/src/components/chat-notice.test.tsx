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

test("labels reminders and proactive messages by kind", () => {
  render(<ChatNotice kind="reminder" text="⏰ minum air" />)
  expect(screen.getByText("Reminder")).toBeTruthy()
  cleanup()
  render(<ChatNotice kind="proactive" text="Bu Ani nunggu balasan" />)
  expect(screen.getByText("Proactive message")).toBeTruthy()
})

test("keeps plain text literal and links only its URLs", () => {
  const { container } = render(<ChatNotice kind="proactive" format="plain" text={"Bu *Ani* nunggu\nhttps://palui.example.com/app/proactive/out_1"} />)
  expect(container.querySelector("em")).toBeNull()
  expect(container.querySelector("p")?.textContent).toContain("Bu *Ani* nunggu\n")
  expect(container.querySelector("a")?.getAttribute("href")).toBe("https://palui.example.com/app/proactive/out_1")
})
