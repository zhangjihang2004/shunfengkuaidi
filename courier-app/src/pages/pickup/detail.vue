<template>
  <view class="detail-page">
    <view v-if="detail" class="content">
      <!-- 状态头部 -->
      <view :class="['status-header', 'status-' + detail.pickupStatus]">
        <text class="status-text">{{ pickupStatusText(detail.pickupStatus) }}</text>
        <text v-if="detail.exceptionType" class="exception-text">异常: {{ exceptionText(detail.exceptionType) }}</text>
      </view>

      <!-- 基本信息 -->
      <view class="info-card">
        <text class="card-title">订单信息</text>
        <view class="info-row">
          <text class="label">订单号</text>
          <text class="value selectable">{{ detail.orderNo }}</text>
        </view>
        <view v-if="detail.trackingNo" class="info-row">
          <text class="label">运单号</text>
          <text class="value selectable">{{ detail.trackingNo }}</text>
        </view>
        <view v-if="detail.pickupCode" class="info-row">
          <text class="label">取件码</text>
          <text class="value selectable highlight">{{ detail.pickupCode }}</text>
        </view>
      </view>

      <!-- 寄件人 -->
      <view class="info-card">
        <text class="card-title">寄件人</text>
        <view class="info-row">
          <text class="label">姓名</text>
          <text class="value">{{ detail.senderName }}</text>
        </view>
        <view class="info-row">
          <text class="label">电话</text>
          <text class="value link" @click="callPhone(detail.senderPhone)">{{ detail.senderPhone }}</text>
        </view>
        <view class="info-row">
          <text class="label">地址</text>
          <text class="value">{{ detail.senderAddress }}</text>
        </view>
      </view>

      <!-- 收件人 -->
      <view class="info-card">
        <text class="card-title">收件人</text>
        <view class="info-row">
          <text class="label">姓名</text>
          <text class="value">{{ detail.receiverName }}</text>
        </view>
        <view class="info-row">
          <text class="label">电话</text>
          <text class="value link" @click="callPhone(detail.receiverPhone)">{{ detail.receiverPhone }}</text>
        </view>
        <view class="info-row">
          <text class="label">地址</text>
          <text class="value">{{ detail.receiverAddress }}</text>
        </view>
      </view>

      <!-- 物品信息 -->
      <view class="info-card">
        <text class="card-title">物品信息</text>
        <view class="info-row">
          <text class="label">物品</text>
          <text class="value">{{ detail.itemName }}</text>
        </view>
        <view class="info-row">
          <text class="label">预估重量</text>
          <text class="value">{{ detail.itemWeight }}kg</text>
        </view>
        <view v-if="detail.actualWeight" class="info-row">
          <text class="label">实际重量</text>
          <text class="value">{{ detail.actualWeight }}kg</text>
        </view>
      </view>

      <!-- 异常信息 -->
      <view v-if="detail.pickupStatus === 3" class="info-card exception-card">
        <text class="card-title">异常信息</text>
        <view class="info-row">
          <text class="label">异常类型</text>
          <text class="value danger">{{ exceptionText(detail.exceptionType) }}</text>
        </view>
        <view v-if="detail.exceptionRemark" class="info-row">
          <text class="label">备注</text>
          <text class="value">{{ detail.exceptionRemark }}</text>
        </view>
      </view>

      <!-- 操作按钮 -->
      <view class="actions">
        <!-- 待取件状态 -->
        <template v-if="detail.pickupStatus === 1">
          <button class="action-btn primary" @click="handleScan">扫码揽收</button>
          <button class="action-btn outline" @click="showAbnormalPopup = true">异常上报</button>
          <button class="action-btn outline" @click="handleResendSms">重发取件码</button>
        </template>

        <!-- 已揽收状态 -->
        <template v-if="detail.pickupStatus === 2">
          <button class="action-btn primary" @click="handlePrint">打印面单</button>
        </template>
      </view>
    </view>

    <view v-else class="loading-box">
      <text>加载中...</text>
    </view>

    <!-- 异常上报弹窗 -->
    <uni-popup ref="abnormalPopup" type="center" :is-mask-click="false">
      <view v-if="showAbnormalPopup" class="popup-box">
        <text class="popup-title">异常上报</text>
        <view class="popup-form">
          <text class="label">异常类型</text>
          <picker :range="exceptionOptions" range-key="label" @change="onExceptionChange">
            <view class="picker-value">{{ selectedExceptionLabel || '请选择' }}</view>
          </picker>
          <text class="label" style="margin-top: 20rpx;">备注</text>
          <textarea class="textarea" v-model="abnormalRemark" placeholder="请输入备注（选填）" />
        </view>
        <view class="popup-actions">
          <button class="popup-btn cancel" @click="showAbnormalPopup = false">取消</button>
          <button class="popup-btn confirm" @click="submitAbnormal">确认</button>
        </view>
      </view>
    </uni-popup>
  </view>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getPickupDetail, scanPickup, printPickup, pickupAbnormal, resendPickupSms } from '@/api/pickup'
import { PickupStatus, ExceptionType } from '@/utils/constants'

const orderNo = ref('')
const detail = ref(null)
const showAbnormalPopup = ref(false)
const abnormalRemark = ref('')
const selectedException = ref(0)
const abnormalPopup = ref(null)

const exceptionOptions = [
  { value: 1, label: '拒收' },
  { value: 2, label: '地址错误' },
  { value: 3, label: '联系不上' },
  { value: 4, label: '其他' }
]

const selectedExceptionLabel = computed(() => {
  const opt = exceptionOptions.find(o => o.value === selectedException.value)
  return opt ? opt.label : ''
})

