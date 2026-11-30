// One proactive message, opened from the link under it (usually on a phone,
// straight from WhatsApp): what it said, then each item it carried with its
// own actions (done, pause, cancel, reopen) and a note the agent reads on its
// next checks.
import * as React from "react"
import { createFileRoute, Link } from "@tanstack/react-router"
import { ArrowLeftIcon, BellIcon, CheckIcon, ChevronDownIcon, NotebookPenIcon, PauseIcon, RotateCcwIcon, SearchXIcon, XIcon } from "lucide-react"
import { toast } from "sonner"

import { AppError } from "@/components/app-error"
import { ClampText } from "@/components/clamp-text"
import { TelegramIcon, WhatsAppIcon } from "@/components/brand-icons"
import { PageHeader } from "@/components/page-header"
import { PageHeaderSkeleton, PagePending } from "@/components/page-pending"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible"
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { DropdownMenu, DropdownMenuContent, DropdownMenuGroup, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { Field, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { Spinner } from "@/components/ui/spinner"
import { StatusText, type StatusTone } from "@/components/ui/status-text"
import { Textarea } from "@/components/ui/textarea"
import {
  getProactiveMessageFn,
  MAX_OWNER_NOTE_CHARS,
  updateProactiveItemFn,
  type NudgeStatus,
  type ProactiveItem,
  type ProactiveItemAction,
  type ProactiveMessageView,
} from "@/lib/api/proactive"
import { errorMessage, inZone } from "@/lib/format"
import { cn } from "@/lib/utils"
import { useT } from "@/lib/i18n"
import type { Key } from "@/lib/i18n/en"

export const Route = createFileRoute("/_app/proactive/$id")({
  loader: ({ params }) => getProactiveMessageFn({ data: { id: params.id } }),
  head: () => ({ meta: [{ title: "Proactive message · Palui" }] }),
  component: ProactiveMessagePage,
  pendingComponent: ProactiveMessageSkeleton,
  errorComponent: AppError,
})

type T = ReturnType<typeof useT>
type Update = Parameters<typeof updateProactiveItemFn>[0]["data"]

const STATUS: Record<NudgeStatus, { tone: StatusTone; key: Key }> = {
  pending: { tone: "outline", key: "proactive.status.pending" },
  scheduled: { tone: "outline", key: "proactive.status.scheduled" },
  firing: { tone: "outline", key: "proactive.status.scheduled" },
  sent: { tone: "success", key: "proactive.status.sent" },
  done: { tone: "secondary", key: "proactive.status.done" },
  snoozed: { tone: "secondary", key: "proactive.status.snoozed" },
  dropped: { tone: "secondary", key: "proactive.status.dropped" },
  expired: { tone: "secondary", key: "proactive.status.expired" },
  tracking: { tone: "secondary", key: "proactive.status.dropped" },
}

const OPEN = new Set<NudgeStatus>(["sent", "pending", "scheduled", "snoozed"])

// A WhatsApp or Telegram item gets that service's real logo, anything else a bell.
function itemIcon(subject: string) {
  if (subject.startsWith("wa:")) return WhatsAppIcon
  if (subject.startsWith("tg:")) return TelegramIcon
  return BellIcon
}

function ProactiveMessagePage() {
  const loaded = Route.useLoaderData()
  const t = useT()
  const [view, setView] = React.useState<ProactiveMessageView>(loaded)
  React.useEffect(() => setView(loaded), [loaded])
  const { message, items, timezone } = view

  if (!message) {
    return (
      <Empty className="border border-dashed">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <SearchXIcon />
          </EmptyMedia>
          <EmptyTitle>{t("pmsg.notFound")}</EmptyTitle>
          <EmptyDescription>{t("pmsg.notFoundBody")}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <Button variant="outline" render={<Link to="/agents" />}>
            {t("nav.agents")}
          </Button>
        </EmptyContent>
      </Empty>
    )
  }

  const at = inZone(message.sentAt ?? message.createdAt, timezone)
  const update = async (data: Update) => {
    const next = await updateProactiveItemFn({ data })
    if (next.message) setView(next)
    return next
  }

  return (
    <div className="flex w-full max-w-3xl flex-col gap-6">
      {message.agent && (
        <Button
          variant="ghost"
          size="sm"
          className="-ms-2.5 self-start text-muted-foreground"
          render={<Link to="/agents/$slug" params={{ slug: message.agent.slug }} search={{ tab: "proactive" }} />}
        >
          <ArrowLeftIcon data-icon="inline-start" />
          {t("pmsg.allSettings")}
        </Button>
      )}
      <PageHeader title={t("pmsg.title")} description={message.agent ? t("pmsg.from", { agent: message.agent.name, time: at }) : t("pmsg.fromNoAgent", { time: at })} />
      {message.text && <Original text={message.text} defaultOpen={items.length === 0} t={t} />}
      <section aria-labelledby="pmsg-items" className="flex flex-col gap-3">
        <h2 id="pmsg-items" className="text-overline text-muted-foreground">
          {t("pmsg.items")}
        </h2>
        {items.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t("pmsg.noItems")}</p>
        ) : (
          <ol className="flex flex-col gap-4">
            {items.map((item) => (
              <li key={item.id}>
                <ItemCard item={item} timezone={timezone} update={update} t={t} />
              </li>
            ))}
          </ol>
        )}
      </section>
    </div>
  )
}

