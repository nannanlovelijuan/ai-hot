# 数据库 Schema 规格变更

## ADDED Requirements

### Requirement: items 表

系统 SHALL 创建 `items` 表，包含 PLAN.md 定义的全部字段，`url` 字段设置 UNIQUE 约束，并建立 `FULLTEXT INDEX ft_search (title, summary)`。

#### Scenario: 重复 URL 静默忽略

- GIVEN items 表已存在一条 url 为 "https://example.com/a" 的记录
- WHEN 执行 `INSERT IGNORE INTO items ... VALUES ('https://example.com/a', ...)`
- THEN 命令成功，affected rows = 0，表中仍只有一条该 URL 的记录

#### Scenario: 全文索引存在

- GIVEN items 表已创建
- WHEN 执行 `SHOW INDEX FROM items WHERE Key_name = 'ft_search'`
- THEN 返回至少一行，Index_type = 'FULLTEXT'

### Requirement: daily 表

系统 SHALL 创建 `daily` 表，`date` 字段（VARCHAR(10)）设置 UNIQUE 约束。

#### Scenario: 同日期日报唯一

- GIVEN daily 表中已有 date = '2026-05-09' 的记录
- WHEN 尝试再次 INSERT 相同 date 的记录（非 IGNORE）
- THEN MySQL 返回 Duplicate entry 错误

### Requirement: sources 表

系统 SHALL 创建 `sources` 表，`type` 字段为 ENUM('RSS','WEB','X_ACCOUNT')，`config` 为 JSON 类型。

#### Scenario: sources 表结构验证

- GIVEN 数据库已执行 init.sql
- WHEN 执行 `DESCRIBE sources`
- THEN 返回包含 id、type、name、config、enabled、fetch_interval、last_fetched_at、last_error 字段

### Requirement: GORM Model 定义

系统 SHALL 在 `backend/internal/model/` 下提供三个 GORM Model（Item、Daily、Source），字段类型与数据库 Schema 一致。

#### Scenario: AutoMigrate 无差异

- GIVEN GORM 连接到已执行 init.sql 的 MySQL
- WHEN 调用 `db.AutoMigrate(&Item{}, &Daily{}, &Source{})`
- THEN 返回 nil error（无需任何变更，Schema 已一致）
