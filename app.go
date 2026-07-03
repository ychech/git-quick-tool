package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx    context.Context
	config AppConfig
}

// AppConfig 本地应用配置

type AppConfig struct {
	RecentProjects []string          `json:"recent_projects"`
	Tokens         map[string]string `json:"tokens"`
	CommitMessages []string          `json:"commit_messages"`
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		config: AppConfig{
			Tokens: make(map[string]string),
		},
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.loadConfig()
}

func (a *App) configPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".git-quick-tool.json"
	}
	return filepath.Join(home, ".git-quick-tool.json")
}

func (a *App) loadConfig() {
	path := a.configPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, &a.config)
	if a.config.Tokens == nil {
		a.config.Tokens = make(map[string]string)
	}
}

func (a *App) saveConfig() error {
	path := a.configPath()
	data, err := json.MarshalIndent(a.config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// GetRecentProjects 获取最近打开的项目列表
func (a *App) GetRecentProjects() []string {
	if a.config.RecentProjects == nil {
		return []string{}
	}
	return a.config.RecentProjects
}

// AddRecentProject 添加项目到最近列表
func (a *App) AddRecentProject(path string) []string {
	if path == "" {
		return ensureSlice(a.config.RecentProjects)
	}
	// 去重并放到最前面
	var newList []string
	for _, p := range a.config.RecentProjects {
		if p != path {
			newList = append(newList, p)
		}
	}
	newList = append([]string{path}, newList...)
	// 最多保留 10 个
	if len(newList) > 10 {
		newList = newList[:10]
	}
	a.config.RecentProjects = newList
	_ = a.saveConfig()
	return newList
}

func ensureSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// GetSavedToken 获取指定平台保存的 Token
func (a *App) GetSavedToken(platform string) string {
	return a.config.Tokens[strings.ToLower(platform)]
}

// SaveToken 保存平台 Token
func (a *App) SaveToken(platform, token string) {
	a.config.Tokens[strings.ToLower(platform)] = token
	_ = a.saveConfig()
}

// GetCommitMessages 获取历史提交信息
func (a *App) GetCommitMessages() []string {
	return ensureSlice(a.config.CommitMessages)
}

// AddCommitMessage 添加提交信息到历史
func (a *App) AddCommitMessage(msg string) []string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return ensureSlice(a.config.CommitMessages)
	}
	// 去重并放到最前面
	var newList []string
	for _, m := range a.config.CommitMessages {
		if m != msg {
			newList = append(newList, m)
		}
	}
	newList = append([]string{msg}, newList...)
	// 最多保留 20 条
	if len(newList) > 20 {
		newList = newList[:20]
	}
	a.config.CommitMessages = newList
	_ = a.saveConfig()
	return newList
}

// GitResult 封装一次 git 命令的执行结果

type GitResult struct {
	Command string `json:"command"`
	Output  string `json:"output"`
	Error   string `json:"error"`
	Success bool   `json:"success"`
}

// SelectFolder 打开系统目录选择对话框
func (a *App) SelectFolder() (string, error) {
	folder, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择项目文件夹",
	})
	if err == nil && folder != "" {
		a.AddRecentProject(folder)
	}
	return folder, err
}

// SelectFile 打开系统文件选择对话框
func (a *App) SelectFile() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择文件",
	})
}

// RunGitCommand 在指定目录下运行 git 命令
func (a *App) RunGitCommand(dir string, args []string) GitResult {
	return a.RunGitCommandTimeout(dir, args, 30*time.Second)
}

// RunGitCommandTimeout 执行 git 命令，带超时
func (a *App) RunGitCommandTimeout(dir string, args []string, timeout time.Duration) GitResult {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	cmdStr := "git " + strings.Join(args, " ")
	result := GitResult{
		Command: cmdStr,
		Output:  strings.TrimSpace(string(out)),
		Success: err == nil,
	}
	if err != nil {
		result.Error = err.Error()
	}
	return result
}

// IsGitRepo 检测目录是否是 git 仓库
func (a *App) IsGitRepo(dir string) bool {
	gitDir := filepath.Join(dir, ".git")
	info, err := os.Stat(gitDir)
	return err == nil && info.IsDir()
}

// GetGitRemotes 获取当前仓库的远程地址列表
func (a *App) GetGitRemotes(dir string) []string {
	res := a.RunGitCommand(dir, []string{"remote", "-v"})
	if !res.Success {
		return []string{}
	}
	lines := strings.Split(strings.TrimSpace(res.Output), "\n")
	var remotes []string
	seen := make(map[string]bool)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			key := parts[0] + " " + parts[1]
			if !seen[key] {
				seen[key] = true
				remotes = append(remotes, key)
			}
		}
	}
	// 如果 remote -v 没输出，尝试从 git config 读取
	if len(remotes) == 0 {
		configRes := a.RunGitCommand(dir, []string{"config", "--get", "remote.origin.url"})
		if configRes.Success && strings.TrimSpace(configRes.Output) != "" {
			remotes = append(remotes, "origin "+strings.TrimSpace(configRes.Output))
		}
	}
	return remotes
}

