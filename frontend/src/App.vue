<script setup>
import { ref, onMounted, watch, nextTick, onErrorCaptured, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  SelectFolder,
  IsGitRepo,
  RunGitCommand,
  GetGitRemotes,
  AddGitRemote,
  SetGitRemote,
  ScanSensitiveFiles,
  CreateRemoteRepo,
  DeleteRemoteRepo,
  RenameRemoteRepo,
  GetOS,
  GetRecentProjects,
  AddRecentProject,
  GetSavedToken,
  SaveToken,
  GetCommitMessages,
  AddCommitMessage,
  GetGitCredential,
  OpenURL,
  GetGitignoreTemplates,
  WriteGitignore,
  GetBranches,
  GetCurrentBranch,
  CheckoutBranch,
  PushBranch,
  DeleteBranch,
  DeleteRemoteBranch,
  FetchRemotes,
  CheckoutRemoteBranch,
  GetCommitHistory,
  GetTags,
  CreateTag,
  DeleteTag,
  PushTags,
  CheckoutTag,
  SelectFolderForClone,
  CloneRepo,
  GetRepoNameFromURL,
  CreateRelease,
  SelectFiles,
  ParseOwnerRepoFromURL
} from '../wailsjs/go/main/App'

// 当前项目路径
const projectPath = ref('')
const isGitRepo = ref(false)
const loading = ref(false)
const fetchLoading = ref(false)
const commitMessage = ref('')
const branchName = ref('')
const activeStep = ref(0)
const osType = ref('')

// 平台配置
const platform = ref('github')
const token = ref('')
const repoName = ref('')
const newRepoName = ref('')
const repoDesc = ref('')
const isPrivate = ref(false)

// 命令日志
const commandLogs = ref([])

// 安全数组包装：Go 的 nil slice 序列化为 JSON null，必须转为 []
const arr = (v) => (Array.isArray(v) ? v : [])

// 最近项目
const recentProjects = ref([])

// 提交信息历史
const commitMessages = ref([])

// .gitignore 模板
const gitignoreTemplates = ref([])
const selectedGitignore = ref('')

// 分支管理
const branches = ref([])
const localBranches = computed(() => branches.value.filter(b => !b.isRemote))
const remoteBranches = computed(() => branches.value.filter(b => b.isRemote))
const currentBranch = ref('')

// 提交历史
const commitHistory = ref([])
const historyLimit = ref(20)

// 标签管理
const tags = ref([])
const tagName = ref('')
const tagMessage = ref('')

// 克隆远程仓库
const cloneUrl = ref('')
const cloneTargetDir = ref('')
const showCloneInput = ref(false)

// Release 发布
const releaseOwner = ref('')
const releaseRepo = ref('')
const releaseTag = ref('')
const releaseName = ref('')
const releaseBody = ref('')
const releaseFiles = ref([])
const releasePrerelease = ref(false)
const releaseDraft = ref(false)
const releaseUploading = ref(false)

// 手动关联远程仓库
const remoteUrl = ref('')

const platforms = [
  { label: 'GitHub', value: 'github' },
  { label: 'Gitee', value: 'gitee' },
  { label: 'GitLab', value: 'gitlab' }
]

const menuItems = [
  { id: 'project', label: '项目' },
  { id: 'remote', label: '远程仓库' },
  { id: 'basic', label: '基础操作' },
  { id: 'branch', label: '分支' },
  { id: 'history', label: '历史' },
  { id: 'tag', label: '标签' },
  { id: 'release', label: 'Release' },
  { id: 'publish', label: '一键发布' },
  { id: 'help', label: '帮助' }
]

const activeMenu = ref('project')
const leftPanelEl = ref(null)
const scrollToCard = (id) => {
  activeMenu.value = id
  nextTick(() => {
    const el = document.getElementById('card-' + id)
    if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
  })
}

// 捕获所有子组件渲染错误，显示红色提示
onErrorCaptured((err, instance, info) => {
  addLog('error', '渲染错误', String(err) + '\n' + info)
  return false
})

onMounted(async () => {
  osType.value = await GetOS()
  await loadRecentProjects()
  await loadCommitMessages()
  gitignoreTemplates.value = arr(await GetGitignoreTemplates())
  token.value = await GetSavedToken(platform.value)
  await checkRepoStatus()
  await loadRemotes()
  await loadBranches()
  await loadCommitHistory()
  await loadTags()
})

watch(platform, async (newPlatform) => {
  token.value = await GetSavedToken(newPlatform)
})

const addLog = (type, title, content = '') => {
  commandLogs.value.push({
    id: Date.now(),
    type,
    title,
    content,
    time: new Date().toLocaleTimeString()
  })
}

const copyText = async (text) => {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制到剪贴板')
  } catch (e) {
    ElMessage.warning('复制失败，请手动复制')
  }
}

const copyCommand = (log) => {
  const text = `${log.title}\n${log.content}`
  copyText(text)
}

const clearLogs = () => {
  commandLogs.value = []
}

const chooseFolder = async () => {
  try {
    const folder = await SelectFolder()
    if (folder) {
      projectPath.value = folder
      await loadRecentProjects()
      await checkRepoStatus()
      await loadRemotes()
      await loadBranches()
      await loadCommitHistory()
      await loadTags()
      scrollToCard('project')
      addLog('info', `选择项目: ${folder}`)
    }
  } catch (e) {
    addLog('error', '选择项目失败', String(e))
  }
}

const clearProject = () => {
  projectPath.value = ''
  isGitRepo.value = false
  remotes.value = []
  branches.value = []
  commitHistory.value = []
  tags.value = []
  commitMessage.value = ''
  remoteUrl.value = ''
  addLog('info', '已退出当前项目')
}

const handleDrop = async (e) => {
  e.preventDefault()
  const items = e.dataTransfer.items
  if (items && items.length > 0) {
    const item = items[0]
    if (item.kind === 'file') {
      const entry = item.webkitGetAsEntry()
      if (entry && entry.isDirectory) {
        const file = item.getAsFile()
        const path = file.path || file.webkitRelativePath
        if (path) {
          projectPath.value = path
          await checkRepoStatus()
          await loadRemotes()
          await loadBranches()
          await loadCommitHistory()
          await loadTags()
          addLog('info', `拖拽选择项目: ${path}`)
        } else {
          ElMessage.warning('无法获取拖拽文件夹路径，请使用"选择文件夹"按钮')
        }
      } else {
        ElMessage.warning('请拖拽文件夹，而不是文件')
      }
    }
  }
}

const allowDrop = (e) => {
  e.preventDefault()
}

const checkRepoStatus = async () => {
  if (!projectPath.value) return
  isGitRepo.value = await IsGitRepo(projectPath.value)
}

const runGit = async (args, label) => {
  if (!projectPath.value) {
    ElMessage.warning('请先选择项目文件夹')
    return
  }
  loading.value = true
  try {
    const result = await RunGitCommand(projectPath.value, args)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    return result
  } finally {
    loading.value = false
  }
}

const gitInit = async () => {
  const result = await runGit(['init'], '初始化仓库')
  if (result && result.success) {
    await checkRepoStatus()
    await loadRemotes()
    await loadBranches()
    await loadCommitHistory()
    await loadTags()
  }
}
const gitStatus = () => runGit(['status'], '查看状态')
const gitAdd = () => runGit(['add', '.'], '添加所有文件')
const gitCommit = async () => {
  if (!commitMessage.value.trim()) {
    ElMessage.warning('请输入提交信息')
    return
  }
  const result = await runGit(['commit', '-m', commitMessage.value], '提交更改')
  if (result && result.success) {
    await AddCommitMessage(commitMessage.value)
    await loadCommitMessages()
    await loadCommitHistory()
  }
}
const gitPush = () => runGit(['push', 'origin', 'HEAD'], '推送代码')
const gitPull = () => runGit(['pull'], '拉取代码')
const gitBranch = async () => {
  if (!branchName.value.trim()) {
    ElMessage.warning('请输入分支名')
    return
  }
  const result = await runGit(['checkout', '-b', branchName.value], '创建并切换分支')
  if (result && result.success) {
    await loadBranches()
    await loadCommitHistory()
    branchName.value = ''
  }
}

