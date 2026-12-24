<template>
  <main class="dashboard-page">
    <section class="hero-panel">
      <div class="hero-copy">
        <span class="hero-eyebrow">Control Center</span>
        <h1>首页概览</h1>
        <p>把构建、发布、服务器和告警聚合到一个更清晰的主视图里，方便快速判断当前系统状态。</p>
        <div class="hero-actions">
          <button class="btn btn-primary" @click="refreshDashboard">
            <span v-html="Icons.Refresh()"></span>
            <span>刷新面板</span>
          </button>
          <button class="btn btn-secondary" @click="startBuild">
            <span v-html="Icons.Play()"></span>
            <span>开始构建</span>
          </button>
        </div>
      </div>

      <div class="hero-status-card">
        <div class="status-card-head">
          <span class="status-dot" :class="systemHealth.tone"></span>
          <span>{{ systemHealth.label }}</span>
        </div>
        <div class="status-card-main">
          <strong>{{ currentFocus.title }}</strong>
          <p>{{ currentFocus.description }}</p>
        </div>
        <div class="status-card-grid">
          <div>
            <span>构建成功率</span>
            <strong>{{ successRate }}%</strong>
          </div>
          <div>
            <span>在线服务器</span>
            <strong>{{ onlineServers }}/{{ stats.servers || 0 }}</strong>
          </div>
          <div>
            <span>最近活动</span>
            <strong>{{ filteredActivities.length }} 条</strong>
          </div>
          <div>
            <span>刷新频率</span>
            <strong>30s</strong>
          </div>
        </div>
      </div>
    </section>

    <section class="metric-grid">
      <article
        v-for="card in summaryCards"
        :key="card.key"
        class="metric-card"
        :class="card.tone"
      >
        <div class="metric-card-top">
          <div class="metric-icon" v-html="card.icon"></div>
          <span class="metric-badge">{{ card.badge }}</span>
        </div>
        <div class="metric-card-value">{{ card.value }}</div>
        <div class="metric-card-label">{{ card.label }}</div>
        <div class="metric-card-foot">{{ card.note }}</div>
      </article>
    </section>

    <section class="dashboard-grid">
      <div class="dashboard-main">
        <article class="panel panel-large">
          <div class="panel-head">
            <div class="panel-head-main">
              <h2>构建趋势</h2>
              <p>{{ trendHeadline }}</p>
            </div>
            <select v-model="buildChartRange" class="panel-select">
              <option value="7">最近7天</option>
              <option value="30">最近30天</option>
              <option value="90">最近90天</option>
            </select>
          </div>

          <div class="trend-summary">
            <div>
              <span>统计项目</span>
              <strong>{{ trendSource.projectCount }}</strong>
            </div>
            <div>
              <span>构建记录</span>
              <strong>{{ trendSource.buildCount }}</strong>
            </div>
            <div>
              <span>成功 / 失败</span>
              <strong>{{ trendTotals.success }} / {{ trendTotals.failed }}</strong>
            </div>
            <div>
              <span>平均吞吐</span>
              <strong>{{ trendAverage }}</strong>
            </div>
            <div>
              <span>成功率</span>
              <strong>{{ trendSuccessRate }}%</strong>
            </div>
            <div>
              <span>失败占比</span>
              <strong>{{ trendFailureRate }}%</strong>
            </div>
            <div>
              <span>趋势变化</span>
              <strong :class="trendDelta.tone">{{ trendDelta.label }}</strong>
            </div>
          </div>

          <div class="trend-chart">
            <div class="trend-overview-bar">
              <div class="trend-overview-main">
                <strong>{{ peakTrend.label }}</strong>
                <span>峰值时段 {{ peakTrend.total }} 次构建</span>
              </div>
              <div class="trend-alert" :class="trendAlert.tone">
                <strong>{{ trendAlert.title }}</strong>
                <span>{{ trendAlert.text }}</span>
              </div>
              <div class="trend-legend">
                <span><i class="legend-dot success"></i>成功</span>
                <span><i class="legend-dot failed"></i>失败</span>
              </div>
            </div>

            <div class="trend-board line-board">
              <svg viewBox="0 0 100 44" preserveAspectRatio="none" class="trend-svg">
                <line v-for="y in [8, 18, 28, 38]" :key="y" x1="0" :y1="y" x2="100" :y2="y" class="chart-grid-line" />
                <polyline class="trend-line total-line" :points="trendLinePoints.total" />
                <polyline class="trend-line success-line" :points="trendLinePoints.success" />
                <polyline class="trend-line failed-line" :points="trendLinePoints.failed" />
                <circle
                  v-for="point in trendPlotPoints"
                  :key="`total-${point.label}`"
                  class="trend-point total-point"
                  :cx="point.x"
                  :cy="point.totalY"
                  r="1.5"
                />
                <circle
                  v-for="point in trendPlotPoints"
                  :key="`success-${point.label}`"
                  class="trend-point success-point"
                  :cx="point.x"
                  :cy="point.successY"
                  r="1.5"
                />
                <circle
                  v-for="point in trendPlotPoints"
                  :key="`failed-${point.label}`"
                  class="trend-point failed-point"
                  :cx="point.x"
                  :cy="point.failedY"
                  r="1.5"
                />
              </svg>

              <div class="trend-x-axis">
                <button
                  v-for="item in visibleTrendData"
                  :key="item.label"
                  class="trend-x-item"
                  :class="{ active: hoveredTrendLabel === item.label }"
                  @mouseenter="hoveredTrendLabel = item.label"
                  @mouseleave="hoveredTrendLabel = ''"
                >
                  <strong>{{ item.total }}</strong>
                  <span>{{ item.label }}</span>
                  <small>成 {{ item.success }} / 败 {{ item.failed }}</small>
                  <div v-if="hoveredTrendLabel === item.label" class="trend-tooltip">
                    <div class="trend-tooltip-title">{{ item.label }}</div>
                    <div class="trend-tooltip-row"><span>总构建</span><strong>{{ item.total }}</strong></div>
                    <div class="trend-tooltip-row"><span>成功</span><strong class="success-text">{{ item.success }}</strong></div>
                    <div class="trend-tooltip-row"><span>失败</span><strong class="danger-text">{{ item.failed }}</strong></div>
                    <div class="trend-tooltip-row"><span>成功率</span><strong>{{ item.total ? Math.round((item.success / item.total) * 100) : 0 }}%</strong></div>
                  </div>
                </button>
              </div>
            </div>
          </div>
        </article>

        <article class="panel">
          <div class="panel-head">
            <div class="panel-head-main">
              <h2>最近活动</h2>
              <p>聚焦最新构建、发布和异常记录。</p>
            </div>
            <div class="activity-tabs">
              <button
                v-for="tab in activityTabs"
                :key="tab.id"
                class="activity-tab"
                :class="{ active: activeTab === tab.id }"
                @click="activeTab = tab.id"
              >
                <span v-html="tab.icon"></span>
                <span>{{ tab.label }}</span>
              </button>
            </div>
          </div>

          <div v-if="loadingActivities" class="panel-empty">加载活动数据中...</div>
          <div v-else-if="filteredActivities.length === 0" class="panel-empty">暂无活动记录</div>
          <div v-else class="activity-list timeline-list">
            <div
              v-for="activity in filteredActivities"
              :key="activity.id"
              class="activity-item"
            >
              <div class="activity-line"></div>
              <div class="activity-icon" :class="activity.status" v-html="getActivityIcon(activity.type)"></div>
              <div class="activity-body">
                <div class="activity-title-row">
                  <strong>{{ activity.title }}</strong>
                  <span class="status-chip" :class="activity.status">{{ getStatusText(activity.status) }}</span>
                </div>
                <p>{{ activity.description }}</p>
                <div class="activity-meta">
                  <span>{{ formatTime(activity.timestamp) }}</span>
                  <span>{{ activity.user }}</span>
                  <span class="activity-type-chip">{{ activity.type }}</span>
                </div>
              </div>
            </div>
          </div>
        </article>
      </div>

      <aside class="dashboard-side">
        <article class="panel panel-side panel-resource">
          <div class="panel-head compact">
            <div>
              <h2>资源状态</h2>
              <p>实时关注当前服务器资源使用率。</p>
            </div>
          </div>

          <div class="resource-list">
            <div v-for="metric in resourceMetrics" :key="metric.key" class="resource-item">
              <div class="resource-top">
                <span>{{ metric.label }}</span>
                <strong>{{ metric.value }}%</strong>
              </div>
              <div class="resource-track">
                <div class="resource-fill" :class="metric.key" :style="{ width: metric.value + '%' }"></div>
              </div>
              <small>{{ metric.note }}</small>
            </div>
          </div>
        </article>

        <article class="panel panel-side panel-actions">
          <div class="panel-head compact">
            <div>
              <h2>快捷操作</h2>
              <p>常用操作直接进入，不再分散在首页底部。</p>
            </div>
          </div>

          <div class="quick-grid">
            <button class="quick-btn" @click="createNewProject">
              <span v-html="Icons.Plus()"></span>
              <span>创建项目</span>
            </button>
            <button class="quick-btn" @click="deployVersion">
              <span v-html="Icons.Upload()"></span>
              <span>发布版本</span>
            </button>
            <button class="quick-btn" @click="viewLogs">
              <span v-html="Icons.File()"></span>
              <span>查看日志</span>
            </button>
            <button class="quick-btn" @click="systemSettings">
              <span v-html="Icons.Settings()"></span>
              <span>系统设置</span>
            </button>
          </div>
        </article>

        <article class="panel panel-side panel-tips">
          <div class="panel-head compact">
            <div>
              <h2>运行建议</h2>
              <p>根据当前状态给出简要动作建议。</p>
            </div>
          </div>

          <ul class="tips-list">
            <li>错误数高于 0 时，优先查看最近失败构建和日志。</li>
            <li>内存超过 75% 时，建议检查高频构建任务或扩容服务器。</li>
            <li>发布前先确认在线服务器数满足当前部署要求。</li>
          </ul>
        </article>
      </aside>
    </section>
  </main>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { apiWrapper, errorHandler } from '../utils/errorHandler'