// AddGitRemote 添加远程仓库
func (a *App) AddGitRemote(dir, name, url string) GitResult {
	return a.RunGitCommand(dir, []string{"remote", "add", name, url})
}

// SetGitRemote 修改远程仓库地址
func (a *App) SetGitRemote(dir, name, url string) GitResult {
	return a.RunGitCommand(dir, []string{"remote", "set-url", name, url})
}

// sensitivePatterns 定义常见敏感文件匹配规则
var sensitivePatterns = []string{
	".env", ".env.local", ".env.development", ".env.production",
	"id_rsa", "id_dsa", "id_ecdsa", "id_ed25519",
	"*.pem", "*.key", "*.p12", "*.pfx",
	".htpasswd", "credentials.json", "secrets.json",
	"config.yaml", "config.yml", "config.json",
}

// ScanSensitiveFiles 扫描目录中可能包含敏感信息的文件
func (a *App) ScanSensitiveFiles(dir string) []string {
	found := make([]string, 0)
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		// 跳过 .git 目录
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}
		if info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		for _, pattern := range sensitivePatterns {
			matched, _ := filepath.Match(pattern, info.Name())
			if !matched {
				matched, _ = filepath.Match(pattern, rel)
			}
			if matched {
				found = append(found, rel)
				break
			}
		}
		return nil
	})
	return found
}

// CreateRepoRequest 创建仓库请求参数

type CreateRepoRequest struct {
	Platform    string `json:"platform"`
	Token       string `json:"token"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Private     bool   `json:"private"`
}

// CreateRepoResponse 创建仓库响应

type CreateRepoResponse struct {
	Success bool   `json:"success"`
	URL     string `json:"url"`
	SSHURL  string `json:"ssh_url"`
	Message string `json:"message"`
}

// DeleteRemoteRepoRequest 删除远程仓库请求参数

type DeleteRemoteRepoRequest struct {
	Platform string `json:"platform"`
	Token    string `json:"token"`
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
}

// RenameRemoteRepoRequest 远程仓库改名请求参数

type RenameRemoteRepoRequest struct {
	Platform string `json:"platform"`
	Token    string `json:"token"`
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	NewName  string `json:"new_name"`
}

// CreateRemoteRepo 在指定平台创建远程仓库
func (a *App) CreateRemoteRepo(req CreateRepoRequest) CreateRepoResponse {
	switch strings.ToLower(req.Platform) {
	case "github":
		return a.createGitHubRepo(req)
	case "gitee":
		return a.createGiteeRepo(req)
	case "gitlab":
		return a.createGitLabRepo(req)
	default:
		return CreateRepoResponse{
			Success: false,
			Message: "不支持的平台: " + req.Platform,
		}
	}
}

func (a *App) createGitHubRepo(req CreateRepoRequest) CreateRepoResponse {
	payload := map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
		"private":     req.Private,
	}
	body, _ := json.Marshal(payload)
	r, _ := http.NewRequest("POST", "https://api.github.com/user/repos", bytes.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+req.Token)
	r.Header.Set("Accept", "application/vnd.github+json")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return CreateRepoResponse{Success: false, Message: err.Error()}
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var result struct {
			HTMLURL string `json:"html_url"`
			SSHURL  string `json:"ssh_url"`
			Name    string `json:"name"`
		}
		_ = json.Unmarshal(respBody, &result)
		return CreateRepoResponse{
			Success: true,
			URL:     result.HTMLURL,
			SSHURL:  result.SSHURL,
			Message: "GitHub 仓库创建成功: " + result.Name,
		}
	}
	return CreateRepoResponse{
		Success: false,
		Message: fmt.Sprintf("GitHub 创建失败 [%d]: %s", resp.StatusCode, string(respBody)),
	}
}

func (a *App) createGiteeRepo(req CreateRepoRequest) CreateRepoResponse {
	payload := map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
		"private":     req.Private,
	}
	body, _ := json.Marshal(payload)
	r, _ := http.NewRequest("POST", "https://gitee.com/api/v5/user/repos", bytes.NewReader(body))
	r.Header.Set("Authorization", "token "+req.Token)
	r.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return CreateRepoResponse{Success: false, Message: err.Error()}
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var result struct {
			HTMLURL string `json:"html_url"`
			SSHURL  string `json:"ssh_url"`
			Name    string `json:"name"`
		}
		_ = json.Unmarshal(respBody, &result)
		return CreateRepoResponse{
			Success: true,
			URL:     result.HTMLURL,
			SSHURL:  result.SSHURL,
			Message: "Gitee 仓库创建成功: " + result.Name,
		}
	}
	return CreateRepoResponse{
		Success: false,
		Message: fmt.Sprintf("Gitee 创建失败 [%d]: %s", resp.StatusCode, string(respBody)),
	}
}

func (a *App) createGitLabRepo(req CreateRepoRequest) CreateRepoResponse {
	payload := map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
		"visibility":  "public",
	}
	if req.Private {
		payload["visibility"] = "private"
	}
	body, _ := json.Marshal(payload)
	r, _ := http.NewRequest("POST", "https://gitlab.com/api/v4/projects", bytes.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+req.Token)
	r.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return CreateRepoResponse{Success: false, Message: err.Error()}
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var result struct {
			WebURL string `json:"web_url"`
			SSHURL string `json:"ssh_url_to_repo"`
			Name   string `json:"name"`
		}
		_ = json.Unmarshal(respBody, &result)
		return CreateRepoResponse{
			Success: true,
			URL:     result.WebURL,
			SSHURL:  result.SSHURL,
			Message: "GitLab 仓库创建成功: " + result.Name,
		}
	}
	return CreateRepoResponse{
		Success: false,
		Message: fmt.Sprintf("GitLab 创建失败 [%d]: %s", resp.StatusCode, string(respBody)),
	}
}

// DeleteRemoteRepo 在指定平台删除远程仓库
func (a *App) DeleteRemoteRepo(req DeleteRemoteRepoRequest) CreateRepoResponse {
	if strings.TrimSpace(req.Token) == "" {
		return CreateRepoResponse{Success: false, Message: "Token 不能为空"}
	}
	if strings.TrimSpace(req.Repo) == "" {
		return CreateRepoResponse{Success: false, Message: "仓库名不能为空"}
	}

	owner := strings.TrimSpace(req.Owner)
	if owner == "" {
		owner = a.getPlatformUser(req.Platform, req.Token)
		if owner == "" {
			return CreateRepoResponse{Success: false, Message: "无法获取当前登录用户名，请检查 Token 是否有效"}
		}
	}

	switch strings.ToLower(req.Platform) {
	case "github":
		return a.deleteGitHubRepo(owner, req.Repo, req.Token)
	case "gitee":
		return a.deleteGiteeRepo(owner, req.Repo, req.Token)
	case "gitlab":
		return a.deleteGitLabRepo(owner, req.Repo, req.Token)
	default:
		return CreateRepoResponse{
			Success: false,
			Message: "不支持的平台: " + req.Platform,
		}
	}
}

// getPlatformUser 获取当前登录用户的用户名
func (a *App) getPlatformUser(platform, token string) string {
	switch strings.ToLower(platform) {
	case "github":
		return a.getGitHubUser(token)
	case "gitee":
		return a.getGiteeUser(token)
	case "gitlab":
		return a.getGitLabUser(token)
	}
	return ""
}

func (a *App) getGitHubUser(token string) string {
	r, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Accept", "application/vnd.github+json")
	r.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ""
	}
	var result struct {
		Login string `json:"login"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	return result.Login
}

