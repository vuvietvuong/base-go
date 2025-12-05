package repository

import (
	"context"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"git.hblab.vn/hblab/blockchain/base-api-go/domain"
)

type UserRepo interface {
	GetUsers() ([]domain.User, error)
	GetUser(request *domain.UserRequest) (*domain.User, error)
	CreateUser(u domain.User) (*domain.User, error)
	UpdateUser(u *domain.User) error
}

type userRepo struct {
	DB           neo4j.DriverWithContext
	DatabaseName string
}

func NewUserRepo(db neo4j.DriverWithContext, databaseName string) UserRepo {
	return &userRepo{DB: db, DatabaseName: databaseName}
}

func (r *userRepo) GetUsers() (users []domain.User, err error) {
	return
}

func (r *userRepo) GetUser(req *domain.UserRequest) (*domain.User, error) {
	ctx := context.Background()
	user := &domain.User{}

	result, err := neo4j.ExecuteQuery(
		ctx,
		r.DB,
		queryUser(req),
		nil,
		neo4j.EagerResultTransformer,
		neo4j.ExecuteQueryWithDatabase(r.DatabaseName),
	)

	if err != nil {
		err := fmt.Errorf("[repo.User.GetUser] failed: %w", err)
		return nil, err
	}

	if len(result.Records) == 0 {
		return nil, nil
	}

	record := result.Records[0]
	address, _ := record.Get("address")
	user.Address = address.(string)
	email, _ := record.Get("email")
	user.Email = email.(string)
	phone, _ := record.Get("phone")
	user.Phone = phone.(string)
	username, _ := record.Get("username")
	user.Username = username.(string)
	accessToken, _ := record.Get("access_token")
	user.AccessToken = accessToken.(string)
	expAccessToken, _ := record.Get("exp_access_token")
	user.ExpAccessToken = expAccessToken.(int64)
	refreshToken, _ := record.Get("refresh_token")
	user.RefreshToken = refreshToken.(string)
	expRefreshToken, _ := record.Get("exp_refresh_token")
	user.ExpRefreshToken = expRefreshToken.(int64)

	return user, nil
}

func queryUser(req *domain.UserRequest) string {
	rs := "MATCH (u:User) WHERE 1=1 "
	if req.UserName != "" {
		rs = rs + " AND u.username = '" + req.UserName + "'"
	}
	if req.Email != "" {
		rs = rs + " AND u.email = '" + req.Email + "'"
	}

	if req.AccessToken != "" {
		rs = rs + " AND u.access_token = '" + req.AccessToken + "'"
	}

	if req.RefreshToken != "" {
		rs = rs + " AND u.refresh_token = '" + req.RefreshToken + "'"
	}

	if req.Address != "" {
		rs = rs + " AND u.address = '" + req.Address + "'"
	}

	rs = rs + " RETURN u.address as address,u.email as email, u.phone as phone, u.username as username, u.access_token as access_token, u.exp_access_token as exp_access_token, u.refresh_token as refresh_token, u.exp_refresh_token as exp_refresh_token"
	return rs
}

func (r *userRepo) CreateUser(u domain.User) (user *domain.User, err error) {
	ctx := context.Background()
	user = &domain.User{
		Username: u.Username,
		Address:  u.Address,
		Email:    u.Email,
		Phone:    u.Phone,
	}
	_, err = neo4j.ExecuteQuery(
		ctx,
		r.DB,
		`CREATE (u:User {
			username: $username,
			address: $address,
			email: $email,
			phone: $phone,
			access_token: $access_token,
			exp_access_token: $exp_access_token,
			refresh_token: $refresh_token,
			exp_refresh_token: $exp_refresh_token
		}) RETURN u`, map[string]interface{}{
			"username":          user.Username,
			"address":           user.Address,
			"email":             user.Email,
			"phone":             user.Phone,
			"access_token":      u.AccessToken,
			"exp_access_token":  u.ExpAccessToken,
			"refresh_token":     u.RefreshToken,
			"exp_refresh_token": u.ExpRefreshToken,
		},
		neo4j.EagerResultTransformer,
		neo4j.ExecuteQueryWithDatabase(r.DatabaseName),
	)
	if err != nil {
		err = fmt.Errorf("[repo.User.CreateUser] failed: %w", err)
		return nil, err
	}
	return
}

func (r *userRepo) UpdateUser(u *domain.User) (err error) {
	ctx := context.Background()
	_, err = neo4j.ExecuteQuery(
		ctx,
		r.DB,
		`MATCH (u:User {address: $address}) SET 
			u.username = $username,
			u.email = $email,
			u.phone = $phone,
			u.access_token = $access_token,
			u.exp_access_token = $exp_access_token,
			u.refresh_token = $refresh_token,
			u.exp_refresh_token = $exp_refresh_token
			RETURN u`,
		map[string]interface{}{
			"address":           u.Address,
			"username":          u.Username,
			"email":             u.Email,
			"phone":             u.Phone,
			"access_token":      u.AccessToken,
			"exp_access_token":  u.ExpAccessToken,
			"refresh_token":     u.RefreshToken,
			"exp_refresh_token": u.ExpRefreshToken,
		},
		neo4j.EagerResultTransformer,
		neo4j.ExecuteQueryWithDatabase(r.DatabaseName),
	)

	if err != nil {
		err = fmt.Errorf("[repo.User.UpdateUser] failed: %w", err)
		return
	}
	return
}
