# cmdWiz 🧙‍♂️ - 智能命令行补全助手

**cmdWiz** 是一个基于 Go 语言开发的现代终端补全工具，旨在通过**智能上下文分析**提升开发者的 CLI 效率。

它不仅仅是简单的历史记录查找，还能通过集成 LLM (Large Language Model) 理解你当前的目录结构、最近的操作历史，从而预测你下一步可能想要执行的复杂命令。

## ✨ 核心特性

- **🚀 快速模式 (Fast Mode) - `Ctrl + K`**
  - **极速响应**：毫秒级加载。
  - **智能历史**：读取 Shell 历史记录 (支持 Zsh/Bash)，结合模糊匹配 (Fuzzy Matching) 快速定位过往命令。
  - **交互式 UI**：使用 Bubbletea 构建的优雅 TUI，支持键盘快速选择。

- **🧠 智能模式 (Smart Mode) - `Ctrl + L`**
  - **AI 驱动**：集成 OpenAI 接口兼容的 LLM (如 GPT-3.5/4, DeepSeek, Gemini 等)。
  - **上下文感知**：自动收集当前目录结构 (`ls`) 和最近的历史命令作为 Context。
  - **意图预测**：根据上下文分析你的意图，推荐最可能的 3-5 个命令。

- **🛠 调试友好**
  - 内置详细的结构化日志 (Zerolog)，方便开发者排查问题。

## 📦 安装指南

### 1. 预备环境
- Go 1.20+
- Zsh (目前主要支持 Zsh，Bash 支持还在实验中)

### 2. 编译安装

```bash
# 克隆仓库
git clone https://github.com/zqr233qr/cmd-wiz.git
cd cmd-wiz

# 编译二进制文件
go build -o cmdWiz .

# 建议将 binary 移动到系统 PATH 路径下
sudo mv cmdWiz /usr/local/bin/
```

### 3. Shell 集成 (Zsh)

将 `scripts/setup.zsh` 中的内容添加到你的 `.zshrc`，或者直接 source 它。
**注意**：请修改脚本中 `cmdWiz` 的路径为你实际的安装路径。

```zsh
# 在 ~/.zshrc 中添加:
source /path/to/cmd-wiz/scripts/setup.zsh
```

### 4. 配置 API (智能模式)

设置环境变量以使用 AI 功能。支持任何兼容 OpenAI 接口格式的服务商。

```bash
# 必填
export CMDWIZ_API_KEY="sk-xxxxxxxxxxxxxxxx"

# 选填 (默认使用 OpenAI 官方地址)
# 如果使用 DeepSeek, Gemini 或其他中转服务，请设置 Base URL
export CMDWIZ_API_BASE="https://api.deepseek.com" 

# 选填 (默认 gpt-3.5-turbo)
export CMDWIZ_MODEL="deepseek-chat"
```

## 🎮 使用方法

1.  在终端输入部分命令前缀（或者留空）。
2.  按 **`Ctrl + K`**：触发**快速模式**，从历史记录中搜索。
3.  按 **`Ctrl + L`**：触发**智能模式**，让 AI 分析并推荐。
4.  使用 `↑` / `↓` 选择命令，按 `Enter` 确认上屏，或 `Esc` 取消。

## 🐛 调试 (Debug)

如果遇到问题，可以在 Shell 中开启调试模式运行，或者临时修改 `setup.zsh` 增加 `--debug` 参数。

日志文件位于：`~/tmp/cmdwiz.log`

```bash
tail -f ~/tmp/cmdwiz.log
```

## 🏗 项目架构

```text
cmdWiz/
├── cmd/            # Cobra CLI 入口
├── internal/
│   ├── context/    # 上下文收集 (目录, 文件等)
│   ├── history/    # Shell 历史记录解析
│   ├── llm/        # LLM 客户端 (OpenAI Compatible)
│   ├── logger/     # 结构化日志封装 (Zerolog)
│   └── tui/        # 终端交互界面 (Bubbletea)
├── scripts/        # Shell 集成脚本
└── main.go         # 程序主入口
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

---
*Created by zqr233qr*