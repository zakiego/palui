import { z } from "zod"
import { defineManifest } from "../define"

const proto = z.enum(["anthropic", "openai"]).default("anthropic")

export default defineManifest({
  id: "cliproxy",
  kind: "model",
  name: "CLIProxyAPI",
  icon: "cpu",
  summary: "Claude and Gemini through CLIProxyAPI on the host.",
  config: z.object({
    baseUrl: z.string().url().default("http://host.docker.internal:8317"),
    protocols: z.object({ default: proto, fast: proto, vision: proto }).partial().default({}),
  }),
  secrets: { apiKey: z.string().min(1) },
  setup: [
    { field: "baseUrl", label: "Base URL", placeholder: "http://host.docker.internal:8317", optional: true },
    { field: "apiKey", label: "API key", secret: true, help: "Copy a key from the api-keys list in CLIProxyAPI's config file." },
    { field: "protocols.default", label: "Protocol for the default role", optional: true, help: "anthropic calls /v1/messages, openai calls /v1/chat/completions. Pick the one the endpoint speaks for this role's models." },
    { field: "protocols.fast", label: "Protocol for the fast role", optional: true },
    { field: "protocols.vision", label: "Protocol for the vision role", optional: true },
  ],
  docs: { commands: ["/connectors on cliproxy", "/connectors off cliproxy"] },
})
