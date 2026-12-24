<template>
  <aside class="sidebar" :class="{ 'collapsed': isCollapsed, 'mobile-open': isMobileOpen }">
    <!-- 侧边栏头部 -->
    <div class="sidebar-header">
      <div class="logo">
        <div class="logo-icon">
          <span v-if="!isCollapsed" class="logo-placeholder">🏗️</span>
          <span v-else class="logo-mini">RM</span>
        </div>
        <span v-if="!isCollapsed" class="logo-text">构建系统</span>
      </div>
      <button class="collapse-btn" @click="toggleCollapse">
        <span class="collapse-icon">◀</span>
      </button>
    </div>

    <!-- 搜索框 -->
    <transition name="fade">
      <div v-if="!isCollapsed" class="search-section">
        <div class="search-box">
          <span class="search-icon">🔍</span>
          <input 
            v-model="searchQuery" 
            type="text" 
            placeholder="搜索菜单..."
            class="search-input"
          />
        </div>
      </div>
    </transition>

    <!-- 菜单内容 -->
    <div class="sidebar-menu">
      <div v-if="filteredMenuItems.length === 0" class="no-results">
        <span v-html="Icons.Info()"></span>
        <p>无匹配结果</p>
      </div>

      <template v-for="item in filteredMenuItems" :key="item.id">
        <!-- 单个菜单项 -->
        <router-link 
          v-if="!item.children"
          :to="item.path" 
          class="menu-item" 
          :class="{ active: isActiveRoute(item.path) }"
        >
          <span class="item-icon">{{ item.icon }}</span>
          <transition name="fade">
            <span v-if="!isCollapsed" class="item-text">{{ item.title }}</span>
          </transition>
          <div v-if="item.badge && !isCollapsed" class="item-badge" :class="item.badge.type">
            {{ item.badge.text }}
          </div>
        </router-link>

        <!-- 带子菜单的模块 -->
        <div v-else class="menu-module">
          <div class="module-header" @click="toggleModule(item.id)">
            <span class="module-icon">{{ item.icon }}</span>
            <transition name="fade">
              <span v-if="!isCollapsed" class="module-title">{{ item.title }}</span>
            </transition>
            <transition name="fade">
              <span v-if="!isCollapsed" class="module-arrow" :class="{ expanded: expandedModules[item.id] }">
                <span v-html="Icons.ChevronDown()"></span>
              </span>
            </transition>
          </div>
          <transition name="slide-down">
            <div v-if="!isCollapsed" class="submenu" :class="{ expanded: expandedModules[item.id] }">
              <router-link 
                v-for="child in item.children"
                :key="child.id"
                :to="child.path" 
                class="menu-item submenu-item" 
                :class="{ active: isActiveRoute(child.path) }"
              >
                <span class="item-icon">{{ child.icon }}</span>
                <span class="item-text">{{ child.title }}</span>
                <div v-if="child.badge" class="item-badge" :class="child.badge.type">
                  {{ child.badge.text }}
                </div>
              </router-link>
            </div>
          </transition>
        </div>
      </template>
    </div>

    <!-- 侧边栏底部 -->
    <div class="sidebar-footer">
      <!-- 主题切换区域 -->
      <div v-if="!isCollapsed" class="theme-control-section">
        <div class="theme-label">外观</div>
        
        <!-- 亮/暗主题切换 -->
        <div class="theme-toggle-group">
          <button 
            class="theme-btn theme-mode-btn"
            @click="toggleTheme"
            :title="`切换主题 (Ctrl+Shift+T)`"
          >
            <span v-if="currentMode === 'dark'">☀️</span>
            <span v-else>🌙</span>
          </button>
        </div>

        <!-- 颜色方案选择 -->
        <div class="palette-buttons">
          <button
            v-for="(paletteValue, paletteKey) in COLOR_PALETTES"
            :key="paletteKey"
            @click="setPalette(paletteValue)"
            :class="['palette-btn', { active: currentPalette === paletteValue }]"
            :style="{ backgroundColor: getPaletteColor(paletteValue) }"
            :title="`${getPaletteName(paletteValue)} (Ctrl+Shift+${getPaletteKey(paletteValue)})`"
          >
            <span v-if="currentPalette === paletteValue">✓</span>
          </button>
        </div>
      </div>

      <div class="user-section" @click="toggleUserMenu">
        <div class="user-avatar">
          <span>{{ userInitial }}</span>
        </div>
        <transition name="fade">
          <div v-if="!isCollapsed" class="user-info">
            <div class="user-name">{{ userInfo.name }}</div>
            <div class="user-role">{{ userInfo.role }}</div>
          </div>
        </transition>
      </div>
      
      <!-- 用户菜单 -->
      <transition name="fade">
        <div v-if="!isCollapsed && showUserMenu" class="user-menu">
          <div class="user-menu-item" @click="showProfile">
            <span>👤</span>
            <span>个人资料</span>
          </div>
          <div class="user-menu-item" @click="showSettings">
            <span>⚙️</span>
            <span>系统设置</span>
          </div>
          <div class="user-menu-divider"></div>
          <div class="user-menu-item logout" @click="handleLogout">
            <span>◀️</span>
            <span>退出登录</span>
          </div>
        </div>
      </transition>

      <!-- 折叠状态的按钮组 -->
      <transition name="fade">
        <div v-if="isCollapsed" class="collapsed-actions">
          <button class="logout-btn-mini" @click="handleLogout" title="退出登录">
            <span>◀️</span>
          </button>
          <button class="theme-toggle-mini" @click="toggleTheme" :title="currentMode === 'dark' ? '切换到浅色主题' : '切换到深色主题'">
            <span>{{ currentMode === 'dark' ? '🌙' : '☀️' }}</span>
          </button>
        </div>
      </transition>
    </div>

    <!-- 移动端遮罩 -->
    <div v-if="isMobileOpen" class="mobile-overlay" @click="closeMobile"></div>
  </aside>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { errorHandler } from '../utils/errorHandler'
