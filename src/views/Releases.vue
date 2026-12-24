<template>
  <main class="releases-content">
    <div class="content-header">
      <div class="header-title">
        <h1>📦 版本管理</h1>
        <p>管理和发布项目版本</p>
      </div>
      <div class="header-actions">
        <button class="btn btn-primary" @click="openCreateReleaseModal" :disabled="!selectedProject || !selectedEnvironment">
          <span class="btn-icon">➕</span>
          <span>新增版本</span>
        </button>
        <span v-if="!selectedProject || !selectedEnvironment" class="action-hint">先选择项目和环境后可新增/编辑版本</span>
        <button class="btn btn-outline" @click="loadReleases">
          <span class="btn-icon">🔄</span>
          <span>刷新</span>
        </button>
      </div>
    </div>

    <div class="content-body">
      <div class="releases-section">
        <div class="releases-hero">
          <div class="releases-hero-copy">
            <span class="hero-eyebrow">Release Center</span>
            <h2>版本发布总览</h2>
            <p>选择项目和环境后，集中查看安装包、镜像和版本详情，提升发布检索效率。</p>
          </div>
          <div class="releases-hero-metrics" v-if="releases.length > 0">
            <div class="hero-metric-card">
              <span>版本数量</span>
              <strong>{{ releases.length }}</strong>
            </div>
            <div class="hero-metric-card">
              <span>镜像总数</span>
              <strong>{{ totalImages }}</strong>
            </div>
            <div class="hero-metric-card">
              <span>最近发布</span>
              <strong>{{ latestReleaseDate }}</strong>
            </div>
          </div>
        </div>

        <!-- 筛选器 -->
        <div class="releases-header card-block">
          <div class="header-title">
            <h2>📋 发布版本列表</h2>
            <div class="header-actions">
              <div class="filter-group">
                <label for="projectSelect">项目:</label>
                <select id="projectSelect" v-model="selectedProject" class="form-control" @change="onProjectChange">
                  <option value="">请选择项目...</option>
                  <option v-for="project in projects" :key="project.name" :value="project.name">
                    {{ project.name }}
                  </option>
                </select>
              </div>
              <div class="filter-group">
                <label for="environmentSelect">环境:</label>
                <select id="environmentSelect" v-model="selectedEnvironment" class="form-control" @change="loadReleases">
                  <option value="">请选择环境...</option>
                  <option v-for="(env, index) in environments" :key="env.id || env._id || index" :value="env.id || env._id">
                    {{ env.name }}
                  </option>
                </select>
              </div>
            </div>
          </div>
        </div>

        <!-- 统计栏 -->
        <div v-if="releases.length > 0" class="servers-stats card-block compact-stats">
          <span class="servers-count">当前环境下共找到 <strong>{{ releases.length }}</strong> 个版本，镜像总数 <strong>{{ totalImages }}</strong>，最近发布时间 {{ latestReleaseDate }}</span>
        </div>

        <!-- 加载状态 -->
        <div v-if="loading" class="loading-state">
          <div class="spinner"></div>
          <p>正在加载版本列表...</p>
        </div>

        <!-- 空状态 -->
        <div v-else-if="!selectedProject || !selectedEnvironment" class="empty-state">
          <div class="icon">📋</div>
          <p>请先选择项目和环境查看版本历史</p>
          <small class="empty-hint">选择完成后，右上角可直接新增版本，列表操作区可编辑或删除版本。</small>
        </div>

        <div v-else-if="releases.length === 0" class="empty-state">
          <div class="icon">📋</div>
          <p>暂无版本发布</p>
        </div>

        <!-- 版本列表表格 -->
        <div v-else class="build-table-container card-block table-shell">
          <DataTable
            :data="releases"
            :columns="tableColumns"
            :loading="loading"
            :showRefresh="false"
            @refresh="loadReleases"
          >
            <template #tag_name="{ item }">
              <div class="version-tag">
                <span class="version-icon">🏷️</span>
                <strong>{{ item.tag_name }}</strong>
              </div>
            </template>

            <template #cpu_arch="{ item }">
              <span class="arch-badge" :class="`arch-${detectCpuArch(item.package_name).arch}`">
                <span class="arch-icon">{{ getArchIcon(detectCpuArch(item.package_name).arch) }}</span>
                {{ detectCpuArch(item.package_name).label }}
              </span>
            </template>

            <template #package_name="{ item }">
              <div class="package-name-wrapper">
                <span class="package-name">{{ getShortPackageName(item.package_name) }}</span>
                <button class="copy-btn" @click="copyToClipboard(getShortPackageName(item.package_name))" title="复制文件名">📋</button>
              </div>
            </template>

            <template #package_md5="{ item }">
              <div class="md5-wrapper" v-if="item.package_md5">
                <span class="md5-text" :title="item.package_md5">{{ item.package_md5.substring(0, 8) }}...</span>
                <button class="copy-btn" @click="copyToClipboard(item.package_md5)" title="复制完整MD5">📋</button>
              </div>
              <span v-else class="no-data">-</span>
            </template>

            <template #timestamp="{ item }">
              <div class="timestamp-wrapper">
                <span class="timestamp-icon">📅</span>
                <span class="timestamp">{{ formatTimestamp(item.timestamp) }}</span>
              </div>
            </template>

            <template #images="{ item }">
              <button 
                v-if="item.images && item.images.length > 0" 
                class="btn-images" 
                @click="showImagesModal(item)"
              >
                <span class="images-icon">🖼️</span>
                <span class="images-text">查看镜像</span>
                <span class="images-count">{{ item.images.length }}</span>
              </button>
              <span v-else class="no-images">-</span>
            </template>

            <template #item-actions="{ item }">
              <div class="action-btns action-btns-compact">
                <button class="btn-action btn-link" @click="copyToClipboard(getDownloadUrl(item))" title="复制下载链接">
                  <span class="btn-action-icon">🔗</span>
                  <span class="btn-action-text">链接</span>
                </button>
                <button class="btn-action btn-edit" @click="openEditReleaseModal(item)" title="编辑版本">
                  <span class="btn-action-icon">✏️</span>
                  <span class="btn-action-text">编辑</span>
                </button>
                <button class="btn-action btn-view" @click="showReleaseDetail(item)" title="查看详情">
                  <span class="btn-action-icon">👁️</span>
                  <span class="btn-action-text">详情</span>
                </button>
                <button class="btn-action btn-download" @click="downloadRelease(item)" title="下载安装包">
                  <span class="btn-action-icon">⬇️</span>
                </button>
                <button class="btn-action btn-delete" @click="deleteReleaseItem(item)" title="删除版本">
                  <span class="btn-action-icon">🗑️</span>
                </button>
              </div>
            </template>
          </DataTable>
        </div>
      </div>
    </div>

    <!-- 镜像详情模态框 -->
    <div v-if="showImagesDialog" class="modal-overlay" @click.self="closeImagesModal">
      <div class="modal-content images-modal">
        <div class="modal-header">
          <h3>🖼️ 镜像文件列表</h3>
          <div class="modal-header-info">
            <span class="release-tag">{{ currentRelease?.tag_name }}</span>
          </div>
          <button class="modal-close" @click="closeImagesModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="images-grid">
            <div v-for="(image, index) in currentImages" :key="index" class="image-card">
              <div class="image-main">
                <div class="image-icon">🐳</div>
                <div class="image-info">
                  <div class="image-name">{{ image.name }}</div>
                  <div class="image-subtitle">容器镜像资源</div>
                </div>
              </div>
              <div class="image-meta-block" v-if="image.md5">
                <div class="md5-label">MD5 校验</div>
                <div class="image-md5">
                  <span class="md5-value">{{ image.md5.substring(0, 16) }}...</span>
                  <button class="copy-btn-sm" @click="copyToClipboard(image.md5)" title="复制MD5">📋</button>
                </div>
              </div>
              <!-- <button class="btn-download-image" @click="downloadImage(image)" title="下载镜像">
                ⬇️
              </button> -->
            </div>
          </div>
          <div v-if="currentImages.length === 0" class="empty-images">
            暂无镜像文件
          </div>
        </div>
        <div class="modal-footer">
          <span class="images-total">共 {{ currentImages.length }} 个镜像</span>
          <button type="button" class="btn btn-secondary" @click="closeImagesModal">关闭</button>
        </div>
      </div>
    </div>

    <!-- 版本详情模态框 -->
    <div v-if="showDetailDialog" class="modal-overlay" @click.self="closeDetailModal">
      <div class="modal-content detail-modal">
        <div class="modal-header">
          <h3>📦 版本详情</h3>
          <button class="modal-close" @click="closeDetailModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="detail-hero">
            <div class="detail-hero-main">
              <span class="detail-kicker">Release</span>
              <strong>{{ currentRelease?.tag_name }}</strong>
              <p>{{ getShortPackageName(currentRelease?.package_name) }}</p>
            </div>
            <div class="detail-hero-side">
              <span class="arch-badge" :class="`arch-${detectCpuArch(currentRelease?.package_name).arch}`">
                {{ detectCpuArch(currentRelease?.package_name).label }}
              </span>
              <span class="detail-meta-chip">{{ currentRelease?.images?.length || 0 }} 个镜像</span>
            </div>
          </div>

          <div class="detail-grid">
            <div class="detail-item">
              <label>版本标签</label>
              <div class="detail-value version">{{ currentRelease?.tag_name }}</div>
            </div>
            <div class="detail-item">
              <label>CPU架构</label>
              <div class="detail-value">
                <span class="arch-badge" :class="`arch-${detectCpuArch(currentRelease?.package_name).arch}`">
                  {{ detectCpuArch(currentRelease?.package_name).label }}
                </span>
              </div>
            </div>
            <div class="detail-item full-width">
              <label>安装包名称</label>
              <div class="detail-value mono">{{ getShortPackageName(currentRelease?.package_name) }}</div>
            </div>
            <div class="detail-item full-width">
              <label>MD5校验</label>
              <div class="detail-value mono">{{ currentRelease?.package_md5 || '-' }}</div>
            </div>
            <div class="detail-item">
              <label>发布时间</label>
              <div class="detail-value">{{ formatTimestamp(currentRelease?.timestamp) }}</div>
            </div>
            <div class="detail-item">
              <label>镜像数量</label>
              <div class="detail-value">{{ currentRelease?.images?.length || 0 }} 个</div>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn btn-outline" @click="closeDetailModal">关闭</button>
          <button type="button" class="btn btn-primary" @click="downloadRelease(currentRelease)">
            ⬇️ 下载安装包
          </button>
        </div>
      </div>
    </div>

    <div v-if="showManageDialog" class="modal-overlay" @click.self="closeManageModal">
      <div class="modal-content detail-modal manage-modal">
        <div class="modal-header">
          <h3>{{ isEditingRelease ? '编辑版本' : '新增版本' }}</h3>
          <button class="modal-close" @click="closeManageModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="detail-hero manage-hero">
            <div class="detail-hero-main">
              <span class="detail-kicker">Release Editor</span>
              <strong>{{ releaseForm.tag_name || (isEditingRelease ? '编辑版本信息' : '创建新版本') }}</strong>
              <p>{{ selectedProject || '未选择项目' }} · {{ selectedEnvironmentName || '未选择环境' }} · Bucket: {{ currentBucket }}</p>
            </div>
            <div class="detail-hero-side">
              <span class="detail-meta-chip">{{ isEditingRelease ? '编辑模式' : '创建模式' }}</span>
            </div>
          </div>
          <div class="manage-form-grid">
            <div class="detail-item">
              <label>版本标签</label>
              <input v-model="releaseForm.tag_name" class="form-control" placeholder="v1.0.0" />
            </div>
            <div class="detail-item">
              <label>发布时间</label>
              <input v-model="releaseForm.timestamp" class="form-control" placeholder="2026-01-01T10:00:00Z" />
            </div>
            <div class="detail-item full-width">
              <label>安装包名称</label>
              <input v-model="releaseForm.package_name" class="form-control" placeholder="packages/demo.tar.gz" />
            </div>
            <div class="detail-item full-width">
              <label>安装包 MD5</label>
              <input v-model="releaseForm.package_md5" class="form-control" placeholder="md5" />
            </div>
            <div class="detail-item full-width json-block">
              <label>镜像 JSON</label>
              <textarea v-model="releaseForm.imagesJson" class="form-control" rows="6" placeholder='[{"name":"image.tar","md5":"xxx"}]'></textarea>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button type="button" class="btn btn-secondary" @click="closeManageModal">取消</button>
          <button type="button" class="btn btn-primary" @click="saveManagedRelease">{{ isEditingRelease ? '保存修改' : '创建版本' }}</button>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { releasesAPI, projectsAPI, environmentsAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'
import { useConfirm } from '../composables/useConfirm'
import { httpClient } from '../utils/http'
import DataTable from '../components/DataTable.vue'
const { confirm } = useConfirm()

// 数据状态
const releases = ref([])
const projects = ref([])
const environments = ref([])
const loading = ref(false)
const selectedProject = ref('')
const selectedEnvironment = ref('')

// 镜像模态框
const showImagesDialog = ref(false)
const currentImages = ref([])
const currentRelease = ref(null)
const showDetailDialog = ref(false)
const showManageDialog = ref(false)
const isEditingRelease = ref(false)
const editingTagName = ref('')
const releaseForm = ref({
  tag_name: '',
  package_name: '',
  package_md5: '',
  timestamp: '',
  imagesJson: '[]'
})

// 当前选中的 MinIO URL 和 bucket
const currentMinioUrl = ref('')
const currentBucket = ref('local-edr')

// 表格列定义
const tableColumns = ref([
  { key: 'tag_name', title: '版本标签', sortable: true },
  { key: 'cpu_arch', title: 'CPU架构', sortable: false },
  { key: 'package_name', title: '安装包', sortable: false },
  { key: 'package_md5', title: 'MD5校验', sortable: false },
  { key: 'timestamp', title: '发布时间', sortable: true },
  { key: 'images', title: '镜像', sortable: false },
  { key: 'item-actions', title: '操作', sortable: false }
])

// 计算属性：镜像总数
const totalImages = computed(() => {
  let count = 0
  releases.value.forEach(r => {
    if (r.images) count += r.images.length
  })
  return count
})

// 计算属性：最新发布日期
const latestReleaseDate = computed(() => {
  if (releases.value.length > 0 && releases.value[0].timestamp) {
    return new Date(releases.value[0].timestamp).toLocaleDateString('zh-CN')
  }
  return '-'
})

const selectedEnvironmentName = computed(() => {
  const env = environments.value.find((item) => (item.id || item._id) === selectedEnvironment.value)
  return env?.name || ''
})

// 加载项目列表
const loadProjects = async () => {
  try {
    const result = await apiWrapper.get(projectsAPI.getProjects())
    if (result.success) {
      projects.value = result.data.data?.projects || result.data.projects || result.data || []
    }
  } catch (error) {
    errorHandler.handleWarning('加载项目列表失败')
  }
}

// 加载环境列表
const loadEnvironments = async () => {
  try {
    const result = await apiWrapper.get(environmentsAPI.getEnvironments())
    if (result.success) {
      // 尝试多种可能的数据路径
      let envList = result.data?.environments || result.data?.data?.environments || result.data?.data || result.data || []
      // 确保是数组
      if (!Array.isArray(envList)) {
        envList = []
      }
      environments.value = envList
    }
  } catch (error) {
    errorHandler.handleWarning('加载环境列表失败')
  }
}

// 项目变更事件
const onProjectChange = () => {
  // 更新 bucket
  const project = projects.value.find(p => p.name === selectedProject.value)
  currentBucket.value = project?.bucket || 'local-edr'
  loadReleases()
}

// 加载版本列表
const loadReleases = async () => {
  if (!selectedProject.value || !selectedEnvironment.value) {
    releases.value = []
    return
  }

  // 获取选中环境的 MinIO URL
  const env = environments.value.find(e => (e.id || e._id) === selectedEnvironment.value)
  if (!env || !env.minio_url) {
    errorHandler.handleWarning('环境未配置 MinIO 地址')
    return
  }

  currentMinioUrl.value = env.minio_url
  const releasesUrl = `${env.minio_url}/${currentBucket.value}/releases`

  loading.value = true
  try {
    // 使用 httpClient 调用 API
    const response = await httpClient.get(`/releases/proxy?url=${encodeURIComponent(releasesUrl)}`)
    
    // httpClient 会包装响应，真实数据在 response.data 中
    const data = response.data || response
    
    if (data.success && data.releases) {
      releases.value = data.releases || []
    } else {
      releases.value = []
      if (data.message) {
        errorHandler.handleWarning('加载版本列表失败: ' + data.message)
      }
    }
  } catch (error) {
    releases.value = []
    errorHandler.handleWarning('加载版本列表失败: ' + (error.message || '网络错误'))
  } finally {
    loading.value = false
  }
}

// 根据包名检测 CPU 架构
const detectCpuArch = (packageName) => {
  if (!packageName) return { arch: 'unknown', label: '未知' }
  
  const name = packageName.toLowerCase()
  
  if (name.includes('amd64') || name.includes('x86_64') || name.includes('x64')) {
    return { arch: 'amd64', label: 'AMD64' }
  }
  if (name.includes('arm64') || name.includes('aarch64')) {
    return { arch: 'arm64', label: 'ARM64' }
  }
  if (name.includes('arm') && !name.includes('arm64')) {
    return { arch: 'arm', label: 'ARM' }
  }
  if (name.includes('386') || name.includes('i386') || name.includes('i686') || name.includes('x86')) {
    return { arch: 'x86', label: 'x86' }
  }
  if (name.includes('mips')) {
    return { arch: 'mips', label: 'MIPS' }
  }
  if (name.includes('riscv')) {
    return { arch: 'riscv', label: 'RISC-V' }
  }
  
  return { arch: 'unknown', label: '未知' }
}

// 从包名中去除版本号前缀
const getShortPackageName = (packageName) => {
  if (!packageName) return '-'
  const parts = packageName.split('/')
  return parts.length > 1 ? parts[parts.length - 1] : packageName
}

// 格式化时间戳
const formatTimestamp = (timestamp) => {
  if (!timestamp) return '-'
  return new Date(timestamp).toLocaleString('zh-CN')
}

// 获取下载链接
const getDownloadUrl = (release) => {
  return `${currentMinioUrl.value}/${currentBucket.value}/${release.package_name}`
}

// 下载版本包（通过后端代理，避免混合内容问题）
const downloadRelease = (release) => {
  const originalUrl = getDownloadUrl(release)
  const filename = getShortPackageName(release.package_name)
  
  // 使用后端代理下载，避免 HTTPS 页面下载 HTTP 资源的问题
  const proxyUrl = `/api/releases/download?url=${encodeURIComponent(originalUrl)}&filename=${encodeURIComponent(filename)}`
  
  // 创建隐藏的 a 标签触发下载
  const link = document.createElement('a')
  link.href = proxyUrl
  link.download = filename
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  
  errorHandler.handleInfo(`开始下载: ${filename}`)
}

// 显示镜像模态框
const showImagesModal = (release) => {
  currentRelease.value = release
  currentImages.value = release.images || []
  showImagesDialog.value = true
}

// 关闭镜像模态框
const closeImagesModal = () => {
  showImagesDialog.value = false
  currentImages.value = []
}

// 显示版本详情
const showReleaseDetail = (release) => {
  currentRelease.value = release
  showDetailDialog.value = true
}

// 关闭版本详情
const closeDetailModal = () => {
  showDetailDialog.value = false
}

const resetReleaseForm = () => {
  releaseForm.value = {
    tag_name: '',
    package_name: '',
    package_md5: '',
    timestamp: new Date().toISOString(),
    imagesJson: '[]'
  }
}

const openCreateReleaseModal = () => {
  resetReleaseForm()
  isEditingRelease.value = false
  editingTagName.value = ''
  showManageDialog.value = true
}

const openEditReleaseModal = (release) => {
  isEditingRelease.value = true
  editingTagName.value = release.tag_name
  releaseForm.value = {
    tag_name: release.tag_name || '',
    package_name: release.package_name || '',
    package_md5: release.package_md5 || '',
    timestamp: release.timestamp || new Date().toISOString(),
    imagesJson: JSON.stringify(release.images || [], null, 2)
  }
  showManageDialog.value = true
}

const closeManageModal = () => {
  showManageDialog.value = false
}

const buildReleasePayload = () => ({
  tag_name: releaseForm.value.tag_name.trim(),
  package_name: releaseForm.value.package_name.trim(),
  package_md5: releaseForm.value.package_md5.trim(),
  timestamp: releaseForm.value.timestamp.trim(),
  images: JSON.parse(releaseForm.value.imagesJson || '[]')
})

const saveManagedRelease = async () => {
  if (!selectedEnvironment.value || !currentBucket.value) {
    errorHandler.handleWarning('请先选择项目和环境')
    return
  }

  let payload
  try {
    payload = buildReleasePayload()
  } catch {
    errorHandler.handleWarning('镜像 JSON 格式无效')
    return
  }

  const requestData = {
    environment_id: selectedEnvironment.value,
    bucket: currentBucket.value,
    tag_name: editingTagName.value || payload.tag_name,
    release: payload
  }

  const result = isEditingRelease.value
    ? await apiWrapper.put(releasesAPI.updateManagedRelease(requestData), '版本更新成功')
    : await apiWrapper.post(releasesAPI.createManagedRelease(requestData), '版本创建成功')

  if (result.success) {
    closeManageModal()
    await loadReleases()
  }
}

const deleteReleaseItem = async (release) => {
  const confirmed = await confirm({
    title: '删除版本',
    message: `确定要删除版本 ${release.tag_name} 吗？此操作会直接写回远程 releases 文件。`,
    confirmText: '删除',
    confirmClass: 'btn-danger'
  })
  if (!confirmed) return

  const result = await apiWrapper.delete(releasesAPI.deleteManagedRelease({
    environment_id: selectedEnvironment.value,
    bucket: currentBucket.value,
    tag_name: release.tag_name
  }), '版本删除成功')

  if (result.success) {
    await loadReleases()
  }
}

// 获取架构图标
const getArchIcon = (arch) => {
  const icons = {
    'amd64': '💻',
    'arm64': '📱',
    'arm': '🔧',
    'x86': '🖥️',
    'mips': '⚙️',
    'riscv': '🔬',
    'unknown': '❓'
  }
  return icons[arch] || '❓'
}

// 复制到剪贴板
const copyToClipboard = (text) => {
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

// 兼容性复制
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

// 下载镜像
const downloadImage = (image) => {
  const originalUrl = `${currentMinioUrl.value}/${currentBucket.value}/${currentRelease.value.tag_name}/${image.name}`
  const proxyUrl = `/api/releases/download?url=${encodeURIComponent(originalUrl)}&filename=${encodeURIComponent(image.name)}`
  
  const link = document.createElement('a')
  link.href = proxyUrl
  link.download = image.name
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  
  errorHandler.handleInfo(`开始下载镜像: ${image.name}`)
}

// 初始化
onMounted(() => {
  loadProjects()
  loadEnvironments()
})
</script>

<style scoped>
.releases-content {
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
  align-items: center;
}

.action-hint {
  color: var(--text-secondary);
  font-size: 12px;
  white-space: nowrap;
}

.releases-section {
  background: var(--surface-primary);
  border-radius: 18px;
  padding: 22px;
  border: 1px solid var(--border-primary);
  box-shadow: 0 10px 24px rgba(0, 0, 0, 0.14);
}

.releases-hero {
  display: grid;
  grid-template-columns: 1.25fr 1fr;
  gap: 16px;
  margin-bottom: 18px;
}

.releases-hero-copy,
.releases-hero-metrics,
.card-block {
  background: color-mix(in srgb, var(--surface-secondary) 75%, transparent);
  border: 1px solid var(--border-primary);
  border-radius: 16px;
}

.releases-hero-copy {
  padding: 18px 20px;
}

.hero-eyebrow {
  display: inline-flex;
  align-items: center;
  padding: 5px 10px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-primary) 16%, transparent);
  color: var(--color-primary-light);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.releases-hero-copy h2 {
  margin: 10px 0 8px;
  font-size: 22px;
  color: var(--text-primary);
}

.releases-hero-copy p {
  margin: 0;
  color: var(--text-secondary);
  line-height: 1.6;
  font-size: 14px;
}

.releases-hero-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  padding: 14px;
}