func (a *App) getGiteeUser(token string) string {
	r, _ := http.NewRequest("GET", "https://gitee.com/api/v5/user", nil)
	r.Header.Set("Authorization", "token "+token)
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ""
	}
	var result struct {
		Login string `json:"login"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	return result.Login
}

func (a *App) getGitLabUser(token string) string {
	r, _ := http.NewRequest("GET", "https://gitlab.com/api/v4/user", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ""
	}
	var result struct {
		Username string `json:"username"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	return result.Username
}

func (a *App) deleteGitHubRepo(owner, repo, token string) CreateRepoResponse {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)
	statusCode, body, err := a.apiDelete(apiURL, map[string]string{
		"Authorization":       "Bearer " + token,
		"Accept":              "application/vnd.github+json",
		"X-GitHub-Api-Version": "2022-11-28",
	})
	return a.formatDeleteResult("GitHub", owner, repo, statusCode, body, err)
}

func (a *App) deleteGiteeRepo(owner, repo, token string) CreateRepoResponse {
	apiURL := fmt.Sprintf("https://gitee.com/api/v5/repos/%s/%s", owner, repo)
	statusCode, body, err := a.apiDelete(apiURL, map[string]string{
		"Authorization": "token " + token,
	})
	return a.formatDeleteResult("Gitee", owner, repo, statusCode, body, err)
}

func (a *App) deleteGitLabRepo(owner, repo, token string) CreateRepoResponse {
	projectPath := url.PathEscape(fmt.Sprintf("%s/%s", owner, repo))
	apiURL := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s", projectPath)
	statusCode, body, err := a.apiDelete(apiURL, map[string]string{
		"Authorization": "Bearer " + token,
	})
	return a.formatDeleteResult("GitLab", owner, repo, statusCode, body, err)
}

// apiDelete 执行统一的 DELETE 请求
func (a *App) apiDelete(apiURL string, headers map[string]string) (int, []byte, error) {
	r, _ := http.NewRequest("DELETE", apiURL, nil)
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body, nil
}

