# agyuse

[English](README.en.md) · [官网](https://superyang006.github.io/agyuse/)

在多个 Google 账号之间切换 Antigravity CLI（`agy`）和 Antigravity 桌面端的登录，并用一张表查看每个账号的剩余额度。

```
$ agyuse
   #  账号              Gemini 5h  Gemini 周  Claude/GPT 5h  Claude/GPT 周  更新
   1  per***@gmail.com  100%       100%       100%           100%           2 小时前
*  2  wor***@gmail.com  47% 3h47m  65% 6d13h  100%           100%           刚刚
百分比为剩余额度，后面是距离完全恢复的时间

$ agyuse 1
agy 已切换到 per***@gmail.com（正在运行的 agy 会话和 Antigravity 桌面端需要重启）
```

适合在你自己的多个 Google 账号（比如个人账号和工作账号）之间切换。agyuse 与 Google 没有任何关联，请遵守 Google Antigravity 的服务条款。agyuse 只在你执行命令时切换账号，不会自动轮换账号。

## 安装

**npm（推荐）**，需要 Node.js 16 或更高版本：

```sh
npm install -g agyuse
```

也可以不安装，直接运行 `npx agyuse`。npm 只会下载当前平台的可执行文件。Windows arm64 暂时还不能通过 npm 安装，请直接下载。

**直接下载**：从 [GitHub Releases](https://github.com/SuperYang006/agyuse/releases) 下载对应平台的压缩包，解压后把 `agyuse` 放到 `PATH` 中的目录。

**从源码安装**，需要 Go 1.22 或更高版本：

```sh
go install github.com/SuperYang006/agyuse@latest
```

### 升级

agyuse 不会自动更新，请用安装时的方式升级，`agyuse -v` 可以查看当前版本。已保存的账号在 `~/.agyuse` 中，升级不受影响。

| 安装方式 | 升级方法 |
|---|---|
| npm | `npm install -g agyuse@latest` |
| npx | 运行 `npx agyuse@latest`；只写 `npx agyuse` 可能继续使用缓存中的旧版本 |
| 直接下载 | 从 GitHub Releases 下载新版本，覆盖原来的 `agyuse` |
| 从源码安装 | 再次运行 `go install github.com/SuperYang006/agyuse@latest` |

## 使用

```
agyuse                    列出已保存的账号及额度：当前账号（标 *）实时查询，其他账号显示缓存
agyuse ls                 快速列出已保存的账号及当前账号（标 *），不查询额度
agyuse -r                 同时逐个重新查询其他账号，账号越多越慢
agyuse <n|text|next>      切换到第 n 个账号、邮箱包含 text 的账号，或下一个账号
agyuse save               保存 agy 当前登录的账号
agyuse rm <n|text>        删除一个已保存的账号
agyuse import ccswitch    导入 CC Switch 中保存的 Antigravity 账号
agyuse lang [en|zh|auto]  查看或设置输出语言
agyuse -v                 显示版本
```

添加账号：在 `agy` 里登录一个账号，运行 `agyuse save`；退出 `agy` 中的登录（`/logout`），用另一个账号登录，再运行 `agyuse save`。之后用 `agyuse <n>` 即可直接切换，无需重新登录。

输出语言默认跟随系统，运行 `agyuse lang zh` 或 `agyuse lang en` 固定语言，`agyuse lang auto` 恢复跟随系统。

CLI 和桌面端共用同一个登录，切换对两者同时生效。切换后，新启动的 `agy` 会话使用新账号；已经在运行的 `agy` 会话和桌面端需要重启。

## 额度如何查询

额度来自 `agy` 自带的 `/usage` 命令，查询本身不消耗额度。`agy` 只能查询当前登录账号的额度，因此：

- 当前账号每次都会实时查询，需要等待 `agy` 返回结果，耗时取决于网络。
- 其他账号使用上次查询的缓存。未使用的账号额度只会恢复、不会减少；已经过了重置时间的额度显示为 100%。“更新”列显示缓存的新旧程度。
- `agyuse -r` 会依次临时登录每个其他账号查询，完成后恢复原登录（按 Ctrl-C 中断时也会恢复）。查询期间新启动的 `agy` 会话或桌面端可能会登录到正在查询的账号上。
- `/usage` 的结果不包含账号信息，agyuse 只能在每次查询后检查登录是否还是这个账号。CC Switch 等会定时查询额度或切换 `agy` 登录的程序，可能在查询期间改动登录：能检测到的，该账号显示“登录被其他程序改动”，不记录额度；若对方在查询期间改动后又改回，则无法察觉，额度可能记到错误的账号上。运行 `agyuse -r` 前，请先暂停这类程序的自动查询。

## 工作原理与数据存储

`agy` 和桌面端将登录凭据保存在系统凭据存储中（macOS 钥匙串、Windows 凭据管理器、Linux Secret Service），条目为 service `gemini`、user `antigravity`。agyuse 切换账号时，用已保存账号的凭据替换这一条目。

agyuse 的数据保存在 `~/.agyuse/`：

| 文件 | 内容 |
|---|---|
| `accounts.json` | 各账号的邮箱和 `agy` 凭据（含刷新令牌），**明文**存储，仅当前用户可读（权限 0600） |
| `quota.json` | 额度缓存 |
| `config.json` | 设置，目前只有 `agyuse lang` 设置的语言 |

拿到 `accounts.json` 就等于可以使用这些账号，请不要把它同步到网盘、dotfiles 仓库或分享给他人。agyuse 自身不发起任何网络请求，只调用本机的 `agy`。

## 平台支持

| 平台 | 状态 |
|---|---|
| macOS | 已验证 |
| Windows | 已实现，尚未在真机验证，欢迎反馈 |
| Linux（桌面，有 GNOME Keyring 或 KWallet） | 已实现，尚未在真机验证，欢迎反馈 |
| Linux（无 D-Bus 的服务器或容器） | 不支持：此时 `agy` 把登录保存在格式未公开的加密文件中 |

## 参与开发

编译、测试和发布方法见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 许可证

[MIT](LICENSE)
