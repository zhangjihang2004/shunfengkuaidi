<template>
  <view class="detail-page">
    <view v-if="detail" class="content">
      <!-- 状态头部 -->
      <view :class="['status-header', 'status-' + detail.deliverStatus]">
        <text class="status-text">{{ deliverStatusText(detail.deliverStatus) }}</text>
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
          <text class="label">重量</text>
          <text class="value">{{ detail.itemWeight }}kg</text>
        </view>
      </view>

      <!-- 投柜信息 -->
      <view v-if="detail.deliverStatus === 4" class="info-card">
        <text class="card-title">智能柜信息</text>
        <view class="info-row">
          <text class="label">柜号</text>
          <text class="value">{{ detail.cabinetId }}</text>
        </view>
        <view class="info-row">
          <text class="label">格口</text>
          <text class="value">{{ detail.cabinetSlotId }}</text>
        </view>
      </view>

      <!-- 妥投信息 -->
      <view v-if="detail.deliverStatus === 3" class="info-card">
        <text class="card-title">妥投信息</text>
        <view class="info-row">
          <text class="label">签收人</text>
          <text class="value">{{ detail.recipientName }}</text>
        </view>
        <view v-if="detail.deliveredAt" class="info-row">
          <text class="label">签收时间</text>
          <text class="value">{{ formatTime(detail.deliveredAt) }}</text>
        </view>
      </view>

      <!-- 异常信息 -->
      <view v-if="detail.deliverStatus === 5" class="info-card exception-card">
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

      <!-- 物流轨迹 -->
      <view v-if="detail.trackings && detail.trackings.length > 0" class="info-card">
        <text class="card-title">物流轨迹</text>
        <view class="timeline">
          <view v-for="(event, idx) in detail.trackings" :key="event.id" class="timeline-item">
            <view :class="['dot', idx === 0 && 'active']"></view>
            <view v-if="idx < detail.trackings.length - 1" class="line"></view>
            <view class="event-content">
              <text class="event-desc">{{ event.description }}</text>
              <view class="event-meta">
                <text class="event-operator">{{ event.operator }}</text>
                <text class="event-time">{{ formatTime(event.createdAt) }}</text>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- 操作按钮 -->
      <view class="actions">
        <!-- 待派送状态 -->
        <template v-if="detail.deliverStatus === 1">
          <button class="action-btn primary" @click="handleScanOut">扫码出库</button>
        </template>

        <!-- 派送中状态 -->
        <template v-if="detail.deliverStatus === 2">
          <button class="action-btn primary" @click="showCompletePopup = true">完成派送</button>
          <button class="action-btn outline" @click="showCabinetPopup = true">存智能柜</button>
          <button class="action-btn outline" @click="showAbnormalPopup = true">异常上报</button>
          <button class="action-btn outline" @click="handleSendSms">派件通知短信</button>
        </template>

        <!-- 所有状态都可查路线 -->
        <button class="action-btn outline" @click="handleRoute">配送路线</button>
      </view>
    </view>

    <view v-else class="loading-box">
      <text>加载中...</text>
    </view>

    <!-- 完成派送弹窗 -->
    <uni-popup ref="completePopupRef" type="center" :is-mask-click="false">
      <view v-if="showCompletePopup" class="popup-box">
        <text class="popup-title">完成派送</text>
        <view class="popup-form">
          <text class="label">签收人姓名</text>
          <input class="input" v-model="recipientName" placeholder="请输入签收人姓名" />
        </view>
        <view class="popup-actions">
          <button class="popup-btn cancel" @click="showCompletePopup = false">取消</button>
          <button class="popup-btn confirm" @click="submitComplete">确认</button>
        </view>
      </view>
    </uni-popup>

    <!-- 存智能柜弹窗 -->
    <uni-popup ref="cabinetPopupRef" type="center" :is-mask-click="false">
      <view v-if="showCabinetPopup" class="popup-box">
        <text class="popup-title">存入智能柜</text>
        <view class="popup-form">
          <text class="label">柜号</text>
          <input class="input" v-model="cabinetForm.cabinetId" placeholder="请输入柜号" />
          <text class="label" style="margin-top: 20rpx;">格口号</text>
          <input class="input" v-model="cabinetForm.slotId" placeholder="请输入格口号" />
          <text class="label" style="margin-top: 20rpx;">取件码</text>
          <input class="input" v-model="cabinetForm.pickupCode" placeholder="请输入取件码" />
        </view>
        <view class="popup-actions">
          <button class="popup-btn cancel" @click="showCabinetPopup = false">取消</button>
          <button class="popup-btn confirm" @click="submitCabinet">确认</button>
        </view>
      </view>
    </uni-popup>

    <!-- 异常上报弹窗 -->
    <uni-popup ref="abnormalPopupRef" type="center" :is-mask-click="false">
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
import { getDeliveryDetail, scanDelivery, completeDelivery, cabinetDelivery, deliveryAbnormal, sendDeliverySms, getDeliveryRoute } from '@/api/delivery'
import { DeliverStatus, ExceptionType } from '@/utils/constants'

const orderNo = ref('')
const detail = ref(null)

// 完成派送
const showCompletePopup = ref(false)
const recipientName = ref('')
const completePopupRef = ref(null)

// 存智能柜
const showCabinetPopup = ref(false)
const cabinetForm = ref({ cabinetId: '', slotId: '', pickupCode: '' })
const cabinetPopupRef = ref(null)

// 异常上报
const showAbnormalPopup = ref(false)
const abnormalRemark = ref('')
const selectedException = ref(0)
const abnormalPopupRef = ref(null)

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

