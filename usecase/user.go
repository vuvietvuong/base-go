package usecase

import (
	"context"
	"fmt"

	jwtlib "github.com/golang-jwt/jwt/v4"

	"git.hblab.vn/hblab/blockchain/base-api-go/config"
	"git.hblab.vn/hblab/blockchain/base-api-go/domain"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/crypto"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/jwt"
	"git.hblab.vn/hblab/blockchain/base-api-go/repository"
)

type UserUsecase interface {
	Login(ctx context.Context, lr domain.LoginReq) (domain.LoginResp, error)
	RefreshToken(ctx context.Context, rt domain.RefreshTokenReq) (domain.RefreshTokenResp, error)
	GetUser(ctx context.Context, address string) (*domain.User, error)
	UpdateUser(ctx context.Context, address string, ur domain.UserReq) error
	Logout(ctx context.Context, address string) error
}

type userUsecase struct {
	UserRepo repository.UserRepo
}

func NewUserUsecase(r repository.UserRepo) UserUsecase {
	return &userUsecase{
		UserRepo: r,
	}
}

func (uc *userUsecase) Login(ctx context.Context, lr domain.LoginReq) (lrs domain.LoginResp, err error) {
	address, err := crypto.VerifySignature(lr.Signature, lr.Message)

	user, err := uc.UserRepo.GetUser(&domain.UserRequest{
		Address: address,
	})

	if err != nil {
		err = fmt.Errorf("[usercase.userUsecase.Login] failed: %w", err)
		return
	}

	token, err, exp := jwt.GenerateToken(address)
	if err != nil {
		err = fmt.Errorf("[usercase.userUsecase.Login] failed: %w", err)
		return
	}

	refreshToken, err, expRefresh := jwt.GenerateRefreshToken(address)
	if err != nil {
		err = fmt.Errorf("[usecase.userUsecase.CreateUser] failed: %w", err)
		return
	}

	if user == nil {
		_, err = uc.UserRepo.CreateUser(domain.User{
			Address:         address,
			AccessToken:     token,
			ExpAccessToken:  exp,
			RefreshToken:    refreshToken,
			ExpRefreshToken: expRefresh,
		})
		if err != nil {
			err = fmt.Errorf("[usecase.userUsecase.CreateUser] failed: %w", err)
			return
		}
	}

	user.AccessToken = token
	user.RefreshToken = refreshToken
	user.ExpAccessToken = exp
	user.ExpRefreshToken = expRefresh
	err = uc.UserRepo.UpdateUser(user)

	lrs.Token = token
	lrs.Exp = exp
	lrs.RefreshToken = refreshToken
	return
}

func (uc *userUsecase) RefreshToken(ctx context.Context, rt domain.RefreshTokenReq) (rfs domain.RefreshTokenResp, err error) {
	refreshToken, err := jwtlib.Parse(rt.RefreshToken, func(token *jwtlib.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(config.JwtSecretKey), nil
	})
	if err != nil {
		err = fmt.Errorf("[usercase.userUsecase.RefreshToken] failed: %w", err)
		return
	}
	claims, ok := refreshToken.Claims.(jwtlib.MapClaims)
	var address string
	if ok && refreshToken.Valid {
		address = claims["address"].(string)
	}
	user, err := uc.UserRepo.GetUser(&domain.UserRequest{
		Address: address,
	})
	if err != nil {
		err = fmt.Errorf("[usercase.userUsecase.RefreshToken] failed: %w", err)
		return
	}
	token, err, exp := jwt.GenerateToken(address)
	if err != nil {
		err = fmt.Errorf("[usercase.userUsecase.RefreshToken] failed: %w", err)
		return
	}
	user.AccessToken = token
	user.ExpAccessToken = exp
	err = uc.UserRepo.UpdateUser(user)
	rfs.Token = token
	rfs.Exp = exp
	return
}

func (uc *userUsecase) GetUser(ctx context.Context, address string) (*domain.User, error) {
	user, err := uc.UserRepo.GetUser(&domain.UserRequest{
		Address: address,
	})
	if err != nil {
		err = fmt.Errorf("[usercase.userUsecase.GetUser] failed: %w", err)
		return nil, err
	}
	return user, err
}

func (uc *userUsecase) UpdateUser(ctx context.Context, address string, req domain.UserReq) (err error) {
	user, err := uc.UserRepo.GetUser(&domain.UserRequest{
		Address: address,
	})
	if err != nil {
		err = fmt.Errorf("[usercase.userUsecase.GetUser] failed: %w", err)
		return err
	}

	user.Username = req.Username
	user.Email = req.Email
	user.Phone = req.Phone
	err = uc.UserRepo.UpdateUser(user)
	if err != nil {
		err = fmt.Errorf("[usecase.userUsecase.CreateUser] failed: %w", err)
		return
	}
	return
}

func (uc *userUsecase) Logout(ctx context.Context, address string) (err error) {
	user, err := uc.UserRepo.GetUser(&domain.UserRequest{
		Address: address,
	})
	if err != nil {
		err = fmt.Errorf("[usercase.userUsecase.GetUser] failed: %w", err)
		return
	}
	user.ExpAccessToken = jwt.GetTimeNow()
	err = uc.UserRepo.UpdateUser(user)
	if err != nil {
		err = fmt.Errorf("[usecase.userUsecase.Logout] failed: %w", err)
		return
	}
	return
}
