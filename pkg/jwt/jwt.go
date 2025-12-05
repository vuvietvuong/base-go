package jwt

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"git.hblab.vn/hblab/blockchain/base-api-go/config"
	"git.hblab.vn/hblab/blockchain/base-api-go/domain"
	"git.hblab.vn/hblab/blockchain/base-api-go/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

var databaseName = os.Getenv("NEO4J_DATABASE")

func GenerateToken(address string) (string, error, int64) {
	claims := jwt.MapClaims{}
	claims["authorized"] = true
	claims["address"] = address
	exp := time.Now().Add(time.Hour * time.Duration(config.JwtTTL)).Unix()
	claims["exp"] = exp
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte(config.JwtSecretKey))
	return t, err, exp
}

func TokenValid(ctx *gin.Context, db neo4j.DriverWithContext) error {
	tokenString := extractToken(ctx)
	_, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		userRepo := repository.NewUserRepo(db, databaseName)
		user, _ := userRepo.GetUser(&domain.UserRequest{
			AccessToken: tokenString,
		})
		fmt.Println(user)
		if user == nil {
			return nil, fmt.Errorf("user not found")
		}
		if user.ExpAccessToken <= GetTimeNow() {
			return nil, fmt.Errorf("token expired")
		}
		return []byte(config.JwtSecretKey), nil
	})

	return err
}

func ExtractAddress(ctx *gin.Context) (string, error) {
	tokenString := extractToken(ctx)
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.JwtSecretKey), nil
	})
	if err != nil {
		return "", err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if ok && token.Valid {
		address := claims["address"].(string)
		return address, nil
	}
	return "", nil
}

func extractToken(ctx *gin.Context) string {
	bearerToken := ctx.Request.Header.Get("Authorization")
	splited := strings.Split(bearerToken, "Bearer ")
	if len(splited) == 2 {
		return splited[1]
	}

	return ""
}

func GenerateRefreshToken(address string) (string, error, int64) {
	claims := jwt.MapClaims{}
	claims["user_id"] = address
	exp := time.Now().Add(time.Hour * time.Duration(config.RefreshTTL)).Unix()
	claims["exp"] = exp
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := refreshToken.SignedString([]byte(config.JwtSecretKey))
	return t, err, exp
}

func GetTimeNow() int64 {
	return time.Now().Unix()
}
