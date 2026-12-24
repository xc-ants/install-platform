<template>
  <main class="build-history-content">
    <div class="content-header">
      <div class="header-title">
        <h1>🔨 构建平台</h1>
        <p>管理和构建你的项目</p>
      </div>
    </div>

    <div class="content-body">
      <!-- 项目构建部分 -->
      <div class="project-build-section">
        <div class="project-header">
          <div class="project-title-block">
            <h2>{{ selectedProject ? selectedProject.name : '项目构建历史' }}</h2>
            <p>{{ showProjectConfig ? '正在查看项目配置与应用管理' : '查看该项目的构建任务、进度和历史记录' }}</p>
            <p v-if="selectedProject?.description" class="project-description">{{ selectedProject.description }}</p>
          </div>
          <div class="header-actions">
            <button v-if="selectedProject" class="btn btn-secondary" @click="viewProjectConfig">
              <span class="btn-emoji">⚙️</span>
              {{ showProjectConfig ? '构建历史' : '应用管理' }}
            </button>
            <button v-if="selectedProject" class="btn btn-secondary" @click="backToProjects">
              <span class="btn-emoji">🔙</span>
              返回项目列表
            </button>
          </div>
        </div>

        <div v-if="selectedProject" class="project-summary-grid">
          <div class="summary-card">
            <span>默认分支</span>
            <strong>{{ selectedProject.tag || 'master' }}</strong>
          </div>
          <div class="summary-card">
            <span>服务数量</span>
            <strong>{{ projectSummary.serviceCount }}</strong>
          </div>
          <div class="summary-card">
            <span>项目描述</span>
            <strong class="summary-description">{{ selectedProject.description || '暂无描述' }}</strong>
          </div>
          <div class="summary-card">
            <span>最近构建</span>
            <strong>{{ projectSummary.latestBuildTime }}</strong>
          </div>
        </div>

        <Transition name="section-fade" mode="out-in">
          <div v-if="showProjectConfig" key="config" class="project-config-section">
            <div class="config-header">
              <h3>应用管理 <small>(远程 projects.yaml)</small></h3>
              <div class="config-actions">
                <button class="btn btn-primary" @click="showAddServiceModal" :disabled="!hasProjectServices">
                  添加服务
                </button>
                <button v-if="!isEditingConfig" class="btn btn-secondary" @click="editProjectConfig" :disabled="!hasProjectServices">
                  编辑配置
                </button>
                <button v-if="isEditingConfig" class="btn btn-primary" @click="saveProjectConfig">
                  保存更改
                </button>
                <button v-if="isEditingConfig" class="btn btn-outline" @click="cancelEditConfig">
                  取消编辑
                </button>
              </div>
            </div>
            <div v-if="servicesLoading && projectServices.length === 0" class="config-empty-state loading-state-card">
              <div class="config-empty-icon">⏳</div>
              <h4>正在加载项目配置</h4>
              <p>正在读取远程 `projects.yaml`，请稍候。</p>
            </div>

            <div v-else-if="projectServices.length === 0" class="config-empty-state">
              <div class="config-empty-icon">📁</div>
              <h4>还没有应用配置</h4>
              <p>{{ remoteConfigHint }}</p>
              <div class="config-empty-meta">
                <span>关联构建服务器</span>
                <strong>{{ currentBuildServerLabel }}</strong>
              </div>
              <div class="config-empty-actions">
                <button type="button" class="btn btn-secondary" @click="backToProjects">返回项目列表</button>
                <button type="button" class="btn btn-primary btn-update-code" @click="updateProjectCode" :disabled="isUpdatingCode || isBuilding">
                  {{ isBuilding ? '构建中不可更新' : isUpdatingCode ? '更新中...' : '更新代码' }}
                </button>
              </div>
              <div v-if="isUpdatingCode || codeUpdateHint" class="inline-progress-hint" :class="codeUpdateHintTone">
                <span class="inline-progress-dot"></span>
                <span>{{ codeUpdateHint || '正在同步项目代码到构建服务器，请稍候，完成后会自动刷新配置。' }}</span>
              </div>
            </div>

            <div v-else class="project-config-table-container">
              <table class="project-config-table">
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
                  <tr v-for="service in projectServices" :key="service.name">
                    <td>
                      <span v-if="isEditingConfig">
                        <input v-model="service.name" class="form-control form-control-sm" />
                      </span>
                      <span v-else>{{ service.name }}</span>
                    </td>
                    <td>
                      <span v-if="isEditingConfig">
                        <input v-model="service.repo" class="form-control form-control-sm" />
                      </span>
                      <span v-else class="repo-text">{{ service.repo }}</span>
                    </td>
                    <td>
                      <span v-if="isEditingConfig">
                        <div class="tag-select-container">
                          <select v-model="service.tag" class="form-control form-control-sm tag-select">
                            <optgroup v-if="service.branches && service.branches.length > 0" label="分支">
                              <option v-for="branch in service.branches" :key="'branch-' + branch" :value="branch">{{ branch }}</option>
                            </optgroup>
                            <optgroup v-if="service.tags && service.tags.length > 0" label="标签">
                              <option v-for="tag in service.tags" :key="'tag-' + tag" :value="tag">{{ tag }}</option>
                            </optgroup>
                            <optgroup v-if="(!service.branches || service.branches.length === 0) && (!service.tags || service.tags.length === 0)" label="默认">
                              <option value="main">main</option>
                              <option value="master">master</option>
                              <option value="develop">develop</option>
                            </optgroup>
                          </select>
                          <button 
                            type="button" 
                            class="refresh-tags-btn" 
                            :class="{ loading: service.loadingRefs }" 
                            :disabled="service.loadingRefs"
                            @click="fetchBranchesAndTags(service)" 
                            title="刷新分支和标签"
                          >🔄</button>
                        </div>
                      </span>
                      <span v-else>{{ service.tag }}</span>
                    </td>
                    <td>
                      <span v-if="isEditingConfig">
                        <textarea v-model="service.build_cmd" class="form-control form-control-sm" rows="2"></textarea>
                      </span>
                      <span v-else class="build-cmd">{{ service.build_cmd || '-' }}</span>
                    </td>
                    <td>
                      <div class="table-actions">
                        <button v-if="isEditingConfig" class="action-btn btn-danger" @click="removeService(service)" title="删除">
                          🗑️
                        </button>
                        <button v-else class="action-btn btn-secondary" @click="viewServiceLogs(service)" title="查看日志">
                          📋
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-else key="history">
            <!-- 构建控制区 -->
            <div v-if="initialControlsLoading" class="build-controls controls-skeleton">
          <div class="controls-skeleton-grid">
            <div class="controls-skeleton-group" v-for="index in 4" :key="index">
              <div class="skeleton-label"></div>
              <div class="skeleton-control"></div>
            </div>
          </div>
          <div class="controls-skeleton-actions">
            <div class="skeleton-action primary"></div>
            <div class="skeleton-action secondary"></div>
          </div>
            </div>

            <div v-else class="build-controls">
              <form @submit.prevent="startBuild">
                <div class="form-row">
                  <div class="form-group">
                    <label for="buildServer">构建服务器:</label>
                    <select id="buildServer" v-model="buildForm.server" class="form-control" required>
                      <option value="">请选择构建服务器...</option>
                      <option v-for="server in servers" :key="server.id" :value="server.id">
                        {{ server.host }}{{ server.name ? ' (' + server.name + ')' : '' }}
                      </option>
                    </select>
                  </div>
                  <div class="form-group">
                    <label for="environment">部署环境:</label>
                    <select id="environment" v-model="buildForm.environment" class="form-control">
                      <option value="">选择环境（可选）</option>
                      <option v-for="env in environments" :key="env.id" :value="env.id">
                        {{ env.name }}
                      </option>
                    </select>
                    <small class="form-help">选择环境后将使用该环境的 MinIO 配置</small>
                  </div>
                </div>
                <div class="form-row">
                  <div class="form-group">
                    <label for="tag">版本标签:</label>
                    <input type="text" id="tag" v-model="buildForm.tag" class="form-control" placeholder="例如: v1.0.0" required>
                  </div>
                  <div class="form-group">
                    <label for="registry">镜像仓库:</label>
                    <input type="text" id="registry" v-model="buildForm.registry" class="form-control" placeholder="registry.rongma.tech/public" required>
                  </div>
                </div>
                <div class="form-row">
                  <button type="submit" class="btn btn-primary" :disabled="isBuilding">
                    <span class="btn-emoji">🔨</span>
                    {{ isBuilding ? '构建中...' : '开始构建' }}
                  </button>
                  <button type="button" class="btn btn-danger" v-if="isBuilding" @click="cancelBuild">
                    <span class="btn-emoji">⏹️</span>
                    取消构建
                  </button>
                  <button type="button" class="btn btn-secondary btn-update-code" @click="updateProjectCode" :disabled="isUpdatingCode || isBuilding">
                    <span class="btn-emoji">🔄</span>
                    {{ isBuilding ? '构建中不可更新' : isUpdatingCode ? '更新中...' : '更新代码' }}
                  </button>
                </div>
                <div v-if="isUpdatingCode || codeUpdateHint" class="inline-progress-hint compact" :class="codeUpdateHintTone">
                  <span class="inline-progress-dot"></span>
                  <span>{{ codeUpdateHint || '正在同步当前项目代码，完成后会自动刷新当前内容。' }}</span>
                </div>
                <div v-if="!servicesLoading && !hasProjectServices && selectedProject" class="inline-progress-hint warning compact config-missing-hint">
                  <span class="inline-progress-dot"></span>
                  <span>{{ remoteConfigHint }}</span>
                </div>
                <button
                  v-if="!servicesLoading && !hasProjectServices && selectedProject"
                  type="button"
                  class="btn btn-outline"
                  @click="viewProjectConfig"
                >
                  查看应用管理
                </button>
              </form>
            </div>

            <!-- 构建进度 -->
            <div v-if="showProgress && activeBuildProjectName === selectedProject?.name" class="build-progress">
              <h3>构建进度</h3>
              <div class="progress-bar">
                <div class="progress-fill" :style="{ width: progressPercent + '%' }"></div>
              </div>
              <div class="progress-text">{{ progressText }}</div>
            </div>

            <!-- 构建历史表格 -->
            <div class="build-history-section">
              <div class="section-header-row">
                <div>
                  <h3>构建历史</h3>
                  <p>进入页面后优先展示当前项目的最新构建结果与明细。</p>
                </div>
                <span v-if="initialHistoryLoading" class="loading-chip">正在载入历史...</span>
              </div>

              <div v-if="initialHistoryLoading" class="history-skeleton">
                <div class="history-skeleton-top">
                  <div class="skeleton-input"></div>
                  <div class="skeleton-btn"></div>
                </div>
                <div class="history-skeleton-table">
                  <div v-for="index in 4" :key="index" class="history-skeleton-row">
                    <span v-for="cell in 6" :key="cell" class="skeleton-cell"></span>
                  </div>
                </div>
              </div>

              <DataTable
                v-else
                :data="builds"
                :columns="buildHistoryColumns"
                :loading="loading"
                @refresh="loadBuildHistory"
                @sort="handleSort"
                @search="handleSearch"
              >
            <template #tag="{ item }">
              <span class="version-tag">{{ item.tag }}</span>
            </template>
            
            <template #server_name="{ value }">
              {{ value || '-' }}
            </template>
            
            <template #environment_name="{ value }">
              {{ value || '-' }}
            </template>

            <template #bucket="{ item }">
              <span class="bucket-badge">{{ getBuildBucket(item) }}</span>
            </template>
            
            <template #service_details="{ item }">
              <div class="service-count-wrapper">
                <span 
                  class="service-count" 
                  @mouseenter="showServiceTooltip($event, item.service_details)"
                  @mouseleave="hideServiceTooltip"
                >
                  <span class="count-badge">{{ item.service_details?.length || 0 }}</span>
                  <span class="count-label">个服务</span>
                </span>
              </div>
            </template>
            
            <template #status="{ item }">
              <span class="status-badge" :class="`status-${item.status}`">
                {{ getStatusText(item.status) }}
              </span>
            </template>
            
            <template #duration="{ value }">
              {{ value ? value + 's' : '-' }}
            </template>
            
            <template #start_time="{ value }">
              {{ formatDate(value) }}
            </template>
            
            <template #item-actions="{ item }">
              <div class="table-actions">
                <button class="action-btn view-log" @click="viewBuildLog(item)" title="查看日志">
                  <span class="action-icon">📋</span>
                  <span class="action-text">日志</span>
                </button>
                <button v-if="item.status === 'success'" class="action-btn download" @click="downloadBuild(item)" title="下载">
                  <span class="action-icon">⬇️</span>
                  <span class="action-text">下载</span>
                </button>
                <button class="action-btn rebuild" @click="rebuild(item)" title="重新构建,如果代码更新先更新代码后重构" >
                  <span class="action-icon">🔄</span>
                  <span class="action-text">重试</span>
                </button>
                <button v-if="item.status !== 'building'" class="action-btn delete" @click="deleteBuildHistory(item)" title="删除记录">
                  <span class="action-icon">🗑️</span>
                  <span class="action-text">删除</span>
                </button>
                <button v-if="item.status === 'building'" class="action-btn cancel" @click="cancelBuild(item.id)" title="取消">
                  <span class="action-icon">⏹️</span>
                  <span class="action-text">取消</span>
                </button>
              </div>
            </template>
              </DataTable>
            </div>
          </div>
        </Transition>

      </div>
    </div>
  </main>

  <!-- 构建日志弹窗 -->
  <Teleport to="body">
    <div v-if="showLogs" class="logs-modal-overlay" @click.self="showLogs = false">
      <div class="logs-modal" :class="{ 'logs-collapsed': logsCollapsed }">
        <div class="logs-header">
          <div class="logs-title-block">
            <h3>📋 构建日志 <span class="logs-count">({{ logs.length }} 行)</span></h3>
            <p>查看当前构建过程输出，支持清空、下载和跟随最新日志。</p>
          </div>
          <div class="logs-actions">
            <button class="btn btn-icon" @click="toggleLogsCollapse" :title="logsCollapsed ? '展开' : '收起'">
              {{ logsCollapsed ? '📂 展开' : '📁 收起' }}
            </button>
            <button class="btn btn-secondary btn-sm" @click="clearLogs">
              清空日志
            </button>
            <button class="btn btn-secondary btn-sm" @click="downloadLogs">
              下载日志
            </button>
            <button class="btn btn-close" @click="showLogs = false">
              ✕
            </button>
          </div>
        </div>
        <div v-show="!logsCollapsed" class="logs-body">
          <div class="logs-meta-strip">
            <span>自动滚动: {{ autoScroll ? '开启' : '关闭' }}</span>
            <span>当前项目: {{ selectedProject?.name || projectName }}</span>
            <span v-if="currentLogBuild?.tag">构建标签: {{ currentLogBuild.tag }}</span>
            <span v-if="currentLogBuild?.status">状态: {{ getStatusText(currentLogBuild.status) }}</span>
          </div>
          <div class="logs-container" ref="logsContainer" @scroll="handleLogsScroll">
            <SyntaxHighlighter :lines="logs" />
            <div v-if="logs.length === 0" class="no-logs">
              暂无日志输出
            </div>
          </div>
        </div>
        <!-- 滚动到底部按钮 -->
        <button 
          v-if="!logsCollapsed && !autoScroll && logs.length > 0" 
          class="scroll-to-bottom-btn" 
          @click="scrollToBottomManual"
          title="滚动到底部"
        >
          ⬇️ 跟随最新日志
        </button>
      </div>
    </div>
  </Teleport>

  <!-- 服务详情悬浮提示 -->
  <Teleport to="body">
    <div 
      v-if="serviceTooltip.visible" 
      class="service-tooltip"
      :style="{ top: serviceTooltip.y + 'px', left: serviceTooltip.x + 'px' }"
      @mouseenter="keepTooltipVisible"
      @mouseleave="hideServiceTooltip"
    >
      <div class="tooltip-header">
        <span>服务列表</span>
        <button class="tooltip-copy-btn" @click="copyServiceDetails" title="复制">📋</button>
      </div>
      <div class="tooltip-content">
        <div v-for="service in serviceTooltip.services" :key="service.name" class="tooltip-item">
          <span class="tooltip-service-name">{{ service.name }}</span>
          <span class="tooltip-service-tag">{{ service.tag || '-' }}</span>
        </div>
        <div v-if="!serviceTooltip.services || serviceTooltip.services.length === 0" class="tooltip-empty">
          暂无服务信息
        </div>
      </div>
    </div>
  </Teleport>

  <!-- 添加服务弹窗 -->
  <Teleport to="body">
    <div v-if="addServiceModalVisible" class="modal-overlay" @click.self="closeAddServiceModal">
      <div class="add-service-modal">
        <div class="modal-header">
          <h3>➕ 添加服务</h3>
          <button class="btn btn-close" @click="closeAddServiceModal">✕</button>
        </div>
        <div class="modal-body">
          <div class="form-row">
            <div class="form-group">
              <label>服务名称 *</label>
              <input v-model="newService.name" type="text" class="form-control" placeholder="例如: edr-proxy-local" />
            </div>
            <div class="form-group">
              <label>分支/标签</label>
              <input v-model="newService.tag" type="text" class="form-control" placeholder="main" />
            </div>
          </div>
          <div class="form-group">
            <label>仓库地址 *</label>
            <input v-model="newService.repo" type="text" class="form-control" placeholder="ssh://git@192.168.111.247:30001/xxx/repo.git" />
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>构建目录</label>
              <input v-model="newService.build_dir" type="text" class="form-control" placeholder="." />
            </div>
            <div class="form-group">
              <label>Dockerfile</label>
              <input v-model="newService.dockerfile" type="text" class="form-control" placeholder="Dockerfile" />
            </div>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>镜像名称</label>
              <input v-model="newService.image" type="text" class="form-control" placeholder="myapp/service:v1.0.0" />
            </div>
            <div class="form-group">
              <label>输出文件</label>
              <input v-model="newService.output" type="text" class="form-control" placeholder="service.tar" />
            </div>
          </div>
          <div class="form-group">
            <label>构建命令</label>
            <textarea v-model="newService.build_cmd" class="form-control" rows="3" placeholder="CGO_ENABLED=0 go build -ldflags=&quot;-s -w&quot; -o app cmd/main.go"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="closeAddServiceModal">取消</button>
          <button class="btn btn-primary" @click="addService">添加服务</button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { computed, ref, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { buildAPI, serversAPI, environmentsAPI, projectsAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'
import { useConfirm } from '../composables/useConfirm'
import SyntaxHighlighter from '../components/SyntaxHighlighter.vue'
import DataTable from '../components/DataTable.vue'

const route = useRoute()
const router = useRouter()
const { confirm } = useConfirm()

// 构建历史表格列定义
const buildHistoryColumns = ref([
  { key: 'tag', title: '版本', sortable: true },
  { key: 'server_name', title: '服务器', sortable: true },
  { key: 'environment_name', title: '环境', sortable: true },
  { key: 'bucket', title: 'Bucket', sortable: false },
  { key: 'service_details', title: '服务数量', sortable: false },
  { key: 'status', title: '状态', sortable: true },
  { key: 'duration', title: '耗时', sortable: true },
  { key: 'start_time', title: '开始时间', sortable: true },
  { key: 'item-actions', title: '操作', sortable: false }
])

const projectName = ref(route.params.projectName)
const builds = ref([])
const servers = ref([])
const environments = ref([])
const allProjects = ref([])
const selectedProject = ref(null)
const loading = ref(false)
const isBuilding = ref(false)
const isUpdatingCode = ref(false)
const codeUpdateHint = ref('')
const codeUpdateHintTone = ref('info')
const showProgress = ref(false)
const progressPercent = ref(0)
const progressText = ref('准备就绪')
const showLogs = ref(false)
const logsCollapsed = ref(false)
const logs = ref([])
const currentBuildId = ref(null)
const currentLogBuild = ref(null)
const activeBuildProjectName = ref('')
const logsContainer = ref(null)
const autoScroll = ref(true)  // 自动滚动到底部

// 服务详情悬浮提示
const serviceTooltip = ref({
  visible: false,
  x: 0,
  y: 0,
  services: []
})
let tooltipHideTimer = null

// 项目配置相关
const showProjectConfig = ref(false)
const projectServices = ref([])
const servicesLoading = ref(false)
const remoteConfigError = ref('')
const isEditingConfig = ref(false)
const addServiceModalVisible = ref(false)
const newService = ref({
  name: '',
  repo: '',
  tag: 'main',
  build_dir: '.',
  dockerfile: 'Dockerfile',
  image: '',
  output: '',
  build_cmd: ''
})

// 轮询定时器
let logPollingInterval = null

const buildForm = ref({
  server: '',
  environment: '',
  tag: '',
  registry: 'registry.rongma.tech/public'
})

const initialControlsLoading = computed(() => {
  return !!selectedProject.value && !showProjectConfig.value && (
    loading.value && builds.value.length === 0 ||
    servers.value.length === 0
  )
})

const initialHistoryLoading = computed(() => loading.value && builds.value.length === 0 && !showProjectConfig.value)
const hasProjectServices = computed(() => projectServices.value.length > 0)
const remoteConfigHint = computed(() => {
  if (remoteConfigError.value) {
    return `远程配置读取失败：${remoteConfigError.value}`
  }
  return '当前项目还没有可读取的 `projects.yaml`。你可以先确认构建服务器，然后点击下方按钮更新代码，把项目代码同步到服务器后再继续配置。'
})

const extractRemoteServices = (payload) => {
  const remoteServices = payload?.data?.projects || payload?.projects || payload?.data || []
  return Array.isArray(remoteServices) ? remoteServices : []
}

const projectSummary = computed(() => {
  const latestBuild = builds.value[0] || null
  const serviceCount = projectServices.value.length || selectedProject.value?.services?.length || 0
  const latestStatus = latestBuild?.status || 'pending'
  const statusMap = {
    success: '成功',
    failed: '失败',
    error: '失败',
    building: '构建中',
    pending: '等待中',
    cancelled: '已取消'
  }
  const toneMap = {
    success: 'tone-success',
    failed: 'tone-danger',
    error: 'tone-danger',
    building: 'tone-info',
    pending: 'tone-warning',
    cancelled: 'tone-muted'
  }

  return {
    serviceCount,
    latestStatusText: statusMap[latestStatus] || latestStatus,
    latestStatusTone: toneMap[latestStatus] || 'tone-muted',
    latestBuildTime: latestBuild?.start_time ? formatDate(latestBuild.start_time) : '暂无记录'
  }
})

const currentBuildServerId = computed(() => buildForm.value.server || selectedProject.value?.server || '')

const currentBuildServerLabel = computed(() => {
  const serverId = currentBuildServerId.value
  if (!serverId) return '未关联构建服务器'

  const matchedServer = servers.value.find((item) => item.id === serverId || item._id === serverId)
  if (!matchedServer) return '服务器信息加载中...'

  return matchedServer.name ? `${matchedServer.host} (${matchedServer.name})` : matchedServer.host
})

function syncBuildRoute(name, tab = 'history') {
  router.replace({
    path: `/build/${name}`,
    query: tab === 'config' ? { tab: 'config' } : {}
  })
}

// 加载所有项目
const loadAllProjects = async () => {
  try {
    const result = await apiWrapper.get(projectsAPI.getProjects())
    if (result.success) {
      // 正确提取 projects 数组
      const data = result.data
      allProjects.value = data?.projects || data?.data?.projects || (Array.isArray(data) ? data : [])
      // 如果路由中有项目名称，则自动选择该项目
      if (projectName.value) {
        const project = allProjects.value.find(p => p.name === projectName.value)
        if (project) {
          selectedProject.value = project
          showProjectConfig.value = route.query.tab === 'config'
          // 自动填充项目配置的服务器作为默认值
          if (project.server) {
            buildForm.value.server = project.server
          }
          loadProjectServices()
        }
      }
    }
  } catch (error) {
    // Error handled by errorHandler utility
  }
}

const selectProject = (project) => {
  if (selectedProject.value?.name !== project.name) {
    hideBuildProgress()
  }
  selectedProject.value = project
  projectName.value = project.name
  showProjectConfig.value = false
  codeUpdateHint.value = ''
  remoteConfigError.value = ''
  
  // 自动填充项目配置的服务器作为默认值
  if (project.server) {
    buildForm.value.server = project.server
  }
  
  // 更新路由
  syncBuildRoute(project.name, showProjectConfig.value ? 'config' : 'history')
  
  // 加载项目相关数据
  loadBuildHistory()
  loadProjectServices()
}

const loadBuildHistory = async () => {
  if (!selectedProject.value) return
  
  // 只在首次加载或数据为空时显示 loading 状态，避免闪烁
  const isFirstLoad = builds.value.length === 0
  if (isFirstLoad) {
    loading.value = true
  }
  
  try {
    const result = await apiWrapper.get(buildAPI.getBuildHistory(projectName.value))
    if (result.success) {
      // 正确提取 builds 数组
      const data = result.data
      builds.value = data?.builds || data?.data?.builds || (Array.isArray(data) ? data : [])
      restoreActiveBuildFromHistory()
    }
  } finally {
    loading.value = false
  }
}

const loadServers = async () => {
  try {
    const result = await apiWrapper.get(serversAPI.getServers())
    if (result.success) {
      const newServers = result.data.data || result.data || []
      // 只有数据确实有变化时才更新，避免不必要的重渲染
      if (JSON.stringify(servers.value) !== JSON.stringify(newServers)) {
        servers.value = newServers
      }
    }
  } catch (error) {
    // Error handled by errorHandler utility
  }
}

const loadEnvironments = async () => {
  try {
    const result = await apiWrapper.get(environmentsAPI.getEnvironments())
    if (result.success) {
      const newEnvs = result.data.data || result.data || []
      if (JSON.stringify(environments.value) !== JSON.stringify(newEnvs)) {
        environments.value = newEnvs
      }
    }
  } catch (error) {
    // Error handled by errorHandler utility
  }
}

const loadProjectServices = async () => {
  if (!selectedProject.value) return
  remoteConfigError.value = ''
  
  // 只在首次加载时显示 loading
  const isFirstLoad = projectServices.value.length === 0
  if (isFirstLoad) {
    servicesLoading.value = true
  }
  
  try {
    const response = await projectsAPI.getRemoteProjectsYAMLParsed(selectedProject.value.name, currentBuildServerId.value)
    const payload = response.data || response

    if (payload.success) {
      projectServices.value = extractRemoteServices(payload.data || payload)
    } else {
      remoteConfigError.value = payload.message || '未能解析远程 projects.yaml'
      projectServices.value = []
    }
  } catch (error) {
    remoteConfigError.value = error?.response?.data?.message || error?.message || '读取远程配置失败'
    projectServices.value = []
  } finally {
    servicesLoading.value = false
  }
}

const viewProjectConfig = () => {
  showProjectConfig.value = !showProjectConfig.value
  codeUpdateHint.value = ''
  remoteConfigError.value = ''
  syncBuildRoute(selectedProject.value.name, showProjectConfig.value ? 'config' : 'history')
  if (showProjectConfig.value) {
    loadProjectServices()
  }
}

const editProjectConfig = () => {
  if (!hasProjectServices.value) {
    errorHandler.handleWarning('当前没有 projects.yaml，请先更新代码')
    return
  }
  isEditingConfig.value = true
  // 深拷贝服务列表以避免直接修改原数据
  projectServices.value = JSON.parse(JSON.stringify(projectServices.value))
}

const saveProjectConfig = async () => {
  try {
    // 生成 YAML 内容
    const yamlContent = generateYAMLContent(projectServices.value)
    
    const result = await apiWrapper.put(
      projectsAPI.updateRemoteYAML(selectedProject.value.name, yamlContent, currentBuildServerId.value),
      '远程配置保存成功'
    )
    if (result.success) {
      isEditingConfig.value = false
      loadProjectServices()
    }
  } catch (error) {
    // Error handled by errorHandler utility
  }
}

// 生成 YAML 内容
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
    // 构建命令可能包含特殊字符，需要用引号包裹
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

const cancelEditConfig = () => {
  isEditingConfig.value = false
  loadProjectServices()
}

const showAddServiceModal = () => {
  if (!hasProjectServices.value) {
    errorHandler.handleWarning('当前没有 projects.yaml，请先更新代码')
    return
  }
  // 重置表单
  newService.value = {
    name: '',
    repo: '',
    tag: 'main',
    build_dir: '.',
    dockerfile: 'Dockerfile',
    image: '',
    output: '',
    build_cmd: ''
  }
  addServiceModalVisible.value = true
}

const closeAddServiceModal = () => {
  addServiceModalVisible.value = false
}

const addService = () => {
  // 验证必填字段
  if (!newService.value.name) {
    errorHandler.handleWarning('请输入服务名称')
    return
  }
  if (!newService.value.repo) {
    errorHandler.handleWarning('请输入仓库地址')
    return
  }
  
  // 检查服务名是否已存在
  const exists = projectServices.value.some(s => s.name === newService.value.name)
  if (exists) {
    errorHandler.handleWarning('服务名称已存在')
    return
  }
  
  // 添加到服务列表
  projectServices.value.push({ ...newService.value })
  
  // 关闭弹窗
  addServiceModalVisible.value = false
  
  // 自动进入编辑模式
  if (!isEditingConfig.value) {
    isEditingConfig.value = true
  }
  
  errorHandler.handleSuccess('服务已添加，请保存更改')
}

const removeService = async (service) => {
  const confirmed = await confirm({
    title: '删除服务',
    message: `确定要删除服务 "${service.name}" 吗？`,
    confirmText: '删除',
    confirmClass: 'btn-danger'
  })
  if (confirmed) {
    const index = projectServices.value.findIndex(s => s.name === service.name)
    if (index > -1) {
      projectServices.value.splice(index, 1)
    }
  }
}

const viewServiceLogs = (service) => {
  errorHandler.handleInfo(`查看服务 "${service.name}" 的日志`)
}

// 获取远程仓库的分支和标签
const fetchBranchesAndTags = async (service) => {
  if (!selectedProject.value) {
    errorHandler.handleWarning('请先选择项目')
    return
  }
  
  if (!service.repo) {
    errorHandler.handleWarning('仓库地址为空')
    return
  }
  
  // 设置加载状态
  service.loadingRefs = true
  
  try {
    const result = await apiWrapper.get(
      projectsAPI.getGitRefs(selectedProject.value.name, service.repo, currentBuildServerId.value)
    )
    
    if (result.success && result.data) {
      const data = result.data.data || result.data
      const branches = data.branches || []
      const tags = data.tags || []
      
      // 更新服务的分支和标签列表
      service.branches = branches
      service.tags = tags
      
      // 如果当前值不在列表中，保留它
      const allRefs = [...branches, ...tags]
      if (service.tag && !allRefs.includes(service.tag)) {
        // 当前值是自定义的，添加到分支列表开头
        if (!service.branches) service.branches = []
        service.branches.unshift(service.tag)
      }
      
      if (branches.length === 0 && tags.length === 0) {
        errorHandler.handleWarning('未获取到任何分支或标签')
      } else {
        errorHandler.handleSuccess(`已加载 ${branches.length} 个分支和 ${tags.length} 个标签`)
      }
    } else {
      errorHandler.handleWarning('获取分支和标签失败: ' + (result.message || '未知错误'))
    }
  } catch (error) {
    // Error handled by errorHandler utility
    errorHandler.handleWarning('获取分支和标签失败，请检查网络连接')
  } finally {
    service.loadingRefs = false
  }
}

// 构建进度监控（使用 SSE 实时日志流）
let eventSource = null
let ws = null
let suppressMonitorFallback = false
let recentlyFinishedBuildId = ''
let recentlyFinishedBuildTimer = null
let statusCheckInterval = null

const finalizeBuildProgress = (status, message) => {
  isBuilding.value = false
  progressText.value = message

  if (currentBuildId.value) {
    recentlyFinishedBuildId = currentBuildId.value
    if (recentlyFinishedBuildTimer) {
      clearTimeout(recentlyFinishedBuildTimer)
    }
    recentlyFinishedBuildTimer = setTimeout(() => {
      recentlyFinishedBuildId = ''
      recentlyFinishedBuildTimer = null
    }, 8000)
  }

  builds.value = builds.value.map((item) => {
    if (item.id !== currentBuildId.value) return item
    return {
      ...item,
      status,
      duration: item.duration || null
    }
  })

  if (status === 'success') {
    progressPercent.value = 100
  }

  suppressMonitorFallback = true
  stopBuildMonitor()
  if (statusCheckInterval) {
    clearInterval(statusCheckInterval)
    statusCheckInterval = null
  }
  setTimeout(async () => {
    await loadBuildHistory()
    hideBuildProgress()
  }, 1200)
}

const pollActiveBuildTerminalStatus = async () => {
  if (!currentBuildId.value) return

  try {
    const result = await apiWrapper.get(buildAPI.getBuildStatus(currentBuildId.value))
    if (!result.success || !result.data) return

    const data = result.data.data || result.data
    const build = data.build || data
    if (!build?.status) return

    if (build.status === 'success') {
      finalizeBuildProgress('success', '构建成功')
    } else if (build.status === 'failed') {
      finalizeBuildProgress('failed', '构建失败')
    } else if (build.status === 'cancelled') {
      finalizeBuildProgress('cancelled', '构建已取消')
    }
  } catch {
    // ignore background status check errors
  }
}

const sanitizeLogLine = (line) => {
  if (!line) return ''
  const cleaned = String(line)
    .replace(/\u001b\[[0-9;?]*[ -/]*[@-~]/g, '')
    .replace(/\u001b[@-_]/g, '')
    .replace(/\r/g, '')
    .replace(/\u0008/g, '')
    .replace(/\[\]\s*\d+\/\d+/g, '')
    .replace(/\s{2,}/g, ' ')
    .trim()

  if (!cleaned) return ''
  if (/^(\[\]|[-=*>~.]+)$/.test(cleaned)) return ''

  return cleaned
}

const startBuildMonitor = (buildId) => {
  if (!buildId) return

  currentBuildId.value = buildId

  // 清除之前的监控
  stopBuildMonitor()
  if (statusCheckInterval) {
    clearInterval(statusCheckInterval)
    statusCheckInterval = null
  }
  statusCheckInterval = setInterval(pollActiveBuildTerminalStatus, 2000)

  // 优先尝试 WebSocket，失败回退到 SSE
  const wsUrl = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/build/logs/ws?build_id=${buildId}`
  try {
    ws = new WebSocket(wsUrl)
  } catch (e) {
    ws = null
  }

  if (ws) {
    ws.onopen = () => {
      // connected
    }

    ws.onmessage = (event) => {
      const logLine = sanitizeLogLine(event.data)
      if (logLine && logLine.trim()) {
        logs.value.push(logLine)
        if (autoScroll.value) {
          nextTick(() => {
            if (logsContainer.value) logsContainer.value.scrollTop = logsContainer.value.scrollHeight
          })
        }
        updateProgressFromLog(logLine)
        if (logLine.includes('🟢 构建成功') || logLine.includes('构建完成') || logLine.includes('Build completed') || logLine.includes('SUCCESS')) {
          finalizeBuildProgress('success', '构建成功')
        } else if (logLine.includes('❌') || logLine.includes('构建失败') || logLine.includes('Build failed') || logLine.includes('FAILED') || logLine.includes('ERROR')) {
          finalizeBuildProgress('failed', '构建失败')
        }
      }
    }

    ws.onerror = () => {
      if (suppressMonitorFallback) return
      // websocket error -> close and fallback
      try { ws.close() } catch (e) {}
      ws = null
      // fallback to SSE
      startSSEMonitor(buildId)
    }

    ws.onclose = () => {
      if (suppressMonitorFallback) return
      ws = null
      // closed, fallback to SSE
      startSSEMonitor(buildId)
    }
    return
  }

  // If WebSocket couldn't be created, fallback to SSE
  startSSEMonitor(buildId)
}

// startSSEMonitor starts EventSource-based monitoring (kept for compatibility)
const startSSEMonitor = (buildId) => {
  const streamUrl = `/api/build/logs/stream?build_id=${buildId}`
  eventSource = new EventSource(streamUrl)
  eventSource.onmessage = (event) => {
    const logLine = sanitizeLogLine(event.data)
    if (logLine && logLine.trim()) {
      logs.value.push(logLine)
      if (autoScroll.value) {
        nextTick(() => {
          if (logsContainer.value) logsContainer.value.scrollTop = logsContainer.value.scrollHeight
        })
      }
      updateProgressFromLog(logLine)
      if (logLine.includes('🟢 构建成功') || logLine.includes('构建完成') || logLine.includes('Build completed') || logLine.includes('SUCCESS')) {
        finalizeBuildProgress('success', '构建成功')
      } else if (logLine.includes('❌') || logLine.includes('构建失败') || logLine.includes('Build failed') || logLine.includes('FAILED') || logLine.includes('ERROR')) {
        finalizeBuildProgress('failed', '构建失败')
      }
    }
  }
  eventSource.onerror = () => {
    if (suppressMonitorFallback) return
    // SSE error -> stop and fallback to polling
    stopBuildMonitor()
    startPollingFallback(buildId)
  }
}

// 停止构建监控
const stopBuildMonitor = () => {
  if (eventSource) {
    try { eventSource.close() } catch (e) {}
    eventSource = null
  }
  if (ws) {
    try { ws.close() } catch (e) {}
    ws = null
  }
  if (logPollingInterval) {
    clearInterval(logPollingInterval)
    logPollingInterval = null
  }
}

// 轮询回退模式
let lastLogLength = 0
const startPollingFallback = (buildId) => {
  // Falling back to polling mode
  suppressMonitorFallback = false
  lastLogLength = 0
  pollBuildStatus()
  logPollingInterval = setInterval(async () => {
    await pollBuildStatus()
  }, 1000)
}

// 轮询构建状态
const pollBuildStatus = async () => {
  if (!currentBuildId.value) return
  
  try {
    const result = await apiWrapper.get(buildAPI.getBuildStatus(currentBuildId.value))
    if (result.success && result.data) {
      const data = result.data.data || result.data
      const build = data.build || data
      
      // 更新日志（只显示新增部分）
      if (build.log && build.log.length > lastLogLength) {
        const newLog = build.log.substring(lastLogLength)
        const newLines = newLog
          .split('\n')
          .map(sanitizeLogLine)
          .filter(line => line.trim())
        if (newLines.length > 0) {
          logs.value = [...logs.value, ...newLines]
          lastLogLength = build.log.length
          
          // 自动滚动到底部
          nextTick(() => {
            if (logsContainer.value) {
              logsContainer.value.scrollTop = logsContainer.value.scrollHeight
            }
          })
        }
      }
      
      // 更新进度
      updateProgressFromStatus(build.status, build.log)
      
      // 检查构建是否完成
      if (build.status === 'success' || build.status === 'failed' || build.status === 'cancelled') {
        if (build.status === 'success') {
          logs.value.push('✅ 构建完成!')
          finalizeBuildProgress('success', '构建成功')
        } else if (build.status === 'failed') {
          logs.value.push('❌ 构建失败!')
          finalizeBuildProgress('failed', '构建失败')
        } else if (build.status === 'cancelled') {
          logs.value.push('⏹️ 构建已取消')
          finalizeBuildProgress('cancelled', '构建已取消')
        }
      }
    }
  } catch (error) {
    // Build status polling failed
  }
}

// 从单行日志解析进度
const updateProgressFromLog = (log) => {
  if (!log) return
  
  if (log.includes('更新版本列表') || log.includes('push-releases') || log.includes('上传安装包') || log.includes('upload package') || log.includes('Uploading package')) {
    progressPercent.value = Math.max(progressPercent.value, 92)
    progressText.value = '安装包上传中...'
  } else if (log.includes('生成安装包') || log.includes('package-all') || log.includes('打包安装包') || log.includes('package artifact') || log.includes('packaging')) {
    progressPercent.value = Math.max(progressPercent.value, 86)
    progressText.value = '安装包打包中...'
  } else if (log.includes('拉取 Docker 安装包') || log.includes('pull-docker')) {
    progressPercent.value = Math.max(progressPercent.value, 72)
    progressText.value = '安装包准备中...'
  } else if (log.includes('推送镜像') || log.includes('Pushing') || log.includes('push')) {
    progressPercent.value = Math.max(progressPercent.value, 80)
    progressText.value = '推送镜像中...'
  } else if (log.includes('构建镜像') || log.includes('Building image') || log.includes('docker build')) {
    progressPercent.value = Math.max(progressPercent.value, 60)
    progressText.value = '构建镜像中...'
  } else if (log.includes('编译') || log.includes('go build') || log.includes('Compiling')) {
    progressPercent.value = Math.max(progressPercent.value, 40)
    progressText.value = '编译代码中...'
  } else if (log.includes('克隆') || log.includes('clone') || log.includes('Cloning')) {
    progressPercent.value = Math.max(progressPercent.value, 20)
    progressText.value = '克隆代码中...'
  } else if (progressPercent.value < 10) {
    progressPercent.value = 10
    progressText.value = '构建中...'
  }
}

// 根据日志内容更新进度
const updateProgressFromStatus = (status, log) => {
  if (status === 'building') {
    progressText.value = '构建中...'
    // 根据日志内容估算进度
    if (log) {
      if (log.includes('更新版本列表') || log.includes('push-releases') || log.includes('上传安装包') || log.includes('upload package') || log.includes('Uploading package')) {
        progressPercent.value = 92
        progressText.value = '安装包上传中...'
      } else if (log.includes('生成安装包') || log.includes('package-all') || log.includes('打包安装包') || log.includes('package artifact') || log.includes('packaging')) {
        progressPercent.value = 86
        progressText.value = '安装包打包中...'
      } else if (log.includes('拉取 Docker 安装包') || log.includes('pull-docker')) {
        progressPercent.value = 72
        progressText.value = '安装包准备中...'
      } else if (log.includes('推送镜像') || log.includes('Pushing')) {
        progressPercent.value = 80
        progressText.value = '推送镜像中...'
      } else if (log.includes('构建镜像') || log.includes('Building image')) {
        progressPercent.value = 60
        progressText.value = '构建镜像中...'
      } else if (log.includes('编译') || log.includes('build')) {
        progressPercent.value = 40
        progressText.value = '编译代码中...'
      } else if (log.includes('克隆') || log.includes('clone') || log.includes('Cloning')) {
        progressPercent.value = 20
        progressText.value = '克隆代码中...'
      } else {
        progressPercent.value = 10
      }
    }
  }
}

const prependBuildHistoryItem = (buildId, buildData) => {
  const server = servers.value.find(item => item.id === buildData.server || item._id === buildData.server)
  const environment = environments.value.find(item => item.id === buildForm.value.environment)

  const newBuildItem = {
    id: buildId,
    tag: buildData.tag,
    server_name: server?.name || server?.host || buildData.server,
    environment_name: environment?.name || '-',
    bucket: environment?.bucket || selectedProject.value?.bucket || '-',
    service_details: Array.isArray(projectServices.value) ? projectServices.value : [],
    status: 'building',
    duration: null,
    start_time: new Date().toISOString()
  }

  builds.value = [newBuildItem, ...builds.value.filter(item => item.id !== buildId)]
}

const getBuildBucket = (build) => {
  if (build?.bucket) return build.bucket

  const env = environments.value.find(item => item.id === build?.environment || item.name === build?.environment_name)
  if (env?.bucket) return env.bucket

  return selectedProject.value?.bucket || '-'
}

const restoreActiveBuildFromHistory = () => {
  if (showProjectConfig.value) return

  const activeBuild = builds.value.find(item => item.status === 'building')
  if (!activeBuild) {
    showProgress.value = false
    if (activeBuildProjectName.value === selectedProject.value?.name) {
      isBuilding.value = false
      currentBuildId.value = null
      activeBuildProjectName.value = ''
    }
    return
  }

  if (recentlyFinishedBuildId && activeBuild.id === recentlyFinishedBuildId) {
    showProgress.value = false
    return
  }

  currentBuildId.value = activeBuild.id
  activeBuildProjectName.value = selectedProject.value?.name || ''
  isBuilding.value = true
  showProgress.value = true
  progressPercent.value = Math.max(progressPercent.value, 10)
  progressText.value = `正在构建 ${activeBuild.tag || selectedProject.value?.name || ''}...`

  if (!logs.value.length) {
    logs.value = [`🔄 正在恢复构建监控: ${activeBuild.tag || activeBuild.id}`]
  }

  if (!ws && !eventSource && !logPollingInterval) {
    startBuildMonitor(activeBuild.id)
  }
}

const startBuild = async () => {
  if (!selectedProject.value) {
    errorHandler.handleWarning('请先选择项目')
    return
  }

  // 优先使用表单选择的服务器，其次使用项目配置的服务器
  const serverId = currentBuildServerId.value
  if (!serverId) {
    errorHandler.handleWarning('请选择构建服务器')
    return
  }

  isBuilding.value = true
  showProgress.value = true
  activeBuildProjectName.value = selectedProject.value.name
  showLogs.value = true
  progressPercent.value = 0
  progressText.value = '正在启动构建...'
  logs.value = ['🚀 开始构建项目: ' + selectedProject.value.name]

  const buildData = {
    project: selectedProject.value.name,
    server: serverId,
    tag: buildForm.value.tag || 'latest',
    registry: buildForm.value.registry || 'registry.rongma.tech/public'
  }
  
  // 只有当环境有值时才添加完整的 environment 对象（后端需要完整配置）
  if (buildForm.value.environment) {
    const selectedEnv = environments.value.find(env => env.id === buildForm.value.environment)
    if (selectedEnv) {
      buildData.environment = {
        id: selectedEnv.id,
        name: selectedEnv.name,
        minio_url: selectedEnv.minio_url,
        access_key: selectedEnv.access_key,
        secret_key: selectedEnv.secret_key,
        bucket: selectedEnv.bucket,
        region: selectedEnv.region,
        archive_name: selectedEnv.archive_name
      }
    }
  }

  // Starting build process
  const result = await apiWrapper.post(buildAPI.startBuild(buildData), '构建启动成功')
  // Build API response received
  
  if (result.success) {
    const buildId = result.data?.build_id || result.data?.data?.build_id
    // Build process initiated
    if (buildId) {
      prependBuildHistoryItem(buildId, buildData)
      // 启动轮询监控
      startBuildMonitor(buildId)
    } else {
      // Failed to extract build_id from response
      hideBuildProgress()
      isBuilding.value = false
    }
  } else {
    hideBuildProgress()
    isBuilding.value = false
  }
}

const cancelBuild = async (buildId) => {
  const result = await apiWrapper.post(buildAPI.cancelBuild(currentBuildId.value || buildId), '构建已取消')
  if (result.success) {
    isBuilding.value = false
    hideBuildProgress()
    loadBuildHistory()
  }
}

const rebuild = async (build) => {
  const confirmed = await confirm({
    title: '重新构建',
    message: `确定要重新构建 "${build.tag}" 吗？如果项目代码有变更，建议先点击“更新代码”再重试构建。`,
    confirmText: '确认重试'
  })
  if (!confirmed) {
    return
  }
  
  isBuilding.value = true
  showProgress.value = true
  activeBuildProjectName.value = selectedProject.value?.name || build.project || projectName.value
  showLogs.value = true
  progressPercent.value = 0
  progressText.value = '正在重新构建...'
  logs.value = ['🔄 开始重新构建: ' + build.tag]

  const result = await apiWrapper.post(buildAPI.rebuild(build.id), '重新构建启动成功')
  
  if (result.success) {
    const buildId = result.data?.build_id || result.data?.data?.build_id || build.id
    // Rebuild process initiated
    if (buildId) {
      // 启动轮询监控
      startBuildMonitor(buildId)
    }
  } else {
    hideBuildProgress()
    isBuilding.value = false
  }
}

const viewBuildLog = async (build) => {
  currentBuildId.value = build.id
  currentLogBuild.value = build
  showLogs.value = true
  
  try {
    // 使用 getBuildStatus 获取构建详情（包含日志）
    const result = await apiWrapper.get(buildAPI.getBuildStatus(build.id))
    if (result.success) {
      const buildData = result.data?.data?.build || result.data?.build || result.data
      const logText = buildData?.log || buildData?.Log || ''
      logs.value = logText
        ? logText.split('\n').map(sanitizeLogLine).filter(line => line.trim())
        : ['暂无日志']
    } else {
      logs.value = ['日志加载失败: ' + (result.message || '未知错误')]
    }
  } catch (error) {
    logs.value = ['日志加载错误: ' + error.message]
  }
}

const downloadBuild = async (build) => {
  const result = await apiWrapper.post(buildAPI.downloadBuild, { tag: build.tag, branch: build.branch }, '构建下载成功')
}

const deleteBuildHistory = async (build) => {
  const confirmed = await confirm({
    title: '删除构建记录',
    message: `确定要删除构建记录 "${build.tag}" 吗？此操作不可恢复。`,
    confirmText: '删除',
    confirmClass: 'btn-danger'
  })
  if (!confirmed) {
    return
  }

  const result = await apiWrapper.delete(buildAPI.deleteBuildHistory(build.id), '构建历史删除成功')
  if (result.success) {
    builds.value = builds.value.filter(item => item.id !== build.id)
    if (currentBuildId.value === build.id) {
      hideBuildProgress()
    }
    await loadBuildHistory()
  }
}

const updateProjectCode = async () => {
  if (!selectedProject.value) {
    errorHandler.handleWarning('请选择项目')
    return
  }

  if (isUpdatingCode.value) {
    return
  }

  // 优先使用构建表单选择的服务器，其次使用项目配置的服务器
  const serverId = currentBuildServerId.value
  if (!serverId) {
    errorHandler.handleWarning('请选择构建服务器或在项目配置中设置服务器')
    return
  }

  codeUpdateHintTone.value = 'info'
  codeUpdateHint.value = showProjectConfig.value
    ? '正在同步项目代码到构建服务器，请稍候，完成后会自动刷新配置。'
    : '正在同步当前项目代码，完成后会自动刷新当前内容。'

  isUpdatingCode.value = true
  showLogs.value = false

  try {
    const result = await apiWrapper.post(
      projectsAPI.updateProjectCode(selectedProject.value.name, serverId),
      '代码更新成功'
    )

    if (result.success) {
      if (result.data?.log) {
        logs.value = result.data.log.split('\n').filter(line => line.trim())
      }
      if (showProjectConfig.value) {
        servicesLoading.value = true
        await loadProjectServices()
        if (projectServices.value.length > 0) {
          codeUpdateHintTone.value = 'success'
          codeUpdateHint.value = '项目代码已同步，已检测到 projects.yaml 并自动刷新应用管理。'
          logs.value = buildCodeUpdateLogs('success', '检测到 projects.yaml，应用管理已自动刷新。', {
            serverId,
            extra: [`📍 当前视图: 应用管理`]
          })
          errorHandler.handleSuccess('检测到项目配置，已自动刷新应用管理')
        } else {
          codeUpdateHintTone.value = 'warning'
          codeUpdateHint.value = '代码已更新，但暂未检测到 projects.yaml，请确认仓库内容后重试。'
          logs.value = buildCodeUpdateLogs('warning', '代码已同步，但远程仍未检测到 projects.yaml。', {
            serverId,
            extra: [`📍 当前视图: 应用管理`, '💡 建议: 检查仓库根目录是否包含 projects.yaml']
          })
        }
      } else {
        await loadBuildHistory()
        await loadProjectServices()
        if (projectServices.value.length > 0) {
          codeUpdateHintTone.value = 'success'
          codeUpdateHint.value = '项目代码已同步，构建历史和应用配置已自动刷新。'
          logs.value = buildCodeUpdateLogs('success', '代码已同步，构建历史和应用配置已自动刷新。', {
            serverId,
            extra: [`📍 当前视图: 构建历史`]
          })
        } else {
          codeUpdateHintTone.value = 'warning'
          codeUpdateHint.value = '代码已更新，构建历史已刷新，但远程仍未检测到 projects.yaml。'
          logs.value = buildCodeUpdateLogs('warning', '代码已更新，但远程仍未检测到 projects.yaml。', {
            serverId,
            extra: [`📍 当前视图: 构建历史`, '💡 建议: 点击“查看应用管理”确认远程配置状态']
          })
        }
      }
    } else {
      codeUpdateHintTone.value = 'error'
      codeUpdateHint.value = result.message || '更新代码失败，请检查构建服务器连接和仓库权限。'
      const backendLines = result.data?.log ? result.data.log.split('\n').filter(line => line.trim()) : []
      logs.value = [
        ...buildCodeUpdateLogs('error', result.message || '未知错误', {
        serverId,
        extra: [
          `📍 当前视图: ${showProjectConfig.value ? '应用管理' : '构建历史'}`,
          '💡 建议: 检查服务器连通性、仓库权限、目标路径与 Git 配置'
        ]
      }),
        ...backendLines
      ]
      showLogs.value = true
    }
  } catch (error) {
    codeUpdateHintTone.value = 'error'
    codeUpdateHint.value = error?.message || '更新代码失败，请稍后重试。'
    logs.value = buildCodeUpdateLogs('error', error?.message || '未知异常', {
      serverId,
      extra: [
        `📍 当前视图: ${showProjectConfig.value ? '应用管理' : '构建历史'}`,
        '💡 建议: 查看后端日志、接口返回和构建服务器状态'
      ]
    })
    showLogs.value = true
  } finally {
    isUpdatingCode.value = false
  }
}

const buildCodeUpdateLogs = (tone, message, options = {}) => {
  const timestamp = new Date().toLocaleString('zh-CN')
  const tonePrefixMap = {
    success: '✅',
    warning: '⚠️',
    error: '❌'
  }

  return [
    `${tonePrefixMap[tone] || 'ℹ️'} 更新代码${tone === 'error' ? '失败' : '结果'} - ${selectedProject.value?.name || '未知项目'}`,
    `🕒 时间: ${timestamp}`,
    `🖥️ 构建服务器: ${currentBuildServerLabel.value}`,
    `🆔 服务器ID: ${options.serverId || '未知'}`,
    `📄 结果说明: ${message}`,
    ...(options.extra || [])
  ]
}

const hideBuildProgress = () => {
  showProgress.value = false
  showLogs.value = false
  isBuilding.value = false
  progressPercent.value = 0
  progressText.value = '准备就绪'
  
  // 清理连接
  stopBuildMonitor()
  currentBuildId.value = null
  activeBuildProjectName.value = ''
  suppressMonitorFallback = false
  if (statusCheckInterval) {
    clearInterval(statusCheckInterval)
    statusCheckInterval = null
  }
}

// 滚动到底部
const scrollToBottom = () => {
  if (!autoScroll.value) return
  nextTick(() => {
    if (logsContainer.value) {
      logsContainer.value.scrollTop = logsContainer.value.scrollHeight
    }
  })
}

// 处理日志容器滚动事件（检测用户是否手动滚动）
const handleLogsScroll = () => {
  if (!logsContainer.value) return
  const { scrollTop, scrollHeight, clientHeight } = logsContainer.value
  // 如果滚动位置接近底部（误差50px），则启用自动滚动
  autoScroll.value = scrollHeight - scrollTop - clientHeight < 50
}

// 手动滚动到底部
const scrollToBottomManual = () => {
  autoScroll.value = true
  nextTick(() => {
    if (logsContainer.value) {
      logsContainer.value.scrollTop = logsContainer.value.scrollHeight
    }
  })
}

const clearLogs = () => {
  logs.value = []
  autoScroll.value = true
}

// 切换日志面板收起/展开
const toggleLogsCollapse = () => {
  logsCollapsed.value = !logsCollapsed.value
}

// 显示服务详情悬浮提示
const showServiceTooltip = (event, services) => {
  if (tooltipHideTimer) {
    clearTimeout(tooltipHideTimer)
    tooltipHideTimer = null
  }
  
  const rect = event.target.getBoundingClientRect()
  serviceTooltip.value = {
    visible: true,
    x: rect.left,
    y: rect.bottom + 8,
    services: services || []
  }
}

// 隐藏服务详情悬浮提示
const hideServiceTooltip = () => {
  tooltipHideTimer = setTimeout(() => {
    serviceTooltip.value.visible = false
  }, 200)
}

// 保持悬浮提示可见（鼠标移入 tooltip）
const keepTooltipVisible = () => {
  if (tooltipHideTimer) {
    clearTimeout(tooltipHideTimer)
    tooltipHideTimer = null
  }
}

// 复制服务详情
const copyServiceDetails = () => {
  const text = serviceTooltip.value.services
    .map(s => `${s.name}: ${s.tag || '-'}`)
    .join('\n')
  
  // 使用兼容性更好的复制方法
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).then(() => {
      errorHandler.handleSuccess('已复制到剪贴板')
    }).catch(() => {
      fallbackCopy(text)
    })
  } else {
    fallbackCopy(text)
  }
}

// 兼容性复制方法
const fallbackCopy = (text) => {
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.style.position = 'fixed'
  textarea.style.left = '-9999px'
  document.body.appendChild(textarea)
  textarea.select()
  try {
    document.execCommand('copy')
    errorHandler.handleSuccess('已复制到剪贴板')
  } catch (err) {
    errorHandler.handleWarning('复制失败')
  }
  document.body.removeChild(textarea)
}

const downloadLogs = () => {
  if (logs.value.length === 0) {
    errorHandler.handleWarning('没有日志可下载')
    return
  }
  
  const logContent = logs.value.join('\n')
  const blob = new Blob([logContent], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `build-${currentBuildId.value || 'logs'}-${Date.now()}.txt`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

// 生成服务详情的 tooltip 文本
const getServiceDetailsTooltip = (serviceDetails) => {
  if (!serviceDetails || serviceDetails.length === 0) {
    return '暂无服务信息'
  }
  return serviceDetails.map(s => `${s.name}: ${s.tag || '-'}`).join('\n')
}

const getStatusText = (status) => {
  const statusMap = {
    'success': '成功',
    'failed': '失败',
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

const handleSort = ({ key, order }) => {
  // Sorting data
}

const handleSearch = (query) => {
  // Searching data
}

const backToProjects = () => {
  selectedProject.value = null
  projectName.value = ''
  showProjectConfig.value = false
  hideBuildProgress()
  
  // 更新路由
  router.replace('/projects')
}

// 组件卸载时清理轮询
onUnmounted(() => {
  if (logPollingInterval) {
    clearInterval(logPollingInterval)
    logPollingInterval = null
  }
  if (statusCheckInterval) {
    clearInterval(statusCheckInterval)
    statusCheckInterval = null
  }
  if (recentlyFinishedBuildTimer) {
    clearTimeout(recentlyFinishedBuildTimer)
    recentlyFinishedBuildTimer = null
  }
})

onMounted(() => {
  loadAllProjects()
  loadServers()
  loadEnvironments()
  
  // 如果路由中有项目名称，则自动选择该项目
  if (projectName.value) {
    setTimeout(() => {
      const project = allProjects.value.find(p => p.name === projectName.value)
      if (project) {
        selectedProject.value = project
        // 自动填充项目配置的服务器作为默认值
        if (project.server) {
          buildForm.value.server = project.server
        }
        loadBuildHistory()
        loadProjectServices()
      }
    }, 500)
  }
})
</script>

<style scoped>
.build-history-content {
  margin-left: 260px;
  padding: 80px 20px 20px;
  min-height: 100vh;
  background: var(--bg-primary);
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
  color: var(--text-tertiary);
  font-size: 16px;
  margin: 0;
}

.project-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  background: var(--surface-primary);
  padding: 20px;
  border-radius: 12px;
  border: 1px solid var(--border-primary);
}

.project-header h2 {
  color: var(--text-primary);
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}

.project-title-block p {
  margin: 6px 0 0;
  color: var(--text-secondary);
  font-size: 13px;
}

.project-description {
  max-width: 720px;
  line-height: 1.6;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.content-body {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.project-summary-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 24px;
}

.summary-card {
  padding: 16px 18px;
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
  font-size: 20px;
}

.summary-card .summary-description {
  display: inline-block;
  font-size: 14px;
  line-height: 1.6;
  font-weight: 500;
}

.summary-card strong.tone-success { color: var(--color-success); }
.summary-card strong.tone-danger { color: var(--color-danger); }
.summary-card strong.tone-info { color: var(--color-primary); }
.summary-card strong.tone-warning { color: var(--color-warning); }
.summary-card strong.tone-muted { color: var(--text-secondary); }

/* 表单样式 */
.build-controls {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
}

.controls-skeleton-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.controls-skeleton-group {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.skeleton-label,
.skeleton-control,
.skeleton-action {
  position: relative;
  overflow: hidden;
  background: color-mix(in srgb, var(--surface-tertiary) 70%, transparent);
  border-radius: 10px;
}

.skeleton-label::after,
.skeleton-control::after,
.skeleton-action::after {
  content: '';
  position: absolute;
  inset: 0;
  transform: translateX(-100%);
  background: linear-gradient(90deg, transparent, color-mix(in srgb, white 35%, transparent), transparent);
  animation: skeleton-shimmer 1.4s infinite;
}

.skeleton-label {
  width: 90px;
  height: 16px;
}

.skeleton-control {
  width: 100%;
  height: 46px;
}

.controls-skeleton-actions {
  display: flex;
  gap: 12px;
  margin-top: 20px;
}

.skeleton-action {
  height: 42px;
  width: 132px;
}

.skeleton-action.primary {
  width: 144px;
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
  margin-bottom: 8px;
  color: var(--text-primary);
  font-weight: 500;
}

.form-control {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid var(--border-secondary);
  border-radius: 8px;
  background: var(--bg-primary);
  color: var(--text-primary);
  font-size: 14px;
  transition: all 0.2s ease;
}

.form-control:focus {
  outline: none;
  border-color: var(--color-success);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--color-success) 22%, transparent);
}

.form-help {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 4px;
  display: block;
}

/* 项目配置区域 */
.project-config-section {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
}

.config-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.config-header h3 {
  color: var(--text-primary);
  margin: 0;
  font-size: 18px;
}

.config-header h3 small {
  font-weight: normal;
  color: var(--text-tertiary);
}

.config-actions {
  display: flex;
  gap: 8px;
}

.config-empty-state {
  padding: 28px;
  border-radius: 12px;
  border: 1px dashed var(--border-secondary);
  background: color-mix(in srgb, var(--surface-secondary) 72%, transparent);
}

.config-empty-icon {
  font-size: 30px;
  margin-bottom: 10px;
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
  max-width: 720px;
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

.inline-progress-hint {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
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

.inline-progress-hint.compact {
  margin-top: 10px;
}

.config-missing-hint {
  margin-bottom: 10px;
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

.inline-progress-hint.success .inline-progress-dot {
  background: var(--color-success);
}

.inline-progress-hint.warning .inline-progress-dot {
  background: var(--color-warning);
}

.inline-progress-hint.error .inline-progress-dot {
  background: var(--color-danger);
}

@keyframes progress-pulse {
  70% {
    box-shadow: 0 0 0 8px transparent;
  }
  100% {
    box-shadow: 0 0 0 0 transparent;
  }
}

.loading-state-card {
  border-style: solid;
}

.project-config-table {
  width: 100%;
  border-collapse: collapse;
  background: var(--bg-primary);
  border-radius: 8px;
  overflow: hidden;
}

.project-config-table th,
.project-config-table td {
  padding: 16px;
  text-align: left;
  border-bottom: 1px solid var(--border-primary);
}

.project-config-table th {
  background: var(--surface-secondary);
  font-weight: 600;
  color: var(--text-primary);
}

.project-config-table tbody tr:hover {
  background: var(--surface-primary);
}

.repo-text {
  font-family: monospace;
  font-size: 13px;
  color: var(--text-primary);
  max-width: 300px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}

.build-cmd {
  font-family: monospace;
  font-size: 13px;
  color: var(--text-primary);
  max-width: 400px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}

.form-control-sm {
  padding: 8px 12px;
  font-size: 13px;
}

/* 分支/标签选择容器 */
.tag-select-container {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tag-select {
  flex: 1;
  min-width: 120px;
}

.refresh-tags-btn {
  padding: 6px 10px;
  border: 1px solid #3a3a52;
  border-radius: 6px;
  background: #1a1a2e;
  color: #e0e0e0;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s ease;
  display: flex;
  align-items: center;
  justify-content: center;
}

.refresh-tags-btn:hover:not(:disabled) {
  background: #252537;
  border-color: #22c55e;
}

.refresh-tags-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.refresh-tags-btn.loading {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* 构建进度 */
.build-progress {
  background: #252537;
  border: 1px solid #2d2d45;
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
}

.build-progress h3 {
  color: #ffffff;
  margin: 0 0 16px 0;
  font-size: 18px;
}

.progress-bar {
  width: 100%;
  height: 8px;
  background: #1a1a2e;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #22c55e, #1890ff);
  border-radius: 4px;
  transition: width 0.3s ease;
}

.progress-text {
  color: #e0e0e0;
  font-size: 16px;
  text-align: center;
  margin-top: 8px;
}

/* 构建历史 */
.build-history-section h3 {
  color: var(--text-primary);
  margin: 0 0 8px 0;
  font-size: 18px;
}

.section-header-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
}

.section-header-row p {
  margin: 0;
  color: var(--text-secondary);
  font-size: 13px;
}

.loading-chip {
  display: inline-flex;
  align-items: center;
  padding: 6px 10px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-primary) 14%, transparent);
  color: var(--color-primary);
  font-size: 12px;
  white-space: nowrap;
}

.history-skeleton {
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  background: var(--surface-primary);
  overflow: hidden;
}

.history-skeleton-top {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding: 20px;
  border-bottom: 1px solid var(--border-primary);
  background: var(--surface-secondary);
}

.skeleton-input,
.skeleton-btn,
.skeleton-cell {
  position: relative;
  overflow: hidden;
  background: color-mix(in srgb, var(--surface-tertiary) 70%, transparent);
}

.skeleton-input::after,
.skeleton-btn::after,
.skeleton-cell::after {
  content: '';
  position: absolute;
  inset: 0;
  transform: translateX(-100%);
  background: linear-gradient(90deg, transparent, color-mix(in srgb, white 35%, transparent), transparent);
  animation: skeleton-shimmer 1.4s infinite;
}

.skeleton-input {
  width: 280px;
  max-width: 60%;
  height: 42px;
  border-radius: 10px;
}

.skeleton-btn {
  width: 90px;
  height: 42px;
  border-radius: 10px;
}

.history-skeleton-table {
  padding: 12px 20px 20px;
}

.history-skeleton-row {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 12px;
  padding: 14px 0;
  border-bottom: 1px solid var(--border-primary);
}

.history-skeleton-row:last-child {
  border-bottom: none;
}

.skeleton-cell {
  height: 18px;
  border-radius: 999px;
}

@keyframes skeleton-shimmer {
  100% {
    transform: translateX(100%);
  }
}

.section-fade-enter-active,
.section-fade-leave-active {
  transition: opacity 0.22s ease, transform 0.22s ease;
}

.section-fade-enter-from,
.section-fade-leave-to {
  opacity: 0;
  transform: translateY(8px);
}

.build-table-container {
  background: #252537;
  border: 1px solid #2d2d45;
  border-radius: 12px;
  overflow: hidden;
}

.build-table {
  width: 100%;
  border-collapse: collapse;
}

.build-table th,
.build-table td {
  padding: 16px;
  text-align: left;
  border-bottom: 1px solid #2d2d45;
}

.build-table th {
  background: #1f1f2e;
  font-weight: 600;
  color: #e0e0e0;
  font-size: 14px;
}

.build-table tbody tr:hover {
  background: #252537;
}

.service-count {
  display: flex;
  align-items: center;
  gap: 8px;
}

.count-badge {
  background: #22c55e;
  color: white;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 600;
}

.count-label {
  color: #e0e0e0;
  font-size: 12px;
}

.status-badge {
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-success {
  background: #28a745;
  color: white;
}

.status-failed {
  background: #dc3545;
  color: white;
}

.status-building {
  background: #1890ff;
  color: white;
}

.status-pending {
  background: #ffc107;
  color: #212529;
}

.status-cancelled {
  background: #6c757d;
  color: white;
}

.bucket-badge {
  display: inline-flex;
  align-items: center;
  max-width: 180px;
  padding: 4px 10px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-primary) 12%, transparent);
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.table-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 10px;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
  transition: all 0.2s ease;
  background: #3a3a52;
  color: #e0e0e0;
}

.action-icon {
  line-height: 1;
}

.action-text {
  font-weight: 600;
}

.action-btn:hover {
  background: #4a4a5e;
}

.action-btn.view-log {
  background: color-mix(in srgb, var(--color-primary) 14%, transparent);
  color: var(--color-primary);
}

.action-btn.view-log:hover {
  background: var(--color-primary);
  color: white;
}

.action-btn.download {
  background: color-mix(in srgb, var(--color-success) 14%, transparent);
  color: var(--color-success);
}

.action-btn.download:hover {
  background: var(--color-success);
  color: white;
}

.action-btn.rebuild {
  background: color-mix(in srgb, var(--color-warning) 14%, transparent);
  color: var(--color-warning);
}

.action-btn.rebuild:hover {
  background: var(--color-warning);
  color: white;
}

.action-btn.cancel {
  background: color-mix(in srgb, var(--color-danger) 14%, transparent);
  color: var(--color-danger);
}

.action-btn.cancel:hover {
  background: var(--color-danger);
  color: white;
}

.action-btn.delete {
  background: color-mix(in srgb, var(--color-danger) 14%, transparent);
  color: var(--color-danger);
}

.action-btn.delete:hover {
  background: var(--color-danger);
  color: white;
}

/* 服务详情悬浮提示 */
.service-count-wrapper {
  position: relative;
}

.service-count {
  cursor: pointer;
}

.service-tooltip {
  position: fixed;
  z-index: 9999;
  background: #2d2d45;
  border: 1px solid #3a3a52;
  border-radius: 8px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
  min-width: 200px;
  max-width: 320px;
  animation: tooltipFadeIn 0.2s ease;
}

@keyframes tooltipFadeIn {
  from {
    opacity: 0;
    transform: translateY(-4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.tooltip-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 12px;
  border-bottom: 1px solid #3a3a52;
  background: #252537;
  border-radius: 8px 8px 0 0;
}

.tooltip-header span {
  color: #808092;
  font-size: 12px;
  font-weight: 500;
}

.tooltip-copy-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 14px;
  transition: background 0.2s;
}

.tooltip-copy-btn:hover {
  background: #3a3a52;
}

.tooltip-content {
  padding: 8px 0;
  max-height: 200px;
  overflow-y: auto;
}

.tooltip-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 6px 12px;
  transition: background 0.15s;
}

.tooltip-item:hover {
  background: #3a3a52;
}

.tooltip-service-name {
  color: #e0e0e0;
  font-size: 13px;
  font-weight: 500;
}

.tooltip-service-tag {
  color: #22c55e;
  font-size: 12px;
  font-family: monospace;
  background: rgba(34, 197, 94, 0.15);
  padding: 2px 8px;
  border-radius: 4px;
}

.tooltip-empty {
  color: #808092;
  font-size: 13px;
  text-align: center;
  padding: 12px;
}

/* 构建日志弹窗 */
.logs-modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: color-mix(in srgb, var(--bg-primary) 72%, transparent);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  backdrop-filter: blur(4px);
}

.logs-modal {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  width: 90%;
  max-width: 1080px;
  height: 680px;
  display: flex;
  flex-direction: column;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
  position: relative;
  transition: height 0.3s ease;
}

.logs-modal.logs-collapsed {
  height: auto;
}

.logs-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-primary);
  flex-shrink: 0;
}

.logs-title-block p {
  margin: 6px 0 0;
  color: var(--text-secondary);
  font-size: 12px;
}

.logs-header h3 {
  color: var(--text-primary);
  margin: 0;
  font-size: 18px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.logs-count {
  font-size: 13px;
  color: var(--text-tertiary);
  font-weight: normal;
}

.logs-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.logs-body {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.logs-meta-strip {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 16px 0;
  color: var(--text-secondary);
  font-size: 12px;
}

.btn-icon {
  background: var(--surface-secondary);
  color: var(--text-primary);
  border: none;
  padding: 6px 12px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
  transition: all 0.2s ease;
}

.btn-icon:hover {
  background: var(--surface-tertiary);
  color: var(--text-primary);
}

.btn-close {
  background: transparent;
  color: var(--text-tertiary);
  border: none;
  font-size: 18px;
  padding: 4px 8px;
  cursor: pointer;
}

.btn-close:hover {
  color: var(--text-primary);
  background: var(--surface-secondary);
}

.logs-container {
  flex: 1;
  overflow-y: auto;
  background: var(--bg-primary);
  margin: 16px;
  border-radius: 8px;
  padding: 16px;
  min-height: 0;
  border: 1px solid var(--border-primary);
}

.scroll-to-bottom-btn {
  position: absolute;
  bottom: 30px;
  right: 30px;
  padding: 10px 16px;
  background: var(--color-primary);
  color: white;
  border: none;
  border-radius: 20px;
  cursor: pointer;
  font-size: 13px;
  font-weight: 500;
  box-shadow: 0 4px 12px color-mix(in srgb, var(--color-primary) 35%, transparent);
  transition: all 0.2s ease;
  z-index: 10;
}

.scroll-to-bottom-btn:hover {
  background: var(--color-primary-dark);
  transform: translateY(-2px);
  box-shadow: 0 6px 16px color-mix(in srgb, var(--color-primary) 45%, transparent);
}

.no-logs {
  text-align: center;
  color: var(--text-tertiary);
  font-style: italic;
  padding: 2rem;
}

/* 按钮样式 */
.btn {
  padding: 12px 20px;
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

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-emoji {
  font-size: 16px;
  line-height: 1;
}

.btn-primary {
  background: #22c55e;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background: #1aad1a;
}

.btn-secondary {
  background: #1890ff;
  color: white;
}

.btn-secondary:hover:not(:disabled) {
  background: #096dd9;
}

.btn-update-code {
  background: color-mix(in srgb, var(--color-primary) 12%, white);
  color: var(--color-primary);
  border: 1px solid color-mix(in srgb, var(--color-primary) 28%, var(--border-primary));
}

.btn-update-code:hover:not(:disabled) {
  background: var(--color-primary);
  color: white;
}

.btn-update-code:disabled {
  background: #d1d5db;
  border-color: #d1d5db;
  color: #6b7280;
  opacity: 1;
}

.btn-danger {
  background: #dc3545;
  color: white;
}

.btn-danger:hover:not(:disabled) {
  background: #c82333;
}

.btn-outline {
  background: transparent;
  color: #1890ff;
  border: 1px solid #1890ff;
}

.btn-outline:hover:not(:disabled) {
  background: #1890ff;
  color: white;
}

.btn-sm {
  padding: 8px 16px;
  font-size: 13px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .build-history-content {
    margin-left: 0;
    padding: 20px;
  }

  .project-summary-grid {
    grid-template-columns: 1fr;
  }
  
  .form-row {
    flex-direction: column;
    gap: 16px;
  }
  
  .config-actions {
    flex-direction: column;
    gap: 8px;
  }

  .config-empty-actions {
    flex-direction: column;
  }
  
  .table-actions {
    flex-direction: column;
    gap: 4px;
  }
  
  .logs-actions {
    flex-direction: column;
    gap: 8px;
  }
}

/* 添加服务弹窗 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.7);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  backdrop-filter: blur(4px);
}

.add-service-modal {
  background: #252537;
  border: 1px solid #2d2d45;
  border-radius: 12px;
  width: 90%;
  max-width: 700px;
  max-height: 90vh;
  display: flex;
  flex-direction: column;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid #2d2d45;
}

.modal-header h3 {
  color: #ffffff;
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.modal-body {
  padding: 24px;
  overflow-y: auto;
  flex: 1;
}

.modal-body .form-group {
  margin-bottom: 16px;
}

.modal-body .form-group:last-child {
  margin-bottom: 0;
}

.modal-body .form-group label {
  display: block;
  margin-bottom: 8px;
  color: #e0e0e0;
  font-weight: 500;
  font-size: 14px;
}

.modal-body .form-row {
  display: flex;
  gap: 16px;
  margin-bottom: 0;
}

.modal-body .form-row .form-group {
  flex: 1;
}

.modal-body textarea.form-control {
  resize: vertical;
  min-height: 80px;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 16px 24px;
  border-top: 1px solid #2d2d45;
  background: #1f1f2e;
  border-radius: 0 0 12px 12px;
}
</style>
