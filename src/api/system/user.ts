import { post } from '@/utils/request'

export function getInfo<T>(token?: string) {
  const headers = { token }
  return post<T>({
    url: '/user/getInfo',
    headers,
  })
}

export function getAuthInfo<T>() {
  return post<T>({
    url: '/user/getAuthInfo',
  })
}

export function getReferralCode<T>() {
  return post<T>({
    url: '/user/getReferralCode',
  })
}

export function updateInfo<T>(name: string) {
  return post<T>({
    url: '/user/updateInfo',
    data: { name },
  })
}

export function updatePassword<T>(oldPassword: string, newPassword: string) {
  return post<T>({
    url: '/user/updatePassword',
    data: { newPassword, oldPassword },
  })
}

// 登录设备（会话）列表
export function getSessionList<T>() {
  return post<T>({
    url: '/user/session/getList',
  })
}

// 踢掉指定会话
export function deleteSession<T>(ctsToken: string) {
  return post<T>({
    url: '/user/session/delete',
    data: { ctsToken },
  })
}

// 踢掉除当前会话外的所有会话
export function deleteOtherSessions<T>() {
  return post<T>({
    url: '/user/session/deleteOthers',
  })
}

// 获取会话自动清理天数配置
export function getSessionCleanConfig<T>() {
  return post<T>({
    url: '/user/session/getCleanConfig',
  })
}

// 设置会话自动清理天数
export function setSessionCleanConfig<T>(expireDays: number) {
  return post<T>({
    url: '/user/session/setCleanConfig',
    data: { expireDays },
  })
}
