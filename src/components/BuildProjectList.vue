<template>
  <main class="build-content">
    <div class="content-header">
      <div class="header-title">
        <h1>构建管理</h1>
        <p>统一管理构建、默认分支和构建入口。</p>
      </div>
      <div class="header-actions">
        <!-- <button class="btn btn-secondary" @click="manageServers">
          <span class="btn-icon">🖥️</span>
          <span>管理服务器</span>
        </button> -->
        <!-- <button class="btn btn-primary" @click="showCreateModal = true">
          <span class="btn-icon">📁</span>
          <span>创建项目</span>
        </button> -->
      </div>
    </div>

    <div class="content-body">
      <div class="overview-strip">
        <div class="overview-card">
          <span class="overview-label">项目总数</span>
          <strong>{{ projects.length }}</strong>
        </div>
        <div class="overview-card">
          <span class="overview-label">活跃项目</span>
          <strong>{{ activeProjectCount }}</strong>
        </div>
        <div class="overview-card">
          <span class="overview-label">异常项目</span>
          <strong>{{ errorProjectCount }}</strong>
        </div>
      </div>

      <div class="table-panel">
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
              <span class="project-dot" :class="`status-${item.status}`"></span>
              <div class="project-name-block">
                <!-- <span class="project-name-text">{{ item.name }}</span> -->
                <!-- <span v-if="item.description" class="project-desc">{{ item.description }}</span> -->
                <router-link :to="`/build/${item.name}`" class="project-link">
                  {{ item.name }}
                </router-link>
              </div>
            </div>
          </template> 
        <template #status="{ item }">
          <span class="status-badge" :class="`status-${item.status}`">
            {{ getStatusText(item.status) }}
          </span>
        </template>
        
        <template #created_at="{ value }">
          {{ formatDate(value) }}
        </template>
         <template #description="{ item }">
            <div class="project-name-cell">
              <!-- <span class="project-dot" :class="`status-${item.status}`"></span> -->
              <div class="project-name-block">
                <!-- <span class="project-name-text">{{ item.name }}</span> -->
                <span v-if="item.description" class="project-desc">{{ item.description }}</span>
              </div>
            </div>
          </template>
        <template #item-actions="{ item }">
          <div class="table-actions">
            <button class="action-btn primary" @click="viewProjectBuilds(item)" title="查看构建">
              🔨
            </button>
            <!-- <button class="action-btn secondary" @click="editProject(item)" title="编辑">
              ✏️
            </button>
            <button class="action-btn warning" @click="deleteProject(item)" title="删除">
              🗑️
            </button> -->
          </div>
        </template>
        </DataTable>
      </div>

      <!-- 创建项目模态框 -->
      <CreateProjectModal
        :show="showCreateModal"
        @close="showCreateModal = false"
        @created="onProjectCreated"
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

const activeProjectCount = computed(() => projects.value.filter((item) => item.status === 'active').length)
const errorProjectCount = computed(() => projects.value.filter((item) => item.status === 'error').length)

// 表格列定义
const tableColumns = ref([
  { key: 'name', title: '项目名称', sortable: true },
//   { key: 'repo', title: '仓库地址', sortable: false },
  { key: 'tag', title: '默认分支', sortable: true },
  { key: 'status', title: '状态', sortable: true },
  { key: 'created_at', title: '创建时间', sortable: true },
  { key: 'description', title: '描述', sortable: true },
  { key: 'item-actions', title: '操作', sortable: false }
])

const loadProjects = async () => {
  loading.value = true
  try {
    const result = await apiWrapper.get(projectsAPI.getProjects())
    // Projects loaded successfully
    if (result.success) {
      // 正确提取 projects 数组
      const data = result.data
      const projectList = data?.projects || data?.data?.projects || (Array.isArray(data) ? data : [])
      // Project list extracted
      projects.value = projectList
      // Projects assigned to reactive variable
    }
  } catch (error) {
    // Error handled by errorHandler utility
  } finally {
    loading.value = false
  }
}

