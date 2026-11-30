-- The owner's note on one proactive item, written on the item's page
-- (/app/n/<outboxId>). NULL when there's none. Rows from earlier builds read
-- as no note.
ALTER TABLE `nudges` ADD `owner_note` text;
