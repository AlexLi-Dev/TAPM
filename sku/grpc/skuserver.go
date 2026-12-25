// Author: Lutong.li
package grpc

import (
	"context"
	"log"

	skupb "github.com/AlexLi-Dev/TAPM/api/proto/gen/sku/v1"
	"github.com/AlexLi-Dev/sku/dao"
	"github.com/spf13/cast"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SkuServer struct {
	skupb.UnimplementedSkuServiceServer
}

func NewSkuServer() *SkuServer {
	return &SkuServer{}
}

func (svc *SkuServer) DecreaseStock(ctx context.Context, sku *skupb.Sku) (*skupb.Sku, error) {
	log.Printf("DecreaseStock id=%d num=%d", sku.GetId(), sku.GetNum())
	// 获取商品信息
	info := dao.SkuDao.Get(ctx, sku.GetId())
	log.Printf("Get id=%d len=%d info=%+v", sku.GetId(), len(info), info) // 加这行
	if len(info) == 0 {
		return nil, status.Errorf(codes.NotFound, "sku not found")
	}

	//进行扣减
	decrRes, err := dao.SkuDao.Decr(ctx, sku.GetId(), sku.GetNum())
	if err != nil {
		return nil, status.Errorf(codes.Unknown, err.Error())
	}
	if efferRows, _ := decrRes.RowsAffected(); efferRows == 0 {
		return nil, status.Errorf(codes.OutOfRange, "nsufficient stock")
	}
	return &skupb.Sku{
		Name:  cast.ToString(info["name"]),
		Id:    cast.ToInt64(info["id"]),
		Num:   cast.ToInt32(info["num"]) - sku.Num,
		Price: cast.ToInt32(info["price"]),
	}, nil
}
