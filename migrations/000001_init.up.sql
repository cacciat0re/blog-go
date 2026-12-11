-- Baseline schema.
--
-- Squashed from the development-time migrations 000001-000008 while the
-- database was still empty. Every table is created directly in its final
-- shape: articles are single-language, tags are a text[] column on articles,
-- and the translation/tag-link tables no longer exist.

CREATE TABLE IF NOT EXISTS categories
(
    id        BIGSERIAL PRIMARY KEY,
    slug      VARCHAR(255) NOT NULL,
    name      VARCHAR(255) NOT NULL,
    parent_id BIGINT REFERENCES categories (id) ON DELETE SET NULL
);

CREATE UNIQUE INDEX uq_categories_slug ON categories (slug);
CREATE INDEX idx_categories_parent_id ON categories (parent_id);

CREATE TABLE IF NOT EXISTS articles
(
    id               BIGSERIAL PRIMARY KEY,
    slug             VARCHAR(255) NOT NULL,
    status           VARCHAR(10)  NOT NULL,
    title            VARCHAR(255) NOT NULL,
    summary          VARCHAR(500) NOT NULL,
    markdown_content TEXT         NOT NULL,
    html_content     TEXT         NOT NULL,
    category_id      BIGINT REFERENCES categories (id) ON DELETE SET NULL,
    tags             TEXT[] DEFAULT '{}',
    author_id        VARCHAR(255),
    created_at       TIMESTAMPTZ,
    updated_at       TIMESTAMPTZ
);

CREATE UNIQUE INDEX uq_article_slug ON articles (slug);
CREATE INDEX idx_articles_status ON articles (status);
CREATE INDEX idx_articles_category_id ON articles (category_id);

-- Pictures: the gallery. Rows describe objects stored in S3; the database keeps
-- only metadata and the public URLs, exactly as the legacy backend did.
CREATE TABLE IF NOT EXISTS pictures
(
    id                BIGSERIAL PRIMARY KEY,
    filename          VARCHAR(255) NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    mime_type         VARCHAR(100) NOT NULL,
    size              BIGINT       NOT NULL,
    url               VARCHAR(500) NOT NULL,
    thumbnail_url     VARCHAR(500),
    alt               VARCHAR(500),
    uploader_id       VARCHAR(255),
    show_in_gallery   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX idx_pictures_show_in_gallery ON pictures (show_in_gallery);
CREATE INDEX idx_pictures_created_at ON pictures (created_at DESC);
