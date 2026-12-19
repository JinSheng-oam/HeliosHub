<div align="center">

<img src="./build/appicon.png" alt="HeliosHub Logo" width="112" height="112" />

# HeliosHub

**轻量、现代、开箱即用的 Windows HDR 与系统环境自动化游戏启动器**

*A lightweight open-source Windows game launcher that automatically toggles HDR, refresh rate, and power plan on game launch and restores them on exit.*

[![License: MIT](https://img.shields.io/badge/License-MIT-f59e0b.svg?style=flat-square)](./LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Windows%2010%20%7C%2011%20x64-0078D4?style=flat-square&logo=windows)](https://github.com/JinSheng-oam/HeliosHub)
[![Wails v3](https://img.shields.io/badge/Wails-v3.1.0-DF0000?style=flat-square)](https://wails.io)
[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![React](https://img.shields.io/badge/React-19%20%2B%20TS-61DAFB?style=flat-square&logo=react&logoColor=black)](https://react.dev)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind%20CSS-v4-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg?style=flat-square)](https://github.com/JinSheng-oam/HeliosHub/pulls)

[核心特性](#-核心特性) · [为什么选 HeliosHub](#-为什么选-helioshub) · [支持平台](#-支持的游戏平台与专项适配) · [界面预览](#-界面预览) · [快速开始](#-快速开始) · [常见问题](#-常见问题-faq) · [本地构建](#-本地开发与构建)

<br />

<img src="./assets/screenshots/library.png" alt="HeliosHub 主界面预览" width="920" />

</div>

---

## ✨ 核心特性

- **启动自动切换，退出无感恢复**
  点击启动游戏（或从第三方启动器直接启动）时，自动记录当前系统基线（HDR 状态、Windows Auto HDR、刷新率、电源计划），按单游戏或预设规则切换；游戏完全退出后自动回滚，支持异常退出恢复及托盘/底栏一键「恢复显示状态」。
- **单游戏 HDR 三态控制 & 真实联动 Windows 11 Auto HDR**
  每款游戏支持独立设置 **`跟随默认` / `启动时开启` / `启动时关闭`**（卡片左上角以 `强开 HDR` / `强关 HDR` 徽章直观区分），既可平时关 HDR 只为 3A 游戏开启，也可平时开 HDR 为特定 SDR 游戏自动关闭并在退出后恢复；选择 `Auto HDR` 模式时真实同步 Windows 11 全局与单应用 `AutoHDREnable` 注册表开关。
- **自动 UAC 提权与启动器兼容**
  对《鸣潮》等需要管理员权限的游戏自动调用 `ShellExecuteW("runas")` 提权启动，支持带空格/引号的启动参数及自定义监控进程名。
- **原生适配 Windows 11 24H2+ / 26H1 新版 HDR API**
  优先调用 `DISPLAYCONFIG_DEVICE_INFO_GET_ADVANCED_COLOR_INFO_2` 与 `DISPLAYCONFIG_DEVICE_INFO_SET_HDR_STATE`，**精准区分 ACM 广色域（WCG）与真实 HDR**；旧版 Windows 10/11 自动回退至传统 DisplayConfig 接口。
- **不覆盖你的 Windows HDR 校准文件**
  仅控制 HDR 总开关、刷新率与电源计划，**绝不修改或覆盖**系统「Windows HDR 校准」生成的 ICC 色彩配置文件。
- **预设跟随真实显示器参数**
  内置 4 套模板（`电影级 HDR` / `电竞高刷` / `夜间暖色 HDR` / `经典 SDR / 怀旧`），支持一键「**适配当前显示器**」读取原生分辨率与可用最高刷新率（如 `2560×1440 / 320Hz`），全部预设均可编辑与设为默认。
- **画质参数实时分屏对比预览**
  内置可拖动分割线的实时对比弹窗，通俗解释峰值亮度、饱和度、黑位抬升、色调曲线锐度与色调映射（`HGIG` / `DTM` / `标准`）对画面的影响原理。
- **多平台自动扫描与自动封面**
  全盘符动态枚举（`GetLogicalDrives`），免手动配路径；Steam 优先读取本地 `librarycache` 秒加载封面，米哈游系列自动拉取 HoYoPlay 官方最新高清背景图。
- **原生桌面效率细节**
  单文件便携运行（零 CGO）、单实例防多开互斥锁、系统托盘双击/单击唤醒、托盘菜单实时显示 HDR 开关状态、首次点击关闭询问（缩小到托盘 / 直接退出）、开机自启、全局 HDR 热键（含冲突提醒，默认 `Win + Alt + H`）、**JSON 配置一键导出/导入备份**、默认简体中文界面。
- **原生毛玻璃桌面穿透与实时主题**
  支持 Windows 11 原生 **亚克力（Acrylic）** / **云母（Mica）** 材质开关，实时透出底部桌面壁纸与窗口色彩，内置 4 套高光柔雾渐变主题。
- **应用内检查更新与自动更新**
  默认跟随 Windows 系统代理（支持直连与自定义代理），带实时进度条下载、文件头校验以及一键重启自动覆盖安装。

---

## 🤔 为什么选 HeliosHub？

| 痛点 / 对比维度 | 手动切 Windows 设置 | 命令行 / 托盘规则工具 | 大型启动器（如 Playnite） | **HeliosHub** |
| :--- | :---: | :---: | :---: | :---: |
| 进游戏自动开 HDR / 切刷新率 / 切电源 | ❌ 每次手动点 | ✅ 需配置脚本 | ⚠️ 需装插件/写脚本 | ✅ **开箱即用可视化开关** |
| 退出游戏自动恢复基线状态 | ❌ 容易忘记关 | ✅ 支持 | ⚠️ 依赖插件 | ✅ **原生基线快照与回滚** |
| Win11 24H2+/26H1 区分 WCG 与 HDR | — | ⚠️ 部分未适配 | ⚠️ 依赖插件 | ✅ **原生 CCD v2 接口** |
| 二次元游戏（鸣潮直启参数 / 米哈游） | ❌ 手动建快捷方式 | ❌ | ❌ | ✅ **自动识别与参数预填** |
| 界面审美与体积 | — | 仅命令行/简易菜单 | 功能庞大、启动偏重 | ✅ **浅色毛玻璃、单文件 25MB** |

---

## 🎮 支持的游戏平台与专项适配

| 平台 | 自动扫描来源 | 封面 / 大图来源 | 专项适配 |
| :--- | :--- | :--- | :--- |
| **Steam** | 注册表 + `libraryfolders.vdf` + `appmanifest_*.acf` | 优先本地 `appcache/librarycache`，缺失回退官方 CDN | 自动忽略 Steamworks 运行库 |
| **米哈游 (HoYoPlay)** | `HKCU\Software\miHoYo\HYP` + 卸载表 + 全盘常见目录 | HoYoPlay 官方公开接口实时拉取当前版本高清 WebP 大图 | 自动识别**原神 / 崩坏：星穹铁道 / 绝区零 / 崩坏3** |
| **库洛游戏 (鸣潮)** | 卸载表 + 全盘常见目录 | Steam 官方高清 `library_hero.jpg`（支持自定义选图） | **自动注入直启参数 `-krqlv=hd`**（可在编辑弹窗一键切换 `sd`/`hd`/`uhd`/`-SkipSplash`），监听真实进程 `Client-Win64-Shipping.exe` |
| **Epic Games Store** | `ProgramData\Epic\...\Manifests\*.item` | 游戏目录本地封面 / 自定义选图 | 兼容静默启动 URI |
| **Xbox / PC Game Pass** | 全盘符可读 `XboxGames` 目录 | 游戏目录本地封面 / 自定义选图 | 自动过滤 `GameSave` 等系统存档目录 |
| **GOG Galaxy** | 注册表本地安装项 | 游戏目录本地封面 / 自定义选图 | 免登录本地扫描 |
| **自定义 `.exe` / 目录** | 手动选择可执行文件或自定义目录 | 本地选图（`.jpg/.png/.webp`）或图片 URL | 手动选鸣潮/米哈游 `.exe` 自动补全中文名与参数 |

---

## 🖼 界面预览

> 以下为 HeliosHub 实机前端界面截图（使用示例数据渲染）。

| 预设规则与显示微调（Presets） | 设置 — 显示与 HDR | 设置 — 通用（磨砂玻璃与主题） |
| :---: | :---: | :---: |
| ![预设规则](./assets/screenshots/presets.png) | ![显示与 HDR](./assets/screenshots/settings-display.png) | ![通用设置](./assets/screenshots/settings-general.png) |

---

## 🚀 快速开始

### 环境要求
- **操作系统**：Windows 10 / Windows 11（64 位）
- **运行时**：Microsoft Edge WebView2 Runtime（Windows 11 默认已内置）

### 使用步骤
1. 前往 [Releases](https://github.com/JinSheng-oam/HeliosHub/releases) 下载 `HeliosHub.exe`（或按下方说明本地编译）。
2. 双击运行（单文件便携版，无需安装，配置自动保存在 `%APPDATA%\HeliosHub\helioshub.db`）。
3. 点击左下角 **「扫描游戏库」** 自动导入已安装游戏。
4. 进入 **「预设规则」** 点击 **「适配当前显示器」**，按你的显示器原生分辨率与最高刷新率对齐预设。
5. 将常玩游戏绑定预设，或点击游戏卡片的编辑按钮设置 **`启动时开启` / `启动时关闭`** HDR、监控进程名与启动参数。

---

## ❓ 常见问题 (FAQ)

<details>
<summary><b>1. HeliosHub 会覆盖我用「Windows HDR 校准」调好的 ICC 配置文件吗？</b></summary>

**不会。** HeliosHub 启动/退出游戏时仅调用 **HDR 总开关**、**刷新率切换** 与 **电源计划切换** 三个 Windows 公共接口，完全保留系统原有的 HDR 校准 ICC 配置。预设与「全局显示微调」中的峰值亮度、色调映射、饱和度、黑位等滑块仅作本地标注与对比预览参考。
</details>

<details>
<summary><b>2. 为什么《鸣潮》直接启动会提示「请从官方启动器启动」？</b></summary>

自《鸣潮》引入分级资源包后，直接启动 `Client-Win64-Shipping.exe` 必须附加画质参数 **`-krqlv=sd` / `-krqlv=hd` / `-krqlv=uhd`**。HeliosHub 在扫描或手动添加《鸣潮》时会自动填入 `-krqlv=hd`；如果你的画质包不是高清版，悬停游戏卡片点击 **编辑（铅笔图标）** 即可一键切换为流畅（`-krqlv=sd`）或极致（`-krqlv=uhd`），也可叠加 `-SkipSplash` 跳过片头。
</details>

<details>
<summary><b>3. 为什么 Windows 11 24H2+ 上很多工具的 HDR 开关不准？</b></summary>

在 Win11 24H2 / 26H1 中开启「自动色彩管理（ACM / WCG）」后，旧版 Win32 API `GET_ADVANCED_COLOR_INFO` 会把 WCG 误判为 HDR 已开启。HeliosHub 优先使用新版 `GET_ADVANCED_COLOR_INFO_2`（enum `15`）与 `SET_HDR_STATE`（enum `16`），精准区分 SDR / WCG / HDR。
</details>

<details>
<summary><b>4. 发给没有 HDR 显示器或旧版 Win10 的朋友能用吗？</b></summary>

可以正常运行不崩溃：SDR 显示器会自动显示为 SDR 状态，旧版 Win10/Win11 自动回退至旧版 DisplayConfig 接口；无网络连接时封面与更新检查会优雅降级为本地海报与离线提示。
</details>

<details>
<summary><b>5. 我平时习惯一直开着 HDR，能给某些 SDR 游戏自动关掉吗？</b></summary>

可以。悬停该游戏卡片点击 **编辑（铅笔图标）**，把「启动此游戏时的系统 HDR 行为」设为 **`启动时关闭`**（卡片左上角会显示蓝色 `强关 HDR` 角标）。启动该游戏时 HeliosHub 会自动关闭系统 HDR，退出后自动帮你开回 HDR。
</details>

---

## 🛠 本地开发与构建

> 开发环境要求：Go `1.24+`、Node.js `22+`、`pnpm`、Wails v3 CLI（`v3.1.0`）。

```powershell
# 1. 安装前端依赖并构建
pnpm --dir frontend install
pnpm --dir frontend build

# 2. 重新生成 Wails v3 强类型绑定（仅在修改 Go Service 签名后需要）
wails3 generate bindings -ts -d frontend\bindings

# 3. 运行 Go 单元测试
go test -v ./internal/...

# 4. 生成 Windows 图标资源（仅在替换 build/appicon.png 后需要）
wails3 generate syso -arch amd64 -icon build\windows\icon.ico -manifest build\windows\wails.exe.manifest -out rsrc_windows_amd64.syso

# 5. 编译单文件 Windows 可执行程序（零 CGO）
go build -ldflags="-H windowsgui" -o bin\HeliosHub.exe .
```

---

## 🧱 技术栈与项目结构

- **桌面端框架**：[Wails v3](https://wails.io) (`v3.1.0`, Go)
- **系统交互**：`golang.org/x/sys/windows`、Win32 CCD DisplayConfig (v1 & v2)、Power Scheme API、`RegisterHotKey`、Toolhelp32 进程快照
- **前端界面**：React 19 + TypeScript + Tailwind CSS v4 + Lucide Icons
- **本地存储**：纯 Go SQLite（`modernc.org/sqlite`，零 CGO）

```text
HeliosHub/
├── main.go                    # Wails v3 入口、单实例锁、系统托盘、/local-cover 图片路由
├── internal/
│   ├── app/                   # Wails v3 Service 与事件推送
│   ├── display/               # 多显示器枚举、Win11 24H2+/26H1 HDR 切换、刷新率调节
│   ├── power/                 # Windows 电源计划管理
│   ├── library/               # Steam / Epic / Xbox / GOG / HoYoPlay / 鸣潮扫描与封面获取
│   ├── watcher/               # 基线快照、进程监控 Hook 与退出/崩溃自动回滚
│   ├── desktop/               # 开机自启、全局热键、GitHub Releases 更新检查
│   ├── store/                 # SQLite 持久化与默认预设迁移
│   └── model/                 # 共享领域模型
├── frontend/                  # React + TS + Tailwind v4 前端工程
└── build/                     # 应用图标 (appicon.png / icon.ico) 与 DPI 清单
```

## 🤝 参与贡献

欢迎提交 Issue 与 PR！如果你有新的平台扫描需求、HDR 兼容性反馈，或想贡献实机截图、深色主题、封面刮削插件，请随时提出。

## 📄 开源协议

本项目采用 [MIT License](./LICENSE) 开源。

---

<div align="center">

<sub><b>Keywords / 搜索关键词：</b>Windows HDR Launcher · Auto HDR Switcher · Win11 24H2 SET_HDR_STATE · Game Launcher · Refresh Rate Automation · Power Plan Switcher · Wails v3 · Go · 鸣潮启动器 · 鸣潮跳过启动器参数 -krqlv=hd · 原神 · 崩坏星穹铁道 · 绝区零 · HDR 自动切换工具</sub>

</div>
