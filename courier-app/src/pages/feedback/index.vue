<template>
  <view class="feedback-page">
    <!-- 列表 -->
    <view class="list">
      <view v-if="items.length === 0 && !loading" class="empty">暂无反馈记录</view>
      <view v-for="item in items" :key="item.id" class="fb-card">
        <view class="fb-header">
          <text class="fb-time">{{ formatTime(item.createdAt) }}</text>
          <view :class="['fb-status', 'status-' + item.status]">{{ statusText(item.status) }}</view>
        </view>
        <text class="fb-content">{{ item.content }}</text>
        <view v-if="item.images" class="fb-images">
          <image v-for="(img, idx) in parseImages(item.images)" :key="idx" :src="img" class="fb-img" mode="aspectFill" @click="previewImage(img, parseImages(item.images))" />
        </view>
        <view v-if="item.reply" class="fb-reply">
          <text class="reply-label">官方回复:</text>
          <text class="reply-content">{{ item.reply }}</text>
        </view>
      </view>
      <view v-if="items.length > 0" class="load-more">
        <text v-if="loading">加载中...</text>
        <text v-else-if="noMore">没有更多了</text>
      </view>
    </view>

    <!-- 新建按钮 -->
    <view class="fab" @click="goCreate">+</view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onShow, onReachBottom } from '@dcloudio/uni-app'
import { getFeedbackList } from '@/api/feedback'

const items = ref([])
const page = ref(1)
const pageSize = 20
const total = ref(0)
const loading = ref(false)
const noMore = ref(false)

function statusText(status) {
  const map = { 0: '待处理', 1: '已处理', 2: '已关闭' }
  return map[status] || '未知'
}

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts * 1000)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function parseImages(images) {
  if (!images) return []
  try {
    return JSON.parse(images)
  } catch (e) {
    return []
  }
}

function previewImage(current, urls) {
  uni.previewImage({ current, urls })
}

function loadList(reset = false) {
  if (reset) {
    page.value = 1
    noMore.value = false
  }
  if (loading.value) return
  loading.value = true

  getFeedbackList({ page: page.value, pageSize })
    .then((resp) => {
      if (reset) {
        items.value = resp.items || []
      } else {
        items.value = [...items.value, ...(resp.items || [])]
      }
      total.value = resp.total || 0
      if (items.value.length >= total.value) {
        noMore.value = true
      }
      page.value++
    })
    .catch(() => {})
    .finally(() => {
      loading.value = false
    })
}

function goCreate() {
  uni.navigateTo({ url: '/pages/feedback/create' })
}

onShow(() => {
  loadList(true)
})

onReachBottom(() => {
  if (!noMore.value) {
    loadList()
  }
})
</script>

<style scoped>
.feedback-page {
  background: #f5f5f5;
  min-height: 100vh;
  padding: 20rpx;
  padding-bottom: 120rpx;
}
.empty {
  text-align: center;
  padding: 100rpx 0;
  color: #999;
  font-size: 28rpx;
}
.fb-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
}
.fb-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12rpx;
}
.fb-time {
  font-size: 24rpx;
  color: #999;
}
.fb-status {
  font-size: 22rpx;
  padding: 4rpx 16rpx;
  border-radius: 16rpx;
}
.status-0 { background: #FFF3E8; color: #FF9900; }
.status-1 { background: #E8F8EE; color: #07C160; }
.status-2 { background: #f5f5f5; color: #999; }
.fb-content {
  font-size: 28rpx;
  color: #333;
  display: block;
  margin-bottom: 12rpx;
}
.fb-images {
  display: flex;
  flex-wrap: wrap;
  gap: 12rpx;
  margin-bottom: 12rpx;
}
.fb-img {
  width: 160rpx;
  height: 160rpx;
  border-radius: 8rpx;
}
.fb-reply {
  background: #f9f9f9;
  border-radius: 8rpx;
  padding: 16rpx;
}
.reply-label {
  font-size: 24rpx;
  color: #FF6600;
  font-weight: 600;
}
.reply-content {
  font-size: 26rpx;
  color: #666;
  margin-top: 6rpx;
  display: block;
}
.load-more {
  text-align: center;
  padding: 20rpx;
  color: #999;
  font-size: 24rpx;
}
.fab {
  position: fixed;
  right: 40rpx;
  bottom: 60rpx;
  width: 100rpx;
  height: 100rpx;
  line-height: 100rpx;
  text-align: center;
  background: #FF6600;
  color: #fff;
  font-size: 52rpx;
  border-radius: 50%;
  box-shadow: 0 8rpx 24rpx rgba(255,102,0,0.4);
}
</style>
