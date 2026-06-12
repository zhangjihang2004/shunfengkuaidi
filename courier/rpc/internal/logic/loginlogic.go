package logic

import (
	"context"
	"errors"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/courier"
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

func (l *LoginLogic) Login(in *courier.LoginReq) (*courier.LoginResp, error) {
	if in.Phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	if in.Password == "" && in.Code == "" {
		return nil, errors.New("密码与验证码至少传一个")
	}

	c, err := l.svcCtx.CourierModel.FindOneByPhone(l.ctx, in.Phone)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("快递员不存在")
		}
		l.Errorf("FindOneByPhone error: %v", err)
		return nil, errors.New("登录失败")
	}
	if c.Status != 1 {
		return nil, errors.New("账号已被禁用")
	}

	if in.Code != "" {
		if err := l.verifyCode(in.Phone, in.Code); err != nil {
			return nil, err
		}
	} else {
		if err := bcrypt.CompareHashAndPassword([]byte(c.Password), []byte(in.Password)); err != nil {
			return nil, errors.New("密码错误")
		}
	}

	go func() {
		if err := l.svcCtx.CourierModel.UpdateLastLoginAt(context.Background(), c.Id); err != nil {
			logx.Errorf("UpdateLastLoginAt failed: %v", err)
		}
	}()

	return &courier.LoginResp{
		CourierInfo: &courier.CourierInfo{
			CourierId:    c.Id,
			Name:         c.Name,
			Phone:        c.Phone,
			Avatar:       c.Avatar,
			Outlet:       c.OutletName,
			OutletId:     c.OutletId,
			OnlineStatus: c.OnlineStatus,
			Role:         c.Role,
		},
	}, nil
}

func (l *LoginLogic) verifyCode(phone, code string) error {
	if l.svcCtx.Redis == nil {
		return nil
	}
	key := fmt.Sprintf("sms:code:courier:%s", phone)
	saved, err := l.svcCtx.Redis.GetCtx(l.ctx, key)
	if err != nil {
		l.Errorf("redis get sms code error: %v", err)
		return errors.New("验证码校验异常")
	}
	if saved == "" {
		return errors.New("验证码已过期")
	}
	if saved != code {
		return errors.New("验证码错误")
	}
	_, _ = l.svcCtx.Redis.DelCtx(l.ctx, key)
	return nil
}