import { buildAPI, projectsAPI, serversAPI, systemAPI } from '../utils/api'
import { Icons } from '../utils/icons'

const router = useRouter()

const statsLoading = ref(false)
const loadingActivities = ref(false)
const buildChartRange = ref('7')
const activeTab = ref('all')
const hoveredTrendLabel = ref('')

const stats = ref({
  projects: 0,
  builds: 0,
  servers: 0,
  errors: 0
})

const onlineServers = ref(0)

const resourceUsage = ref({
  cpu: 45,
  memory: 68,
  disk: 72
})

const activityTabs = ref([
  { id: 'all', label: '全部', icon: Icons.Activity() },
  { id: 'build', label: '构建', icon: Icons.Build() },
  { id: 'deploy', label: '发布', icon: Icons.Upload() },
  { id: 'error', label: '异常', icon: Icons.Alert() }
])

const activities = ref([])
const buildRecords = ref([])
const trendSource = ref({ projectCount: 0, buildCount: 0 })

const filteredActivities = computed(() => {
  if (activeTab.value === 'all') return activities.value
  return activities.value.filter((activity) => activity.type === activeTab.value)
})

const successRate = computed(() => {
  const builds = stats.value.builds || 0
  const errors = stats.value.errors || 0
  if (!builds) return 100
  return Math.max(0, Math.round(((builds - errors) / builds) * 100))
})

