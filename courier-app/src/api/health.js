import request from '@/utils/request'

// 服务健康检查
export function checkHealth() {
  return request({ url: '/health', method: 'GET', showLoading: false })
}
