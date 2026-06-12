package logic

import (
	"context"
	"errors"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/message"

	"github.com/zeromicro/go-zero/core/logx"
)

type PushMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPushMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PushMessageLogic {
	return &PushMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PushMessageLogic) PushMessage(in *message.PushMessageReq) (*message.PushMessageResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if in.Title == "" {
		return nil, errors.New("标题不能为空")
	}
	if len(in.Title) > 100 {
		return nil, errors.New("标题不能超过100字")
	}
	if len(in.Content) > 1000 {
		return nil, errors.New("内容不能超过1000字")
	}
	if in.MsgType < 1 || in.MsgType > 3 {
		return nil, errors.New("消息类型非法")
	}

	id, err := l.svcCtx.MessageModel.Create(l.ctx, &model.Message{
		CourierId: in.CourierId,
		MsgType:   in.MsgType,
		Title:     in.Title,
		Content:   in.Content,
		OrderNo:   in.OrderNo,
	})
	if err != nil {
		l.Errorf("Create message error: %v", err)
		return nil, errors.New("创建消息失败")
	}

	l.Infof("[mock-push] 推送消息 courierId=%d title=%s", in.CourierId, in.Title)

	return &message.PushMessageResp{Id: id}, nil
}
