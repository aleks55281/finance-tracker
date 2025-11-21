package service

type Users interface {
	Create()
}
type AuthServ struct {
	user Users
}

func NewAuthService(u Users) *AuthServ {
	return &AuthServ{user: u}
}
func (s *AuthServ) SignUp() {
	return
}