import { Icons } from '../utils/icons'
import { useTheme } from '../composables/useTheme'

const route = useRoute()
const router = useRouter()

// 主题系统
const { 
  currentMode, 
  currentPalette, 
  toggleTheme, 
  setPalette,
  COLOR_PALETTES 
} = useTheme()

// 颜色调色板映射
const paletteColors = {
  blue: '#0066ff',
  green: '#00cc66',
  purple: '#9966ff',
  orange: '#ff9900',
  red: '#ff4444'
}

const paletteNames = {
  blue: '蓝色',
  green: '绿色',
  purple: '紫色',
  orange: '橙色',
  red: '红色'
}

const getPaletteColor = (palette) => {
  return paletteColors[palette] || '#0066ff'
}

const getPaletteName = (palette) => {
  return paletteNames[palette] || palette
}

const getPaletteKey = (palette) => {
  const keyMap = { blue: '1', green: '2', purple: '3', orange: '4', red: '5' }
  return keyMap[palette] || '0'
}

// 响应式状态
const isCollapsed = ref(false)
const isMobileOpen = ref(false)
const showUserMenu = ref(false)
const searchQuery = ref('')
const expandedModules = ref({
  build: false,
  install: false,
  version: false,
  system: false
})

// 用户信息
const userInfo = ref({
  name: 'Admin User',
  role: '系统管理员'
})

const userInitial = computed(() => {
  return userInfo.value.name.charAt(0).toUpperCase()
})

// 菜单数据
const menuItems = ref([
  {
    id: 'home',
    title: '首页',
    icon: '📊',
    path: '/',
    badge: null
  },
  {
    id: 'build',
    title: '构建',
    icon: '🔨',
    children: [
      {
        id: 'projects',
        title: '项目列表',
        icon: '📁',
        path: '/projects'
      },
      {
        id: 'build-history',
        title: '构建历史',
        icon: '🕐',
        path: '/build'
      },
      {
        id: 'servers',
        title: '服务器管理',
        icon: '🖥️',
        path: '/servers',
        badge: { text: '3', type: 'info' }
      }
    ]
  },
  {
    id: 'install',
    title: '安装',
    icon: '📦',
    children: [
      {
        id: 'install-management',
        title: '安装管理',
        icon: '⬇️',
        path: '/install'
      }
    ]
  },
  {
    id: 'version',
    title: '版本',
    icon: '🏷️',
    children: [
      {
        id: 'releases',
        title: '版本管理',
        icon: '📄',
        path: '/releases',
        badge: { text: 'New', type: 'success' }
      }
    ]
  },
  {
    id: 'system',
    title: '系统管理',
    icon: '⚙️',
    children: [
      {
        id: 'system-settings',
        title: '系统设置',
        icon: '⚙️',
        path: '/manage'
      }
    ]
  }
])

