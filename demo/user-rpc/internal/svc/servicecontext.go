package svc

import (
	"demo/model"
	"demo/user-rpc/internal/config"
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
)

type ServiceContext struct {
	Config    config.Config
	UserModel *model.UserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := sql.Open("mysql", c.DataSource)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:    c,
		UserModel: model.NewUserModel(db),
	}
}
