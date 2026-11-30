// Reads manifest zod schemas as form fields. Pure, so the client wizard and the
// server validation share it.
import type { ConnectorManifest, SetupStep } from "@/shared/connectors/define"
import type { z } from "zod"

type Def = { type?: string; innerType?: z.ZodType; options?: unknown; defaultValue?: unknown; entries?: Record<string, unknown> }
const defOf = (s: z.ZodType) => (s as unknown as { _zod: { def: Def } })._zod.def

export type FieldInfo = {
  kind: "string" | "number" | "boolean" | "enum" | "other"
  options?: string[]
  optional: boolean
  defaultValue?: unknown
}

// What a zod schema looks like to a form. Covers what manifests use: strings,
// numbers, booleans, enums, wrapped in optional/default.
export function describeField(schema: z.ZodType | undefined): FieldInfo {
  let s = schema
  let optional = false
  let defaultValue: unknown
  for (let i = 0; s && i < 5; i++) {
    const d = defOf(s)
    if (d.type === "optional" || d.type === "nullable") {
      optional = true
      s = d.innerType
    } else if (d.type === "default") {
      optional = true
      defaultValue = typeof d.defaultValue === "function" ? (d.defaultValue as () => unknown)() : d.defaultValue
      s = d.innerType
    } else break
  }
  if (!s) return { kind: "other", optional: true }
  const d = defOf(s)
  if (d.type === "string") return { kind: "string", optional, defaultValue }
  if (d.type === "number") return { kind: "number", optional, defaultValue }
  if (d.type === "boolean") return { kind: "boolean", optional, defaultValue }
  if (d.type === "enum") return { kind: "enum", options: Object.keys(d.entries ?? {}), optional, defaultValue }
  return { kind: "other", optional, defaultValue }
}

export function configShape(m: Pick<ConnectorManifest, "config">): Record<string, z.ZodType> {
  const shape = (m.config as unknown as { shape?: Record<string, z.ZodType> }).shape
  return shape ?? {}
}

// The schema behind a setup field. A dotted field ("protocols.default") is a
// key inside an object field, reached through its optional/default wrappers.
export function configField(m: Pick<ConnectorManifest, "config">, field: string): z.ZodType | undefined {
  const [head, ...rest] = field.split(".")
  let s: z.ZodType | undefined = configShape(m)[head]
  for (const key of rest) {
    for (let i = 0; s && i < 5; i++) {
      const d = defOf(s)
      if (d.type !== "optional" && d.type !== "nullable" && d.type !== "default") break
      s = d.innerType
    }
    s = s ? (s as unknown as { shape?: Record<string, z.ZodType> }).shape?.[key] : undefined
  }
  return s
}

function getPath(obj: Record<string, unknown>, field: string): unknown {
  let v: unknown = obj
  for (const key of field.split(".")) {
    if (v === null || typeof v !== "object") return undefined
    v = (v as Record<string, unknown>)[key]
  }
  return v
}

// Sets a dotted field, making the objects on the way. The server replaces a
// top-level key whole, so every step under it has to be in the payload.
function setPath(obj: Record<string, unknown>, field: string, value: unknown) {
  const keys = field.split(".")
  let o = obj
  for (const key of keys.slice(0, -1)) {
    if (o[key] === null || typeof o[key] !== "object") o[key] = {}
    o = o[key] as Record<string, unknown>
  }
  o[keys[keys.length - 1]] = value
}

export type FieldStep = Extract<SetupStep, { field: string }>
export type WizardField = FieldInfo & { secret: boolean }
export type WizardValues = Record<string, string | boolean>

// How one setup step renders in the wizard: secrets are always a write-only text
// box, a zod boolean is a Switch, everything else follows describeField.
export function wizardFieldInfo(m: Pick<ConnectorManifest, "config" | "secrets">, step: FieldStep): WizardField {
  const secretSchema = m.secrets[step.field]
  if (secretSchema) return { ...describeField(secretSchema), kind: "string", secret: true, optional: !!step.optional }
  const info = describeField(configField(m, step.field))
  return { ...info, secret: !!step.secret, optional: info.optional || !!step.optional }
}

// The form's starting values from the stored config, falling back to the
// schema default. Booleans are real booleans, secrets start empty.
export function wizardInitialValues(m: Pick<ConnectorManifest, "config" | "secrets" | "setup">, stored: Record<string, unknown>): WizardValues {
  const out: WizardValues = {}
  for (const step of m.setup) {
    if (!("field" in step)) continue
    const info = wizardFieldInfo(m, step)
    if (info.secret) {
      out[step.field] = ""
      continue
    }
    const v = getPath(stored, step.field) ?? info.defaultValue
    out[step.field] = info.kind === "boolean" ? v === true : v === undefined || v === null ? "" : String(v)
  }
  return out
}

// The form's values split into config and secrets for saveConnectorDraft. A
// boolean is always sent as true or false, never as an empty string, so
// switching it off is saved instead of clearing the field. The payload is
// JSON, which has no NaN: a number box holding something that isn't a number
// sends its text, so the server's check names the field instead of reading
// null (which clears it).
export function wizardPayload(
  m: Pick<ConnectorManifest, "config" | "secrets" | "setup">,
  values: WizardValues,
): { config: Record<string, unknown>; secrets: Record<string, string> } {
  const config: Record<string, unknown> = {}
  const secrets: Record<string, string> = {}
  for (const step of m.setup) {
    if (!("field" in step)) continue
    const info = wizardFieldInfo(m, step)
    const v = values[step.field]
    if (info.secret) {
      // Write-only: an empty box keeps the stored secret.
      if (typeof v === "string" && v.trim()) secrets[step.field] = v.trim()
      continue
    }
    if (info.kind === "boolean") setPath(config, step.field, v === true)
    else if (info.kind === "number") setPath(config, step.field, v === "" ? "" : numberOrText(v))
    else setPath(config, step.field, typeof v === "string" ? v.trim() : v)
  }
  return { config, secrets }
}

function numberOrText(v: string | boolean): number | string {
  const n = Number(v)
  return Number.isNaN(n) ? String(v).trim() : n
}
