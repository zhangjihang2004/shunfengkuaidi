<template>
  <view class="create-page">
    <view class="form-card">
      <text class="card-title">反馈内容</text>
      <textarea class="textarea" v-model="content" placeholder="请详细描述您的问题或建议" maxlength="500" />
      <text class="word-count">{{ content.length }}/500</text>
    </view>

    <view class="form-card">
      <text class="card-title">上传图片（选填，最多5张）</text>
      <view class="image-grid">
        <view v-for="(img, idx) in imageList" :key="idx" class="image-item">
          <image :src="img" class="preview-img" mode="aspectFill" />
          <view class="remove-btn" @click="removeImage(idx)">x</view>
        </view>
        <view v-if="imageList.length < 5" class="add-image" @click="chooseImage">
          <text class="add-icon">+</text>
          <text class="add-text">添加图片</text>
        </view>
      </view>
    </view>

    <button class="submit-btn" :loading="submitting" @click="handleSubmit">提交反馈</button>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { createFeedbackMulti } from '@/api/feedback'

const content = ref('')
const imageList = ref([])
const submitting = ref(false)

function chooseImage() {
  const remain = 5 - imageList.value.length
  uni.chooseImage({
    count: remain,
    sizeType: ['compressed'],
    sourceType: ['album', 'camera'],
    success: (res) => {
      imageList.value = [...imageList.value, ...res.tempFilePaths]
    }
  })
}

function removeImage(idx) {
  imageList.value.splice(idx, 1)
}

function handleSubmit() {
  if (!content.value.trim()) {
    uni.showToast({ title: '请输入反馈内容', icon: 'none' })
    return
  }
  submitting.value = true
  createFeedbackMulti(content.value, imageList.value)
    .then((resp) => {
      uni.showToast({ title: '提交成功', icon: 'success' })
      setTimeout(() => {
        uni.navigateBack()
      }, 1000)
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
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 20rpx;
  display: block;
}
.textarea {
  width: 100%;
  height: 300rpx;
  border: 2rpx solid #eee;
  border-radius: 12rpx;
  padding: 20rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}
.word-count {
  font-size: 22rpx;
  color: #999;
  text-align: right;
  display: block;
  margin-top: 8rpx;
}
.image-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}
.image-item {
  position: relative;
  width: 180rpx;
  height: 180rpx;
}
.preview-img {
  width: 100%;
  height: 100%;
  border-radius: 8rpx;
}
.remove-btn {
  position: absolute;
  top: -12rpx;
  right: -12rpx;
  width: 40rpx;
  height: 40rpx;
  line-height: 40rpx;
  text-align: center;
  background: #EE0A24;
  color: #fff;
  border-radius: 50%;
  font-size: 24rpx;
}
.add-image {
  width: 180rpx;
  height: 180rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border: 2rpx dashed #ddd;
  border-radius: 8rpx;
}
.add-icon {
  font-size: 48rpx;
  color: #999;
}
.add-text {
  font-size: 22rpx;
  color: #999;
  margin-top: 8rpx;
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
