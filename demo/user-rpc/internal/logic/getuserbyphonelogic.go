package logic

import (
	"context"
	"demo/user-rpc/internal/svc"
	"demo/user-rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserByPhoneLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserByPhoneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserByPhoneLogic {
	return &GetUserByPhoneLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserByPhoneLogic) GetUserByPhone(in *user.GetUserByPhoneReq) (*user.UserInfoResp, error) {
	u, err := l.svcCtx.UserModel.FindOneByPhone(in.Phone)
	if err != nil {
		return nil, err
	}

	return &user.UserInfoResp{
		UserId:   u.Id,
		Phone:    u.Phone,
		Nickname: u.Nickname,
		Role:     int32(u.Role),
	}, nil
}