const remotes = ref([])
const loadRemotes = async () => {
  if (!projectPath.value) {
    remotes.value = []
    return
  }
  remotes.value = arr(await GetGitRemotes(projectPath.value))
}

const scanSensitive = async () => {
  if (!projectPath.value) {
    ElMessage.warning('请先选择项目文件夹')
    return
  }
  loading.value = true
  try {
    const files = await ScanSensitiveFiles(projectPath.value)
    if (files.length > 0) {
      addLog('warning', '敏感文件扫描结果', `发现以下敏感文件:\n${files.join('\n')}\n\n建议：在发布前将这些文件加入 .gitignore 或删除。`)
      ElMessage.warning(`发现 ${files.length} 个敏感文件，请检查日志`)
    } else {
      addLog('success', '敏感文件扫描结果', '未发现明显敏感文件')
      ElMessage.success('未发现明显敏感文件')
    }
    return files
  } finally {
    loading.value = false
  }
}

const loadLocalToken = async () => {
  const hostMap = {
    github: 'github.com',
    gitee: 'gitee.com',
    gitlab: 'gitlab.com'
  }
  const host = hostMap[platform.value]
  if (!host) return
  const cred = await GetGitCredential(host)
  if (cred.found && cred.password) {
    token.value = cred.password
    await SaveToken(platform.value, token.value)
    ElMessage.success('已从本地 git 凭证读取 Token')
  }
}

const saveCurrentToken = async () => {
  await SaveToken(platform.value, token.value)
  ElMessage.success('Token 已保存')
}

const createRemoteRepo = async () => {
  if (!token.value.trim()) {
    ElMessage.warning('请输入平台 Token')
    return
  }
  if (!repoName.value.trim()) {
    ElMessage.warning('请输入仓库名称')
    return
  }
  loading.value = true
  try {
    const result = await CreateRemoteRepo({
      platform: platform.value,
      token: token.value,
      name: repoName.value,
      description: repoDesc.value,
      private: isPrivate.value
    })
    if (result.success) {
      addLog('success', '创建远程仓库成功', `${result.message}\nHTTPS: ${result.url}\nSSH: ${result.ssh_url}`)
      ElMessage.success(result.message)
      return result
    } else {
      addLog('error', '创建远程仓库失败', result.message)
      ElMessage.error(result.message)
      return null
    }
  } finally {
    loading.value = false
  }
}

const deleteRemoteRepo = async () => {
  if (!token.value.trim()) {
    ElMessage.warning('请输入平台 Token')
    return
  }
  if (!repoName.value.trim()) {
    ElMessage.warning('请输入仓库名称')
    return
  }
  try {
    await ElMessageBox.confirm(
      `确定要永久删除 ${platform.value} 上的仓库 "${repoName.value}" 吗？\n此操作不可恢复，本地文件不会被删除。`,
      '删除远程仓库',
      {
        confirmButtonText: '确认删除',
        cancelButtonText: '取消',
        type: 'warning',
        confirmButtonClass: 'el-button--danger'
      }
    )
  } catch {
    return
  }

  loading.value = true
  try {
    const result = await DeleteRemoteRepo({
      platform: platform.value,
      token: token.value,
      owner: '',
      repo: repoName.value
    })
    if (result.success) {
      addLog('success', '删除远程仓库成功', result.message)
      ElMessage.success(result.message)
      await loadRemotes()
    } else {
      addLog('error', '删除远程仓库失败', result.message)
      ElMessage.error(result.message)
    }
  } finally {
    loading.value = false
  }
}

const renameRemoteRepo = async () => {
  if (!token.value.trim()) {
    ElMessage.warning('请输入平台 Token')
    return
  }
  if (!repoName.value.trim()) {
    ElMessage.warning('请输入当前仓库名称')
    return
  }
  if (!newRepoName.value.trim()) {
    ElMessage.warning('请输入新仓库名称')
    return
  }
  if (newRepoName.value.trim() === repoName.value.trim()) {
    ElMessage.warning('新仓库名与当前仓库名相同')
    return
  }

  loading.value = true
  try {
    const result = await RenameRemoteRepo({
      platform: platform.value,
      token: token.value,
      owner: '',
      repo: repoName.value,
      new_name: newRepoName.value
    })
    if (result.success) {
      addLog('success', '远程仓库改名成功', result.message)
      ElMessage.success(result.message)
      repoName.value = newRepoName.value
      newRepoName.value = ''
      await loadRemotes()
    } else {
      addLog('error', '远程仓库改名失败', result.message)
      ElMessage.error(result.message)
    }
  } finally {
    loading.value = false
  }
}

const bindRemoteUrl = async () => {
  if (!projectPath.value) {
    ElMessage.warning('请先选择本地项目')
    return
  }
  if (!remoteUrl.value.trim()) {
    ElMessage.warning('请输入远程仓库地址')
    return
  }
  loading.value = true
  try {
    await loadRemotes()
    let result
    if (remotes.value.some(r => r.startsWith('origin '))) {
      result = await SetGitRemote(projectPath.value, 'origin', remoteUrl.value.trim())
    } else {
      result = await AddGitRemote(projectPath.value, 'origin', remoteUrl.value.trim())
    }
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadRemotes()
      ElMessage.success('远程仓库关联成功')
    }
  } finally {
    loading.value = false
  }
}

const selectCloneDir = async () => {
  const dir = await SelectFolderForClone()
  if (dir) {
    cloneTargetDir.value = dir
    if (cloneUrl.value) {
      const repoName = await GetRepoNameFromURL(cloneUrl.value)
      if (repoName) {
        cloneTargetDir.value = dir + '/' + repoName
      }
    }
  }
}

const updateCloneTarget = async () => {
  if (!cloneUrl.value || !cloneTargetDir.value) return
  const repoName = await GetRepoNameFromURL(cloneUrl.value)
  if (repoName && cloneTargetDir.value.endsWith('/' + repoName)) return
  try {
    const parts = cloneTargetDir.value.split('/')
    const lastPart = parts[parts.length - 1]
    if (lastPart !== repoName) {
      cloneTargetDir.value = cloneTargetDir.value.replace(/\/$/, '') + '/' + repoName
    }
  } catch (e) {}
}

