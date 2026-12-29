-- Free Echo tickets come every few hours now, not once a day. A game day began at 8 PM in Thailand, and so does the wait of whoever was counting from one
ALTER TABLE "public"."user_balance" RENAME COLUMN "echo_ticket_day" TO "echo_ticket_at";
ALTER TABLE "public"."user_balance" ALTER COLUMN "echo_ticket_at" TYPE timestamptz USING (("echo_ticket_at" + TIME '20:00') AT TIME ZONE 'Asia/Bangkok');
