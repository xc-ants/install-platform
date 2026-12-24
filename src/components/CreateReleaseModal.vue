<template>
  <div v-if="show" class="modal-overlay" @click="closeModal">
    <div class="modal-content" @click.stop>
      <div class="modal-header">
        <h3>发布新版本</h3>
        <button class="modal-close" @click="closeModal">×</button>
      </div>
      
      <div class="modal-body">
        <form @submit.prevent="handleSubmit">
          <div class="form-group">
            <label for="project">选择项目 *</label>
            <select id="project" v-model="form.project_id" class="form-control" required>
              <option value="">请选择项目...</option>
              <option v-for="project in projects" :key="project.id" :value="project.id">
                {{ project.name }}
              </option>
            </select>
          </div>

          <div class="form-group">
            <label for="tag">版本标签 *</label>
            <input
              id="tag"
              v-model="form.tag"
              type="text"
              class="form-control"
              placeholder="例如: v1.0.0"
              required
            />
          </div>

          <div class="form-group">
            <label for="description">版本描述</label>
            <textarea
              id="description"
              v-model="form.description"
              class="form-control"
              placeholder="版本更新内容说明"
              rows="4"
            ></textarea>
          </div>

          <div class="form-group">
            <label for="build_id">关联构建</label>
            <select id="build_id" v-model="form.build_id" class="form-control">
              <option value="">选择构建（可选）</option>
              <option v-for="build in availableBuilds" :key="build.id" :value="build.id">
                {{ build.tag }} - {{ formatDate(build.created_at) }}
              </option>
            </select>
          </div>

          <div class="form-group">
            <label for="status">发布状态</label>
            <select id="status" v-model="form.status" class="form-control">
              <option value="draft">草稿</option>
              <option value="success">立即发布</option>
            </select>
          </div>
        </form>
      </div>

      <div class="modal-footer">
        <button class="btn btn-secondary" @click="closeModal">
          取消
        </button>
        <button class="btn btn-primary" @click="handleSubmit" :disabled="submitting">
          <span class="btn-icon">🚀</span>
          {{ submitting ? '创建中...' : (form.status === 'draft' ? '创建草稿' : '发布版本') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch } from 'vue'
import { releasesAPI, projectsAPI, buildAPI } from '../utils/api'
import { apiWrapper, errorHandler } from '../utils/errorHandler'

const props = defineProps({
  show: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'created'])

const submitting = ref(false)
const projects = ref([])
const availableBuilds = ref([])

const form = reactive({
  project_id: '',
  tag: '',
  description: '',
  build_id: '',
  status: 'draft'
})

const loadProjects = async () => {
  const result = await apiWrapper.get(projectsAPI.getProjects())
  if (result.success) {
    projects.value = result.data.data?.projects || []
  }
}

const loadBuilds = async (projectId) => {
  if (!projectId) {
    availableBuilds.value = []
    return
  }

  // 这里需要根据项目ID获取构建历史
  // 由于API可能不支持，我们先模拟一些数据
  const result = await apiWrapper.get(buildAPI.getBuildHistory, 'project-name')
  if (result.success) {
    availableBuilds.value = result.data.builds || result.data || []
  }
}

const handleSubmit = async () => {
  if (!form.project_id || !form.tag.trim()) {
    errorHandler.handleWarning('请填写必填字段')
    return
  }

  submitting.value = true

  try {
    const releaseData = {
      ...form,
      tag: form.tag.trim(),
      description: form.description.trim()
    }

    const result = await apiWrapper.post(
      releasesAPI.createRelease,
      releaseData,
      form.status === 'draft' ? '版本草稿创建成功' : '版本发布成功'
    )

    if (result.success) {
      emit('created', result.data)
      closeModal(true)
    }
  } finally {
    submitting.value = false
  }
}

const closeModal = (force = false) => {
  if (force || !submitting.value) {
    emit('close')
    resetForm()
  }
}

const resetForm = () => {
  Object.keys(form).forEach(key => {
    form[key] = key === 'status' ? 'draft' : ''
  })
  availableBuilds.value = []
}

const formatDate = (date) => {
  if (!date) return '-'
  return new Date(date).toLocaleString('zh-CN')
}

// 监听show属性变化
watch(() => props.show, (newShow) => {
  if (newShow) {
    loadProjects()
    resetForm()
  }
})

// 监听项目选择变化
watch(() => form.project_id, (newProjectId) => {
  loadBuilds(newProjectId)
})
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
  max-width: 600px;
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
  padding: 12px 16px;
  background: var(--bg-primary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  color: var(--text-secondary);
  font-size: 14px;
  transition: all 0.2s ease;
  box-sizing: border-box;
}

.form-control:focus {
  outline: none;
  border-color: var(--color-primary);
  background: var(--surface-secondary);
  color: var(--text-primary);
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
  
  .modal-footer {
    flex-direction: column-reverse;
  }
  
  .btn {
    width: 100%;
    justify-content: center;
  }
}
</style>
