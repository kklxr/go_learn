-- 从 4.project 第一阶段升级到 JWT 阶段：给 users 增加密码哈希列
-- AutoMigrate 会自动补列；本文件仅供对照阅读

ALTER TABLE users
    ADD COLUMN password_hash VARCHAR(255) NOT NULL DEFAULT '' AFTER email;
