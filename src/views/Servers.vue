<template>
  <main class="build-content">
    <div class="content-header">
      <div class="header-title">
        <h1>🖥️ 服务器管理</h1>
      </div>
      <div class="header-actions">
        <button class="btn btn-outline" @click="refreshServers">
          <span class="btn-icon">🔄</span>
          <span>刷新</span>
        </button>
        <button class="btn btn-primary" @click="showAddServerModal">
          <span class="btn-icon">➕</span>
          <span>添加服务器</span>
        </button>
      </div>
    </div>

    <div class="content-body">
      <!-- 统计信息 -->
      <div class="servers-stats" style="margin-bottom:16px;">
        <span class="servers-count" style="color:#5b8def;font-size:0.95rem;">
          共 {{ servers.length }} 台服务器 (在线: {{ onlineCount }})
        </span>
      </div>

      <!-- 服务器列表表格 -->
      <DataTable
        :data="servers"
        :columns="serverColumns"
        :loading="loading"
        @refresh="loadServers"
      >
        <template #name="{ item }">
          <span class="server-name">{{ item.name }}</span>
        </template>
        
        <template #host="{ value }">
          {{ value }}
        </template>
        
        <template #port="{ value }">
          {{ value }}
        </template>
        
        <template #user="{ value }">
          {{ value }}
        </template>
        
        <template #status="{ item }">
          <span class="status-badge" :class="`status-${item.status}`">
            <span class="status-indicator" :class="`status-${item.status}`"></span>
            {{ getServerStatusText(item.status) }}
          </span>
        </template>
        
        <template #item-actions="{ item }">
          <div class="table-actions">
            <button class="action-btn info" @click="openTerminal(item)" title="登录服务器">
              <span>⌨️</span>
            </button>
            <button class="action-btn primary" @click="testServerConnection(item)" :disabled="item.testing" title="测试连接">
              <span v-if="item.testing" class="loading-spinner"></span>
              <span v-else v-html="Icons.Link()"></span>
            </button>
            <button class="action-btn secondary" @click="showEditServerModal(item)" title="编辑">
              <span v-html="Icons.Edit()"></span>
            </button>
            <button class="action-btn warning" @click="deleteServer(item)" title="删除">
              <span v-html="Icons.Trash()"></span>
            </button>
          </div>
        </template>
      </DataTable>
    </div>

    <!-- 添加/编辑服务器模态框 -->
    <!-- 添加/编辑服务器模态框 -->
    <div v-if="showModal" class="modal-overlay" @click.self="closeModal">
      <div class="modal-content">
        <div class="modal-header">
          <h3>{{ isEditing ? '编辑服务器' : '添加服务器' }}</h3>
          <button class="modal-close" @click="closeModal">&times;</button>
        </div>
        <div class="modal-body">
          <form @submit.prevent="submitServer">
            <div class="form-row">
              <div class="form-group">
                <label for="serverName">服务器名称 *</label>
                <input 
                  type="text" 
                  id="serverName" 
                  v-model="serverForm.name" 
                  class="form-control" 
                  placeholder="输入服务器名称" 
                  required
                >
              </div>
              <div class="form-group">
                <label for="serverHost">主机地址 *</label>
                <input 
                  type="text" 
                  id="serverHost" 
                  v-model="serverForm.host" 
                  class="form-control" 
                  placeholder="192.168.1.100" 
                  required
                >
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label for="serverPort">端口</label>
                <input 
                  type="number" 
                  id="serverPort" 
                  v-model.number="serverForm.port" 
                  class="form-control" 
                  placeholder="22"
                >
              </div>
              <div class="form-group">
                <label for="serverUser">用户名 *</label>
                <input 
                  type="text" 
                  id="serverUser" 
                  v-model="serverForm.user" 
                  class="form-control" 
                  placeholder="root" 
                  required
                >
              </div>
            </div>
            <div class="form-group">
              <label for="serverKey">私钥路径</label>
              <input 
                type="text" 
                id="serverKey" 
                v-model="serverForm.key_path" 
                class="form-control" 
                placeholder="/home/user/.ssh/id_rsa"
              >
              <small class="form-help">留空使用密码认证</small>
            </div>
            <div class="form-group">
              <label for="serverPassword">密码</label>
              <input 
                type="password" 
                id="serverPassword" 
                v-model="serverForm.password" 
                class="form-control" 
                placeholder="服务器密码"
              >
              <small class="form-help">私钥路径为空时需要填写密码</small>
            </div>
          </form>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn btn-secondary" @click="closeModal">取消</button>
          <button type="button" class="btn btn-primary" @click="submitServer" :disabled="submitting">
            {{ submitting ? '提交中...' : (isEditing ? '保存更改' : '添加服务器') }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="showTerminalModal" class="modal-overlay" @click.self="closeTerminalModal">
      <div class="modal-content login-modal terminal-modal">
        <div class="modal-header">
          <h3>服务器终端</h3>
          <button class="modal-close" @click="closeTerminalModal">&times;</button>
        </div>
        <div class="modal-body" v-if="terminalServer">
          <div class="login-summary">
            <div class="login-item"><span>服务器</span><strong>{{ terminalServer.name }}</strong></div>
            <div class="login-item"><span>地址</span><strong>{{ terminalServer.host }}:{{ terminalServer.port }}</strong></div>
            <div class="login-item"><span>用户</span><strong>{{ terminalServer.user }}</strong></div>
            <div class="login-item"><span>状态</span><strong :class="['terminal-status', terminalConnected ? 'connected' : terminalConnecting ? 'connecting' : 'disconnected']">{{ terminalConnected ? '已连接' : terminalConnecting ? '连接中' : '未连接' }}</strong></div>
          </div>
          <div
            class="terminal-screen"
            ref="terminalOutputRef"
            @click="focusTerminal"
          ></div>
          <p class="login-note">直接在上面的终端区域输入命令即可；支持 Enter、Backspace、Tab 和方向键。</p>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn btn-secondary" @click="closeTerminalModal">关闭</button>
          <button type="button" class="btn btn-secondary" @click.stop="clearTerminalOutput">清空输出</button>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, reactive } from 'vue'
