<template>
  <main class="project-config-content">
    <div class="content-header">
      <div class="breadcrumb">
        <router-link to="/projects" class="breadcrumb-link">项目管理</router-link>
        <span class="breadcrumb-separator">/</span>
        <span class="breadcrumb-current">{{ project?.name || '项目配置' }}</span>
      </div>
    </div>

    <div class="content-body">
      <LoadingOverlay :loading="loading" message="加载项目配置..." />
      
      <div v-if="project" class="config-container">
        <!-- 服务配置 -->
        <div class="config-section project-config-section">
          <div class="config-header">
            <div>
              <h3>应用管理 <small>(远程 projects.yaml)</small></h3>
              <p>{{ project.name }} · {{ currentBuildServerLabel }}</p>
              <p v-if="project.description" class="project-description">{{ project.description }}</p>
            </div>
            <div class="config-actions-inline">
              <button class="btn btn-primary" @click="addService" :disabled="!hasProjectsYaml">
                添加服务
              </button>
              <button v-if="!isEditingConfig" class="btn btn-secondary" @click="editProjectConfig" :disabled="!hasProjectsYaml">
                编辑配置
              </button>
              <button v-if="isEditingConfig" class="btn btn-primary" @click="saveConfig" :disabled="saving">
                {{ saving ? '保存中...' : '保存更改' }}
              </button>
              <button v-if="isEditingConfig" class="btn btn-secondary" @click="cancelEditConfig">
                取消编辑
              </button>
            </div>
          </div>
          
          <div v-if="!project.services || project.services.length === 0" class="config-empty-state">
            <div class="config-empty-icon">📁</div>
            <h4>还没有应用配置</h4>
            <p>{{ remoteConfigHint }}</p>
            <div class="config-empty-meta">
              <span>关联构建服务器</span>
              <strong>{{ currentBuildServerLabel }}</strong>
            </div>
            <div class="config-empty-actions">
              <button type="button" class="btn btn-secondary" @click="backToProjects">返回项目列表</button>
              <button class="btn btn-primary" @click="updateProjectCode" :disabled="isUpdatingCode || !project.server">
                {{ isUpdatingCode ? '更新中...' : '更新代码' }}
              </button>
            </div>
            <div v-if="codeUpdateHint" class="inline-progress-hint" :class="codeUpdateHintTone">
              <span class="inline-progress-dot"></span>
              <span>{{ codeUpdateHint }}</span>
            </div>
          </div>

          <div v-else class="project-config-table-container compact-table-shell">
            <table class="project-config-table compact-table">
              <thead>
                <tr>
                  <th>服务名称</th>
                  <th>仓库地址</th>
                  <th>分支/标签</th>
                  <th>构建命令</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(service, index) in project.services" :key="service.name || index">
                  <td>
                    <input v-if="isEditingConfig" v-model="service.name" type="text" class="form-control form-control-sm" placeholder="服务名称" />
                    <span v-else class="service-name-flat">{{ service.name }}</span>
                  </td>
                  <td>
                    <input v-if="isEditingConfig" v-model="service.repo" type="text" class="form-control form-control-sm" placeholder="仓库地址" />
                    <span v-else class="repo-flat" :title="service.repo || '-'">{{ service.repo || '-' }}</span>
                  </td>
                  <td>
                    <input v-if="isEditingConfig" v-model="service.tag" type="text" class="form-control form-control-sm" placeholder="main" />
                    <span v-else class="tag-flat" :title="service.tag || 'main'">{{ service.tag || 'main' }}</span>
                  </td>
                  <td>
                    <textarea v-if="isEditingConfig" v-model="service.build_cmd" class="form-control form-control-sm" rows="2" placeholder="构建命令"></textarea>
                    <span v-else class="cmd-flat" :title="service.build_cmd || '-'">{{ service.build_cmd || '-' }}</span>
                  </td>
                  <td>
                    <div class="table-actions flat-actions">
                      <button v-if="isEditingConfig" class="action-btn btn-danger" @click="removeService(index)" title="删除">🗑️</button>
                      <button v-else class="action-btn btn-secondary" @click="viewServiceLogs(service)" title="查看日志">📋</button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

      </div>
    </div>
  </main>
</template>

