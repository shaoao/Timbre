# Timbre

一个由我个人独立维护的第三方「小宇宙」桌面客户端。**纯 Go 原生应用**：主界面没有 HTML、没有 JavaScript，界面由 [MyGo](https://github.com/egoist/mygo) + [Lobe MyGo](https://github.com/lobehub/lobe-mygo) 直接绘制在 GPU 上，音频由 MyGo audio 原生播放。仅在短信登录不可用时，才会用系统 WebView 内嵌官方网页版作为备用登录入口。

> Timbre 是一个独立版本：不使用原版的 Wails / React 前端，也不保留原版仓库的前端代码与素材。应用品牌、配置、日志、更新通道均以 Timbre 名义独立维护。

## 引用与致谢

Timbre 的实现参考并修改自以下开源项目，在此致谢：

| 项目 | 用途 |
| --- | --- |
| [ultrazg/horizon](https://github.com/ultrazg/horizon) | 原版桌面客户端，功能设计及部分后端代码参考来源（GNU GPL-3.0） |
| [ultrazg/xyz](https://github.com/ultrazg/xyz) | 内置业务 API 服务，提供小宇宙接口代理 |
| [egoist/mygo](https://github.com/egoist/mygo) | 原生 Go GUI 框架与音频播放能力 |
| [lobehub/lobe-mygo](https://github.com/lobehub/lobe-mygo) | Lobe 风格原生 UI 组件库与图标 |

由于部分后端代码源自 GPL-3.0 项目，Timbre 继续以 [GNU GPL-3.0](./LICENSE) 发布。数字内容版权归小宇宙所有，本项目仅供个人学习与研究使用。

## 功能

- 登录：扫码登录（推荐）/ 短信验证码（官方人机验证）/ 内置网页版登录（备用），token 自动刷新并持久化
- 内容：发现、搜索、订阅、收藏、节目详情、公告、荣誉、个人主页、里程、贴纸、关注与粉丝、黑名单
- 播放：流式音频、断点续播、±15 秒跳转、0.5x–3x 倍速（保持音调）、音量与静音、播放列表、自动下一集、精彩时刻、进度与里程上报
- 评论：发表、回复、点赞、收藏、语音评论播放、实时收听人数
- 系统：浅色 / 深色 / 跟随系统主题、HTTP 代理、日志、启动检查更新与站内更新内容

## 构建与运行

需要 Go 1.24+。纯 Go 构建，不需要 cgo：

```bash
git clone https://github.com/shaoao/Timbre.git
cd timbre
go build -o timbre .
./timbre
```

交叉编译示例：

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o timbre-windows.exe .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o timbre-darwin .
```

启动时会在 `127.0.0.1:23020` 拉起内置业务 API 服务。配置与日志目录位于系统的 `timbre` 应用数据目录。

## 登录与防风控

小宇宙对登录接口有风控策略。Timbre 不做任何绕过，只按官方客户端的方式完成登录：

### 扫码登录（推荐）

1. 登录页切到「扫码登录」，二维码直接由 `web-api.xiaoyuzhoufm.com` 生成；
2. 手机小宇宙 App 扫码并在手机上确认；
3. 客户端以约 1.1 秒的间隔轮询状态，确认后写入 token 并进入首页。

为降低触发风控的概率：

- 轮询间隔带随机抖动，网络异常时自动退避（最长 5 秒），连续失败 5 次即停止；
- 二维码失效（400/401）立即停止轮询，不会自动无限重开；
- 切回短信页或离开登录页会放弃当前二维码，不会在后台继续请求；
- 二维码有效期 2 分钟，过期后由用户手动「重新获取」，避免高频创建。

### 短信验证码

小宇宙已为短信接口加上阿里云人机验证，没有验证结果的请求会被直接拒绝。Timbre 的处理方式与官方网页版完全一致：

1. 点击「获取验证码」后，会在默认浏览器打开一个本地验证页（`127.0.0.1` 随机端口）；
2. 页面加载小宇宙生产环境使用的阿里云验证码组件（桌面 Web 场景 `80c00qbb`），完成滑块/点选验证；
3. 验证通过后，客户端以网页版相同的参数调用 `web-api.xiaoyuzhoufm.com/v1/auth/send-code`：
   `captcha: { scene: "web", verifyParam: <验证结果> }`，验证码发送到手机；
4. 回到 Timbre 输入验证码完成登录。

即：验证码只在真人验证通过后发送，与网页版行为一致，不伪造、不重放验证结果。

### 内置网页版登录（备用）

如果人机验证或短信通道临时不可用，可以在登录页点击「使用网页版登录」：

- 窗口内会打开官方账号页 `accounts.xiaoyuzhoufm.com`；
- 用户在小宇宙自己的页面里扫码或短信登录，Timbre 不接触密码；
- 登录成功后，客户端从该 WebView 会话的 Cookie 中读取 `x-jike-access-token` / `x-jike-refresh-token`，
  再通过官方接口拉取账号资料，得到与扫码登录完全相同的会话和数据。

WebView 使用独立、持久的会话，Cookie 不会与主界面混用；关闭窗口即停止轮询，不会在后台反复请求。

### 其他细节

- 所有请求使用固定的官方 UA 与客户端标识，复用长连接，不会每次请求新建连接；
- 仅在接口返回 401 时刷新一次 token，不做循环刷新；
- 登录态、用户资料会落盘缓存，网络波动不会把用户踢回登录页；
- 如果同一账号在多台设备/客户端频繁登录，仍可能触发平台风控，建议优先使用扫码登录，并保持网络出口稳定。

> 本项目为第三方客户端，登录行为遵循小宇宙官方接口与验证码机制；账号安全与平台规则请自行留意。

## 播放页与字幕

- 播放页与底部播放栏的强调色取自当前单集封面：客户端会异步采样封面中最有代表性的色相，并把它收进适合小宇宙的明度/饱和度区间；采样完成前先用节目主题色兜底。
- 右侧面板默认显示字幕，并随播放进度高亮当前句、平滑滚动到可视区域；点击任意一句可以跳转到对应时间。
- 字幕、评论、简介是封面下方的三个切换按钮，全部带渐显渐隐过渡。
- 关于字幕接口：小宇宙单集详情会返回 `isTranscriptEnabled`、`transcript.mediaId`，但截至当前，`api.xiaoyuzhoufm.com` 与 `web-api.xiaoyuzhoufm.com` 上未暴露可公开读取的逐句字幕路由（客户端已探测 `/v1/episode/transcript`、`/v1/transcript`、`/v1/media/transcript` 以及 CDN 的 `.srt/.vtt/.json` 变体，均返回 404）。因此 Timbre 会先尝试这些路由，若不可用则把单集 shownotes 中的时间点解析成「时间轴」并明确标注，保证播放页仍然有可跟随的内容。

## 自动更新

应用会从本仓库的 [Releases](https://github.com/shaoao/Timbre/releases) 检查更新；发布新版本时请附带以下资产之一：

- `timbre-darwin.zip`（macOS）
- `timbre-windows.zip`（Windows）

更新内容从本仓库的 `CHANGELOG.md` 读取，也可以在应用内「设置 → 更新内容」查看。
