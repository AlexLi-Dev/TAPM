// Author: Lutong.li
package dao

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/AlexLi-Dev/tapm"
)

type UserDao struct{}

var User = &UserDao{}

func (u *UserDao) Get(ctx context.Context, uid int64) map[string]any {
	key := fmt.Sprintf("usersvc:userinfo:%d", uid)
	val, err := tapm.Infra.Rdb.Get(ctx, key).Result()
	if err == nil {
		var user map[string]any
		if err := json.Unmarshal([]byte(val), &user); err != nil {
			return nil
		}
		return user
	}
	userinfo := tapm.DButil.QueryFirst(tapm.Infra.Db.QueryContext(ctx, "select * from t_user where uid=?", uid))
	if len(userinfo) == 0 {
		return nil
	}
	cacheUser, _ := json.Marshal(userinfo)
	_, err = tapm.Infra.Rdb.Set(ctx, key, cacheUser, time.Minute).Result()
	if err != nil {
		tapm.Logger.Error(ctx, "setusercache", userinfo, err)
	}
	return userinfo
}
