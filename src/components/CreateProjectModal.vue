<template>
  <div v-if="show" class="modal-overlay" @click="closeModal">
    <div class="modal-content" @click.stop>
      <div class="modal-header">
        <h3>{{ isEditMode ? '编辑项目' : '创建新项目' }}</h3>
        <button class="modal-close" @click="closeModal">×</button>
      </div>
      
      <div class="modal-body">
        <form @submit.prevent="handleSubmit">
          <div class="form-group">
            <label for="name">项目名称 *</label>
            <input
              id="name"
              v-model="form.name"
              type="text"
              class="form-control"
              placeholder="例如: edr-proxy-local"
              required
              :disabled="isEditMode"
              :class="{ 'error': errors.name }"
            />
            <span v-if="errors.name" class="error-message">{{ errors.name }}</span>
          </div>

          <div class="form-group">
            <label for="repo">代码仓库地址 *</label>
            <input
              id="repo"
              v-model="form.repo"
              type="text"
              class="form-control"
              placeholder="ssh://git@192.168.111.247:30001/xxx/repo.git"
              required
              :class="{ 'error': errors.repo }"
            />
            <span v-if="errors.repo" class="error-message">{{ errors.repo }}</span>
          </div>

          <div class="form-group">
            <label for="description">项目描述</label>
            <textarea
              id="description"
              v-model="form.description"
              class="form-control"
              rows="3"
              placeholder="用于说明项目用途、模块边界或部署备注"
            />
          </div>

          <div class="form-group">
            <label for="tag">默认分支/标签</label>
            <input
              id="tag"
              v-model="form.tag"
              type="text"
              class="form-control"
              placeholder="develop"
            />
          </div>

          <div class="form-group">
            <label for="clone_path">克隆路径</label>
            <input
              id="clone_path"
              v-model="form.clone_path"
              type="text"
              class="form-control"
              :placeholder="clonePathPlaceholder"
            />
            <small class="form-help">代码克隆的目标目录，默认: /opt/project/项目名</small>
          </div>

          <div class="form-group">
            <label for="bucket">MinIO Bucket</label>
            <input
              id="bucket"
              v-model="form.bucket"
              type="text"
              class="form-control"
              placeholder="local-edr"
            />
            <small class="form-help">构建产物上传的 MinIO Bucket 名称</small>
          </div>

          <div class="form-group">
            <label for="server">构建服务器</label>
            <select id="server" v-model="form.server" class="form-control">
              <option value="">请选择服务器...</option>
              <option v-for="server in servers" :key="server.id" :value="server.id">
                {{ server.host }}{{ server.name ? ' (' + server.name + ')' : '' }}
              </option>
            </select>
            <small class="form-help">选择用于构建此项目的服务器</small>
          </div>

        </form>
      </div>

      <div class="modal-footer">
        <button class="btn btn-secondary" @click="closeModal">
          取消
        </button>
        <button class="btn btn-primary" @click="handleSubmit" :disabled="submitting">
          <span class="btn-icon">{{ isEditMode ? '💾' : '🚀' }}</span>
          {{ submitting ? (isEditMode ? '保存中...' : '创建中...') : (isEditMode ? '保存修改' : '创建项目') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch, computed } from 'vue'
import { projectsAPI, serversAPI } from '../utils/api'
import { apiWrapper, errorHandler, validator } from '../utils/errorHandler'

const props = defineProps({
  show: {
    type: Boolean,
    default: false
  },
  project: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'created', 'updated'])

// 是否为编辑模式
const isEditMode = computed(() => !!props.project)

const submitting = ref(false)
const servers = ref([])

const form = reactive({
  name: '',
  description: '',
  repo: '',
  tag: 'develop',
  clone_path: '',
  bucket: 'local-edr',
  server: ''
})

const errors = reactive({
  name: '',
  repo: ''
})

// 克隆路径的动态占位符
const clonePathPlaceholder = computed(() => {
  return form.name ? `/opt/projects/${form.name}` : '/opt/projects/项目名'
})

const validateForm = () => {
  // 重置错误
  Object.keys(errors).forEach(key => {
    errors[key] = ''
  })

  let isValid = true

  // 验证项目名称
  if (!validator.required(form.name, '项目名称')) {
    errors.name = '项目名称不能为空'
    isValid = false
  } else if (!validator.minLength(form.name, 2, '项目名称')) {
    errors.name = '项目名称至少2个字符'
    isValid = false
  } else if (!validator.maxLength(form.name, 50, '项目名称')) {
    errors.name = '项目名称不能超过50个字符'
    isValid = false
  }

  // 验证仓库地址
  if (!validator.required(form.repo, '仓库地址')) {
    errors.repo = '仓库地址不能为空'
    isValid = false
  }

  return isValid
}

const loadServers = async () => {
  const result = await apiWrapper.get(serversAPI.getServers())
  if (result.success) {
    servers.value = result.data?.data || result.data || []
  }
}

const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }

  submitting.value = true

  try {
    const projectData = {
      name: form.name.trim(),
      description: form.description.trim(),
      repo: form.repo.trim(),
      tag: form.tag.trim() || 'develop',
      clone_path: form.clone_path.trim() || `/opt/projects/${form.name.trim()}`,
      bucket: form.bucket.trim() || 'local-edr',
      server: form.server || '',
      services: []  // 服务配置后续在项目详情中添加
    }

    let result
    if (isEditMode.value) {
      // 编辑模式 - 更新项目
      result = await apiWrapper.put(
        projectsAPI.updateProject(form.name, projectData),
        '项目更新成功'
      )
    } else {
      // 直接创建
      result = await apiWrapper.post(
        projectsAPI.createProject(projectData),
        '项目创建成功'
      )
    }

    if (result.success) {
      if (isEditMode.value) {
        emit('updated', result.data)
      } else {
        emit('created', result.data)
      }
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
  form.name = ''
  form.description = ''
  form.repo = ''
  form.tag = 'develop'
  form.clone_path = ''
  form.bucket = 'local-edr'
  form.server = ''
  Object.keys(errors).forEach(key => {
    errors[key] = ''
  })
}

// 监听show属性变化，加载模板数据或填充编辑数据
watch(() => props.show, (newShow) => {
  if (newShow) {
    loadServers()
    if (props.project) {
      // 编辑模式 - 填充项目数据
      form.name = props.project.name || ''
      form.description = props.project.description || ''
      form.repo = props.project.repo || ''
      form.tag = props.project.tag || 'develop'
      form.clone_path = props.project.clone_path || ''
      form.bucket = props.project.bucket || 'local-edr'
      form.server = props.project.server || ''
    } else {
      resetForm()
    }
  }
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

.form-control.error {
  border-color: var(--color-danger);
}

.form-control.error:focus {
  border-color: var(--color-danger);
}

.error-message {
  display: block;
  margin-top: 6px;
  font-size: 12px;
  color: var(--color-danger);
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

/* 响应式设计 */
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
