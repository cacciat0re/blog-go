-- tags 已迁移为 articles.tags text[]（000005 回填），picture 不再带 tags，
-- 链接表与 tags 表一并删除。

DROP TABLE IF EXISTS article_tags;
DROP TABLE IF EXISTS picture_tags;
DROP TABLE IF EXISTS tags;