// formatDeleteResult 统一格式化删除结果，针对常见错误给出更清晰的提示
func (a *App) formatDeleteResult(platform, owner, repo string, statusCode int, body []byte, err error) CreateRepoResponse {
	if err != nil {
		return CreateRepoResponse{Success: false, Message: err.Error()}
	}
	if statusCode >= 200 && statusCode < 300 {
		return CreateRepoResponse{
			Success: true,
			Message: fmt.Sprintf("%s 仓库 %s/%s 已删除", platform, owner, repo),
		}
	}

	msg := fmt.Sprintf("%s 删除失败 [%d]: %s", platform, statusCode, string(body))
	switch statusCode {
	case http.StatusForbidden:
		msg += "（请检查 Token 是否拥有删除仓库权限：GitHub 需 delete_repo，Gitee 需 projects，GitLab 需 api）"
	case http.StatusNotFound:
		msg += "（仓库不存在或 Token 无访问权限）"
	}
	return CreateRepoResponse{Success: false, Message: msg}
}

// RenameRemoteRepo 在指定平台重命名远程仓库
func (a *App) RenameRemoteRepo(req RenameRemoteRepoRequest) CreateRepoResponse {
	if strings.TrimSpace(req.Token) == "" {
		return CreateRepoResponse{Success: false, Message: "Token 不能为空"}
	}
	if strings.TrimSpace(req.Repo) == "" {
		return CreateRepoResponse{Success: false, Message: "仓库名不能为空"}
	}
	if strings.TrimSpace(req.NewName) == "" {
		return CreateRepoResponse{Success: false, Message: "新仓库名不能为空"}
	}

	owner := strings.TrimSpace(req.Owner)
	if owner == "" {
		owner = a.getPlatformUser(req.Platform, req.Token)
		if owner == "" {
			return CreateRepoResponse{Success: false, Message: "无法获取当前登录用户名，请检查 Token 是否有效"}
		}
	}

	switch strings.ToLower(req.Platform) {
	case "github":
		return a.renameGitHubRepo(owner, req.Repo, req.NewName, req.Token)
	case "gitee":
		return a.renameGiteeRepo(owner, req.Repo, req.NewName, req.Token)
	case "gitlab":
		return a.renameGitLabRepo(owner, req.Repo, req.NewName, req.Token)
	default:
		return CreateRepoResponse{
			Success: false,
			Message: "不支持的平台: " + req.Platform,
		}
	}
}

func (a *App) renameGitHubRepo(owner, repo, newName, token string) CreateRepoResponse {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)
	payload := map[string]interface{}{"name": newName}
	statusCode, body, err := a.apiJSON("PATCH", apiURL, payload, map[string]string{
		"Authorization":        "Bearer " + token,
		"Accept":               "application/vnd.github+json",
		"Content-Type":         "application/json",
		"X-GitHub-Api-Version": "2022-11-28",
	})
	return a.formatRenameResult("GitHub", owner, repo, newName, statusCode, body, err)
}

func (a *App) renameGiteeRepo(owner, repo, newName, token string) CreateRepoResponse {
	apiURL := fmt.Sprintf("https://gitee.com/api/v5/repos/%s/%s", owner, repo)
	payload := map[string]interface{}{"name": newName}
	statusCode, body, err := a.apiJSON("PATCH", apiURL, payload, map[string]string{
		"Authorization": "token " + token,
		"Content-Type":  "application/json",
	})
	return a.formatRenameResult("Gitee", owner, repo, newName, statusCode, body, err)
}

func (a *App) renameGitLabRepo(owner, repo, newName, token string) CreateRepoResponse {
	projectPath := url.PathEscape(fmt.Sprintf("%s/%s", owner, repo))
	apiURL := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s", projectPath)
	payload := map[string]interface{}{"name": newName}
	statusCode, body, err := a.apiJSON("PUT", apiURL, payload, map[string]string{
		"Authorization": "Bearer " + token,
		"Content-Type":  "application/json",
	})
	return a.formatRenameResult("GitLab", owner, repo, newName, statusCode, body, err)
}

// apiJSON 执行统一的 JSON 请求（PATCH / PUT 等）
func (a *App) apiJSON(method, apiURL string, payload map[string]interface{}, headers map[string]string) (int, []byte, error) {
	body, _ := json.Marshal(payload)
	r, _ := http.NewRequest(method, apiURL, bytes.NewReader(body))
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, respBody, nil
}

// formatRenameResult 统一格式化改名结果
func (a *App) formatRenameResult(platform, owner, repo, newName string, statusCode int, body []byte, err error) CreateRepoResponse {
	if err != nil {
		return CreateRepoResponse{Success: false, Message: err.Error()}
	}
	if statusCode >= 200 && statusCode < 300 {
		return CreateRepoResponse{
			Success: true,
			Message: fmt.Sprintf("%s 仓库 %s/%s 已重命名为 %s/%s，请重新关联远程地址", platform, owner, repo, owner, newName),
		}
	}

	msg := fmt.Sprintf("%s 改名失败 [%d]: %s", platform, statusCode, string(body))
	switch statusCode {
	case http.StatusForbidden:
		msg += "（请检查 Token 是否拥有修改仓库权限：GitHub 需 repo，Gitee 需 projects，GitLab 需 api）"
	case http.StatusNotFound:
		msg += "（仓库不存在或 Token 无访问权限）"
	case http.StatusUnprocessableEntity:
		msg += "（新仓库名可能已存在或包含非法字符）"
	}
	return CreateRepoResponse{Success: false, Message: msg}
}

