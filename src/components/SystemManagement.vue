<template>
  <main class="manage-content">
    <div class="content-header">
      <div class="header-title">
        <h1>系统管理</h1>
        <p>管理系统配置和用户权限</p>
      </div>
    </div>

    <div class="content-body">
      <!-- 系统统计卡片 -->
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-icon users">
            <span>👥</span>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ systemStats.userCount || 0 }}</div>
            <div class="stat-label">总用户数</div>
          </div>
        </div>
        
        <div class="stat-card">
          <div class="stat-icon active">
            <span>✅</span>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ systemStats.activeUserCount || 0 }}</div>
            <div class="stat-label">活跃用户</div>
          </div>
        </div>
        
        <div class="stat-card">
          <div class="stat-icon projects">
            <span>📁</span>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ systemStats.projectCount || 0 }}</div>
            <div class="stat-label">项目总数</div>
          </div>
        </div>
        
        <div class="stat-card">
          <div class="stat-icon builds">
            <span>🔨</span>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ systemStats.buildCount || 0 }}</div>
            <div class="stat-label">构建总数</div>
          </div>
        </div>
      </div>

      <!-- 管理选项卡 -->
      <div class="management-tabs">
        <div class="tab-header">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            :class="['tab-btn', { active: activeTab === tab.key }]"
            @click="activeTab = tab.key"
          >
            <span class="tab-icon">{{ tab.icon }}</span>
            <span class="tab-label">{{ tab.label }}</span>
          </button>
        </div>

        <div class="tab-content">
          <!-- 用户管理 -->
          <div v-if="activeTab === 'users'" class="tab-panel">
            <div class="panel-header">
              <h3>用户管理</h3>
              <button v-if="isAdmin" class="btn btn-primary" @click="openCreateUserModal">
                <span class="btn-icon">➕</span>
                新建用户
              </button>
            </div>
            
            <!-- 非管理员提示 -->
            <div v-if="!isAdmin" class="permission-notice">
              <span class="notice-icon">🔒</span>
              <span>您没有用户管理权限，仅管理员可以管理用户</span>
            </div>
            
            <DataTable
              v-if="isAdmin"
              :data="users"
              :columns="userColumns"
              :loading="loadingUsers"
              @refresh="loadUsers"
              @sort="handleSort"
              @search="handleSearch"
            >
              <template #role="{ item }">
                <span class="role-badge" :class="`role-${item.role}`">
                  {{ getRoleText(item.role) }}
                </span>
              </template>
              
              <template #status="{ item }">
                <span class="status-badge" :class="`status-${item.status}`">
                  {{ getUserStatusText(item.status) }}
                </span>
              </template>
              
              <template #created_at="{ value }">
                {{ formatDate(value) }}
              </template>
              
              <template #item-actions="{ item }">
                <div class="table-actions">
                  <button class="action-btn edit" @click="editUser(item)" title="编辑">
                    ✏️
                  </button>
                  <button class="action-btn reset" @click="resetUserPassword(item)" title="重置密码">
                    🔑
                  </button>
                  <button class="action-btn toggle" @click="toggleUserStatus(item)" :title="item.status === 'active' ? '禁用' : '启用'">
                    {{ item.status === 'active' ? '🔒' : '🔓' }}
                  </button>
                  <button 
                    class="action-btn delete" 
                    @click="deleteUser(item)" 
                    title="删除"
                    :disabled="item.id === currentUser?.id"
                  >
                    🗑️
                  </button>
                </div>
              </template>
            </DataTable>
          </div>

          <!-- 系统设置 -->
          <div v-if="activeTab === 'settings'" class="tab-panel">
            <div class="panel-header">
              <h3>系统设置</h3>
              <button class="btn btn-secondary" @click="loadSystemSettings">
                <span class="btn-icon">🔄</span>
                刷新设置
              </button>
            </div>
            
            <div class="settings-form">
              <div class="form-section">
                <h4>基本信息</h4>
                <div class="form-grid">
                  <div class="form-group">
                    <label>系统名称</label>
                    <input v-model="systemSettings.name" type="text" class="form-control" />
                  </div>
                  <div class="form-group">
                    <label>系统版本</label>
                    <input v-model="systemSettings.version" type="text" class="form-control" readonly />
                  </div>
                </div>
              </div>
              
              <div class="form-section">
                <h4>安全设置</h4>
                <div class="form-grid">
                  <div class="form-group">
                    <label>默认用户配额</label>
                    <input v-model="systemSettings.defaultQuota" type="number" class="form-control" />
                  </div>
                  <div class="form-group">
                    <label>会话超时(分钟)</label>
                    <input v-model="systemSettings.sessionTimeout" type="number" class="form-control" />
                  </div>
                </div>
              </div>
              
              <div class="form-actions">
                <button class="btn btn-primary" @click="saveSystemSettings" :disabled="savingSettings">
                  <span class="btn-icon">💾</span>
                  {{ savingSettings ? '保存中...' : '保存设置' }}
                </button>
              </div>
            </div>
          </div>

          <!-- 系统监控 -->
          <div v-if="activeTab === 'monitor'" class="tab-panel">
            <div class="panel-header">
              <h3>系统监控</h3>
              <div class="monitor-actions">
                <button class="btn btn-secondary" @click="refreshMonitor">
                  <span class="btn-icon">🔄</span>
                  刷新
                </button>
                <button class="btn btn-secondary" @click="systemHealth">
                  <span class="btn-icon">🔍</span>
                  健康检查
                </button>
              </div>
            </div>
            
            <div class="monitor-grid">
              <div class="monitor-card">
                <h4>系统状态</h4>
                <div class="status-info">
                  <div class="status-item">
                    <span class="status-label">运行状态:</span>
                    <span class="status-value success">正常运行</span>
                  </div>
                  <div class="status-item">
                    <span class="status-label">运行时间:</span>
                    <span class="status-value">{{ getUptime() }}</span>
                  </div>
                  <div class="status-item">
                    <span class="status-label">系统可用性:</span>
                    <span class="status-value">99.9%</span>
                  </div>
                </div>
              </div>
              
              <div class="monitor-card">
                <h4>资源使用</h4>
                <div class="resource-info">
                  <div class="resource-item">
                    <span class="resource-label">CPU使用率:</span>
                    <div class="progress-bar">
                      <div class="progress-fill" :style="{ width: systemStats.cpuUsage + '%' }"></div>
                    </div>
                    <span class="resource-value">{{ systemStats.cpuUsage }}%</span>
                  </div>
                  <div class="resource-item">
                    <span class="resource-label">内存使用率:</span>
                    <div class="progress-bar">
                      <div class="progress-fill" :style="{ width: systemStats.memoryUsage + '%' }"></div>
                    </div>
                    <span class="resource-value">{{ systemStats.memoryUsage }}%</span>
                  </div>
                  <div class="resource-item">
                    <span class="resource-label">磁盘使用率:</span>
                    <div class="progress-bar">
                      <div class="progress-fill" :style="{ width: systemStats.diskUsage + '%' }"></div>
                    </div>
                    <span class="resource-value">{{ systemStats.diskUsage }}%</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 创建/编辑用户模态框 -->
      <CreateUserModal
        :show="showCreateUserModal"
        :edit-user="editingUser"
        @close="closeUserModal"
        @created="onUserCreated"
        @updated="onUserUpdated"
      />
    </div>
  </main>