<script setup>
import { computed, ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { projectsAPI, serversAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'

const route = useRoute()
const router = useRouter()

const project = ref(null)
const servers = ref([])
const loading = ref(false)
const saving = ref(false)
const isEditingConfig = ref(false)
const isUpdatingCode = ref(false)
const codeUpdateHint = ref('')
const codeUpdateHintTone = ref('info')
const remoteConfigError = ref('')

const hasProjectsYaml = computed(() => !!(project.value?.services && project.value.services.length > 0))
const remoteConfigHint = computed(() => {
  if (remoteConfigError.value) {
    return `远程配置读取失败：${remoteConfigError.value}`
  }
  return '当前项目还没有可读取的 projects.yaml，请先把项目代码同步到构建服务器。'
})
const currentBuildServerLabel = computed(() => {
  if (!project.value?.server) return '未配置构建服务器'
  const matchedServer = servers.value.find((item) => item.id === project.value.server || item._id === project.value.server)
  if (!matchedServer) return project.value.server
  return matchedServer.name ? `${matchedServer.host} (${matchedServer.name})` : matchedServer.host
})

const loadServers = async () => {
  const result = await apiWrapper.get(serversAPI.getServers())
  if (result.success) {
    servers.value = result.data?.data || result.data || []
  }
}

const loadProject = async () => {
  const projectId = route.params.id
  loading.value = true
  remoteConfigError.value = ''
  try {
    const result = await apiWrapper.get(projectsAPI.getProject(projectId))
    if (result.success) {
      project.value = result.data?.data || result.data

      const remoteYamlResult = await apiWrapper.get(
        projectsAPI.getRemoteProjectsYAMLParsed(project.value.name || projectId)
      )

      if (remoteYamlResult.success) {
        const remoteServices = remoteYamlResult.data?.data?.projects || remoteYamlResult.data?.projects || remoteYamlResult.data || []
        project.value.services = Array.isArray(remoteServices) ? remoteServices : []
      } else {
        remoteConfigError.value = remoteYamlResult.message || '未能解析远程 projects.yaml'
        project.value.services = Array.isArray(project.value.services) ? project.value.services : []
      }
    }
  } finally {
    loading.value = false
  }
}

const addService = () => {
  if (!hasProjectsYaml.value) {
    errorHandler.handleWarning('当前没有 projects.yaml，请先更新代码')
    return
  }
  if (!project.value.services) {
    project.value.services = []
  }
  project.value.services.push({
    name: '',
    repo: '',
    tag: 'main',
    build_dir: '.',
    dockerfile: 'Dockerfile',
    image: '',
    output: '',
    build_cmd: ''
  })
  isEditingConfig.value = true
}

const removeService = (index) => {
  if (confirm('确定要删除这个服务配置吗？')) {
    project.value.services.splice(index, 1)
  }
}

const editProjectConfig = () => {
  if (!hasProjectsYaml.value) {
    errorHandler.handleWarning('当前没有 projects.yaml，请先更新代码')
    return
  }
  isEditingConfig.value = true
  project.value.services = JSON.parse(JSON.stringify(project.value.services))
}

const generateYAMLContent = (services) => {
  let yaml = 'projects:\n'
  services.forEach(service => {
    yaml += `  - name: ${service.name}\n`
    yaml += `    repo: ${service.repo}\n`
    yaml += `    tag: ${service.tag || 'main'}\n`
    yaml += `    build_dir: ${service.build_dir || '.'}\n`
    yaml += `    dockerfile: ${service.dockerfile || ''}\n`
    yaml += `    image: ${service.image || ''}\n`
    yaml += `    output: ${service.output || ''}\n`
    const buildCmd = service.build_cmd || ''
    if (buildCmd.includes(':') || buildCmd.includes('#') || buildCmd.includes('"')) {
      yaml += `    build_cmd: '${buildCmd.replace(/'/g, "''")}'\n`
    } else {
      yaml += `    build_cmd: ${buildCmd}\n`
    }
    yaml += `    clone_repo: ${service.clone_repo || false}\n`
    yaml += `    clone_path: "${service.clone_path || ''}"\n`
  })
  return yaml
}

const saveConfig = async () => {
  saving.value = true
  try {
    if (!project.value.services || project.value.services.length === 0) {
      errorHandler.handleWarning('请至少添加一个服务配置')
      return
    }

    const services = project.value.services.filter(s => s.name?.trim() !== '')
    if (services.length === 0) {
      errorHandler.handleWarning('请确保所有服务都有名称')
      return
    }

    const yamlContent = generateYAMLContent(services)

    const result = await apiWrapper.put(
      projectsAPI.updateRemoteYAML(project.value.name || project.value.id, yamlContent),
      '远程配置保存成功'
    )

    if (result.success) {
      isEditingConfig.value = false
      await loadProject()
    }
  } finally {
    saving.value = false
  }
}

const cancelEditConfig = async () => {
  isEditingConfig.value = false
  await loadProject()
}

const updateProjectCode = async () => {
  if (!project.value) return
  if (isUpdatingCode.value) return
  if (!project.value.server) {
    errorHandler.handleWarning('当前项目未配置构建服务器')
    return
  }

  codeUpdateHintTone.value = 'info'
  codeUpdateHint.value = '正在同步项目代码到构建服务器，完成后会自动刷新配置。'
  isUpdatingCode.value = true

  try {
    const result = await apiWrapper.post(
      projectsAPI.updateProjectCode(project.value.name || project.value.id, project.value.server),
      '代码更新成功'
    )

    if (result.success) {
      await loadProject()
      if (hasProjectsYaml.value) {
        codeUpdateHintTone.value = 'success'
        codeUpdateHint.value = '已检测到项目配置，页面已自动刷新。'
      } else {
        codeUpdateHintTone.value = 'warning'
        codeUpdateHint.value = '代码已更新，但暂未检测到 projects.yaml，请确认仓库内容后重试。'
      }
    } else {
      codeUpdateHintTone.value = 'error'
      codeUpdateHint.value = result.message || '更新代码失败，请检查服务器连接和仓库权限。'
    }
  } catch (error) {
    codeUpdateHintTone.value = 'error'
    codeUpdateHint.value = error?.message || '更新代码失败，请稍后重试。'
  } finally {
    isUpdatingCode.value = false
  }
}

const backToProjects = () => {
  router.push('/projects')
}

const viewServiceLogs = (service) => {
  errorHandler.handleInfo(`查看服务 "${service.name}" 的日志`)
}

onMounted(() => {
  loadServers()
  loadProject()
})
</script>

<style scoped>
.project-config-content {
  margin-left: 260px;
  padding: 80px 20px 20px;
  min-height: 100vh;
  background: var(--bg-primary);
  color: var(--text-primary);
}

.content-header {
  margin-bottom: 16px;
}

.breadcrumb {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
}

.breadcrumb-link {
  color: var(--color-primary);
  text-decoration: none;
  font-size: 14px;
}

.breadcrumb-link:hover {
  color: var(--color-primary-dark);
}

.breadcrumb-separator {
  margin: 0 8px;
  color: var(--text-tertiary);
}

.breadcrumb-current {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 500;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.config-container {
  width: 100%;
  max-width: none;
}

.mono-text {
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 13px;
  word-break: break-all;
}

.config-section {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
}

.project-config-section {
  box-shadow: 0 14px 32px rgba(0, 0, 0, 0.08);
}

.project-config-section .config-header {
  padding-bottom: 14px;
  border-bottom: 1px solid color-mix(in srgb, var(--border-primary) 78%, transparent);
}

.project-config-section .config-header h3 {
  font-size: 22px;
}

.project-config-section .config-header p {
  max-width: 720px;
}

.project-description {
  margin-top: 6px;
  color: var(--text-secondary);
  line-height: 1.6;
}

.config-section h3 {
  color: var(--text-primary);
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 20px;
}

.config-section h3 small {
  color: var(--text-tertiary);
  font-weight: 400;
}

.section-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 20px;
}

.section-head h3 {
  margin-bottom: 6px;
}

.section-head p {
  margin: 0;
  color: var(--text-secondary);
  font-size: 13px;
}

.section-actions {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 0;
}

.config-section + .config-section {
  margin-top: 0;
}

.form-row {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
}

.form-group {
  flex: 1;
}

.form-group label {
  display: block;
  margin-bottom: 6px;
  font-weight: 500;
  color: var(--text-primary);
  font-size: 13px;
}

.form-control {
  width: 100%;
  padding: 9px 12px;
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

.form-control:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.no-services {
  text-align: center;
  padding: 40px 20px;
}

.config-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 20px;
}

.config-actions-inline {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.config-empty-state {
  padding: 28px;
  border-radius: 12px;
  border: 1px dashed var(--border-secondary);
  background: color-mix(in srgb, var(--surface-secondary) 72%, transparent);
}

.config-empty-state h4 {
  margin: 0 0 8px;
  color: var(--text-primary);
  font-size: 18px;
}

.config-empty-state p {
  margin: 0;
  color: var(--text-secondary);
  line-height: 1.7;
}

.config-empty-meta {
  margin-top: 18px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.config-empty-meta span {
  color: var(--text-tertiary);
  font-size: 12px;
}

.config-empty-meta strong {
  color: var(--text-primary);
  font-size: 15px;
}

.config-empty-actions {
  display: flex;
  gap: 12px;
  margin-top: 20px;
}

.no-data-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.no-data-icon {
  font-size: 48px;
  color: var(--text-tertiary);
}

.no-data-text {
  color: var(--text-primary);
  font-size: 18px;
  font-weight: 500;
}

.no-data-desc {
  color: var(--text-secondary);
  font-size: 14px;
  max-width: 520px;
  line-height: 1.7;
}

.empty-meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
  align-items: center;
}

.empty-meta span {
  color: var(--text-tertiary);
  font-size: 12px;
}

.empty-meta strong {
  color: var(--text-primary);
  font-size: 15px;
}

.services-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.compact-table-shell {
  border-radius: 14px;
  overflow: hidden;
  border: 1px solid var(--border-primary);
  background: color-mix(in srgb, var(--surface-secondary) 74%, transparent);
}

.compact-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
}

.compact-table th,
.compact-table td {
  padding: 16px 14px;
  text-align: left;
  vertical-align: middle;
  border-bottom: 1px solid var(--border-primary);
}

.compact-table th {
  background: color-mix(in srgb, var(--surface-primary) 96%, transparent);
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 700;
}

.compact-table td {
  background: transparent;
}

.compact-table tbody tr:last-child td {
  border-bottom: none;
}

.compact-table th:nth-child(1),
.compact-table td:nth-child(1) { width: 18%; }
.compact-table th:nth-child(2),
.compact-table td:nth-child(2) { width: 28%; }
.compact-table th:nth-child(3),
.compact-table td:nth-child(3) { width: 20%; }
.compact-table th:nth-child(4),
.compact-table td:nth-child(4) { width: 26%; }
.compact-table th:nth-child(5),
.compact-table td:nth-child(5) { width: 8%; }

.service-name-flat {
  display: inline-block;
  font-size: 16px;
  font-weight: 700;
  color: var(--text-primary);
  line-height: 1.4;
}

.repo-flat,
.cmd-flat {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 12px;
  color: var(--text-primary);
}

.tag-flat {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 4px 10px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-primary) 14%, transparent);
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.action-btn {
  padding: 6px 8px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s ease;
  min-width: 36px;
}

.env-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 260px;
}

