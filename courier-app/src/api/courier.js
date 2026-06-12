import { post, get } from '@/utils/request'

// 登录（手机号+密码 或 手机号+验证码）
export function login(data) {
  return post('/api/courier/login', data)
}

// 发送短信验证码
export function sendSmsCode(data) {
  return post('/api/courier/sms/send', data)
}

// 获取快递员个人信息 + 今日任务统计
export function getInfo() {
  return get('/api/courier/info')
}

// 切换上线/下线状态 (status: 0=离线 1=在线)
export function updateStatus(data) {
  return post('/api/courier/status', data)
}
