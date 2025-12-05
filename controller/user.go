package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"git.hblab.vn/hblab/blockchain/base-api-go/domain"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/jwt"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/response"
	"git.hblab.vn/hblab/blockchain/base-api-go/repository"
	"git.hblab.vn/hblab/blockchain/base-api-go/usecase"
)

type UserController struct {
	Usecase usecase.UserUsecase
}

func NewUserController(db neo4j.DriverWithContext, database string) *UserController {
	return &UserController{
		Usecase: usecase.NewUserUsecase(repository.NewUserRepo(db, database)),
	}
}

// Login godoc
//
//	@Summary		User Login
//	@Description	API Login
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			login_param	body		domain.LoginReq	true	"Login request"
//	@Success		200			{object}	domain.Response{data=domain.LoginResp}
//	@Failure		400			{object}	domain.ErrorResponse
//	@Failure		500			{object}	domain.ErrorResponse
//	@Router			/api/v1/login [post]
func (c *UserController) Login(ctx *gin.Context) {
	req := domain.LoginReq{}
	if !bindJSON(ctx, &req) {
		return
	}

	resp, err := c.Usecase.Login(ctx, req)
	if checkError(ctx, err) {
		return
	}

	response.OK(ctx, resp)
}

// RefreshToken godoc
//
//	@Summary		User RefreshToken
//	@Description	API RefreshToken
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			refresh_token_param	body		domain.RefreshTokenReq	true	"Refresh Token request"
//	@Success		200			{object}	domain.Response{data=domain.RefreshTokenResp}
//	@Failure		400			{object}	domain.ErrorResponse
//	@Failure		500			{object}	domain.ErrorResponse
//	@Router			/api/v1/refresh_token [post]
func (c *UserController) RefreshToken(ctx *gin.Context) {
	req := domain.RefreshTokenReq{}
	if !bindJSON(ctx, &req) {
		return
	}

	resp, err := c.Usecase.RefreshToken(ctx, req)
	if checkError(ctx, err) {
		return
	}

	response.OK(ctx, resp)
}

// GetUser godoc
//
//	@Summary		Create an user
//	@Description	Create an user
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"User ID"
//	@Success		200	{object}	domain.Response{data=domain.User}
//	@Failure		400	{object}	domain.ErrorResponse
//	@Failure		404	{object}	domain.ErrorResponse
//	@Failure		500	{object}	domain.ErrorResponse
//	@Security		Bearer
//	@Router			/api/v1/user/profile [get]
func (c *UserController) GetUser(ctx *gin.Context) {
	address, err := jwt.ExtractAddress(ctx)
	if checkError(ctx, err) {
		return
	}
	resp, err := c.Usecase.GetUser(ctx, address)
	if checkError(ctx, err) {
		return
	}

	response.OK(ctx, resp)
}

// UpdateUser godoc
//
//	@Summary		UpdateUser
//	@Description	Update User
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			param	body	domain.UserReq	true	"Update user request"
//	@Success		200	{object}	domain.Response{}
//	@Failure		400	{object}	domain.ErrorResponse
//	@Failure		500	{object}	domain.ErrorResponse
//	@Security		Bearer
//	@Router			/api/v1/user/profile [put]
func (c *UserController) UpdateUser(ctx *gin.Context) {
	req := domain.UserReq{}
	if !bindJSON(ctx, &req) {
		return
	}
	address, err := jwt.ExtractAddress(ctx)
	if checkError(ctx, err) {
		return
	}
	err = c.Usecase.UpdateUser(ctx, address, req)
	if checkError(ctx, err) {
		return
	}

	response.OK(ctx, nil)
}

// Logout godoc
// @Summary		Logout
// @Description	Logout
// @Tags			user
// @Accept		json
// @Produce		json
// @Success		200	{object}	domain.Response{}
// @Failure		400	{object}	domain.ErrorResponse
// @Failure		500	{object}	domain.ErrorResponse
// @Security		Bearer
// @Router		/api/v1/user/logout [post]
func (c *UserController) Logout(ctx *gin.Context) {
	address, err := jwt.ExtractAddress(ctx)
	if checkError(ctx, err) {
		return
	}
	err = c.Usecase.Logout(ctx, address)
	if checkError(ctx, err) {
		return
	}
	response.OK(ctx, nil)
}
