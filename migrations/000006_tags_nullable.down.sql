-- 回滚前需先把 NULL 行回填：UPDATE articles SET tags = '{}' WHERE tags IS NULL;
ALTER TABLE articles ALTER COLUMN tags SET NOT NULL;