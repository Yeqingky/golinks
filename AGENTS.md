# AGENTS.md

## 项目概况

Golinks 是一个单用户自托管短链系统. 后端为 Go + Gin, 业务数据存储在 PostgreSQL, GeoIP mmdb 存储在挂载目录, Redis 仅作为可选的重定向缓存, 前端为 React + Vite 的单页应用, 以纯 CSR 方式运行, 构建产物通过 `//go:embed` 嵌入 Go 二进制.

项目只有一个管理员账号. 管理员通过首次访问 Web 界面创建, 账号和密码存储在 PostgreSQL. 所有管理接口和页面都必须登录后使用, 不提供注册或多用户能力.

## 技术栈

- 后端: Go 1.26+, Gin, pgx, golang-jwt, bcrypt, maxminddb-golang.
- 数据库: PostgreSQL.
- 缓存: Redis, 可选.
- 前端: React 19, TypeScript, Tailwind CSS 4, Vite.
- 构建: pnpm, Docker, Docker Compose.

## 目录结构

- `cmd/golinks/`: 应用入口, HTTP 服务生命周期, Redis 预热启动.
- `internal/auth/`: 单管理员认证, 密码哈希, 会话.
- `internal/cache/`: Redis 重定向缓存, 域名与短链规则.
- `internal/clientip/`: 访客 IP 来源解析和请求头候选发现.
- `internal/clicklog/`: 进程内 ref 日志缓存和访问计数, 每 20 秒批量落库.
- `internal/config/`: 启动环境变量和命令行参数.
- `internal/database/`: PostgreSQL 连接和迁移.
- `internal/geoip/`: GeoIP mmdb 下载, SHA-256 校验, 文件装载和历史 ref 日志异步回填.
- `internal/server/`: HTTP 路由, API, 重定向, 域名规则.
- `internal/shortcode/`: 可配置随机短码生成.
- `internal/store/`: PostgreSQL 数据访问.
- `internal/warm/`: 启动后异步预热 Redis.
- `web/`: React 前端源码.
- `web/dist/`: 前端构建产物, 编译时嵌入二进制.