const systemHealth = computed(() => {
  if (stats.value.errors > 5) return { label: '需要立即处理', tone: 'danger' }
  if (stats.value.errors > 0 || resourceUsage.value.memory > 80) return { label: '运行中但需关注', tone: 'warning' }
  return { label: '系统运行稳定', tone: 'success' }
})

const currentFocus = computed(() => {
  if (stats.value.errors > 0) {
    return {
      title: '优先检查失败任务',
      description: '当前存在失败构建或异常记录，建议先处理最近告警。'
    }
  }

  if (resourceUsage.value.memory > 75) {
    return {
      title: '关注资源占用',
      description: '内存使用率偏高，建议观察构建并发和服务器负载。'
    }
  }

  return {
    title: '当前节奏平稳',
    description: '首页数据正常，可以继续安排发布或新建任务。'
  }
})

const summaryCards = computed(() => [
  {
    key: 'projects',
    label: '项目总数',
    value: stats.value.projects,
    badge: '项目池',
    note: '当前可维护项目数量',
    tone: 'blue',
    icon: Icons.Folder()
  },
  {
    key: 'builds',
    label: '累计构建',
    value: stats.value.builds,
    badge: '流水线',
    note: `成功率 ${successRate.value}%`,
    tone: 'green',
    icon: Icons.Build()
  },
  {
    key: 'servers',
    label: '活跃服务器',
    value: stats.value.servers,
    badge: '基础设施',
    note: `${onlineServers.value} 台在线`,
    tone: 'amber',
    icon: Icons.Server()
  },
  {
    key: 'errors',
    label: '异常数量',
    value: stats.value.errors,
    badge: '告警中心',
    note: stats.value.errors > 0 ? '建议立即排查' : '暂无高优先级问题',
    tone: 'red',
    icon: Icons.Alert()
  }
])

const visibleTrendData = computed(() => {
  const rangeDays = Number(buildChartRange.value) || 7
  const bucketCount = rangeDays === 7 ? 7 : rangeDays === 30 ? 10 : 12
  const bucketSpan = Math.max(1, Math.ceil(rangeDays / bucketCount))
  const now = new Date()
  const startBase = new Date(now)
  startBase.setHours(0, 0, 0, 0)
  startBase.setDate(startBase.getDate() - rangeDays + 1)

  const buckets = Array.from({ length: bucketCount }, (_, index) => {
    const start = new Date(startBase)
    start.setDate(startBase.getDate() + index * bucketSpan)

    const end = new Date(start)
    end.setDate(start.getDate() + bucketSpan)

    return {
      label: rangeDays === 7
        ? `${start.getMonth() + 1}/${start.getDate()}`
        : `${start.getMonth() + 1}/${start.getDate()}-${end.getMonth() + 1}/${Math.max(start.getDate(), end.getDate() - 1)}`,
      start,
      end,
      success: 0,
      failed: 0,
      total: 0
    }
  })

  buildRecords.value.forEach((build) => {
    const buildTime = new Date(build.timestamp)
    const bucket = buckets.find((item) => buildTime >= item.start && buildTime < item.end)
    if (!bucket) return

    if (build.status === 'success') {
      bucket.success += 1
    } else if (['error', 'failed', 'cancelled'].includes(build.status)) {
      bucket.failed += 1
    }
    bucket.total += 1
  })

  const max = Math.max(...buckets.map((item) => item.total), 1)

  return buckets.map((item) => ({
    label: item.label,
    success: item.success,
    failed: item.failed,
    total: item.total,
    successWidth: `${(item.success / max) * 100}%`,
    failedWidth: `${(item.failed / max) * 100}%`,
    successHeight: `${(item.success / max) * 100}%`,
    failedHeight: `${(item.failed / max) * 100}%`
  }))
})

const trendTotals = computed(() => visibleTrendData.value.reduce((acc, item) => {
  acc.success += item.success
  acc.failed += item.failed
  return acc
}, { success: 0, failed: 0 }))

const peakTrend = computed(() => {
  if (!visibleTrendData.value.length) {
    return { label: '暂无数据', total: 0 }
  }

  return visibleTrendData.value.reduce((peak, item) => {
    return item.total > peak.total ? item : peak
  }, visibleTrendData.value[0])
})

const trendAverage = computed(() => {
  if (!visibleTrendData.value.length) return '0 / 桶'
  const total = visibleTrendData.value.reduce((sum, item) => sum + item.total, 0)
  return `${(total / visibleTrendData.value.length).toFixed(1)} / 桶`
})

