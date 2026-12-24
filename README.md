# Astera

在星星走过的地方，留下一页。

Astera 是一款安静、本地优先的 Markdown 写作应用。它不催促你，也不把界面填满：文字在中间，留白在周围，其余的都退后一步。

![Astera 引导封面，笔绘星轨 / Onboarding cover, pen-drawn star trail](docs/screenshots/onboarding.png)

![Astera 主页，浅色 Catppuccin Latte / Home in light Catppuccin Latte](docs/screenshots/home-light.png)

![Astera 书桌，深色 Nord / Desk in dark Nord](docs/screenshots/desk-dark.png)

## 它是什么

- **留白**：界面克制，内容优先。导航是左侧一枚安静的胶囊，位置指示在右侧，写作工具在底部，需要时才出现。
- **主页与书桌**：主页像书架，分组卡片摊开你的文稿；书桌把正在写的几篇并排摊开，悬停即可编辑。
- **托盘**：拖拽时升起的临时暂存处。把文稿放进去，跨分组慢慢分发，空了就自己消失。
- **主题**：默认浅色 Catppuccin Latte，深色 Nord，也可以跟随系统。
- **菜单**：Astera 自绘菜单为默认，图标只留导出与删除，左对齐，阴影很淡。原生菜单仍可在设置中选择。
- **引导**：首次启动用一支笔把星轨画成 a，然后依次选择笔记本位置、书写方式与外观。
- **编辑**：实时 Markdown 排版，中日韩标点与省略号识别，引号方向自动纠正，公式、代码、表格、全文搜索，Markdown 与 PDF 导出。

## 图标

图标是一颗星的运动轨迹画出的字母 a。近大远小的透视轨道，左边长、右边短，星星停在右上方补上视觉重心。轨迹越靠近星星越浓，底部回环是轨道的远侧，故意浅，缩小看也不会打结。

## 安装

macOS 版以签名并公证的安装包发布在 GitHub Releases，下载后把 Astera.app 拖入「应用程序」即可。需要 macOS 15 或更新版本。版本 0.2.0，Bundle ID `com.adamxu.astera`，Universal 二进制（Apple Silicon 与 Intel）。0.2.0 起支持应用内自动更新：新版本在后台静默下载、验签，重启即可完成安装（0.1.x 需手动安装一次 0.2.0）。

## 笔记本与备份

首次启动时选择笔记本位置，默认 `~/Documents/Astera`。笔记本是一个普通文件夹，里面是 SQLite 数据库、媒体文件与自动备份。备份、同步、移动都由你做主：复制整个文件夹即可。重要写作请保持自己的备份习惯。

## 从源码构建

需要 Go 1.27 或更新版本。

```sh
go run ./cmd/astera
```

开发构建与发布构建脚本在仓库根目录之外维护；源码本身不包含任何个人路径与笔记本数据。

## 与 Incipit 的关系

Astera 基于 [Incipit](https://github.com/caelyreth/incipit) 修改而来，保留上游的编辑器核心与数据格式兼容。界面、图标、品牌与多处交互为 Astera 自己的工作。Astera 不使用上游的更新源。感谢原作者留下的地基。

## 许可证

Copyright © 2026 Yu (Caelyreth) 及 Astera 贡献者。

- 源码：[AGPL-3.0-only](LICENSE)。修改版分发须以相同许可证开源。
- Incipit 名称与图形资产不随 AGPL 授权，见 [BRAND.md](BRAND.md)；Astera 已使用自己的名称与图标。
- 第三方：图标来自 Lucide（ISC），分词词典含 ICU/Unicode 声明，见仓库内各 LICENSE 文件。

---

# Astera (English)

Where a star has passed, a page remains.

Astera is a quiet, local-first Markdown writing app. It does not hurry you, and it does not fill the window: text in the middle, whitespace around it, everything else one step back.

## What it is

- **Whitespace first**: a quiet navigation capsule on the left, position indicators on the right, writing tools at the bottom that appear only when needed.
- **Home and Desk**: Home is the shelf, group cards holding your sheets; Desk lays the sheets you are writing side by side, editable on hover.
- **Tray**: a staging shelf that rises while you drag. Set sheets aside, distribute them across groups, and it disappears when empty.
- **Themes**: Catppuccin Latte by default, Nord for dark, or follow the system.
- **Menus**: Astera-drawn menus by default, icons only for export and delete, left-aligned, faint shadow. Native menus remain available in Settings.
- **Onboarding**: a pen draws the star trail into an "a", then you choose notebook location, writing behaviour, and appearance.
- **Editing**: live Markdown shaping, CJK punctuation and ellipsis handling, quote-direction correction, formulas, code, tables, full-text search, Markdown and PDF export.

## The icon

The icon is the letter "a" drawn by a star's orbit: a perspective track, long on the left and short on the right, the star resting at the upper right to balance the weight. The trail deepens toward the star; the bottom return loop is the far side of the orbit, deliberately pale so the "a" stays readable at small sizes.

## Install

The macOS build is published on GitHub Releases as a signed, notarized installer. Drag Astera.app into Applications. Requires macOS 15 or later. Version 0.2.0, bundle ID `com.adamxu.astera`, universal binary (Apple Silicon and Intel). From 0.2.0, Astera updates itself in-app: new versions download and verify silently in the background, and a restart finishes the install (0.1.x users install 0.2.0 manually once).

## Notebook and backups

On first launch you choose where the notebook lives; the default is `~/Documents/Astera`. A notebook is an ordinary folder holding a SQLite database, media, and automatic backups. Backing up, syncing, and moving it are yours to decide: copy the whole folder. Keep your own backups of important writing.

## Build from source

Requires Go 1.27 or newer.

```sh
go run ./cmd/astera
```

## Relationship to Incipit

Astera is modified from [Incipit](https://github.com/caelyreth/incipit), keeping the upstream editor core and data-format compatibility. The interface, icon, brand, and much of the interaction work are Astera's own. Astera does not use the upstream update feed. Thank you to the original author for the foundation.

## License

Copyright © 2026 Yu (Caelyreth) and Astera contributors.

- Source code: [AGPL-3.0-only](LICENSE). Distributed modifications must remain open source under the same license.
- The Incipit name and artwork are not licensed under AGPL; see [BRAND.md](BRAND.md). Astera uses its own name and icon.
- Third-party notices: Lucide icons (ISC) and ICU/Unicode segmentation data, in the LICENSE files inside the repository.
