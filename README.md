# Golinks

自托管 URL 短链系统. 单用户模式, 所有管理操作必须登录后使用. 后端使用 Go 和 Gin, 数据存储使用 PostgreSQL, Redis 是可选的重定向缓存, 前端使用 React 并以纯 CSR 方式构建后嵌入 Go 二进制.

## 特性

- 多域名短链, 根据请求的 `Host` 头选择域名规则.
- 域名级三类重定向:
  - 基础重定向: 访问域名根路径时跳转.
  - 404 重定向: 访问不存在的程序路由时跳转.
  - 无效短链重定向: 访问不存在或不可用的单段短链路径时跳转.
- 短链支持自定义路径, 也可按后台配置的规则随机生成路径.
- 短链管理列表在短链列前单独显示标题列; 短链列按 `域名/短码` 显示, 点击复制完整短链.
- 全局滚动条使用 6px 简约样式, 透明轨道, 圆角滑块, 不显示箭头按钮.
- 短链编辑支持修改所属域名和短码; 修改短码会清理旧 Redis 键并写入新键.
- 随机路径规则可配置长度范围, 字符类型和过滤字符.
- 标题必填, 支持标签分类.
- 搜索同时匹配目标 URL, 短链路径和标题, 并支持按域名筛选.
- 请求来源页位于域名管理下方, 只展示 ref 日志, 提供域名筛选, 搜索和分页, 按时间倒序展示.
- ref 日志只记录带 `Referer` 请求头的有效短链跳转, 包含记录时间, 访客 IP, Referer, User-Agent 和国家信息. 直接访问不写入 ref 日志.
- GeoIP 数据使用挂载目录中的 `ipinfo_lite.mmdb`. 启动后异步从 `Yeqingky/IPinfo_mmdb` 的最新 GitHub Release 下载, 本地文件存在时用 SHA-256 校验, 每 12 小时检查一次更新. 只有带 `Referer` 的有效短链跳转写入国家信息, 历史 ref 日志只回填缺失国家字段.
- 后端 API 返回国家展示字段: 台湾显示为 `中国台湾`, 香港显示为 `中国香港`, 澳门显示为 `中国澳门`, 三者 `flag_code` 均为 `CN`. 前端按 `flag_code` 加载 SVG 国旗.
- 单链接重定向状态支持 `301`, `302`, `307`, `308`, 默认使用全局配置的 `302`.
- 单链接可启用查询参数转发, 默认关闭.
- 单链接可允许搜索引擎收录, 默认关闭. 启用后动态生成 `robots.txt` 的 `Allow` 规则, 并在重定向响应中移除 `X-Robots-Tag: noindex`.
- 支持起始时间和过期时间, 精确到秒.
- 支持访问次数上限.
- 所有重定向响应设置 `Cache-Control: no-store`, 避免代理缓存影响来源和日志.
- ref 日志和访问计数先缓存在 Go 进程内存, 每 20 秒批量写入 PostgreSQL, 不经过 Redis, 不阻塞重定向响应.
- 所有操作结果和校验错误使用顶部居中的 Toast 通知.
- 前端 API 请求包含响应体读取在内最多等待 10 秒; 网络失败, 超时或无效 JSON 响应会显示错误, 设置页加载失败后可重试.
- 访客 IP 来源可在后台选择, 未配置时使用 `HTTP_X_FORWARDED_FOR`.
- 提供接口列出当前请求中包含 IP 的请求头, 供后台选择 IP 来源.
- 管理账号首次访问时在 Web 界面创建, 凭据存储在 PostgreSQL.
- Redis 只缓存重定向规则, 不存储管理数据. Redis 不可用时自动回退到 PostgreSQL.
- 启动后异步检查 Redis 状态并把 PostgreSQL 中的域名规则与短链规则预热到 Redis.
- Redis 可使用 `allkeys-lfu` 淘汰策略, 内存上限在后台配置, 默认 200 MB.

## 架构

```mermaid
flowchart LR
    U[用户请求 /code] --> S[Golinks HTTP 服务]
    S --> R[(Redis 重定向缓存)]
    R -- 命中 --> D[返回重定向]
    R -- 未命中 --> P[(PostgreSQL)]
    P -- 查询规则 --> S
    S -- 回填缓存 --> R
    S --> D
    S -. 进程内缓存, 每 20 秒批量写入 ref 日志 .-> P
    A[管理后台] --> S
    S -- 增删改查与设置 --> P
    W[启动后异步预热] -- 读取规则 --> P
    W -- 写入规则 --> R
```

- 所有管理数据, 设置, 账号, 域名, 短链和 ref 日志都存储在 PostgreSQL.
- GeoIP mmdb 文件保存在 `GEOIP_DIR` 挂载目录, ref 日志的国家代码和国家名称存储在 PostgreSQL.
- Redis 中的键仅为重定向缓存:
  - `golinks:link:<code>`: 域名, 目标 URL, 过期时间, 重定向状态, 查询参数转发与收录标记.
  - `golinks:domain:<host>`: 域名的三类重定向目标.
