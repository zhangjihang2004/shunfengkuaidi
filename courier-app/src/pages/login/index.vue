<template>
  <view class="login-page">
    <view class="header">
      <view class="logo-icon">SF</view>
      <text class="title">快递员登录</text>
    </view>

    <view class="form-card">
      <view class="tabs">
        <view :class="['tab', loginMode === 'password' && 'active']" @click="loginMode = 'password'">密码登录</view>
        <view :class="['tab', loginMode === 'sms' && 'active']" @click="loginMode = 'sms'">验证码登录</view>
      </view>

      <view class="form">
        <view class="input-group">
          <text class="label">手机号</text>
          <input class="input" v-model="phone" type="number" maxlength="11" placeholder="请输入手机号" />
        </view>

        <view v-if="loginMode === 'password'" class="input-group">
          <text class="label">密码</text>
          <input class="input" v-model="password" type="text" :password="true" placeholder="请输入密码" />
        </view>

        <view v-if="loginMode === 'sms'" class="input-group">
          <text class="label">验证码</text>
          <view class="sms-row">
            <input class="input sms-input" v-model="code" type="number" maxlength="6" placeholder="请输入验证码" />
            <button class="sms-btn" :disabled="countdown > 0" @click="handleSendSms">
              {{ countdown > 0 ? countdown + 's' : '发送验证码' }}
            </button>
          </view>
        </view>

        <button class="login-btn" :loading="loading" @click="handleLogin">登 录</button>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { login, sendSmsCode } from '@/api/courier'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const loginMode = ref('password')
const phone = ref('')
const password = ref('')
const code = ref('')
const countdown = ref(0)
const loading = ref(false)

function handleSendSms() {
  if (!phone.value || phone.value.length !== 11) {
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return
  }
  sendSmsCode({ phone: phone.value })
    .then((resp) => {
      uni.showToast({ title: '验证码已发送', icon: 'success' })
      countdown.value = 60
      const timer = setInterval(() => {
        countdown.value--
        if (countdown.value <= 0) clearInterval(timer)
      }, 1000)
    })
    .catch(() => {})
}

function handleLogin() {
  if (!phone.value || phone.value.length !== 11) {
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return
  }
  if (loginMode.value === 'password' && !password.value) {
    uni.showToast({ title: '请输入密码', icon: 'none' })
    return
  }
  if (loginMode.value === 'sms' && !code.value) {
    uni.showToast({ title: '请输入验证码', icon: 'none' })
    return
  }

  loading.value = true
  const params = { phone: phone.value }
  if (loginMode.value === 'password') {
    params.password = password.value
  } else {
    params.code = code.value
  }

  login(params)
    .then((resp) => {
      userStore.setLogin(resp)
      uni.showToast({ title: '登录成功', icon: 'success' })
      setTimeout(() => {
        uni.switchTab({ url: '/pages/home/index' })
      }, 500)
    })
    .catch(() => {})
    .finally(() => {
      loading.value = false
    })
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #FF6600 0%, #FF8533 100%);
  padding: 0 40rpx;
}
.header {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 160rpx;
  margin-bottom: 60rpx;
}
.logo-icon {
  width: 120rpx;
  height: 120rpx;
  line-height: 120rpx;
  text-align: center;
  background: #fff;
  border-radius: 24rpx;
  font-size: 44rpx;
  font-weight: bold;
  color: #FF6600;
  margin-bottom: 20rpx;
}
.title {
  font-size: 36rpx;
  color: #fff;
  font-weight: 600;
}
.form-card {
  background: #fff;
  border-radius: 24rpx;
  padding: 40rpx;
}
.tabs {
  display: flex;
  margin-bottom: 40rpx;
  border-bottom: 2rpx solid #eee;
}
.tab {
  flex: 1;
  text-align: center;
  padding: 20rpx 0;
  font-size: 30rpx;
  color: #999;
  position: relative;
}
.tab.active {
  color: #FF6600;
  font-weight: 600;
}
.tab.active::after {
  content: '';
  position: absolute;
  bottom: -2rpx;
  left: 25%;
  width: 50%;
  height: 4rpx;
  background: #FF6600;
  border-radius: 2rpx;
}
.input-group {
  margin-bottom: 30rpx;
}
.label {
  font-size: 26rpx;
  color: #666;
  margin-bottom: 12rpx;
  display: block;
}
.input {
  width: 100%;
  height: 88rpx;
  border: 2rpx solid #eee;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 30rpx;
  box-sizing: border-box;
}
.sms-row {
  display: flex;
  align-items: center;
  gap: 20rpx;
}
.sms-input {
  flex: 1;
}
.sms-btn {
  min-width: 220rpx;
  height: 88rpx;
  line-height: 88rpx;
  text-align: center;
  background: #FF6600;
  color: #fff;
  font-size: 26rpx;
  border-radius: 12rpx;
  border: none;
  padding: 0 20rpx;
  white-space: nowrap;
}
.sms-btn[disabled] {
  background: #ccc;
}
.login-btn {
  width: 100%;
  height: 92rpx;
  line-height: 92rpx;
  background: #FF6600;
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  border-radius: 46rpx;
  border: none;
  margin-top: 40rpx;
}
</style>
