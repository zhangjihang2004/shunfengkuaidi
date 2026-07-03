package server

import (
	"context"
	"demo/user-rpc/internal/logic"
	"demo/user-rpc/internal/svc"
	"demo/user-rpc/user"
)

type UserServer struct {
	svcCtx *svc.ServiceContext
	user.UnimplementedUserServer
}

func NewUserServer(svcCtx *svc.ServiceContext) *UserServer {
	return &UserServer{
		svcCtx: svcCtx,
	}
}

func (s *UserServer) Register(ctx context.Context, in *user.RegisterReq) (*user.RegisterResp, error) {
	l := logic.NewRegisterLogic(ctx, s.svcCtx)
	return l.Register(in)
}

func (s *UserServer) Login(ctx context.Context, in *user.LoginReq) (*user.LoginResp, error) {
	l := logic.NewLoginLogic(ctx, s.svcCtx)
	return l.Login(in)
}

func (s *UserServer) ValidateToken(ctx context.Context, in *user.ValidateReq) (*user.UserInfoResp, error) {
	l := logic.NewValidateTokenLogic(ctx, s.svcCtx)
	return l.ValidateToken(in)
}

func (s *UserServer) GetUserByPhone(ctx context.Context, in *user.GetUserByPhoneReq) (*user.UserInfoResp, error) {
	l := logic.NewGetUserByPhoneLogic(ctx, s.svcCtx)
	return l.GetUserByPhone(in)
}