// GetOS 返回当前操作系统，用于前端判断快捷键等
func (a *App) GetOS() string {
	return runtime.GOOS
}

// gitignoreTemplates 预置常用 .gitignore 模板
var gitignoreTemplates = map[string]string{
	"Node": `# Node.js
node_modules/
npm-debug.log*
yarn-debug.log*
yarn-error.log*
package-lock.json
yarn.lock
pnpm-lock.yaml
.env
.env.local
.env.*.local
dist/
build/
.cache/
`,
	"Go": `# Go
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
vendor/
go.sum
bin/
`,
	"Python": `# Python
__pycache__/
*.py[cod]
*$py.class
*.so
.Python
build/
develop-eggs/
dist/
downloads/
eggs/
.eggs/
lib/
lib64/
parts/
sdist/
var/
wheels/
*.egg-info/
.installed.cfg
*.egg
.env
.venv
env/
venv/
.pytest_cache/
`,
	"Java": `# Java
*.class
*.jar
*.war
*.ear
target/
build/
.idea/
*.iml
.gradle/
`,
	"Vue": `# Vue / Vite
node_modules/
dist/
dist-ssr/
*.local
.env
.env.local
.env.*.local
`,
}

// GetGitignoreTemplates 返回可用的 .gitignore 模板名称列表
func (a *App) GetGitignoreTemplates() []string {
	names := make([]string, 0, len(gitignoreTemplates))
	for name := range gitignoreTemplates {
		names = append(names, name)
	}
	return names
}

// WriteGitignore 将指定模板写入项目目录的 .gitignore
func (a *App) WriteGitignore(dir, templateName string) GitResult {
	content, ok := gitignoreTemplates[templateName]
	if !ok {
		return GitResult{
			Command: "write .gitignore",
			Output:  "",
			Error:   "未知模板: " + templateName,
			Success: false,
		}
	}
	path := filepath.Join(dir, ".gitignore")
	// 如果已存在，追加而不是覆盖
	if _, err := os.Stat(path); err == nil {
		existing, _ := os.ReadFile(path)
		if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
			content = "\n" + content
		}
		content = string(existing) + content
	}
	err := os.WriteFile(path, []byte(content), 0644)
	result := GitResult{
		Command: "write .gitignore (" + templateName + ")",
		Output:  "已写入: " + path,
		Success: err == nil,
	}
	if err != nil {
		result.Error = err.Error()
		result.Output = ""
	}
	return result
}

// BranchInfo 分支信息

type BranchInfo struct {
	Name     string `json:"name"`
	Current  bool   `json:"current"`
	Remote   string `json:"remote"`
	IsRemote bool   `json:"isRemote"`
}

// GetBranches 获取本地和远程分支列表
func (a *App) GetBranches(dir string) []BranchInfo {
	var branches []BranchInfo

	// 用 git for-each-ref 获取本地分支，格式稳定可靠
	res := a.RunGitCommandTimeout(dir, []string{"for-each-ref", "--format=%(refname:short)|%(upstream:short)|%(HEAD)", "refs/heads/"}, 8*time.Second)
	if res.Success && strings.TrimSpace(res.Output) != "" {
		lines := strings.Split(strings.TrimSpace(res.Output), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			// 格式: branch-name|upstream|* (如果 current 则第三列为 *)
			parts := strings.Split(line, "|")
			if len(parts) < 1 || parts[0] == "" {
				continue
			}
			name := parts[0]
			current := len(parts) >= 3 && parts[2] == "*"
			remote := ""
			if len(parts) >= 2 && parts[1] != "" {
				// upstream 格式: "origin/branch-name"
				if idx := strings.Index(parts[1], "/"); idx > 0 {
					remote = parts[1][:idx]
				}
			}
			branches = append(branches, BranchInfo{
				Name:     name,
				Current:  current,
				Remote:   remote,
				IsRemote: false,
			})
		}
	}

	// fallback: git for-each-ref 失败时（如空仓库），用 git branch 获取
	if len(branches) == 0 {
		res2 := a.RunGitCommand(dir, []string{"branch"})
		if res2.Success && strings.TrimSpace(res2.Output) != "" {
			lines := strings.Split(strings.TrimSpace(res2.Output), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				current := strings.HasPrefix(line, "*")
				name := strings.TrimPrefix(line, "*")
				name = strings.TrimSpace(name)
				if name == "" {
					continue
				}
				branches = append(branches, BranchInfo{
					Name:     name,
					Current:  current,
					Remote:   "",
					IsRemote: false,
				})
			}
		}
	}

	// 最后的 fallback: 至少显示当前分支
	if len(branches) == 0 {
		current := a.GetCurrentBranch(dir)
		if current != "" {
			branches = append(branches, BranchInfo{
				Name:     current,
				Current:  true,
				Remote:   "",
				IsRemote: false,
			})
		}
	}

	// 获取远程分支（git branch -r 只用 8 秒超时，没网络快速失败）
	resR := a.RunGitCommandTimeout(dir, []string{"branch", "-r"}, 8*time.Second)
	if resR.Success {
		output := strings.TrimSpace(resR.Output)
		if output != "" {
			// 收集已有的本地分支+远程跟踪名
			tracked := map[string]bool{}
			for _, b := range branches {
				tracked[b.Name] = true
				if b.Remote != "" {
					tracked[b.Remote+"/"+b.Name] = true
				}
			}
			lines := strings.Split(output, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" || strings.Contains(line, "HEAD") {
					continue
				}
				// line 格式: "  origin/main" 或 "origin/main"
				line = strings.TrimPrefix(line, "*")
				line = strings.TrimSpace(line)
				if tracked[line] {
					continue
				}
				branches = append(branches, BranchInfo{
					Name:     line,
					Current:  false,
					Remote:   "",
					IsRemote: true,
				})
			}
		}
	}

	return branches
}

