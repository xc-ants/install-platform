<template>
  <main class="install-content">
    <div class="content-header">
      <div class="header-title">
        <h1>📦 远程安装</h1>
        <p>创建和管理远程安装任务</p>
      </div>
    </div>

    <div class="content-body">
      <div class="install-container">
        <!-- 安装面板 -->
        <div class="install-panel">
          <h2>🚀 新建安装任务</h2>
          
          <div class="form-group">
            <label for="projectSelect">选择项目</label>
            <select id="projectSelect" v-model="selectedProject" class="form-control" @change="generateCommand">
              <option value="">请选择项目...</option>
              <option v-for="project in projects" :key="project.name" :value="project.name" 
                :data-project-id="project.id || ''" :data-bucket="project.bucket || ''">
                {{ project.name }}{{ project.bucket ? ' (' + project.bucket + ')' : '' }}
              </option>
            </select>
          </div>

          <div class="form-group">
            <label for="environmentSelect">选择环境</label>
            <select id="environmentSelect" v-model="selectedEnvironment" class="form-control" @change="generateCommand">
              <option value="">请选择环境...</option>
              <option v-for="env in environments" :key="env.id || env._id" :value="env.id || env._id"
                :data-minio-url="env.minio_url" :data-bucket="env.bucket">
                {{ env.name }} ({{ env.minio_url }})
              </option>
            </select>
            <small class="form-help">环境决定 MinIO 地址和 Bucket</small>
          </div>

          <div class="form-group">
            <label for="serverSelect">选择目标服务器</label>
            <select id="serverSelect" v-model="selectedServer" class="form-control" @change="generateCommand">
              <option value="">请选择服务器...</option>
              <option v-for="server in servers" :key="server.id || server._id" :value="server.id || server._id"
                :disabled="server.status !== 'online'">
                {{ server.status === 'online' ? '🟢' : '🔴' }} {{ server.name }} ({{ server.host }})
              </option>
            </select>
          </div>

          <div class="form-group">
            <label for="versionInput">版本号（可选）</label>
            <input type="text" id="versionInput" v-model="version" class="form-control" 
              placeholder="例如: v1.0.0" @input="generateCommand">
          </div>

          <div class="form-group">
            <label for="installCmd">安装命令</label>
            <textarea id="installCmd" v-model="installCmd" class="form-control" rows="8" 
              placeholder="选择项目、环境和服务器后将自动生成默认命令，您可以修改..."></textarea>
            <small class="form-help">支持多行命令，每行一个命令将按顺序在远程服务器上执行</small>
          </div>

          <div class="action-buttons">
            <button class="btn btn-primary" @click="startInstall" :disabled="!canInstall || isInstalling">
              <span>{{ isInstalling ? '⏳ 安装中...' : '🚀 开始安装' }}</span>
            </button>
            <button v-if="isInstalling" class="btn btn-danger" @click="cancelInstall">
              <span>⏹️ 取消安装</span>
            </button>
            <button v-if="currentInstallId && !isInstalling" class="btn btn-secondary" @click="downloadLog">
              <span>📥 下载日志</span>
            </button>
          </div>

          <!-- 进度条 -->
          <div v-if="showProgress" class="progress-section">
            <h3>安装进度</h3>
            <div class="progress-bar-container">
              <div class="progress-bar-fill" :style="{ width: progress + '%' }">{{ progress }}%</div>
            </div>
            <div class="status-text">{{ statusText }}</div>
          </div>

          <!-- 日志输出 -->
          <div class="logs-section">
            <h3>安装日志</h3>
            <div class="logs-container" ref="logsContainer">
              <div v-if="logs.length === 0" class="log-line empty-log">等待开始安装...</div>
              <div v-for="(line, index) in logs" :key="index" class="log-line" :class="getLogClass(line)" v-html="formatLogLine(line)">
              </div>
            </div>
          </div>
        </div>

        <!-- 安装历史面板 -->
        <div class="install-history-panel">
          <h2>📋 安装历史</h2>
          <div class="history-list">
            <div v-if="historyLoading" class="history-loading">加载中...</div>
            <div v-else-if="installHistory.length === 0" class="history-empty">暂无安装记录</div>
            <div v-else v-for="item in installHistory" :key="item.id" class="history-item" @click="viewInstallDetail(item)">
              <div class="history-header">
                <strong>{{ item.project_name }}</strong>
                <span class="status" :class="`status-${item.status}`">{{ getStatusLabel(item.status) }}</span>
              </div>
              <div class="history-meta">
                <span>📍 {{ item.server_name }} ({{ item.server_host }})</span>
              </div>
              <div class="history-meta">
                <span>🕐 {{ formatDate(item.start_time) }}</span>
                <span style="margin-left: 10px;">⏱️ {{ item.duration ? item.duration + '秒' : '-' }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { projectsAPI, serversAPI, environmentsAPI, installAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'

// 数据状态
const projects = ref([])
const servers = ref([])
const environments = ref([])
const installHistory = ref([])
const historyLoading = ref(false)

// 表单状态
const selectedProject = ref('')
const selectedEnvironment = ref('')
const selectedServer = ref('')
const version = ref('')
const installCmd = ref('')

// 安装状态
const isInstalling = ref(false)
const showProgress = ref(false)
const progress = ref(0)
const statusText = ref('')
const logs = ref([])
const currentInstallId = ref(null)
const logsContainer = ref(null)

// 轮询定时器
let monitorInterval = null

// 计算属性
const canInstall = computed(() => {
  return selectedProject.value && selectedEnvironment.value && selectedServer.value && installCmd.value.trim()
})

// 加载项目列表
const loadProjects = async () => {
  try {
    const result = await apiWrapper.get(projectsAPI.getProjects())
    if (result.success) {
      projects.value = result.data?.data?.projects || result.data?.projects || result.data || []
    }
  } catch (error) {
    console.error('加载项目失败:', error)
  }
}

// 加载服务器列表
const loadServers = async () => {
  try {
    const result = await apiWrapper.get(serversAPI.getServers())
    console.log('服务器列表响应:', result)
    if (result.success) {
      const data = result.data?.data || result.data || []
      servers.value = Array.isArray(data) ? data : []
      console.log('服务器列表:', servers.value)
    }
  } catch (error) {
    console.error('加载服务器失败:', error)
  }
}

// 加载环境列表
const loadEnvironments = async () => {
  try {
    const result = await apiWrapper.get(environmentsAPI.getEnvironments())
    console.log('环境列表响应:', result)
    if (result.success) {
      const data = result.data?.data?.environments || result.data?.environments || result.data?.data || result.data || []
      environments.value = Array.isArray(data) ? data : []
      console.log('环境列表:', environments.value)
    }
  } catch (error) {
    console.error('加载环境失败:', error)
  }
}

// 加载安装历史
const loadInstallHistory = async () => {
  historyLoading.value = true
  try {
    const result = await apiWrapper.get(installAPI.getHistory(20))
    if (result.success) {
      installHistory.value = result.data?.data?.histories || result.data?.histories || result.data || []
    }
  } catch (error) {
    console.error('加载安装历史失败:', error)
  } finally {
    historyLoading.value = false
  }
}

// 生成安装命令
const generateCommand = async () => {
  if (!selectedProject.value || !selectedEnvironment.value || !selectedServer.value) {
    return
  }

  try {
    const ver = version.value.trim()
    const result = await apiWrapper.get(installAPI.generateCmd(
      selectedProject.value, 
      selectedEnvironment.value, 
      selectedServer.value, 
      ver
    ))
    
    if (result.success && result.data) {
      const data = result.data?.data || result.data
      if (data.command) {
        installCmd.value = data.command
      }
    }
  } catch (error) {
    console.error('生成命令失败:', error)
  }
}

// 获取选中的项目信息
const getSelectedProjectInfo = () => {
  const project = projects.value.find(p => p.name === selectedProject.value)
  return {
    projectId: project?.id || '',
    bucket: project?.bucket || ''
  }
}

// 获取选中的环境信息
const getSelectedEnvironmentInfo = () => {
  const env = environments.value.find(e => (e.id || e._id) === selectedEnvironment.value)
  return {
    name: env?.name || '',
    minioUrl: env?.minio_url || '',
    bucket: env?.bucket || ''
  }
}

// 开始安装
const startInstall = async () => {
  if (!canInstall.value) {
    errorHandler.handleWarning('请选择项目、环境和服务器')
    return
  }

  const projectInfo = getSelectedProjectInfo()
  const envInfo = getSelectedEnvironmentInfo()

  isInstalling.value = true
  showProgress.value = true
  progress.value = 0
  statusText.value = '准备安装...'
  logs.value = ['开始安装...']

  try {
    const result = await apiWrapper.post(installAPI.startInstall({
      project_id: projectInfo.projectId,
      project_name: selectedProject.value,
      server_id: selectedServer.value,
      version: version.value.trim(),
      install_cmd: installCmd.value,
      environment_id: selectedEnvironment.value,
      environment_name: envInfo.name,
      minio_url: envInfo.minioUrl,
      bucket: envInfo.bucket || projectInfo.bucket
    }))

    const data = result.data?.data || result.data
    if (result.success && data?.install_id) {
      currentInstallId.value = data.install_id
      console.log('安装已启动, install_id:', currentInstallId.value)
      startMonitor(data.install_id)
    } else {
      errorHandler.handleWarning('启动安装失败: ' + (data?.message || '未知错误'))
      resetInstallState()
    }
  } catch (error) {
    console.error('启动安装失败:', error)
    errorHandler.handleWarning('启动安装失败')
    resetInstallState()
  }
}

// 取消安装
const cancelInstall = async () => {
  if (!currentInstallId.value) {
    errorHandler.handleWarning('没有正在进行的安装任务')
    return
  }

  try {
    const result = await apiWrapper.post(installAPI.cancelInstall(currentInstallId.value))
    if (result.success) {
      logs.value.push('⚠️ 安装已取消')
      resetInstallState()
    } else {
      errorHandler.handleWarning('取消安装失败')
    }
  } catch (error) {
    console.error('取消安装失败:', error)
    errorHandler.handleWarning('取消安装失败')
  }
}

// 下载日志
const downloadLog = () => {
  if (!currentInstallId.value) {
    errorHandler.handleWarning('没有可下载的日志')
    return
  }
  window.open(`/api/install/log/${currentInstallId.value}`, '_blank')
}

// 启动监控
const startMonitor = (installId) => {
  if (monitorInterval) {
    clearInterval(monitorInterval)
  }

  let lastLogLength = 0

  monitorInterval = setInterval(async () => {
    try {
      const result = await apiWrapper.get(installAPI.getStatus(installId))
      
      if (!result.success) {
        console.error('获取安装状态失败')
        return
      }

      const install = result.data?.data?.install || result.data?.install || result.data

      // 更新进度
      progress.value = install.progress || 0
      statusText.value = getStatusTextFromStatus(install.status)

      // 更新日志
      if (install.log && install.log.length > lastLogLength) {
        updateLogs(install.log)
        lastLogLength = install.log.length
      }

      // 检查是否完成
      if (['success', 'failed', 'cancelled'].includes(install.status)) {
        clearInterval(monitorInterval)
        monitorInterval = null

        setTimeout(() => {
          resetInstallState()
          loadInstallHistory()
        }, 1000)
      }
    } catch (error) {
      console.error('监控安装进度失败:', error)
    }
  }, 1000)
}

// 更新日志
const updateLogs = (logText) => {
  const lines = logText.split('\n').filter(line => line.trim())
  logs.value = lines
  
  nextTick(() => {
    if (logsContainer.value) {
      logsContainer.value.scrollTop = logsContainer.value.scrollHeight
    }
  })
}

// 获取状态文本
const getStatusTextFromStatus = (status) => {
  const statusMap = {
    'pending': '准备中...',
    'installing': '安装中...',
    'success': '✅ 安装成功',
    'failed': '❌ 安装失败',
    'cancelled': '⚠️ 已取消'
  }
  return statusMap[status] || status
}

// 获取状态标签
const getStatusLabel = (status) => {
  const statusMap = {
    'success': '成功',
    'failed': '失败',
    'installing': '安装中',
    'cancelled': '已取消',
    'pending': '等待中'
  }
  return statusMap[status] || status
}

// 获取日志行样式
const getLogClass = (line) => {
  // 先清理 ANSI 码再判断
  const cleanLine = stripAnsi(line)
  if (cleanLine.includes('✅') || cleanLine.includes('🟢') || cleanLine.includes('成功') || cleanLine.includes('[SUCCESS]')) {
    return 'log-success'
  }
  if (cleanLine.includes('❌') || cleanLine.includes('🔴') || cleanLine.includes('失败') || cleanLine.includes('错误') || cleanLine.includes('[ERROR]')) {
    return 'log-error'
  }
  if (cleanLine.includes('⚠️') || cleanLine.includes('警告') || cleanLine.includes('取消') || cleanLine.includes('[WARN]')) {
    return 'log-warning'
  }
  if (cleanLine.startsWith('═') || cleanLine.startsWith('━')) {
    return 'log-separator'
  }
  if (cleanLine.includes('🚀') || cleanLine.includes('📋') || cleanLine.includes('📦') || cleanLine.includes('[INFO]')) {
    return 'log-header'
  }
  return ''
}

// 去除 ANSI 转义码
const stripAnsi = (str) => {
  if (!str) return ''
  // 匹配所有 ANSI 转义序列
  return str.replace(/\x1b\[[0-9;]*m|\[\d+(?:;\d+)*m/g, '')
}

// 格式化日志行，将 ANSI 转义码转换为 HTML 或直接去除
const formatLogLine = (line) => {
  if (!line) return ''
  
  // ANSI 颜色码映射
  const ansiToHtml = {
    '0': '</span>',           // 重置
    '1': '<span style="font-weight:bold">', // 粗体
    '30': '<span style="color:#1e1e2e">', // 黑色
    '31': '<span style="color:#f87171">', // 红色
    '32': '<span style="color:#4ade80">', // 绿色
    '33': '<span style="color:#fbbf24">', // 黄色
    '34': '<span style="color:#60a5fa">', // 蓝色
    '35': '<span style="color:#c084fc">', // 紫色
    '36': '<span style="color:#22d3ee">', // 青色
    '37': '<span style="color:#e6edf3">', // 白色
    '0;30': '<span style="color:#1e1e2e">',
    '0;31': '<span style="color:#f87171">',
    '0;32': '<span style="color:#4ade80">',
    '0;33': '<span style="color:#fbbf24">',
    '0;34': '<span style="color:#60a5fa">',
    '0;35': '<span style="color:#c084fc">',
    '0;36': '<span style="color:#22d3ee">',
    '0;37': '<span style="color:#e6edf3">',
    '1;30': '<span style="color:#6b7280;font-weight:bold">',
    '1;31': '<span style="color:#f87171;font-weight:bold">',
    '1;32': '<span style="color:#4ade80;font-weight:bold">',
    '1;33': '<span style="color:#fbbf24;font-weight:bold">',
    '1;34': '<span style="color:#60a5fa;font-weight:bold">',
    '1;35': '<span style="color:#c084fc;font-weight:bold">',
    '1;36': '<span style="color:#22d3ee;font-weight:bold">',
    '1;37': '<span style="color:#ffffff;font-weight:bold">'
  }
  
  // 先进行 HTML 转义，防止 XSS
  let escaped = line
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
  
  // 替换 ANSI 转义码为 HTML（支持两种格式：\x1b[xxm 和 [xxm）
  let result = escaped.replace(/(?:\x1b\[|\[)(\d+(?:;\d+)*)m/g, (match, codes) => {
    if (codes === '0' || codes === '') {
      return '</span>'
    }
    return ansiToHtml[codes] || ''
  })
  
  // 确保所有打开的 span 都被关闭
  const openTags = (result.match(/<span[^>]*>/g) || []).length
  const closeTags = (result.match(/<\/span>/g) || []).length
  for (let i = 0; i < openTags - closeTags; i++) {
    result += '</span>'
  }
  
  return result
}

// 格式化日期
const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

// 重置安装状态
const resetInstallState = () => {
  isInstalling.value = false
  if (monitorInterval) {
    clearInterval(monitorInterval)
    monitorInterval = null
  }
}

// 查看安装详情
const viewInstallDetail = async (item) => {
  try {
    const result = await apiWrapper.get(installAPI.getStatus(item.id))
    
    if (result.success) {
      const install = result.data?.data?.install || result.data?.install || result.data

      // 更新日志显示
      if (install.log) {
        logs.value = [`📋 安装记录: ${install.project_name} -> ${install.server_name}`, 
                      '═══════════════════════════════════════════════════════════════',
                      ...install.log.split('\n').filter(line => line.trim())]
      }

      // 如果正在安装，恢复监控
      if (install.status === 'installing') {
        currentInstallId.value = item.id
        isInstalling.value = true
        showProgress.value = true
        startMonitor(item.id)
      } else {
        currentInstallId.value = item.id
      }
    }
  } catch (error) {
    console.error('获取安装详情失败:', error)
  }
}

// 初始化
onMounted(() => {
  loadProjects()
  loadServers()
  loadEnvironments()
  loadInstallHistory()
})

// 清理
onUnmounted(() => {
  if (monitorInterval) {
    clearInterval(monitorInterval)
  }
})
</script>

<style scoped>
.install-content {
  margin-left: 260px;
  padding: 80px 20px 20px;
  min-height: 100vh;
  background: var(--bg-primary);
}

.content-header {
  margin-bottom: 30px;
}

.header-title h1 {
  color: var(--text-primary);
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 8px;
}

.header-title p {
  color: var(--text-secondary);
  font-size: 14px;
  margin: 0;
}

.install-container {
  display: grid;
  grid-template-columns: 1fr 350px;
  gap: 20px;
}

/* 安装面板 */
.install-panel {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  padding: 24px;
}

.install-panel h2 {
  color: var(--text-primary);
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border-primary);
}

/* 表单样式 */
.form-group {
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  color: var(--text-secondary);
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 8px;
}

.form-control {
  width: 100%;
  padding: 10px 12px;
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  color: var(--text-primary);
  font-size: 14px;
  transition: all 0.2s;
}

.form-control:focus {
  outline: none;
  border-color: var(--color-primary);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--color-primary) 22%, transparent);
}

.form-control::placeholder {
  color: var(--text-tertiary);
}

textarea.form-control {
  resize: vertical;
  font-family: 'Consolas', 'Monaco', monospace;
  line-height: 1.5;
}

select.form-control {
  cursor: pointer;
}

select.form-control option {
  background: var(--bg-primary);
  color: var(--text-primary);
}

select.form-control option:disabled {
  color: var(--text-tertiary);
}

.form-help {
  display: block;
  color: var(--text-tertiary);
  font-size: 12px;
  margin-top: 4px;
}

/* 按钮样式 */
.action-buttons {
  display: flex;
  gap: 12px;
  margin-top: 20px;
  margin-bottom: 20px;
}

.btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 24px;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s ease;
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-primary {
  background: var(--color-primary);
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background: var(--color-primary-dark);
  transform: translateY(-2px);
}

.btn-secondary {
  background: var(--surface-primary);
  color: var(--text-secondary);
  border: 1px solid var(--border-primary);
}

.btn-secondary:hover:not(:disabled) {
  background: var(--surface-secondary);
  color: var(--text-primary);
  border-color: var(--border-secondary);
}

.btn-danger {
  background: var(--color-danger);
  color: white;
}

.btn-danger:hover:not(:disabled) {
  background: color-mix(in srgb, var(--color-danger) 82%, black);
}

/* 进度条 */
.progress-section {
  margin-bottom: 20px;
}

.progress-section h3 {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 10px;
}

.progress-bar-container {
  height: 24px;
  background: var(--bg-primary);
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid var(--border-primary);
}

.progress-bar-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--color-primary), var(--color-primary-light));
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 12px;
  font-weight: 500;
  transition: width 0.3s ease;
  min-width: fit-content;
  padding: 0 8px;
}

