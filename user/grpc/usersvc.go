// Author: Lutong.li
package grpc

import (
	"context"

	userpb "github.com/AlexLi-Dev/TAPM/api/proto/gen/user/v1"
	"github.com/AlexLi-Dev/user/dao"
	"github.com/spf13/cast"
)

type userService struct {
	userpb.UnimplementedUserServiceServer
}

func NewUserService() userpb.UserServiceServer {
	return &userService{}
}

func (svc *userService) GetUserInfo(ctx context.Context, user *userpb.User) (*userpb.User, error) {
	userinfo := dao.User.Get(ctx, user.GetId())
	if len(userinfo) == 0 {
		return &userpb.User{}, nil
	}
	return &userpb.User{
		Name: cast.ToString(userinfo["name"]),
		Id:   cast.ToInt64(userinfo["id"]),
	}, nil
}
