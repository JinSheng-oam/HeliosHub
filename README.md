# HeliosHub

一款轻量、现代化、专注于 **Windows HDR 与系统环境自动化切换** 的开源游戏启动器。

> 状态：**规划与设计阶段**（已完成 PRD、界面设计图整理与分阶段开发计划，即将进入 Phase 0 脚手架搭建）。

## 核心特性（规划）

- **开箱即用的自动化切换**：启动游戏前自动记录当前系统基线，按单游戏或预设规则切换 HDR、刷新率与电源计划；退出游戏后自动恢复。
- **浅色毛玻璃极简界面**：基于 **Go + Wails v3** 与 **React + TypeScript + Tailwind CSS v4**，复用系统 WebView2，轻量流畅。
- **多平台游戏库集成**：计划支持手动添加 `.exe`、自定义游戏目录，以及 Steam、Epic Games Store、Xbox / PC Game Pass、GOG Galaxy 本地已安装游戏扫描。
- **后台进程监控 Hook**：支持直接从第三方启动器启动游戏时自动触发对应规则。
- **桌面端效率工具**：系统托盘常驻、开机自启、全局 HDR 切换热键（默认 `Win + Alt + H`）、多显示器识别与 Windows HDR 校准入口。

## 界面设计预览

| 游戏库（Library） | 收藏（Favorites） |
| :---: | :---: |
| ![Library](./docs/design/mockups/library.jpeg) | ![Favorites](./docs/design/mockups/favorites.jpeg) |

| 预设与自动化规则（Presets） | 全局设置（Settings） |
| :---: | :---: |
| ![Presets](./docs/design/mockups/presets.jpeg) | ![Settings](./docs/design/mockups/settings.jpeg) |

## 技术栈

- **桌面端框架**：Wails v3 (Go)
- **系统交互**：Go + Windows API (`golang.org/x/sys/windows` / Win32 DisplayConfig / Power API)
- **前端界面**：React + TypeScript + Tailwind CSS v4 + pnpm
- **数据存储**：本地 SQLite（纯 Go `modernc.org/sqlite`）或轻量 JSON

## 目录结构

```text
HeliosHub/
├── docs/
│   ├── README.md                  # 文档索引
│   ├── product/
│   │   └── prd.md                 # 产品设计文档 (PRD)
│   ├── design/
│   │   └── mockups/               # UI 设计稿
│   │       ├── library.jpeg
│   │       ├── favorites.jpeg
│   │       ├── presets.jpeg
│   │       └── settings.jpeg
│   └── roadmap/
│       └── dev-plan.md            # 全功能分阶段开发计划（Phase 0–5）
├── .gitignore
├── LICENSE
└── README.md
```

## 文档导航

- [文档总览](./docs/README.md)
- [产品设计文档 (PRD)](./docs/product/prd.md)
- [全功能分阶段开发计划](./docs/roadmap/dev-plan.md)

## 许可协议

本项目采用 [MIT License](./LICENSE) 开源。
