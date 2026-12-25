// Author: Lutong.li
package api

import (
	"context"
	"net/http"
	"strconv"
	"uuid"

	skupb "github.com/AlexLi-Dev/TAPM/api/proto/gen/sku/v1"
	userpb "github.com/AlexLi-Dev/TAPM/api/proto/gen/user/v1"
	"github.com/AlexLi-Dev/order/grpcclient"
	"github.com/AlexLi-Dev/tapm"
	"github.com/spf13/cast"
	"go.opentelemetry.io/otel/attribute"
)

type order struct{}

var Orders = &order{}

func (o *order) Add(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 直接在这里拿 Tracer 并 Start
	ctx, span := tapm.Otel.Tracer().Start(ctx, "order.create")
	span.SetAttributes(
		attribute.String("author", "李路通"))
	defer span.End()

	// 获取参数
	values := r.URL.Query()
	var (
		uid, _   = strconv.Atoi(values.Get("uid"))
		skuid, _ = strconv.Atoi(values.Get("skuid"))
		num, _   = strconv.Atoi(values.Get("num"))
	)
	if uid == 0 || skuid == 0 || num <= 0 {
		tapm.HttpStatus.Error(w, "invalid params", nil)
		return
	}

	//todo  检查用户信息
	_, err := grpcclient.Userclient.GetUserInfo(ctx, &userpb.User{
		Name: "",
		Id:   int64(uid),
	})
	if err != nil {
		tapm.Logger.Error(context.TODO(), "getUserinfo", map[string]any{
			"uid": uid}, err)
		tapm.HttpStatus.Error(w, err.Error(), nil)
		return
	}

	// todo 对库存进行扣
	skuMsg, err := grpcclient.Skuclient.DecreaseStock(ctx, &skupb.Sku{
		Id:  cast.ToInt64(skuid),
		Num: cast.ToInt32(num),
	})
	if err != nil {
		tapm.Logger.Error(context.TODO(), "Decrsku", map[string]any{
			"uid":   uid,
			"skuid": skuid}, err)
		tapm.HttpStatus.Error(w, err.Error(), nil)
		return
	}

	// 创建订单
	_, err = tapm.Infra.Db.ExecContext(ctx,
		"INSERT INTO t_order (order_id, sku_id, num, price, uid) VALUES (?, ?, ?, ?, ?)",
		uuid.New().String(), skuid, num, skuMsg.GetPrice(), uid,
	)
	if err != nil {
		tapm.Logger.Error(context.TODO(), "CreateOrder", map[string]any{
			"uid":   uid,
			"skuid": skuid}, err)
		tapm.HttpStatus.Error(w, err.Error(), nil)
		return
	}
	tapm.HttpStatus.OK(w)
}
