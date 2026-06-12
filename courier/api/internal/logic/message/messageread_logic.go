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

type MessageReadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMessageReadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MessageReadLogic {
	return &MessageReadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MessageReadLogic) MessageRead(req *types.MessageReadReq) (*types.MessageReadResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.MessageRpc.ReadMessage(l.ctx, &messageclient.ReadMessageReq{
		Id:        req.Id,
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("MessageRpc.ReadMessage error: %v", err)
		return nil, err
	}

	return &types.MessageReadResp{
		Id: resp.Id,
	}, nil
}
