package server

import (
	"context"
	"demo/cabinet-rpc/cabinet"
	"demo/cabinet-rpc/internal/logic"
	"demo/cabinet-rpc/internal/svc"
)

type CabinetServer struct {
	svcCtx *svc.ServiceContext
	cabinet.UnimplementedCabinetServer
}

func NewCabinetServer(svcCtx *svc.ServiceContext) *CabinetServer {
	return &CabinetServer{
		svcCtx: svcCtx,
	}
}

func (s *CabinetServer) CreateCabinet(ctx context.Context, in *cabinet.CreateCabinetReq) (*cabinet.CabinetResp, error) {
	l := logic.NewCreateCabinetLogic(ctx, s.svcCtx)
	return l.CreateCabinet(in)
}

func (s *CabinetServer) GetCabinet(ctx context.Context, in *cabinet.GetCabinetReq) (*cabinet.CabinetResp, error) {
	l := logic.NewGetCabinetLogic(ctx, s.svcCtx)
	return l.GetCabinet(in)
}

func (s *CabinetServer) ListCabinets(ctx context.Context, in *cabinet.ListReq) (*cabinet.ListCabinetsResp, error) {
	l := logic.NewListCabinetsLogic(ctx, s.svcCtx)
	return l.ListCabinets(in)
}

func (s *CabinetServer) AddBoxes(ctx context.Context, in *cabinet.AddBoxesReq) (*cabinet.AddBoxesResp, error) {
	l := logic.NewAddBoxesLogic(ctx, s.svcCtx)
	return l.AddBoxes(in)
}

func (s *CabinetServer) ListFreeBoxes(ctx context.Context, in *cabinet.ListFreeBoxesReq) (*cabinet.ListBoxesResp, error) {
	l := logic.NewListFreeBoxesLogic(ctx, s.svcCtx)
	return l.ListFreeBoxes(in)
}

func (s *CabinetServer) AllocateBox(ctx context.Context, in *cabinet.AllocateReq) (*cabinet.BoxResp, error) {
	l := logic.NewAllocateBoxLogic(ctx, s.svcCtx)
	return l.AllocateBox(in)
}

func (s *CabinetServer) ReleaseBox(ctx context.Context, in *cabinet.ReleaseReq) (*cabinet.Empty, error) {
	l := logic.NewReleaseBoxLogic(ctx, s.svcCtx)
	return l.ReleaseBox(in)
}

func (s *CabinetServer) CabinetStatus(ctx context.Context, in *cabinet.CabinetStatusReq) (*cabinet.CabinetStatusResp, error) {
	l := logic.NewCabinetStatusLogic(ctx, s.svcCtx)
	return l.CabinetStatus(in)
}
