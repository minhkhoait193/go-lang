package app

import (
	V1handler "user-management-api/internal/handler/V1"
	"user-management-api/internal/repository"
	"user-management-api/internal/routes"
	V1routes "user-management-api/internal/routes/V1"
	V1service "user-management-api/internal/service/V1"
)

type UserModule struct {
	routes routes.AllRoutes
}

func NewUserModule() *UserModule {
	userRepository := repository.NewSQLUserRepository()
	userService := V1service.NewUserService(userRepository)
	userHandler := V1handler.NewUserHandler(userService)
	userRoutes := V1routes.NewUserRoutes(userHandler)

	return &UserModule{
		routes: userRoutes,
	}
}
func (m *UserModule) Routes() routes.AllRoutes {
	return m.routes
}