const viewProjectBuilds = (project) => {
  const projectName = project.name || project.id || 'unknown'
  // Navigating to build history
  router.push(`/build/${projectName}`)
}

const editProject = (project) => {
  // Opening project editor
  router.push(`/projects/${project.name || project.id}/config`)
}

const deleteProject = async (project) => {
  if (!confirm(`确定要删除项目 "${project.name}" 吗？此操作不可恢复。`)) {
    return
  }

  const result = await apiWrapper.delete(
    projectsAPI.deleteProject(project.id),
    '项目删除成功'
  )
  
  if (result.success) {
    await loadProjects()
  }
}

const manageServers = () => {
  errorHandler.handleInfo('服务器管理功能开发中...')
}

const onProjectCreated = async (newProject) => {
  await loadProjects()
  errorHandler.handleSuccess('项目创建成功！')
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
    'inactive': '非活跃',
    'error': '错误'
  }
  return statusMap[status] || '未知'
}

const formatDate = (date) => {
  if (!date) return '-'
  return new Date(date).toLocaleString('zh-CN')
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
  transition: background-color 0.25s ease, color 0.25s ease;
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
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 8px;
}

.header-title p {
  color: var(--text-secondary);
  font-size: 14px;
  margin: 0;
}

.content-body {
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: 20px;
  border-radius: 18px;
  background: var(--bg-secondary);
  border: 1px solid var(--border-primary);
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.overview-strip {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.overview-card {
  padding: 16px 18px;
  border-radius: 14px;
  background: var(--surface-secondary);
  border: 1px solid var(--border-secondary);
}

.overview-label {
  display: block;
  margin-bottom: 8px;
  color: var(--text-tertiary);
  font-size: 12px;
}

.overview-card strong {
  color: var(--text-primary);
  font-size: 24px;
}

.table-panel {
  border-radius: 14px;
  overflow: hidden;
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.table-panel :deep(.data-table-container) {
  border: none;
  border-radius: 14px;
  box-shadow: none;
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

.btn-icon {
  font-size: 14px;
}

.project-link {
  color: var(--color-primary);
  text-decoration: none;
  font-weight: 500;
  transition: color 0.2s ease;
}

.project-link:hover {
  color: var(--color-primary-dark);
  text-decoration: underline;
}

.project-name-cell {
  display: inline-flex;
  align-items: flex-start;
  gap: 10px;
}

.project-name-block {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.project-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--text-tertiary);
}

.project-dot.status-active {
  background: var(--color-success);
}

.project-dot.status-inactive {
  background: var(--text-tertiary);
}

.project-dot.status-error {
  background: var(--color-danger);
}

.project-name-text {
  color: var(--text-primary);
  font-weight: 600;
}

.project-desc {
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.status-badge {
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-badge.status-active {
  background: color-mix(in srgb, var(--color-success) 15%, transparent);
  color: var(--color-success);
  border: 1px solid color-mix(in srgb, var(--color-success) 50%, var(--border-primary));
}

.status-badge.status-inactive {
  background: color-mix(in srgb, var(--surface-secondary) 85%, transparent);
  color: var(--text-tertiary);
  border: 1px solid var(--border-secondary);
}

.status-badge.status-error {
  background: color-mix(in srgb, var(--color-danger) 15%, transparent);
  color: var(--color-danger);
  border: 1px solid color-mix(in srgb, var(--color-danger) 50%, var(--border-primary));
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
  border-color: var(--text-tertiary);
  color: var(--text-tertiary);
}

.action-btn.secondary:hover {
  background: var(--text-tertiary);
  color: white;
}

.action-btn.warning {
  border-color: var(--color-danger);
  color: var(--color-danger);
}

.action-btn.warning:hover {
  background: var(--color-danger);
  color: white;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .build-content {
    margin-left: 0;
    padding: 70px 15px 15px;
  }

  .content-header {
    flex-direction: column;
  }

  .overview-strip {
    grid-template-columns: 1fr;
  }

  .content-body {
    padding: 14px;
  }
  
  .header-actions {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
