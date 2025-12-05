package domain

type User struct {
	BaseModel
	Username        string `json:"username" example:"vuongvv"`
	Address         string `json:"address" example:"0x1234567890"`
	Email           string `json:"email" example:"a@gmail.com"`
	Phone           string `json:"phone" example:"012345678"`
	Avatar          string `json:"avatar" example:"https://example.com/avatar.jpg"`
	AccessToken     string `json:"access_token"`
	ExpAccessToken  int64  `json:"exp_access_token"`
	RefreshToken    string `json:"refresh_token"`
	ExpRefreshToken int64  `json:"exp_refresh_token"`
}

type LoginReq struct {
	Signature string `json:"signature" binding:"required" example:"0x1234567890"`
	Message   string `json:"message" binding:"required" example:"0x1234567890"`
}

type LoginResp struct {
	Token        string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdXRob3Jpem..."`
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdXRob3Jpem..."`
	Exp          int64  `json:"exp" examole:"1"`
}

type RefreshTokenReq struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdXRob3Jpem..." extensions:"x-order=1"`
}

type RefreshTokenResp struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdXRob3Jpem..."`
	Exp   int64  `json:"exp" examole:"1"`
}

type SignupReq struct {
	Username string `json:"username" binding:"required" example:"vuongvv" extensions:"x-order=1"`
	Phone    string `json:"phone" binding:"required" example:"0123456789" extensions:"x-order=2"`
	Email    string `json:"email" binding:"required,email" example:"vuong@example.com" extensions:"x-order=3"`
	Password string `json:"password" binding:"required" example:"thisispassword" extensions:"x-order=4"`
}

type SignupResp struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdXRob3Jpem..."`
	Exp   int64  `json:"exp" examole:"1"`
}

type ChangePasswordReq struct {
	Email       string `json:"email" binding:"required" example:"vuongvv@gmail.com" extensions:"x-order=1"`
	Password    string `json:"password" binding:"required" example:"thisispassword" extensions:"x-order=2"`
	NewPassword string `json:"new_password" binding:"required" example:"thisisnewpassword" extensions:"x-order=3"`
}

type UserReq struct {
	Username string `json:"username" binding:"required" example:"vuongvv"`
	Email    string `json:"email" binding:"required" example:"vuong@example.com"`
	Phone    string `json:"phone" binding:"required" example:"0123456789"`
}

type UserRequest struct {
	ID             int    `json:"id" query:"id"`
	Address        string `json:"address" query:"address"`
	Email          string `json:"email" query:"email"`
	UserName       string `json:"username" query:"username"`
	AccessToken    string `json:"access_token" query:"access_token"`
	ExpAccessToken string `json:"exp_access_token" query:"exp_access_token"`
	RefreshToken   string `json:"refresh_token" query:"refresh_token"`
	IsActive       bool   `json:"is_active" query:"is_active"`
}
