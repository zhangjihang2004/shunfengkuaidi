<template>
  <view class="home-page">
    <!-- 顶部个人信息 -->
    <view class="profile-card">
      <view class="profile-left">
        <image class="avatar" :src="courierInfo.avatar || '/static/default-avatar.png'" mode="aspectFill" />
        <view class="info">
          <text class="name">{{ courierInfo.name || '未登录' }}</text>
          <text class="outlet">{{ courierInfo.outlet || '' }}</text>
        </view>
      </view>
      <view class="status-switch" @click="toggleOnline">
        <view :class="['dot', isOnline ? 'online' : 'offline']"></view>
        <text class="status-text">{{ isOnline ? '在线' : '离线' }}</text>
      </view>
    </view>

    <!-- 今日任务统计 -->
    <view class="stat-section">
      <text class="section-title">今日任务</text>
      <view class="stat-grid">
        <view class="stat-item" @click="goPickup(1)">
          <text class="stat-num">{{ todayStat.pendingPickup }}</text>
          <text class="stat-label">待取件</text>
        </view>
        <view class="stat-item" @click="goDelivery(1)">
          <text class="stat-num">{{ todayStat.pendingDelivery }}</text>
          <text class="stat-label">待派件</text>
        </view>
        <view class="stat-item">
          <text class="stat-num">{{ todayStat.finishedPickup }}</text>
          <text class="stat-label">已完成取件</text>
        </view>
        <view class="stat-item">
          <text class="stat-num">{{ todayStat.finishedDeliver }}</text>
          <text class="stat-label">已完成派件</text>
        </view>
      </view>
    </view>

    <!-- 功能入口 -->
    <view class="func-section">
      <text class="section-title">快捷操作</text>
      <view class="func-grid">
        <view class="func-item">
          <scan-button @scan-result="onScanResult">
            <view class="func-icon scan-icon">扫</view>
            <text class="func-label">扫码</text>
          </scan-button>
        </view>
        <view class="func-item" @click="goPage('/pages/pickup/create')">
          <view class="func-icon create-icon">新</view>
          <text class="func-label">新建揽收</text>
        </view>
        <view class="func-item" @click="goPage('/pages/stat/index')">
          <view class="func-icon stat-icon">统</view>
          <text class="func-label">数据统计</text>
        </view>
        <view class="func-item" @click="goPage('/pages/feedback/index')">
          <view class="func-icon feedback-icon">反</view>
          <text class="func-label">意见反馈</text>
        </view>
      </view>
    </view>

    <!-- 消息未读 -->
    <view class="msg-bar" @click="goMessage" v-if="unreadCount > 0">
      <text class="msg-icon">!</text>
      <text class="msg-text">您有 {{ unreadCount }} 条未读消息</text>
      <text class="msg-arrow">></text>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getInfo, updateStatus } from '@/api/courier'
import { getMessageList } from '@/api/message'
import { uploadLocation } from '@/api/common'
import { useUserStore } from '@/stores/user'
import ScanButton from '@/components/scan-button.vue'

const userStore = useUserStore()
const courierInfo = computed(() => userStore.courierInfo)
const isOnline = computed(() => userStore.courierInfo.onlineStatus === 1)
const todayStat = ref({ pendingPickup: 0, pendingDelivery: 0, finishedPickup: 0, finishedDeliver: 0 })
const unreadCount = ref(0)
let locationTimer = null

function loadInfo() {
  getInfo()
    .then((resp) => {
      userStore.courierInfo = resp.courierInfo
      todayStat.value = resp.todayStat
    })
    .catch(() => {})
}

function loadUnread() {
  getMessageList({ page: 1, pageSize: 1 })
    .then((resp) => {
      unreadCount.value = resp.unreadCount || 0
    })
    .catch(() => {})
}

function toggleOnline() {
  const newStatus = isOnline.value ? 0 : 1
  updateStatus({ status: newStatus })
    .then((resp) => {
      userStore.courierInfo.onlineStatus = resp.status
      uni.showToast({ title: resp.status === 1 ? '已上线' : '已下线', icon: 'success' })
    })
    .catch(() => {})
}

