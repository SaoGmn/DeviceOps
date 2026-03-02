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

type CreateDeviceCommand struct {
	ProjectID   int64
	Name        string
	Description string
}

type UpdateDeviceCommand struct {
	ProjectID   int64
	DeviceID    int64
	Name        *string
	Description *string
}