.hero-metric-card {
  padding: 14px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-primary) 82%, transparent);
}

.hero-metric-card span {
  display: block;
  margin-bottom: 6px;
  color: var(--text-tertiary);
  font-size: 12px;
}

.hero-metric-card strong {
  color: var(--text-primary);
  font-size: 18px;
}

.releases-header {
  margin-bottom: 20px;
}

.card-block {
  padding: 16px 18px;
}

.releases-header .header-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 15px;
  border-bottom: 1px solid var(--border-primary);
  flex-wrap: wrap;
  gap: 15px;
}

.releases-header h2 {
  margin: 0;
  font-size: 1.3rem;
  color: var(--text-primary);
}

.filter-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-group label {
  font-weight: 500;
  color: var(--text-primary);
  white-space: nowrap;
}

.filter-group select {
  min-width: 180px;
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  color: var(--text-primary);
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 14px;
  transition: all 0.2s ease;
}

.filter-group select:focus {
  outline: none;
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-primary) 20%, transparent);
}

.filter-group select::placeholder {
  color: var(--text-tertiary);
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
  transform: translateY(-2px);
}

.btn-icon {
  font-size: 14px;
}

/* 统计栏 */
.servers-stats {
  margin-bottom: 20px;
}

.servers-count {
  color: var(--color-primary-light);
  font-size: 0.95rem;
}