// GetCurrentBranch 获取当前分支名
func (a *App) GetCurrentBranch(dir string) string {
	res := a.RunGitCommand(dir, []string{"branch", "--show-current"})
	if !res.Success {
		return ""
	}
	return strings.TrimSpace(res.Output)
}

// CheckoutBranch 切换分支
func (a *App) CheckoutBranch(dir, branch string) GitResult {
	return a.RunGitCommand(dir, []string{"checkout", branch})
}

// PushBranch 推送本地分支到远程（git push -u origin branchName）
func (a *App) PushBranch(dir, branch string) GitResult {
	return a.RunGitCommandTimeout(dir, []string{"push", "-u", "origin", branch}, 30*time.Second)
}

// DeleteBranch 删除本地分支
func (a *App) DeleteBranch(dir, branch string, force bool) GitResult {
	if force {
		return a.RunGitCommand(dir, []string{"branch", "-D", branch})
	}
	return a.RunGitCommand(dir, []string{"branch", "-d", branch})
}

// DeleteRemoteBranch 删除远程分支（如 origin/feature-x）
func (a *App) DeleteRemoteBranch(dir, branch string) GitResult {
	// branch 格式为 "origin/feature-x"，需要拆开
	parts := strings.SplitN(branch, "/", 2)
	if len(parts) != 2 {
		return GitResult{Error: "无效的远程分支名: " + branch}
	}
	return a.RunGitCommand(dir, []string{"push", parts[0], "--delete", parts[1]})
}

// FetchRemotes 获取所有远程更新（15 秒超时）
func (a *App) FetchRemotes(dir string) GitResult {
	return a.RunGitCommandTimeout(dir, []string{"fetch", "--all"}, 15*time.Second)
}

// CheckoutRemoteBranch 将远程分支检出为本地分支
// remoteBranch 格式如 "origin/feature-x"
func (a *App) CheckoutRemoteBranch(dir, remoteBranch string) GitResult {
	parts := strings.SplitN(remoteBranch, "/", 2)
	if len(parts) != 2 {
		return GitResult{Error: "无效的远程分支名: " + remoteBranch}
	}
	// git fetch origin 确保存在
	a.RunGitCommand(dir, []string{"fetch", parts[0]})
	// git checkout -b localName remoteName
	return a.RunGitCommand(dir, []string{"checkout", "-b", parts[1], remoteBranch})
}

// CommitHistory 提交历史记录

type CommitHistory struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Author  string `json:"author"`
	Date    string `json:"date"`
	Short   string `json:"short"`
}

// GetCommitHistory 获取提交历史
func (a *App) GetCommitHistory(dir string, maxCount int) []CommitHistory {
	if maxCount <= 0 {
		maxCount = 20
	}
	res := a.RunGitCommand(dir, []string{
		"log",
		"--pretty=format:%H|%s|%an|%ad",
		"--date=short",
		"--max-count", fmt.Sprintf("%d", maxCount),
	})
	if !res.Success {
		return []CommitHistory{}
	}
	lines := strings.Split(strings.TrimSpace(res.Output), "\n")
	var history []CommitHistory
	for _, line := range lines {
		parts := strings.SplitN(line, "|", 4)
		if len(parts) < 4 {
			continue
		}
		hash := parts[0]
		short := hash
		if len(hash) > 8 {
			short = hash[:8]
		}
		history = append(history, CommitHistory{
			Hash:    hash,
			Short:   short,
			Message: parts[1],
			Author:  parts[2],
			Date:    parts[3],
		})
	}
	return history
}

// TagInfo 标签信息

type TagInfo struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Hash    string `json:"hash"`
}

// GetTags 获取本地标签列表
func (a *App) GetTags(dir string) []TagInfo {
	res := a.RunGitCommand(dir, []string{"tag", "-n"})
	if !res.Success {
		return []TagInfo{}
	}
	lines := strings.Split(strings.TrimSpace(res.Output), "\n")
	var tags []TagInfo
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, " ", 2)
		message := ""
		if len(parts) >= 2 {
			message = strings.TrimSpace(parts[1])
		}
		tags = append(tags, TagInfo{
			Name:    parts[0],
			Message: message,
		})
	}
	return tags
}

