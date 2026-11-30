// One of Palui's fixed texts in a chat transcript ("Model lagi off", a command
// reply, a retry hold). It reached the chat outside a reply, so it sits on
// Palui's side as an outlined notice instead of a model answer.
import { InfoIcon } from "lucide-react"

import { Markdown } from "@/components/markdown"
import { Bubble, BubbleContent } from "@/components/ui/bubble"
import { Message, MessageContent, MessageFooter } from "@/components/ui/message"
import { ago } from "@/lib/format"
import { useT } from "@/lib/i18n"

export function ChatNotice({ text, at }: { text: string; at?: number }) {
  const t = useT()
  return (
    <Message align="start">
      <MessageContent>
        <Bubble variant="outline" align="start">
          <BubbleContent>
            <span className="mb-1 flex items-center gap-1.5 text-caption text-muted-foreground">
              <InfoIcon aria-hidden className="size-3.5 shrink-0" />
              {t("chats.notice")}
            </span>
            <Markdown text={text} />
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