.servers-count strong {
  color: var(--color-success);
}

.compact-stats {
  padding-top: 12px;
  padding-bottom: 12px;
}

.table-shell {
  padding: 0;
  overflow: hidden;
}

/* 加载状态 */
.loading-state {
  text-align: center;
  padding: 60px 20px;
  color: var(--text-secondary);
}

.loading-state .spinner {
  width: 40px;
  height: 40px;
  border: 3px solid var(--border-secondary);
  border-top: 3px solid var(--color-primary);
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 15px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* 空状态 */
.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: var(--text-secondary);
}

.empty-hint {
  display: block;
  margin-top: 10px;
  color: var(--text-tertiary);
  font-size: 12px;
}

.empty-state .icon {
  font-size: 48px;
  margin-bottom: 15px;
}

/* 表格相关 */
.build-table-container {
  overflow-x: auto;
}

.version-tag {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 0;
}

.version-tag .version-icon {
  font-size: 14px;
}

.version-tag strong {
  color: var(--color-success);
  font-size: 14px;
  font-weight: 600;
}

.arch-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 5px 12px;
  border-radius: 20px;
  font-size: 11px;
  font-weight: 600;
  color: white;
}

.arch-icon {
  font-size: 12px;
}

.arch-amd64 { background: linear-gradient(135deg, var(--color-primary-light), var(--color-primary-dark)); }
.arch-arm64 { background: linear-gradient(135deg, var(--color-success), color-mix(in srgb, var(--color-success) 82%, black)); }
.arch-arm { background: linear-gradient(135deg, var(--color-warning), color-mix(in srgb, var(--color-warning) 82%, black)); }
.arch-x86 { background: linear-gradient(135deg, var(--color-info), color-mix(in srgb, var(--color-info) 82%, black)); }
.arch-mips { background: linear-gradient(135deg, color-mix(in srgb, var(--text-secondary) 85%, black), var(--text-tertiary)); }
.arch-riscv { background: linear-gradient(135deg, color-mix(in srgb, var(--color-primary) 72%, var(--surface-secondary)), var(--text-tertiary)); }
.arch-unknown { background: linear-gradient(135deg, var(--text-tertiary), color-mix(in srgb, var(--text-tertiary) 75%, black)); }

