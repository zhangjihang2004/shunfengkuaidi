package svc

import (
	"demo/cabinet-rpc/internal/config"
	"demo/model"
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
)

type ServiceContext struct {
	Config       config.Config
	CabinetModel *model.CabinetModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := sql.Open("mysql", c.DataSource)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:       c,
		CabinetModel: model.NewCabinetModel(db),
	}
}