// 过滤后的菜单项
const filteredMenuItems = computed(() => {
  if (!searchQuery.value) return menuItems.value
  
  const query = searchQuery.value.toLowerCase()
  
  const filterMenuItems = (items) => {
    return items.filter(item => {
      // 检查当前项
      if (item.title.toLowerCase().includes(query)) {
        return true
      }
      
      // 检查子项
      if (item.children) {
        const filteredChildren = item.children.filter(child =>
          child.title.toLowerCase().includes(query)
        )
        if (filteredChildren.length > 0) {
          // 返回带有过滤后子项的项目
          return { ...item, children: filteredChildren }
        }
      }
      
      return false
    })
  }
  
  return filterMenuItems(menuItems.value)
})

// 根据当前路由展开对应模块
const expandModuleFromRoute = (currentPath) => {
  Object.keys(expandedModules.value).forEach(key => {
    expandedModules.value[key] = false
  })

  if (currentPath.startsWith('/projects') || currentPath.startsWith('/build') || currentPath.startsWith('/servers')) {
    expandedModules.value.build = true
  } else if (currentPath.startsWith('/install')) {
    expandedModules.value.install = true
  } else if (currentPath.startsWith('/releases')) {
    expandedModules.value.version = true
  } else if (currentPath.startsWith('/manage')) {
    expandedModules.value.system = true
  }
}

// 切换侧边栏折叠
const toggleCollapse = () => {
  isCollapsed.value = !isCollapsed.value
  localStorage.setItem('sidebar-collapsed', isCollapsed.value)
}

// 切换模块展开
const toggleModule = (moduleId) => {
  if (isCollapsed.value) return
  expandedModules.value[moduleId] = !expandedModules.value[moduleId]
}

// 切换用户菜单
const toggleUserMenu = () => {
  if (isCollapsed.value) return
  showUserMenu.value = !showUserMenu.value
}

// 关闭用户菜单
const closeUserMenu = () => {
  showUserMenu.value = false
}

// 检查路由是否激活
const isActiveRoute = (path) => {
  if (path === '/') {
    return route.path === '/'
  }
  return route.path.startsWith(path)
}

// 打开移动端菜单
const openMobile = () => {
  isMobileOpen.value = true
}

// 关闭移动端菜单
const closeMobile = () => {
  isMobileOpen.value = false
  closeUserMenu()
}

// 用户操作
const showProfile = () => {
  closeUserMenu()
  errorHandler.handleInfo('个人资料功能开发中...')
}

const showSettings = () => {
  closeUserMenu()
  router.push('/manage')
}

const handleLogout = () => {
  if (confirm('确定要退出登录吗？')) {
    errorHandler.handleSuccess('已退出登录')
    router.push('/login')
  }
}

// 监听路由变化
watch(() => route.path, (newPath) => {
  expandModuleFromRoute(newPath)
  closeMobile()
})

// 监听点击外部关闭用户菜单
onMounted(() => {
  document.addEventListener('click', (e) => {
    if (!e.target.closest('.sidebar-footer')) {
      closeUserMenu()
    }
  })

  // 恢复折叠状态
  const savedCollapsed = localStorage.getItem('sidebar-collapsed')
  if (savedCollapsed !== null) {
    isCollapsed.value = savedCollapsed === 'true'
  }

  expandModuleFromRoute(route.path)
})

onUnmounted(() => {
  document.removeEventListener('click', closeUserMenu)
})

// 暴露方法给父组件
defineExpose({
  openMobile,
  closeMobile
})
</script>

<style scoped>
.sidebar {
  width: 260px;
  height: calc(100vh - 60px);
  background: var(--bg-primary);
  position: fixed;
  left: 0;
  top: 60px;
  display: flex;
  flex-direction: column;
  border-right: 1px solid var(--border-primary);
  transition: width 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  z-index: 10;
}

.sidebar.collapsed {
  width: 80px;
}

.sidebar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 16px;
  border-bottom: 1px solid var(--border-primary);
  min-height: 70px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
}

