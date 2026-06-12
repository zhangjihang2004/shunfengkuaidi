package logic

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/feedback"
)

type CreateFeedbackLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateFeedbackLogic {
	return &CreateFeedbackLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateFeedbackLogic) CreateFeedback(in *feedback.CreateFeedbackReq) (*feedback.CreateFeedbackResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if in.Content == "" {
		return nil, errors.New("反馈内容不能为空")
	}
	if len(in.Content) > 2000 {
		return nil, errors.New("反馈内容不能超过2000字")
	}

	id, err := l.svcCtx.FeedbackModel.Create(l.ctx, &model.Feedback{
		CourierId: in.CourierId,
		Content:   in.Content,
		Images:    in.Images,
		Status:    0,
	})
	if err != nil {
		l.Errorf("Create feedback error: %v", err)
		return nil, errors.New("创建反馈失败")
	}

	return &feedback.CreateFeedbackResp{Id: id}, nil
}
