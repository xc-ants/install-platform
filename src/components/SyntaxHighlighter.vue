<template>
  <div class="syntax-highlight">
    <div v-for="(line, index) in processedLines" :key="index" :class="['log-line', line.className]">
      <span class="line-number">{{ index + 1 }}</span>
      <span class="line-content" v-html="line.html"></span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  lines: {
    type: Array,
    default: () => []
  },
  language: {
    type: String,
    default: 'bash'
  }
})

// 语法高亮规则
const highlightRules = {
  // 时间戳
  timestamp: {
    pattern: /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}/,
    className: 'timestamp'
  },
  // 错误关键词
  error: {
    pattern: /\b(error|fail|failed|exception|错误|失败|异常)\b/gi,
    className: 'error'
  },
  // 成功关键词
  success: {
    pattern: /\b(success|complete|done|success|完成|成功)\b/gi,
    className: 'success'
  },
  // 警告关键词
  warning: {
    pattern: /\b(warn|warning|警告)\b/gi,
    className: 'warning'
  },
  // 文件路径
  filepath: {
    pattern: /[/\\]([\w\-./\\]+[/\\][\w\-./\\]+)/g,
    className: 'filepath'
  },
  // URL
  url: {
    pattern: /https?:\/\/[^\s]+/g,
    className: 'url'
  },
  // IP地址
  ip: {
    pattern: /\b(?:\d{1,3}\.){3}\d{1,3}\b/g,
    className: 'ip'
  },
  // 端口号
  port: {
    pattern: /:\d{1,5}(?=[/\\s])/g,
    className: 'port'
  },
  
  // Git分支和标签
  git: {
    pattern: /\b(head|master|main|develop|feature\/[^\s]+|release\/[^\s]+|v\d+\.\d+\.\d+)/g,
    className: 'git'
  },
  // Docker相关
  docker: {
    pattern: /\b(docker|container|image|registry)\b/gi,
    className: 'docker'
  },
  // 构建命令
  command: {
    pattern: /(npm|yarn|make|go build|cargo build|gradle|maven|pip|composer)/g,
    className: 'command'
  },
  // 数字（版本号、百分比等）
  number: {
    pattern: /\b\d+%?\b/g,
    className: 'number'
  },
  // 引号内容
  quoted: {
    pattern: /'([^']*)'|"([^"]*)"/g,
    className: 'quoted'
  }
}

// 处理每一行的语法高亮
const processLine = (line) => {
  if (!line || typeof line !== 'string') {
    return {
      html: line || '',
      className: ''
    }
  }

  let html = line
  let className = ''

  // 转义HTML特殊字符
  html = html.replace(/&/g, '&amp;')
              .replace(/</g, '&lt;')
              .replace(/>/g, '&gt;')
              .replace(/"/g, '&quot;')
              .replace(/'/g, '&#39;')

  // 使用占位符方式防止规则相互干扰
  const placeholders = []
  const placeholder = (match, cls) => {
    const index = placeholders.length
    placeholders.push(`<span class="${cls}">${match}</span>`)
    return `\x00${index}\x00`
  }

  // 按优先级顺序应用规则（URL和路径优先，避免数字规则干扰）
  const orderedRules = [
    ['url', highlightRules.url],
    ['filepath', highlightRules.filepath],
    ['ip', highlightRules.ip],
    ['git', highlightRules.git],
    ['command', highlightRules.command],
    ['docker', highlightRules.docker],
    ['error', highlightRules.error],
    ['success', highlightRules.success],
    ['warning', highlightRules.warning],
    ['quoted', highlightRules.quoted],
    // number 规则放最后，且只匹配独立的数字
  ]

  orderedRules.forEach(([name, rule]) => {
    if (rule && rule.pattern) {
      // 重置正则表达式的 lastIndex
      rule.pattern.lastIndex = 0
      html = html.replace(rule.pattern, (match) => placeholder(match, rule.className))
    }
  })

  // 还原占位符
  placeholders.forEach((replacement, index) => {
    html = html.replace(`\x00${index}\x00`, replacement)
  })

  // 确定行的主要类型
  if (/✅|success|完成|成功/i.test(line)) {
    className = 'log-success'
  } else if (/❌|error|failed|fail|错误|失败/i.test(line)) {
    className = 'log-error'
  } else if (/⚠️|warning|warn|警告/i.test(line)) {
    className = 'log-warning'
  } else if (/🚀|📋|📦|🔨|➡️|⬆️|⬇️|⏭️|⏹️/.test(line)) {
    className = 'log-header'
  } else if (/^[═━─]/.test(line)) {
    className = 'log-separator'
  }

  return {
    html,
    className
  }
}

// 处理所有行
const processedLines = computed(() => {
  return props.lines.map(line => processLine(line))
})
</script>

<style scoped>
.syntax-highlight {
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.6;
}

.log-line {
  display: flex;
  min-height: 20px;
  white-space: pre-wrap;
  word-break: break-all;
}

.log-line:hover {
  background: rgba(255, 255, 255, 0.05);
}

.line-number {
  color: #606060;
  min-width: 40px;
  text-align: right;
  padding-right: 12px;
  user-select: none;
  border-right: 1px solid #2d2d45;
  margin-right: 12px;
  font-size: 12px;
  opacity: 0.7;
}

.line-content {
  flex: 1;
}

/* 日志行类型样式 */
.log-success {
  background: rgba(0, 204, 102, 0.05);
}

.log-error {
  background: rgba(255, 68, 68, 0.05);
}

.log-warning {
  background: rgba(255, 170, 0, 0.05);
}

.log-header {
  background: rgba(0, 102, 255, 0.05);
  font-weight: bold;
}

.log-separator {
  color: #606060;
  opacity: 0.8;
}

/* 语法高亮样式 */
:deep(.timestamp) {
  color: #9e9e9e;
  font-weight: 500;
}

:deep(.error) {
  color: #ff5252;
  font-weight: bold;
  background: rgba(255, 82, 82, 0.1);
  padding: 1px 3px;
  border-radius: 2px;
}

:deep(.success) {
  color: #4caf50;
  font-weight: bold;
  background: rgba(76, 175, 80, 0.1);
  padding: 1px 3px;
  border-radius: 2px;
}

:deep(.warning) {
  color: #ff9800;
  font-weight: bold;
  background: rgba(255, 152, 0, 0.1);
  padding: 1px 3px;
  border-radius: 2px;
}

:deep(.filepath) {
  color: #81c784;
  text-decoration: underline;
  text-decoration-style: dotted;
}

:deep(.url) {
  color: #64b5f6;
  text-decoration: underline;
}

:deep(.ip) {
  color: #ce93d8;
  font-weight: 500;
}

:deep(.port) {
  color: #ce93d8;
}

:deep(.git) {
  color: #ffb74d;
  font-weight: 500;
}

:deep(.docker) {
  color: #4db6ac;
  font-weight: 500;
}

:deep(.command) {
  color: #e57373;
  font-weight: 500;
  background: rgba(229, 115, 115, 0.1);
  padding: 1px 3px;
  border-radius: 2px;
}

:deep(.number) {
  color: #ba68c8;
  font-weight: 500;
}

:deep(.quoted) {
  color: #90caf9;
}

/* 暗色主题适配 */
@media (prefers-color-scheme: dark) {
  .line-number {
    color: #4a5568;
  }
  
  :deep(.timestamp) {
    color: #718096;
  }
}
</style>