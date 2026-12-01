CREATE OR REPLACE FUNCTION sp_message_search(
    p_folder_id uuid,
    p_query text,
    p_limit integer DEFAULT 200
) RETURNS TABLE (uid bigint)
LANGUAGE sql STABLE AS $$
    SELECT m.uid
    FROM messages m
    WHERE m.folder_id = p_folder_id
      AND (m.subject ILIKE '%' || p_query || '%'
           OR m.from_addr ILIKE '%' || p_query || '%'
           OR EXISTS (SELECT 1 FROM unnest(m.to_addrs) t
                      WHERE t ILIKE '%' || p_query || '%'))
    ORDER BY m.uid
    LIMIT p_limit;
$$;
