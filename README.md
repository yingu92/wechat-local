# wechat-local

基于 r266-tech/wx-cli 的个人维护分支，面向 macOS Apple Silicon 的本地只读查询。
保留上游 MIT 许可；配套 wxkey 源码及许可包含在 `local/wxkey`。
这是第三方工具，与腾讯、微信没有官方关联。

## 本分支行为

- 默认强制只读；环境变量不能关闭已构建 CLI 的本地安全策略。
- 禁止自动取数据库密钥、自动提权、管理员密码保存、远端脚本更新。
- 禁止表情包联网下载；严格只读也阻止语音依赖安装、缓存刷新和文件导出。
- 本地图片解码有单独的写入例外：只写入 `~/.wechat-local/media-cache`，不接受状态目录覆盖，不写回微信目录。目录为 0700、图片为 0600；符号链接目录会被拒绝。此例外不开放其他缓存、取密钥或联网权限。
- WXGF 原图需要本机 FFmpeg（可通过 `brew install ffmpeg` 安装）；缺少转换组件时可能只能返回缩略图。
- keychain handoff 被禁用；更换二进制后需显式进行钥匙串授权。
- 配置使用 `~/.config/wechat-local/config.json`；状态使用 `~/.wechat-local`。
- 数据库密钥使用独立钥匙串服务 `com.yingu.wechat-local.runtime-keys.v1`。
- 辅助工具公开输出脱敏；私有子进程管道仅在手动 bootstrap 内传递密钥。

## 构建和安装

需要 Go >= 1.26.5、CMake、Python 3、Xcode Command Line Tools。

```sh
python3 scripts/prepare-release-inputs.py
python3 scripts/build-local.py --install
```

第一条从上游固定版本源码构建 WCDB，按锁文件验证下载内容；不会取本机微信密钥。
第二条从本仓库及 vendored helper 源码构建，进行 ad-hoc 签名，然后安装到
`~/.local/share/wechat-local`，创建 `~/.local/bin/wechat-local` 和 `wxkey-local`。
没有后台监听器或自动开发任务会被安装。

## 首次初始化（本机人工操作）

微信需已登录。bootstrap 会暂时退出微信，在数据副本上启动影子微信并通过
调试器取得数据库密钥，结束后尝试清理副本并重新打开原微信。
副本及密钥涉及整个账号，并不只包含某一个联系人。

```sh
sudo ~/.local/share/wechat-local/wxkey-local bootstrap
~/.local/bin/wechat-local keychain migrate
~/.local/bin/wechat-local keychain status
~/.local/bin/wechat-local resolve-chat "$CHAT"
~/.local/bin/wechat-local timeline "$CHAT" --limit 5
```

sudo 由本机终端处理授权；本工具不收集、保存管理员密码。bootstrap 尚未在此
分支完成真实账号验证，遇到错误时停止，不要关闭 SIP 或修改系统微信签名。
取出的数据库密钥先以 0600 文件保存，必须完成第二步迁移后再投入使用。
CLI 正常运行时不需要 root。密钥缺失时会报错，需再次人工初始化。
更换 CLI 二进制后，若钥匙串拒绝读取，执行 `wechat-local keychain authorize --interactive`。
授权失败时不应反复运行 bootstrap 或把密码、配置、密钥发送给 Agent。

锁屏持续读取还取决于系统未睡眠、微信持续落盘及钥匙串可访问性，必须实测。
联系人参数只是查询过滤，不是系统级访问隔离。

## 验证

```sh
go test ./...
go vet ./...
(cd local/wxkey && go test ./... && go vet ./...)
```

上游回归测试使用合成数据；新增 TestLocal* 测试验证不可关闭的只读策略、
更新禁用、自动提权禁用、凭据存储禁用及密钥输出脱敏。
实际设备测试与自动化测试结果需分别报告。

原始说明见 docs/UPSTREAM_README.md。上游发布脚本保留作参考，不用于本分支安装。
