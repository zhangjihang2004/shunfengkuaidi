package model

// 揽收状态 (pickup_status)
const (
	PickupStatusPending  int64 = 1 // 待取件
	PickupStatusPicked   int64 = 2 // 已揽收
	PickupStatusAbnormal int64 = 3 // 异常
)

// 派送状态 (deliver_status)
const (
	DeliverStatusPending   int64 = 1 // 待派送
	DeliverStatusDelivering int64 = 2 // 派送中
	DeliverStatusDelivered int64 = 3 // 已妥投
	DeliverStatusCabinet   int64 = 4 // 已投柜
	DeliverStatusException int64 = 5 // 异常
)

// 异常类型 (exception_type)
const (
	ExceptionTypeReject     int64 = 1 // 拒收
	ExceptionTypeBadAddress int64 = 2 // 地址错误
	ExceptionTypeNoContact  int64 = 3 // 联系不上
	ExceptionTypeOther      int64 = 4 // 其他
)
