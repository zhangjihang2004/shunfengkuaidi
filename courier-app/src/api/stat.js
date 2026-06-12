import { get } from '@/utils/request'

// 获取当日作业统计数据
export function getStatToday() {
  return get('/api/stat/today')
}

// 按选择日期查询历史统计数据 (days: 查询最近N天)
export function getStatHistory(data) {
  return get('/api/stat/history', data)
}
