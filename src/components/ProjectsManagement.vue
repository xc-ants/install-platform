<template>
  <main class="build-content" :style="pageThemeStyle">
    <div class="content-header">
      <div class="header-title">
        <h1>🔨 项目管理</h1>
        <p>查看项目基础信息，并在配置页或构建页继续操作。</p>
      </div>
      <div class="header-actions">
        <!-- <button class="btn btn-secondary" @click="manageServers">
          <span class="btn-icon">🖥️</span>
          <span>管理服务器</span>
        </button> -->
        <button class="btn btn-primary" @click="showCreateModal = true">
          <span class="btn-icon">📁</span>
          <span>创建项目</span>
        </button>
      </div>
    </div>

    <div class="content-body" :style="contentThemeStyle">
      <div class="summary-strip">
        <div class="summary-card">
          <span>项目总数</span>
          <strong>{{ projects.length }}</strong>
        </div>
        <div class="summary-card">
          <span>默认主分支</span>
          <strong>{{ projects[0]?.tag || 'master' }}</strong>
        </div>
        <div class="summary-card">
          <span>当前入口</span>
          <strong>配置 / 构建分离</strong>
        </div>
      </div>

      <DataTable
        :data="projects"
        :columns="tableColumns"
        :loading="loading"
        @refresh="loadProjects"
        @sort="handleSort"
        @search="handleSearch"
      >
        <template #name="{ item }">
          <div class="project-name-cell">
            <router-link :to="`/projects/${item.name}/config`" class="project-link">
              {{ item.name }}
            </router-link>
            <!-- <div v-if="item.description" class="project-desc">{{ item.description }}</div> -->
          </div>
        </template>
        
        <template #bucket="{ item }">
          <span class="bucket-tag">{{ item.bucket || '-' }}</span>
        </template>
        
        <template #repo="{ item }">
          <span class="repo-text" :title="item.repo">{{ item.repo }}</span>
        </template>
        
        <template #tag="{ item }">
          <span class="tag-badge">{{ item.tag || 'master' }}</span>
        </template>
        
        <template #clone_path="{ item }">
          <span class="clone-path" :title="item.clone_path">{{ item.clone_path || '-' }}</span>
        </template>
        
        <template #server="{ item }">
          <span class="server-tag">{{ item.server || '未配置' }}</span>
        </template>
        
        <template #services="{ item }">
          <span class="services-count">{{ item.services || 0 }}</span>
        </template>
        
        <template #created_at="{ value }">
          {{ formatDate(value) }}
        </template>
        
        <template #status="{ item }">
          <span class="status-badge" :class="`status-${item.status}`">
            {{ getStatusText(item.status) }}
          </span>
        </template>
        <template #description="{ item }">
          <div class="project-name-cell">
            <!-- <router-link :to="`/projects/${item.name}/config`" class="project-link">
              {{ item.name }}
            </router-link> -->
            <div v-if="item.description" class="project-desc">{{ item.description }}</div>
          </div>
        </template>
        <template #item-actions="{ item }">
          <div class="table-actions">
            <button class="action-btn primary" @click="viewProjectBuilds(item)" title="查看构建">
              🔨
            </button>
            <button class="action-btn secondary" @click="editProject(item)" title="编辑">
              ✏️
            </button>
            <button class="action-btn warning" @click="deleteProject(item)" title="删除">
              🗑️
            </button>
          </div>
        </template>
      </DataTable>

      <!-- 创建/编辑项目模态框 -->
      <CreateProjectModal
        :show="showCreateModal"
        :project="editingProject"
        @close="closeProjectModal"
        @created="onProjectCreated"
        @updated="onProjectUpdated"
      />
    </div>
  </main>
</template>

