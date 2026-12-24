// 统一的设计系统 - 主题令牌
export const theme = {
  // 颜色系统
  colors: {
    primary: {
      50: '#e6f2ff',
      100: '#b3d9ff',
      200: '#80bfff',
      300: '#4da6ff',
      400: '#1a8cff',
      500: '#0066ff',
      600: '#0052cc',
      700: '#003d99',
      800: '#002966',
      900: '#001433'
    },
    secondary: {
      50: '#f8f9fb',
      100: '#f1f3f7',
      200: '#e3e7f0',
      300: '#c5cfe3',
      400: '#a8b3ce',
      500: '#8b96b9',
      600: '#6e79a3',
      700: '#565d82',
      800: '#3d4161',
      900: '#242640'
    },
    success: {
      50: '#f0fdf4',
      100: '#dcfce7',
      200: '#bbf7d0',
      300: '#86efac',
      400: '#4ade80',
      500: '#00cc66',
      600: '#00aa55',
      700: '#15803d',
      800: '#166534',
      900: '#14532d'
    },
    warning: {
      50: '#fffbeb',
      100: '#fef3c7',
      200: '#fde68a',
      300: '#fcd34d',
      400: '#fbbf24',
      500: '#ffaa00',
      600: '#d97706',
      700: '#b45309',
      800: '#92400e',
      900: '#78350f'
    },
    danger: {
      50: '#fef2f2',
      100: '#fee2e2',
      200: '#fecaca',
      300: '#fca5a5',
      400: '#f87171',
      500: '#ff4444',
      600: '#dc2626',
      700: '#b91c1c',
      800: '#991b1b',
      900: '#7f1d1d'
    },
    // 背景色
    background: {
      primary: '#1e1e2e',
      secondary: '#252537',
      tertiary: '#2d2d45',
      quaternary: '#3a3a4e'
    },
    // 表面色
    surface: {
      primary: '#252537',
      secondary: '#2d2d45',
      tertiary: '#3a3a4e',
      elevated: '#404055'
    },
    // 文本色
    text: {
      primary: '#ffffff',
      secondary: '#b0b0c0',
      tertiary: '#808092',
      muted: '#606072',
      inverse: '#1e1e2e'
    },
    // 边框色
    border: {
      primary: '#2d2d45',
      secondary: '#3a3a4e',
      tertiary: '#4a4a5e',
      focus: '#0066ff'
    }
  },

  // 间距系统
  spacing: {
    0: '0px',
    px: '1px',
    0.5: '2px',
    1: '4px',
    1.5: '6px',
    2: '8px',
    2.5: '10px',
    3: '12px',
    3.5: '14px',
    4: '16px',
    5: '20px',
    6: '24px',
    7: '28px',
    8: '32px',
    9: '36px',
    10: '40px',
    11: '44px',
    12: '48px',
    14: '56px',
    16: '64px',
    20: '80px',
    24: '96px',
    28: '112px',
    32: '128px'
  },

  // 圆角系统
  borderRadius: {
    none: '0',
    sm: '4px',
    md: '8px',
    lg: '12px',
    xl: '16px',
    '2xl': '20px',
    '3xl': '24px',
    full: '9999px'
  },

  // 阴影系统
  shadows: {
    sm: '0 1px 2px 0 rgba(0, 0, 0, 0.05)',
    md: '0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06)',
    lg: '0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05)',
    xl: '0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04)',
    '2xl': '0 25px 50px -12px rgba(0, 0, 0, 0.25)',
    inner: 'inset 0 2px 4px 0 rgba(0, 0, 0, 0.06)'
  },

  // 字体系统
  typography: {
    fontFamily: {
      sans: ['-apple-system', 'BlinkMacSystemFont', '"Segoe UI"', 'Roboto', '"Helvetica Neue"', 'Arial', 'sans-serif'],
      mono: ['"SF Mono"', 'Monaco', 'Inconsolata', '"Roboto Mono"', '"Source Code Pro"', 'monospace']
    },
    fontSize: {
      xs: ['12px', { lineHeight: '16px' }],
      sm: ['14px', { lineHeight: '20px' }],
      base: ['16px', { lineHeight: '24px' }],
      lg: ['18px', { lineHeight: '28px' }],
      xl: ['20px', { lineHeight: '28px' }],
      '2xl': ['24px', { lineHeight: '32px' }],
      '3xl': ['30px', { lineHeight: '36px' }],
      '4xl': ['36px', { lineHeight: '40px' }],
      '5xl': ['48px', { lineHeight: '56px' }],
      '6xl': ['60px', { lineHeight: '64px' }]
    },
    fontWeight: {
      light: '300',
      normal: '400',
      medium: '500',
      semibold: '600',
      bold: '700',
      extrabold: '800'
    },
    letterSpacing: {
      tighter: '-0.05em',
      tight: '-0.025em',
      normal: '0em',
      wide: '0.025em',
      wider: '0.05em',
      widest: '0.1em'
    }
  },

  // 动画系统
  transitions: {
    fast: '150ms cubic-bezier(0.4, 0, 0.2, 1)',
    base: '250ms cubic-bezier(0.4, 0, 0.2, 1)',
    slow: '350ms cubic-bezier(0.4, 0, 0.2, 1)'
  },

  // 断点系统
  breakpoints: {
    sm: '640px',
    md: '768px',
    lg: '1024px',
    xl: '1280px',
    '2xl': '1536px'
  },

  // 组件尺寸
  sizes: {
    xs: '320px',
    sm: '384px',
    md: '448px',
    lg: '512px',
    xl: '576px',
    '2xl': '672px',
    '3xl': '768px',
    '4xl': '896px',
    '5xl': '1024px',
    '6xl': '1152px',
    '7xl': '1280px'
  },

  // z-index 系统
  zIndex: {
    hide: -1,
    auto: 'auto',
    base: 0,
    docked: 10,
    dropdown: 1000,
    sticky: 1100,
    banner: 1200,
    overlay: 1300,
    modal: 1400,
    popover: 1500,
    skipLink: 1600,
    toast: 1700,
    tooltip: 1800
  }
}

