import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import './style.css'

// 导入全局组件
import NotificationSystem from './components/NotificationSystem.vue'
import LoadingOverlay from './components/LoadingOverlay.vue'
import DataTable from './components/DataTable.vue'

// 导入页面组件
import Home from './views/EnhancedHome.vue'
import BuildProjectList from './views/BuildProjectList.vue'
import BuildHistory from './views/BuildHistory.vue'
import Install from './views/Install.vue'
import Releases from './views/Releases.vue'
import Projects from './views/Projects.vue'
import Manage from './views/Manage.vue'
import ProjectConfig from './views/ProjectConfig.vue'
import Login from './views/Login.vue'



// 路由配置
const routes = [
  {
    path: '/login',
    component: Login,
    name: 'Login',
    meta: { title: '登录', requiresAuth: false }
  },
  { 
    path: '/', 
    component: Home,
    name: 'Home',
    meta: { title: '默认首页' }
  },
  { 
    path: '/build', 
    component: BuildProjectList,
    name: 'BuildProjectList',
    meta: { title: '构建项目列表' }
  },
  {
    path: '/build/:projectName',
    component: BuildHistory,
    name: 'BuildHistory',
    meta: { title: '构建历史' }
  },
  { 
    path: '/install', 
    component: Install,
    name: 'Install',
    meta: { title: '安装管理' }
  },
  { 
    path: '/releases', 
    component: Releases,
    name: 'Releases',
    meta: { title: '版本管理' }
  },
  { 
    path: '/projects', 
    component: Projects,
    name: 'Projects',
    meta: { title: '项目管理' }
  },
  { 
    path: '/projects/:id/config', 
    component: ProjectConfig,
    name: 'ProjectConfig',
    meta: { title: '项目配置' }
  },
  { 
    path: '/manage', 
    component: Manage,
    name: 'Manage',
    meta: { title: '系统管理' }
  },
  {
    path: '/servers',
    component: () => import('./views/Servers.vue'),
    name: 'Servers',
    meta: { title: '服务器管理' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - RM构建系统`
  }
  next()
})

const app = createApp(App)
app.use(router)

// 注册全局组件
app.component('NotificationSystem', NotificationSystem)
app.component('LoadingOverlay', LoadingOverlay)
app.component('DataTable', DataTable)

app.mount('#app')

// 全局暴露主题控制函数到window，方便用户通过浏览器开发者工具使用
import { useTheme } from './composables/useTheme'
const { toggleTheme, setTheme, setPalette, THEME_MODES, COLOR_PALETTES } = useTheme()

window.__APP_THEME__ = {
  // 切换亮/暗主题
  toggleTheme: toggleTheme,
  // 设置主题模式
  setTheme: setTheme,
  // 设置颜色方案
  setPalette: setPalette,
  // 可用的主题模式
  THEME_MODES: THEME_MODES,
  // 可用的颜色方案
  COLOR_PALETTES: COLOR_PALETTES,
  // 快速命令
  toggleDark: () => setTheme(THEME_MODES.DARK),
  toggleLight: () => setTheme(THEME_MODES.LIGHT),
  setBlue: () => setPalette(COLOR_PALETTES.BLUE),
  setGreen: () => setPalette(COLOR_PALETTES.GREEN),
  setPurple: () => setPalette(COLOR_PALETTES.PURPLE),
  setOrange: () => setPalette(COLOR_PALETTES.ORANGE),
  setRed: () => setPalette(COLOR_PALETTES.RED)
}