const trendSuccessRate = computed(() => {
  const total = trendTotals.value.success + trendTotals.value.failed
  if (!total) return 0
  return Math.round((trendTotals.value.success / total) * 100)
})

const trendFailureRate = computed(() => {
  const total = trendTotals.value.success + trendTotals.value.failed
  if (!total) return 0
  return Math.round((trendTotals.value.failed / total) * 100)
})

const trendDelta = computed(() => {
  const items = visibleTrendData.value
  if (items.length < 2) {
    return { label: '数据不足', tone: 'neutral' }
  }

  const middle = Math.ceil(items.length / 2)
  const firstHalf = items.slice(0, middle).reduce((sum, item) => sum + item.total, 0)
  const secondHalf = items.slice(middle).reduce((sum, item) => sum + item.total, 0)
  const diff = secondHalf - firstHalf

  if (diff > 0) return { label: `上升 +${diff}`, tone: 'positive' }
  if (diff < 0) return { label: `下降 ${diff}`, tone: 'negative' }
  return { label: '持平', tone: 'neutral' }
})

const trendAlert = computed(() => {
  if (!trendSource.value.buildCount) {
    return { title: '暂无样本', text: '等待更多构建后生成可靠判断。', tone: 'neutral' }
  }

  if (trendFailureRate.value >= 30) {
    return { title: '失败偏高', text: '当前失败占比较高，建议先查看失败日志。', tone: 'danger' }
  }

  if (peakTrend.value.total >= 10) {
    return { title: '峰值明显', text: '当前周期存在高峰时段，注意资源与并发。', tone: 'warning' }
  }

  return { title: '趋势平稳', text: '当前构建波动正常，可继续按计划执行。', tone: 'success' }
})

const trendHeadline = computed(() => {
  const rangeLabel = {
    '7': '最近 7 天',
    '30': '最近 30 天',
    '90': '最近 90 天'
  }[buildChartRange.value] || '当前周期'

  if (!trendSource.value.buildCount) {
    return `${rangeLabel}暂无足够构建记录，当前展示基础趋势框架。`
  }

  return `${rangeLabel}累计 ${trendSource.value.buildCount} 条构建记录，峰值出现在 ${peakTrend.value.label}。`
})

const trendPlotPoints = computed(() => {
  const items = visibleTrendData.value
  const max = Math.max(...items.map((item) => item.total), 1)

  return items.map((item, index) => {
    const x = items.length === 1 ? 50 : 6 + (index / Math.max(items.length - 1, 1)) * 88
    const projectY = (value) => 38 - ((value || 0) / max) * 28
    return {
      label: item.label,
      x,
      totalY: projectY(item.total),
      successY: projectY(item.success),
      failedY: projectY(item.failed)
    }
  })
})

const trendLinePoints = computed(() => {
  const toPoints = (key) => trendPlotPoints.value.map((point) => `${point.x},${point[key]}`).join(' ')
  return {
    total: toPoints('totalY'),
    success: toPoints('successY'),
    failed: toPoints('failedY')
  }
})

const resourceMetrics = computed(() => [
  {
    key: 'cpu',
    label: 'CPU 使用率',
    value: resourceUsage.value.cpu,
    note: resourceUsage.value.cpu > 80 ? '构建高峰中' : '负载稳定'
  },
  {
    key: 'memory',
    label: '内存使用率',
    value: resourceUsage.value.memory,
    note: resourceUsage.value.memory > 75 ? '建议重点关注' : '空间充足'
  },
  {
    key: 'disk',
    label: '磁盘使用率',
    value: resourceUsage.value.disk,
    note: resourceUsage.value.disk > 85 ? '建议清理历史产物' : '存储健康'
  }
])

const fallbackActivities = () => ([
  {
    id: 'fallback-1',
    type: 'build',
    title: '首页已切换为聚合视图',
    description: '当前后端没有返回最近构建数据时，会展示基础提示信息。',
    user: '系统',
    timestamp: new Date(Date.now() - 1000 * 60 * 5),
    status: 'info'
  },
  {
    id: 'fallback-2',
    type: 'deploy',
    title: '可以从右侧快捷入口继续操作',
    description: '支持直接进入项目、构建、发布和系统设置页面。',
    user: '系统',
    timestamp: new Date(Date.now() - 1000 * 60 * 18),
    status: 'success'
  }
])

const normalizeProjects = (data) => data?.projects || data?.data?.projects || (Array.isArray(data) ? data : [])
const normalizeServers = (data) => data?.data || data || []
const normalizeBuilds = (data) => data?.builds || data?.data?.builds || (Array.isArray(data) ? data : [])

const mapBuildToActivity = (build, index, projectName) => {
  const status = build.status || 'info'
  const activityType = status === 'success' || status === 'failed' || status === 'error' ? 'build' : 'deploy'
  const tag = build.tag || build.version || '未命名版本'
  const startedAt = build.start_time || build.created_at || build.updated_at || new Date().toISOString()

  return {
    id: build.id || `${projectName}-${index}-${tag}`,
    type: activityType,
    title: `${projectName} ${getStatusText(status)}`,
    description: `标签 ${tag}${build.duration ? `，耗时 ${build.duration}s` : ''}`,
    user: build.triggered_by || build.operator || '系统',
    timestamp: new Date(startedAt),
    status: status === 'failed' ? 'error' : status
  }
}

