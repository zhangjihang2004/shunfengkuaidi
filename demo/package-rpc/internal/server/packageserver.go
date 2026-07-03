package server

import (
	"context"
	"demo/package-rpc/internal/logic"
	"demo/package-rpc/internal/svc"
	"demo/package-rpc/pb"
)

type PackageServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedPackageServer
}

func NewPackageServer(svcCtx *svc.ServiceContext) *PackageServer {
	return &PackageServer{
		svcCtx: svcCtx,
	}
}

func (s *PackageServer) Dropoff(ctx context.Context, in *pb.DropoffReq) (*pb.DropoffResp, error) {
	l := logic.NewDropoffLogic(ctx, s.svcCtx)
	return l.Dropoff(in)
}

func (s *PackageServer) Pickup(ctx context.Context, in *pb.PickupReq) (*pb.PickupResp, error) {
	l := logic.NewPickupLogic(ctx, s.svcCtx)
	return l.Pickup(in)
}

func (s *PackageServer) ListByUser(ctx context.Context, in *pb.ListByUserReq) (*pb.ListResp, error) {
	l := logic.NewListByUserLogic(ctx, s.svcCtx)
	return l.ListByUser(in)
}

func (s *PackageServer) ListByCourier(ctx context.Context, in *pb.ListByCourierReq) (*pb.ListResp, error) {
	l := logic.NewListByCourierLogic(ctx, s.svcCtx)
	return l.ListByCourier(in)
}