// The message as it went out, folded: the items below are what to act on.
function Original({ text, defaultOpen, t }: { text: string; defaultOpen: boolean; t: T }) {
  const [open, setOpen] = React.useState(defaultOpen)
  return (
    <Collapsible open={open} onOpenChange={setOpen}>
      <CollapsibleTrigger render={<Button variant="outline" className="group/original" />}>
        {t("pmsg.original")}
        <ChevronDownIcon data-icon="inline-end" aria-hidden="true" className="transition-transform duration-150 ease-emphasized group-aria-expanded/original:rotate-180" />
      </CollapsibleTrigger>
      {/* Height is a transition like the accordion's, so a second tap mid-open turns it around. */}
      <CollapsibleContent className="h-(--collapsible-panel-height) overflow-hidden transition-[height] duration-200 ease-emphasized data-ending-style:h-0 data-ending-style:duration-150 data-starting-style:h-0">
        <p dir="auto" className="mt-3 rounded-lg bg-muted px-4 py-3 text-sm whitespace-pre-wrap [overflow-wrap:anywhere]">
          {text}
        </p>
      </CollapsibleContent>
    </Collapsible>
  )
}

function ItemCard({ item, timezone, update, t }: { item: ProactiveItem; timezone: string; update: (d: Update) => Promise<ProactiveMessageView>; t: T }) {
  const [busy, setBusy] = React.useState<ProactiveItemAction | "note" | null>(null)
  const busyRef = React.useRef(false)
  const [editing, setEditing] = React.useState(false)
  const [pickTime, setPickTime] = React.useState(false)
  const noteButton = React.useRef<HTMLButtonElement>(null)
  const actions = React.useRef<HTMLDivElement>(null)
  const Icon = itemIcon(item.subject)
  const cancelled = item.status === "dropped" && item.reason === "owner: cancelled"
  const s = cancelled ? { tone: "secondary" as const, key: "pmsg.status.cancelled" as Key } : (STATUS[item.status] ?? STATUS.pending)
  const open = OPEN.has(item.status)
  const textId = `pmsg-item-${item.id}`

  const stopEditing = () => {
    setEditing(false)
    requestAnimationFrame(() => noteButton.current?.focus())
  }

  // Undo is a reopen, which only restores an item that was sent or held.
  const undoable = item.status === "sent" || item.status === "pending"
  const act = async (data: Omit<Update, "id">, done: (v: ProactiveMessageView) => string, undo = undoable) => {
    if (busyRef.current) return false
    busyRef.current = true
    setBusy(data.action ?? "note")
    try {
      const v = await update({ id: item.id, ...data })
      const msg = done(v)
      if (undo && data.action && data.action !== "reopen") {
        toast.success(msg, { duration: 8000, action: { label: t("common.undo"), onClick: () => void act({ action: "reopen" }, () => t("pmsg.reopened"), false) } })
      } else {
        toast.success(msg)
      }
      // Done, Cancel and Reopen swap the buttons, so focus moves to the new first one.
      if (data.action && data.action !== "pause") requestAnimationFrame(() => actions.current?.querySelector("button")?.focus())
      return true
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    } finally {
      busyRef.current = false
      setBusy(null)
    }
  }
  const wakeOf = (v: ProactiveMessageView) => {
    const w = v.items.find((i) => i.id === item.id)?.wakeAt
    return w ? inZone(w, timezone) : ""
  }
  const pause = (data: Omit<Update, "id" | "action">) => act({ action: "pause", ...data }, (v) => t("pmsg.paused", { time: wakeOf(v) }))
  const spin = (a: ProactiveItemAction, icon: React.ReactNode) => (busy === a ? <Spinner data-icon="inline-start" aria-hidden="true" /> : icon)

  return (
    <Card size="sm">
      <CardContent className="flex flex-col gap-3">
        <div className="flex min-w-0 items-start gap-3">
          <Icon aria-hidden={true} className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
          <div className="flex min-w-0 flex-1 flex-col gap-1">
            <p id={textId} dir="auto" className={cn("status-tone text-sm text-pretty [overflow-wrap:anywhere]", !open && "text-muted-foreground")}>
              {item.text}
            </p>
            <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
              <StatusText tone={s.tone}>{t(s.key)}</StatusText>
              {item.status === "snoozed" && item.wakeAt && <span className="text-caption text-muted-foreground">{t("pmsg.pausedUntil", { time: inZone(item.wakeAt, timezone) })}</span>}
            </div>
          </div>
          {!editing && (
            <Button
              ref={noteButton}
              variant="ghost"
              size="icon"
              className="-me-1.5 -mt-1.5 text-muted-foreground"
              aria-label={t(item.ownerNote ? "pmsg.editNote" : "pmsg.addNote")}
              aria-describedby={textId}
              title={t(item.ownerNote ? "pmsg.editNote" : "pmsg.addNote")}
              onClick={() => setEditing(true)}
            >
              <NotebookPenIcon aria-hidden="true" />
            </Button>
          )}
        </div>

        {item.ownerNote && !editing && (
          <div className="flex flex-col gap-1 rounded-lg bg-muted px-3 py-2">
            <span className="text-overline text-muted-foreground">{t("pmsg.note")}</span>
            <ClampText text={item.ownerNote} lines={3} className="text-start text-sm [overflow-wrap:anywhere]" />
          </div>
        )}
        {editing ? (
          <NoteEditor item={item} t={t} onDone={stopEditing} save={(note) => act({ note }, () => t(note.trim() ? "pmsg.noteSaved" : "pmsg.noteCleared"), false)} />
        ) : (
          <div ref={actions} role="group" aria-labelledby={textId} className="flex flex-wrap items-center gap-2">
            {open ? (
              <>
                <Button aria-busy={busy === "done"} onClick={() => void act({ action: "done" }, () => t("pmsg.markedDone"))}>
                  {spin("done", <CheckIcon data-icon="inline-start" aria-hidden="true" />)}
                  {t("pmsg.done")}
                </Button>
                <DropdownMenu>
                  <DropdownMenuTrigger render={<Button variant="outline" aria-busy={busy === "pause"} />}>
                    {spin("pause", <PauseIcon data-icon="inline-start" aria-hidden="true" />)}
                    {t("pmsg.pause")}
                    <ChevronDownIcon data-icon="inline-end" aria-hidden="true" />
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="start" className="min-w-48">
                    <DropdownMenuGroup>
                      <DropdownMenuLabel>{t("pmsg.pauseFor")}</DropdownMenuLabel>
                      <DropdownMenuItem onSelect={() => void pause({ preset: "1h" })}>{t("pmsg.pause1h")}</DropdownMenuItem>
                      <DropdownMenuItem onSelect={() => void pause({ preset: "3h" })}>{t("pmsg.pause3h")}</DropdownMenuItem>
                      <DropdownMenuItem onSelect={() => void pause({ preset: "tomorrow" })}>{t("pmsg.pauseTomorrow")}</DropdownMenuItem>
                    </DropdownMenuGroup>
                    <DropdownMenuSeparator />
                    <DropdownMenuGroup>
                      <DropdownMenuItem onSelect={() => setPickTime(true)}>{t("pmsg.pauseCustom")}</DropdownMenuItem>
                    </DropdownMenuGroup>
                  </DropdownMenuContent>
                </DropdownMenu>
                <Button variant="ghost" aria-busy={busy === "cancel"} className="text-destructive-fg" onClick={() => void act({ action: "cancel" }, () => t("pmsg.cancelled"))}>
                  {spin("cancel", <XIcon data-icon="inline-start" aria-hidden="true" />)}
                  {t("pmsg.cancel")}
                </Button>
              </>
            ) : (
              item.status !== "firing" && (
                <Button variant="outline" aria-busy={busy === "reopen"} onClick={() => void act({ action: "reopen" }, () => t("pmsg.reopened"), false)}>
                  {spin("reopen", <RotateCcwIcon data-icon="inline-start" aria-hidden="true" />)}
                  {t("pmsg.reopen")}
                </Button>
              )
            )}
          </div>
        )}
      </CardContent>
      <PauseDialog open={pickTime} onOpenChange={setPickTime} t={t} pause={(until) => pause({ until })} />
    </Card>
  )
}

