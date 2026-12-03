-- One stored row per inbound channel message. WhatsApp can hand the same
-- message (same key id) to the client more than once when the sender's phone
-- re-sends it, and each copy used to become its own row and its own turn.
-- Earlier duplicates keep their history but lose the channel id, so the index
-- below can be built; the first copy of each keeps it (quotes still resolve).
UPDATE `messages` SET `channel_msg_id` = NULL
WHERE `role` = 'user' AND `channel_msg_id` IS NOT NULL
  AND EXISTS (
    SELECT 1 FROM `messages` AS `first`
    WHERE `first`.`chat_id` = `messages`.`chat_id`
      AND `first`.`role` = 'user'
      AND `first`.`channel_msg_id` = `messages`.`channel_msg_id`
      AND (`first`.`created_at` < `messages`.`created_at`
        OR (`first`.`created_at` = `messages`.`created_at` AND `first`.`rowid` < `messages`.`rowid`))
  );
--> statement-breakpoint
CREATE UNIQUE INDEX `messages_inbound_channel_msg` ON `messages` (`chat_id`, `channel_msg_id`) WHERE `role` = 'user' AND `channel_msg_id` IS NOT NULL;
