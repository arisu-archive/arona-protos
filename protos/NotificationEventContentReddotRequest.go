package protos

import (
	"github.com/arisu-archive/mapx"
)

type NotificationEventContentReddotRequest struct {
	RequestPacket
	WebEventIds *mapx.OrderedMap[int64, []int64]
}
