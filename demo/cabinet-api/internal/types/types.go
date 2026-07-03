package types

type RegisterReq struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Role     int    `json:"role"`
}

type LoginReq struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type LoginResp struct {
	UserId   int64  `json:"userId"`
	Phone    string `json:"phone"`
	Nickname string `json:"nickname"`
	Role     int    `json:"role"`
	Token    string `json:"token"`
}

type BaseResp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

type CreateCabinetReq struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type CabinetInfo struct {
	Id      int64  `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Status  int    `json:"status"`
}

type ListCabinetsResp struct {
	Cabinets []CabinetInfo `json:"cabinets"`
}

type BoxInfo struct {
	Id     int64  `json:"id"`
	BoxNo  string `json:"boxNo"`
	Size   int    `json:"size"`
	Status int    `json:"status"`
}

type AddBoxReq struct {
	BoxNo string `json:"boxNo"`
	Size  int    `json:"size"`
}

type AddBoxesReq struct {
	Boxes []AddBoxReq `json:"boxes"`
}

type ListBoxesResp struct {
	Boxes []BoxInfo `json:"boxes"`
}

type DropoffReq struct {
	TrackingNo string `json:"trackingNo"`
	UserPhone  string `json:"userPhone"`
	CabinetId  int64  `json:"cabinetId"`
	BoxId      int64  `json:"boxId"`
}

type DropoffResp struct {
	PackageId  int64  `json:"packageId"`
	PickupCode string `json:"pickupCode"`
}

type PickupReq struct {
	PickupCode string `json:"pickupCode"`
}

type PickupResp struct {
	Success    bool   `json:"success"`
	TrackingNo string `json:"trackingNo"`
}

type PackageInfo struct {
	Id          int64  `json:"id"`
	TrackingNo  string `json:"trackingNo"`
	UserPhone   string `json:"userPhone"`
	CabinetId   int64  `json:"cabinetId"`
	BoxId       int64  `json:"boxId"`
	PickupCode  string `json:"pickupCode"`
	Status      int    `json:"status"`
	StoredAt    string `json:"storedAt"`
	PickedAt    string `json:"pickedAt"`
}

type ListPackagesResp struct {
	Packages []PackageInfo `json:"packages"`
}

type CabinetStatusResp struct {
	Total    int `json:"total"`
	Free     int `json:"free"`
	Occupied int `json:"occupied"`
}
