import { reactive } from 'vue'

export const confirmState = reactive({
  visible: false,
  title: '请确认操作',
  message: '',
  confirmText: '确认',
  cancelText: '取消',
  confirmClass: 'btn-primary'
})

let resolver = null

export const useConfirm = () => {
  const confirm = ({
    title = '请确认操作',
    message = '',
    confirmText = '确认',
    cancelText = '取消',
    confirmClass = 'btn-primary'
  }) => {
    confirmState.title = title
    confirmState.message = message
    confirmState.confirmText = confirmText
    confirmState.cancelText = cancelText
    confirmState.confirmClass = confirmClass
    confirmState.visible = true

    return new Promise((resolve) => {
      resolver = resolve
    })
  }

  return { confirm }
}

export const resolveConfirm = (result) => {
  confirmState.visible = false
  if (resolver) {
    resolver(result)
    resolver = null
  }
}
