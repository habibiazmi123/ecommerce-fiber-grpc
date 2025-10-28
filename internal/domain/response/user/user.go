package user

type UserResponse struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	IsStaff   bool   `json:"is_staff"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
