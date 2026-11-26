package requests

// CreateUserRequest is a typed FormRequest DTO automatically decoded and validated by router.Handle.
type CreateUserRequest struct {
	Name  string `json:"name" validate:"required,min=2,max=100"`
	Email string `json:"email" validate:"required,email"`
}
