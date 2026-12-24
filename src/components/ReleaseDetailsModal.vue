<template>
  <div v-if="show" class="modal-overlay" @click="closeModal">
    <div class="modal-content" @click.stop>
      <div class="modal-header">
        <h3>版本详情</h3>
        <button class="modal-close" @click="closeModal">×</button>
      </div>
      
      <div class="modal-body">
        <div v-if="release" class="release-details">
          <!-- 基本信息 -->
          <div class="detail-section">
            <h4>基本信息</h4>
            <div class="detail-grid">
              <div class="detail-item">
                <label>版本标签:</label>
                <span class="version-tag">{{ release.tag }}</span>
              </div>
              <div class="detail-item">
                <label>项目名称:</label>
                <span>{{ release.project_name }}</span>
              </div>
              <div class="detail-item">
                <label>状态:</label>
                <span class="status-badge" :class="`status-${release.status}`">
                  {{ getStatusText(release.status) }}
                </span>
              </div>
              <div class="detail-item">
                <label>发布时间:</label>
                <span>{{ formatDate(release.created_at) }}</span>
              </div>
              <div class="detail-item">
                <label>文件大小:</label>
                <span>{{ formatFileSize(release.file_size) }}</span>
              </div>
              <div class="detail-item">
                <label>下载次数:</label>
                <span>{{ release.download_count || 0 }}</span>
              </div>
            </div>
          </div>

          <!-- 版本描述 -->
          <div v-if="release.description" class="detail-section">
            <h4>版本描述</h4>
            <div class="description-content">
              {{ release.description }}
            </div>
          </div>

          <!-- 关联构建 -->
          <div v-if="release.build_id" class="detail-section">
            <h4>关联构建</h4>
            <div class="build-info">
              <div class="build-item">
                <label>构建ID:</label>
                <span>{{ release.build_id }}</span>
              </div>
              <div class="build-item">
                <label>构建标签:</label>
                <span>{{ release.build_tag || release.tag }}</span>
              </div>
              <div class="build-item">
                <label>构建服务器:</label>
                <span>{{ release.server_name || 'N/A' }}</span>
              </div>
            </div>
          </div>

          <!-- 下载链接 -->
          <div class="detail-section">
            <h4>下载链接</h4>
            <div class="download-section">
              <div class="download-url">
                <input
                  ref="downloadUrlInput"
                  :value="downloadUrl"
                  type="text"
                  class="form-control"
                  readonly
                />
                <button class="btn btn-secondary" @click="copyDownloadUrl">
                  复制链接
                </button>
              </div>
              <button class="btn btn-primary" @click="downloadRelease">
                <span class="btn-icon">📥</span>
                直接下载
              </button>
            </div>
          </div>

          <!-- 操作历史 -->
          <div class="detail-section">
            <h4>操作历史</h4>
            <div class="history-list">
              <div class="history-item">
                <span class="history-time">{{ formatDate(release.created_at) }}</span>
                <span class="history-action">创建版本</span>
                <span class="history-user">系统</span>
              </div>
              <div v-if="release.updated_at && release.updated_at !== release.created_at" class="history-item">
                <span class="history-time">{{ formatDate(release.updated_at) }}</span>
                <span class="history-action">更新版本</span>
                <span class="history-user">系统</span>
              </div>
            </div>
          </div>
        </div>

        <div v-else class="loading-placeholder">
          <p>加载版本详情中...</p>
        </div>
      </div>

      <div class="modal-footer">
        <button class="btn btn-secondary" @click="closeModal">
          关闭
        </button>
        <button v-if="release && release.status === 'draft'" class="btn btn-success" @click="publishRelease">
          <span class="btn-icon">🚀</span>
          发布版本
        </button>
        <button v-if="release" class="btn btn-primary" @click="downloadRelease">
          <span class="btn-icon">📥</span>
          下载版本
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { releasesAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'

const props = defineProps({
  show: {
    type: Boolean,
    default: false
  },
  release: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'published', 'downloaded'])

const downloadUrlInput = ref(null)

const downloadUrl = computed(() => {
  if (!props.release) return ''
  return `${window.location.origin}/api/releases/${props.release.id}/download`
})

const copyDownloadUrl = async () => {
  try {
    await navigator.clipboard.writeText(downloadUrl.value)
    errorHandler.handleSuccess('下载链接已复制到剪贴板')
  } catch (error) {
    // 降级方案
    if (downloadUrlInput.value) {
      downloadUrlInput.value.select()
      document.execCommand('copy')
      errorHandler.handleSuccess('下载链接已复制到剪贴板')
    }
  }
}

const downloadRelease = async () => {
  if (!props.release) return

  try {
    const result = await apiWrapper.get(releasesAPI.downloadRelease, props.release.id)
    if (result.success && result.data.download_url) {
      const link = document.createElement('a')
      link.href = result.data.download_url
      link.download = `${props.release.project_name}-${props.release.tag}.tar`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      
      errorHandler.handleSuccess('下载开始')
      emit('downloaded', props.release)
    }
  } catch (error) {
    // 如果API直接返回文件，使用传统方式
    const link = document.createElement('a')
    link.href = `/api/releases/${props.release.id}/download`
    link.download = `${props.release.project_name}-${props.release.tag}.tar`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    
    errorHandler.handleSuccess('下载开始')
    emit('downloaded', props.release)
  }
}

const publishRelease = async () => {
  if (!props.release) return
  
  if (!confirm(`确定要发布版本 ${props.release.tag} 吗？`)) {
    return
  }

  const result = await apiWrapper.put(
    releasesAPI.updateRelease,
    props.release.id,
    { status: 'success' },
    '版本发布成功'
  )
  
  if (result.success) {
    emit('published', props.release)
    closeModal()
  }
}

const closeModal = () => {
  emit('close')
}

const getStatusText = (status) => {
  const statusMap = {
    'success': '发布成功',
    'failed': '发布失败',
    'processing': '发布中',
    'draft': '草稿'
  }
  return statusMap[status] || status
}

const formatDate = (date) => {
  if (!date) return '-'
  return new Date(date).toLocaleString('zh-CN')
}

const formatFileSize = (bytes) => {
  if (!bytes) return '-'
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
}
</script>

<style scoped>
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

.modal-content {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  width: 90%;
  max-width: 800px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24px;
  border-bottom: 1px solid var(--border-primary);
}

.modal-header h3 {
  color: var(--text-primary);
  font-size: 20px;
  font-weight: 600;
  margin: 0;
}

.modal-close {
  background: none;
  border: none;
  color: var(--text-tertiary);
  font-size: 28px;
  cursor: pointer;
  padding: 0;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  transition: all 0.2s ease;
}

.modal-close:hover {
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.modal-body {
  padding: 24px;
}

.release-details {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.detail-section {
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  padding: 20px;
}

.detail-section h4 {
  color: var(--text-primary);
  font-size: 16px;
  font-weight: 600;
  margin: 0 0 16px 0;
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 16px;
}

.detail-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.detail-item label {
  color: var(--text-tertiary);
  font-size: 12px;
  font-weight: 500;
}

.detail-item span {
  color: var(--text-primary);
  font-size: 14px;
}

.version-tag {
  color: var(--color-success);
  font-weight: 600;
}

.status-badge {
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
  display: inline-block;
}

.status-badge.status-success {
  background: color-mix(in srgb, var(--color-success) 16%, transparent);
  color: var(--color-success);
  border: 1px solid color-mix(in srgb, var(--color-success) 40%, var(--border-primary));
}

.status-badge.status-failed {
  background: color-mix(in srgb, var(--color-danger) 16%, transparent);
  color: var(--color-danger);
  border: 1px solid color-mix(in srgb, var(--color-danger) 40%, var(--border-primary));
}

.status-badge.status-processing {
  background: color-mix(in srgb, var(--color-warning) 16%, transparent);
  color: var(--color-warning);
  border: 1px solid color-mix(in srgb, var(--color-warning) 40%, var(--border-primary));
}

.status-badge.status-draft {
  background: color-mix(in srgb, var(--color-info) 16%, transparent);
  color: var(--color-info);
  border: 1px solid color-mix(in srgb, var(--color-info) 40%, var(--border-primary));
}

.description-content {
  color: var(--text-secondary);
  font-size: 14px;
  line-height: 1.6;
  white-space: pre-wrap;
}

.build-info {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.build-item {
  display: flex;
  gap: 12px;
}

.build-item label {
  color: var(--text-tertiary);
  font-size: 12px;
  min-width: 80px;
}

.build-item span {
  color: var(--text-primary);
  font-size: 14px;
}

.download-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.download-url {
  display: flex;
  gap: 12px;
  align-items: stretch;
}

.download-url .form-control {
  flex: 1;
}

.history-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.history-item {
  display: flex;
  gap: 12px;
  align-items: center;
  padding: 8px;
  background: var(--surface-secondary);
  border-radius: 6px;
}

.history-time {
  color: var(--text-tertiary);
  font-size: 12px;
  min-width: 120px;
}

.history-action {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 500;
}

.history-user {
  color: var(--text-secondary);
  font-size: 12px;
  margin-left: auto;
}

.loading-placeholder {
  text-align: center;
  padding: 40px;
  color: var(--text-tertiary);
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 24px;
  border-top: 1px solid var(--border-primary);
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

.btn-success {
  background: var(--color-success);
  color: white;
}

.btn-success:hover {
  background: color-mix(in srgb, var(--color-success) 85%, black);
}

.btn-icon {
  font-size: 14px;
}

.form-control {
  padding: 10px 14px;
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  color: var(--text-secondary);
  font-size: 14px;
  transition: all 0.2s ease;
  box-sizing: border-box;
}

@media (max-width: 768px) {
  .modal-content {
    width: 95%;
    margin: 20px;
  }
  
  .modal-header,
  .modal-body,
  .modal-footer {
    padding: 20px;
  }
  
  .detail-grid {
    grid-template-columns: 1fr;
  }
  
  .download-url {
    flex-direction: column;
  }
  
  .modal-footer {
    flex-direction: column-reverse;
  }
  
  .btn {
    width: 100%;
    justify-content: center;
  }
}
</style>
