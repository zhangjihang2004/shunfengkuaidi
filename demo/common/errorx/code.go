package errorx

const (
	CodeSuccess         = 0
	CodeParamError      = 40001
	CodeInternalError   = 50000

	CodePhoneRegistered = 10001
	CodePasswordWrong   = 10002
	CodeTokenInvalid    = 10003
	CodeNoPermission    = 10004

	CodeCabinetNotExist = 20001
	CodeBoxOccupied     = 20002
	CodeNoFreeBox       = 20003

	CodePickupCodeInvalid = 30001
	CodePackagePicked     = 30002
	CodeTrackingNoExist   = 30003
)

var msgMap = map[int]string{
	CodeSuccess:         "success",
	CodeParamError:      "param error",
	CodeInternalError:   "internal error",
	CodePhoneRegistered: "phone already registered",
	CodePasswordWrong:   "password wrong",
	CodeTokenInvalid:    "token invalid",
	CodeNoPermission:    "no permission",
	CodeCabinetNotExist: "cabinet not exist",
	CodeBoxOccupied:     "box occupied",
	CodeNoFreeBox:       "no free box",
	CodePickupCodeInvalid: "pickup code invalid",
	CodePackagePicked:     "package already picked",
	CodeTrackingNoExist:   "tracking no already exist",
}

func Msg(code int) string {
	if m, ok := msgMap[code]; ok {
		return m
	}
	return "unknown error"
}