.env-items {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.env-inline-row {
  display: grid;
  grid-template-columns: 1fr 1fr auto;
  gap: 8px;
}

.env-empty {
  color: var(--text-tertiary);
  font-size: 12px;
}

.form-control-sm {
  padding: 8px 10px;
  font-size: 13px;
}

.service-card {
  background: var(--surface-secondary);
  border: 1px solid var(--border-secondary);
  border-radius: 8px;
  padding: 20px;
}

.service-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.service-header h4 {
  color: var(--text-primary);
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}

.service-config {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.env-row {
  display: flex;
  gap: 10px;
  align-items: center;
}

.env-row .form-control {
  flex: 1;
}

.config-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
  padding: 24px;
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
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

.btn-primary:hover:not(:disabled) {
  background: var(--color-primary-dark);
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.inline-progress-hint {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
  padding: 10px 12px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--color-primary) 12%, transparent);
  color: var(--text-secondary);
  font-size: 13px;
}

.inline-progress-hint.success {
  background: color-mix(in srgb, var(--color-success) 14%, transparent);
  color: var(--color-success);
}

.inline-progress-hint.warning {
  background: color-mix(in srgb, var(--color-warning) 14%, transparent);
  color: var(--color-warning);
}

.inline-progress-hint.error {
  background: color-mix(in srgb, var(--color-danger) 14%, transparent);
  color: var(--color-danger);
}

.inline-progress-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--color-primary);
  box-shadow: 0 0 0 0 color-mix(in srgb, var(--color-primary) 35%, transparent);
  animation: progress-pulse 1.2s infinite;
  flex-shrink: 0;
}

