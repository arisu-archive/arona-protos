package protos

import (
	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
)

type WorldRaidBossListRequest struct {
	RequestPacket
	ContentType              flatdata.ContentType `json:",omitempty,omitzero"`
	SeasonId                 int64                `json:",omitempty,omitzero"`
	RequestOnlyWorldBossData bool                 `json:",omitempty,omitzero"`
}