function NoteEditor({ item, t, onDone, save }: { item: ProactiveItem; t: T; onDone: () => void; save: (note: string) => Promise<boolean> }) {
  const [text, setText] = React.useState(item.ownerNote ?? "")
  const [saving, setSaving] = React.useState(false)
  const id = `note-${item.id}`
  return (
    <form
      className="flex flex-col gap-2"
      onSubmit={async (e) => {
        e.preventDefault()
        setSaving(true)
        const ok = await save(text)
        setSaving(false)
        if (ok) onDone()
      }}
    >
      <Field>
        <FieldLabel htmlFor={id} className="sr-only">
          {t("pmsg.note")}
        </FieldLabel>
        <Textarea
          id={id}
          autoFocus
          rows={3}
          maxLength={MAX_OWNER_NOTE_CHARS}
          placeholder={t("pmsg.notePlaceholder")}
          value={text}
          className="text-base md:text-sm"
          onChange={(e) => setText(e.target.value)}
        />
      </Field>
      <div className="flex justify-end gap-2">
        <Button type="button" variant="ghost" onClick={onDone}>
          {t("common.cancel")}
        </Button>
        <Button type="submit" disabled={saving}>
          {saving && <Spinner data-icon="inline-start" />}
          {t("common.save")}
        </Button>
      </div>
    </form>
  )
}

