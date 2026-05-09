# integration-ops：集成测试与运维部署

## 背景

所有功能轨道完成后，需要进行端到端链路验证、完善 Docker 生产部署配置、配置 Nginx 反向代理、接入飞书 Webhook 推送，并录入初始 20+ RSS 源和 30+ X 账号数据。

## 目标

- 验证 5 条完整链路：抓取→入库、AI 处理、API 响应、Flutter 端渲染、推送
- 完善 Docker Compose 生产配置（健康检查、资源限制、日志驱动）
- 配置 Nginx（Flutter SPA 路由 + API 反代 + 图片缓存）
- 实现飞书 Webhook：日报生成完成后推送交互式卡片
- 录入 `scripts/seed_sources.sql` 初始数据源
- 完成上线检查清单

## 非目标

- 不搭建 CI/CD 自动部署（手动 `docker compose pull && docker compose up -d` 足够）
- 不实现监控告警系统（日志查看和 Asynqmon 作为运维手段）

## 影响范围

- 修改 `docker-compose.yml`（补充健康检查和生产配置）
- 新增 `nginx/nginx.conf`
- 新增 `scripts/seed_sources.sql`
- 修改 `backend/internal/ai/daily.go`（补充飞书推送调用）
- 新增 `backend/internal/notifier/feishu.go`

## 成功标准

- 从零启动 `docker compose up -d` 后 5 分钟内 items 表有数据
- FAILED 状态条目 < 5%
- Flutter Web 精选页显示真实内容
- 飞书群收到测试日报卡片
- `/feed` 可被 Reeder 订阅
- 全部上线检查清单项通过
