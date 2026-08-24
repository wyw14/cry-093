# 时间银行技能互助与履约结算平台

该项目把可提供技能、求助任务、解释型匹配、邀约、履约状态机、时间币复式流水、争议和评价串成一条离线可运行的业务闭环。生产 Go 代码按 `domain`、`application`、`repository`、`transport`、`platform` 分层，接口由应用层拥有，时钟和 ID 可替换。

## 本地运行

需要 Go 1.24+。执行 `go test ./...`、`go test -race ./...`、`go vet ./...` 或 `go run ./cmd/server`。演示数据包含 `u-alice` 和 `u-bob`，HTTP API 位于 `/api/v1`。数据库迁移位于 `migrations/`，演示仓储默认使用内存适配器，PostgreSQL schema 可通过 Compose 初始化。

## 状态和安全

求助任务依次经历 open、invited、scheduled、in_progress/paused、completed 或 disputed；接受邀约时应冻结时间币，双方确认后结算，争议保持冻结。精确地址只在确认关系上由授权接口解密。审计事件追加写入并包含操作者、来源、前后差异、原因和 UTC 时间。文件策略校验扩展名、MIME、大小和摘要，日志不记录令牌或附件正文。

## 限制

当前仓储提供确定性内存演示适配器，PostgreSQL schema 和 OpenAPI 已准备好；生产部署应接入 pgx 实现、短期访问令牌及可撤销刷新令牌，并配置真实密钥管理。前端目录保留离线壳，业务 API 不依赖 CDN、在线地图或外部通知服务。
