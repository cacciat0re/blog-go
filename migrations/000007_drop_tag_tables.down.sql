-- 恢复 tags + 链接表结构（数据不可恢复，见 000002/000003 的原始定义）。

CREATE TABLE IF NOT EXISTS tags
(
    id         BIGSERIAL PRIMARY KEY,
    slug       VARCHAR(255) NOT NULL,
    name       VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_tags_slug ON tags (slug);

CREATE TABLE IF NOT EXISTS article_tags
(
    article_id BIGINT NOT NULL REFERENCES articles (id) ON DELETE CASCADE,
    tag_id     BIGINT NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (article_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_article_tags_tag_id ON article_tags (tag_id);

CREATE TABLE IF NOT EXISTS picture_tags
(
    picture_id BIGINT NOT NULL REFERENCES pictures (id) ON DELETE CASCADE,
    tag_id     BIGINT NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (picture_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_picture_tags_tag_id ON picture_tags (tag_id);