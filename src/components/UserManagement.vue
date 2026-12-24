<template>
  <main class="main-content">
    <div class="content-header">
      <div class="header-title">
        <h1>用户管理</h1>
        <p>管理多租户权限与限额</p>
      </div>
    </div>

    <div class="content-actions">
      <div class="search-section">
        <input 
          type="text" 
          class="search-input input"
          placeholder="搜索租户 ID / 设备注..."
          v-model="searchText"
        />
      </div>
      
      <div class="action-buttons">
        <button class="btn btn-danger" @click="createTenant">
          <span>+</span>
          <span>新建租户</span>
        </button>
      </div>
    </div>

    <div class="content-body">
      <div class="table-container">
        <table class="table">
          <thead>
            <tr>
              <th>ID</th>
              <th>备注</th>
              <th>AI 研判</th>
              <th>EDR 代理</th>
              <th>限额</th>
              <th>状态</th>
              <th>创建时间</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <!-- 暂无数据状态 -->
            <tr v-if="!hasData">
              <td colspan="8" class="no-data">
                <div class="no-data-content">
                  <div class="no-data-icon">📭</div>
                  <div class="no-data-text">暂无租户数据</div>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="pagination">
        <div class="pagination-info">
          <span>共 {{ totalRecords }} 条</span>
          <span>/ {{ currentPage }}/{{ totalPages }}</span>
        </div>
        <div class="pagination-controls">
          <button 
            class="btn btn-secondary" 
            :disabled="currentPage <= 1"
            @click="prevPage"
          >
            上一页
          </button>
          <button 
            class="btn btn-secondary"
            :disabled="currentPage >= totalPages"
            @click="nextPage"
          >
            下一页
          </button>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed } from 'vue'

const searchText = ref('')
const currentPage = ref(1)
const totalPages = ref(1)
const totalRecords = ref(0)

const hasData = computed(() => {
  return totalRecords.value > 0
})

const createTenant = () => {}

const prevPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
  }
}

const nextPage = () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
  }
}
</script>

<style scoped>
.main-content {
  margin-left: 260px;
  padding: 80px 20px 20px;
  min-height: 100vh;
  background: #1e1e2e;
}

.content-header {
  margin-bottom: 30px;
}

.header-title h1 {
  color: #ffffff;
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 8px;
}

.header-title p {
  color: #808092;
  font-size: 14px;
  margin: 0;
}

.content-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  gap: 20px;
}

.search-section {
  flex: 1;
  max-width: 400px;
}

.search-input {
  width: 100%;
  padding: 10px 14px;
  font-size: 14px;
  background: #252537;
  border: 1px solid #2d2d45;
  border-radius: 8px;
  color: #b0b0c0;
}

.search-input:focus {
  outline: none;
  border-color: #0066ff;
  background: #2d2d45;
  color: #ffffff;
}

.action-buttons {
  display: flex;
  gap: 12px;
}

.btn-danger {
  background: #ff4444;
  color: white;
  padding: 10px 18px;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s ease;
}

.btn-danger:hover {
  background: #ff6666;
  transform: translateY(-2px);
}

.content-body {
  background: #252537;
  border: 1px solid #2d2d45;
  border-radius: 12px;
  overflow: hidden;
}

.table-container {
  overflow-x: auto;
}

.table {
  width: 100%;
  border-collapse: collapse;
}

.table th {
  background: #2d2d45;
  color: #ffffff;
  font-weight: 500;
  padding: 14px 18px;
  text-align: left;
  font-size: 14px;
  border-bottom: 1px solid #35354d;
}

.table td {
  padding: 14px 18px;
  color: #b0b0c0;
  font-size: 14px;
  border-bottom: 1px solid #2d2d45;
}

.table tr:hover {
  background: #2d2d45;
}

.no-data {
  text-align: center;
  padding: 80px 20px;
}

.no-data-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

.no-data-icon {
  font-size: 56px;
  color: #3a3a4e;
}

.no-data-text {
  color: #808092;
  font-size: 16px;
  font-weight: 500;
}

.pagination {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24px;
  border-top: 1px solid #2d2d45;
}

.pagination-info {
  color: #808092;
  font-size: 14px;
}

.pagination-controls {
  display: flex;
  gap: 12px;
}

.btn-secondary {
  background: #252537;
  color: #b0b0c0;
  border: 1px solid #2d2d45;
  padding: 8px 14px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s ease;
}

.btn-secondary:hover:not(:disabled) {
  background: #2d2d45;
  color: #ffffff;
  border-color: #35354d;
}

.btn-secondary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .main-content {
    margin-left: 0;
    padding: 70px 15px 15px;
  }
  
  .content-actions {
    flex-direction: column;
    align-items: stretch;
  }
  
  .search-section {
    max-width: none;
  }
  
  .pagination {
    flex-direction: column;
    gap: 15px;
    align-items: center;
  }
}

/* 表格滚动条样式 */
.table-container::-webkit-scrollbar {
  height: 6px;
}

.table-container::-webkit-scrollbar-track {
  background: #252537;
}

.table-container::-webkit-scrollbar-thumb {
  background: #3a3a4e;
  border-radius: 3px;
}

.table-container::-webkit-scrollbar-thumb:hover {
  background: #4a4a5e;
}
</style>
