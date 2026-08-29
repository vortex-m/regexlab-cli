package api

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

func (c *Client) Register(
	request RegisterRequest,
	result interface{},
) error {

	return c.Do(
		"POST",
		"/api/v1/auth/register",
		request,
		result,
	)
}

func (c *Client) Login(
	request LoginRequest,
	result interface{},
) error {

	return c.Do(
		"POST",
		"/api/v1/auth/login",
		request,
		result,
	)
}
