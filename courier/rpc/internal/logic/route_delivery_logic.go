package logic

import (
	"context"
	"errors"
	"math"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/delivery"
	"sfexpress/courier/thirdparty/amap"

	"github.com/zeromicro/go-zero/core/logx"
)

type RouteDeliveryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRouteDeliveryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RouteDeliveryLogic {
	return &RouteDeliveryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

type geoPoint struct {
	orderNo string
	address string
	lng     float64
	lat     float64
}

func (l *RouteDeliveryLogic) RouteDelivery(in *delivery.RouteDeliveryReq) (*delivery.RouteDeliveryResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if len(in.OrderNos) == 0 {
		return nil, errors.New("订单号列表不能为空")
	}

	// 获取所有订单地址并地理编码
	var (
		points   []geoPoint
		skipped  []string
	)
	for _, orderNo := range in.OrderNos {
		o, err := l.svcCtx.OrderModel.FindOneByOrderNo(l.ctx, orderNo)
		if err != nil {
			if errors.Is(err, model.ErrNotFound) {
				l.Infof("订单不存在，已跳过: %s", orderNo)
				skipped = append(skipped, orderNo)
				continue
			}
			l.Errorf("FindOneByOrderNo error: %v", err)
			skipped = append(skipped, orderNo)
			continue
		}
		if o.DeliverCourierId != in.CourierId {
			l.Infof("订单不属于当前快递员，已跳过: %s", orderNo)
			skipped = append(skipped, orderNo)
			continue
		}

		geo, err := l.svcCtx.AmapClient.Geocode(o.ReceiverAddress)
		if err != nil {
			l.Infof("地址解析失败，已跳过: %s address=%s err=%v", orderNo, o.ReceiverAddress, err)
			skipped = append(skipped, orderNo)
			continue
		}

		points = append(points, geoPoint{
			orderNo: orderNo,
			address: o.ReceiverAddress,
			lng:     geo.Lng,
			lat:     geo.Lat,
		})
	}

	if len(points) == 0 {
		return nil, errors.New("没有有效的配送地址")
	}
	if len(skipped) > 0 {
		l.Infof("以下订单被跳过（共%d个）: %v", len(skipped), skipped)
	}

	// 最近邻算法排序
	ordered := nearestNeighbor(points)

	stops := make([]*delivery.RouteStop, len(ordered))
	for i, p := range ordered {
		stops[i] = &delivery.RouteStop{
			OrderNo:  p.orderNo,
			Address:  p.address,
			Lng:      p.lng,
			Lat:      p.lat,
			Sequence: int64(i + 1),
		}
	}

	// 计算总距离
	var totalDist float64
	for i := 1; i < len(ordered); i++ {
		totalDist += amap.HaversineDistance(ordered[i-1].lng, ordered[i-1].lat, ordered[i].lng, ordered[i].lat)
	}

	return &delivery.RouteDeliveryResp{
		Stops:         stops,
		TotalDistance:  math.Round(totalDist),
	}, nil
}

// nearestNeighbor 最近邻算法
func nearestNeighbor(points []geoPoint) []geoPoint {
	if len(points) <= 1 {
		return points
	}

	visited := make([]bool, len(points))
	result := make([]geoPoint, 0, len(points))

	// 从第一个点开始
	idx := 0
	visited[idx] = true
	result = append(result, points[idx])

	for len(result) < len(points) {
		minDist := math.MaxFloat64
		nextIdx := -1
		for i, p := range points {
			if visited[i] {
				continue
			}
			dist := amap.HaversineDistance(points[idx].lng, points[idx].lat, p.lng, p.lat)
			if dist < minDist {
				minDist = dist
				nextIdx = i
			}
		}
		if nextIdx == -1 {
			break
		}
		visited[nextIdx] = true
		result = append(result, points[nextIdx])
		idx = nextIdx
	}

	return result
}