// CreateTag 创建标签
func (a *App) CreateTag(dir, name, message string) GitResult {
	if strings.TrimSpace(message) == "" {
		return a.RunGitCommand(dir, []string{"tag", name})
	}
	return a.RunGitCommand(dir, []string{"tag", "-a", name, "-m", message})
}

// DeleteTag 删除本地标签
func (a *App) DeleteTag(dir, name string) GitResult {
	return a.RunGitCommand(dir, []string{"tag", "-d", name})
}

// PushTags 推送所有标签到远程
func (a *App) PushTags(dir string) GitResult {
	return a.RunGitCommand(dir, []string{"push", "origin", "--tags"})
}

// CheckoutTag 切换到指定标签（分离头指针）
func (a *App) CheckoutTag(dir, name string) GitResult {
	return a.RunGitCommand(dir, []string{"checkout", name})
}

// SelectFolderForClone 选择克隆存放的父目录
func (a *App) SelectFolderForClone() (string, error) {
	return wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择克隆存放目录",
	})
}

// CloneRepo 克隆远程仓库（2 分钟超时）
func (a *App) CloneRepo(url, targetDir string) GitResult {
	return a.RunGitCommandTimeout("/", []string{"clone", url, targetDir}, 2*time.Minute)
}

// GetRepoNameFromURL 从仓库地址中提取仓库名称
func (a *App) GetRepoNameFromURL(url string) string {
	url = strings.TrimSuffix(url, ".git")
	url = strings.TrimSuffix(url, "/")
	if idx := strings.LastIndex(url, "/"); idx != -1 {
		return url[idx+1:]
	}
	return ""
}

// GitCredential 本地保存的 git 凭证信息

type GitCredential struct {
	Protocol string `json:"protocol"`
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"password"`
	Found    bool   `json:"found"`
}

// GetGitCredential 从本地 git credential helper 读取指定 host 的凭证
func (a *App) GetGitCredential(host string) GitCredential {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return GitCredential{}
	}

	// 构造 git credential fill 的输入
	input := fmt.Sprintf("protocol=https\nhost=%s\n\n", host)

	// 尝试使用 git credential fill 读取
	cmd := exec.Command("git", "credential", "fill")
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// fill 失败时尝试 osxkeychain 等具体 helper
		return a.tryCredentialHelpers(host)
	}

	return parseCredentialOutput(host, string(out))
}

func (a *App) tryCredentialHelpers(host string) GitCredential {
	helpers := []string{
		"git credential-osxkeychain fill",
		"git credential-manager fill",
		"git credential-wincred fill",
		"git credential-libsecret fill",
	}
	input := fmt.Sprintf("protocol=https\nhost=%s\n\n", host)
	for _, helper := range helpers {
		parts := strings.Fields(helper)
		cmd := exec.Command(parts[0], parts[1:]...)
		cmd.Stdin = strings.NewReader(input)
		out, err := cmd.CombinedOutput()
		if err == nil {
			cred := parseCredentialOutput(host, string(out))
			if cred.Found {
				return cred
			}
		}
	}
	return GitCredential{}
}

func parseCredentialOutput(host, output string) GitCredential {
	cred := GitCredential{Host: host}
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		switch key {
		case "username":
			cred.Username = val
		case "password":
			cred.Password = val
		case "protocol":
			cred.Protocol = val
		case "host":
			cred.Host = val
		}
	}
	cred.Found = cred.Password != ""
	return cred
}

// OpenURL 使用系统浏览器打开链接
func (a *App) OpenURL(url string) {
	wailsRuntime.BrowserOpenURL(a.ctx, url)
}

// ReleaseUploadRequest 发布 Release 请求参数

type ReleaseUploadRequest struct {
	Platform    string   `json:"platform"`
	Token       string   `json:"token"`
	Owner       string   `json:"owner"`
	Repo        string   `json:"repo"`
	Tag         string   `json:"tag"`
	Name        string   `json:"name"`
	Body        string   `json:"body"`
	Files       []string `json:"files"`
	Prerelease  bool     `json:"prerelease"`
	Draft       bool     `json:"draft"`
}

// ReleaseUploadResponse 发布 Release 响应

type ReleaseUploadResponse struct {
	Success bool                  `json:"success"`
	URL     string                `json:"url"`
	Message string                `json:"message"`
	Assets  []ReleaseAssetResult  `json:"assets"`
}

// ReleaseAssetResult 单个附件上传结果

type ReleaseAssetResult struct {
	Name    string `json:"name"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// SelectFiles 打开系统文件选择对话框，支持多选
func (a *App) SelectFiles() ([]string, error) {
	return wailsRuntime.OpenMultipleFilesDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要上传的 Release 附件",
	})
}

// OwnerRepo 从远程地址解析出的仓库归属信息

