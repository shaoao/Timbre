# Timbre

一个由我个人独立维护的第三方「小宇宙」桌面客户端。**纯 Go 原生应用**：没有 WebView、没有 HTML、没有 JavaScript，界面由 [MyGo](https://github.com/egoist/mygo) + [Lobe MyGo](https://github.com/lobehub/lobe-mygo) 直接绘制在 GPU 上，音频由 MyGo audio 原生播放。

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

- 登录：短信验证码 / 扫码登录，token 自动刷新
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

## 自动更新

应用会从本仓库的 [Releases](https://github.com/shaoao/Timbre/releases) 检查更新；发布新版本时请附带以下资产之一：

- `timbre-darwin.zip`（macOS）
- `timbre-windows.zip`（Windows）

更新内容从本仓库的 `CHANGELOG.md` 读取，也可以在应用内「设置 → 更新内容」查看。
