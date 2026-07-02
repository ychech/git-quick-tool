# Git 快捷工具

一个基于 **Wails + Vue 3** 构建的桌面端 Git 可视化工具，支持 GitHub / Gitee / GitLab 三平台，提供一键发布、命令日志展示、敏感文件扫描等功能。

---

## 技术栈

| 层级 | 技术 |
|---|---|
| 桌面端框架 | Wails v2 (Go + WebView) |
| 前端框架 | Vue 3 + Vite |
| UI 组件库 | Element Plus |
| Git 操作 | Go `os/exec` 调用系统 git |
| 平台 API | GitHub / Gitee / GitLab REST API |

---

## 主要功能

### 1. 项目选择
- 点击"选择文件夹"按钮选取本地项目
- 支持拖拽文件夹到选择区域（部分系统可能受限，建议用按钮选择）
- 自动检测当前目录是否已初始化 Git 仓库

### 2. 基础 Git 操作（中文按钮 + 命令展示）
- 初始化仓库：`git init`
- 查看状态：`git status`
- 添加全部：`git add .`
- 提交代码：`git commit -m "提交信息"`
- 拉取代码：`git pull`
- 推送代码：`git push`
- 创建分支：`git checkout -b 分支名`

所有操作都会在右侧"命令 / 日志面板"中显示实际执行的命令和输出，支持一键复制。

### 3. 平台集成
- 支持 GitHub、Gitee、GitLab
- 填写 Personal Access Token 后可直接创建远程仓库
- 自动将本地仓库与远程仓库绑定（`git remote add origin`）

### 4. 一键发布
典型流程：
1. 检查 / 初始化本地 Git 仓库
2. 扫描敏感文件
3. 在指定平台创建远程仓库
4. 绑定远程地址
5. 添加、提交代码
6. 推送到远程

### 5. 安全扫描
- 一键扫描 `.env`、密钥文件、证书文件等敏感内容
- 扫描结果在日志面板中显示
- 建议在发布前检查并处理敏感文件

---

## 如何获取平台 Token

### GitHub
1. 登录 GitHub，点击右上角头像 → Settings
2. 左侧 Developer settings → Personal access tokens → Tokens (classic)
3. 点击 Generate new token
4. 勾选 `repo` 权限；如需使用“删除远程仓库”功能，还需勾选 `delete_repo`
5. 复制生成的 token 填入工具

### Gitee
1. 登录 Gitee，点击头像 → 设置
2. 左侧 私人令牌 → 生成新令牌
3. 勾选 `projects` 权限
4. 复制 token 填入工具

### GitLab
1. 登录 GitLab，点击头像 → Edit profile
2. 左侧 Access Tokens → Add new token
5. 勾选 `api` 和 `write_repository`
6. 复制 token 填入工具

---

## 开发运行

### 环境要求
- Go 1.20+
- Node.js 16+
- Wails CLI v2

### 安装 Wails CLI
```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

### 启动开发模式
```bash
cd /Users/yc/git-quick-tool
wails dev
```

启动后会自动打开桌面应用，同时 Vite 开发服务器运行在 `http://localhost:5173/`。

### 构建正式版
```bash
wails build
```

构建完成后，应用位于 `build/bin/` 目录下。

---

## 项目结构

```
git-quick-tool/
├── app.go                  # Go 后端主文件，包含所有绑定方法
├── main.go                 # Wails 应用入口
├── wails.json              # Wails 配置文件
├── go.mod / go.sum         # Go 依赖
├── frontend/               # Vue 前端
│   ├── src/
│   │   ├── App.vue         # 主界面
│   │   ├── main.js         # 入口
│   │   └── style.css       # 全局样式
│   ├── package.json
│   └── wailsjs/            # Wails 自动生成的 JS 绑定
└── build/                  # 构建资源
```

---

## 使用手册

### 第一次使用
1. 打开应用
2. 在顶部选择目标平台（GitHub / Gitee / GitLab）
3. 填入平台 Token
4. 点击"选择文件夹"或在输入框中拖拽项目文件夹

### 发布已有项目
1. 选择项目文件夹
2. 输入提交信息
3. 输入远程仓库名称和描述
4. 点击"一键发布"
5. 查看右侧日志面板确认执行结果

### 仅创建远程仓库
1. 填写平台 Token
2. 填写仓库名称和描述
3. 点击"仅创建远程仓库"
4. 创建成功后可在浏览器中打开仓库链接

---

## 注意事项

1. **Token 安全**：Token 仅保存在当前会话内存中，不会写入磁盘。请妥善保管，不要泄露。
2. **Git 环境**：本工具依赖系统中已安装的 `git` 命令，请确保命令行可执行 `git`。
3. **敏感文件扫描**：扫描规则为常见模式匹配，不能保证 100% 发现所有敏感信息，请仍保持安全意识。
4. **拖拽限制**：由于浏览器安全策略，桌面端拖拽获取绝对路径可能受限，如遇问题请使用"选择文件夹"按钮。
5. **平台差异**：
   - GitHub API 有速率限制，频繁操作可能触发限制
   - Gitee 免费版有仓库数量限制
   - GitLab 默认使用 gitlab.com，企业版需修改 `app.go` 中的 API 地址

---

## 后续可扩展方向

- [ ] 仓库历史记录查看
- [ ] 分支图形化管理
- [ ] 代码差异（diff）预览
- [ ] 多仓库工作区管理
- [ ] 自定义 .gitignore 模板
- [ ] SSH 密钥管理
- [ ] 多语言支持

---

## License

MIT
