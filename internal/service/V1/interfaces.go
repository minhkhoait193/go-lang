package V1service

type UserService interface {
	GetUsers(search string, page int, limit int)
	GetUserByUUID(uuid string)
	CreateUser(user string)
	UpdateUser(uuid string)
	DeleteUser(uuid string)
}