.inline-progress-hint.success .inline-progress-dot { background: var(--color-success); }
.inline-progress-hint.warning .inline-progress-dot { background: var(--color-warning); }
.inline-progress-hint.error .inline-progress-dot { background: var(--color-danger); }

@keyframes progress-pulse {
  70% { box-shadow: 0 0 0 8px transparent; }
  100% { box-shadow: 0 0 0 0 transparent; }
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

.btn,
.action-btn {
  min-height: 40px;
}

.btn-danger {
  background: var(--color-danger);
  color: white;
}

.btn-danger:hover {
  background: color-mix(in srgb, var(--color-danger) 82%, white);
}

.btn-sm {
  padding: 6px 12px;
  font-size: 12px;
}

.btn-icon {
  font-size: 14px;
}

@media (max-width: 768px) {
  .project-config-content {
    margin-left: 0;
    padding: 70px 15px 15px;
  }

  .content-header {
    flex-direction: column;
  }

  .project-meta-bar,
  .compact-table,
  .compact-table thead,
  .compact-table tbody,
  .compact-table th,
  .compact-table td,
  .compact-table tr {
    grid-template-columns: 1fr;
    display: block;
  }

  .compact-table thead {
    display: none;
  }

  .compact-table td {
    width: auto !important;
    padding: 10px 12px;
  }

  .project-header,
  .section-head {
    flex-direction: column;
    align-items: flex-start;
  }

  .config-header,
  .config-actions-inline,
  .config-empty-actions {
    flex-direction: column;
    align-items: stretch;
  }
  
  .form-row {
    flex-direction: column;
    gap: 12px;
  }
  
  .env-row {
    flex-direction: column;
  }
  
  .config-actions {
    flex-direction: column;
  }
}
</style>
