# AI HOT 执行计划

> 参考站点：https://aihot.virxact.com/  
> 目标：复刻同类功能，三端（Web / iOS / Android）统一交付  
> 文档状态：规划阶段，未开始实现

---

## 2026-05-09 Playwright 对照结论

### 实测到的线上公开能力

| 路由 / 能力 | Playwright 实测结果 | 当前 OpenSpec 覆盖度 |
|---|---|---|
| `/` 精选页 | 分类筛选 + 搜索 + 时间线卡片 + 推荐理由 | 已覆盖 |
| `/all` 全量页 | 双层筛选（频道 × 分类）+ 分页 | 已覆盖 |
| `/daily` | 最新日报 + 历史侧栏 + 分区内容 | 已覆盖 |
| `/daily/:date` | 指定日期日报 | 已覆盖 |
| `/daily/archive` | 日报归档入口 | **未覆盖** |
| `/agent` | Skill / RSS / REST 三轨接入说明 | 部分覆盖 |
| `/about` | 项目介绍 + 社区二维码/联系方式 | 已覆盖 |
| `/changelog` | 更新日志时间线 | 已覆盖 |
| `/feedback` | 匿名反馈表单 | 已覆盖 |
| 主题切换 | dark / system / light 三态 | 已覆盖 |
| 登录入口 | 右上角登录跳转 | **未覆盖** |
| Skill 分发 | `/aihot-skill/` 与 `SKILL.md` 可直接安装 | **未覆盖** |
| RSS/REST 集成 | 面向 Reader 和 Agent 的公开接入 | 已覆盖，但文档细节不足 |

### 判断

- 按 `openspec/changes` 现有开发计划，**可以复刻该站 80%-85% 的公开可见能力**，核心信息流、日报、静态页、RSS、反馈、主题切换都已经在范围内。
- 真正的缺口不在“有没有页面”，而在 **Web 产品形态** 和 **集成分发能力**：当前计划更像“跨端 App + 公开 API”，目标站则明显是“Web 优先的内容产品 + Agent 接入门户”。
- 如果坚持现有路线，功能上能复刻；如果目标是“Web 端体验不输它，甚至更好”，当前计划还需要补 4 条轨道：`/daily/archive`、Skill 分发、反馈分诊、登录/用户状态。

### 关键风险

| 风险 | 影响 | 结论 |
|---|---|---|
| Flutter Web 作为主 Web 载体 | 首屏、SEO、文档页体验、分享落地页通常弱于 SSR/RSC 站点 | 想做成“更好”的 Web 产品，有明显风险 |
| Agent 页只有静态说明，没有可安装产物 | 无法达到目标站“一句话安装 skill”的接入效果 | 必须补静态分发目录和版本策略 |
| 日报只有 `/daily` 和 `/daily/:date` | 历史导航完整性不足 | 建议补 `/daily/archive` |
| 反馈只存储，不分发 | 响应链路不闭环 | 建议写库后同步飞书或内部群 |
| 没有登录入口和用户态设计 | 无法承接“已读跨端同步 / 收藏 / 订阅”类增强能力 | 复刻 MVP 可不做，想超越则建议预留 |

---

## 技术栈

| 层级 | 技术选型 | 说明 |
|---|---|---|
| 前端 | Flutter | Web + iOS + Android 三端统一 |
| 路由 | go_router | 语义化 URL，Web 端可分享 |
| 状态管理 | Provider | 轻量，够用 |
| HTTP 客户端 | Dio | Flutter 端 API 调用 |
| 后端框架 | Go + Gin | API Server |
| 后端 Worker | Go + Asynq | 抓取 + AI 处理后台任务 |
| 数据库 | MySQL 8.0+ | 主存储，JSON 列存日报 |
| ORM | GORM | Go 端数据库操作 |
| 全文搜索 | MySQL FULLTEXT | MATCH...AGAINST，替代 pg_trgm |
| 任务队列 | Asynq + Redis | 后台任务调度 |
| AI 模型 | DeepSeek（默认） | 可通过配置切换任意厂商 |
| 图片处理 | Go imaging + webp | 图片代理 + WebP 压缩 |
| RSS 解析 | gofeed | Go 端 RSS/Atom 解析 |
| RSS 生成 | gorilla/feeds | 标准 RSS 2.0 输出 |
| 部署 | Docker Compose | 自托管，self-hosted |
| 反向代理 | Nginx | Flutter Web 静态 + API 转发 |