</template>

<script setup>
import { ref, onMounted, reactive, computed } from 'vue'
import { usersAPI, systemAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'
import CreateUserModal from './CreateUserModal.vue'

const activeTab = ref('users')
const loadingUsers = ref(false)
const savingSettings = ref(false)
const showCreateUserModal = ref(false)
const editingUser = ref(null)
const currentUser = ref(null)

// 检查当前用户是否是管理员
const isAdmin = computed(() => currentUser.value?.role === 'admin')

const systemStats = reactive({
  userCount: 0,
  activeUserCount: 0,
  projectCount: 0,
  buildCount: 0,
  cpuUsage: 25,
  memoryUsage: 45,
  diskUsage: 60
})

const users = ref([])
const systemSettings = reactive({
  name: 'RM构建系统',
  version: 'v2.1.0',
  defaultQuota: 10,
  sessionTimeout: 120
})

const tabs = [
  { key: 'users', label: '用户管理', icon: '👥' },
  { key: 'settings', label: '系统设置', icon: '⚙️' },
  { key: 'monitor', label: '系统监控', icon: '📊' }
]

// 用户表格列定义
const userColumns = ref([
  { key: 'username', title: '用户名', sortable: true },
  { key: 'email', title: '邮箱', sortable: true },
  { key: 'role', title: '角色', sortable: true },
  { key: 'status', title: '状态', sortable: true },
  { key: 'created_at', title: '创建时间', sortable: true },
  { key: 'item-actions', title: '操作', sortable: false }
])

const loadSystemStats = async () => {
  const result = await apiWrapper.get(systemAPI.getSystemStats())
  if (result.success) {
    Object.assign(systemStats, result.data?.data || result.data)
  }
}

const loadUsers = async () => {
  loadingUsers.value = true
  try {
    const result = await apiWrapper.get(usersAPI.getUsers())
    if (result.success) {
      users.value = result.data?.data?.users || result.data?.users || result.data || []
    }
  } finally {
    loadingUsers.value = false
  }
}

const loadSystemSettings = async () => {
  const result = await apiWrapper.get(systemAPI.getSystemInfo())
  if (result.success) {
    Object.assign(systemSettings, result.data?.data?.settings || result.data?.settings || result.data)
  }
}

const saveSystemSettings = async () => {
  savingSettings.value = true
  try {
    const result = await apiWrapper.put(
      systemAPI.updateSystemConfig(systemSettings),
      '系统设置保存成功'
    )
    
    if (result.success) {
      await loadSystemSettings()
    }
  } finally {
    savingSettings.value = false
  }
}

const editUser = (user) => {
  editingUser.value = user
  showCreateUserModal.value = true
}

const openCreateUserModal = () => {
  editingUser.value = null
  showCreateUserModal.value = true
}

const resetUserPassword = async (user) => {
  const newPassword = prompt(`请输入用户 ${user.username} 的新密码:`)
  if (!newPassword) {
    return
  }
  
  if (newPassword.length < 6) {
    errorHandler.handleWarning('密码长度至少6个字符')
    return
  }

  const result = await apiWrapper.put(
    usersAPI.updateUser(user.id, { password: newPassword }),
    '密码重置成功'
  )
}

const toggleUserStatus = async (user) => {
  const newStatus = user.status === 'active' ? 'disabled' : 'active'
  const action = newStatus === 'active' ? '启用' : '禁用'
  
  if (!confirm(`确定要${action}用户 ${user.username} 吗？`)) {
    return
  }

  const result = await apiWrapper.put(
    usersAPI.updateUser(user.id, { status: newStatus }),
    `用户${action}成功`
  )
  
  if (result.success) {
    user.status = newStatus
  }
}

const deleteUser = async (user) => {
  if (!confirm(`确定要删除用户 ${user.username} 吗？此操作不可恢复。`)) {
    return
  }

  const result = await apiWrapper.delete(
    usersAPI.deleteUser(user.id),
    '用户删除成功'
  )
  
  if (result.success) {
    await loadUsers()
  }
}

const refreshMonitor = async () => {
  await loadSystemStats()
  errorHandler.handleSuccess('监控数据已刷新')
}

const systemHealth = async () => {
  const result = await apiWrapper.get(systemAPI.healthCheck())
  if (result.success) {
    errorHandler.handleSuccess('系统健康状态良好')
  }
}

const onUserCreated = async (newUser) => {
  await loadUsers()
  showCreateUserModal.value = false
  editingUser.value = null
  errorHandler.handleSuccess('用户创建成功！')
}

const onUserUpdated = async (updatedUser) => {
  await loadUsers()
  showCreateUserModal.value = false
  editingUser.value = null
  errorHandler.handleSuccess('用户更新成功！')
}

const closeUserModal = () => {
  showCreateUserModal.value = false
  editingUser.value = null
}

const handleSort = () => {}

const handleSearch = () => {}

const getUserStatusText = (status) => {
  const statusMap = {
    'active': '活跃',
    'disabled': '禁用',
    'inactive': '禁用',
    'suspended': '暂停'
  }
  return statusMap[status] || status
}

const getRoleText = (role) => {
  const roleMap = {
    'admin': '管理员',
    'operator': '操作员',
    'viewer': '观察者'
  }
  return roleMap[role] || role
}

const formatDate = (date) => {
  if (!date) return '-'
  return new Date(date).toLocaleString('zh-CN')
}

const getUptime = () => {
  // 模拟运行时间
  const days = 15
  const hours = 8
  const minutes = 32
  return `${days}天 ${hours}时 ${minutes}分`
}

// 加载当前用户信息
const loadCurrentUser = async () => {
  try {
    const result = await apiWrapper.get(usersAPI.getCurrentUser())
    if (result.success) {
      currentUser.value = result.data?.user || result.data
    }
  } catch {
    currentUser.value = null
  }
}

onMounted(() => {
  loadCurrentUser()
  loadSystemStats()
  loadUsers()
  loadSystemSettings()
})
</script>

<style scoped>
.manage-content {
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

/* 统计卡片 */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  padding: 20px;
  display: flex;
  align-items: center;
  gap: 16px;
  transition: all 0.3s ease;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
}

.stat-icon.users {
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-dark));
}

