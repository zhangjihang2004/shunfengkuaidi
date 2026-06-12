<template>
  <view class="init-page">
    <view class="logo-area">
      <view class="logo-icon">SF</view>
      <text class="app-name">顺丰快递员</text>
    </view>
    <view class="status-area">
      <text class="status-text">{{ statusText }}</text>
      <button v-if="showRetry" class="retry-btn" @click="doHealthCheck">重试</button>
    </view>
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { checkHealth } from '@/api/health'
import { useUserStore } from '@/stores/user'

const statusText = ref('正在检测服务...')
const showRetry = ref(false)
const userStore = useUserStore()

function doHealthCheck() {
  showRetry.value = false
  statusText.value = '正在检测服务...'
  checkHealth()
    .then(() => {
      if (userStore.isLoggedIn) {
        uni.switchTab({ url: '/pages/home/index' })
      } else {
        uni.redirectTo({ url: '/pages/login/index' })
      }
    })
    .catch(() => {
      statusText.value = '服务连接失败，请检查网络或稍后重试'
      showRetry.value = true
    })
}

onMounted(() => {
  doHealthCheck()
})
</script>

<style scoped>
.init-page {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  background: linear-gradient(135deg, #FF6600 0%, #FF8533 100%);
}
.logo-area {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 80rpx;
}
.logo-icon {
  width: 160rpx;
  height: 160rpx;
  line-height: 160rpx;
  text-align: center;
  background: #fff;
  border-radius: 32rpx;
  font-size: 56rpx;
  font-weight: bold;
  color: #FF6600;
  margin-bottom: 24rpx;
}
.app-name {
  font-size: 40rpx;
  color: #fff;
  font-weight: 600;
}
.status-area {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.status-text {
  font-size: 28rpx;
  color: rgba(255,255,255,0.85);
  margin-bottom: 30rpx;
}
.retry-btn {
  background: #fff;
  color: #FF6600;
  font-size: 30rpx;
  padding: 16rpx 60rpx;
  border-radius: 44rpx;
  border: none;
}
</style>