- 前端为 Vite + React 单页应用, 构建产物通过 `//go:embed` 编译进 Go 二进制. 服务端不执行 SSR.

## 快速开始

### Docker Compose

要求已安装 Docker 和 Docker Compose.

```sh
mkdir -p data/postgres data/redis data/geoip
sudo chown 70:70 data/postgres && sudo chmod 750 data/postgres
sudo chown 999:1000 data/redis && sudo chmod 750 data/redis
sudo chown 10001:10001 data/geoip && sudo chmod 750 data/geoip
docker pull ghcr.io/yeqingky/golinks:latest
docker compose up -d
```

默认从 `ghcr.io/yeqingky/golinks:latest` 拉取镜像. 需要本地构建时使用 `docker compose build`, 然后执行 `docker compose up -d --no-build`.

PostgreSQL, Redis 和 GeoIP 的数据目录分别挂载到 `./data/postgres`, `./data/redis` 和 `./data/geoip`, 不使用 Docker 命名卷. `data/*` 已加入 `.gitignore` 和 `.dockerignore`, 不会进入版本库或镜像构建上下文. `data/go.mod` 作为嵌套模块边界, 防止 Go 工具链扫描运行时数据目录.

默认容器:

- `golinks`: 应用, 唯一暴露端口的容器, 映射 `127.0.0.1:8080:8080`.
- `golinks_db`: PostgreSQL.
- `golinks_redis`: Redis.

启动后访问 <http://127.0.0.1:8080/admin>, 首次打开会要求创建管理员账号.

管理界面固定在 `/admin`, 不依赖 Host. 根路径和短链路径仍按域名规则处理; 即使当前主机已加入域名列表并配置了基础重定向, 也可以通过 `/admin` 访问管理界面.

### 本地开发

要求:

- Go 1.26 或更高版本.
- Node.js 24 或更高版本.
- pnpm.
- 可用的 PostgreSQL.

初始化数据库, 默认数据库名, 用户名和密码都是 `golink`:

```sql
CREATE DATABASE golink;
CREATE USER golink WITH PASSWORD 'golink';
GRANT ALL PRIVILEGES ON DATABASE golink TO golink;
```

安装依赖并启动前端开发服务器:

```sh
pnpm --dir web install
pnpm --dir web dev
```

前端开发服务器默认监听 `5173` 端口, 并把 `/api` 代理到 `http://127.0.0.1:8080`.

另开终端启动后端:

```sh
go run ./cmd/golinks
```

访问 <http://127.0.0.1:5173/admin>. 后端启动时自动执行数据库迁移.

### 构建单二进制

```sh
make build
```

输出为 `bin/golinks`, 已内嵌前端构建产物. 直接构建前必须先构建前端:

```sh
pnpm --dir web build
go build -o bin/golinks ./cmd/golinks
```

## 发布

只有推送版本 tag (`vX.Y.Z`) 才会触发 Release 工作流. 普通分支推送不会创建版本或镜像.

- 镜像地址: `ghcr.io/yeqingky/golinks`.
- 镜像支持 `linux/amd64` 和 `linux/arm64`.
- 工作流使用仓库内置 `GITHUB_TOKEN`, 不需要额外 PAT.
- 每个版本 tag 会生成同名镜像标签, 例如 `v1.2.3`.
- 当该 tag 是当前最高的稳定版本时, 额外更新 `latest`.
- 预发布 tag 会生成对应版本镜像, 但不会覆盖 `latest`.
- Release 同时发布 `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64` 二进制和 `SHA256SUMS`.
- 工作流会创建或更新 GitHub Release, 说明正文读取 `CHANGELOG.md` 中对应版本段落, 并保留 `Full Changelog` 链接.

拉取已发布镜像:

```sh
docker pull ghcr.io/yeqingky/golinks:latest
```

## 配置

只有数据库连接, 监听参数, 时区, Redis 和 GeoIP 目录通过环境变量或命令行参数传入. 其他配置均在 Web 后台编辑并存储在 PostgreSQL.

命令行参数优先于环境变量.

| 环境变量 | 命令行参数 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `DATABASE_URL` | `--database-url` | `postgresql://golink:golink@127.0.0.1:5432/golink` | PostgreSQL 连接串 |
| `LISTEN_HOST` | `--host` | `127.0.0.1` | HTTP 监听地址 |
| `PORT` | `--port` | `8080` | HTTP 监听端口 |
| `TIMEZONE` | `--timezone` | `Asia/Singapore` | 进程使用的 IANA 时区 |
| `REDIS_ENABLED` | `--redis-enabled` | `false` | 是否启用 Redis 重定向缓存 |
| `REDIS_ADDR` | `--redis-addr` | `127.0.0.1:6379` | Redis 地址 |
| `REDIS_PASSWORD` | `--redis-secret` | 空 | Redis 密码, 无密码时留空 |
| `REDIS_DB` | `--redis-db` | `0` | Redis 数据库编号 |
| `GEOIP_DIR` | `--geoip-dir` | `./data/geoip` | GeoIP mmdb 文件目录 |

