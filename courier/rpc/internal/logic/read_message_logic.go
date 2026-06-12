package logic

import (
	"context"
	"errors"

	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/message"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReadMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReadMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReadMessageLogic {
	return &ReadMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ReadMessageLogic) ReadMessage(in *message.ReadMessageReq) (*message.ReadMessageResp, error) {
	if in.Id <= 0 {
		return nil, errors.New("消息ID非法")
	}
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}

	if err := l.svcCtx.MessageModel.UpdateRead(l.ctx, in.Id, in.CourierId); err != nil {
		l.Errorf("UpdateRead error: %v", err)
		return nil, errors.New("标记已读失败")
	}

	return &message.ReadMessageResp{Id: in.Id}, nil
}
