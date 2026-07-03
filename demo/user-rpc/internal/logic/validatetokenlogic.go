package logic

import (
	"context"
	"demo/common/errorx"
	"demo/common/jwt"
	"demo/user-rpc/internal/svc"
	"demo/user-rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type ValidateTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewValidateTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ValidateTokenLogic {
	return &ValidateTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ValidateTokenLogic) ValidateToken(in *user.ValidateReq) (*user.UserInfoResp, error) {
	claims, err := jwt.ParseToken(in.Token)
	if err != nil {
		return nil, errorx.CodeTokenInvalid
	}

	u, err := l.svcCtx.UserModel.FindOne(claims.UserId)
	if err != nil {
		return nil, errorx.CodeTokenInvalid
	}

	return &user.UserInfoResp{
		UserId:   u.Id,
		Phone:    u.Phone,
		Nickname: u.Nickname,
		Role:     int32(u.Role),
	}, nil
}
