CREATE DATABASE IF NOT EXISTS aihot CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE aihot;

CREATE TABLE items (
  id            VARCHAR(36)  PRIMARY KEY,
  title         TEXT         NOT NULL,
  title_en      TEXT,
  url           VARCHAR(2048) NOT NULL UNIQUE,
  source_id     VARCHAR(36)  NOT NULL,
  source_name   VARCHAR(255),
  source_handle VARCHAR(100),
  source_avatar VARCHAR(2048),
  published_at  DATETIME     NOT NULL,
  discovered_at DATETIME     NOT NULL DEFAULT NOW(),
  raw_content   LONGTEXT,
  summary       TEXT,
  category      ENUM('ai-models','ai-products','industry','paper','tip'),
  score         TINYINT UNSIGNED,
  is_selected   BOOLEAN      NOT NULL DEFAULT FALSE,
  reason        TEXT,
  tags          JSON,
  media_urls    JSON,
  status        ENUM('PENDING','PROCESSING','DONE','FAILED') NOT NULL DEFAULT 'PENDING',
  processed_at  DATETIME,
  error_msg     TEXT,
  FULLTEXT INDEX ft_search (title, summary)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE daily (
  id            VARCHAR(36)  PRIMARY KEY,
  date          VARCHAR(10)  NOT NULL UNIQUE,
  generated_at  DATETIME     NOT NULL,
  window_start  DATETIME     NOT NULL,
  window_end    DATETIME     NOT NULL,
  content       JSON         NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE sources (
  id              VARCHAR(36)  PRIMARY KEY,
  type            ENUM('RSS','WEB','X_ACCOUNT') NOT NULL,
  name            VARCHAR(255) NOT NULL,
  config          JSON         NOT NULL,
  enabled         BOOLEAN      NOT NULL DEFAULT TRUE,
  fetch_interval  INT          NOT NULL DEFAULT 15,
  last_fetched_at DATETIME,
  last_error      TEXT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS feedback (
  id         VARCHAR(36)  PRIMARY KEY,
  content    TEXT         NOT NULL,
  contact    VARCHAR(200),
  created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  ip         VARCHAR(45)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
