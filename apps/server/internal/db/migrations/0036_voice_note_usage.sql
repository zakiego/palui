-- What send_voice_note spoke, in characters, so a chat's guests share a daily
-- cap (ElevenLabs bills per character). by_owner rows are kept for the count
-- but never capped. Rows older than two days are swept as new ones come in.
CREATE TABLE `voice_note_usage` (
	`id` text PRIMARY KEY NOT NULL,
	`chat_id` text NOT NULL,
	`agent_id` text,
	`chars` integer NOT NULL,
	`by_owner` integer DEFAULT 0 NOT NULL,
	`created_at` integer NOT NULL
);
--> statement-breakpoint
CREATE INDEX `voice_note_usage_chat_created` ON `voice_note_usage` (`chat_id`, `created_at`);