const mapBuildRecord = (build, projectName) => ({
  id: build.id || `${projectName}-${build.tag || build.version || 'build'}`,
  projectName,
  status: build.status === 'failed' ? 'error' : (build.status || 'info'),
  timestamp: build.start_time || build.created_at || build.updated_at || new Date().toISOString()
})

const loadStats = async () => {
  statsLoading.value = true
  try {
    const [projectsResult, serversResult, systemStatsResult] = await Promise.all([
      apiWrapper.get(projectsAPI.getProjects()),
      apiWrapper.get(serversAPI.getServers()),
      apiWrapper.get(systemAPI.getSystemStats())
    ])

    const projectList = projectsResult.success ? normalizeProjects(projectsResult.data) : []
    const serverList = serversResult.success ? normalizeServers(serversResult.data) : []
    const systemStats = systemStatsResult.success ? (systemStatsResult.data?.data || systemStatsResult.data || {}) : {}

    stats.value = {
      projects: systemStats.projectCount ?? projectList.length,
      builds: systemStats.buildCount ?? stats.value.builds,
      servers: serverList.length,
      errors: systemStats.errorCount ?? stats.value.errors
    }

    onlineServers.value = serverList.filter((server) => server.status === 'online').length

    resourceUsage.value = {
      cpu: Number(systemStats.cpuUsage ?? resourceUsage.value.cpu),
      memory: Number(systemStats.memoryUsage ?? resourceUsage.value.memory),
      disk: Number(systemStats.diskUsage ?? resourceUsage.value.disk)
    }
  } catch (error) {
    errorHandler.handleError('加载统计数据失败')
  } finally {
    statsLoading.value = false
  }
}

const loadActivities = async () => {
  loadingActivities.value = true
  try {
    const projectsResult = await apiWrapper.get(projectsAPI.getProjects())
    const projectList = projectsResult.success ? normalizeProjects(projectsResult.data) : []
    const topProjects = projectList.slice(0, 8)

    if (topProjects.length === 0) {
      trendSource.value = { projectCount: 0, buildCount: 0 }
      activities.value = fallbackActivities()
      return
    }

    const historyResults = await Promise.all(
      topProjects.map((project) => apiWrapper.get(buildAPI.getBuildHistory(project.name || project.id)))
    )

    const mergedActivities = historyResults.flatMap((result, index) => {
      if (!result.success) return []
      const project = topProjects[index]
      const projectName = project.name || project.id || '项目'
      return normalizeBuilds(result.data)
        .slice(0, 3)
        .map((build, buildIndex) => mapBuildToActivity(build, buildIndex, projectName))
    })

    buildRecords.value = historyResults.flatMap((result, index) => {
      if (!result.success) return []
      const project = topProjects[index]
      const projectName = project.name || project.id || '项目'
      return normalizeBuilds(result.data).map((build) => mapBuildRecord(build, projectName))
    })

    trendSource.value = {
      projectCount: topProjects.length,
      buildCount: buildRecords.value.length
    }

    activities.value = mergedActivities
      .sort((a, b) => new Date(b.timestamp) - new Date(a.timestamp))
      .slice(0, 8)

    if (activities.value.length === 0) {
      activities.value = fallbackActivities()
    }

    if (!stats.value.builds && mergedActivities.length > 0) {
      stats.value.builds = mergedActivities.length
      stats.value.errors = mergedActivities.filter((item) => item.status === 'error').length
    }
  } catch (error) {
    buildRecords.value = []
    trendSource.value = { projectCount: 0, buildCount: 0 }
    activities.value = fallbackActivities()
    errorHandler.handleError('加载活动数据失败')
  } finally {
    loadingActivities.value = false
  }
}

const refreshDashboard = async () => {
  await Promise.all([loadStats(), loadActivities()])
  errorHandler.handleSuccess('首页数据已刷新')
}

const getActivityIcon = (type) => {
  const iconMap = {
    build: Icons.Build(),
    deploy: Icons.Upload(),
    error: Icons.Alert()
  }
  return iconMap[type] || Icons.Activity()
}

const getStatusText = (status) => {
  const statusMap = {
    success: '成功',
    error: '失败',
    info: '信息',
    warning: '警告',
    pending: '进行中'
  }
  return statusMap[status] || status
}

const formatTime = (timestamp) => {
  const now = new Date()
  const diff = now - timestamp
  const minutes = Math.floor(diff / 1000 / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)

  if (minutes < 1) return '刚刚'
  if (minutes < 60) return `${minutes}分钟前`
  if (hours < 24) return `${hours}小时前`
  return `${days}天前`
}

const createNewProject = () => router.push('/projects')
const startBuild = () => router.push('/build')
const deployVersion = () => router.push('/releases')
const viewLogs = () => router.push('/build')
const systemSettings = () => router.push('/manage')

let refreshInterval = null

