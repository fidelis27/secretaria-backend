ALTER TABLE "groups"
    ADD COLUMN name VARCHAR(255) NULL;

UPDATE "groups" g
SET name = 'Grupo ' || i.name
FROM institutions i
WHERE g.institution_id = i.id AND g.name IS NULL;

ALTER TABLE "groups"
    ALTER COLUMN name SET NOT NULL;

ALTER TABLE "groups"
    ADD CONSTRAINT uq_groups_institution_name UNIQUE (institution_id, name);
