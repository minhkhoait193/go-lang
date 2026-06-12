package repository

type UserRepository interface {
	Findall()
	FindallByUUID()
	Create()
	Update()
	Delete()
	FindByEmail()
}
