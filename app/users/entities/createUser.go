package entities

type PhoneNumber struct {
	CountryCode string `json:"country_code" binding:"required,oneof=+91"`
	Number      string `json:"number"       binding:"required,len=10"`
}

type CreateUserRequest struct {
	FullName    string       `json:"full_name"    binding:"required,min=10"`
	PhoneNumber *PhoneNumber `json:"phone_number" binding:"required"`
}

type CreateUserResponse struct {
	UserID string `json:"user_id"`
}