.stat-icon.active {
  background: linear-gradient(135deg, var(--color-success), color-mix(in srgb, var(--color-success) 85%, black));
}

.stat-icon.projects {
  background: linear-gradient(135deg, var(--color-danger), color-mix(in srgb, var(--color-danger) 85%, white));
}

.stat-icon.builds {
  background: linear-gradient(135deg, var(--color-info), var(--color-primary-light));
}

.stat-content {
  flex: 1;
}

.stat-number {
  font-size: 24px;
  font-weight: 700;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.stat-label {
  font-size: 12px;
  color: var(--text-secondary);
}

/* 选项卡 */
.management-tabs {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  overflow: hidden;
}

.tab-header {
  display: flex;
  background: var(--surface-secondary);
  border-bottom: 1px solid var(--border-primary);
}

.tab-btn {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 16px;
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.2s ease;
  font-size: 14px;
  font-weight: 500;
}

.tab-btn:hover {
  background: var(--surface-tertiary);
  color: var(--text-primary);
}

.tab-btn.active {
  background: var(--surface-primary);
  color: var(--text-primary);
  border-bottom: 2px solid var(--color-primary);
}

.tab-icon {
  font-size: 16px;
}

.tab-content {
  padding: 24px;
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.panel-header h3 {
  color: var(--text-primary);
  font-size: 18px;
  font-weight: 600;
  margin: 0;
}

.monitor-actions {
  display: flex;
  gap: 12px;
}

/* 表格操作 */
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

.action-btn.reset {
  border-color: var(--color-warning);
  color: var(--color-warning);
}

.action-btn.reset:hover {
  background: var(--color-warning);
  color: white;
}

.action-btn.toggle {
  border-color: var(--color-success);
  color: var(--color-success);
}

.action-btn.toggle:hover {
  background: var(--color-success);
  color: white;
}

.action-btn.delete {
  border-color: var(--color-danger);
  color: var(--color-danger);
}

.action-btn.delete:hover {
  background: var(--color-danger);
  color: white;
}

.status-badge {
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-badge.status-active {
  background: color-mix(in srgb, var(--color-success) 16%, transparent);
  color: var(--color-success);
  border: 1px solid color-mix(in srgb, var(--color-success) 45%, var(--border-primary));
}

.status-badge.status-inactive,
.status-badge.status-disabled {
  background: color-mix(in srgb, var(--surface-secondary) 82%, transparent);
  color: var(--text-tertiary);
  border: 1px solid var(--border-secondary);
}

.status-badge.status-suspended {
  background: color-mix(in srgb, var(--color-warning) 16%, transparent);
  color: var(--color-warning);
  border: 1px solid color-mix(in srgb, var(--color-warning) 45%, var(--border-primary));
}

/* 角色徽章 */
.role-badge {
  padding: 4px 10px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.role-badge.role-admin {
  background: color-mix(in srgb, var(--color-danger) 16%, transparent);
  color: var(--color-danger);
  border: 1px solid color-mix(in srgb, var(--color-danger) 35%, var(--border-primary));
}

.role-badge.role-operator {
  background: color-mix(in srgb, var(--color-success) 16%, transparent);
  color: var(--color-success);
  border: 1px solid color-mix(in srgb, var(--color-success) 35%, var(--border-primary));
}

.role-badge.role-viewer {
  background: color-mix(in srgb, var(--color-info) 16%, transparent);
  color: var(--color-info);
  border: 1px solid color-mix(in srgb, var(--color-info) 35%, var(--border-primary));
}

/* 设置表单 */
.settings-form {
  max-width: 800px;
}

.form-section {
  margin-bottom: 32px;
}

.form-section h4 {
  color: var(--text-primary);
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 16px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-primary);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-group label {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 500;
}

.form-control {
  padding: 10px 14px;
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  color: var(--text-secondary);
  font-size: 14px;
  transition: all 0.2s ease;
}

.form-control:focus {
  outline: none;
  border-color: var(--color-primary);
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.form-control:read-only {
  opacity: 0.6;
  cursor: not-allowed;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding-top: 24px;
  border-top: 1px solid var(--border-primary);
}

/* 监控面板 */
.monitor-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(400px, 1fr));
  gap: 24px;
}

.monitor-card {
  background: var(--surface-secondary);
  border: 1px solid var(--border-secondary);
  border-radius: 8px;
  padding: 20px;
}

.monitor-card h4 {
  color: var(--text-primary);
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 16px;
}

.status-info,
.resource-info {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.status-item,
.resource-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
}

.status-label,
.resource-label {
  color: var(--text-secondary);
  font-size: 14px;
}

.status-value {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 500;
}

.status-value.success {
  color: var(--color-success);
}

.resource-item {
  align-items: stretch;
  gap: 12px;
}

.progress-bar {
  flex: 1;
  height: 8px;
  background: var(--border-secondary);
  border-radius: 4px;
  overflow: hidden;
  margin: 0 8px;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--color-primary), var(--color-primary-dark));
  transition: width 0.3s ease;
}

.resource-value {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 500;
  min-width: 40px;
  text-align: right;
}

/* 按钮样式 */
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

.btn-primary:hover:not(:disabled) {
  background: var(--color-primary-dark);
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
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

.btn-icon {
  font-size: 14px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .manage-content {
    margin-left: 0;
    padding: 70px 15px 15px;
  }
  
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
  }
  
  .stat-card {
    padding: 16px;
  }
  
  .stat-icon {
    width: 40px;
    height: 40px;
    font-size: 16px;
  }
  
  .tab-header {
    flex-direction: column;
  }
  
  .tab-btn {
    padding: 12px;
  }
  
  .panel-header {
    flex-direction: column;
    gap: 12px;
    align-items: stretch;
  }
  
  .monitor-actions {
    justify-content: center;
  }
  
  .monitor-grid {
    grid-template-columns: 1fr;
  }
  
  .form-grid {
    grid-template-columns: 1fr;
  }
  
  .form-actions {
    flex-direction: column-reverse;
  }
}

/* 权限提示 */
.permission-notice {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 40px 24px;
  background: color-mix(in srgb, var(--color-warning) 14%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-warning) 35%, var(--border-primary));
  border-radius: 12px;
  color: var(--color-warning);
  font-size: 16px;
}

.permission-notice svg {
  width: 24px;
  height: 24px;
  fill: currentColor;
}
</style>
