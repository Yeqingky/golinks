# Changelog

## v0.1.2-rc.1

- 管理界面路径改为 `/admin`; 未加入域名列表的主机根路径临时重定向到 `/admin`, 根路径和短链路径仍按域名规则处理.
- Docker 镜像增加 `linux/arm64`, Release 同时发布 `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64` 二进制和 `SHA256SUMS`.
- Docker Compose 默认拉取 `ghcr.io/yeqingky/golinks:latest` 并保留本地 build; 容器名改为 `golinks`, `golinks_db` 和 `golinks_redis`.

## v0.1.1

- Redis 内存上限默认值改为 200 MB, 已有未设置上限的部署同步更新; 后台仍可设置其他值或使用 0 表示不限制.
- 孤立请求改为有界异步队列写入, 队列满时丢弃新记录; 新增默认 14 天的保留期, 每小时清理, 保留天数可在后台设置.
- Redis 连接超时改为 100ms, 读写超时 50ms, 单条命令总超时 100ms 且禁止客户端重试; 重定向缓存读取连续 3 次失败后熔断 1 分钟.
- GeoIP 改为从 `Yeqingky/IPinfo_mmdb` 的最新 GitHub Release 异步下载 `ipinfo_lite.mmdb`, 启动后和每 12 小时使用 SHA-256 检查更新.
- 添加 `GEOIP_DIR` / `--geoip-dir` 配置和 Docker Compose 的 `./data/geoip` 目录挂载.
- 将容器数据目录从 `./.data` 改为 `./data`, 并使用 `data/go.mod` 作为 Go 工具链的嵌套模块边界.
- 移除 Web 后台的 mmdb 上传入口, GeoIP 文件改由挂载目录自动管理.
- 加载新 GeoIP 数据库后只回填 `country_code` 为空的点击, 已有国家字段保留旧数据库结果, 新点击使用新数据库.
- 修复 IPinfo mmdb 国家字段解码错误, 并在装载前使用固定测试 IP 校验数据库结构.
- 首次 GeoIP 检查失败时按 1 分钟, 5 分钟, 15 分钟, 1 小时退避重试, 直到成功后再进入 12 小时周期.
- Docker 运行时默认设置 `GEOIP_DIR=/data/geoip`, 避免直接运行镜像时无法写入默认目录.
- 删除废弃的 `geoip_database` 表, GeoIP mmdb 不再存储在 PostgreSQL.
- GeoIP 更新先打开并校验临时 mmdb, 再原子替换文件; 启动清理遗留临时文件, 退出时等待 updater 结束.
- 为首次初始化和登录接口增加按 IP 的令牌桶限速.
- GeoIP 回填失败后按 1 分钟, 5 分钟, 15 分钟, 1 小时退避重试, 不再等待进程重启或下一次数据库更新.
- GeoIP 单行国家更新失败也会触发回填重试, 最多重试 4 次, 避免永久失败行无限循环.
- 短链缓存增加最长 5 分钟 TTL, 修改或删除时先清理旧键; Redis 写入失败时旧跳转最多保留 5 分钟, 预热前清理无 TTL 旧键.
- 退出登录改为服务端轮换会话密钥并清除 Cookie, 已签发 token 立即失效.
- 短链列表的数量和分页行移到列表卡片外显示.
- 前端 API 请求及响应体读取使用共用的 10 秒超时, 并将无效 JSON 响应作为请求失败处理.
- 修复设置页 API 加载失败后永久显示加载动画的问题, 失败时通过 Toast 提示并提供重试.

## v0.1.0

- 初始化 Golinks 自托管短链系统.
- 添加 Go + Gin 后端, PostgreSQL 数据存储和自动数据库迁移.
- 添加单管理员首次初始化, 登录和账号修改.
- 添加多域名管理以及基础重定向, 常规 404 重定向和无效短链重定向.
- 添加短链的标题, 标签, 自定义路径, 随机路径, 起始时间, 过期时间和访问次数上限.
- 添加短链列表按域名筛选.
- 添加统计页面, 支持全部/最近30天/最近7天/最近24小时范围切换, 短链访问量排行和地区访问排行.
- 将短链总数, 累计点击和近七天点击移入统计页面.
- 添加 GeoIP mmdb 文件上传, 新点击异步地区解析和历史点击逐条异步回填.
- 添加 SVG 国旗地区排行, 台湾/香港/澳门显示为中国地区并使用中国国旗.
- 添加单链接重定向状态 301/302/307/308 与全局默认状态配置.
- 添加单链接查询参数转发和搜索引擎收录开关, 以及动态 robots.txt.
- 添加启动参数和环境变量配置, 其余设置通过 Web 后台存储在 PostgreSQL.
- 添加可选 Redis 重定向缓存, 启动后异步预热, LFU 淘汰和内存上限设置.
- 添加异步点击日志写入和可选的孤立请求记录.
- 添加顶部居中的 Toast 通知, 统一展示操作结果和校验错误.
- 添加访客 IP 来源配置与请求头 IP 来源发现接口.
- 添加 React CSR 前端并在构建时嵌入 Go 二进制.
- 添加 Dockerfile, Docker Compose 和带绑定挂载目录的数据持久化配置, 以及 GitHub Actions CI.
- 添加基于版本 tag 的 Release 工作流, 使用内置 GITHUB_TOKEN 发布 `ghcr.io/yeqingky/golinks` 镜像和 GitHub Release.
- 更新 `github.com/quic-go/quic-go` 到 `v0.59.1`, 修复 Dependabot 安全告警.
- 修复 `.gitignore` 误忽略 `cmd/golinks` 入口目录的问题.
