package feedback

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/feedbackclient"
)

type FeedbackListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFeedbackListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FeedbackListLogic {
	return &FeedbackListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FeedbackListLogic) FeedbackList(req *types.FeedbackListReq) (*types.FeedbackListResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.FeedbackRpc.ListFeedback(l.ctx, &feedbackclient.ListFeedbackReq{
		CourierId: courierId,
		Page:      req.Page,
		PageSize:  req.PageSize,
	})
	if err != nil {
		l.Errorf("FeedbackRpc.ListFeedback error: %v", err)
		return nil, err
	}

	items := make([]types.FeedbackItem, 0, len(resp.Items))
	for _, item := range resp.Items {
		items = append(items, types.FeedbackItem{
			Id:        item.Id,
			Content:   item.Content,
			Images:    item.Images,
			Status:    item.Status,
			Reply:     item.Reply,
			CreatedAt: item.CreatedAt,
		})
	}

	return &types.FeedbackListResp{
		Items: items,
		Total: resp.Total,
	}, nil
}
