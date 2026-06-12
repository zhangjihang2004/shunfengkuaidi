package feedback

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/feedbackclient"
	"sfexpress/courier/thirdparty/qiniu"
)

const (
	maxFeedbackFiles = 5
	maxFileSize      = 5 << 20 // 5MB
)

var allowedImageTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
}

type FeedbackCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFeedbackCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FeedbackCreateLogic {
	return &FeedbackCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FeedbackCreateLogic) FeedbackCreate(r *http.Request) (*types.FeedbackCreateResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	// 解析 multipart form（32MB 限制）
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		l.Errorf("ParseMultipartForm error: %v", err)
		return nil, fmt.Errorf("解析表单失败: %w", err)
	}

	content := r.FormValue("content")
	if content == "" {
		return nil, errors.New("反馈内容不能为空")
	}

	// 上传图片到七牛云
	var imageUrls []string
	files := r.MultipartForm.File["images"]
	if len(files) > maxFeedbackFiles {
		return nil, fmt.Errorf("最多上传%d张图片", maxFeedbackFiles)
	}
	l.Infof("feedback create: content=%s, fileCount=%d", content, len(files))
	for _, fileHeader := range files {
		if fileHeader.Size > maxFileSize {
			return nil, errors.New("单张图片不能超过5MB")
		}

		ext := path.Ext(fileHeader.Filename)
		if ext == "" {
			ext = ".jpg"
		}
		key := qiniu.GenerateKey("feedback", ext)

		f, err := fileHeader.Open()
		if err != nil {
			return nil, fmt.Errorf("打开上传文件失败: %w", err)
		}

		// 读取前512字节检测MIME类型
		buf := make([]byte, 512)
		n, _ := io.ReadFull(f, buf)
		buf = buf[:n]
		ct := http.DetectContentType(buf)
		if !allowedImageTypes[strings.TrimSpace(ct)] {
			f.Close()
			return nil, errors.New("仅支持 jpeg/png/gif/webp 格式图片")
		}

		// 重置读取位置，用 LimitReader 限制总读取量
		f.Close()
		f, err = fileHeader.Open()
		if err != nil {
			return nil, fmt.Errorf("打开上传文件失败: %w", err)
		}
		data, err := io.ReadAll(io.LimitReader(f, maxFileSize))
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("读取上传文件失败: %w", err)
		}

		url, err := l.svcCtx.QiniuCli.Upload(data, key)
		if err != nil {
			l.Errorf("Qiniu upload error: %v", err)
			return nil, fmt.Errorf("图片上传失败: %w", err)
		}
		imageUrls = append(imageUrls, url)
	}

	imagesJSON := ""
	if len(imageUrls) > 0 {
		b, _ := json.Marshal(imageUrls)
		imagesJSON = string(b)
	}

	resp, err := l.svcCtx.FeedbackRpc.CreateFeedback(l.ctx, &feedbackclient.CreateFeedbackReq{
		CourierId: courierId,
		Content:   content,
		Images:    imagesJSON,
	})
	if err != nil {
		l.Errorf("FeedbackRpc.CreateFeedback error: %v", err)
		return nil, err
	}

	return &types.FeedbackCreateResp{Id: resp.Id}, nil
}