// A local date and time from the browser, which on the owner's phone is the
// owner's zone.
function localInput(ms: number) {
  const d = new Date(ms - new Date(ms).getTimezoneOffset() * 60_000)
  return d.toISOString().slice(0, 16)
}

function PauseDialog({ open, onOpenChange, t, pause }: { open: boolean; onOpenChange: (o: boolean) => void; t: T; pause: (until: number) => Promise<boolean> }) {
  const [value, setValue] = React.useState("")
  const [saving, setSaving] = React.useState(false)
  React.useEffect(() => {
    if (open) setValue(localInput(Date.now() + 2 * 3600_000))
  }, [open])
  const until = value ? new Date(value).getTime() : NaN
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>{t("pmsg.pauseTitle")}</DialogTitle>
        </DialogHeader>
        <form
          onSubmit={async (e) => {
            e.preventDefault()
            if (!Number.isFinite(until)) return
            setSaving(true)
            const ok = await pause(until)
            setSaving(false)
            if (ok) onOpenChange(false)
          }}
        >
          <Field>
            <FieldLabel htmlFor="pause-at">{t("pmsg.pauseAt")}</FieldLabel>
            <Input id="pause-at" type="datetime-local" required min={localInput(Date.now())} value={value} className="text-base md:text-sm" onChange={(e) => setValue(e.target.value)} />
          </Field>
          <DialogFooter className="mt-4">
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              {t("common.cancel")}
            </Button>
            <Button type="submit" disabled={saving || !Number.isFinite(until)}>
              {saving && <Spinner data-icon="inline-start" />}
              {t("pmsg.pause")}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

function ProactiveMessageSkeleton() {
  return (
    <PagePending page="pmsg.title" className="w-full max-w-3xl gap-6">
      <Skeleton className="h-7 w-40" />
      <PageHeaderSkeleton description="w-48" />
      <Skeleton className="h-8 w-32 rounded-full" />
      <Skeleton className="h-4 w-12" />
      {[0, 1, 2].map((i) => (
        <Skeleton key={i} className="h-28 w-full rounded-xl" />
      ))}
    </PagePending>
  )
}