function deliverStatusText(status) {
  return DeliverStatus[status] || '未知'
}

function exceptionText(type) {
  return ExceptionType[type] || '未知'
}

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts * 1000)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

function callPhone(phone) {
  if (phone) {
    uni.makePhoneCall({ phoneNumber: phone })
  }
}

function loadDetail() {
  getDeliveryDetail({ orderNo: orderNo.value })
    .then((resp) => {
      detail.value = resp
    })
    .catch(() => {})
}

function handleScanOut() {
  scanDelivery({ orderNo: orderNo.value })
    .then((resp) => {
      uni.showToast({ title: '出库成功', icon: 'success' })
      loadDetail()
    })
    .catch(() => {})
}

function submitComplete() {
  if (!recipientName.value) {
    uni.showToast({ title: '请输入签收人姓名', icon: 'none' })
    return
  }
  completeDelivery({
    orderNo: orderNo.value,
    recipientName: recipientName.value,
    photoUrl: ''
  })
    .then((resp) => {
      uni.showToast({ title: '派送完成', icon: 'success' })
      showCompletePopup.value = false
      recipientName.value = ''
      loadDetail()
    })
    .catch(() => {})
}

function submitCabinet() {
  if (!cabinetForm.value.cabinetId || !cabinetForm.value.slotId || !cabinetForm.value.pickupCode) {
    uni.showToast({ title: '请填写完整信息', icon: 'none' })
    return
  }
  cabinetDelivery({
    orderNo: orderNo.value,
    cabinetId: cabinetForm.value.cabinetId,
    slotId: cabinetForm.value.slotId,
    pickupCode: cabinetForm.value.pickupCode
  })
    .then((resp) => {
      uni.showToast({ title: '存柜成功', icon: 'success' })
      showCabinetPopup.value = false
      cabinetForm.value = { cabinetId: '', slotId: '', pickupCode: '' }
      loadDetail()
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
  deliveryAbnormal({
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

function handleSendSms() {
  if (!detail.value) return
  sendDeliverySms({
    orderNo: orderNo.value,
    phone: detail.value.receiverPhone
  })
    .then((resp) => {
      uni.showToast({ title: '通知短信已发送', icon: 'success' })
    })
    .catch(() => {})
}

function handleRoute() {
  getDeliveryRoute({ orderNos: [orderNo.value] })
    .then((resp) => {
      if (resp.stops && resp.stops.length > 0) {
        const stops = resp.stops.map(s => `${s.sequence}. ${s.address}`).join('\n')
        uni.showModal({
          title: `配送路线（总距离: ${(resp.totalDistance / 1000).toFixed(1)}km）`,
          content: stops,
          showCancel: false
        })
      } else {
        uni.showToast({ title: '暂无路线数据', icon: 'none' })
      }
    })
    .catch(() => {})
}

watch(showCompletePopup, (val) => {
  if (val && completePopupRef.value) completePopupRef.value.open()
  else if (!val && completePopupRef.value) completePopupRef.value.close()
})

watch(showCabinetPopup, (val) => {
  if (val && cabinetPopupRef.value) cabinetPopupRef.value.open()
  else if (!val && cabinetPopupRef.value) cabinetPopupRef.value.close()
})

watch(showAbnormalPopup, (val) => {
  if (val && abnormalPopupRef.value) abnormalPopupRef.value.open()
  else if (!val && abnormalPopupRef.value) abnormalPopupRef.value.close()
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
  padding-bottom: 40rpx;
}
.status-header {
  padding: 30rpx;
  text-align: center;
}
.status-1 { background: #FFF3E8; }
.status-2 { background: #E8F0FE; }
.status-3 { background: #E8F8EE; }
.status-4 { background: #E8F8EE; }
.status-5 { background: #FDE8E8; }
.status-text {
  font-size: 36rpx;
  font-weight: 600;
}
.status-1 .status-text { color: #FF9900; }
.status-2 .status-text { color: #1989FA; }
.status-3 .status-text { color: #07C160; }
.status-4 .status-text { color: #07C160; }
.status-5 .status-text { color: #EE0A24; }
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
.value.selectable { user-select: all; }
.value.link { color: #1989FA; }
.value.danger { color: #EE0A24; }

/* 物流轨迹 */
.timeline {
  padding-left: 16rpx;
}
.timeline-item {
  display: flex;
  position: relative;
  padding-bottom: 24rpx;
}
.timeline-item:last-child {
  padding-bottom: 0;
}
.dot {
  width: 16rpx;
  height: 16rpx;
  border-radius: 50%;
  background: #ddd;
  margin-right: 20rpx;
  margin-top: 6rpx;
  flex-shrink: 0;
  z-index: 1;
}
.dot.active {
  background: #FF6600;
  width: 20rpx;
  height: 20rpx;
}
.line {
  position: absolute;
  left: 7rpx;
  top: 22rpx;
  width: 2rpx;
  height: calc(100% - 16rpx);
  background: #eee;
}
.event-content {
  flex: 1;
}
.event-desc {
  font-size: 26rpx;
  color: #333;
  display: block;
}
.event-meta {
  display: flex;
  gap: 20rpx;
  margin-top: 6rpx;
}
.event-operator {
  font-size: 22rpx;
  color: #999;
}
.event-time {
  font-size: 22rpx;
  color: #999;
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
.input {
  width: 100%;
  height: 80rpx;
  border: 2rpx solid #eee;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 28rpx;
  box-sizing: border-box;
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