.logo-icon {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-primary);
  border-radius: 8px;
  color: white;
  font-weight: 600;
  font-size: 14px;
}

.logo-placeholder {
  font-size: 20px;
  line-height: 1;
}

.logo-mini {
  font-size: 12px;
  font-weight: 600;
}

.logo-text {
  color: var(--text-primary);
  font-size: 18px;
  font-weight: 600;
}

.collapse-btn {
  background: transparent;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 8px;
  border-radius: 8px;
  transition: all 0.25s ease;
  display: flex;
  align-items: center;
  justify-content: center;
}

.collapse-btn:hover {
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.sidebar.collapsed .collapse-btn {
  transform: rotate(180deg);
}

.search-section {
  padding: 16px 16px;
  border-bottom: 1px solid var(--border-primary);
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
}

.search-icon {
  position: absolute;
  left: 12px;
  color: var(--text-tertiary);
  display: flex;
  align-items: center;
}

.search-input {
  width: 100%;
  padding: 10px 12px 10px 40px;
  background: var(--surface-secondary);
  border: 1px solid var(--surface-secondary);
  border-radius: 8px;
  color: var(--text-primary);
  font-size: 14px;
  transition: all 0.25s ease;
}

.search-input:focus {
  outline: none;
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(0, 102, 255, 0.1);
}

.search-input::placeholder {
  color: var(--text-tertiary);
}

.sidebar-menu {
  flex: 1;
  overflow-y: auto;
  padding: 8px 0;
}

.no-results {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 32px;
  color: var(--text-tertiary);
  text-align: center;
}

.no-results :deep(svg) {
  width: 48px;
  height: 48px;
  margin-bottom: 12px;
  opacity: 0.5;
}

.no-results p {
  margin: 0;
  font-size: 14px;
}

.menu-item {
  display: flex;
  align-items: center;
  padding: 12px 24px;
  cursor: pointer;
  transition: all 0.25s ease;
  color: var(--text-secondary);
  gap: 12px;
  font-size: 14px;
  border-radius: 8px;
  margin: 2px 12px;
  text-decoration: none;
  position: relative;
}

.menu-item:hover {
  background: var(--surface-secondary);
  color: var(--text-primary);
  text-decoration: none;
}

.menu-item.active {
  background: var(--color-primary);
  color: white;
}

.menu-item.submenu-item {
  padding-left: 56px;
  font-size: 12px;
  border-radius: 4px;
  margin: 1px 0;
}

.item-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  flex-shrink: 0;
}

.item-icon :deep(svg) {
  width: 18px;
  height: 18px;
}

.item-text {
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.item-badge {
  font-size: 10px;
  font-weight: 500;
  padding: 2px 6px;
  border-radius: 12px;
  margin-left: 8px;
}

.item-badge.info {
  background: var(--color-primary);
  color: white;
}

.item-badge.success {
  background: var(--color-success);
  color: white;
}

.item-badge.warning {
  background: var(--color-warning);
  color: white;
}

.item-badge.danger {
  background: var(--color-danger);
  color: white;
}

.menu-module {
  margin-bottom: 2px;
}

.module-header {
  display: flex;
  align-items: center;
  padding: 12px 24px;
  cursor: pointer;
  transition: all 0.25s ease;
  background: var(--surface-secondary);
  color: var(--text-secondary);
  gap: 12px;
  border-radius: 8px;
  margin: 2px 12px;
}

.module-header:hover {
  background: var(--surface-tertiary);
  color: var(--text-primary);
}

.module-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  flex-shrink: 0;
}

.module-icon :deep(svg) {
  width: 18px;
  height: 18px;
}

