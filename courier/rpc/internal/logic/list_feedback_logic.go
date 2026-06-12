package logic

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/feedback"
)

type ListFeedbackLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFeedbackLogic {
	return &ListFeedbackLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListFeedbackLogic) ListFeedback(in *feedback.ListFeedbackReq) (*feedback.ListFeedbackResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}

	page := in.Page
	if page < 1 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 || pageSize > 50 {
		pageSize = 10
	}

	total, err := l.svcCtx.FeedbackModel.CountByCourierId(l.ctx, in.CourierId)
	if err != nil {
		l.Errorf("CountByCourierId error: %v", err)
		return nil, errors.New("查询反馈统计失败")
	}

	items, err := l.svcCtx.FeedbackModel.FindListByCourierId(l.ctx, in.CourierId, page, pageSize)
	if err != nil {
		l.Errorf("FindListByCourierId error: %v", err)
		return nil, errors.New("查询反馈列表失败")
	}

	list := make([]*feedback.FeedbackItem, 0, len(items))
	for _, item := range items {
		list = append(list, &feedback.FeedbackItem{
			Id:        item.Id,
			CourierId: item.CourierId,
			Content:   item.Content,
			Images:    item.Images,
			Status:    item.Status,
			Reply:     item.Reply,
			CreatedAt: item.CreatedAt.Unix(),
		})
	}

	return &feedback.ListFeedbackResp{
		Items: list,
		Total: total,
	}, nil
}