onMounted(() => {
  loadStats()
  loadActivities()
  refreshInterval = setInterval(() => {
    loadStats()
  }, 30000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>

<style scoped>
.dashboard-page {
  margin-left: 260px;
  min-height: 100vh;
  padding: 76px 18px 18px;
  background:
    radial-gradient(circle at top left, color-mix(in srgb, var(--color-primary) 16%, transparent), transparent 28%),
    linear-gradient(180deg, var(--bg-primary) 0%, var(--bg-secondary) 100%);
  color: var(--text-primary);
}

.hero-panel,
.panel,
.metric-card {
  border: 1px solid var(--border-primary);
  box-shadow: 0 10px 24px rgba(10, 16, 30, 0.14);
}

.hero-panel {
  display: grid;
  grid-template-columns: 1.5fr 0.9fr;
  gap: 14px;
  margin-bottom: 14px;
}

.hero-copy,
.hero-status-card,
.panel,
.metric-card {
  background: color-mix(in srgb, var(--surface-primary) 92%, transparent);
  backdrop-filter: blur(10px);
  border-radius: 16px;
}

.hero-copy {
  padding: 14px 16px;
  position: relative;
}

.hero-copy::after {
  content: '';
  position: absolute;
  left: 16px;
  right: 16px;
  bottom: 0;
  height: 1px;
  background: color-mix(in srgb, var(--border-primary) 78%, transparent);
}

.hero-eyebrow {
  display: inline-flex;
  align-items: center;
  padding: 4px 9px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-primary) 16%, transparent);
  color: var(--color-primary-light);
  font-size: 10px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.hero-copy h1 {
  margin: 8px 0 6px;
  font-size: 22px;
  line-height: 1.1;
}

.hero-copy p {
  margin: 0;
  max-width: 560px;
  color: var(--text-secondary);
  line-height: 1.45;
  font-size: 12px;
}

.hero-actions {
  display: flex;
  gap: 8px;
  margin-top: 12px;
}

.btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 12px;
  border-radius: 9px;
  border: 1px solid transparent;
  cursor: pointer;
  font-size: 12px;
  font-weight: 600;
  transition: transform 0.2s ease, border-color 0.2s ease, background 0.2s ease;
}

.btn:hover {
  transform: translateY(-1px);
}

.btn-primary {
  background: linear-gradient(135deg, var(--color-primary-light), var(--color-primary-dark));
  color: #fff;
}

.btn-secondary,
.btn-outline {
  background: color-mix(in srgb, var(--surface-secondary) 88%, transparent);
  color: var(--text-primary);
  border-color: var(--border-primary);
}

.hero-status-card {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.status-card-head {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--text-primary);
  font-size: 12px;
  font-weight: 600;
}

.status-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}

.status-dot.success { background: var(--color-success); }
.status-dot.warning { background: var(--color-warning); }
.status-dot.danger { background: var(--color-danger); }

.status-card-main strong {
  display: block;
  font-size: 16px;
  margin-bottom: 4px;
}

.status-card-main p {
  margin: 0;
  color: var(--text-secondary);
  line-height: 1.45;
  font-size: 12px;
}

.status-card-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.status-card-grid div {
  padding: 8px 10px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--surface-secondary) 72%, transparent);
}

.status-card-grid span {
  display: block;
  margin-bottom: 6px;
  color: var(--text-tertiary);
  font-size: 11px;
}

.status-card-grid strong {
  font-size: 15px;
}

.metric-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 14px;
}

.metric-card {
  padding: 10px 12px;
  min-height: 104px;
}

.metric-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.metric-card-foot {
  margin-top: auto;
}

.metric-icon {
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: color-mix(in srgb, var(--surface-secondary) 78%, transparent);
}

.metric-icon :deep(svg) {
  width: 15px;
  height: 15px;
}

.metric-badge {
  padding: 3px 7px;
  border-radius: 999px;
  font-size: 10px;
  color: var(--text-primary);
  background: color-mix(in srgb, var(--surface-secondary) 78%, transparent);
}

.metric-card-value {
  font-size: 21px;
  font-weight: 700;
  margin-bottom: 4px;
}

.metric-card-label {
  color: var(--text-primary);
  font-size: 12px;
  margin-bottom: 4px;
}

.metric-card-foot {
  color: var(--text-secondary);
  font-size: 11px;
}

.metric-card.blue { border-color: color-mix(in srgb, var(--color-primary) 35%, var(--border-primary)); }
.metric-card.green { border-color: color-mix(in srgb, var(--color-success) 35%, var(--border-primary)); }
.metric-card.amber { border-color: color-mix(in srgb, var(--color-warning) 35%, var(--border-primary)); }
.metric-card.red { border-color: color-mix(in srgb, var(--color-danger) 35%, var(--border-primary)); }

.dashboard-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.7fr) minmax(320px, 0.95fr);
  gap: 14px;
}

.dashboard-main,
.dashboard-side {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.panel {
  padding: 14px;
  position: relative;
}

.panel-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
  margin-bottom: 16px;
  position: relative;
  z-index: 1;
}

.panel-head-main {
  flex: 1;
  min-width: 0;
}

.panel-head h2 {
  margin: 0 0 6px;
  font-size: 16px;
}

.panel-head p {
  margin: 0;
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.panel-select {
  min-width: 130px;
  height: 40px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid var(--border-primary);
  background: var(--bg-primary);
  color: var(--text-primary);
  align-self: center;
}

.trend-chart {
  display: flex;
  flex-direction: column;
  gap: 14px;
  position: relative;
  z-index: 1;
}

.trend-overview-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  padding: 14px 16px;
  border-radius: 16px;
  background: color-mix(in srgb, var(--surface-secondary) 75%, transparent);
}

