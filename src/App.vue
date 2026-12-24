<template>
  <div class="app-layout">
    <!-- 登录页面不显示 Header 和 Sidebar -->
    <template v-if="!isLoginPage">
      <Header />
      <EnhancedSidebar ref="sidebarRef" />
    </template>
    <router-view />
    <ConfirmDialog />
    <NotificationSystem />
  </div>
</template>

<script setup>
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import Header from './components/Header.vue'
import EnhancedSidebar from './components/EnhancedSidebar.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import NotificationSystem from './components/NotificationSystem.vue'
import { useTheme } from './composables/useTheme'

const route = useRoute()
const sidebarRef = ref(null)

// 初始化主题系统
const { toggleTheme, setPalette, THEME_MODES, COLOR_PALETTES } = useTheme()

// 判断是否是登录页面
const isLoginPage = computed(() => {
  return route.path === '/login'
})

// 全局快捷键支持
onMounted(() => {
  const handleKeyDown = (e) => {
    // Ctrl/Cmd + Shift + T 切换亮/暗主题
    if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key === 'T') {
      e.preventDefault()
      toggleTheme()
    }
    
    // Ctrl/Cmd + Shift + 1-5 切换颜色方案
    if ((e.ctrlKey || e.metaKey) && e.shiftKey) {
      const paletteMap = {
        '1': COLOR_PALETTES.BLUE,
        '2': COLOR_PALETTES.GREEN,
        '3': COLOR_PALETTES.PURPLE,
        '4': COLOR_PALETTES.ORANGE,
        '5': COLOR_PALETTES.RED
      }
      if (paletteMap[e.key]) {
        e.preventDefault()
        setPalette(paletteMap[e.key])
      }
    }
  }
  
  window.addEventListener('keydown', handleKeyDown)
  
  return () => {
    window.removeEventListener('keydown', handleKeyDown)
  }
})

onUnmounted(() => {
  // 清理
})
</script>

<style scoped>
.app-layout {
  min-height: 100vh;
  background: var(--bg-primary);
}
</style>
