package service

import (
	"context"
	"fmt"

	greeterv1 "github.com/insukuro/myapp/gen/greeter/v1"
	"github.com/insukuro/myapp/internal/model"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Cache struct {
	items map[string]model.UserModel // или interface{}, если нужно хранить разное
}

func NewCache() *Cache {
	return &Cache{items: make(map[string]model.UserModel)}
}

func (c *Cache) Set(key string, value model.UserModel) {
	c.items[key] = value
}

func (c *Cache) Get(key string) (model.UserModel, bool) {
	value, found := c.items[key]
	return value, found
}

type Greeter struct {
	greeterv1.UnimplementedGreeterServer
	cache *Cache
}

func NewGreeter(c *Cache) *Greeter {
	return &Greeter{cache: c}
}

func (g *Greeter) SayHello(ctx context.Context, req *greeterv1.HelloRequest) (*greeterv1.HelloResponse, error) {
	name := req.GetName()
	if name == "" {
		name = "мир"
	}
	return &greeterv1.HelloResponse{
		Message: fmt.Sprintf("Привет, %s!", name),
	}, nil
}

func (g *Greeter) RegisterUser(ctx context.Context, req *greeterv1.RegisterRequest) (*greeterv1.RegisterResponse, error) {

	email := req.GetEmail()
	if email == "" {
		return nil, status.Errorf(codes.InvalidArgument, "email обязателен")
	}

	if len(req.GetPassword()) <= 8 {
		return nil, status.Errorf(codes.InvalidArgument, "пароль должен содержать больше 8 символов")
	}

	user := model.UserModel{
		Email:    email,
		Phone:    req.GetPhone(),
		Nickname: req.GetNickname(),
		Password: req.GetPassword(),
	}

	g.cache.Set(email, user)
	fmt.Printf("Сохраняю юзера: %+v\n", user)
	return &greeterv1.RegisterResponse{
		Status: "успех",
		Token:  "fake-token-123",
	}, nil
}

func (g *Greeter) GetUser(ctx context.Context, req *greeterv1.GetUserByEmail) (*greeterv1.GetUserByEmailResponse, error) {
	email := req.GetEmail()

	// Получаем два значения: самого юзера и флаг (нашли или нет)
	user, found := g.cache.Get(email)

	// Если не нашли, возвращаем ошибку gRPC
	if !found {
		return nil, status.Errorf(codes.NotFound, "пользователь с email %s не найден", email)
	}

	fmt.Printf("Ваш Юзер из кэша: %+v\n", user)

	return &greeterv1.GetUserByEmailResponse{
		Email:    user.Email,
		Phone:    user.Phone,
		Nickname: user.Nickname,
		Password: user.Password,
	}, nil
}