.trend-overview-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.trend-overview-main strong {
  font-size: 16px;
  color: var(--text-primary);
}

.trend-overview-main span {
  font-size: 13px;
  color: var(--text-secondary);
}

.trend-legend {
  display: flex;
  align-items: center;
  gap: 14px;
  color: var(--text-secondary);
  font-size: 12px;
}

.trend-alert {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 210px;
  padding: 10px 12px;
  border-radius: 12px;
  border: 1px solid var(--border-primary);
}

.trend-alert strong {
  font-size: 13px;
}

.trend-alert span {
  font-size: 12px;
  color: var(--text-secondary);
}

.trend-alert.success {
  background: color-mix(in srgb, var(--color-success) 10%, transparent);
}

.trend-alert.warning {
  background: color-mix(in srgb, var(--color-warning) 12%, transparent);
}

.trend-alert.danger {
  background: color-mix(in srgb, var(--color-danger) 12%, transparent);
}

.trend-alert.neutral {
  background: color-mix(in srgb, var(--surface-secondary) 72%, transparent);
}

.trend-legend span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.legend-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
}

.legend-dot.success { background: var(--color-success); }
.legend-dot.failed { background: var(--color-danger); }

.trend-summary {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 14px;
}

.trend-summary div {
  padding: 10px 12px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-secondary) 78%, transparent);
}

.trend-summary span {
  display: block;
  margin-bottom: 6px;
  color: var(--text-tertiary);
  font-size: 12px;
}

.trend-summary strong {
  font-size: 17px;
}

.trend-summary strong.positive {
  color: var(--color-success);
}

.trend-summary strong.negative {
  color: var(--color-danger);
}

.trend-summary strong.neutral {
  color: var(--text-primary);
}

.trend-board {
  padding: 14px;
  border-radius: 16px;
  background: linear-gradient(180deg, color-mix(in srgb, var(--surface-secondary) 84%, transparent), color-mix(in srgb, var(--surface-primary) 92%, transparent));
  border: 1px solid color-mix(in srgb, var(--border-primary) 78%, transparent);
}

.trend-svg {
  width: 100%;
  height: 220px;
  overflow: visible;
}

.chart-grid-line {
  stroke: color-mix(in srgb, var(--border-primary) 70%, transparent);
  stroke-width: 0.3;
}

.trend-line {
  fill: none;
  stroke-width: 0.9;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.total-line { stroke: var(--color-primary); }
.success-line { stroke: var(--color-success); }
.failed-line { stroke: var(--color-danger); }

.trend-point {
  stroke: var(--surface-primary);
  stroke-width: 0.4;
}

.total-point { fill: var(--color-primary); }
.success-point { fill: var(--color-success); }
.failed-point { fill: var(--color-danger); }

.trend-x-axis {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(88px, 1fr));
  gap: 10px;
  margin-top: 10px;
}

.trend-x-item {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 4px;
  align-items: center;
  padding: 8px 6px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--surface-primary) 76%, transparent);
  border: 1px solid color-mix(in srgb, var(--border-primary) 78%, transparent);
  cursor: default;
}

.trend-x-item.active {
  border-color: color-mix(in srgb, var(--color-primary) 40%, var(--border-primary));
  background: color-mix(in srgb, var(--surface-primary) 92%, transparent);
}

.trend-x-item strong {
  color: var(--text-primary);
  font-size: 15px;
}

.trend-x-item span {
  color: var(--text-secondary);
  font-size: 11px;
}

.trend-x-item small {
  color: var(--text-tertiary);
  font-size: 10px;
}

.trend-tooltip {
  position: absolute;
  left: 50%;
  bottom: calc(100% + 10px);
  transform: translateX(-50%);
  min-width: 140px;
  padding: 10px 12px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-primary) 94%, transparent);
  border: 1px solid var(--border-primary);
  box-shadow: 0 14px 28px rgba(0, 0, 0, 0.18);
  z-index: 5;
}

.trend-tooltip::after {
  content: '';
  position: absolute;
  left: 50%;
  top: 100%;
  transform: translateX(-50%);
  border: 6px solid transparent;
  border-top-color: color-mix(in srgb, var(--surface-primary) 94%, transparent);
}

.trend-tooltip-title {
  margin-bottom: 8px;
  color: var(--text-primary);
  font-size: 12px;
  font-weight: 700;
}

.trend-tooltip-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  font-size: 12px;
  color: var(--text-secondary);
}

.trend-tooltip-row + .trend-tooltip-row {
  margin-top: 4px;
}

.trend-tooltip-row strong {
  color: var(--text-primary);
}

.success-text {
  color: var(--color-success) !important;
}

.danger-text {
  color: var(--color-danger) !important;
}

.trend-column-meta { display: none; }

.activity-tabs {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  align-self: center;
  justify-content: flex-end;
}

.activity-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 38px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid var(--border-primary);
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
}

.activity-tab.active {
  background: color-mix(in srgb, var(--color-primary) 18%, transparent);
  color: var(--text-primary);
  border-color: color-mix(in srgb, var(--color-primary) 35%, var(--border-primary));
}

.activity-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  position: relative;
  z-index: 1;
}

.timeline-list {
  position: relative;
}

.activity-item {
  position: relative;
  display: flex;
  gap: 14px;
  padding: 16px;
  border-radius: 18px;
  background: color-mix(in srgb, var(--surface-secondary) 72%, transparent);
  border: 1px solid color-mix(in srgb, var(--border-primary) 82%, transparent);
}

