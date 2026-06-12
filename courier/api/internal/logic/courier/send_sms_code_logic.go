package courier

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/courierclient"
)

type SendSmsCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendSmsCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendSmsCodeLogic {
	return &SendSmsCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SendSmsCodeLogic) SendSmsCode(req *types.SendSmsCodeReq) (*types.SendSmsCodeResp, error) {
	if req.Phone == "" {
		return nil, errors.New("手机号不能为空")
	}

	resp, err := l.svcCtx.CourierRpc.SendSmsCode(l.ctx, &courierclient.SendSmsCodeReq{
		Phone: req.Phone,
	})
	if err != nil {
		l.Errorf("CourierRpc.SendSmsCode error: %v", err)
		return nil, err
	}

	return &types.SendSmsCodeResp{
		ExpireSec: resp.ExpireSec,
	}, nil
}
