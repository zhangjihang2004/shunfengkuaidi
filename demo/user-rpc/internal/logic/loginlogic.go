package logic

import (
	"context"
	"demo/common/errorx"
	"demo/common/jwt"
	"demo/user-rpc/internal/svc"
	"demo/user-rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginReq) (*user.LoginResp, error) {
	u, err := l.svcCtx.UserModel.FindOneByPhone(in.Phone)
	if err != nil {
		return nil, errorx.CodePasswordWrong
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password))
	if err != nil {
		return nil, errorx.CodePasswordWrong
	}

	token, err := jwt.GenerateToken(u.Id, u.Phone, u.Role)
	if err != nil {
		return nil, err
	}

	return &user.LoginResp{
		UserId:   u.Id,
		Phone:    u.Phone,
		Nickname: u.Nickname,
		Role:     int32(u.Role),
		Token:    token,
	}, nil
}
