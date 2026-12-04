package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"sachviet/internal/model"
)

type AuthService struct {
	repo   Repository
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewAuthService(repo Repository, secret string, ttl time.Duration) *AuthService {
	return &AuthService{repo: repo, secret: []byte(secret), ttl: ttl, now: time.Now}
}

type RegisterInput struct {
	FullName string `json:"fullName"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResult struct {
	Token     string     `json:"token"`
	ExpiresAt time.Time  `json:"expiresAt"`
	User      model.User `json:"user"`
}

type Claims struct {
	Role string `json:"role"`
	Name string `json:"name"`
	jwt.RegisteredClaims
}

type Identity struct {
	UserID int64
	Role   string
	Name   string
}

func (i Identity) IsAdmin() bool {
	return i.Role == model.RoleAdmin
}

func (in *RegisterInput) validate() error {
	v := model.NewValidationError()
	in.FullName = strings.TrimSpace(in.FullName)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Phone = strings.TrimSpace(in.Phone)
	in.Address = strings.TrimSpace(in.Address)
	if n := textLen(in.FullName); n < 2 || n > 120 {
		v.Add("fullName", "họ tên phải từ 2 đến 120 ký tự")
	}
	if !emailPattern.MatchString(in.Email) {
		v.Add("email", "email không hợp lệ")
	}
	if len(in.Password) < 8 || len(in.Password) > 72 {
		v.Add("password", "mật khẩu phải từ 8 đến 72 ký tự")
	}
	if in.Phone != "" && !phonePattern.MatchString(in.Phone) {
		v.Add("phone", "số điện thoại phải gồm 10 chữ số, bắt đầu bằng 03, 05, 07, 08 hoặc 09")
	}
	return v.OrNil()
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (AuthResult, error) {
	if err := in.validate(); err != nil {
		return AuthResult{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, err
	}
	user, err := s.repo.CreateUser(ctx, model.UserWithPassword{
		User:         model.User{FullName: in.FullName, Email: in.Email, Phone: in.Phone, Address: in.Address, Role: model.RoleCustomer},
		PasswordHash: string(hash),
	})
	if errors.Is(err, model.ErrConflict) {
		v := model.NewValidationError()
		v.Add("email", "email đã được sử dụng")
		return AuthResult{}, v
	}
	if err != nil {
		return AuthResult{}, err
	}
	return s.issue(user)
}

func (s *AuthService) Login(ctx context.Context, in LoginInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" || in.Password == "" {
		return AuthResult{}, model.ErrInvalidLogin
	}
	u, err := s.repo.GetUserByEmail(ctx, email)
	if errors.Is(err, model.ErrNotFound) {
		return AuthResult{}, model.ErrInvalidLogin
	}
	if err != nil {
		return AuthResult{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		return AuthResult{}, model.ErrInvalidLogin
	}
	return s.issue(u.User)
}

func (s *AuthService) issue(u model.User) (AuthResult, error) {
	now := s.now()
	exp := now.Add(s.ttl)
	claims := Claims{
		Role: u.Role,
		Name: u.FullName,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(u.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			Issuer:    "sachviet",
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{Token: token, ExpiresAt: exp, User: u}, nil
}

func (s *AuthService) Verify(token string) (Identity, error) {
	var claims Claims
	parsed, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer("sachviet"), jwt.WithTimeFunc(s.now))
	if err != nil || !parsed.Valid {
		return Identity{}, model.ErrUnauthorized
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id <= 0 {
		return Identity{}, model.ErrUnauthorized
	}
	return Identity{UserID: id, Role: claims.Role, Name: claims.Name}, nil
}

func (s *AuthService) Me(ctx context.Context, id int64) (model.User, error) {
	return s.repo.GetUser(ctx, id)
}

type ProfileInput struct {
	FullName string `json:"fullName"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

func (s *AuthService) UpdateProfile(ctx context.Context, id int64, in ProfileInput) (model.User, error) {
	v := model.NewValidationError()
	in.FullName = strings.TrimSpace(in.FullName)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Address = strings.TrimSpace(in.Address)
	if n := textLen(in.FullName); n < 2 || n > 120 {
		v.Add("fullName", "họ tên phải từ 2 đến 120 ký tự")
	}
	if in.Phone != "" && !phonePattern.MatchString(in.Phone) {
		v.Add("phone", "số điện thoại không hợp lệ")
	}
	if textLen(in.Address) > 255 {
		v.Add("address", "địa chỉ tối đa 255 ký tự")
	}
	if err := v.OrNil(); err != nil {
		return model.User{}, err
	}
	return s.repo.UpdateProfile(ctx, id, in.FullName, in.Phone, in.Address)
}
