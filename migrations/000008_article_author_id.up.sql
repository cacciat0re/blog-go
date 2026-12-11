-- Articles get an author: the Keycloak subject uuid, like pictures.uploader_id.
ALTER TABLE articles
    ADD COLUMN IF NOT EXISTS author_id VARCHAR(255);