package main

import (
	"context"
	"errors"
	"math/rand"
	"strings"
)

type AuthService struct {
	userRepo UserRepo
}

type UserRepo interface {
	GetUsers() []string
}

type UserRepoImpl struct {
	users []string
}

func (u *UserRepoImpl) GetUsers() []string {
	return u.users
}

func NewUserRepo() *UserRepoImpl {
	return &UserRepoImpl{
		users: []string{"a", "b"},
	}
}

func NewAuthService(userRepo UserRepo) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

func (a *AuthService) GetUsers() []string {
	return a.userRepo.GetUsers()
}

func (a *AuthService) Process(ctx context.Context, key string) (string, error) {
	select {
	case <-ctx.Done():
		return "", AuthError{
			Msg:        "Authentication Failed",
			Err:        ctx.Err(),
			StatusCode: 401,
		}
	default:
	}

	if rand.Intn(100) > 90 {
		return "", AuthError{
			Msg:        "Authentication Failed",
			Err:        errors.New("random authorization failure"),
			StatusCode: 403,
		}
	}

	switch key {
	case "users":
		return strings.Join(a.GetUsers(), ", "), nil
	default:
		return "", AuthError{
			Msg:        "Invalid key",
			Err:        errors.New("unsupported key"),
			StatusCode: 400,
		}
	}
}
