package model

type Role int64

const (
	AdminRole Role = iota
	UserRole
)

type User struct {
	ID         int64  `json:"user_id"`
	Name       string `json:"name"`
	Surname    string `json:"surname"`
	Username   string `json:"username"`
	AvatarLink string `json:"avatar_link"`
}

type UserView struct {
	User
	SubscriptionsNumber int64 `json:"subscriptions_number"`
	SubscribersNumber   int64 `json:"subscribers_number"`
}

type CreateUser struct {
	Username   string `json:"username"`
	Name       string `json:"name"`
	Surname    string `json:"surname"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	RoleID     Role   `json:"-"`
	AvatarLink string `json:"-"`
}

type UpdateUser struct {
	ID       int64   `json:"user_id"`
	Name     *string `json:"name"`
	Surname  *string `json:"surname"`
	Username *string `json:"username"`
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

func (u UpdateUser) Map() map[string]interface{} {
	clauses := make(map[string]interface{})
	if u.Name != nil {
		clauses["name"] = *u.Name
	}
	if u.Surname != nil {
		clauses["surname"] = *u.Surname
	}
	if u.Username != nil {
		clauses["username"] = *u.Username
	}
	if u.Email != nil {
		clauses["email"] = *u.Email
	}
	if u.Password != nil {
		clauses["password"] = *u.Password
	}
	return clauses
}

type AuthData struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	UserId       int64  `json:"user_id"`
}
