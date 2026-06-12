<template>
  <view class="message-page">
    <!-- 筛选 -->
    <view class="filter-tabs">
      <view v-for="tab in tabs" :key="tab.value" :class="['tab', currentType === tab.value && 'active']" @click="switchTab(tab.value)">
        {{ tab.label }}
      </view>
    </view>

    <!-- 操作栏 -->
    <view class="action-bar" v-if="messages.length > 0">
      <text class="unread-text">未读: {{ unreadCount }}</text>
      <text class="read-all" @click="handleReadAll">全部已读</text>
    </view>

    <!-- 列表 -->
    <view class="list">
      <view v-if="messages.length === 0 && !loading" class="empty">暂无消息</view>
      <view v-for="item in messages" :key="item.id" :class="['msg-card', item.isRead === 0 && 'unread']" @click="handleRead(item)">
        <view class="msg-header">
          <view :class="['type-tag', 'type-' + item.msgType]">{{ msgTypeText(item.msgType) }}</view>
          <text class="time">{{ formatTime(item.createdAt) }}</text>
        </view>
        <text class="msg-title">{{ item.title }}</text>
        <text class="msg-content">{{ item.content }}</text>
        <text v-if="item.orderNo" class="msg-order">关联订单: {{ item.orderNo }}</text>
      </view>
      <view v-if="messages.length > 0" class="load-more">
        <text v-if="loading">加载中...</text>
        <text v-else-if="noMore">没有更多了</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onShow, onPullDownRefresh, onReachBottom } from '@dcloudio/uni-app'
import { getMessageList, markMessageRead } from '@/api/message'
import { MessageType } from '@/utils/constants'

const tabs = [
  { label: '全部', value: 0 },
  { label: '订单', value: 1 },
  { label: '系统', value: 2 },
  { label: '异常', value: 3 }
]

const currentType = ref(0)
const messages = ref([])
const page = ref(1)
const pageSize = 20
const total = ref(0)
const unreadCount = ref(0)
const loading = ref(false)
const noMore = ref(false)

function msgTypeText(type) {
  return MessageType[type] || '消息'
}

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts * 1000)
  return `${d.getMonth() + 1}/${d.getDate()} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

function loadList(reset = false) {
  if (reset) {
    page.value = 1
    noMore.value = false
  }
  if (loading.value) return
  loading.value = true

  const params = { page: page.value, pageSize }
  if (currentType.value > 0) {
    params.msgType = currentType.value
  }

  getMessageList(params)
    .then((resp) => {
      if (reset) {
        messages.value = resp.messages || []
      } else {
        messages.value = [...messages.value, ...(resp.messages || [])]
      }
      total.value = resp.total || 0
      unreadCount.value = resp.unreadCount || 0
      if (messages.value.length >= total.value) {
        noMore.value = true
      }
      page.value++
    })
    .catch(() => {})
    .finally(() => {
      loading.value = false
      uni.stopPullDownRefresh()
    })
}

function switchTab(type) {
  currentType.value = type
  loadList(true)
}

function handleRead(item) {
  if (item.isRead === 0) {
    markMessageRead({ id: item.id })
      .then(() => {
        item.isRead = 1
        if (unreadCount.value > 0) unreadCount.value--
      })
      .catch(() => {})
  }
  uni.showModal({
    title: item.title,
    content: item.content + (item.orderNo ? `\n\n关联订单: ${item.orderNo}` : ''),
    showCancel: false
  })
}

function handleReadAll() {
  const unreadMessages = messages.value.filter(m => m.isRead === 0)
  if (unreadMessages.length === 0) {
    uni.showToast({ title: '没有未读消息', icon: 'none' })
    return
  }
  Promise.all(unreadMessages.map(m => markMessageRead({ id: m.id })))
    .then(() => {
      messages.value.forEach(m => { m.isRead = 1 })
      unreadCount.value = 0
      uni.showToast({ title: '已全部标记已读', icon: 'success' })
    })
    .catch(() => {})
}

onShow(() => {
  loadList(true)
})

onPullDownRefresh(() => {
  loadList(true)
})

onReachBottom(() => {
  if (!noMore.value) {
    loadList()
  }
})
</script>

<style scoped>
.message-page {
  background: #f5f5f5;
  min-height: 100vh;
}
.filter-tabs {
  display: flex;
  background: #fff;
  padding: 16rpx 20rpx;
  position: sticky;
  top: 0;
  z-index: 10;
}
.tab {
  flex: 1;
  text-align: center;
  padding: 12rpx 0;
  font-size: 26rpx;
  color: #666;
  border-radius: 8rpx;
}
.tab.active {
  background: #FF6600;
  color: #fff;
  font-weight: 600;
}
.action-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16rpx 24rpx;
  background: #fff;
  border-top: 2rpx solid #f5f5f5;
}
.unread-text {
  font-size: 24rpx;
  color: #999;
}
.read-all {
  font-size: 26rpx;
  color: #FF6600;
}
.list {
  padding: 20rpx;
}
.empty {
  text-align: center;
  padding: 100rpx 0;
  color: #999;
  font-size: 28rpx;
}
.msg-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
}
.msg-card.unread {
  border-left: 6rpx solid #FF6600;
}
.msg-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12rpx;
}
.type-tag {
  font-size: 22rpx;
  padding: 4rpx 14rpx;
  border-radius: 16rpx;
}
.type-1 { background: #E8F0FE; color: #1989FA; }
.type-2 { background: #FFF3E8; color: #FF9900; }
.type-3 { background: #FDE8E8; color: #EE0A24; }
.time {
  font-size: 22rpx;
  color: #999;
}
.msg-title {
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 8rpx;
  display: block;
}
.msg-content {
  font-size: 26rpx;
  color: #666;
  display: block;
  margin-bottom: 8rpx;
}
.msg-order {
  font-size: 24rpx;
  color: #1989FA;
  display: block;
}
.load-more {
  text-align: center;
  padding: 20rpx;
  color: #999;
  font-size: 24rpx;
}
</style>
