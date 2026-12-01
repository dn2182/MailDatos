-- Daily activity for the panel's per-mailbox graph.
CREATE OR REPLACE FUNCTION sp_account_stats(p_account_id uuid, p_days integer DEFAULT 30)
RETURNS TABLE (day date, sent_count integer, received_count integer)
LANGUAGE sql STABLE AS $$
    SELECT s.day, s.sent_count, s.received_count
    FROM mailbox_stats s
    WHERE s.mailbox_id = p_account_id
      AND s.day > current_date - p_days
    ORDER BY s.day;
$$;
