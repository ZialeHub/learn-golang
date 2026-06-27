package dtos

type UserAuth struct {
	Username        string `json:"username"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type LoginUserDto struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
