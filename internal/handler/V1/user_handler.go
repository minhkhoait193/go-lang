package V1handler

import (
	"fmt"
	"log"
	"net/http"
	"time"

	V1dto "user-management-api/internal/DTO/V1"
	V1service "user-management-api/internal/service/V1"
	"user-management-api/internal/utils"
	"user-management-api/internal/validation"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service V1service.UserService
}
type GetUserByUUIDRequest struct {
	UUID string `uri:"uuid" binding:"required"`
}
type GetUserParam struct {
	Search string `form:"search" binding:"omitempty,search,min=3,max=50"`
	Page   int    `form:"page" binding:"omitempty,gte=1,lte=100"`
	Limit  int    `form:"limit" binding:"omitempty,gte=1,lte=100"`
}

func NewUserHandler(service V1service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	var params GetUserParam
	if err := c.ShouldBindQuery(&params); err != nil {
		utils.ResponseValidation(c, validation.HandleValidationErrors(err))
		return
	}
	limit := params.Limit
	page := params.Page
	if limit == 0 {
		limit = 5
	}
	if page == 0 {
		page = 1
	}

	utils.ResponseSuccess(c, http.StatusOK, "")
}

func (h *UserHandler) GetUserByUUID(c *gin.Context) {
	var params GetUserByUUIDRequest
	if err := c.ShouldBindUri(&params); err != nil {
		utils.ResponseValidation(c, validation.HandleValidationErrors(err))
		return
	}

	utils.ResponseSuccess(c, http.StatusOK, "")

}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var input V1dto.CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidation(c, validation.HandleValidationErrors(err))
		return
	}
	log.Println("Start Processing")
	time.Sleep(6 * time.Second)
	log.Println("End Processing")
	utils.ResponseSuccess(c, http.StatusCreated, "")
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	var params GetUserByUUIDRequest
	if err := c.ShouldBindUri(&params); err != nil {
		utils.ResponseValidation(c, validation.HandleValidationErrors(err))
		return
	}
	var input V1dto.UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResponseValidation(c, validation.HandleValidationErrors(err))
		return
	}

	utils.ResponseSuccess(c, http.StatusOK, "")

}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	var params GetUserByUUIDRequest
	if err := c.ShouldBindUri(&params); err != nil {
		utils.ResponseValidation(c, validation.HandleValidationErrors(err))
		return
	}

	utils.ResponseStatusCode(c, http.StatusNoContent)
}

func (h *UserHandler) TestPanic(c *gin.Context) {
	var a []int
	fmt.Println(a[1])
}
