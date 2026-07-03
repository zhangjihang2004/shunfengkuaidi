package logic

import (
	"context"
	"demo/common/errorx"
	"demo/model"
	"demo/user-rpc/internal/svc"
	"demo/user-rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegisterReq) (*user.RegisterResp, error) {
	existUser, _ := l.svcCtx.UserModel.FindOneByPhone(in.Phone)
	if existUser != nil {
		return nil, errorx.CodePhoneRegistered
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &model.User{
		Phone:    in.Phone,
		Password: string(hashedPassword),
		Nickname: in.Nickname,
		Role:     int(in.Role),
	}

	id, err := l.svcCtx.UserModel.Insert(u)
	if err != nil {
		return nil, err
	}

	return &user.RegisterResp{UserId: id}, nil
}