<script setup>
import { computed, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { projectsAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'
import CreateProjectModal from './CreateProjectModal.vue'

const router = useRouter()

const projects = ref([])
const loading = ref(false)
const showCreateModal = ref(false)
const editingProject = ref(null)

const pageThemeStyle = computed(() => ({
  backgroundColor: 'var(--bg-primary)',
  color: 'var(--text-primary)'
}))

const contentThemeStyle = computed(() => ({
  backgroundColor: 'var(--bg-secondary)',
  borderColor: 'var(--border-primary)',
  color: 'var(--text-primary)'
}))

const tableColumns = ref([
  { key: 'name', title: '项目名称', sortable: true },
  { key: 'bucket', title: '存储桶', sortable: true },
  { key: 'repo', title: '仓库地址', sortable: false },
  { key: 'tag', title: '分支', sortable: true },
  { key: 'clone_path', title: '克隆路径', sortable: false },
//   { key: 'server', title: '服务器', sortable: false },
//   { key: 'services', title: '服务数', sortable: true },
  { key: 'created_at', title: '创建时间', sortable: true },
  { key: 'description', title: '描述', sortable: true },
  { key: 'item-actions', title: '操作', sortable: false }
])

const loadProjects = async () => {
  // Starting to load projects
  loading.value = true
  try {
    // Calling projects API
    const result = await apiWrapper.get(projectsAPI.getProjects())
    // API response received
    if (result.success) {
      // 正确提取 projects 数组
      const data = result.data
      projects.value = data?.projects || data?.data?.projects || (Array.isArray(data) ? data : [])
      // Projects assigned to reactive variable
    }
  } catch (error) {
    // Error handled by errorHandler utility
  } finally {
    loading.value = false
  }
}

const manageServers = () => {
  router.push('/manage')
}

const viewProjectBuilds = (project) => {
  router.push(`/build/${project.name}`)
}

const editProject = (project) => {
  editingProject.value = project
  showCreateModal.value = true
}

const closeProjectModal = () => {
  showCreateModal.value = false
  editingProject.value = null
}

const deleteProject = async (project) => {
  if (!confirm(`确定要删除项目 "${project.name}" 吗？此操作不可恢复。`)) {
    return
  }

  const result = await apiWrapper.delete(
    projectsAPI.deleteProject(project.name),
    '项目删除成功'
  )
  
  if (result.success) {
    await loadProjects()
  }
}

const handleSort = ({ key, order }) => {
  // Sorting data
}

const handleSearch = (query) => {
  // Searching data
}

const getStatusText = (status) => {
  const statusMap = {
    'active': '活跃',
    'inactive': '未活跃',
    'building': '构建中',
    'pending': '等待中',
    'cancelled': '已取消'
  }
  return statusMap[status] || status
}

const formatDate = (date) => {
  if (!date) return '-'
  return new Date(date).toLocaleString('zh-CN')
}

const onProjectCreated = async () => {
  await loadProjects()
  errorHandler.handleSuccess('项目创建成功！')
}

const onProjectUpdated = async () => {
  await loadProjects()
  errorHandler.handleSuccess('项目更新成功！')
}

onMounted(() => {
  loadProjects()
})
</script>

<style scoped>
.build-content {
  margin-left: 260px;
  padding: 80px 20px 20px;
  min-height: 100vh;
  background: var(--bg-primary);
  color: var(--text-primary);
}

.content-header {
  margin-bottom: 30px;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
}

.header-title h1 {
  color: var(--text-primary);
  font-size: 28px;
  margin-bottom: 8px;
  font-weight: 600;
}

.header-title p {
  color: var(--text-secondary);
  font-size: 16px;
  margin: 0;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  transition: all 0.2s ease;
  text-decoration: none;
}

.btn-icon {
  font-size: 16px;
}

.btn-primary {
  background: var(--color-success);
  color: white;
}

.btn-primary:hover {
  background: color-mix(in srgb, var(--color-success) 85%, black);
}

.btn-secondary {
  background: var(--color-primary);
  color: white;
}

.btn-secondary:hover {
  background: var(--color-primary-dark);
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

.content-body {
  background: var(--bg-secondary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  padding: 24px;
  min-height: calc(100vh - 200px);
}

.summary-strip {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 20px;
}

.summary-card {
  padding: 14px 16px;
  border-radius: 12px;
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
}

.summary-card span {
  display: block;
  margin-bottom: 8px;
  color: var(--text-tertiary);
  font-size: 12px;
}

.summary-card strong {
  color: var(--text-primary);
  font-size: 16px;
}

.content-body :deep(.data-table-container) {
  background: var(--surface-primary) !important;
  border-color: var(--border-primary) !important;
}

.content-body :deep(.table-header),
.content-body :deep(.data-table th),
.content-body :deep(.pagination) {
  background: var(--surface-secondary) !important;
}

.content-body :deep(.search-input) {
  background: var(--bg-primary) !important;
  color: var(--text-primary) !important;
  border-color: var(--border-secondary) !important;
}

.content-body :deep(.data-table tbody tr:hover) {
  background: var(--surface-secondary) !important;
}

/* 项目标签样式 */
.project-link {
  color: var(--color-primary);
  text-decoration: none;
  font-weight: 500;
  padding: 4px 8px;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.project-name-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.project-desc {
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.project-link:hover {
  background: color-mix(in srgb, var(--color-primary) 12%, transparent);
  color: var(--color-primary-dark);
}

.bucket-tag {
  background: var(--color-success);
  color: white;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
}

.repo-text {
  font-family: monospace;
  font-size: 12px;
  color: var(--text-primary);
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}

.tag-badge {
  background: var(--color-warning);
  color: var(--bg-primary);
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: bold;
}

.clone-path {
  font-family: monospace;
  font-size: 12px;
  color: var(--text-primary);
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}

.server-tag {
  background: var(--color-info);
  color: white;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
}

.services-count {
  background: var(--color-primary-light);
  color: white;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: bold;
}

.status-badge {
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-active {
  background: var(--color-success);
  color: white;
}

.status-inactive {
  background: var(--text-tertiary);
  color: white;
}

.status-building {
  background: var(--color-primary);
  color: white;
}

.status-pending {
  background: var(--color-warning);
  color: var(--bg-primary);
}

.status-cancelled {
  background: var(--color-danger);
  color: white;
}

.table-actions {
  display: flex;
  gap: 6px;
}

.action-btn {
  padding: 6px 8px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s ease;
}

.action-btn.primary {
  background: var(--color-primary);
  color: white;
}

.action-btn.primary:hover {
  background: var(--color-primary-dark);
}

.action-btn.secondary {
  background: var(--text-tertiary);
  color: white;
}

.action-btn.secondary:hover {
  background: color-mix(in srgb, var(--text-tertiary) 82%, black);
}

.action-btn.warning {
  background: var(--color-warning);
  color: var(--bg-primary);
}

.action-btn.warning:hover {
  background: color-mix(in srgb, var(--color-warning) 85%, black);
}

/* 响应式设计 */
@media (max-width: 768px) {
  .build-content {
    margin-left: 0;
    padding: 20px 16px;
  }
  
  .content-header {
    margin-bottom: 24px;
  }
  
  .header-title h1 {
    font-size: 24px;
  }
  
  .header-actions {
    flex-direction: column;
    align-items: stretch;
  }

  .summary-strip {
    grid-template-columns: 1fr;
  }
  
  .btn {
    justify-content: center;
  }
}
</style>
