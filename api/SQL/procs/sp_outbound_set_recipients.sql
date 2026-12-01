-- Narrows a message's recipient list after its local recipients were
-- delivered in-process (internal mail never rides an external transport):
-- persisting the remaining external recipients means a later retry can never
-- re-deliver the local ones.
CREATE OR REPLACE FUNCTION sp_outbound_set_recipients(p_id uuid, p_to_addrs text[])
RETURNS void
LANGUAGE sql AS $$
    UPDATE outbound_messages
    SET to_addrs = p_to_addrs, updated_at = now()
    WHERE id = p_id;
$$;
