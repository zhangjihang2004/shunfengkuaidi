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

type MessageListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMessageListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MessageListLogic {
	return &MessageListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MessageListLogic) MessageList(req *types.MessageListReq) (*types.MessageListResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.MessageRpc.ListMessage(l.ctx, &messageclient.ListMessageReq{
		CourierId: courierId,
		MsgType:   req.MsgType,
		Page:      req.Page,
		PageSize:  req.PageSize,
	})
	if err != nil {
		l.Errorf("MessageRpc.ListMessage error: %v", err)
		return nil, err
	}

	items := make([]types.MessageItem, 0, len(resp.Messages))
	for _, m := range resp.Messages {
		items = append(items, types.MessageItem{
			Id:        m.Id,
			MsgType:   m.MsgType,
			Title:     m.Title,
			Content:   m.Content,
			OrderNo:   m.OrderNo,
			IsRead:    m.IsRead,
			CreatedAt: m.CreatedAt,
		})
	}

	return &types.MessageListResp{
		Messages:    items,
		Total:       resp.Total,
		UnreadCount: resp.UnreadCount,
	}, nil
}