> 注：2026-05-09 的 Playwright 实测显示目标站是典型 Web 优先站点，带明显的服务端预取/SSR 特征。  
> 如果目标是“功能复刻 + 三端统一”，保留 Flutter 方案可行；如果目标是“Web 体验更好”，建议把 Web 端改为 `Next.js`，Flutter 仅保留移动端，或直接放弃 Flutter Web。

---

## 项目目录结构

```
ai-hot/
├── backend/
│   ├── cmd/
│   │   ├── api/main.go          # HTTP API Server
│   │   └── worker/main.go       # 抓取 + AI 处理 Worker
│   ├── internal/
│   │   ├── handler/             # Gin Route Handlers
│   │   │   ├── items.go
│   │   │   ├── daily.go
│   │   │   ├── proxy.go
│   │   │   └── feed.go
│   │   ├── service/             # 业务逻辑层
│   │   │   ├── items.go
│   │   │   └── daily.go
│   │   ├── model/               # GORM Models
│   │   │   ├── item.go
│   │   │   ├── daily.go
│   │   │   └── source.go
│   │   ├── ai/                  # AI 业务逻辑
│   │   │   ├── summary.go
│   │   │   ├── scoring.go
│   │   │   ├── reason.go
│   │   │   └── daily.go
│   │   ├── fetcher/             # 数据抓取
│   │   │   ├── rss.go
│   │   │   └── web.go
│   │   ├── scheduler/           # Asynq 任务定义
│   │   └── middleware/          # Gin 中间件
│   └── packages/
│       └── ai/                  # AI Provider 抽象层
│           ├── provider.go      # 接口定义
│           ├── deepseek.go      # DeepSeek 实现
│           ├── claude.go        # Claude 实现
│           ├── openai.go        # OpenAI 实现
│           └── factory.go       # 工厂方法
├── frontend/
│   ├── lib/
│   │   ├── api/                 # API Client (Dio)
│   │   ├── models/              # 数据模型
│   │   ├── pages/               # 各页面
│   │   ├── widgets/             # 复用组件
│   │   ├── theme/               # 主题系统
│   │   └── router.dart          # go_router 路由配置
│   ├── ios/
│   ├── android/
│   └── web/
├── docker-compose.yml
├── .env.example
└── scripts/
    ├── init.sql                 # 数据库初始化
    └── seed_sources.sql         # 初始数据源
```

---

## 数据模型

### items 表

