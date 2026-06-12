package model

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
	"time"
)

var (
	mu        sync.Mutex
	sequence  int64
	lastMilli int64
	machineID int64 = 1
)

// GenOrderNo 生成订单号：yyyyMMddHHmmss + 机器ID + 序列号
func GenOrderNo() string {
	mu.Lock()
	defer mu.Unlock()

	now := time.Now()
	milli := now.UnixMilli()
	if milli == lastMilli {
		sequence++
	} else {
		sequence = 0
		lastMilli = milli
	}
	return fmt.Sprintf("%s%02d%04d",
		now.Format("20060102150405"),
		machineID%100,
		sequence%10000,
	)
}

// GenTrackingNo 生成运单号：SF + yyyyMMddHHmmss + 4位随机数
func GenTrackingNo() string {
	n, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		// crypto/rand 极少失败，回退到时间戳
		return fmt.Sprintf("SF%s%04d",
			time.Now().Format("20060102150405"),
			time.Now().UnixNano()%10000,
		)
	}
	return fmt.Sprintf("SF%s%04d",
		time.Now().Format("20060102150405"),
		n.Int64(),
	)
}

// GenPickupCode 生成6位取件码
func GenPickupCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	}
	return fmt.Sprintf("%06d", n.Int64())
}