function pickupStatusText(status) {
  return PickupStatus[status] || '未知'
}

function exceptionText(type) {
  return ExceptionType[type] || '未知'
}

function callPhone(phone) {
  if (phone) {
    uni.makePhoneCall({ phoneNumber: phone })
  }
}

function loadDetail() {
  getPickupDetail({ orderNo: orderNo.value })
    .then((resp) => {
      detail.value = resp
    })
    .catch(() => {})
}

function handleScan() {
  scanPickup({
    orderNo: orderNo.value,
    actualWeight: detail.value?.itemWeight || 0
  })
    .then((resp) => {
      uni.showToast({ title: '揽收成功，运单号: ' + resp.trackingNo, icon: 'none', duration: 3000 })
      loadDetail()
    })
    .catch(() => {})
}

function handlePrint() {
  printPickup({ orderNo: orderNo.value })
    .then((resp) => {
      uni.showModal({
        title: '面单信息',
        content: `运单号: ${resp.trackingNo}\n寄件人: ${resp.senderName}\n收件人: ${resp.receiverName}\n物品: ${resp.itemName}\n重量: ${resp.actualWeight}kg`,
        showCancel: false
      })
    })
    .catch(() => {})
}

function onExceptionChange(e) {
  selectedException.value = exceptionOptions[e.detail.value].value
}

function submitAbnormal() {
  if (!selectedException.value) {
    uni.showToast({ title: '请选择异常类型', icon: 'none' })
    return
  }
  pickupAbnormal({
    orderNo: orderNo.value,
    exceptionType: selectedException.value,
    remark: abnormalRemark.value
  })
    .then((resp) => {
      uni.showToast({ title: '上报成功', icon: 'success' })
      showAbnormalPopup.value = false
      abnormalRemark.value = ''
      selectedException.value = 0
      loadDetail()
    })
    .catch(() => {})
}

function handleResendSms() {
  if (!detail.value) return
  resendPickupSms({
    orderNo: orderNo.value,
    phone: detail.value.senderPhone
  })
    .then((resp) => {
      uni.showToast({ title: '取件码已发送: ' + resp.pickupCode, icon: 'none', duration: 3000 })
    })
    .catch(() => {})
}

watch(showAbnormalPopup, (val) => {
  if (val && abnormalPopup.value) {
    abnormalPopup.value.open()
  } else if (!val && abnormalPopup.value) {
    abnormalPopup.value.close()
  }
})

onLoad((options) => {
  orderNo.value = options.orderNo
  loadDetail()
})
</script>

<style scoped>
.detail-page {
  background: #f5f5f5;
  min-height: 100vh;
}
.status-header {
  padding: 30rpx;
  text-align: center;
}
.status-1 { background: #FFF3E8; }
.status-2 { background: #E8F8EE; }
.status-3 { background: #FDE8E8; }
.status-text {
  font-size: 36rpx;
  font-weight: 600;
}
.status-1 .status-text { color: #FF9900; }
.status-2 .status-text { color: #07C160; }
.status-3 .status-text { color: #EE0A24; }
.exception-text {
  font-size: 24rpx;
  color: #EE0A24;
  margin-top: 8rpx;
  display: block;
}
.info-card {
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
  padding: 24rpx;
}
.exception-card {
  border: 2rpx solid #EE0A24;
}
.card-title {
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 16rpx;
  display: block;
}
.info-row {
  display: flex;
  margin-bottom: 12rpx;
  align-items: flex-start;
}
.label {
  font-size: 26rpx;
  color: #999;
  width: 140rpx;
  flex-shrink: 0;
}
.value {
  font-size: 26rpx;
  color: #333;
  flex: 1;
  word-break: break-all;
}
.value.selectable {
  user-select: all;
}
.value.highlight {
  color: #FF6600;
  font-weight: 600;
  font-size: 30rpx;
}
.value.link {
  color: #1989FA;
}
.value.danger {
  color: #EE0A24;
}
.actions {
  padding: 30rpx 20rpx;
}
.action-btn {
  width: 100%;
  height: 88rpx;
  line-height: 88rpx;
  border-radius: 44rpx;
  font-size: 30rpx;
  margin-bottom: 20rpx;
  border: none;
}
.action-btn.primary {
  background: #FF6600;
  color: #fff;
}
.action-btn.outline {
  background: #fff;
  color: #FF6600;
  border: 2rpx solid #FF6600;
}
.loading-box {
  text-align: center;
  padding: 100rpx;
  color: #999;
}
.popup-box {
  width: 600rpx;
  background: #fff;
  border-radius: 24rpx;
  padding: 40rpx;
}
.popup-title {
  font-size: 32rpx;
  font-weight: 600;
  text-align: center;
  margin-bottom: 30rpx;
  display: block;
}
.picker-value {
  height: 80rpx;
  line-height: 80rpx;
  border: 2rpx solid #eee;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 28rpx;
  color: #333;
}
.textarea {
  width: 100%;
  height: 160rpx;
  border: 2rpx solid #eee;
  border-radius: 12rpx;
  padding: 16rpx 24rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}
.popup-actions {
  display: flex;
  gap: 20rpx;
  margin-top: 30rpx;
}
.popup-btn {
  flex: 1;
  height: 80rpx;
  line-height: 80rpx;
  border-radius: 40rpx;
  font-size: 28rpx;
  border: none;
}
.popup-btn.cancel {
  background: #f5f5f5;
  color: #666;
}
.popup-btn.confirm {
  background: #FF6600;
  color: #fff;
}
</style>
