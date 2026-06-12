package logic

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/courier"
)

const (
	smsCodeTTLSec  = 300 // 验证码 5 分钟有效
	smsLimitTTLSec = 60  // 同一手机号 60s 内只能发一次
	smsCodeKeyFmt  = "sms:code:courier:%s"
	smsLimitKeyFmt = "sms:limit:courier:%s"
)

type SendSmsCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendSmsCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendSmsCodeLogic {
	return &SendSmsCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SendSmsCodeLogic) SendSmsCode(in *courier.SendSmsCodeReq) (*courier.SendSmsCodeResp, error) {
	if !phoneRe.MatchString(in.Phone) {
		return nil, errors.New("手机号格式不正确")
	}

	code, err := genCode()
	if err != nil {
		l.Errorf("genCode error: %v", err)
		return nil, errors.New("发送失败")
	}

	if l.svcCtx.Redis != nil {
		// 频控：原子 SET NX EX，60s 内不能重发
		limitKey := fmt.Sprintf(smsLimitKeyFmt, in.Phone)
		ok, err := l.svcCtx.Redis.SetnxExCtx(l.ctx, limitKey, "1", smsLimitTTLSec)
		if err != nil {
			l.Errorf("redis setnx limit error: %v", err)
			return nil, errors.New("发送失败")
		}
		if !ok {
			return nil, errors.New("操作太频繁，请稍后再试")
		}

		codeKey := fmt.Sprintf(smsCodeKeyFmt, in.Phone)
		if err := l.svcCtx.Redis.SetexCtx(l.ctx, codeKey, code, smsCodeTTLSec); err != nil {
			l.Errorf("redis setex code error: %v", err)
			return nil, errors.New("发送失败")
		}
	}

	// TODO: 替换为真实短信通道，确认后删除 mock 日志
	l.Infof("[mock-sms] phone=%s code=%s", in.Phone, code)

	return &courier.SendSmsCodeResp{
		ExpireSec: smsCodeTTLSec,
	}, nil
}

func genCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