```sql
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

  -- AI 处理结果
  summary       TEXT,
  category      ENUM('ai-models','ai-products','industry','paper','tip'),
  score         TINYINT UNSIGNED,
  is_selected   BOOLEAN      NOT NULL DEFAULT FALSE,
  reason        TEXT,
  tags          JSON,
  media_urls    JSON,

  -- 状态
  status        ENUM('PENDING','PROCESSING','DONE','FAILED') NOT NULL DEFAULT 'PENDING',
  processed_at  DATETIME,
  error_msg     TEXT,

  FULLTEXT INDEX ft_search (title, summary)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### daily 表

```sql
CREATE TABLE daily (
  id            VARCHAR(36)  PRIMARY KEY,
  date          VARCHAR(10)  NOT NULL UNIQUE,  -- "2026-05-09"
  generated_at  DATETIME     NOT NULL,
  window_start  DATETIME     NOT NULL,
  window_end    DATETIME     NOT NULL,
  content       JSON         NOT NULL           -- sections[]
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### sources 表

```sql
CREATE TABLE sources (
  id              VARCHAR(36)  PRIMARY KEY,
  type            ENUM('RSS','WEB','X_ACCOUNT') NOT NULL,
  name            VARCHAR(255) NOT NULL,
  config          JSON         NOT NULL,        -- url / selector / handle 等
  enabled         BOOLEAN      NOT NULL DEFAULT TRUE,
  fetch_interval  INT          NOT NULL DEFAULT 15,  -- 分钟；当前阶段由全局 Cron 固定间隔，此字段保留供后续按源动态调度
  last_fetched_at DATETIME,
  last_error      TEXT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

---

## 公开 API 端点

```
GET /api/public/items
    ?mode=selected|all               默认 selected
    ?category=ai-models|...|tip      分类筛选
    ?source_type=RSS|WEB|X_ACCOUNT   信源类型筛选（/all 页双层筛选所需）
    ?since=<ISO-8601>                时间窗口起点
    ?q=<keyword>                     全文搜索（MySQL FULLTEXT）
    ?take=40                         每页数量，最大 100
    ?cursor=<base64>                 游标分页

GET /api/public/daily                 最新日报
GET /api/public/daily/:date           指定日期日报
GET /api/public/dailies?take=N        日报列表

GET /api/img-proxy?u=<encoded-url>    图片代理 + WebP 压缩

GET /feed                             RSS 精选最新 50 条
GET /feed/all                         RSS 全部最新 50 条
GET /feed/daily                       RSS 日报最新 30 期
GET /rss  /feed.xml  /rss.xml         → 重定向到 /feed
```

---

## AI 模型抽象层

所有 AI 操作通过统一接口，切换厂商只改环境变量。API Key 按约定解析：`<UPPER(PROVIDER)>_API_KEY`（如 `AI_SUMMARY_PROVIDER=openai` → 读取 `OPENAI_API_KEY`）：

```
AI_SUMMARY_PROVIDER=deepseek
AI_SUMMARY_MODEL=deepseek-chat
DEEPSEEK_API_KEY=sk-xxx          # provider=deepseek 时读取

# 切换到 OpenAI：
# AI_SUMMARY_PROVIDER=openai
# AI_SUMMARY_MODEL=gpt-4o
# OPENAI_API_KEY=sk-yyy

AI_SCORING_PROVIDER=deepseek
AI_SCORING_MODEL=deepseek-chat
AI_DAILY_PROVIDER=deepseek
AI_DAILY_MODEL=deepseek-reasoner
```

支持厂商：DeepSeek（默认）、Claude、OpenAI

| 操作 | 当前模型 | 说明 |
|---|---|---|
| 摘要生成 | deepseek-chat | 100-150 字中文摘要 |
| 评分 + 分类 | deepseek-chat | JSON output，单次调用 |
| 推荐理由 | deepseek-chat | 50 字内，仅精选条目 |
| 日报生成 | deepseek-reasoner | 需推理排序，用推理模型 |

---

## Phase 0｜地基

> 顺序执行，Phase 1 的所有轨道依赖本阶段完成

### P0-A｜技术选型确认
- 产出：`tech-stack.md`，所有选型锁定

### P0-B｜数据库 Schema 设计
- 三张核心表：items / daily / sources
- MySQL FULLTEXT 索引
- GORM Model 定义
- 产出：`scripts/init.sql` + GORM models

### P0-C｜项目结构搭建
- pnpm workspace 初始化（或直接分目录）
- Go modules 初始化（backend）
- Flutter 项目初始化（frontend）
- ESLint / golangci-lint / dart analyze 配置
- CI 框架（GitHub Actions 或本地 Makefile）
- 产出：可编译的空项目骨架

---

## Phase 1｜核心后端（4 轨并行）

> P0 全部完成后，4 轨同时启动

---

### P1-A｜数据抓取层

**P1-A1｜RSS 统一抓取器**
- 库：`gofeed`
- 支持 RSS 2.0 / Atom，自动识别
- X/Twitter 通过自建 RSSHub 实例转 RSS，复用本抓取器
- 超时控制：10 秒
- 入库：INSERT IGNORE（url 唯一索引自动去重）
- 新条目自动入 ai-queue

初始 RSS 源：

| 源 | 类型 |
|---|---|
| IT之家 | 资讯 |
| Hugging Face Blog | 技术 |
| Google AI Blog | 官方 |
| Apple ML Research | 论文 |
| OpenAI Blog | 官方 |
| Anthropic Research | 论文 |
| Cursor Blog | 产品 |
| Claude Code Releases | 产品 |
| RSSHub → X 账号（30+） | 推文 |

**P1-A2｜网页抓取器**
- 一级：Go HTTP + `goquery`（静态页）
- 二级：`chromedp` 无头浏览器（JS 渲染降级）
- 配置化：CSS 选择器存 Source.Config JSON
- 适用于无 RSS 的官网（如 Runway News）

**P1-A3｜任务调度系统**
- Asynq + Redis
- 队列：`fetch:rss`（15min，全局固定，不读 `fetch_interval`）/ `fetch:web`（60min，同上）/ `fetch:compensate`（5min，补偿扫描）/ `ai:process`（即时）/ `daily:generate`（02:00 Cron）
- 失败重试：3 次，指数退避
- 监控：Asynq Mon（8081 端口）

**P1-A4｜去重 + 入库**
- INSERT IGNORE 静默丢弃重复 URL
- 新条目写入后立即 enqueue ai:process（fire-and-forget）
- MySQL 与 Redis 无跨系统事务：`fetch:compensate` 每 5 分钟扫描 `status=PENDING AND discovered_at < NOW()-10min` 的孤立条目并补发 ai:process，兜底入队失败场景

---

### P1-B｜AI 处理管线

```
ai-queue 消费
  → 获取原文内容（title + 正文前 2000 字）
  → 并发调用：摘要生成 ‖ 评分+分类+标签
  → 合并结果
  → score >= 70 → 生成推荐理由 → is_selected=true
  → 写回 items 表（status=DONE）
```

**P1-B1｜摘要生成**（deepseek-chat）
- 100-150 字中文摘要
- 保留关键数字、模型名、公司名

**P1-B2｜评分 + 分类 + 标签**（deepseek-chat）
- 合并为单次调用，JSON output
- score 0-100，category 5 类，tags 数组

**P1-B3｜精选判断 + 推荐理由**（deepseek-chat）
- 阈值：score >= 70
- 推荐理由：50 字内，面向中文 AI 从业者

**P1-B4｜日报生成器**（deepseek-reasoner）
- Cron：每天 02:00 CST（18:00 UTC）——延迟 2 小时为异步 AI 处理保留宽限期，避免漏收午夜前发布、凌晨处理完成的条目
- 窗口：前一天 `published_at` 在 00:00-23:59 CST 之间、`status=DONE` 的全部条目
- 按 category 分组，5 个 section 并发生成
- 已存在同日日报时默认跳过（INSERT IGNORE）；支持 `force=true` payload 触发补跑（覆盖重写）
- 写入 daily 表，触发飞书推送

**错误处理**：Asynq 重试 3 次 → 超限标记 FAILED，不阻塞队列

**成本估算**（~100 条/天）：

| 操作 | 模型 | 日成本 |
|---|---|---|
| 摘要 | deepseek-chat | ~$0.05 |
| 评分+分类 | deepseek-chat | ~$0.01 |
| 推荐理由 | deepseek-chat | ~$0.005 |
| 日报 | deepseek-reasoner | ~$0.05 |
| **合计** | | **~$0.12/天** |

---

### P1-C｜后端 API 层

**P1-C1｜Items API**
- 游标分页：keyset pagination（published_at, id）
- 筛选参数：`mode` / `category` / `source_type`（RSS/WEB/X_ACCOUNT，支持两参数组合）
- 全文搜索：MATCH(title, summary) AGAINST(? IN BOOLEAN MODE)
- Redis 缓存：精选首页 5 分钟，带参数 2 分钟，搜索不缓存

**P1-C2｜Daily API**
- 最新日报 / 指定日期 / 列表
- Redis 缓存：1 小时

**P1-C3｜图片代理**
- 白名单域名校验（pbs.twimg.com 等）
- WebP 压缩：quality=80
- 文件缓存：7 天
- Cache-Control: public, max-age=604800

**P1-C4｜RSS XML 输出**
- gorilla/feeds 生成标准 RSS 2.0
- 精选 50 条 / 全部 50 条 / 日报 30 期
- RSS URL 别名：/rss /feed.xml /rss.xml → /feed

**中间件**
- 限流：100 req/min（API）/ 300 req/min（图片代理）
- CORS：允许所有来源（Flutter Web 需要）
- 结构化日志：zap

---

### P1-D｜前端应用壳（Flutter）

**P1-D1｜设计系统**
- 颜色 Token：深色（#060814 背景）/ 浅色 两套
- Score 颜色：绿（>=80）/ 橙（60-79）/ 灰（<60）
- 字体、间距、圆角、Divider 规范

**P1-D2｜应用布局**
- 桌面（>=768px）：左侧 220px 固定侧边栏 + 右侧内容
- 移动（<768px）：顶部 AppBar + 底部 NavigationBar + Drawer
- AppShell 组件根据屏幕宽度自动切换

**P1-D3｜主题切换**
- Three-state：dark（品牌默认）/ light / system
- ThemeProvider + ChangeNotifier
- SharedPreferences 持久化

**P1-D4｜路由框架**
- go_router + ShellRoute（AppShell 包裹）
- 页面：/ /all /daily /daily/:date /daily/archive /agent /about /changelog /feedback
- Web 端 URL 语义化，可直接分享

**关键依赖包**
```yaml
go_router: ^14.0.0
provider: ^6.1.0
dio: ^5.4.0
shared_preferences: ^2.2.0
cached_network_image: ^3.3.0
intl: ^0.19.0
```

---

## Phase 2｜功能页面（5 轨并行）

> Phase 1 全部完成后，5 轨同时启动

---

### P2-A｜信息流页面

**P2-A1｜Timeline 组件**（核心，其他依赖它）

组件树：
```
TimelinePage
  └── TimelineDay（按天分组）
        ├── DayHeader（"5月9日"）
        └── TimelineItem
              ├── TimeLabel（时间）
              ├── TimelineRail（竖线 + 圆点）
              └── TimelineCard
                    ├── CardHead（头像 + 来源 + handle + ScoreBadge）
                    ├── CardTitle（外链，点击置灰 + 打开浏览器）
                    ├── CardSummary
                    ├── MediaGrid（图片网格）
                    ├── TagRow
                    └── ReasonRow（仅精选）
```

**P2-A2｜精选页 `/`**
- 分类筛选 SegmentedButton（全部/模型/产品/行业/论文/技巧）
- 搜索框
- 无限滚动 + 游标分页

**P2-A3｜全部 AI 动态 `/all`**
- 双层筛选：信源类型（一手信源/资讯/推文）× 分类
- 40 条/页翻页器
- 复用 Timeline 组件

**P2-A4｜已读置灰**
- 点击标题 → 写 SharedPreferences（key: `read_urls`）
- 页面加载时批量检查，已读条目 Opacity: 0.4

**P2-A5｜图片大图查看器**
- GridView（1图全宽 / 2-4图 2列网格）
- 点击打开 Dialog 全屏查看
- 左右滑动切换（多图）

---

### P2-B｜日报页面

**P2-B1｜日报布局**
- 桌面：左 200px 历史侧边栏 + 右内容
- 移动：顶部下拉选日期 + 全屏内容

**P2-B2｜日报详情内容**
- 每个 section：序号 + 分类名 + 条目数
- 每条：h3 标题 + 来源 badge + 摘要 + 原文链接

**P2-B3｜历史侧边栏**
- 按月 ExpansionTile 分组
- 每天：日期数字 + 当日头条标题（一行截断）
- 当前日期高亮
- 提供“全部日报”入口，进入 `/daily/archive`

---

### P2-C｜静态页面

| 页面 | 内容 | API |
|---|---|---|
| About `/about` | Hero + 个人介绍 + 二维码卡片（微信/飞书） | 无 |
| Changelog `/changelog` | 时间线（日期+时间+类型+描述） | 无（hardcode） |
| Agent 接入 `/agent` | Tab（Skill/RSS/REST）+ 参数表 + 安装命令 + 代码块 | 无 |
| Feedback `/feedback` | 匿名表单 + 提交 + 提交成功后的内部同步提示 | POST /api/feedback |

---

### P2-E｜超越目标站的增量能力

**P2-E1｜Skill 分发目录**
- 提供 `/aihot-skill/` 静态目录
- 公开 `SKILL.md`
- Agent 页直接给出一句话安装命令
- 版本号跟随 changelog 更新

**P2-E2｜日报归档页 `/daily/archive`**
- 独立归档页，按月展示全部日报
- 支持从历史侧栏和导航入口进入
- 兼容桌面与移动端

**P2-E3｜反馈分诊**
- `POST /api/feedback` 写 MySQL
- 成功后同步飞书群或内部群
- 标记来源（Web / Agent / RSS 文档页）

**P2-E4｜登录壳与用户状态预留**
- 右上角保留登录入口
- 未登录可匿名浏览全部公开内容
- 登录后第一期只做已读同步预留，不急着做完整账号系统

**P2-E5｜接入资产公开化**
- 发布 OpenAPI 3.1 文档静态页或原始文件下载
- REST / RSS / Skill 三轨都给出真实可复制链接
- 让站点本身就是“Agent 接入门户”，不是单纯说明页

---

### P2-D｜推送通知

**P2-D1｜飞书 Webhook**
- 日报生成完成后触发
- 消息格式：飞书交互式卡片（标题 + section 列表 + 跳转按钮）

**P2-D2｜RSS 输出**（P1-C4 已实现，本阶段验收）
- 确认 3 个 Feed 端点可被主流 RSS Reader 正常订阅
- 测试工具：Reeder / Folo / Inoreader

---

## Phase 3｜集成与上线（顺序执行）

---

### P3-A｜端到端集成测试

验证 5 条完整链路：

| 链路 | 关键验证点 |
|---|---|
| 抓取 → 入库 | 新条目写入，重复 URL 丢弃 |
| AI 处理 | 摘要/评分/分类正确，FAILED 率 < 5% |
| API 响应 | 所有端点返回正确结构，游标分页正确 |
| Flutter 端 | 首屏、滚动加载、已读、图片、主题、响应式 |
| 推送 | 飞书群收到日报，RSS 可订阅 |

关键边界场景：

| 场景 | 预期 |
|---|---|
| 重复 URL | INSERT IGNORE 静默丢弃 |
| AI 超时 | 重试 3 次，超限标 FAILED |
| 空日报 | 跳过生成，不推送 |
| 图片域名不在白名单 | 403 |
| 游标非法 | 返回第一页 |

---

### P3-B｜运维配置

**Docker Compose 服务**

| 服务 | 镜像 | 端口 | 说明 |
|---|---|---|---|
| mysql | mysql:8.0 | 3306 | |
| redis | redis:7-alpine | 6379 | |
| api | 自建 Go 镜像 | 8080 | |
| worker | 自建 Go 镜像 | 内部 | |
| nginx | 多阶段 Dockerfile（flutter:stable 构建 → nginx:alpine） | 80/443 | 构建步骤内嵌镜像，compose up 即完整部署，无需宿主机预先构建前端 |
| asynqmon | hibiken/asynqmon | 8081 | |

**关键环境变量**
```
DB_DSN                      MySQL 连接串
REDIS_URL                   Redis 连接串
DEEPSEEK_API_KEY            provider=deepseek 时使用
OPENAI_API_KEY              provider=openai 时使用
CLAUDE_API_KEY              provider=claude 时使用
FEISHU_WEBHOOK_URL          飞书群 Webhook
```

**监控指标（每日检查）**
- items 每日新增数量（抓取正常性）
- FAILED 状态条目数
- ai-queue 积压长度
- daily 表每天是否生成
- 图片代理缓存命中率

**Nginx 配置要点**
- Flutter Web：`try_files $uri /index.html`（SPA 路由）
- API：`proxy_pass http://api:8080`
- 图片代理：`proxy_cache_valid 200 7d`

---

### P3-C｜数据源初始配置

初始录入 20+ 个 RSS 源（IT之家、HF Blog、Google AI、Apple ML、OpenAI、Anthropic、Cursor 等）+ 30+ 个 X 账号（通过 RSSHub 转 RSS）。

**上线检查清单**

```
基础设施
  □ MySQL 运行，表结构和索引就位
  □ Redis 运行，Asynq 队列可见
  □ 所有容器健康

数据链路
  □ RSS 首轮抓取完成，items 表有数据
  □ AI 队列清空，FAILED < 5%
  □ 精选条目 >= 5 条
  □ 日报手动生成成功

API 层
  □ /api/public/items 返回正确数据
  □ /api/public/daily 返回今日日报
  □ /feed 可被 RSS Reader 订阅
  □ /api/img-proxy 图片代理正常

前端
  □ Flutter Web 精选页显示内容
  □ 移动端 App 打包可访问
  □ 主题切换正常
  □ 日报页有数据
  □ `/daily/archive` 可访问并能浏览历史

推送
  □ 飞书群收到测试日报
  □ Cron 02:00 CST 日报任务注册成功

反馈
  □ Web 端提交反馈后写库成功
  □ 内部群同步收到反馈

接入
  □ `/agent` 中 Skill / RSS / REST 三个 Tab 都是可用真链接
  □ `/aihot-skill/SKILL.md` 可被 Agent 直接安装
  □ OpenAPI 文档可公开访问
```

---

## 并行执行总览

```
Phase 0（约 2 天，顺序）
  P0-A 技术选型 → P0-B Schema → P0-C 项目骨架

Phase 1（约 5-7 天，4 轨并行）
  ┌─ P1-A 数据抓取层
  ├─ P1-B AI 处理管线
  ├─ P1-C 后端 API 层
  └─ P1-D 前端应用壳

Phase 2（约 6-8 天，5 轨并行）
  ┌─ P2-A 信息流页面（最重，Timeline 组件）
  ├─ P2-B 日报页面
  ├─ P2-C 静态页面（最轻，可最后做）
  ├─ P2-D 推送通知
  └─ P2-E 超越目标站的增量能力

Phase 3（约 2-3 天，顺序）
  P3-A 集成测试 → P3-B 运维配置 → P3-C 数据源录入 → 上线
```

**关键路径（Critical Path）**：  
`P0-A → P0-B → P1-B AI管线 → P1-B4 日报生成 → P2-B 日报页 → P2-E 接入资产公开化`

**最大并行度**：Phase 1 有 4 个独立轨道，Phase 2 有 5 个独立轨道。
