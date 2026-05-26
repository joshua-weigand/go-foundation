package http

type AuthProvider interface {
	GetToken() (string, error)
	ShouldRefresh(statusCode int) bool
	RefreshToken() error
}
