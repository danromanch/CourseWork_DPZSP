// Package service holds application services that are not part of the booking facade.
package service

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"sportbook/internal/domain"
)

type UserRepo interface {
	CreateUser(ctx context.Context, u domain.User) (domain.User, error)
	UserByEmail(ctx context.Context, email string) (domain.User, error)
	UserByID(ctx context.Context, id int64) (domain.User, error)
}

type Auth struct {
	users  UserRepo
	secret []byte
}

func NewAuth(u UserRepo, secret string) *Auth { return &Auth{users: u, secret: []byte(secret)} }

type Claims struct {
	UserID int64       `json:"uid"`
	Role   domain.Role `json:"role"`
	jwt.RegisteredClaims
}

func (a *Auth) Register(ctx context.Context, email, password, name, phone string) (domain.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if _, err := mail.ParseAddress(email); err != nil || len(password) < 6 || strings.TrimSpace(name) == "" {
		return domain.User{}, "", domain.ErrBadInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, "", err
	}
	u, err := a.users.CreateUser(ctx, domain.User{
		Email: email, PasswordHash: string(hash), Name: strings.TrimSpace(name), Phone: phone, Role: domain.RoleClient,
	})
	if err != nil {
		return u, "", err
	}
	tok, err := a.Token(u)
	return u, tok, err
}

func (a *Auth) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	u, err := a.users.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return u, "", domain.ErrUnauthorized
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return u, "", domain.ErrUnauthorized
	}
	tok, err := a.Token(u)
	return u, tok, err
}

func (a *Auth) Token(u domain.User) (string, error) {
	c := Claims{UserID: u.ID, Role: u.Role, RegisteredClaims: jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(a.secret)
}

func (a *Auth) Parse(token string) (*Claims, error) {
	c := &Claims{}
	t, err := jwt.ParseWithClaims(token, c, func(*jwt.Token) (any, error) { return a.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !t.Valid {
		return nil, domain.ErrUnauthorized
	}
	return c, nil
}
