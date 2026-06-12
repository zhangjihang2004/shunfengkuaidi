<template>
  <view class="scan-btn" @click="handleScan">
    <slot>
      <view class="default-scan">
        <text class="scan-icon">扫</text>
        <text class="scan-text">扫码</text>
      </view>
    </slot>

    <!-- H5 摄像头扫码弹窗 -->
    <!-- #ifdef H5 -->
    <view v-if="showScanner" class="scanner-mask" @click.stop="closeScanner">
      <view class="scanner-modal" @click.stop>
        <view class="scanner-header">
          <text class="scanner-title">扫描二维码</text>
          <text class="scanner-close" @click="closeScanner">✕</text>
        </view>
        <view class="scanner-body">
          <div id="h5-scanner" class="scanner-region"></div>
          <view class="scanner-tip">将二维码对准框内自动扫描</view>
        </view>
      </view>
    </view>
    <!-- #endif -->
  </view>
</template>

<script setup>
import { commonScan } from '@/api/common'

const emit = defineEmits(['scan-result'])

// #ifdef H5
import { ref, nextTick } from 'vue'
import { Html5Qrcode } from 'html5-qrcode'

const showScanner = ref(false)
let scannerInstance = null

async function openScanner() {
  console.log('打开摄像头扫码...')
  showScanner.value = true
  await nextTick()

  try {
    // 检查摄像头权限
    const stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } })
    stream.getTracks().forEach(track => track.stop())
    console.log('摄像头权限获取成功')

    scannerInstance = new Html5Qrcode('h5-scanner')
    await scannerInstance.start(
      { facingMode: 'environment' },
      {
        fps: 10,
        qrbox: { width: 250, height: 250 },
        aspectRatio: 1.0,
        disableFlip: false
      },
      (decodedText) => {
        console.log('扫描到内容:', decodedText)
        handleScanResult(decodedText)
        closeScanner()
      },
      (errorMessage) => {
        // 扫描过程中的错误，忽略即可
      }
    )
    console.log('摄像头启动成功')
  } catch (err) {
    console.error('摄像头启动失败:', err)
    let errorMsg = '无法访问摄像头'
    if (err.name === 'NotAllowedError') {
      errorMsg = '请允许摄像头权限后重试'
    } else if (err.name === 'NotFoundError') {
      errorMsg = '未找到摄像头设备'
    } else if (err.name === 'NotReadableError') {
      errorMsg = '摄像头被其他应用占用'
    }
    uni.showToast({ title: errorMsg, icon: 'none', duration: 3000 })
    closeScanner()
  }
}

async function closeScanner() {
  showScanner.value = false
  if (scannerInstance) {
    try {
      await scannerInstance.stop()
    } catch (e) {}
    scannerInstance = null
  }
}
// #endif

function handleScanResult(content) {
  console.log('扫码内容:', content)
  commonScan({ content })
    .then((resp) => {
      console.log('扫码结果:', resp)
      emit('scan-result', resp)
    })
    .catch((err) => {
      console.error('扫码接口错误:', err)
      uni.showToast({ title: err.message || '扫码失败，请重试', icon: 'none', duration: 2000 })
    })
}

function handleScan() {
  console.log('触发扫码...')
  // #ifdef H5
  openScanner()
  // #endif
  // #ifndef H5
  uni.scanCode({
    onlyFromCamera: true,
    scanType: ['qrCode', 'barCode'],
    success: (res) => {
      console.log('App扫码结果:', res)
      const content = res.result || res.resultStr || ''
      if (content) {
        handleScanResult(content)
      } else {
        uni.showToast({ title: '未识别到内容', icon: 'none' })
      }
    },
    fail: (err) => {
      console.log('扫码取消或失败:', err)
      if (err.errMsg && err.errMsg.indexOf('cancel') === -1) {
        uni.showToast({ title: '扫码失败: ' + err.errMsg, icon: 'none' })
      }
    }
  })
  // #endif
}
</script>

<style scoped>
.scan-btn {
  display: inline-block;
}
.default-scan {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.scan-icon {
  width: 80rpx;
  height: 80rpx;
  line-height: 80rpx;
  text-align: center;
  background: #1989FA;
  color: #fff;
  border-radius: 20rpx;
  font-size: 32rpx;
  font-weight: bold;
}
.scan-text {
  font-size: 22rpx;
  color: #666;
  margin-top: 8rpx;
}

/* H5 扫码弹窗 */
.scanner-mask {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.7);
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
}
.scanner-modal {
  width: 90%;
  max-width: 400px;
  background: #fff;
  border-radius: 16px;
  overflow: hidden;
}
.scanner-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  border-bottom: 1px solid #eee;
}
.scanner-title {
  font-size: 16px;
  font-weight: 600;
}
.scanner-close {
  font-size: 20px;
  color: #999;
  cursor: pointer;
}
.scanner-body {
  padding: 16px;
}
.scanner-region {
  width: 100%;
  min-height: 280px;
  background: #000;
  border-radius: 8px;
  overflow: hidden;
}
.scanner-tip {
  text-align: center;
  font-size: 13px;
  color: #999;
  margin-top: 12px;
}
</style>