.package-name-wrapper {
  display: flex;
  align-items: center;
  gap: 8px;
}

.package-name {
  font-family: 'Monaco', 'Menlo', 'Consolas', monospace;
  font-size: 12px;
  color: var(--text-primary);
  background: color-mix(in srgb, var(--surface-secondary) 72%, transparent);
  padding: 6px 10px;
  border-radius: 6px;
  border: 1px solid var(--border-primary);
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.md5-wrapper {
  display: flex;
  align-items: center;
  gap: 6px;
}

.md5-text {
  font-family: monospace;
  font-size: 12px;
  color: var(--text-primary);
  background: color-mix(in srgb, var(--surface-secondary) 72%, transparent);
  padding: 4px 8px;
  border-radius: 4px;
  cursor: pointer;
}

.no-data {
  color: var(--text-tertiary);
}

.copy-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 12px;
  padding: 4px;
  border-radius: 4px;
  opacity: 0.6;
  transition: all 0.2s;
}

.copy-btn:hover {
  opacity: 1;
  background: var(--surface-secondary);
}

.timestamp-wrapper {
  display: flex;
  align-items: center;
  gap: 6px;
}

.timestamp-icon {
  font-size: 12px;
  opacity: 0.7;
}

.timestamp {
  color: var(--text-secondary);
  font-size: 13px;
}