type OwnerRepo struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// ParseOwnerRepoFromURL 从 GitHub 远程地址解析 owner 和 repo
// 支持 HTTPS: https://github.com/owner/repo.git
// 支持 SSH:  git@github.com:owner/repo.git
func (a *App) ParseOwnerRepoFromURL(remoteURL string) OwnerRepo {
	remoteURL = strings.TrimSpace(remoteURL)
	remoteURL = strings.TrimSuffix(remoteURL, ".git")

	// SSH 格式: git@github.com:owner/repo
	if strings.Contains(remoteURL, "@") {
		if idx := strings.Index(remoteURL, ":"); idx != -1 {
			remoteURL = remoteURL[idx+1:]
		}
	} else {
		// HTTPS 格式: https://github.com/owner/repo
		if idx := strings.Index(remoteURL, "://"); idx != -1 {
			remoteURL = remoteURL[idx+3:]
		}
		// 去掉 host 部分
		if idx := strings.Index(remoteURL, "/"); idx != -1 {
			remoteURL = remoteURL[idx+1:]
		}
	}

	parts := strings.Split(strings.Trim(remoteURL, "/"), "/")
	if len(parts) >= 2 {
		return OwnerRepo{Owner: parts[0], Repo: parts[1]}
	}
	return OwnerRepo{}
}

// CreateRelease 在指定平台创建 Release 并上传附件（目前仅支持 GitHub）
func (a *App) CreateRelease(req ReleaseUploadRequest) ReleaseUploadResponse {
	switch strings.ToLower(req.Platform) {
	case "github":
		return a.createGitHubRelease(req)
	default:
		return ReleaseUploadResponse{
			Success: false,
			Message: "暂不支持的平台: " + req.Platform + "，目前仅支持 GitHub Release",
		}
	}
}

func (a *App) createGitHubRelease(req ReleaseUploadRequest) ReleaseUploadResponse {
	req.Owner = strings.TrimSpace(req.Owner)
	req.Repo = strings.TrimSpace(req.Repo)
	req.Tag = strings.TrimSpace(req.Tag)
	req.Name = strings.TrimSpace(req.Name)

	if req.Owner == "" || req.Repo == "" {
		return ReleaseUploadResponse{Success: false, Message: "owner 和 repo 不能为空"}
	}
	if req.Tag == "" {
		return ReleaseUploadResponse{Success: false, Message: "版本号（tag）不能为空"}
	}
	if strings.TrimSpace(req.Token) == "" {
		return ReleaseUploadResponse{Success: false, Message: "Token 不能为空"}
	}

	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases", req.Owner, req.Repo)
	payload := map[string]interface{}{
		"tag_name":   req.Tag,
		"name":       req.Name,
		"body":       req.Body,
		"draft":      req.Draft,
		"prerelease": req.Prerelease,
	}
	body, _ := json.Marshal(payload)

	r, _ := http.NewRequest("POST", apiURL, bytes.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+req.Token)
	r.Header.Set("Accept", "application/vnd.github+json")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return ReleaseUploadResponse{Success: false, Message: err.Error()}
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ReleaseUploadResponse{
			Success: false,
			Message: fmt.Sprintf("创建 Release 失败 [%d]: %s", resp.StatusCode, string(respBody)),
		}
	}

	var release struct {
		ID         int64  `json:"id"`
		HTMLURL    string `json:"html_url"`
		UploadURL  string `json:"upload_url"`
		TagName    string `json:"tag_name"`
	}
	if err := json.Unmarshal(respBody, &release); err != nil {
		return ReleaseUploadResponse{Success: false, Message: "解析 Release 响应失败: " + err.Error()}
	}

	result := ReleaseUploadResponse{
		Success: true,
		URL:     release.HTMLURL,
		Message: fmt.Sprintf("Release %s 创建成功", release.TagName),
	}

	// 逐个上传附件
	for _, path := range req.Files {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		asset := a.uploadGitHubReleaseAsset(release.UploadURL, path, req.Token)
		result.Assets = append(result.Assets, asset)
		if !asset.Success {
			result.Message += fmt.Sprintf("（%s 上传失败）", asset.Name)
		}
	}

	return result
}

func (a *App) uploadGitHubReleaseAsset(uploadURLTemplate, filePath, token string) ReleaseAssetResult {
	name := filepath.Base(filePath)
	result := ReleaseAssetResult{Name: name}

	file, err := os.Open(filePath)
	if err != nil {
		result.Message = "打开文件失败: " + err.Error()
		return result
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		result.Message = "获取文件信息失败: " + err.Error()
		return result
	}

	contentType := mime.TypeByExtension(filepath.Ext(name))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	uploadURL := strings.Replace(uploadURLTemplate, "{?name,label}", "?name="+url.QueryEscape(name), 1)

	r, _ := http.NewRequest("POST", uploadURL, file)
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Accept", "application/vnd.github+json")
	r.Header.Set("Content-Type", contentType)
	r.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	r.ContentLength = stat.Size()

	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		result.Message = "上传请求失败: " + err.Error()
		return result
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		result.Success = true
		result.Message = "上传成功"
	} else {
		result.Message = fmt.Sprintf("上传失败 [%d]: %s", resp.StatusCode, string(respBody))
	}
	return result
}
