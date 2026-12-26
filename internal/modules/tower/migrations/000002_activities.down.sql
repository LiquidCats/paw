DROP TABLE IF EXISTS votes;
ALTER TABLE IF EXISTS tower_versions DROP CONSTRAINT IF EXISTS fk_tower_versions_activity;
DROP TABLE IF EXISTS activities;