const cloneRepo = async () => {
  let url = cloneUrl.value.trim()
  if (!url) {
    ElMessage.warning('请输入远程仓库地址')
    return
  }
  // 清理粘贴的 git clone 命令：去掉反引号、去掉 "git clone " 前缀
  url = url.replace(/`/g, '').trim()
  url = url.replace(/^git\s+clone\s+/i, '').trim()
  if (!cloneTargetDir.value.trim()) {
    ElMessage.warning('请选择克隆存放目录')
    return
  }
  loading.value = true
  try {
    const result = await CloneRepo(url, cloneTargetDir.value.trim())
    addLog(result.success ? 'success' : 'error', 'git clone ' + url, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      projectPath.value = cloneTargetDir.value.trim()
      await AddRecentProject(projectPath.value)
      await loadRecentProjects()
      await checkRepoStatus()
      await loadRemotes()
      await loadBranches()
      await loadCommitHistory()
      await loadTags()
      showCloneInput.value = false
      ElMessage.success('克隆成功，已自动打开项目')
    }
  } finally {
    loading.value = false
  }
}

const selectRecentProject = async (path) => {
  try {
    projectPath.value = path
    await AddRecentProject(path)
    await loadRecentProjects()
    await checkRepoStatus()
    await loadRemotes()
    await loadBranches()
    await loadCommitHistory()
    await loadTags()
    scrollToCard('project')
    addLog('info', `加载最近项目: ${path}`)
  } catch (e) {
    addLog('error', '加载项目失败', String(e))
  }
}

const loadBranches = async () => {
  if (!projectPath.value || !isGitRepo.value) {
    branches.value = []
    currentBranch.value = ''
    return
  }
  branches.value = arr(await GetBranches(projectPath.value))
  currentBranch.value = await GetCurrentBranch(projectPath.value)
}

const checkoutBranch = async (branchName) => {
  if (!projectPath.value) return
  loading.value = true
  try {
    const result = await CheckoutBranch(projectPath.value, branchName)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadBranches()
      ElMessage.success(`已切换到分支: ${branchName}`)
    }
  } finally {
    loading.value = false
  }
}

const pushBranch = async (branchName) => {
  if (!projectPath.value) return
  loading.value = true
  try {
    const result = await PushBranch(projectPath.value, branchName)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadBranches()
      ElMessage.success(`已推送分支: ${branchName}`)
    }
  } finally {
    loading.value = false
  }
}

const deleteBranch = async (branchName) => {
  if (!projectPath.value) return
  if (branchName === currentBranch.value) {
    ElMessage.warning('不能删除当前所在分支')
    return
  }
  loading.value = true
  try {
    const result = await DeleteBranch(projectPath.value, branchName, false)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadBranches()
      ElMessage.success(`已删除分支: ${branchName}`)
    }
  } finally {
    loading.value = false
  }
}

const deleteRemoteBranchFunc = async (branchName) => {
  if (!projectPath.value) return
  loading.value = true
  try {
    const result = await DeleteRemoteBranch(projectPath.value, branchName)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadBranches()
      ElMessage.success(`已删除远程分支: ${branchName}`)
    }
  } finally {
    loading.value = false
  }
}

const gitFetch = async () => {
  if (!projectPath.value) return
  fetchLoading.value = true
  try {
    const result = await FetchRemotes(projectPath.value)
    addLog(result.success ? 'success' : 'info', 'git fetch --all', result.output || '完成')
    await loadBranches()
  } finally {
    fetchLoading.value = false
  }
}

const checkoutRemoteBranchFunc = async (branchName) => {
  if (!projectPath.value) return
  loading.value = true
  try {
    const result = await CheckoutRemoteBranch(projectPath.value, branchName)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadBranches()
      ElMessage.success(`已检出远程分支: ${branchName}`)
    }
  } finally {
    loading.value = false
  }
}

const loadCommitHistory = async () => {
  if (!projectPath.value || !isGitRepo.value) {
    commitHistory.value = []
    return
  }
  commitHistory.value = arr(await GetCommitHistory(projectPath.value, historyLimit.value))
}

const loadTags = async () => {
  if (!projectPath.value || !isGitRepo.value) {
    tags.value = []
    return
  }
  tags.value = arr(await GetTags(projectPath.value))
}

const createTag = async () => {
  if (!projectPath.value) {
    ElMessage.warning('请先选择项目文件夹')
    return
  }
  if (!tagName.value.trim()) {
    ElMessage.warning('请输入标签名')
    return
  }
  loading.value = true
  try {
    const result = await CreateTag(projectPath.value, tagName.value.trim(), tagMessage.value.trim())
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadTags()
      tagName.value = ''
      tagMessage.value = ''
      ElMessage.success('标签创建成功')
    }
  } finally {
    loading.value = false
  }
}

const deleteTag = async (name) => {
  if (!projectPath.value) return
  loading.value = true
  try {
    const result = await DeleteTag(projectPath.value, name)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadTags()
      ElMessage.success(`已删除标签: ${name}`)
    }
  } finally {
    loading.value = false
  }
}

const pushTags = async () => {
  if (!projectPath.value) {
    ElMessage.warning('请先选择项目文件夹')
    return
  }
  loading.value = true
  try {
    const result = await PushTags(projectPath.value)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      ElMessage.success('标签已推送到远程')
    }
  } finally {
    loading.value = false
  }
}

const detectReleaseOwnerRepo = async () => {
  if (!projectPath.value || remotes.value.length === 0) {
    ElMessage.warning('请先选择项目并确保已关联远程仓库')
    return
  }
  const origin = remotes.value.find(r => r.startsWith('origin '))
  if (!origin) {
    ElMessage.warning('未找到 origin 远程地址')
    return
  }
  const url = origin.split(' ')[1] || ''
  const result = await ParseOwnerRepoFromURL(url)
  if (result && result.owner && result.repo) {
    releaseOwner.value = result.owner
    releaseRepo.value = result.repo
    ElMessage.success(`已解析: ${result.owner}/${result.repo}`)
  } else {
    ElMessage.warning('无法从远程地址解析 owner/repo')
  }
}

const selectReleaseFiles = async () => {
  const files = await SelectFiles()
  if (files && files.length > 0) {
    releaseFiles.value = [...releaseFiles.value, ...files]
  }
}

const removeReleaseFile = (index) => {
  releaseFiles.value.splice(index, 1)
}

const createRelease = async () => {
  if (platform.value !== 'github') {
    ElMessage.warning('当前仅支持 GitHub Release')
    return
  }
  if (!token.value.trim()) {
    ElMessage.warning('请输入 GitHub Token')
    return
  }
  if (!releaseOwner.value.trim() || !releaseRepo.value.trim()) {
    ElMessage.warning('请输入 owner 和 repo')
    return
  }
  if (!releaseTag.value.trim()) {
    ElMessage.warning('请输入版本号（tag）')
    return
  }
  if (releaseFiles.value.length === 0) {
    ElMessage.warning('请至少选择一个要上传的文件')
    return
  }

  releaseUploading.value = true
  try {
    addLog('info', '创建 GitHub Release', `仓库: ${releaseOwner.value}/${releaseRepo.value}\n版本: ${releaseTag.value}`)
    const result = await CreateRelease({
      platform: platform.value,
      token: token.value,
      owner: releaseOwner.value.trim(),
      repo: releaseRepo.value.trim(),
      tag: releaseTag.value.trim(),
      name: releaseName.value.trim(),
      body: releaseBody.value.trim(),
      files: releaseFiles.value,
      prerelease: releasePrerelease.value,
      draft: releaseDraft.value
    })

    const assetSummary = result.assets && result.assets.length > 0
      ? result.assets.map(a => `${a.name}: ${a.success ? '成功' : '失败'}${a.success ? '' : ' (' + a.message + ')'}`).join('\n')
      : '无附件'

    if (result.success) {
      addLog('success', 'Release 创建成功', `${result.message}\n地址: ${result.url}\n\n附件上传情况:\n${assetSummary}`)
      ElMessage.success(result.message)
      if (result.url) {
        openUrl(result.url)
      }
    } else {
      addLog('error', 'Release 创建失败', result.message)
      ElMessage.error(result.message)
    }
  } finally {
    releaseUploading.value = false
  }
}

const checkoutTag = async (name) => {
  if (!projectPath.value) return
  loading.value = true
  try {
    const result = await CheckoutTag(projectPath.value, name)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      await loadBranches()
      await loadCommitHistory()
      ElMessage.success(`已切换到标签: ${name}`)
    }
  } finally {
    loading.value = false
  }
}

const writeGitignore = async () => {
  if (!projectPath.value) {
    ElMessage.warning('请先选择项目文件夹')
    return
  }
  if (!selectedGitignore.value) {
    ElMessage.warning('请选择 .gitignore 模板')
    return
  }
  loading.value = true
  try {
    const result = await WriteGitignore(projectPath.value, selectedGitignore.value)
    addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
    if (result.success) {
      ElMessage.success('.gitignore 已生成')
    }
  } finally {
    loading.value = false
  }
}

const oneClickPublish = async () => {
  if (!projectPath.value) {
    ElMessage.warning('请先选择项目文件夹')
    return
  }
  if (!commitMessage.value.trim()) {
    ElMessage.warning('请输入提交信息')
    return
  }
  if (!token.value.trim() || !repoName.value.trim()) {
    ElMessage.warning('请填写平台 Token 和仓库名称')
    return
  }

  loading.value = true
  activeStep.value = 0
  try {
    await checkRepoStatus()
    if (!isGitRepo.value) {
      const initRes = await RunGitCommand(projectPath.value, ['init'])
      addLog(initRes.success ? 'success' : 'error', initRes.command, initRes.output)
      if (!initRes.success) return
    }
    activeStep.value = 1

    await scanSensitive()
    activeStep.value = 2

    const repoResult = await createRemoteRepo()
    if (!repoResult || !repoResult.success) return
    activeStep.value = 3

    await bindRemote(repoResult.ssh_url || repoResult.url)
    activeStep.value = 4

    const addRes = await RunGitCommand(projectPath.value, ['add', '.'])
    addLog(addRes.success ? 'success' : 'error', addRes.command, addRes.output)
    if (!addRes.success) return

    const commitRes = await RunGitCommand(projectPath.value, ['commit', '-m', commitMessage.value])
    addLog(commitRes.success ? 'success' : 'error', commitRes.command, commitRes.output)
    if (!commitRes.success && !commitRes.output.includes('nothing to commit')) return

    const pushRes = await RunGitCommand(projectPath.value, ['push', '-u', 'origin', 'HEAD'])
    addLog(pushRes.success ? 'success' : 'error', pushRes.command, pushRes.output)
    if (pushRes.success) {
      activeStep.value = 5
      await loadCommitHistory()
      await loadBranches()
      await loadTags()
      ElMessage.success('一键发布成功！')
    }
  } finally {
    loading.value = false
  }
}

const bindRemote = async (url) => {
  if (!url) return
  await loadRemotes()
  let result
  if (remotes.value.some(r => r.startsWith('origin '))) {
    result = await SetGitRemote(projectPath.value, 'origin', url)
  } else {
    result = await AddGitRemote(projectPath.value, 'origin', url)
  }
  addLog(result.success ? 'success' : 'error', result.command, result.output + (result.error ? `\n[错误]: ${result.error}` : ''))
  await loadRemotes()
}

const publishSteps = [
  '检查/初始化本地仓库',
  '扫描敏感文件',
  '创建远程仓库',
  '绑定远程地址',
  '添加并提交代码',
  '推送完成'
]

const activeHelp = ref(['token'])

const openUrl = (url) => {
  OpenURL(url)
}

const loadRecentProjects = async () => {
  recentProjects.value = arr(await GetRecentProjects())
}

const loadCommitMessages = async () => {
  commitMessages.value = arr(await GetCommitMessages())
}
</script>

<template>
  <div class="app-container">
    <!-- 顶部 -->
    <el-header class="app-header">
      <div class="header-left">
        <span class="app-title">Git 快捷工具 <span style="font-size:10px;color:#f56c6c;">[v18]</span></span>
        <el-button @click="chooseFolder" type="primary" size="small">打开项目</el-button>
      </div>
      <div class="header-center">
        <span v-if="projectPath">{{ projectPath }}</span>
        <span v-else>未选择项目</span>
      </div>
      <div class="header-right">
        <el-button @click="openUrl('https://github.com/settings/tokens/new')" size="small">GitHub Token</el-button>
        <el-button @click="openUrl('https://gitee.com/profile/personal_access_tokens/new')" size="small">Gitee Token</el-button>
      </div>
    </el-header>

    <!-- 主体 -->
    <div class="main-content">
      <!-- 左侧导航菜单 -->
      <div class="sidebar">
        <div
          v-for="item in menuItems"
          :key="item.id"
          class="sidebar-item"
          :class="{ active: activeMenu === item.id }"
          @click="scrollToCard(item.id)"
        >
          {{ item.label }}
        </div>
      </div>

      <!-- 左侧操作区 -->
      <div ref="leftPanelEl" class="left-panel">

        <!-- 项目选择 -->
        <div id="card-project"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header">
              <span>第一步：选择项目</span>
              <el-tag v-if="projectPath" :type="isGitRepo ? 'success' : 'warning'" size="small">
                {{ isGitRepo ? '已初始化 Git' : '未初始化 Git' }}
              </el-tag>
            </div>
          </template>

          <div v-if="!projectPath" class="entry-grid">
            <div class="entry-box" @click="chooseFolder" @drop="handleDrop" @dragover="allowDrop">
              <div class="entry-icon">📁</div>
              <div class="entry-title">选择本地项目</div>
              <div class="entry-desc">点击或拖拽文件夹</div>
            </div>
            <div class="entry-box" @click="showCloneInput = true">
              <div class="entry-icon">⬇️</div>
              <div class="entry-title">从远程克隆</div>
              <div class="entry-desc">输入仓库地址 clone</div>
            </div>
          </div>

          <div v-else class="project-info">
            <div class="project-path">{{ projectPath }}</div>
            <div class="project-tags">
              <el-tag :type="isGitRepo ? 'success' : 'warning'" size="small">{{ isGitRepo ? '已初始化 Git' : '未初始化 Git' }}</el-tag>
              <el-tag :type="remotes.length > 0 ? 'success' : 'info'" size="small">{{ remotes.length > 0 ? '已关联远程' : '未关联远程' }}</el-tag>
            </div>
            <div class="project-actions">
              <el-button @click="chooseFolder" size="small">切换项目</el-button>
              <el-button v-if="!isGitRepo" @click="gitInit" :loading="loading" type="danger" size="small">初始化 Git</el-button>
              <el-button @click="clearProject" size="small" type="danger" plain>退出项目</el-button>
            </div>
          </div>

          <div v-if="!projectPath && showCloneInput" class="clone-form">
            <div class="form-title">从远程克隆</div>
            <el-input v-model="cloneUrl" placeholder="远程仓库地址" size="small" @blur="updateCloneTarget" />
            <div class="form-row">
              <el-input v-model="cloneTargetDir" placeholder="本地存放路径" size="small" />
              <el-button @click="selectCloneDir" size="small">选择目录</el-button>
            </div>
            <el-button @click="cloneRepo" :loading="loading" type="success" size="small" style="width: 100%">一键克隆</el-button>
            <el-button @click="showCloneInput = false" link size="small">取消</el-button>
          </div>

          <div v-if="recentProjects.length > 0 && !projectPath" class="recent-box">
            <span class="recent-label">最近打开：</span>
            <el-select placeholder="选择最近项目" size="small" style="flex: 1" @change="selectRecentProject">
              <el-option v-for="path in recentProjects" :key="path" :label="path" :value="path" />
            </el-select>
          </div>
        </el-card></div>

        <!-- 远程仓库 -->
        <div id="card-remote"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header">
              <span>远程仓库</span>
              <el-button @click="loadRemotes" :loading="loading" link size="small">刷新</el-button>
            </div>
          </template>

          <div class="status-box">
            <div class="status-title">当前关联状态</div>
            <div v-if="!projectPath" class="status-empty">请先选择本地项目</div>
            <div v-else-if="!isGitRepo" class="status-warning">当前项目未初始化 Git</div>
            <div v-else-if="remotes.length === 0" class="status-empty">未关联远程仓库</div>
            <div v-else class="status-list">
              <div v-for="(remote, idx) in remotes" :key="idx" class="status-item">{{ remote }}</div>
            </div>
          </div>

          <div class="section-block">
            <div class="section-title">关联已有远程仓库</div>
            <div class="form-row">
              <el-input v-model="remoteUrl" placeholder="例如 https://github.com/用户名/仓库名.git" size="small" style="flex: 1" :disabled="!projectPath" />
              <el-button @click="bindRemoteUrl" :loading="loading" :disabled="!projectPath" type="primary" size="small">关联</el-button>
            </div>
          </div>

          <div class="section-block">
            <div class="section-title">创建新的远程仓库</div>
            <div class="form-row">
              <span class="input-label">平台</span>
              <el-radio-group v-model="platform" size="small">
                <el-radio-button v-for="p in platforms" :key="p.value" :label="p.value">{{ p.label }}</el-radio-button>
              </el-radio-group>
            </div>
            <div class="form-row">
              <span class="input-label">Token</span>
              <div class="form-row" style="flex: 1; margin: 0">
                <el-input v-model="token" placeholder="平台 Token" size="small" show-password style="flex: 1" />
                <el-button @click="loadLocalToken" size="small">本地读取</el-button>
                <el-button @click="saveCurrentToken" size="small">保存</el-button>
              </div>
            </div>
            <div class="form-row">
              <span class="input-label">仓库名</span>
              <el-input v-model="repoName" placeholder="仓库名称" size="small" style="flex: 1" />
            </div>
            <div class="form-row">
              <span class="input-label">描述</span>
              <el-input v-model="repoDesc" placeholder="仓库描述" size="small" style="flex: 1" />
            </div>
            <div class="form-row">
              <el-checkbox v-model="isPrivate" size="small">私有仓库</el-checkbox>
            </div>
            <el-button @click="createRemoteRepo" :loading="loading" type="success" size="small" style="width: 100%">创建远程仓库</el-button>
            <el-button @click="deleteRemoteRepo" :loading="loading" type="danger" size="small" style="width: 100%; margin-top: 8px" plain>删除远程仓库</el-button>
          </div>

          <div class="section-block">
            <div class="section-title">重命名远程仓库</div>
            <div class="form-row">
              <span class="input-label">当前名</span>
              <el-input v-model="repoName" placeholder="当前仓库名" size="small" style="flex: 1" />
            </div>
            <div class="form-row">
              <span class="input-label">新名字</span>
              <el-input v-model="newRepoName" placeholder="新仓库名" size="small" style="flex: 1" @keyup.enter="renameRemoteRepo" />
            </div>
            <el-button @click="renameRemoteRepo" :loading="loading" type="warning" size="small" style="width: 100%">改名</el-button>
            <div style="margin-top: 6px; font-size: 12px; color: #909399">提示：改名后远程 URL 会变，请重新关联 origin。</div>
          </div>
        </el-card></div>

        <!-- 基础操作 -->
        <div id="card-basic"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header"><span>基础 Git 操作</span></div>
          </template>
          <div v-if="projectPath && !isGitRepo" class="init-notice">
            <span>当前项目未初始化 Git</span>
            <el-button @click="gitInit" :loading="loading" type="danger" size="small">立即初始化</el-button>
          </div>
          <div v-if="projectPath && isGitRepo" class="action-row" style="flex-wrap:wrap">
            <el-button @click="gitStatus" :loading="loading" size="small">查看状态</el-button>
            <el-button @click="gitAdd" :loading="loading" size="small" type="warning">git add .</el-button>
            <el-button @click="gitPull" :loading="loading" size="small">拉取</el-button>
            <el-button @click="gitPush" :loading="loading" size="small" type="success">推送</el-button>
          </div>
          <div v-if="projectPath && isGitRepo" style="margin-top:10px">
            <div class="section-title">提交更改</div>
            <div style="display:flex;align-items:center;gap:6px;margin-bottom:6px">
              <el-input v-model="commitMessage" placeholder="输入提交信息，如: fix: 修复登录bug" size="small" style="flex:1" @keyup.enter="gitCommit" />
              <el-button @click="gitCommit" :loading="loading" type="primary" size="small">提交</el-button>
            </div>
            <div v-if="commitMessages.length > 0" style="display:flex;flex-wrap:wrap;gap:4px">
              <el-tag v-for="msg in commitMessages.slice(0,6)" :key="msg" size="small" style="cursor:pointer" @click="commitMessage = msg" type="info">{{ msg }}</el-tag>
            </div>
          </div>
          <div v-if="projectPath && isGitRepo" class="section-block">
            <div class="section-title">其他工具</div>
            <div class="action-row">
              <el-button @click="scanSensitive" :loading="loading" type="warning" size="small">扫描敏感文件</el-button>
              <el-button @click="loadRemotes" :loading="loading" size="small">刷新远程地址</el-button>
            </div>
            <div class="action-row">
              <el-select v-model="selectedGitignore" placeholder="选择 .gitignore 模板" size="small" style="width: 180px">
                <el-option v-for="t in gitignoreTemplates" :key="t" :label="t" :value="t" />
              </el-select>
              <el-button @click="writeGitignore" :loading="loading" type="info" size="small">生成 .gitignore</el-button>
            </div>
          </div>
          <div v-if="remotes.length > 0" class="remote-list">
            <div class="remote-list-title">远程仓库：</div>
            <div v-for="(remote, idx) in remotes" :key="idx" class="remote-list-item">{{ remote }}</div>
          </div>
        </el-card></div>

        <!-- 分支管理 -->
        <div id="card-branch"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header">
              <span>分支管理</span>
              <div>
                <el-tag v-if="currentBranch" type="success" size="small" style="margin-right:6px">{{ currentBranch }}</el-tag>
                <el-button @click="loadBranches()" :loading="loading" size="small" circle title="刷新分支">↻</el-button>
              </div>
            </div>
          </template>
          <div class="action-row">
            <el-input v-model="branchName" placeholder="分支名 (需先有 commit)" size="small" style="width: 160px" @keyup.enter="gitBranch" />
            <el-button @click="gitBranch" :loading="loading" type="primary" size="small">创建+切换</el-button>
          </div>
          <!-- 快速切换下拉 -->
          <div v-if="localBranches.length > 1" class="action-row">
            <el-select v-model="currentBranch" placeholder="选择分支快速切换" size="small" style="flex:1" @change="checkoutBranch" :disabled="loading">
              <el-option v-for="b in localBranches" :key="b.name" :label="b.name" :value="b.name">
                <span>{{ b.name }}</span>
                <span v-if="b.remote" style="color:#909399;font-size:11px;margin-left:6px">← {{ b.remote }}</span>
              </el-option>
            </el-select>
          </div>
          <!-- 本地分支 -->
          <div class="section-title">本地分支 ({{ localBranches.length }})</div>
          <div v-if="localBranches.length > 0" class="list-box">
            <div v-for="branch in localBranches" :key="branch.name" class="list-item">
              <span>
                <span v-if="branch.current" style="color:#67c23a">● </span>
                {{ branch.name }}
                <span v-if="branch.remote" class="list-item-meta">← {{ branch.remote }}</span>
                <span v-else style="color:#e6a23c;font-size:11px;margin-left:4px" title="未推送到远程">未推送</span>
              </span>
              <span>
                <el-button v-if="!branch.remote && remotes.length > 0" @click="pushBranch(branch.name)" :loading="loading" link size="small" type="success">推送</el-button>
                <el-button v-if="!branch.current" @click="checkoutBranch(branch.name)" :loading="loading" link size="small" type="primary">切换</el-button>
                <el-button v-if="!branch.current" @click="deleteBranch(branch.name)" :loading="loading" link size="small" type="danger">删</el-button>
              </span>
            </div>
          </div>
          <div v-else class="status-empty">无本地分支（需先有 commit）</div>
          <!-- 远程分支 -->
          <div class="section-block">
            <div style="display:flex;align-items:center;justify-content:space-between">
              <div class="section-title">远程分支 ({{ remoteBranches.length }})</div>
              <el-button v-if="remotes.length > 0" @click="gitFetch" :loading="fetchLoading" size="small">获取远程</el-button>
            </div>
            <div v-if="remoteBranches.length > 0" class="list-box">
              <div v-for="branch in remoteBranches" :key="branch.name" class="list-item">
                <span style="color:#909399">{{ branch.name }}</span>
                <span>
                  <el-button @click="checkoutRemoteBranchFunc(branch.name)" :loading="loading" link size="small" type="primary">检出</el-button>
                  <el-button @click="deleteRemoteBranchFunc(branch.name)" :loading="loading" link size="small" type="danger">删</el-button>
                </span>
              </div>
            </div>
            <div v-else class="status-empty">无远程分支（点击「获取远程」同步）</div>
          </div>
        </el-card></div>

        <!-- 提交历史 -->
        <div id="card-history"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header">
              <span>提交历史</span>
              <div>
                <el-input-number v-model="historyLimit" :min="5" :max="100" :step="5" size="small" style="width: 90px" @change="loadCommitHistory" />
                <el-button @click="loadCommitHistory" :loading="loading" link size="small" style="margin-left: 8px">刷新</el-button>
              </div>
            </div>
          </template>
          <div v-if="commitHistory.length > 0" class="commit-list">
            <div v-for="commit in commitHistory" :key="commit.hash" class="commit-item">
              <span class="commit-hash" @click="copyText(commit.hash)">{{ commit.short }}</span>
              <span class="commit-message">{{ commit.message }}</span>
              <span class="commit-meta">{{ commit.author }} {{ commit.date }}</span>
            </div>
          </div>
          <div v-else class="status-empty">暂无提交记录</div>
        </el-card></div>

        <!-- 标签管理 -->
        <div id="card-tag"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header">
              <span>标签管理</span>
              <el-button @click="pushTags" :loading="loading" type="success" link size="small" style="margin-right: 8px">推送全部标签</el-button>
              <el-button @click="loadTags" :loading="loading" link size="small">刷新</el-button>
            </div>
          </template>
          <div class="action-row">
            <el-input v-model="tagName" placeholder="标签名，例如 v1.0.0" size="small" style="width: 150px" />
            <el-input v-model="tagMessage" placeholder="附注信息（可选）" size="small" style="width: 180px; margin-left: 8px" />
            <el-button @click="createTag" :loading="loading" type="primary" size="small" style="margin-left: 8px">创建</el-button>
          </div>
          <div v-if="tags.length > 0" class="list-box">
            <div v-for="tag in tags" :key="tag.name" class="list-item">
              <span>
                {{ tag.name }}
                <span v-if="tag.message" class="list-item-meta">{{ tag.message }}</span>
              </span>
              <span>
                <el-button @click="checkoutTag(tag.name)" :loading="loading" link size="small" type="primary">切换</el-button>
                <el-button @click="deleteTag(tag.name)" :loading="loading" link size="small" type="danger">删除</el-button>
              </span>
            </div>
          </div>
          <div v-else class="status-empty">暂无标签</div>
        </el-card></div>

        <!-- Release 发布 -->
        <div id="card-release"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header">
              <span>发布 Release（GitHub）</span>
              <el-tag type="warning" size="small">当前仅支持 GitHub</el-tag>
            </div>
          </template>

          <div class="publish-desc" style="margin-bottom: 10px">将 build/bin 等构建产物上传到 GitHub Release，方便用户直接下载。</div>

          <div class="section-block" style="border-top:none; padding-top:0">
            <div class="form-row">
              <span class="input-label">Owner</span>
              <el-input v-model="releaseOwner" placeholder="例如 ychech" size="small" style="flex: 1" />
            </div>
            <div class="form-row">
              <span class="input-label">Repo</span>
              <el-input v-model="releaseRepo" placeholder="例如 git-quick-tool" size="small" style="flex: 1" />
              <el-button @click="detectReleaseOwnerRepo" :disabled="!projectPath || remotes.length === 0" size="small">从远程解析</el-button>
            </div>
            <div class="form-row">
              <span class="input-label">版本</span>
              <el-input v-model="releaseTag" placeholder="例如 v1.0.0" size="small" style="flex: 1" />
            </div>
            <div class="form-row">
              <span class="input-label">标题</span>
              <el-input v-model="releaseName" placeholder="Release 标题（可选，默认用版本号）" size="small" style="flex: 1" />
            </div>
            <div class="form-row" style="align-items: flex-start">
              <span class="input-label" style="margin-top: 4px">说明</span>
              <el-input v-model="releaseBody" type="textarea" :rows="3" placeholder="更新说明，支持多行" size="small" style="flex: 1" />
            </div>
            <div class="form-row">
              <el-checkbox v-model="releasePrerelease" size="small">预发布版本</el-checkbox>
              <el-checkbox v-model="releaseDraft" size="small">存为草稿</el-checkbox>
            </div>
          </div>

          <div class="section-block">
            <div class="section-title">上传附件</div>
            <div class="form-row">
              <el-button @click="selectReleaseFiles" size="small">选择文件</el-button>
              <span style="font-size: 12px; color: #909399">支持多选，通常选择 build/bin/ 下的文件</span>
            </div>
            <div v-if="releaseFiles.length > 0" class="list-box">
              <div v-for="(file, idx) in releaseFiles" :key="file + idx" class="list-item">
                <span style="font-size: 12px; word-break: break-all">{{ file }}</span>
                <el-button @click="removeReleaseFile(idx)" link size="small" type="danger">移除</el-button>
              </div>
            </div>
            <div v-else class="status-empty">尚未选择文件</div>
          </div>

          <el-button @click="createRelease" :loading="releaseUploading" type="danger" size="small" style="width: 100%; margin-top: 12px">创建并上传 Release</el-button>
          <div style="margin-top: 6px; font-size: 12px; color: #909399">提示：使用上方“远程仓库”卡片中的平台 Token，且仅支持 GitHub。</div>
        </el-card></div>

        <!-- 一键发布 -->
        <div id="card-publish"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header"><span>一键发布</span></div>
          </template>
          <div class="publish-desc">自动完成：初始化 → 扫描敏感文件 → 创建远程仓库 → 关联 → 提交 → 推送</div>
          <div class="publish-desc" style="color: #909399; font-size: 12px">配置使用上方"远程仓库"卡片中的平台、Token、仓库名</div>
          <el-steps :active="activeStep" finish-status="success" size="small" style="margin-top: 12px">
            <el-step v-for="(step, idx) in publishSteps" :key="idx" :title="step" />
          </el-steps>
          <el-button @click="oneClickPublish" :loading="loading" type="danger" size="small" style="width: 100%; margin-top: 12px">一键发布</el-button>
        </el-card></div>

        <!-- 帮助手册 -->
        <div id="card-help"><el-card class="panel-card" shadow="never">
          <template #header>
            <div class="card-header"><span>帮助手册</span></div>
          </template>
          <el-collapse v-model="activeHelp">
            <el-collapse-item title="如何获取 Token" name="token">
              <div class="help-text">
                <p><strong>GitHub：</strong></p>
                <ol>
                  <li>头像 → Settings → Developer settings → Personal access tokens → Tokens (classic)</li>
                  <li>Generate new token，勾选 <code>repo</code> 权限；如需删除仓库，还要勾选 <code>delete_repo</code></li>
                  <li>复制 token 到"远程仓库"卡片的 Token 输入框</li>
                </ol>
                <p><strong>Gitee：</strong></p>
                <ol>
                  <li>头像 → 设置 → 私人令牌 → 生成新令牌</li>
                  <li>选择 projects 权限，复制 token</li>
                </ol>
                <p><strong>GitLab：</strong></p>
                <ol>
                  <li>头像 → Edit profile → Access Tokens</li>
                  <li>勾选 api 和 write_repository，创建 token</li>
                </ol>
              </div>
            </el-collapse-item>
            <el-collapse-item title="快速开始" name="quickstart">
              <div class="help-text">
                <ol>
                  <li>选择本地项目或克隆远程仓库</li>
                  <li>在"远程仓库"卡片关联已有仓库，或创建新仓库</li>
                  <li>使用"基础 Git 操作"进行 add / commit / push</li>
                  <li>或使用"一键发布"自动完成全流程</li>
                </ol>
              </div>
            </el-collapse-item>
            <el-collapse-item title="一键发布说明" name="publish">
              <div class="help-text">
                <p><strong>作用：</strong>把本地项目一次性发布到远程平台（GitHub / Gitee / GitLab），自动完成以下 6 步：</p>
                <ol>
                  <li>检查本地是否已初始化 Git，未初始化则执行 <code>git init</code></li>
                  <li>扫描敏感文件（.env、密钥、证书等）</li>
                  <li>在指定平台创建远程仓库</li>
                  <li>将远程仓库地址关联为 <code>origin</code></li>
                  <li>执行 <code>git add .</code> 和 <code>git commit -m "提交信息"</code></li>
                  <li>执行 <code>git push -u origin HEAD</code></li>
                </ol>
                <p><strong>前置条件：</strong></p>
                <ul>
                  <li>已选择本地项目文件夹</li>
                  <li>已填写"提交信息"</li>
                  <li>已选择平台并填写有效 Token</li>
                  <li>已填写"仓库名称"（描述可选）</li>
                </ul>
                <p><strong>注意事项：</strong></p>
                <ul>
                  <li>如果远程仓库名已存在，创建会失败，请换名称或先删除旧仓库</li>
                  <li>空文件夹不会被 Git 跟踪，建议确保项目里至少有一个文件</li>
                  <li>推送 HTTPS 地址时可能需要输入用户名密码；使用 SSH 地址需提前配置 SSH 密钥</li>
                  <li>发布前请确认敏感文件扫描结果，避免泄露密钥</li>
                  <li>删除 GitHub 远程仓库时，Token 必须额外勾选 <code>delete_repo</code> 权限，否则会遇到 403 错误</li>
                </ul>
              </div>
            </el-collapse-item>
            <el-collapse-item title="发布 Release" name="release">
              <div class="help-text">
                <p><strong>什么是 Release？</strong></p>
                <p>Release 是 GitHub 提供的“成品发布”功能。源代码需要克隆、安装依赖、编译才能运行；而 Release 里上传的是已经编译好的二进制文件或安装包，用户下载后可直接使用。</p>
                <p><strong>使用步骤：</strong></p>
                <ol>
                  <li>先用 <code>wails build</code> 编译项目，得到 <code>build/bin/</code> 下的可执行文件。</li>
                  <li>在工具中选择本地项目，并确保已关联 GitHub 远程仓库。</li>
                  <li>进入“Release 发布”卡片，点击“从远程解析”自动填充 owner/repo。</li>
                  <li>填写版本号（如 <code>v1.0.0</code>）、标题、更新说明。</li>
                  <li>点击“选择文件”，勾选 build/bin 下的产物。</li>
                  <li>点击“创建并上传 Release”，等待上传完成后会自动打开 Release 页面。</li>
                </ol>
                <p><strong>注意事项：</strong></p>
                <ul>
                  <li>目前仅支持 GitHub，Gitee / GitLab 后续版本再扩展。</li>
                  <li>GitHub Token 必须勾选 <code>repo</code> 权限，私有仓库也需要此权限。</li>
                  <li>单个附件最大 2GB；大文件建议压缩后再上传。</li>
                  <li>如果 tag 在远程不存在，GitHub 会自动基于默认分支创建一个轻量标签。</li>
                  <li>如需创建附注标签，可先用“标签管理”功能创建并推送，再发布 Release。</li>
                </ul>
              </div>
            </el-collapse-item>
            <el-collapse-item title="Git 常用命令字典" name="dictionary">
              <div class="help-text">
                <p>下面是本工具常用按钮对应的实际 Git 命令，方便在终端里手动执行：</p>
                <table class="cmd-table">
                  <thead>
                    <tr><th style="width:40%">命令</th><th style="width:60%">作用 / 说明</th></tr>
                  </thead>
                  <tbody>
                    <tr><td><code>git init</code></td><td>在当前目录初始化 Git 仓库</td></tr>
                    <tr><td><code>git status</code></td><td>查看工作区改动、暂存区状态</td></tr>
                    <tr><td><code>git add .</code></td><td>把所有改动加入暂存区</td></tr>
                    <tr><td><code>git add 文件名</code></td><td>只把指定文件加入暂存区</td></tr>
                    <tr><td><code>git commit -m "提交信息"</code></td><td>把暂存区内容提交到本地仓库</td></tr>
                    <tr><td><code>git push origin HEAD</code></td><td>把当前分支推送到远程 origin</td></tr>
                    <tr><td><code>git pull</code></td><td>从远程拉取最新代码并合并</td></tr>
                    <tr><td><code>git branch</code></td><td>查看本地分支列表</td></tr>
                    <tr><td><code>git checkout -b 分支名</code></td><td>创建并切换到新分支</td></tr>
                    <tr><td><code>git checkout 分支名</code></td><td>切换到已有分支</td></tr>
                    <tr><td><code>git merge 分支名</code></td><td>将指定分支合并到当前分支</td></tr>
                    <tr><td><code>git remote -v</code></td><td>查看已关联的远程仓库地址</td></tr>
                    <tr><td><code>git remote add origin 地址</code></td><td>关联远程仓库</td></tr>
                    <tr><td><code>git log --oneline</code></td><td>简洁查看提交历史</td></tr>
                    <tr><td><code>git diff</code></td><td>查看尚未暂存的改动</td></tr>
                    <tr><td><code>git stash</code></td><td>临时保存未提交改动</td></tr>
                    <tr><td><code>git stash pop</code></td><td>恢复最近一次临时保存的改动</td></tr>
                    <tr><td><code>git tag -a v1.0 -m "说明"</code></td><td>创建附注标签</td></tr>
                    <tr><td><code>git push origin --tags</code></td><td>推送所有标签到远程</td></tr>
                    <tr><td><code>git reset --soft HEAD~1</code></td><td>撤销上一次提交（保留改动）</td></tr>
                    <tr><td><code>git rm --cached 文件名</code></td><td>把文件从暂存区移除，但保留本地文件</td></tr>
                    <tr><td><code>git config --global user.name "姓名"</code></td><td>设置全局用户名</td></tr>
                    <tr><td><code>git config --global user.email "邮箱"</code></td><td>设置全局邮箱</td></tr>
                  </tbody>
                </table>
              </div>
            </el-collapse-item>
          </el-collapse>
        </el-card></div>

      </div>

      <!-- 右侧命令日志 -->
      <div class="right-panel">
        <el-card class="log-card" shadow="never">
          <template #header>
            <div class="card-header">
              <span>命令 / 日志面板</span>
              <el-button @click="clearLogs" type="danger" link size="small">清空</el-button>
            </div>
          </template>
          <div class="command-log">
            <div v-if="commandLogs.length === 0" class="empty-log">暂无命令记录</div>
            <div v-for="log in commandLogs" :key="log.id" class="log-item" :class="'log-' + log.type">
              <div class="log-header">
                <span class="log-time">{{ log.time }}</span>
                <el-button @click="copyCommand(log)" link size="small">复制</el-button>
              </div>
              <div class="log-title">{{ log.title }}</div>
              <pre v-if="log.content" class="log-content">{{ log.content }}</pre>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 根容器占满视口 */
.app-container { width:100vw; height:100vh; display:flex; flex-direction:column; overflow:hidden; }

/* 固定顶部 header */
.app-header { height:48px; background:#fff; border-bottom:1px solid #e4e7ed; display:flex; align-items:center; justify-content:space-between; padding:0 12px; flex-shrink:0; }
.header-left { display:flex; align-items:center; gap:10px; }
.app-title { font-size:16px; font-weight:600; color:#303133; }
.header-center { color:#606266; font-size:13px; max-width:350px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.header-right { display:flex; gap:6px; }

/* 主体区域：sidebar + left + right */
.main-content { flex:1; min-height:0; display:flex; overflow:hidden; padding:8px; gap:8px; }

.sidebar { width:68px; flex-shrink:0; background:#fff; border:1px solid #e4e7ed; border-radius:6px; padding:4px 0; overflow-y:auto; }
.sidebar-item { padding:10px 4px; font-size:12px; color:#606266; cursor:pointer; text-align:center; border-left:3px solid transparent; }
.sidebar-item:hover { background:#f5f7fa; color:#409eff; }
.sidebar-item.active { background:#ecf5ff; color:#409eff; border-left-color:#409eff; font-weight:600; }

/* 左侧操作面板 */
.left-panel { flex:1; min-width:0; overflow-y:auto; overflow-x:hidden; padding-bottom:60px; }
.left-panel > div { margin-bottom:10px; }

/* 右侧终端/日志面板 */
.right-panel { flex:1; min-width:0; display:flex; flex-direction:column; }

.panel-card { }
.log-card { flex:1; display:flex; flex-direction:column; min-height:0; }
.log-card :deep(.el-card__body) { flex:1; padding:0; display:flex; flex-direction:column; overflow:hidden; }

.card-header { display:flex; align-items:center; justify-content:space-between; font-weight:600; }
.card-highlight { outline:3px solid #409eff !important; outline-offset:-2px; border-radius:6px; }

/* 项目入口 */
.entry-grid { display:grid; grid-template-columns:1fr 1fr; gap:10px; }
.entry-box { border:2px dashed #c0c4cc; border-radius:8px; padding:20px 14px; text-align:center; cursor:pointer; background:#fafafa; }
.entry-box:hover { border-color:#409eff; background:#f0f9ff; }
.entry-icon { font-size:28px; margin-bottom:6px; }
.entry-title { font-size:14px; font-weight:600; color:#303133; }
.entry-desc { font-size:12px; color:#909399; margin-top:3px; }

/* 项目信息 */
.project-info { background:#f5f7fa; border-radius:6px; padding:14px; }
.project-path { font-size:14px; font-weight:500; color:#303133; word-break:break-all; margin-bottom:6px; }
.project-tags { display:flex; gap:4px; margin-bottom:10px; }
.project-actions { display:flex; gap:6px; flex-wrap:wrap; }

/* 克隆表单 */
.clone-form { margin-top:10px; padding:10px; background:#f0f9ff; border:1px dashed #409eff; border-radius:6px; }
.form-title { font-weight:600; margin-bottom:6px; color:#303133; }
.form-row { display:flex; align-items:center; gap:6px; margin-bottom:6px; }

/* 最近项目 */
.recent-box { margin-top:10px; display:flex; align-items:center; gap:6px; }
.recent-label { color:#909399; font-size:13px; white-space:nowrap; }

/* 状态区 */
.status-box { background:#f5f7fa; border-radius:6px; padding:10px; margin-bottom:10px; }
.status-title { font-size:13px; font-weight:600; color:#303133; margin-bottom:6px; }
.status-empty { color:#909399; font-size:13px; text-align:center; padding:6px 0; }
.status-warning { color:#e6a23c; background:#fdf6ec; border-radius:4px; padding:6px; font-size:13px; text-align:center; }
.status-list { display:flex; flex-direction:column; gap:2px; }
.status-item { font-size:13px; color:#303133; word-break:break-all; font-family:Consolas,Monaco,monospace; }

.section-block { border-top:1px solid #ebeef5; padding-top:10px; margin-top:10px; }
.section-title { font-size:13px; font-weight:600; color:#303133; margin-bottom:6px; }
.input-label { width:48px; flex-shrink:0; color:#606266; font-size:13px; text-align:right; }

.action-row { display:flex; align-items:center; gap:6px; margin-bottom:8px; }
.action-row:last-child { margin-bottom:0; }
.init-notice { display:flex; align-items:center; justify-content:space-between; padding:8px 10px; background:#fff2f0; border:1px solid #ffccc7; border-radius:4px; margin-bottom:10px; color:#cf1322; font-size:13px; }

.remote-list { margin-top:8px; padding:8px; background:#f5f7fa; border-radius:4px; font-size:13px; }
.remote-list-title { color:#909399; margin-bottom:4px; }
.remote-list-item { color:#606266; word-break:break-all; }

.list-box { margin-top:8px; border:1px solid #e4e7ed; border-radius:4px; overflow:hidden; }
.list-item { display:flex; justify-content:space-between; align-items:center; padding:6px 10px; border-bottom:1px solid #ebeef5; font-size:13px; }
.list-item:last-child { border-bottom:none; }
.list-item-meta { color:#909399; font-size:12px; margin-left:4px; }

.commit-list { max-height:250px; overflow-y:auto; }
.commit-item { display:flex; flex-direction:column; padding:6px 0; border-bottom:1px solid #ebeef5; font-size:13px; }
.commit-hash { color:#409eff; font-family:Consolas,Monaco,monospace; cursor:pointer; }
.commit-message { color:#303133; word-break:break-all; margin:1px 0; }
.commit-meta { color:#909399; font-size:12px; }

.publish-desc { color:#606266; font-size:13px; line-height:1.5; }
.help-text { font-size:13px; color:#303133; line-height:1.8; }
.help-text ol { margin:0; padding-left:18px; }
.help-text ul { margin:0; padding-left:18px; }
.help-text code { background:#f4f4f5; padding:2px 6px; border-radius:4px; font-family:Consolas,Monaco,monospace; font-size:12px; color:#409eff; }
.cmd-table { width:100%; border-collapse:collapse; margin-top:8px; font-size:13px; }
.cmd-table th, .cmd-table td { border:1px solid #e4e7ed; padding:8px 10px; text-align:left; }
.cmd-table th { background:#f5f7fa; font-weight:600; color:#303133; }
.cmd-table tr:nth-child(even) { background:#fafafa; }
.cmd-table tr:hover { background:#f0f9ff; }

/* 命令日志 */
.command-log { flex:1; overflow-y:auto; padding:10px; background:#1e1e1e; min-height:0; }
.command-log::-webkit-scrollbar { width:6px; }
.command-log::-webkit-scrollbar-thumb { background:#555; border-radius:3px; }
.empty-log { color:#666; text-align:center; padding:40px 0; font-size:13px; }
.log-item { margin-bottom:8px; padding:8px 10px; border-radius:4px; background:#2d2d2d; color:#e0e0e0; font-family:Consolas,Monaco,monospace; font-size:12px; }
.log-success { border-left:3px solid #67c23a; }
.log-error { border-left:3px solid #f56c6c; }
.log-warning { border-left:3px solid #e6a23c; }
.log-info { border-left:3px solid #909399; }
.log-header { display:flex; justify-content:space-between; margin-bottom:3px; }
.log-time { color:#888; }
.log-title { color:#fff; font-weight:600; margin-bottom:3px; }
.log-content { margin:0; white-space:pre-wrap; word-break:break-all; color:#c0c4cc; }
</style>
