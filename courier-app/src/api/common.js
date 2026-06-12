import { post } from '@/utils/request'

// 通用扫码（后端自动识别单号/取件码）
export function commonScan(data) {
  return post('/api/common/scan', data)
}

// 上报GPS定位
export function uploadLocation(data) {
  return post('/api/common/location', data)
}
