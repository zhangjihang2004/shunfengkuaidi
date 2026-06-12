<template>
  <view class="delivery-page">
    <!-- 扫码按钮（仅在待派送状态下显示） -->
    <view v-if="currentStatus === 1" class="scan-bar">
      <scan-button @scan-result="onScanResult">
        <view class="scan-btn-inner">
          <text class="scan-btn-icon"> </text>
          <text class="scan-btn-text">扫码派送</text>
        </view>
      </scan-button>
    </view>

    <!-- 状态筛选标签 -->
    <view class="filter-tabs">
      <view v-for="tab in tabs" :key="tab.value" :class="['tab', currentStatus === tab.value && 'active']" @click="switchTab(tab.value)">
        {{ tab.label }}
      </view>
    </view>

    <!-- 列表 -->
    <view class="list">
      <view v-if="orders.length === 0 && !loading" class="empty">暂无数据</view>
      <view v-for="item in orders" :key="item.id" class="order-card" @click="goDetail(item.orderNo)">
        <view class="card-header">
          <text class="order-no">{{ item.orderNo }}</text>
          <view :class="['status-badge', 'status-' + item.deliverStatus]">{{ deliverStatusText(item.deliverStatus) }}</view>
        </view>
        <view class="card-body">
          <view class="info-row">
            <text class="label">收件人</text>
            <text class="value">{{ item.receiverName }} {{ item.receiverPhone }}</text>
          </view>
          <view class="info-row">
            <text class="label">地址</text>
            <text class="value">{{ item.receiverAddress }}</text>
          </view>
          <view class="info-row">
            <text class="label">物品</text>
            <text class="value">{{ item.itemName }} {{ item.itemWeight }}kg</text>
          </view>
        </view>
        <view class="card-footer">
          <text class="time">{{ formatTime(item.createdAt) }}</text>
          <text v-if="item.trackingNo" class="tracking">运单号: {{ item.trackingNo }}</text>
          <text v-if="item.cabinetId" class="cabinet">柜号: {{ item.cabinetId }}</text>
        </view>
      </view>
      <view v-if="orders.length > 0" class="load-more">
        <text v-if="loading">加载中...</text>
        <text v-else-if="noMore">没有更多了</text>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onShow, onPullDownRefresh, onReachBottom } from '@dcloudio/uni-app'
import { getDeliveryList } from '@/api/delivery'
import { DeliverStatus } from '@/utils/constants'
import ScanButton from '@/components/scan-button.vue'

const tabs = [
  { label: '全部', value: 0 },
  { label: '待派送', value: 1 },
  { label: '派送中', value: 2 },
  { label: '已妥投', value: 3 },
  { label: '已投柜', value: 4 },
  { label: '异常', value: 5 }
]

const currentStatus = ref(0)
const orders = ref([])
const page = ref(1)
const pageSize = 20
const total = ref(0)
const loading = ref(false)
const noMore = ref(false)

function deliverStatusText(status) {
  return DeliverStatus[status] || '未知'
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
  if (currentStatus.value > 0) {
    params.deliverStatus = currentStatus.value
  }

  getDeliveryList(params)
    .then((resp) => {
      if (reset) {
        orders.value = resp.orders || []
      } else {
        orders.value = [...orders.value, ...(resp.orders || [])]
      }
      total.value = resp.total || 0
      if (orders.value.length >= total.value) {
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

function switchTab(status) {
  currentStatus.value = status
  loadList(true)
}

function goDetail(orderNo) {
  uni.navigateTo({ url: `/pages/delivery/detail?orderNo=${orderNo}` })
}

function onScanResult(scanResp) {
  if (scanResp.type === 'delivery' && scanResp.orderNo) {
    uni.navigateTo({ url: `/pages/delivery/detail?orderNo=${scanResp.orderNo}` })
  } else if (scanResp.orderNo) {
    uni.navigateTo({ url: `/pages/delivery/detail?orderNo=${scanResp.orderNo}` })
  } else {
    uni.showToast({ title: '已识别: ' + (scanResp.trackingNo || scanResp.pickupCode || ''), icon: 'none' })
  }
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
.delivery-page {
  background: #f5f5f5;
  min-height: 100vh;
}
.scan-bar {
  padding: 20rpx 20rpx 0;
}
.scan-btn-inner {
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #FF6600, #FF8533);
  border-radius: 16rpx;
  padding: 24rpx 0;
}
.scan-btn-icon {
  font-size: 40rpx;
  margin-right: 12rpx;
}
.scan-btn-text {
  font-size: 32rpx;
  color: #fff;
  font-weight: 600;
}
.filter-tabs {
  display: flex;
  background: #fff;
  padding: 16rpx 20rpx;
  position: sticky;
  top: 0;
  z-index: 10;
  flex-wrap: wrap;
}
.tab {
  text-align: center;
  padding: 12rpx 20rpx;
  font-size: 26rpx;
  color: #666;
  border-radius: 8rpx;
  margin: 4rpx;
}
.tab.active {
  background: #FF6600;
  color: #fff;
  font-weight: 600;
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
.order-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16rpx;
}
.order-no {
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
}
.status-badge {
  font-size: 22rpx;
  padding: 4rpx 16rpx;
  border-radius: 20rpx;
}
.status-1 { background: #FFF3E8; color: #FF9900; }
.status-2 { background: #E8F0FE; color: #1989FA; }
.status-3 { background: #E8F8EE; color: #07C160; }
.status-4 { background: #E8F8EE; color: #07C160; }
.status-5 { background: #FDE8E8; color: #EE0A24; }
.card-body {
  margin-bottom: 16rpx;
}
.info-row {
  display: flex;
  margin-bottom: 8rpx;
}
.label {
  font-size: 24rpx;
  color: #999;
  width: 100rpx;
}
.value {
  font-size: 24rpx;
  color: #333;
  flex: 1;
}
.card-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-top: 2rpx solid #f5f5f5;
  padding-top: 16rpx;
}
.time {
  font-size: 22rpx;
  color: #999;
}
.tracking {
  font-size: 22rpx;
  color: #1989FA;
}
.cabinet {
  font-size: 22rpx;
  color: #07C160;
}
.load-more {
  text-align: center;
  padding: 20rpx;
  color: #999;
  font-size: 24rpx;
}
</style>
