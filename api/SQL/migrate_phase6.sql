-- Phase 6 one-shot migration: fold domain_aliases into domains.alias_of.
-- Run once against a live DB still on the pre-Phase-6 schema, before
-- reapplying schema.sql (which already reflects the post-migration shape)
-- and the procs. Migrated aliases land as 'pending' (table defaults) so the
-- operator re-verifies them through the new domain-create/DNS flow.
BEGIN;

ALTER TABLE domains ADD COLUMN IF NOT EXISTS alias_of uuid REFERENCES domains(id);
ALTER TABLE domains ADD CONSTRAINT domains_alias_of_check CHECK (alias_of <> id);

INSERT INTO domains (name, alias_of)
SELECT da.alias_name, da.target_domain_id
FROM domain_aliases da
WHERE NOT EXISTS (SELECT 1 FROM domains d WHERE d.name = da.alias_name);

DROP TABLE domain_aliases;

COMMIT;
