package V1service

import (
	"user-management-api/internal/repository"
)

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) GetUsers(search string, page int, limit int) {

}

func (s *userService) GetUserByUUID(uuid string) {

}

func (s *userService) CreateUser(user string) {

}

func (s *userService) UpdateUser(uuid string) {

}

func (s *userService) DeleteUser(uuid string) {

}

func (s *userService) FindByEmail(email string) {

}
