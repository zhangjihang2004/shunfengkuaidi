package courier

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/courierclient"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (*types.LoginResp, error) {
	if req.Phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	if req.Password == "" && req.Code == "" {
		return nil, errors.New("密码或验证码至少填一个")
	}

	resp, err := l.svcCtx.CourierRpc.Login(l.ctx, &courierclient.LoginReq{
		Phone:    req.Phone,
		Password: req.Password,
		Code:     req.Code,
	})
	if err != nil {
		l.Errorf("CourierRpc.Login error: %v", err)
		return nil, err
	}

	ci := resp.CourierInfo
	if ci == nil {
		return nil, errors.New("RPC 返回空")
	}
	token, expireAt, err := GenJwtToken(
		l.svcCtx.Config.Auth.AccessSecret,
		ci.CourierId, ci.Role, ci.OutletId, ci.Name,
		l.svcCtx.Config.Auth.AccessExpire,
	)
	if err != nil {
		l.Errorf("GenJwtToken error: %v", err)
		return nil, errors.New("签发 token 失败")
	}

	return &types.LoginResp{
		Token:    token,
		ExpireAt: expireAt,
		CourierInfo: types.CourierInfo{
			CourierId:    ci.CourierId,
			Name:         ci.Name,
			Phone:        ci.Phone,
			Avatar:       ci.Avatar,
			Outlet:       ci.Outlet,
			OutletId:     ci.OutletId,
			OnlineStatus: ci.OnlineStatus,
			Role:         ci.Role,
		},
	}, nil
}
