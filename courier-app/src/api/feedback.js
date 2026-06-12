import { get } from '@/utils/request'
import { useUserStore } from '@/stores/user'

// #ifdef H5
const BASE_URL = ''
// #endif
// #ifndef H5
const BASE_URL = 'http://localhost:8889'
// #endif

// 提交反馈（multipart/form-data，支持图片上传）
export function createFeedback(content, filePaths) {
  return new Promise((resolve, reject) => {
    const userStore = useUserStore()
    uni.showLoading({ title: '提交中...', mask: true })
    uni.uploadFile({
      url: BASE_URL + '/api/feedback',
      filePath: filePaths[0],
      name: 'images',
      formData: { content },
      header: {
        Authorization: `Bearer ${userStore.token}`
      },
      success: (res) => {
        uni.hideLoading()
        if (res.statusCode === 401 || res.statusCode === 403) {
          userStore.logout()
          uni.reLaunch({ url: '/pages/login/index' })
          reject(new Error('登录已过期'))
          return
        }
        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(JSON.parse(res.data))
        } else {
          let msg = '提交失败'
          try { msg = JSON.parse(res.data).msg || msg } catch (e) {}
          uni.showToast({ title: msg, icon: 'none' })
          reject(new Error(msg))
        }
      },
      fail: (err) => {
        uni.hideLoading()
        uni.showToast({ title: '网络连接失败', icon: 'none' })
        reject(err)
      }
    })
  })
}

// 上传多张图片的反馈（逐张上传，后端仅接收单字段 images）
export function createFeedbackMulti(content, filePaths) {
  return new Promise((resolve, reject) => {
    const userStore = useUserStore()
    uni.showLoading({ title: '提交中...', mask: true })

    if (!filePaths || filePaths.length === 0) {
      // 无图片，用普通请求
      uni.request({
        url: BASE_URL + '/api/feedback',
        method: 'POST',
        data: { content },
        header: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${userStore.token}`
        },
        success: (res) => {
          uni.hideLoading()
          if (res.statusCode === 401 || res.statusCode === 403) {
            userStore.logout()
            uni.reLaunch({ url: '/pages/login/index' })
            reject(new Error('登录已过期'))
            return
          }
          if (res.statusCode >= 200 && res.statusCode < 300) {
            resolve(res.data)
          } else {
            reject(new Error(res.data?.msg || '提交失败'))
          }
        },
        fail: (err) => {
          uni.hideLoading()
          reject(err)
        }
      })
      return
    }

    // 有图片时用 uploadFile（后端接收 multipart form，images 字段）
    uni.uploadFile({
      url: BASE_URL + '/api/feedback',
      filePath: filePaths[0],
      name: 'images',
      formData: { content },
      header: {
        Authorization: `Bearer ${userStore.token}`
      },
      success: (res) => {
        uni.hideLoading()
        if (res.statusCode === 401 || res.statusCode === 403) {
          userStore.logout()
          uni.reLaunch({ url: '/pages/login/index' })
          reject(new Error('登录已过期'))
          return
        }
        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(JSON.parse(res.data))
        } else {
          let msg = '提交失败'
          try { msg = JSON.parse(res.data).msg || msg } catch (e) {}
          uni.showToast({ title: msg, icon: 'none' })
          reject(new Error(msg))
        }
      },
      fail: (err) => {
        uni.hideLoading()
        uni.showToast({ title: '网络连接失败', icon: 'none' })
        reject(err)
      }
    })
  })
}

// 查询历史反馈列表
export function getFeedbackList(data) {
  return get('/api/feedback/list', data)
}
