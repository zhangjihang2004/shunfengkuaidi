import { post, get } from '@/utils/request'

// 派送单列表（deliverStatus: 0=全部 1=待派送 2=派送中 3=已妥投 4=已投柜 5=异常）
export function getDeliveryList(data) {
  return get('/api/delivery/list', data)
}

// 扫码出库
export function scanDelivery(data) {
  return post('/api/delivery/scan', data)
}

// 标记派送完成
export function completeDelivery(data) {
  return post('/api/delivery/complete', data)
}

// 存入智能柜
export function cabinetDelivery(data) {
  return post('/api/delivery/cabinet', data)
}

// 派送异常上报 (exceptionType: 1=拒收 2=地址错误 3=联系不上 4=其他)
export function deliveryAbnormal(data) {
  return post('/api/delivery/abnormal', data)
}

// 派送单详情 + 物流轨迹
export function getDeliveryDetail(data) {
  return get('/api/delivery/detail', data)
}

// 发送派件通知短信
export function sendDeliverySms(data) {
  return post('/api/delivery/sms', data)
}

// 获取优化配送路线
export function getDeliveryRoute(data) {
  return post('/api/delivery/route', data)
}
