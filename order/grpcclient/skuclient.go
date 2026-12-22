// Author: Lutong.li
package grpcclient

import (
	skupb "github.com/AlexLi-Dev/TAPM/api/proto/gen/sku/v1"
	userpb "github.com/AlexLi-Dev/TAPM/api/proto/gen/user/v1"
)

var (
	Skuclient  skupb.SkuServiceClient
	Userclient userpb.UserServiceClient
)

//type Skuclient skupb.SkuServiceClient