Docker 镜像在运行时通过 `ENV GEOIP_DIR=/data/geoip` 将默认目录设为可写的 `/data/geoip`. 直接运行容器时需挂载该目录, 并确保宿主机目录属于 UID `10001`. `docker-compose.yml` 已挂载 `./data/geoip`.

容器内只监听 HTTP. 默认监听 `127.0.0.1`; 容器中需要通过环境变量设置 `LISTEN_HOST=0.0.0.0` 才能从容器外访问. 本项目的 `docker-compose.yml` 已配置该值, 并仅映射应用容器端口.

### GeoIP 数据

服务启动后在后台检查 `Yeqingky/IPinfo_mmdb` 的最新 GitHub Release:

- 目标文件为 `GEOIP_DIR/ipinfo_lite.mmdb`.
- 远端 SHA-256 来自 GitHub Release asset 的 `digest` 字段.
- 本地文件存在时先计算 SHA-256, 与远端摘要相同时不下载, 否则下载到临时文件, 校验通过后原子替换.
- 替换前先用临时文件打开并校验新 mmdb; 打开失败时保留磁盘旧文件.
- 启动时清理遗留的临时文件, 服务退出时等待 updater 结束.
- 启动后立即检查一次; 首次检查失败时按 1 分钟, 5 分钟, 15 分钟, 1 小时退避重试, 直到首次成功, 之后每 12 小时检查一次.
- 加载新数据库后不得覆盖已有国家字段; 只回填 `country_code` 为空的 ref 日志, 新 ref 日志使用新数据库. 已有记录继续保留旧数据库结果.
- 回填失败时按 1 分钟, 5 分钟, 15 分钟, 1 小时退避重试, 直到成功或达到 4 次重试上限; 批次查询失败和单行更新失败都会触发该机制.
- 国家代码和国家名称只随带 `Referer` 的有效短链跳转写入 `clicks`, 直接访问和非短链请求不写入国家信息.

### Web 后台设置

- 域名管理: 添加域名, 配置基础重定向, 404 重定向和无效短链重定向.
- 短链管理: 新建, 编辑, 删除和搜索.
- 路径生成规则: 最短长度, 最长长度, 数字, 大写字母, 小写字母, 过滤字符.
  - 过滤字符使用英文逗号分隔, 例如 `i,l,L,I`.
  - 过滤优先级最高. 如果过滤后没有剩余字符, 设置无法保存.
- 访客 IP 来源: 从当前请求的 IP 来源候选列表中选择, 未设置时使用 `HTTP_X_FORWARDED_FOR`.
- 默认重定向状态: `301`, `302`, `307`, `308`, 默认 `302`.
- Redis 内存上限: 单位 MB, 默认 `200`, `0` 表示不限制. 保存后通过 `CONFIG SET maxmemory` 和 `CONFIG SET maxmemory-policy allkeys-lfu` 应用. Redis 未启用或不允许 `CONFIG` 时仅记录日志, 不影响设置保存.

管理员账号可在页面右上角的账号设置中修改. 修改账号或密码会轮换会话密钥, 其他已登录会话失效. 退出登录同样会轮换会话密钥并清除会话 Cookie, 已签发 token 立即失效.

## 短链与域名规则

短链路径是单段路径, 不包含 `/` 和 `.`. 短码全局唯一, 不区分域名. 在某个域名下创建 `abc` 后, 在其他域名创建 `abc` 会返回 `403`, 前端提示冲突.

请求处理顺序:

1. `/admin` 在所有主机提供管理界面.
2. 根据 `Host` 查找域名规则. 未加入域名列表的主机根路径临时重定向到 `/admin`, 其他未知路径返回 404.
3. 已加入域名列表的主机根路径使用基础重定向.
4. 已加入域名列表的主机中, 单段且不含 `.` 的路径按短链解析. 不存在, 不在当前域名, 已过期, 未到起始时间或达到访问上限时使用无效短链重定向.
5. 其他不存在的路由使用 404 重定向.
6. 所有 `/api` 路径始终返回 JSON, 不参与域名重定向.

重定向响应状态由全局默认值和单链接配置决定. 重定向响应不缓存.

## Redis 行为

