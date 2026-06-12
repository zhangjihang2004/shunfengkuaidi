<template>
  <view class="stat-page">
    <!-- 今日统计 -->
    <view class="section">
      <text class="section-title">今日统计</text>
      <view class="stat-grid">
        <view class="stat-card">
          <text class="stat-num orange">{{ today.pendingPickup }}</text>
          <text class="stat-label">待取件</text>
        </view>
        <view class="stat-card">
          <text class="stat-num blue">{{ today.pendingDelivery }}</text>
          <text class="stat-label">待派件</text>
        </view>
        <view class="stat-card">
          <text class="stat-num green">{{ today.finishedPickup }}</text>
          <text class="stat-label">已完成取件</text>
        </view>
        <view class="stat-card">
          <text class="stat-num green">{{ today.finishedDeliver }}</text>
          <text class="stat-label">已完成派件</text>
        </view>
      </view>
      <view class="rate-bar">
        <text class="rate-label">妥投率</text>
        <view class="rate-track">
          <view class="rate-fill" :style="{ width: (today.deliveryRate * 100) + '%' }"></view>
        </view>
        <text class="rate-value">{{ (today.deliveryRate * 100).toFixed(1) }}%</text>
      </view>
    </view>

    <!-- 历史统计 -->
    <view class="section">
      <text class="section-title">历史统计</text>
      <view class="days-picker">
        <view v-for="d in dayOptions" :key="d" :class="['day-btn', selectedDays === d && 'active']" @click="loadHistory(d)">
          {{ d }}天
        </view>
      </view>
      <view v-if="history.length === 0" class="empty">暂无历史数据</view>
      <view v-for="item in history" :key="item.date" class="history-row">
        <text class="history-date">{{ item.date }}</text>
        <view class="history-data">
          <text class="data-item">取件: <text class="num">{{ item.pickupCount }}</text></text>
          <text class="data-item">派件: <text class="num">{{ item.deliverCount }}</text></text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getStatToday, getStatHistory } from '@/api/stat'

const today = ref({
  pendingPickup: 0,
  pendingDelivery: 0,
  finishedPickup: 0,
  finishedDeliver: 0,
  deliveryRate: 0
})
const history = ref([])
const selectedDays = ref(7)
const dayOptions = [7, 14, 30]

function loadToday() {
  getStatToday()
    .then((resp) => {
      today.value = resp
    })
    .catch(() => {})
}

function loadHistory(days) {
  selectedDays.value = days
  getStatHistory({ days })
    .then((resp) => {
      history.value = resp.days || []
    })
    .catch(() => {})
}

onShow(() => {
  loadToday()
  loadHistory(7)
})
</script>

<style scoped>
.stat-page {
  background: #f5f5f5;
  min-height: 100vh;
  padding: 20rpx;
}
.section {
  background: #fff;
  border-radius: 16rpx;
  padding: 30rpx;
  margin-bottom: 20rpx;
}
.section-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 24rpx;
  display: block;
}
.stat-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-bottom: 24rpx;
}
.stat-card {
  flex: 1;
  min-width: 40%;
  background: #f9f9f9;
  border-radius: 12rpx;
  padding: 20rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
}
.stat-num {
  font-size: 48rpx;
  font-weight: bold;
}
.stat-num.orange { color: #FF6600; }
.stat-num.blue { color: #1989FA; }
.stat-num.green { color: #07C160; }
.stat-label {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
}
.rate-bar {
  display: flex;
  align-items: center;
  gap: 16rpx;
}
.rate-label {
  font-size: 26rpx;
  color: #666;
  flex-shrink: 0;
}
.rate-track {
  flex: 1;
  height: 16rpx;
  background: #f0f0f0;
  border-radius: 8rpx;
  overflow: hidden;
}
.rate-fill {
  height: 100%;
  background: linear-gradient(90deg, #FF6600, #FF8533);
  border-radius: 8rpx;
  transition: width 0.3s;
}
.rate-value {
  font-size: 28rpx;
  font-weight: 600;
  color: #FF6600;
  flex-shrink: 0;
  width: 100rpx;
  text-align: right;
}
.days-picker {
  display: flex;
  gap: 16rpx;
  margin-bottom: 20rpx;
}
.day-btn {
  padding: 12rpx 32rpx;
  font-size: 26rpx;
  color: #666;
  background: #f5f5f5;
  border-radius: 24rpx;
}
.day-btn.active {
  background: #FF6600;
  color: #fff;
}
.empty {
  text-align: center;
  padding: 40rpx;
  color: #999;
  font-size: 26rpx;
}
.history-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16rpx 0;
  border-bottom: 2rpx solid #f5f5f5;
}
.history-date {
  font-size: 26rpx;
  color: #333;
}
.history-data {
  display: flex;
  gap: 24rpx;
}
.data-item {
  font-size: 26rpx;
  color: #666;
}
.num {
  font-weight: 600;
  color: #FF6600;
}
</style>
