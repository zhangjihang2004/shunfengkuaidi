<template>
  <view class="create-page">
    <view class="form-card">
      <text class="card-title">寄件人信息</text>
      <view class="input-group">
        <text class="label">姓名</text>
        <input class="input" v-model="form.senderName" placeholder="寄件人姓名" />
      </view>
      <view class="input-group">
        <text class="label">电话</text>
        <input class="input" v-model="form.senderPhone" type="number" maxlength="11" placeholder="寄件人电话" />
      </view>
      <view class="input-group">
        <text class="label">地址</text>
        <input class="input" v-model="form.senderAddress" placeholder="寄件人地址" />
      </view>
    </view>

    <view class="form-card">
      <text class="card-title">收件人信息</text>
      <view class="input-group">
        <text class="label">姓名</text>
        <input class="input" v-model="form.receiverName" placeholder="收件人姓名" />
      </view>
      <view class="input-group">
        <text class="label">电话</text>
        <input class="input" v-model="form.receiverPhone" type="number" maxlength="11" placeholder="收件人电话" />
      </view>
      <view class="input-group">
        <text class="label">地址</text>
        <input class="input" v-model="form.receiverAddress" placeholder="收件人地址" />
      </view>
    </view>

    <view class="form-card">
      <text class="card-title">物品信息</text>
      <view class="input-group">
        <text class="label">物品名称</text>
        <input class="input" v-model="form.itemName" placeholder="物品名称" />
      </view>
      <view class="input-group">
        <text class="label">重量(kg)</text>
        <input class="input" v-model="form.itemWeight" type="digit" placeholder="物品重量" />
      </view>
    </view>

    <button class="submit-btn" :loading="submitting" @click="handleSubmit">创建揽收单</button>
  </view>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { createPickup } from '@/api/pickup'

const submitting = ref(false)
const form = reactive({
  senderName: '',
  senderPhone: '',
  senderAddress: '',
  receiverName: '',
  receiverPhone: '',
  receiverAddress: '',
  itemName: '',
  itemWeight: ''
})

function handleSubmit() {
  if (!form.senderName || !form.senderPhone || !form.senderAddress) {
    uni.showToast({ title: '请填写寄件人信息', icon: 'none' })
    return
  }
  if (!form.receiverName || !form.receiverPhone || !form.receiverAddress) {
    uni.showToast({ title: '请填写收件人信息', icon: 'none' })
    return
  }
  if (!form.itemName) {
    uni.showToast({ title: '请填写物品名称', icon: 'none' })
    return
  }

  submitting.value = true
  createPickup({
    senderName: form.senderName,
    senderPhone: form.senderPhone,
    senderAddress: form.senderAddress,
    receiverName: form.receiverName,
    receiverPhone: form.receiverPhone,
    receiverAddress: form.receiverAddress,
    itemName: form.itemName,
    itemWeight: parseFloat(form.itemWeight) || 0
  })
    .then((resp) => {
      uni.showModal({
        title: '创建成功',
        content: `订单号: ${resp.orderNo}\n取件码: ${resp.pickupCode}`,
        showCancel: false,
        confirmText: '确定',
        success: () => {
          uni.navigateBack()
        }
      })
    })
    .catch(() => {})
    .finally(() => {
      submitting.value = false
    })
}
</script>

<style scoped>
.create-page {
  background: #f5f5f5;
  min-height: 100vh;
  padding: 20rpx;
}
.form-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 30rpx;
  margin-bottom: 20rpx;
}
.card-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 20rpx;
  display: block;
}
.input-group {
  margin-bottom: 20rpx;
}
.label {
  font-size: 26rpx;
  color: #666;
  margin-bottom: 10rpx;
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
.submit-btn {
  width: 100%;
  height: 92rpx;
  line-height: 92rpx;
  background: #FF6600;
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  border-radius: 46rpx;
  border: none;
  margin-top: 20rpx;
}
</style>
