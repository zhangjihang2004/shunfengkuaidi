package message

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/messageclient"
)

type MessagePushLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMessagePushLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MessagePushLogic {
	return &MessagePushLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MessagePushLogic) MessagePush(req *types.MessagePushReq) (*types.MessagePushResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.MessageRpc.PushMessage(l.ctx, &messageclient.PushMessageReq{
		CourierId: courierId,
		MsgType:   req.MsgType,
		Title:     req.Title,
		Content:   req.Content,
		OrderNo:   req.OrderNo,
	})
	if err != nil {
		l.Errorf("MessageRpc.PushMessage error: %v", err)
		return nil, err
	}

	return &types.MessagePushResp{
		Id: resp.Id,
	}, nil
}
