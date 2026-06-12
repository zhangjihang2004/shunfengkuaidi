import { post, get } from '@/utils/request'

// 获取消息列表 + 未读数 (msgType: 0=全部 1=订单 2=系统 3=异常)
export function getMessageList(data) {
  return get('/api/message/list', data)
}

// 标记消息已读
export function markMessageRead(data) {
  return post('/api/message/read', data)
}

// 接收推送消息
export function pushMessage(data) {
  return post('/api/message/push', data)
}