// 语义化颜色快捷访问
export const semanticColors = {
  primary: theme.colors.primary[500],
  primaryHover: theme.colors.primary[600],
  secondary: theme.colors.text.secondary,
  success: theme.colors.success[500],
  successHover: theme.colors.success[600],
  warning: theme.colors.warning[500],
  warningHover: theme.colors.warning[600],
  danger: theme.colors.danger[500],
  dangerHover: theme.colors.danger[600],
  background: theme.colors.background.primary,
  surface: theme.colors.surface.primary,
  border: theme.colors.border.primary,
  textPrimary: theme.colors.text.primary,
  textSecondary: theme.colors.text.secondary,
  textMuted: theme.colors.text.tertiary
}

// 常用的组合样式
export const commonStyles = {
  // 卡片样式
  card: {
    background: theme.colors.surface.primary,
    border: `1px solid ${theme.colors.border.primary}`,
    borderRadius: theme.borderRadius.lg,
    boxShadow: theme.shadows.md,
    padding: theme.spacing[6]
  },
  
  // 输入框样式
  input: {
    background: theme.colors.background.primary,
    border: `1px solid ${theme.colors.border.primary}`,
    borderRadius: theme.borderRadius.md,
    color: theme.colors.text.primary,
    padding: `${theme.spacing[2.5]} ${theme.spacing[3]}`,
    fontSize: theme.typography.fontSize.sm[0],
    transition: theme.transitions.base,
    '&:focus': {
      borderColor: theme.colors.border.focus,
      boxShadow: `0 0 0 3px rgba(0, 102, 255, 0.1)`
    }
  },

  // 按钮基础样式
  button: {
    display: 'inline-flex',
    alignItems: 'center',
    gap: theme.spacing[1.5],
    padding: `${theme.spacing[2.5]} ${theme.spacing[4.5]}`,
    border: 'none',
    borderRadius: theme.borderRadius.md,
    fontSize: theme.typography.fontSize.sm[0],
    fontWeight: theme.typography.fontWeight.medium,
    transition: theme.transitions.base,
    cursor: 'pointer',
    textDecoration: 'none',
    outline: 'none'
  },

  // 主要按钮
  buttonPrimary: {
    display: 'inline-flex',
    alignItems: 'center',
    gap: theme.spacing[1.5],
    padding: `${theme.spacing[2.5]} ${theme.spacing[4.5]}`,
    border: 'none',
    borderRadius: theme.borderRadius.md,
    fontSize: theme.typography.fontSize.sm[0],
    fontWeight: theme.typography.fontWeight.medium,
    transition: theme.transitions.base,
    cursor: 'pointer',
    textDecoration: 'none',
    outline: 'none',
    background: semanticColors.primary,
    color: theme.colors.text.primary,
    '&:hover': {
      background: semanticColors.primaryHover,
      transform: 'translateY(-2px)'
    }
  },

  // 次要按钮
  buttonSecondary: {
    display: 'inline-flex',
    alignItems: 'center',
    gap: theme.spacing[1.5],
    padding: `${theme.spacing[2.5]} ${theme.spacing[4.5]}`,
    border: 'none',
    borderRadius: theme.borderRadius.md,
    fontSize: theme.typography.fontSize.sm[0],
    fontWeight: theme.typography.fontWeight.medium,
    transition: theme.transitions.base,
    cursor: 'pointer',
    textDecoration: 'none',
    outline: 'none',
    background: theme.colors.surface.secondary,
    color: semanticColors.secondary,
    border: `1px solid ${theme.colors.border.primary}`,
    '&:hover': {
      background: theme.colors.border.primary,
      color: theme.colors.text.primary
    }
  }
}

export default theme