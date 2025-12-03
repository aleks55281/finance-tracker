package service

import (
	"context"
	"fmt"
	"github.com/aleks55281/finance-tracker.git/internal/domain"
	"strings"
)

type Hasher interface {
	Hash(pass string) (string, error)
}
type Users interface {
	Create(userHash domain.User) error
}
type AuthServ struct {
	user   Users
	hasher Hasher
}

func NewAuthService(u Users, h Hasher) *AuthServ {
	return &AuthServ{user: u, hasher: h}
}
func (s *AuthServ) SignUp(ctx context.Context, user domain.User) error {
	if len(user.Pass) < 8 || len(user.Pass) > 20 {
		return fmt.Errorf("short")
	}
	nums := "0123456789"

	flagBig := false
	flagNum := false
	for _, s := range user.Pass {
		flagN := strings.Contains(nums, string(s))
		if flagN == true {
			flagNum = true
		}
		if strings.ToLower(string(s)) != string(s) {
			flagBig = true
		}

	}
	if flagBig == false {
		return fmt.Errorf("big")
	}
	if flagNum == false {
		return fmt.Errorf("num")
	}

	pass, err := s.hasher.Hash(user.Pass)
	if err != nil {
		return err
	}
	userHash := domain.User{Email: user.Email, Login: user.Login, Pass: pass}
	err = s.user.Create(userHash)
	if err != nil {
		return err
	}
	fmt.Println(userHash)
	return nil
}
