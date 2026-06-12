import { post, get } from '@/utils/request'

// 创建揽收单
export function createPickup(data) {
  return post('/api/pickup/create', data)
}

// 揽收单列表（pickupStatus: 0=全部 1=待取 2=已取 3=异常）
export function getPickupList(data) {
  return get('/api/pickup/list', data)
}

// 扫码揽收
export function scanPickup(data) {
  return post('/api/pickup/scan', data)
}

// 打印面单
export function printPickup(data) {
  return post('/api/pickup/print', data)
}

// 揽收异常上报 (exceptionType: 1=拒收 2=地址错误 3=联系不上 4=其他)
export function pickupAbnormal(data) {
  return post('/api/pickup/abnormal', data)
}

// 揽收单详情
export function getPickupDetail(data) {
  return get('/api/pickup/detail', data)
}

// 重发取件码短信
export function resendPickupSms(data) {
  return post('/api/pickup/sms', data)
}