- 默认关闭. 通过 `REDIS_ENABLED=true` 启用.
- 连接超时 100ms, 读写超时 50ms, 单条命令总超时 100ms; Redis 客户端不进行自动重试.
- 重定向缓存读取连续 3 次失败后熔断 1 分钟, 期间直接查询 PostgreSQL; 冷却结束后只放行一次探测读取.
- HTTP 服务开始监听后, 后台协程异步检查 Redis 状态.
- Redis 可用时预热域名规则和当前可重定向的短链规则. 预热前会清理 `golinks:*` 旧键.
- 请求先查 Redis, 命中后直接重定向并缓冲 ref 日志和访问计数; 未命中时查询 PostgreSQL, 回填 Redis 后响应.
- 新增, 修改, 删除短链或域名时同步更新或清理 Redis. 修改短链时先删除旧键再写入新值, 写入失败时再次删除.
- 修改短码和删除短链时在数据库变更前后各清理一次旧键, 避免并发请求重新回填旧值. 域名主机名变更时删除旧域名键并清理全部短链缓存; 只修改重定向规则时更新域名键.
- 有到期时间的短链按剩余时间设置 Redis TTL; 命中时再校验快照过期时间, 已过期立即删除并回源 PostgreSQL. 域名缓存键固定 5 分钟 TTL.
- 达到访问上限或时间窗口失效后, 拒绝的请求会清理对应缓存键.
- 缓存更新或删除失败时, 旧跳转最多保留 5 分钟.
- 配置了访问次数上限的短链不进入 Redis 缓存, 重定向时同步预留访问计数, ref 日志随后批量落库, 保证上限严格生效.
- Redis 不可用时所有读取自动回退 PostgreSQL, HTTP 服务不受影响.
- 缓存内存达到上限时由 Redis 按 LFU 淘汰请求频率较低的键.

## API

所有 `/api` 接口返回 JSON. 需要登录的接口使用 HttpOnly 会话 Cookie.

| 方法 | 路径 | 认证 | 说明 |
| --- | --- | --- | --- |
| `GET` | `/api/setup` | 否 | 是否仍需初始化管理员 |
| `POST` | `/api/setup` | 否 | 创建管理员并登录 |
| `POST` | `/api/auth/login` | 否 | 登录 |
| `POST` | `/api/auth/logout` | 是 | 退出登录并吊销已签发会话 |
| `GET` | `/api/auth/me` | 是 | 当前管理员 |
| `PUT` | `/api/account` | 是 | 修改管理员账号或密码 |
| `GET` | `/api/refs` | 是 | ref 日志, 支持 `q`, `domain_id`, `page`, `per_page` |
| `GET` | `/api/links` | 是 | 短链列表, 支持 `q`, `domain_id`, `page`, `per_page` |
| `POST` | `/api/links` | 是 | 创建短链 |
| `PATCH` | `/api/links/:id` | 是 | 修改短链 |
| `DELETE` | `/api/links/:id` | 是 | 删除短链 |
| `GET` | `/api/domains` | 是 | 域名列表 |
| `POST` | `/api/domains` | 是 | 添加域名 |
| `PATCH` | `/api/domains/:id` | 是 | 修改域名规则 |
| `DELETE` | `/api/domains/:id` | 是 | 删除域名 |
| `GET` | `/api/settings` | 是 | 读取后台设置 |
| `PUT` | `/api/settings` | 是 | 保存后台设置 |
| `GET` | `/api/settings/ip-sources` | 是 | 当前请求中包含 IP 的来源列表 |

`POST /api/setup` 和 `POST /api/auth/login` 按配置的访客 IP 来源做令牌桶限速: 单 IP 突发 5 次, 平均每分钟 5 次; 超限返回 `429` 和 `Retry-After`. 首次初始化前建议只在可信网络中暴露管理界面.

其他公开路径:

- `GET /healthz`: 健康检查 JSON.
- `GET /robots.txt`: 按域名和单链接收录设置动态生成.
- `GET /:code`: 短链重定向.

未知的 `/api` 路径返回 JSON `404`, 不会触发域名 404 重定向.

## 项目结构

```text
cmd/golinks/          应用入口
internal/auth/        管理员认证与会话
internal/cache/       Redis 重定向缓存
internal/clientip/    访客 IP 来源解析与候选发现
internal/clicklog/    进程内 ref 日志与访问计数缓存, 每 20 秒批量落库
internal/config/      启动配置
internal/database/    数据库连接与迁移
internal/geoip/       IPinfo mmdb 下载, 校验, 装载与缺失回填
internal/server/      HTTP 路由与处理器
internal/shortcode/   随机短码生成
internal/store/       PostgreSQL 数据访问
internal/warm/        Redis 异步预热
web/                  React 前端
web/dist/             前端构建产物, 编译时嵌入二进制
```

## 数据迁移

服务启动时自动执行 `internal/database/migrations` 中的 SQL 迁移, 迁移记录保存在 `schema_migrations`.

## 许可证

MIT
