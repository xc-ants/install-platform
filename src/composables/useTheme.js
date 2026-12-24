import { ref, computed, watch } from 'vue'

// 定义可用的主题
export const THEME_MODES = {
  LIGHT: 'light',
  DARK: 'dark'
}

// 定义可用的颜色方案
export const COLOR_PALETTES = {
  BLUE: 'blue',
  GREEN: 'green',
  PURPLE: 'purple',
  ORANGE: 'orange',
  RED: 'red'
}

// 颜色调色板定义
const colorPaletteDefinitions = {
  blue: {
    primary: '#0066ff',
    primaryLight: '#4da6ff',
    primaryDark: '#0052cc',
    secondary: '#8b96b9',
    success: '#00cc66',
    warning: '#ffaa00',
    danger: '#ff4444',
    info: '#0066ff'
  },
  green: {
    primary: '#00cc66',
    primaryLight: '#4ade80',
    primaryDark: '#00aa55',
    secondary: '#8b96b9',
    success: '#00cc66',
    warning: '#ffaa00',
    danger: '#ff4444',
    info: '#00cc66'
  },
  purple: {
    primary: '#9966ff',
    primaryLight: '#bb99ff',
    primaryDark: '#7744ff',
    secondary: '#8b96b9',
    success: '#00cc66',
    warning: '#ffaa00',
    danger: '#ff4444',
    info: '#9966ff'
  },
  orange: {
    primary: '#ff9900',
    primaryLight: '#ffb84d',
    primaryDark: '#ff8800',
    secondary: '#8b96b9',
    success: '#00cc66',
    warning: '#ffaa00',
    danger: '#ff4444',
    info: '#ff9900'
  },
  red: {
    primary: '#ff4444',
    primaryLight: '#ff6666',
    primaryDark: '#ff2222',
    secondary: '#8b96b9',
    success: '#00cc66',
    warning: '#ffaa00',
    danger: '#ff4444',
    info: '#ff4444'
  }
}

// 亮色主题配置
const lightThemeConfig = {
  background: {
    primary: '#ffffff',
    secondary: '#f5f5f5',
    tertiary: '#efefef'
  },
  surface: {
    primary: '#ffffff',
    secondary: '#f9f9f9',
    tertiary: '#f5f5f5'
  },
  text: {
    primary: '#1e1e1e',
    secondary: '#666666',
    tertiary: '#999999',
    muted: '#cccccc'
  },
  border: {
    primary: '#e0e0e0',
    secondary: '#d0d0d0',
    tertiary: '#c0c0c0'
  }
}

// 暗色主题配置
const darkThemeConfig = {
  background: {
    primary: '#1e1e2e',
    secondary: '#252537',
    tertiary: '#2d2d45'
  },
  surface: {
    primary: '#252537',
    secondary: '#2d2d45',
    tertiary: '#3a3a4e'
  },
  text: {
    primary: '#ffffff',
    secondary: '#b0b0c0',
    tertiary: '#808092',
    muted: '#606072'
  },
  border: {
    primary: '#2d2d45',
    secondary: '#3a3a4e',
    tertiary: '#4a4a5e'
  }
}

// 主题管理状态
const currentMode = ref(localStorage.getItem('app-theme-mode') || THEME_MODES.DARK)
const currentPalette = ref(localStorage.getItem('app-color-palette') || COLOR_PALETTES.BLUE)

export function useTheme() {
  // 应用主题到DOM
  const applyTheme = () => {
    const root = document.documentElement
    const mode = currentMode.value
    const palette = currentPalette.value
    const themConfig = mode === THEME_MODES.LIGHT ? lightThemeConfig : darkThemeConfig
    const colors = colorPaletteDefinitions[palette]

    // 设置CSS变量
    root.style.setProperty('--app-theme-mode', mode)
    root.style.setProperty('--color-primary', colors.primary)
    root.style.setProperty('--color-primary-light', colors.primaryLight)
    root.style.setProperty('--color-primary-dark', colors.primaryDark)
    root.style.setProperty('--color-secondary', colors.secondary)
    root.style.setProperty('--color-success', colors.success)
    root.style.setProperty('--color-warning', colors.warning)
    root.style.setProperty('--color-danger', colors.danger)
    root.style.setProperty('--color-info', colors.info)

    root.style.setProperty('--bg-primary', themConfig.background.primary)
    root.style.setProperty('--bg-secondary', themConfig.background.secondary)
    root.style.setProperty('--bg-tertiary', themConfig.background.tertiary)

    root.style.setProperty('--surface-primary', themConfig.surface.primary)
    root.style.setProperty('--surface-secondary', themConfig.surface.secondary)
    root.style.setProperty('--surface-tertiary', themConfig.surface.tertiary)

    root.style.setProperty('--text-primary', themConfig.text.primary)
    root.style.setProperty('--text-secondary', themConfig.text.secondary)
    root.style.setProperty('--text-tertiary', themConfig.text.tertiary)
    root.style.setProperty('--text-muted', themConfig.text.muted)

    root.style.setProperty('--border-primary', themConfig.border.primary)
    root.style.setProperty('--border-secondary', themConfig.border.secondary)
    root.style.setProperty('--border-tertiary', themConfig.border.tertiary)

    // 添加主题类到body（用于条件样式）
    document.body.classList.toggle('light-mode', mode === THEME_MODES.LIGHT)
    document.body.classList.toggle('dark-mode', mode === THEME_MODES.DARK)
  }

  const toggleTheme = () => {
    currentMode.value = currentMode.value === THEME_MODES.DARK ? THEME_MODES.LIGHT : THEME_MODES.DARK
  }

  // 设置主题模式
  const setTheme = (mode) => {
    if (Object.values(THEME_MODES).includes(mode)) {
      currentMode.value = mode
    }
  }

  // 设置颜色调色板
  const setPalette = (palette) => {
    if (Object.values(COLOR_PALETTES).includes(palette)) {
      currentPalette.value = palette
    }
  }

  // 监听主题变化并应用
  watch([currentMode, currentPalette], () => {
    localStorage.setItem('app-theme-mode', currentMode.value)
    localStorage.setItem('app-color-palette', currentPalette.value)
    applyTheme()
  }, { immediate: true })

  return {
    currentMode: computed(() => currentMode.value),
    currentPalette: computed(() => currentPalette.value),
    toggleTheme,
    setTheme,
    setPalette,
    THEME_MODES,
    COLOR_PALETTES,
    themeModes: computed(() => Object.values(THEME_MODES)),
    palettes: computed(() => Object.values(COLOR_PALETTES))
  }
}
