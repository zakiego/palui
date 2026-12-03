import { z } from "zod"
import { defineManifest } from "../define"

export default defineManifest({
  id: "voice",
  kind: "skill",
  name: "Voice notes",
  icon: "mic",
  summary: "Voice notes, read as text.",
  config: z.object({
    model: z.string().trim().min(1).default("scribe_v1"),
    // ISO 639 code. "auto" (or empty) lets Scribe detect the language.
    language: z.string().trim().max(10).optional().default("id"),
  }),
  secrets: { elevenLabsKey: z.string().min(10) },
  setup: [
    { field: "elevenLabsKey", label: "ElevenLabs API key", secret: true, help: "ElevenLabs > API keys, with Speech to Text and Text to Speech access (calls use Text to Speech)." },
    { field: "language", label: "Language", optional: true, placeholder: "id", help: "id for Indonesian, auto to detect." },
  ],
  pauseNote: "While paused, voice notes are not transcribed.",
  docs: { notes: ["Fallback engine: none yet. CLIProxyAPI has no Gemini models, so Gemini audio isn't wired."] },
})
