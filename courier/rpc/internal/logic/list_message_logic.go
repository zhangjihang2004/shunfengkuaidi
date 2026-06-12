package logic

import (
	"context"
	"errors"

	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/message"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMessageLogic {
	return &ListMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListMessageLogic) ListMessage(in *message.ListMessageReq) (*message.ListMessageResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 || in.PageSize > 50 {
		in.PageSize = 10
	}

	msgs, total, err := l.svcCtx.MessageModel.FindListByCourierId(l.ctx, in.CourierId, in.MsgType, in.Page, in.PageSize)
	if err != nil {
		l.Errorf("FindListByCourierId error: %v", err)
		return nil, errors.New("查询消息列表失败")
	}

	unread, _ := l.svcCtx.MessageModel.CountUnread(l.ctx, in.CourierId)

	items := make([]*message.MessageItem, 0, len(msgs))
	for _, m := range msgs {
		items = append(items, &message.MessageItem{
			Id:        m.Id,
			MsgType:   m.MsgType,
			Title:     m.Title,
			Content:   m.Content,
			OrderNo:   m.OrderNo,
			IsRead:    m.IsRead,
			CreatedAt: m.CreatedAt.Unix(),
		})
	}

	return &message.ListMessageResp{
		Messages:    items,
		Total:       total,
		UnreadCount: unread,
	}, nil
}
