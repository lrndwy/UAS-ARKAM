-- Server 4: MySQL initialization (run as root)
-- Creates application user and database

CREATE DATABASE IF NOT EXISTS uas_arkam CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

CREATE USER IF NOT EXISTS 'uas_app'@'%' IDENTIFIED BY 'CHANGE_ME_STRONG_PASSWORD';
GRANT SELECT, INSERT, UPDATE, DELETE ON uas_arkam.* TO 'uas_app'@'%';
FLUSH PRIVILEGES;

-- Then run backend/migrations/001_init_schema.sql against uas_arkam