.btn-images {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: color-mix(in srgb, var(--surface-secondary) 80%, transparent);
  color: var(--color-success);
  border: 1px solid color-mix(in srgb, var(--color-success) 40%, var(--border-primary));
  padding: 7px 12px;
  border-radius: 20px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.btn-images:hover {
  background: var(--color-success);
  color: white;
  transform: scale(1.05);
}

.images-icon {
  font-size: 14px;
}

.images-text {
  font-weight: 500;
}

.images-count {
  min-width: 22px;
  height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-success) 18%, transparent);
  font-weight: 600;
}

.no-images {
  color: var(--text-tertiary);
}

.action-btns {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.action-btns-compact {
  justify-content: flex-end;
}

.btn-action {
  min-width: 44px;
  height: 40px;
  border: 1px solid transparent;
  border-radius: 10px;
  cursor: pointer;
  font-size: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  transition: all 0.2s ease;
}

.btn-action-text {
  font-size: 12px;
  font-weight: 600;
}

.btn-action-icon {
  line-height: 1;
}

.btn-view {
  background: linear-gradient(135deg, var(--surface-secondary), var(--surface-primary));
  border: 1px solid var(--border-secondary);
  color: var(--text-primary);
  min-width: 78px;
}

.btn-link {
  background: color-mix(in srgb, var(--color-primary) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-primary) 30%, var(--border-primary));
  color: var(--color-primary);
  min-width: 78px;
}

