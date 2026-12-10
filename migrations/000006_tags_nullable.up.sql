-- articles.tags 允许 NULL：无 tags 的请求直接存 NULL，不再依赖应用层兜底。

ALTER TABLE articles ALTER COLUMN tags DROP NOT NULL;