import { Terminal } from 'xterm'
import { FitAddon } from '@xterm/addon-fit'
import 'xterm/css/xterm.css'
import { serversAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'
import DataTable from '../components/DataTable.vue'
import { Icons } from '../utils/icons'
import { semanticColors } from '../utils/theme'

// 服务器表格列定义
const serverColumns = ref([
  { key: 'name', title: '服务器名称', sortable: true },
  { key: 'host', title: '主机地址', sortable: true },
  { key: 'port', title: '端口', sortable: true },
  { key: 'user', title: '用户名', sortable: true },
  { key: 'status', title: '状态', sortable: true },
  { key: 'item-actions', title: '操作', sortable: false }
])

// 数据状态
const servers = ref([])
const loading = ref(false)
const showModal = ref(false)
const isEditing = ref(false)
const submitting = ref(false)
const editingIndex = ref(-1)
const showTerminalModal = ref(false)
const terminalServer = ref(null)
const terminalConnecting = ref(false)
const terminalConnected = ref(false)
const terminalSocket = ref(null)
const terminalOutputRef = ref(null)
const terminalConnectTimeout = ref(null)
let xterm = null
let fitAddon = null

// 表单数据
const defaultServerForm = {
  name: '',
  host: '',
  port: 22,
  user: '',
  key_path: '',
  password: '',
  status: 'unknown'
}
const serverForm = reactive({ ...defaultServerForm })

// 计算属性
const onlineCount = computed(() => {
  return servers.value.filter(s => s.status === 'online').length
})

onMounted(() => {
  loadServers()
})

// 方法
async function loadServers() {
  loading.value = true
  try {
    const result = await apiWrapper.get(serversAPI.getServers())
    if (result.success) {
      const data = result.data.data || result.data || []
      // 按状态排序：在线服务器在前
      servers.value = data.sort((a, b) => {
        if (a.status === 'online' && b.status !== 'online') return -1
        if (a.status !== 'online' && b.status === 'online') return 1
        return 0
      })
    } else {
      showError('加载服务器失败: ' + (result.message || '未知错误'))
    }
  } catch (error) {
    console.error('加载服务器失败:', error)
    showError('加载服务器失败，请检查网络连接')
  } finally {
    loading.value = false
  }
}

function refreshServers() {
  loadServers()
}

function showAddServerModal() {
  isEditing.value = false
  editingIndex.value = -1
  Object.assign(serverForm, defaultServerForm)
  showModal.value = true
}

function showEditServerModal(server) {
  isEditing.value = true
  Object.assign(serverForm, {
    name: server.name || '',
    host: server.host || '',
    port: server.port || 22,
    user: server.user || '',
    key_path: server.key_path || '',
    password: server.password || '',
    status: server.status || 'unknown',
    id: server.id
  })
  showModal.value = true
}

function closeModal() {
  showModal.value = false
  isEditing.value = false
  Object.assign(serverForm, defaultServerForm)
}

async function submitServer() {
  if (!serverForm.name || !serverForm.host || !serverForm.user) {
    showError('请填写必填项：服务器名称、主机地址、用户名')
    return
  }

  submitting.value = true
  try {
    const serverData = {
      name: serverForm.name,
      host: serverForm.host,
      port: parseInt(serverForm.port) || 22,
      user: serverForm.user,
      key_path: serverForm.key_path,
      password: serverForm.password,
      status: 'unknown'
    }

    let result
    if (isEditing.value && serverForm.id) {
      result = await apiWrapper.put(serversAPI.updateServer(serverForm.id, serverData))
    } else {
      result = await apiWrapper.post(serversAPI.addServer(serverData))
    }

    if (result.success || result.data?.code === 0) {
      showSuccess(isEditing.value ? '服务器更新成功' : '服务器添加成功')
      closeModal()
      loadServers()
    } else {
      showError((isEditing.value ? '更新' : '添加') + '服务器失败: ' + (result.message || result.data?.msg || '未知错误'))
    }
  } catch (error) {
    console.error('操作服务器失败:', error)
    showError('操作服务器失败，请检查网络连接')
  } finally {
    submitting.value = false
  }
}

async function testServerConnection(server) {
  if (!server.id) {
    showError('未找到服务器信息')
    return
  }

  server.testing = true
  try {
    const result = await apiWrapper.post(serversAPI.testConnection(server.id))
    if (result.success || result.data?.code === 0) {
      server.status = 'online'
      showSuccess(`测试完成：${server.name} 在线`)
    } else {
      server.status = 'offline'
      showError(`测试完成：${server.name} 离线 - ${result.message || result.data?.msg || '连接失败'}`)
    }
    loadServers()
  } catch (error) {
    server.status = 'offline'
    console.error('测试服务器失败:', error)
    showError('测试服务器失败，请检查网络连接')
    loadServers()
  } finally {
    server.testing = false
  }
}

async function deleteServer(server) {
  if (!server.id) {
    showError('未找到服务器信息')
    return
  }

  if (!confirm(`确定要删除服务器 "${server.name}" 吗？`)) {
    return
  }

  try {
    const result = await apiWrapper.delete(serversAPI.deleteServer(server.id))
    if (result.success || result.data?.code === 0) {
      showSuccess('服务器删除成功')
      setTimeout(() => {
        loadServers()
      }, 300)
    } else {
      showError('删除服务器失败: ' + (result.message || result.data?.msg || '未知错误'))
    }
  } catch (error) {
    console.error('删除服务器失败:', error)
    showError('删除服务器失败: ' + (error.message || '请检查网络连接'))
  }
}

function appendTerminalOutput(text) {
  if (xterm) {
    xterm.write(text)
  }
  requestAnimationFrame(() => {
    if (terminalOutputRef.value) {
      terminalOutputRef.value.scrollTop = terminalOutputRef.value.scrollHeight
    }
  })
}

function focusTerminal() {
  if (xterm) xterm.focus()
}

function initTerminal() {
  if (!terminalOutputRef.value) return
  disposeTerminal()

  xterm = new Terminal({
    cursorBlink: true,
    fontSize: 13,
    fontFamily: 'Consolas, Monaco, monospace',
    theme: {
      background: '#0b1020',
      foreground: '#d7f7d4'
    },
    scrollback: 5000,
    convertEol: true
  })
  fitAddon = new FitAddon()
  xterm.loadAddon(fitAddon)
  xterm.open(terminalOutputRef.value)
  fitAddon.fit()
  xterm.focus()

  xterm.onData((data) => {
    if (terminalConnected.value && terminalSocket.value) {
      terminalSocket.value.send(data)
    }
  })
}

function disposeTerminal() {
  if (xterm) {
    xterm.dispose()
    xterm = null
  }
  fitAddon = null
}

function openTerminal(server) {
  if (!server.id) {
    showError('未找到服务器信息')
    return
  }

  closeTerminalSocket()
  terminalServer.value = server
  terminalConnecting.value = true
  terminalConnected.value = false
  showTerminalModal.value = true
  requestAnimationFrame(() => {
    initTerminal()
    appendTerminalOutput(`[connecting] 正在连接 ${server.user}@${server.host}:${server.port} ...\r\n`)
  })

  const wsProtocol = location.protocol === 'https:' ? 'wss' : 'ws'
  const wsUrl = `${wsProtocol}://${location.host}/api/servers/${server.id}/terminal/ws`
  const socket = new WebSocket(wsUrl)
  terminalSocket.value = socket

  if (terminalConnectTimeout.value) {
    clearTimeout(terminalConnectTimeout.value)
  }
  terminalConnectTimeout.value = setTimeout(() => {
    if (!terminalConnected.value && terminalConnecting.value) {
      terminalConnecting.value = false
      appendTerminalOutput('\n[error] 终端握手超时。请确认：1) 后端已重启；2) /api/servers/:id/terminal/ws 路由已生效；3) 当前登录会话有效。\n')
      closeTerminalSocket()
    }
  }, 5000)

  socket.onopen = () => {
    if (terminalConnectTimeout.value) {
      clearTimeout(terminalConnectTimeout.value)
      terminalConnectTimeout.value = null
    }
    terminalConnecting.value = false
    terminalConnected.value = true
    appendTerminalOutput(`[connected] 已连接到 ${server.user}@${server.host}:${server.port}\r\n`)
    focusTerminal()
  }

  socket.onmessage = (event) => {
    appendTerminalOutput(event.data)
  }

  socket.onerror = () => {
    if (terminalConnectTimeout.value) {
      clearTimeout(terminalConnectTimeout.value)
      terminalConnectTimeout.value = null
    }
    terminalConnecting.value = false
    terminalConnected.value = false
    appendTerminalOutput('\r\n[error] 终端连接失败。若浏览器提示 websocket 在建立前关闭，通常表示后端路由未生效、会话认证失败，或服务尚未重启。\r\n')
  }

  socket.onclose = () => {
    if (terminalConnectTimeout.value) {
      clearTimeout(terminalConnectTimeout.value)
      terminalConnectTimeout.value = null
    }
    terminalConnecting.value = false
    terminalConnected.value = false
    appendTerminalOutput('\r\n[closed] 终端连接已关闭\r\n')
  }
}

function closeTerminalSocket() {
  if (terminalConnectTimeout.value) {
    clearTimeout(terminalConnectTimeout.value)
    terminalConnectTimeout.value = null
  }
  if (terminalSocket.value) {
    try { terminalSocket.value.close() } catch {}
    terminalSocket.value = null
  }
}

function closeTerminalModal() {
  closeTerminalSocket()
  disposeTerminal()
  showTerminalModal.value = false
  terminalConnected.value = false
  terminalConnecting.value = false
}

function clearTerminalOutput() {
  if (xterm) {
    xterm.clear()
    focusTerminal()
  }
}

onUnmounted(() => {
  closeTerminalSocket()
  disposeTerminal()
})

function getServerStatusText(status) {
  const statusMap = {
    'online': '在线',
    'offline': '离线',
    'unknown': '未知'
  }
  return statusMap[status] || status
}

function showSuccess(message) {
  errorHandler.handleSuccess(message)
}

function showError(message) {
  errorHandler.handleWarning(message)
}
</script>

<style scoped>
.build-content {
  margin-left: 260px;
  padding: 80px 20px 20px;
  min-height: 100vh;
  background: var(--bg-primary);
}

.content-header {
  margin-bottom: 30px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-title h1 {
  color: var(--text-primary);
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 8px;
}

.header-title p {
  color: var(--text-tertiary);
  font-size: 14px;
  margin: 0;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 10px 18px;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s ease;
}

.btn-primary {
  background: var(--color-primary);
  color: white;
}

.btn-primary:hover {
  background: var(--color-primary-dark);
  transform: translateY(-2px);
}

.btn-secondary {
  background: var(--surface-primary);
  color: var(--text-secondary);
  border: 1px solid var(--border-primary);
}

.btn-secondary:hover {
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.btn-outline {
  background: transparent;
  color: var(--color-primary);
  border: 1px solid var(--color-primary);
}

.btn-outline:hover {
  background: var(--color-primary);
  color: white;
}

.btn-icon {
  font-size: 14px;
}

.servers-stats {
  margin-bottom: 20px;
}

.servers-count {
  color: var(--color-primary-light);
  font-size: 0.95rem;
}

.status-indicator {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-right: 6px;
}

.status-indicator.status-online {
  background: var(--color-success);
  border: 1px solid var(--color-success);
}

.status-indicator.status-offline {
  background: var(--color-danger);
  border: 1px solid var(--color-danger);
}

.status-indicator.status-unknown {
  background: var(--text-secondary);
  border: 1px solid var(--text-tertiary);
}

.status-badge {
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
}

.status-badge.status-online {
  background: rgba(0, 0, 0, 0.04);
  color: var(--color-success);
  border: 1px solid var(--color-success);
}

.status-badge.status-offline {
  background: rgba(0, 0, 0, 0.04);
  color: var(--color-danger);
  border: 1px solid var(--color-danger);
}

.status-badge.status-unknown {
  background: rgba(0, 0, 0, 0.03);
  color: var(--text-secondary);
  border: 1px solid var(--text-tertiary);
}

.table-actions {
  display: flex;
  gap: 6px;
}

.action-btn {
  padding: 6px 8px;
  border: 1px solid var(--color-primary);
  background: transparent;
  color: var(--color-primary);
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s ease;
}

.action-btn:hover {
  background: var(--color-primary);
  color: white;
}

.action-btn.primary {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.action-btn.primary:hover {
  background: var(--color-primary);
  color: white;
}

.action-btn.secondary {
  border-color: var(--text-secondary);
  color: var(--text-secondary);
}

.action-btn.secondary:hover {
  background: var(--text-secondary);
  color: var(--text-primary);
}

.action-btn.warning {
  border-color: var(--color-danger);
  color: var(--color-danger);
}

.action-btn.info {
  border-color: var(--color-info);
  color: var(--color-info);
}

.action-btn.info:hover {
  background: var(--color-info);
  color: white;
}

.action-btn.warning:hover {
  background: var(--color-danger);
  color: var(--text-primary);
}

.action-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* Modal 样式 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  backdrop-filter: blur(4px);
}

.modal-content {
  background: var(--surface-primary);
  border-radius: 12px;
  width: 90%;
  max-width: 600px;
  max-height: 90vh;
  overflow: hidden;
  box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
}

.login-modal {
  max-width: 900px;
}

.terminal-modal .modal-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.login-summary {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 18px;
}

.login-item {
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--surface-secondary);
  border: 1px solid var(--border-primary);
}

.login-item span {
  display: block;
  margin-bottom: 6px;
  color: var(--text-tertiary);
  font-size: 12px;
}

.login-item strong {
  color: var(--text-primary);
  font-size: 14px;
}

.login-command-block label {
  display: block;
  margin-bottom: 8px;
  color: var(--text-primary);
  font-size: 13px;
  font-weight: 600;
}

.terminal-screen {
  min-height: 360px;
  max-height: 52vh;
  overflow: auto;
  padding: 8px;
  border-radius: 10px;
  background: #0b1020;
  border: 1px solid var(--border-primary);
  outline: none;
  cursor: text;
  box-shadow: inset 0 0 0 1px rgba(255,255,255,0.03);
}

.terminal-screen :deep(.xterm),
.terminal-screen :deep(.xterm-viewport) {
  height: 100%;
}

.terminal-status.connected { color: var(--color-success); }
.terminal-status.connecting { color: var(--color-warning); }
.terminal-status.disconnected { color: var(--color-danger); }

.login-command {
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  color: var(--text-primary);
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 12px;
  line-height: 1.6;
  word-break: break-all;
}

.login-note {
  margin: 10px 0 0;
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 1.6;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid var(--border-primary);
  background: var(--surface-primary);
}

.modal-header h3 {
  margin: 0;
  font-size: 1.2rem;
  color: var(--text-primary);
  font-weight: 600;
}

.modal-close {
  background: transparent;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: var(--text-tertiary);
  line-height: 1;
  padding: 4px;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.modal-close:hover {
  color: var(--text-primary);
  background: var(--surface-secondary);
}

.modal-body {
  padding: 24px;
  background: var(--surface-primary);
}

.modal-footer {
  padding: 20px 24px;
  border-top: 1px solid var(--border-primary);
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  background: var(--surface-primary);
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: var(--text-primary);
  font-size: 14px;
}

.form-control {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--border-primary);
  border-radius: 6px;
  font-size: 14px;
  background: var(--bg-primary);
  color: var(--text-primary);
  transition: all 0.2s ease;
}

.form-control:focus {
  outline: none;
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(0, 102, 255, 0.1);
  background: var(--bg-primary);
}

.form-control::placeholder {
  color: var(--text-tertiary);
}

.form-help {
  display: block;
  margin-top: 6px;
  font-size: 12px;
  color: var(--text-tertiary);
}

/* 响应式设计 */
@media (max-width: 768px) {
  .build-content {
    margin-left: 0;
    padding: 70px 15px 15px;
  }
  
  .content-header {
    flex-direction: column;
    align-items: stretch;
    gap: 15px;
  }
  
  .header-actions {
    flex-direction: column;
    align-items: stretch;
  }
  
  .form-row {
    grid-template-columns: 1fr;
  }

  .login-summary {
    grid-template-columns: 1fr;
  }

}
</style>
