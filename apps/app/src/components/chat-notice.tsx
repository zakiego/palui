// Something Palui sent to a chat outside a reply, in its transcript: a fixed
// text ("Model lagi off", a command reply, a retry hold), a reminder firing or
// a proactive message. It sits on Palui's side as an outlined notice, labeled
// by kind, instead of looking like a model answer.
import type * as React from "react"
import { AlarmClockIcon, BellIcon, InfoIcon } from "lucide-react"

import { Markdown, PlainText } from "@/components/markdown"
import { Bubble, BubbleContent } from "@/components/ui/bubble"
import { Message, MessageContent, MessageFooter } from "@/components/ui/message"
import type { NoticeKind } from "@/lib/api/chats"
import { ago } from "@/lib/format"
import { useT, type Key } from "@/lib/i18n"

const LABEL: Record<NoticeKind | "system", { icon: React.ReactNode; key: Key }> = {
  system: { icon: <InfoIcon aria-hidden className="size-3.5 shrink-0" />, key: "chats.notice" },
  reminder: { icon: <AlarmClockIcon aria-hidden className="size-3.5 shrink-0" />, key: "chats.notice.reminder" },
  proactive: { icon: <BellIcon aria-hidden className="size-3.5 shrink-0" />, key: "chats.notice.proactive" },
}

export function ChatNotice({ text, kind, format, at }: { text: string; kind?: NoticeKind | null; format?: "plain"; at?: number }) {
  const t = useT()
  const label = LABEL[kind ?? "system"]
  return (
    <Message align="start">
      <MessageContent>
        <Bubble variant="outline" align="start">
          <BubbleContent>
            <span className="mb-1 flex items-center gap-1.5 text-caption text-muted-foreground">
              {label.icon}
              {t(label.key)}
            </span>
            {format === "plain" ? <PlainText text={text} /> : <Markdown text={text} />}
          </BubbleContent>
        </Bubble>
        {at && (
          <MessageFooter>
            <time className="tabular-nums" dateTime={new Date(at).toISOString()}>
              {ago(at)}
            </time>
          </MessageFooter>
        )}
      </MessageContent>
    </Message>
  )
}