.btn-link:hover {
  background: var(--color-primary);
  color: white;
  transform: scale(1.05);
}

.btn-edit {
  background: color-mix(in srgb, var(--color-warning) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-warning) 28%, var(--border-primary));
  color: var(--color-warning);
  min-width: 78px;
}

.btn-edit:hover {
  background: var(--color-warning);
  color: white;
  transform: scale(1.05);
}

.btn-delete {
  background: color-mix(in srgb, var(--color-danger) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--color-danger) 28%, var(--border-primary));
  color: var(--color-danger);
  min-width: 44px;
}

.btn-delete:hover {
  background: var(--color-danger);
  color: white;
  transform: scale(1.05);
}

.btn-view:hover {
  background: var(--surface-tertiary);
  transform: scale(1.1);
}

.btn-download {
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-dark));
  color: white;
  min-width: 44px;
}

.btn-download:hover {
  background: linear-gradient(135deg, var(--color-primary-light), var(--color-primary));
  transform: scale(1.1);
  box-shadow: 0 4px 12px color-mix(in srgb, var(--color-primary) 40%, transparent);
}

/* 模态框 */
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
  border-radius: 16px;
  width: 90%;
  max-width: 700px;
  max-height: 90vh;
  overflow: hidden;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5);
  border: 1px solid var(--border-primary);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid var(--border-primary);
  background: linear-gradient(135deg, color-mix(in srgb, var(--surface-secondary) 94%, transparent), var(--surface-primary));
}