.module-title {
  flex: 1;
  font-size: 14px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.module-arrow {
  display: flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.25s ease;
  flex-shrink: 0;
}

.module-arrow.expanded {
  transform: rotate(180deg);
}

.module-arrow :deep(svg) {
  width: 16px;
  height: 16px;
}

.submenu {
  max-height: 0;
  overflow: hidden;
  transition: max-height 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  background: var(--bg-primary);
  border-radius: 8px;
  margin: 0 12px;
}

.submenu.expanded {
  max-height: 500px;
}

.sidebar-footer {
  padding: 16px;
  border-top: 1px solid var(--border-primary);
  background: var(--surface-secondary);
  position: relative;
}

.user-section {
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  padding: 8px;
  border-radius: 8px;
  transition: all 0.25s ease;
}

.user-section:hover {
  background: var(--surface-tertiary);
}

.user-avatar {
  width: 40px;
  height: 40px;
  background: var(--color-primary);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 14px;
  font-weight: 600;
  flex-shrink: 0;
}

.user-info {
  flex: 1;
  min-width: 0;
}

.user-name {
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 2px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-role {
  color: var(--text-tertiary);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-menu {
  position: absolute;
  bottom: 100%;
  left: 16px;
  right: 16px;
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: 12px;
  box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
  margin-bottom: 8px;
  overflow: hidden;
  z-index: 1000;
}

.user-menu-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.25s ease;
  font-size: 14px;
}

.user-menu-item:hover {
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.user-menu-item.logout {
  color: var(--color-danger);
}

.user-menu-item.logout:hover {
  background: rgba(255, 68, 68, 0.1);
  color: #ff6666;
}

.user-menu-item :deep(svg) {
  width: 16px;
  height: 16px;
}

.user-menu-divider {
  height: 1px;
  background: var(--border-primary);
  margin: 4px 0;
}

.logout-btn-mini {
  width: 100%;
  padding: 12px;
  background: transparent;
  color: var(--text-secondary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.25s ease;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: 12px;
}

.logout-btn-mini:hover {
  background: var(--color-danger);
  color: white;
  border-color: var(--color-danger);
}

.logout-btn-mini :deep(svg) {
  width: 16px;
  height: 16px;
}

/* 主题切换样式 */
.theme-toggle-section {
  display: flex;
  gap: 8px;
}

.theme-toggle-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: var(--surface-secondary);
  border: 1px solid var(--border-secondary);
  border-radius: 8px;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.25s ease;
  font-size: 12px;
}

.theme-toggle-btn:hover {
  background: var(--surface-tertiary);
  color: var(--text-primary);
}

.theme-icon {
  font-size: 16px;
  line-height: 1;
}

.theme-text {
  font-size: 12px;
  font-weight: 500;
}

.theme-switch {
  position: relative;
  width: 32px;
  height: 18px;
  background: var(--color-primary);
  border-radius: 9px;
  transition: background 0.25s ease;
}

.theme-switch.light {
  background: var(--color-warning);
}

.theme-switch-handle {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 14px;
  height: 14px;
  background: white;
  border-radius: 50%;
  transition: transform 0.25s ease;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.theme-switch.light .theme-switch-handle {
  transform: translateX(14px);
}

.theme-toggle-mini {
  width: 100%;
  padding: 8px;
  background: transparent;
  color: var(--text-secondary);
  border: 1px solid var(--border-primary);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.25s ease;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: 8px;
  font-size: 16px;
}

.theme-toggle-mini:hover {
  background: var(--surface-secondary);
  color: var(--text-primary);
}

.collapsed-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 12px;
}

/* 滚动条样式 */
.sidebar-menu::-webkit-scrollbar {
  width: 6px;
}

.sidebar-menu::-webkit-scrollbar-track {
  background: var(--bg-primary);
}

.sidebar-menu::-webkit-scrollbar-thumb {
  background: var(--surface-secondary);
  border-radius: 3px;
}

.sidebar-menu::-webkit-scrollbar-thumb:hover {
  background: var(--surface-tertiary);
}

/* 动画 */
.fade-enter-active, .fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from, .fade-leave-to {
  opacity: 0;
}

.slide-down-enter-active, .slide-down-leave-active {
  transition: max-height 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.slide-down-enter-from, .slide-down-leave-to {
  max-height: 0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .sidebar {
    transform: translateX(-100%);
    z-index: 1400;
  }
  
  .sidebar.mobile-open {
    transform: translateX(0);
  }

  .mobile-overlay {
    display: block;
  }

  .sidebar.collapsed {
    width: 260px; /* 移动端不使用折叠模式 */
  }
}

@media (max-width: 640px) {
  .sidebar-header {
    padding: 12px 12px;
    min-height: 60px;
  }

  .logo-text {
    font-size: 16px;
  }

  .user-section {
    padding: 6px;
  }

  .user-avatar {
    width: 32px;
    height: 32px;
    font-size: 12px;
  }
}
</style>
