package V1dto

type UserDTO struct {
	UUID   string `json:"uuid"`
	Name   string `json:"name" binding:"required"`
	Email  string `json:"email" binding:"required"`
	Age    int    `json:"age" binding:"required,gt=18"`
	Status string `json:"status" binding:"required,oneof=1 2"`
	Level  string `json:"level" binding:"required,oneof=1 2"`
}
type CreateUserInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email,email_advanced"`
	Age      int    `json:"age" binding:"required,gt=18"`
	Password string `json:"password" binding:"required,min=8,password_advanced"`
	Status   int    `json:"status" binding:"required,oneof=1 2"`
	Level    int    `json:"level" binding:"required,oneof=1 2"`
}

type UpdateUserInput struct {
	Name     string `json:"name" binding:"omitempty"`
	Email    string `json:"email" binding:"omitempty,email,email_advanced"`
	Age      int    `json:"age" binding:"omitempty,gt=18"`
	Password string `json:"password" binding:"omitempty,min=8,password_advanced"`
	Status   int    `json:"status" binding:"omitempty,oneof=1 2"`
	Level    int    `json:"level" binding:"omitempty,oneof=1 2"`
}

func (input *CreateUserInput) MapCreateInputToModel() {

}

func (input *UpdateUserInput) MapUpdateInputToModel() {

}

func MapUserDTO() *UserDTO {
	return &UserDTO{}
}
func mapStatusText(status int) string {
	switch status {
	case 1:
		return "SHOW"
	case 2:
		return "HIDDEN"
	default:
		return "Unknown"
	}
}

func MapLevelText(level int) string {
	switch level {
	case 1:
		return "ADMIN"
	case 2:
		return "USER"
	default:
		return "Unknown"
	}
}

func MapUsersToDTO() []UserDTO {
	return []UserDTO{}
}