.activity-line {
  position: absolute;
  left: 36px;
  top: 56px;
  bottom: -14px;
  width: 1px;
  background: color-mix(in srgb, var(--border-primary) 80%, transparent);
}

.activity-item:last-child .activity-line {
  display: none;
}

.activity-icon {
  width: 42px;
  height: 42px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 14px;
  flex-shrink: 0;
  background: color-mix(in srgb, var(--surface-tertiary) 76%, transparent);
}

.activity-icon.success { color: var(--color-success); }
.activity-icon.error { color: var(--color-danger); }
.activity-icon.info { color: var(--color-info); }

.activity-icon :deep(svg) {
  width: 20px;
  height: 20px;
}

.activity-body {
  min-width: 0;
  flex: 1;
}

.activity-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.activity-body strong {
  font-size: 15px;
}

.activity-body p {
  margin: 8px 0;
  color: var(--text-secondary);
  line-height: 1.6;
}

.activity-meta {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  color: var(--text-tertiary);
  font-size: 12px;
}

.activity-type-chip {
  padding: 3px 8px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--surface-tertiary) 75%, transparent);
  color: var(--text-secondary);
  text-transform: uppercase;
}

.status-chip {
  padding: 5px 10px;
  border-radius: 999px;
  font-size: 11px;
  white-space: nowrap;
}

.status-chip.success { background: color-mix(in srgb, var(--color-success) 15%, transparent); color: var(--color-success); }
.status-chip.error { background: color-mix(in srgb, var(--color-danger) 15%, transparent); color: var(--color-danger); }
.status-chip.info { background: color-mix(in srgb, var(--color-info) 15%, transparent); color: var(--color-info); }

.resource-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  position: relative;
  z-index: 1;
}

.panel-side {
  position: relative;
  overflow: hidden;
}

.panel-side::before {
  content: '';
  position: absolute;
  inset: 0 0 auto 0;
  height: 3px;
  opacity: 0.9;
}

.panel-resource::before {
  background: linear-gradient(90deg, var(--color-primary), var(--color-success));
}

.panel-actions::before {
  background: linear-gradient(90deg, var(--color-info), var(--color-primary-light));
}

.panel-tips::before {
  background: linear-gradient(90deg, var(--color-warning), var(--color-danger));
}

.resource-item {
  padding: 12px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--surface-secondary) 70%, transparent);
}

.resource-top {
  display: flex;
  justify-content: space-between;
  margin-bottom: 10px;
  font-size: 14px;
  color: var(--text-primary);
}

.resource-track {
  height: 10px;
  border-radius: 999px;
  background: var(--bg-primary);
  overflow: hidden;
}

.resource-fill {
  height: 100%;
  border-radius: inherit;
}

.resource-fill.cpu { background: linear-gradient(90deg, var(--color-primary-light), var(--color-primary-dark)); }
.resource-fill.memory { background: linear-gradient(90deg, color-mix(in srgb, var(--color-success) 82%, white), var(--color-success)); }
.resource-fill.disk { background: linear-gradient(90deg, color-mix(in srgb, var(--color-warning) 82%, white), var(--color-warning)); }

.resource-item small {
  display: block;
  margin-top: 10px;
  color: var(--text-tertiary);
}

.quick-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  position: relative;
  z-index: 1;
}

.quick-btn {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px;
  border-radius: 14px;
  border: 1px solid var(--border-primary);
  background: color-mix(in srgb, var(--surface-secondary) 72%, transparent);
  color: var(--text-primary);
  cursor: pointer;
  transition: background 0.2s ease, transform 0.2s ease;
  justify-content: flex-start;
}

.quick-btn:hover {
  background: color-mix(in srgb, var(--color-primary) 14%, var(--surface-secondary));
  transform: translateY(-1px);
}

.quick-btn :deep(svg) {
  width: 18px;
  height: 18px;
}

.tips-list {
  margin: 0;
  padding-left: 18px;
  color: var(--text-secondary);
  line-height: 1.65;
  position: relative;
  z-index: 1;
}

.tips-list li + li {
  margin-top: 10px;
}

.panel-empty {
  padding: 20px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--surface-secondary) 70%, transparent);
  color: var(--text-secondary);
  text-align: center;
}

@media (max-width: 1200px) {
  .metric-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .dashboard-grid,
  .hero-panel {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .dashboard-page {
    margin-left: 0;
    padding: 72px 16px 16px;
  }

  .hero-actions,
  .quick-grid,
  .status-card-grid,
  .metric-grid {
    grid-template-columns: 1fr;
    flex-direction: column;
  }

  .hero-actions {
    display: flex;
  }

  .trend-summary,
  .quick-grid {
    grid-template-columns: 1fr;
  }

  .trend-overview-bar {
    grid-template-columns: 1fr;
    flex-direction: column;
    align-items: flex-start;
  }

  .trend-legend,
  .trend-column-meta {
    flex-wrap: wrap;
  }

  .trend-tooltip {
    display: none;
  }

  .panel-head,
  .activity-title-row {
    flex-direction: column;
    align-items: flex-start;
  }

  .activity-tabs {
    justify-content: flex-start;
  }

  .trend-row {
    grid-template-columns: 1fr;
  }
}
</style>
