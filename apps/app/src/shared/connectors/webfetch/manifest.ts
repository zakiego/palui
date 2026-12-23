import { z } from "zod"
import { defineManifest } from "../define"

export default defineManifest({
  id: "webfetch",
  kind: "skill",
  name: "Web fetch",
  icon: "globe",
  summary: "Search the web and read the pages it finds.",
  builtin: true,
  trust: "external",
  config: z.object({}),
  secrets: {},
  setup: [],
  pauseNote: "While paused, Palui can't open links.",
  docs: {
    notes: [
      "Only http and https pages on public addresses. Local and private network addresses are refused.",
      "Search runs on the fast role's Claude model and counts toward the daily token limit. Without one, or when it fails, it asks DuckDuckGo and then Parallel (search.parallel.ai).",
    ],
  },
})
