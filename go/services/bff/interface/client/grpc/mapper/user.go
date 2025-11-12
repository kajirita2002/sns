package mapper

import (
	"github.com/samber/lo"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
)

func ToUser(user *usergrpc.User) *model.User {
	return &model.User{
		ID: user.Id,
	}
}

func ToUsers(users []*usergrpc.User) model.Users {
	return lo.Map(users, func(user *usergrpc.User, _ int) *model.User {
		return ToUser(user)
	})
}

func ToUserDTO(user *model.User) *usergrpc.User {
	return &usergrpc.User{
		Id: user.ID,
	}
}

func ToUserDTOs(users model.Users) []*usergrpc.User {
	return lo.Map(users, func(user *model.User, _ int) *usergrpc.User {
		return ToUserDTO(user)
	})
}
