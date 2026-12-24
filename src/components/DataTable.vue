<template>
  <div class="data-table-container">
    <!-- 搜索和操作栏 -->
    <div class="table-header">
      <div class="search-box">
        <input
          v-model="searchQuery"
          type="text"
          placeholder="搜索..."
          class="search-input"
          @input="handleSearch"
        />
        <span class="search-icon">🔍</span>
      </div>
      <div class="table-actions">
        <slot name="actions"></slot>
        <button v-if="showRefresh" @click="$emit('refresh')" class="refresh-btn">
          刷新
        </button>
      </div>
    </div>

    <!-- 加载状态 -->
    <LoadingOverlay :loading="loading" :fullscreen="false" message="正在加载数据..." />

    <!-- 表格 -->
    <div class="table-wrapper">
      <table class="data-table">
        <thead>
          <tr>
            <th
              v-for="column in columns"
              :key="column.key"
              @click="handleSort(column.key)"
              :class="{ sortable: column.sortable }"
            >
              {{ column.title }}
              <span v-if="column.sortable" class="sort-indicator">
                {{ getSortIndicator(column.key) }}
              </span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="!loading && paginatedData.length === 0">
            <td :colspan="columns.length" class="empty-message">
              暂无数据
            </td>
          </tr>
          <tr v-else v-for="item in paginatedData" :key="item.id || Math.random()">
            <td v-for="column in columns" :key="column.key">
              <slot :name="column.key" :item="item" :value="getNestedValue(item, column.key)">
                {{ getNestedValue(item, column.key) }}
              </slot>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 分页 -->
    <div v-if="totalPages > 1" class="pagination">
      <button
        @click="currentPage = 1"
        :disabled="currentPage === 1"
        class="pagination-btn"
      >
        首页
      </button>
      <button
        @click="currentPage--"
        :disabled="currentPage === 1"
        class="pagination-btn"
      >
        上一页
      </button>
      <span class="page-info">
        第 {{ currentPage }} 页，共 {{ totalPages }} 页 ({{ totalItems }} 条记录)
      </span>
      <button
        @click="currentPage++"
        :disabled="currentPage === totalPages"
        class="pagination-btn"
      >
        下一页
      </button>
      <button
        @click="currentPage = totalPages"
        :disabled="currentPage === totalPages"
        class="pagination-btn"
      >
        末页
      </button>
    </div>
  </div>
</template>

<script>
import { ref, computed, watch } from 'vue'
import LoadingOverlay from './LoadingOverlay.vue'