## 常用命令

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web dev
pnpm --dir web build
go test ./...
go vet ./...
go build ./...
make build
docker compose up -d --build
```

构建二进制前必须先构建前端, 或直接使用 `make build`. Docker 构建会自动先构建前端.

Docker Compose 使用 `./data/postgres`, `./data/redis` 和 `./data/geoip` 三个数据目录作为绑定挂载. `data/*` 已加入 `.gitignore` 和 `.dockerignore`; `data/go.mod` 是嵌套模块边界, 防止 Go 工具链扫描运行时数据目录. 不要在 `data` 下放置 Go 源文件.

## 启动配置

只有以下启动参数允许来自环境变量或命令行参数:

- `DATABASE_URL` / `--database-url`.
- `LISTEN_HOST` / `--host`, 默认 `127.0.0.1`.
- `PORT` / `--port`, 默认 `8080`.
- `TIMEZONE` / `--timezone`, 默认 `Asia/Singapore`.
- `REDIS_ENABLED` / `--redis-enabled`, 默认 `false`.
- `REDIS_ADDR` / `--redis-addr`.
- `REDIS_PASSWORD` / `--redis-secret`.
- `REDIS_DB` / `--redis-db`.
- `GEOIP_DIR` / `--geoip-dir`, 默认 `./data/geoip`; Docker 运行时阶段通过 `ENV GEOIP_DIR=/data/geoip` 使用可写目录.

其他设置必须通过 Web 后台编辑并存储在 PostgreSQL, 不允许重新引入管理员账号, 会话密钥, 默认域名或随机路径规则的环境变量.

## 数据与缓存

- PostgreSQL 是业务数据的唯一数据源, 存储管理员, 域名, 短链, 设置, ref 日志和 ref 国家信息.
- GeoIP mmdb 是外部只读数据, 存储在 `GEOIP_DIR` 挂载目录, 不写入 PostgreSQL 或 Redis.
- Redis 只允许缓存重定向规则:
  - 短链规则: 域名, 路径, 目标 URL, 过期时间, 重定向状态, 查询参数转发和收录标记.
  - 域名规则: 基础重定向, 404 重定向, 无效短链重定向.
- Redis 不存储管理数据或设置.
- Redis 连接超时 100ms, 读写超时均为 50ms, 单条命令总超时 100ms; 禁止客户端自动重试, 连接和命令各只尝试一次.
- 重定向缓存读取连续失败 3 次后熔断 1 分钟, 期间直接查询 PostgreSQL; 冷却结束后只放行一次探测读取.
- HTTP 服务开始监听后, 通过后台协程检查 Redis 并异步预热规则. 预热前必须清理 `golinks:*` 旧键, 防止早期无 TTL 的短链键长期保留.
- Redis 读取失败时回退 PostgreSQL, 不得导致 HTTP 服务不可用.
- 新增, 修改, 删除短链或域名后必须同步更新或清理对应缓存. 短链写入新值前必须先删除旧键, 写入失败时再次删除. 修改短码和删除短链时必须在数据库变更前后各清理一次旧缓存键, 防止并发请求重新回填旧值. 域名主机名变更时删除旧域名键并清理全部短链缓存; 只修改域名重定向规则时更新域名键.
- 短链缓存 TTL 最长 5 分钟, 无过期时间的短链也使用该上限. 有到期时间的短链按剩余时间设置 TTL, 缓存命中时还会校验快照过期时间, 过期后立即删除并回源 PostgreSQL. 域名缓存键固定 5 分钟 TTL, 到期后回源 PostgreSQL. 缓存更新或删除失败时, 旧跳转最多保留 5 分钟.
- Redis 内存上限和 `allkeys-lfu` 淘汰策略由后台设置应用, 默认内存上限为 200 MB.

## 重定向规则

- 通过 `Host` 请求头归一化后匹配域名, 不使用外部配置决定当前域名.
- `/admin` 在所有主机提供管理界面, 不参与短链解析.
- 未加入系统的主机:
  - 根路径临时重定向到 `/admin`.
  - 其他未知路径返回 404.
- 已加入系统的域名:
  - 根路径使用基础重定向.
  - 单段且不含 `.` 的路径按短链解析.
  - 不存在的短链使用无效短链重定向.
  - 其他不存在的路由使用 404 重定向.
- 所有 `/api` 路径始终返回 JSON, 未知 API 路径直接返回 JSON `404`, 不参与域名 404 重定向.
- 短码全局唯一, 跨域名冲突时返回 `403`. 编辑短链时可修改所属域名和短码; 修改短码时必须删除旧短码的 Redis 键, 再清理并写入新短码的键.
- 所有重定向响应必须设置 `Cache-Control: no-store`.
- 支持 `301`, `302`, `307`, `308`. 默认 `302`, 单链接可覆盖全局默认.
- 标题必填, 标签可选.
- 查询参数转发和搜索引擎收录均按单链接配置, 默认关闭.

## 认证与限速

- `POST /api/setup` 和 `POST /api/auth/login` 必须按配置的访客 IP 来源执行令牌桶限速.
- `POST /api/auth/logout` 必须要求已登录, 在服务端轮换管理员会话密钥后再清除会话 Cookie; 不得只清除 Cookie.
- 退出登录后所有已签发会话立即失效.
- 单 IP 突发 5 次, 平均每分钟 5 次; 超限必须返回 HTTP `429`, JSON 错误和 `Retry-After`.
- 不得移除限速中间件; 首次初始化前应在部署层限制管理界面访问来源.

## 请求来源与地区

- 侧边栏在域名管理下方提供请求来源页面. 请求来源页只展示 ref 日志, 不展示短链数量, 点击总数, 短链排行或地区排行.
- ref 日志只记录带有 `Referer` 请求头的有效短链跳转. 直接访问不写入 ref 日志, 但仍更新短链访问计数并参与访问次数上限校验.
- 每条 ref 日志包含记录时间, 访客 IP, Referer, User-Agent, 国家代码和国家名称. 短链路径和域名通过关联查询返回.
- 请求来源页不提供时间范围筛选, 展示全部 ref 日志, 列表按时间倒序. 页面提供域名筛选和搜索, 搜索匹配 Referer, IP, 国家代码, 国家名称, 短链路径, 短链标题和域名.
- ref 日志数据来自 PostgreSQL, 不写入 Redis.
- API 返回国家信息时由后端统一处理展示字段. 台湾显示为 `中国台湾`, 香港显示为 `中国香港`, 澳门显示为 `中国澳门`, 三者返回的 `flag_code` 均为 `CN`; 前端只按 `flag_code` 加载 SVG 国旗, 不再自行做国家映射.
- GeoIP 数据库使用 IPinfo mmdb 格式, 目标文件为 `GEOIP_DIR/ipinfo_lite.mmdb`, 国家信息使用顶层 `country_code` 和 `country` 字段, 不得写入 PostgreSQL 或 Redis.
- 服务启动后在后台异步从 `Yeqingky/IPinfo_mmdb` 的最新 GitHub Release 下载 `ipinfo_lite.mmdb`.
- 远端 SHA-256 来自 GitHub Release asset 的 `digest` 字段. 本地文件已存在时必须计算 SHA-256 并比较, 相同则不下载.
- 启动后立即检查一次; 首次检查失败时按 1 分钟, 5 分钟, 15 分钟, 1 小时退避重试, 直到首次成功, 之后每 12 小时检查一次.
- 下载必须先写入同目录临时文件, 校验 SHA-256 后先用临时文件打开并校验 mmdb, 再原子替换目标文件. 失败时保留现有文件和已加载的数据库.
- 启动时清理同目录遗留的 `.ipinfo_lite.mmdb-*.tmp` 临时文件; 退出时等待 updater 协程结束, 确保临时文件和下载请求被清理.
- 加载新数据库后不得清空或覆盖已有国家字段; 只回填 `country_code` 为空的 ref 日志, 新日志使用新数据库. 已有记录继续保留旧数据库结果.
- 回填失败时必须按 1 分钟, 5 分钟, 15 分钟, 1 小时退避重试, 最多 4 次; 批次查询失败和单行更新失败都必须触发重试, 不得因一次 PostgreSQL 错误停止到进程重启或下一次数据库更新.
- 只有带 `Referer` 的有效短链跳转可以写入 ref 日志及 `country_code` 和 `country_name`. 直接访问, 域名首页, 静态资源等其他请求不得查询 mmdb 或写入国家字段.
- 新 ref 日志的国家解析在批量落库前于 Go 进程内完成; 配置了访问次数上限的短链在重定向时同步预留计数, 但 ref 日志仍随 20 秒批次落库.
- 未加载 GeoIP 数据库时, 新 ref 日志的国家字段保持为空, 请求来源页显示未知地区; 不提供 mmdb 上传入口.
- 其它国家使用对应 SVG 国旗, 国旗资源来自 `country-flag-icons`.
- 国旗资源查询集中在 `web/src/lib/country.ts`, 页面只传入后端返回的 `flag_code`; 国家名称直接使用后端返回的 `country_name`.

## 日志

- ref 日志和访问计数先缓存在 Go 进程内存, 每 20 秒在一个事务中批量写入 PostgreSQL, 不经过 Redis, 不得阻塞重定向响应.
- 每次记录使用请求发生时间, 不使用落库时间; ref 日志记录时间, IP, Referer, User-Agent 和国家字段.
- 直接访问不写入 ref 日志, 仅缓存访问计数.
- 配置访问次数上限的短链在重定向时同步预留计数, 其余访问计数和 ref 日志在后台批量落库.
- 内存中的 ref 缓冲最多 8192 条, 超出时丢弃新 ref 记录并按 30 秒间隔记录警告; 访问计数继续累计.
- 落库失败时保留缓冲数据并在下一周期重试; 关闭服务时先执行一次最终落库再退出.

## 前端

- 前端必须保持纯 CSR, 不得引入 SSR 或服务端渲染框架.
- 复用一个集中的共享组件目录 `web/src/components/ui.tsx` 和图标目录 `web/src/components/icons.tsx`.
- 所有操作结果和校验错误使用顶部居中的 Toast 通知, 不使用内联成功提示或表单内错误条. Toast 由 `web/src/components/toast.tsx` 统一提供.
- 前端 API 请求和响应体读取共用 10 秒超时, 网络失败, 超时和无效 JSON 响应必须进入错误处理; 设置页加载失败时停止加载动画, 通过 Toast 提示并允许重试.
- 全局滚动条使用 6px 简约样式, 透明轨道, 圆角滑块, 不显示箭头按钮.
- 管理界面默认进入域名管理页.
- 请求来源页展示全部 ref 日志, 支持域名筛选, 搜索和分页, 列表按时间倒序. 国旗使用 SVG 资源, 不使用可能无法显示的国家旗帜 emoji.
- 标签下方显示查询参数转发和允许搜索引擎收录选项; 横线下方显示起始时间, 过期时间, 访问次数上限和重定向状态.
- 复用现有页面模式和视觉规范, 不新增需求之外的 UI 元素或说明文字.
- 管理页面固定使用 `/admin` 路径, 不依赖 Host; 根路径和短链路径仍按域名规则处理.
- 不要提交 `web/node_modules` 或构建资源; `web/dist/index.html` 作为未构建占位文件保留.

## 数据库迁移

- 迁移文件位于 `internal/database/migrations`, 按文件名顺序自动执行.
- 新增表或字段必须添加新迁移文件, 不得修改已在已发布版本中使用过的迁移.
- 迁移记录表为 `schema_migrations`.

## 提交规范

- 每次代码或行为变更必须同步更新 `AGENTS.md`, `README.md` 和 `CHANGELOG.md` 中受影响的内容.
- 变更日志写入 `CHANGELOG.md` 顶部最新的 `-rc` 版本段落.
- 不把 README 用作变更日志.
- Git 提交身份使用全局配置.

## 发布

- 只有版本 tag (`vX.Y.Z`) 才会触发 Release 工作流, 不得在普通分支推送时发布镜像或版本.
- Release 工作流使用 GitHub 内置 `GITHUB_TOKEN`, 不需要额外的包发布 PAT.
- 镜像地址固定为 `ghcr.io/yeqingky/golinks`, 版本 tag 使用同名镜像标签, 同时支持 `linux/amd64` 和 `linux/arm64`.
- Release 必须同时发布 `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64` 二进制和 `SHA256SUMS`.
- 只有当前最高的稳定版本 tag 更新 `latest`; 预发布 tag 只发布版本镜像.
- 禁止手动创建 GitHub Release. Release 工作流会创建或更新 Release, 正文从 `CHANGELOG.md` 对应版本段落提取.
- Release 正文必须保留 `Full Changelog` 比较链接.
- 打 tag 前确保 `CHANGELOG.md` 中已有对应版本段落.