.status-text {
  color: var(--text-secondary);
  font-size: 13px;
  margin-top: 8px;
}

/* 日志区域 */
.logs-section h3 {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 10px;
}

.logs-container {
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  padding: 16px;
  height: 300px;
  overflow-y: auto;
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 13px;
  line-height: 1.6;
}

.log-line {
  color: var(--text-primary);
  white-space: pre-wrap;
  word-break: break-all;
}

.empty-log {
  color: var(--text-tertiary);
}

.log-success {
  color: #4ade80;
}

.log-error {
  color: #f87171;
}

.log-warning {
  color: #fbbf24;
}

.log-header {
  color: var(--color-info);
  font-weight: 600;
}

.log-separator {
  color: var(--text-tertiary);
}

/* 历史面板 */
.install-history-panel {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  padding: 20px;
  height: fit-content;
  max-height: calc(100vh - 140px);
  overflow-y: auto;
}

.install-history-panel h2 {
  color: var(--text-primary);
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 16px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border-primary);
}

.history-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.history-loading,
.history-empty {
  color: var(--text-tertiary);
  text-align: center;
  padding: 20px;
  font-size: 14px;
}

.history-item {
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  padding: 12px;
  cursor: pointer;
  transition: all 0.2s;
}

.history-item:hover {
  border-color: var(--color-primary);
  background: var(--surface-secondary);
}

.history-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.history-header strong {
  color: var(--text-primary);
  font-size: 14px;
}

.history-meta {
  color: var(--text-secondary);
  font-size: 12px;
  margin-bottom: 4px;
}

.status {
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 500;
}

.status-success {
  background: color-mix(in srgb, var(--color-success) 18%, transparent);
  color: var(--color-success);
}

.status-failed {
  background: color-mix(in srgb, var(--color-danger) 18%, transparent);
  color: var(--color-danger);
}

.status-installing {
  background: color-mix(in srgb, var(--color-primary) 18%, transparent);
  color: var(--color-primary);
}

.status-cancelled {
  background: color-mix(in srgb, var(--color-warning) 18%, transparent);
  color: var(--color-warning);
}

.status-pending {
  background: color-mix(in srgb, var(--surface-secondary) 78%, transparent);
  color: var(--text-tertiary);
}

/* 响应式布局 */
@media (max-width: 1200px) {
  .install-container {
    grid-template-columns: 1fr;
  }
  
  .install-history-panel {
    max-height: 400px;
  }
}

@media (max-width: 768px) {
  .install-content {
    margin-left: 0;
    padding: 70px 15px 15px;
  }
  
  .action-buttons {
    flex-direction: column;
  }
}
</style>
