import { ElMessage, ElNotification } from 'element-plus'

export function notifySuccess(message: string) {
  ElMessage({
    type: 'success',
    message,
    duration: 3000,
    showClose: true,
  })
}

export function notifyError(message: string) {
  ElNotification({
    type: 'error',
    title: '请处理',
    message,
    duration: 4500,
  })
}

export function notifyWarning(message: string) {
  ElMessage({
    type: 'warning',
    message,
    duration: 3200,
    showClose: true,
  })
}
