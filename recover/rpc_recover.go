package recover

import (
	"context"
	mylog "gitlab.ikbvip.com/iec/mtm/backend/iec-mtm-common/log"
	"google.golang.org/grpc"
)

type RpcRecover struct {
	log mylog.Log
}

func NewRpcRecover(log mylog.Log) *RpcRecover {
	return &RpcRecover{log: log}
}

func (m *RpcRecover) Handle(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
	defer func() {
		r := recover()
		if r != nil {
			m.log.With(&mylog.Tags{BizType: "rpcServerHandle"}).Error("recover err", r)
		}
	}()
	return handler(ctx, req)
}