.modal-header h3 {
  margin: 0;
  font-size: 1.2rem;
  color: var(--text-primary);
  font-weight: 600;
}

.modal-header-info {
  flex: 1;
  text-align: center;
}

.release-tag {
  background: linear-gradient(135deg, var(--color-success), color-mix(in srgb, var(--color-success) 84%, black));
  color: white;
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 600;
}

.modal-close {
  background: var(--surface-secondary);
  border: none;
  font-size: 1.2rem;
  cursor: pointer;
  color: var(--text-tertiary);
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s ease;
}

.modal-close:hover {
  color: var(--text-primary);
  background: var(--color-danger);
}

.modal-body {
  padding: 24px;
  background: var(--surface-primary);
  overflow-y: auto;
  max-height: 60vh;
}

.modal-footer {
  padding: 16px 24px;
  border-top: 1px solid var(--border-primary);
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  background: color-mix(in srgb, var(--surface-secondary) 88%, transparent);
}

.images-total {
  color: var(--text-secondary);
  font-size: 13px;
}

/* 镜像卡片网格 */
.images-grid {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.image-card {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(160px, 0.9fr) 44px;
  align-items: center;
  gap: 16px;
  padding: 16px;
  background: color-mix(in srgb, var(--surface-secondary) 76%, transparent);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  transition: all 0.2s ease;
}

.image-card:hover {
  border-color: color-mix(in srgb, var(--color-success) 45%, var(--border-primary));
  transform: translateX(4px);
  box-shadow: 0 4px 12px color-mix(in srgb, var(--color-success) 18%, transparent);
}

.image-main {
  display: flex;
  align-items: center;
  gap: 14px;
  min-width: 0;
}

.image-icon {
  font-size: 32px;
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--surface-tertiary), var(--surface-secondary));
  border-radius: 12px;
}