export default {
  name: 'DataTable',
  components: {
    LoadingOverlay
  },
  props: {
    data: {
      type: Array,
      default: () => []
    },
    columns: {
      type: Array,
      required: true
    },
    loading: {
      type: Boolean,
      default: false
    },
    showRefresh: {
      type: Boolean,
      default: true
    },
    pageSize: {
      type: Number,
      default: 10
    }
  },
  emits: ['refresh', 'sort', 'search'],
  setup(props, { emit }) {
    const searchQuery = ref('')
    const currentPage = ref(1)
    const sortKey = ref('')
    const sortOrder = ref('asc')

    // 获取嵌套对象值
    const getNestedValue = (obj, path) => {
      if (!obj || !path) return ''
      return path.split('.').reduce((current, key) => {
        return current && typeof current === 'object' ? current[key] : ''
      }, obj)
    }

    // 过滤后的数据
    const filteredData = computed(() => {
      if (!props.data || !Array.isArray(props.data)) return []
      
      if (!searchQuery.value) return props.data
      
      return props.data.filter(item => {
        return props.columns.some(column => {
          const value = getNestedValue(item, column.key)
          return value && value.toString().toLowerCase().includes(searchQuery.value.toLowerCase())
        })
      })
    })

    // 排序后的数据
    const sortedData = computed(() => {
      if (!sortKey.value) return filteredData.value
      
      return [...filteredData.value].sort((a, b) => {
        const aVal = getNestedValue(a, sortKey.value)
        const bVal = getNestedValue(b, sortKey.value)
        
        // 处理空值情况
        if (aVal === null || aVal === undefined) return 1
        if (bVal === null || bVal === undefined) return -1
        
        if (aVal === bVal) return 0
        
        let comparison = aVal > bVal ? 1 : -1
        return sortOrder.value === 'desc' ? -comparison : comparison
      })
    })

    // 分页数据
    const paginatedData = computed(() => {
      if (!sortedData.value || !Array.isArray(sortedData.value)) return []
      
      const start = (currentPage.value - 1) * props.pageSize
      const end = start + props.pageSize
      return sortedData.value.slice(start, end)
    })

    // 分页信息
    const totalItems = computed(() => filteredData.value.length)
    const totalPages = computed(() => Math.max(1, Math.ceil(totalItems.value / props.pageSize)))

    // 搜索处理
    const handleSearch = () => {
      currentPage.value = 1
      emit('search', searchQuery.value)
    }

    // 排序处理
    const handleSort = (key) => {
      const column = props.columns.find(col => col.key === key)
      if (!column?.sortable) return
      
      if (sortKey.value === key) {
        sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
      } else {
        sortKey.value = key
        sortOrder.value = 'asc'
      }
      
      emit('sort', { key, order: sortOrder.value })
    }

    // 获取排序指示器
    const getSortIndicator = (key) => {
      if (sortKey.value !== key) return ''
      return sortOrder.value === 'asc' ? '↑' : '↓'
    }

    // 监听数据变化重置分页
    watch(() => props.data, () => {
      currentPage.value = 1
    })

    return {
      searchQuery,
      currentPage,
      filteredData,
      paginatedData,
      totalItems,
      totalPages,
      getNestedValue,
      handleSearch,
      handleSort,
      getSortIndicator
    }
  }
}
</script>

<style scoped>
.data-table-container {
  position: relative;
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.table-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  border-bottom: 1px solid var(--border-secondary);
  background: var(--surface-secondary);
}

.search-box {
  position: relative;
  flex: 1;
  max-width: 300px;
}

.search-input {
  width: 100%;
  padding: 10px 40px 10px 15px;
  border: 1px solid var(--border-secondary);
  border-radius: 8px;
  background: var(--bg-primary);
  color: var(--text-primary);
  font-size: 14px;
  transition: border-color 0.2s;
}

.search-input:focus {
  outline: none;
  border-color: var(--color-primary);
}

.search-icon {
  position: absolute;
  right: 15px;
  top: 50%;
  transform: translateY(-50%);
  opacity: 0.6;
}

.table-actions {
  display: flex;
  gap: 10px;
  align-items: center;
}

.refresh-btn {
  padding: 8px 16px;
  background: var(--color-primary);
  color: white;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: background-color 0.2s;
}

.refresh-btn:hover {
  background: var(--color-primary-dark);
}

.table-wrapper {
  overflow-x: auto;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
}

.data-table th,
.data-table td {
  padding: 15px;
  text-align: left;
  border-bottom: 1px solid var(--border-secondary);
}

.data-table th {
  background: var(--surface-secondary);
  font-weight: 600;
  color: var(--text-secondary);
  font-size: 14px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.data-table th.sortable {
  cursor: pointer;
  user-select: none;
}

.data-table th.sortable:hover {
  background: var(--surface-tertiary);
}

.sort-indicator {
  margin-left: 5px;
  opacity: 0.6;
}

.data-table td {
  color: var(--text-primary);
  font-size: 14px;
}

.data-table tbody tr:hover {
  background: var(--surface-secondary);
}

.empty-message {
  text-align: center;
  color: var(--text-secondary);
  font-style: italic;
  padding: 40px;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 10px;
  padding: 20px;
  background: var(--surface-secondary);
  border-top: 1px solid var(--border-secondary);
}

.pagination-btn {
  padding: 8px 12px;
  background: var(--color-primary);
  color: white;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
  transition: background-color 0.2s;
}

.pagination-btn:hover:not(:disabled) {
  background: var(--color-primary-dark);
}

.pagination-btn:disabled {
  background: var(--border-tertiary);
  cursor: not-allowed;
  opacity: 0.6;
}

.page-info {
  color: var(--text-secondary);
  font-size: 14px;
  margin: 0 15px;
}
</style>
