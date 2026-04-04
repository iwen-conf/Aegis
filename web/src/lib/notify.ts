import { ElNotification } from 'element-plus'

export function notifySuccess(message: string) {
  ElNotification({
    type: 'success',
    title: '已完成',
    message,
    duration: 3200,
  })
}

export function notifyError(message: string) {
  ElNotification({
    type: 'error',
    title: '请处理',
    message,
    duration: 4200,
  })
}

export function notifyWarning(message: string) {
  ElNotification({
    type: 'warning',
    title: '请留意',
    message,
    duration: 3600,
  })
}
