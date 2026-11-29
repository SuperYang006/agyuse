# 开发指南

[English](CONTRIBUTING.en.md)

代码结构、必须保持的行为和测试原则见 [AGENTS.md](AGENTS.md)。本文记录开发中用到的命令。

## 环境要求

- Go 1.22 或更高版本
- Node.js 16 或更高版本（仅在演练 npm 打包时需要）
- 已安装并登录过的 Antigravity CLI（`agy`），用于手动测试

## 编译和运行

```sh
go run . -h                            # 不安装，直接运行
go build -o ~/.local/bin/agyuse .      # 编译到 PATH 中的目录，替换成你自己的目录
```

改代码后重新执行编译命令即可覆盖旧版本。

## 自动检查

提交前运行：

```sh
gofmt -l .                # 没有输出表示格式正确
go vet ./...
GOOS=linux go vet ./...
GOOS=windows go vet ./...
go test ./...
```

测试使用内存中的模拟钥匙串和临时目录，不会改动你的 agy 登录和 `~/.agyuse`。推送后 GitHub Actions 会在 Linux、macOS、Windows 上运行同样的检查。

## 手动测试

手动测试使用你真实的账号。开始前运行 `agyuse` 记下当前账号（`*` 所在行），测完切回该账号。

```sh
agyuse                # 列出账号：当前账号实时查询，其他账号显示缓存
agyuse ls             # 快速列出账号及当前账号（*），不查询额度
agyuse -r             # 逐个重新查询所有账号，“查询中...”会逐行替换成结果
agyuse 2              # 切换到第 2 个账号
agyuse 2              # 再次切换，应提示无需切换
agyuse next           # 切换到下一个账号
agyuse save           # 保存 agy 当前登录的账号
agyuse lang en        # 改为英文输出，再运行 agyuse 查看效果
agyuse lang auto      # 恢复跟随系统语言
agyuse -h             # 帮助
```

注意：

- `agyuse -r` 查询期间会临时切换登录，期间不要启动 `agy` 或桌面端。查询中按 Ctrl-C，再运行 `agyuse`，`*` 应仍在原账号上。
- 切换后，正在运行的 `agy` 会话和桌面端需要重启才会使用新账号。
- 不要在日志、截图或 issue 中贴出完整邮箱和 `~/.agyuse/accounts.json` 的内容。

## 发布

在干净的提交上构建（有未提交的改动时脚本会拒绝执行；`-allow-dirty` 仅用于演练）：

```sh
go run ./scripts/release -version 0.1.0
```

产物在 `dist/`：

- `dist/release/`：各平台压缩包和 `checksums.txt`，上传到 GitHub Release `v0.1.0`。
- `dist/npm/`：平台包和 `agyuse` 主包，脚本最后会打印发布命令。先发布平台包，再发布主包。Windows arm64 的包名 `agyuse-win32-arm64` 被 npm 的反垃圾检测拦截，已申诉；放行前这个平台只发布压缩包，见 `scripts/release/main.go` 中的 `targets`。

发布前可以在临时目录演练 npm 安装（以 macOS arm64 为例）：

```sh
T=$(mktemp -d)
(cd dist/npm/agyuse-darwin-arm64 && npm pack --pack-destination "$T")
(cd dist/npm/agyuse && npm pack --pack-destination "$T")
npm install -g --prefix "$T/prefix" "$T"/agyuse-darwin-arm64-0.1.0.tgz "$T"/agyuse-0.1.0.tgz
"$T/prefix/bin/agyuse" -v
rm -rf "$T"
```

发布成功后，在构建所用的提交上创建标签 `v0.1.0`。已发布的版本号和标签不能复用或移动。

## 文档

`README.md`（中文）和 `README.en.md`、`CONTRIBUTING.md` 和 `CONTRIBUTING.en.md` 内容保持一致。命令或行为变化时，同时更新两种语言的文档和 `internal/cli/app.go` 中的中英文帮助文本。