.image-info {
  flex: 1;
  min-width: 0;
}

.image-name {
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 13px;
  color: var(--text-primary);
  margin-bottom: 6px;
  word-break: break-all;
}

.image-subtitle {
  color: var(--text-tertiary);
  font-size: 12px;
}

.image-meta-block {
  padding: 10px 12px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--surface-primary) 80%, transparent);
  border: 1px solid var(--border-primary);
}

.image-md5 {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.md5-label {
  color: var(--text-tertiary);
  font-size: 11px;
  margin-bottom: 6px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.md5-value {
  font-family: monospace;
  font-size: 11px;
  color: var(--text-secondary);
}

.copy-btn-sm {
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 10px;
  padding: 4px;
  border-radius: 6px;
  opacity: 0.7;
}

.copy-btn-sm:hover {
  opacity: 1;
  background: color-mix(in srgb, var(--surface-secondary) 82%, transparent);
}

.btn-download-image {
  width: 40px;
  height: 40px;
  border: none;
  border-radius: 10px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-dark));
  color: white;
  cursor: pointer;
  font-size: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s ease;
}

.btn-download-image:hover {
  transform: scale(1.1);
  box-shadow: 0 4px 12px color-mix(in srgb, var(--color-primary) 40%, transparent);
}

.empty-images {
  text-align: center;
  padding: 40px;
  color: var(--text-tertiary);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-secondary) 70%, transparent);
}

/* 版本详情模态框 */
.detail-modal {
  max-width: 600px;
}

.detail-hero {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  padding: 16px;
  margin-bottom: 16px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--surface-secondary) 76%, transparent);
  border: 1px solid var(--border-primary);
}

.detail-hero-main {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.detail-kicker {
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--text-tertiary);
}

.detail-hero-main strong {
  font-size: 22px;
  color: var(--text-primary);
}

.detail-hero-main p {
  margin: 0;
  color: var(--text-secondary);
  font-size: 13px;
}

.detail-hero-side {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}

.detail-meta-chip {
  display: inline-flex;
  align-items: center;
  padding: 5px 10px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-primary) 14%, transparent);
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 600;
}

.detail-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.manage-modal {
  max-width: 760px;
}

.manage-modal .modal-footer {
  justify-content: flex-end;
}

.manage-hero {
  margin-bottom: 18px;
}

.json-block textarea {
  min-height: 180px;
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 12px;
  line-height: 1.6;
}

.manage-form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.manage-form-grid .full-width {
  grid-column: 1 / -1;
}

.detail-item {
  background: color-mix(in srgb, var(--surface-secondary) 76%, transparent);
  padding: 16px;
  border-radius: 10px;
  border: 1px solid var(--border-primary);
}

.detail-item.full-width {
  grid-column: 1 / -1;
}

.detail-item label {
  display: block;
  font-size: 12px;
  color: var(--text-tertiary);
  margin-bottom: 8px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.detail-value {
  font-size: 14px;
  color: var(--text-primary);
}

.detail-value.version {
  font-size: 18px;
  font-weight: 600;
  color: var(--color-success);
}

.detail-value.mono {
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 12px;
  word-break: break-all;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .releases-content {
    margin-left: 0;
    padding: 70px 15px 15px;
  }

  .releases-hero,
  .releases-hero-metrics {
    grid-template-columns: 1fr;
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

  .releases-header .header-title {
    flex-direction: column;
    align-items: flex-start;
  }

  .header-actions {
    flex-direction: column;
    align-items: stretch;
    width: 100%;
  }

  .filter-group {
    width: 100%;
  }

  .filter-group select {
    flex: 1;
    width: 100%;
  }

  .servers-stats {
    flex-direction: column;
    gap: 10px;
  }

  .detail-hero,
  .detail-grid {
    grid-template-columns: 1fr;
    flex-direction: column;
  }

  .manage-form-grid {
    grid-template-columns: 1fr;
  }

  .detail-hero-side {
    align-items: flex-start;
  }

  .btn-action {
    min-width: 44px;
  }

  .image-card {
    grid-template-columns: 1fr;
  }
}
</style>
