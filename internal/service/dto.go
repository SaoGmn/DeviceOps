package service

type RegisterCommand struct {
	Email    string
	Password string
}

type LoginResult struct {
	UserID          int64
	AccessTokenStr  string
	RefreshTokenStr string
}
