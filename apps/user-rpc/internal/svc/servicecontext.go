package svc

import (
	"user-rpc/internal/config"
	"user-rpc/internal/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config

	UsersModel      model.UsersModel
	RolesModel     model.RolesModel
	UserRolesModel model.UserRolesModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)

	return &ServiceContext{
		Config: c,

		UsersModel:      model.NewUsersModel(conn),
		RolesModel:     model.NewRolesModel(conn),
		UserRolesModel: model.NewUserRolesModel(conn),
	}
}