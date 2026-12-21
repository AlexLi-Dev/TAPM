// Author: Lutong.li
package service

import "context"

type OrderService interface {
	SignUp(ctx context.Context, username string, password string) error
	login(ctx context.Context, username string, password string) (string, error)
}

type orderService struct {
}
