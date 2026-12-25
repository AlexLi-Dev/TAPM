// Author: Lutong.li
package dao

import (
	"context"
	"database/sql"
	"log"

	"github.com/AlexLi-Dev/tapm"
)

var SkuDao = &skuDao{}

type skuDao struct{}

func (s *skuDao) Get(ctx context.Context, id int64) map[string]any {
	rows, err := tapm.Infra.Db.QueryContext(ctx, "select * from t_sku where id=?", id)
	if err != nil {
		log.Printf("skuDao.Get QueryContext err=%v", err)
		return nil
	}
	info := tapm.DButil.QueryFirst(rows, nil)
	log.Printf("skuDao.Get id=%d len=%d info=%+v", id, len(info), info)
	if len(info) == 0 {
		return nil
	}
	return info
}

func (s *skuDao) Decr(ctx context.Context, id int64, num int32) (sql.Result, error) {
	return tapm.Infra.Db.ExecContext(ctx, "update t_sku set num=num - ? where id=? and (num-?)>0", num, id, num)

}