function onScanResult(scanResp) {
  if (scanResp.type === 'pickup' || scanResp.orderNo) {
    uni.navigateTo({ url: `/pages/pickup/detail?orderNo=${scanResp.orderNo}` })
  } else if (scanResp.type === 'delivery') {
    uni.navigateTo({ url: `/pages/delivery/detail?orderNo=${scanResp.orderNo}` })
  } else {
    uni.showToast({ title: '已识别: ' + (scanResp.trackingNo || scanResp.pickupCode || ''), icon: 'none' })
  }
}

function goPickup(status) {
  uni.switchTab({ url: '/pages/pickup/index' })
}

function goDelivery(status) {
  uni.switchTab({ url: '/pages/delivery/index' })
}

function goMessage() {
  uni.switchTab({ url: '/pages/message/index' })
}

function goPage(url) {
  uni.navigateTo({ url })
}

function startLocationTimer() {
  locationTimer = setInterval(() => {
    uni.getLocation({
      type: 'gcj02',
      success: (loc) => {
        uploadLocation({
          lng: String(loc.longitude),
          lat: String(loc.latitude),
          address: ''
        }).catch(() => {})
      },
      fail: () => {}
    })
  }, 60000)
}

onShow(() => {
  loadInfo()
  loadUnread()
})

onMounted(() => {
  startLocationTimer()
})

onUnmounted(() => {
  if (locationTimer) {
    clearInterval(locationTimer)
    locationTimer = null
  }
})
</script>

<style scoped>
.home-page {
  padding: 20rpx;
  background: #f5f5f5;
  min-height: 100vh;
}
.profile-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: linear-gradient(135deg, #FF6600, #FF8533);
  border-radius: 20rpx;
  padding: 30rpx;
  margin-bottom: 20rpx;
}
.profile-left {
  display: flex;
  align-items: center;
}
.avatar {
  width: 100rpx;
  height: 100rpx;
  border-radius: 50%;
  margin-right: 24rpx;
  background: rgba(255,255,255,0.3);
}
.info {
  display: flex;
  flex-direction: column;
}
.name {
  font-size: 34rpx;
  color: #fff;
  font-weight: 600;
}
.outlet {
  font-size: 24rpx;
  color: rgba(255,255,255,0.8);
  margin-top: 6rpx;
}
.status-switch {
  display: flex;
  align-items: center;
  background: rgba(255,255,255,0.2);
  padding: 12rpx 24rpx;
  border-radius: 30rpx;
}
.dot {
  width: 16rpx;
  height: 16rpx;
  border-radius: 50%;
  margin-right: 10rpx;
}
.dot.online { background: #07C160; }
.dot.offline { background: #ccc; }
.status-text {
  font-size: 26rpx;
  color: #fff;
}
.section-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 20rpx;
  display: block;
}
.stat-section {
  background: #fff;
  border-radius: 20rpx;
  padding: 30rpx;
  margin-bottom: 20rpx;
}
.stat-grid {
  display: flex;
  justify-content: space-between;
}
.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: 1;
}
.stat-num {
  font-size: 48rpx;
  font-weight: bold;
  color: #FF6600;
}
.stat-label {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
}
.func-section {
  background: #fff;
  border-radius: 20rpx;
  padding: 30rpx;
  margin-bottom: 20rpx;
}
.func-grid {
  display: flex;
  justify-content: space-around;
}
.func-item {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.func-icon {
  width: 96rpx;
  height: 96rpx;
  line-height: 96rpx;
  text-align: center;
  border-radius: 24rpx;
  font-size: 36rpx;
  font-weight: bold;
  color: #fff;
  margin-bottom: 12rpx;
}
.scan-icon { background: #1989FA; }
.create-icon { background: #FF6600; }
.stat-icon { background: #07C160; }
.feedback-icon { background: #999; }
.func-label {
  font-size: 24rpx;
  color: #666;
}
.msg-bar {
  display: flex;
  align-items: center;
  background: #FFF3E8;
  border-radius: 12rpx;
  padding: 20rpx 24rpx;
}
.msg-icon {
  width: 40rpx;
  height: 40rpx;
  line-height: 40rpx;
  text-align: center;
  background: #FF6600;
  color: #fff;
  border-radius: 50%;
  font-size: 24rpx;
  font-weight: bold;
  margin-right: 16rpx;
}
.msg-text {
  flex: 1;
  font-size: 28rpx;
  color: #FF6600;
}
.msg-arrow {
  font-size: 28rpx;
  color: #FF6600;
}
</style>
