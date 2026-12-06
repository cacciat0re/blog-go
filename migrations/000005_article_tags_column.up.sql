-- tags 改为 articles 上的 text[] 列（存储层 pq.StringArray，传输层 []string）。
-- 旧的 tags + article_tags 关联表数据回填进数组，表保留不删，确认无误后可手动清理。

ALTER TABLE articles
    ADD COLUMN IF NOT EXISTS tags TEXT[] NOT NULL DEFAULT '{}';

UPDATE articles a
SET tags = ag.tags
FROM (
    SELECT art.article_id, array_agg(t.slug ORDER BY t.slug) AS tags
    FROM article_tags art
    JOIN tags t ON t.id = art.tag_id
    GROUP BY art.article_id
) ag
WHERE ag.article_id = a.id;
