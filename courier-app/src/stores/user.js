import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: '',
    expireAt: 0,
    courierInfo: {
      courierId: 0,
      name: '',
      phone: '',
      avatar: '',
      outlet: '',
      outletId: 0,
      onlineStatus: 0,
      role: 0
    }
  }),
  getters: {
    isLoggedIn: (state) => !!state.token,
    isOnline: (state) => state.courierInfo.onlineStatus === 1
  },
  actions: {
    setLogin(resp) {
      this.token = resp.token
      this.expireAt = resp.expireAt
      this.courierInfo = resp.courierInfo
      uni.setStorageSync('token', resp.token)
      uni.setStorageSync('expireAt', resp.expireAt)
      uni.setStorageSync('courierInfo', JSON.stringify(resp.courierInfo))
    },
    loadFromStorage() {
      const token = uni.getStorageSync('token')
      const expireAt = uni.getStorageSync('expireAt')
      const courierInfoStr = uni.getStorageSync('courierInfo')
      if (token && expireAt) {
        this.token = token
        this.expireAt = expireAt
        if (courierInfoStr) {
          try {
            this.courierInfo = JSON.parse(courierInfoStr)
          } catch (e) {}
        }
      }
    },
    logout() {
      this.token = ''
      this.expireAt = 0
      this.courierInfo = {
        courierId: 0,
        name: '',
        phone: '',
        avatar: '',
        outlet: '',
        outletId: 0,
        onlineStatus: 0,
        role: 0
      }
      uni.removeStorageSync('token')
      uni.removeStorageSync('expireAt')
      uni.removeStorageSync('courierInfo')
    }
  }
})
