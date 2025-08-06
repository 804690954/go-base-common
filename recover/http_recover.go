package recover

import (
	mylog "gitlab.ikbvip.com/iec/mtm/backend/iec-mtm-common/log"
	"net/http"
)

type HttpRecover struct {
	log mylog.Log
}

func NewHttpRecover(log mylog.Log) *HttpRecover {
	return &HttpRecover{log: log}
}

func (m *HttpRecover) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			r := recover()
			if r != nil {
				m.log.With(&mylog.Tags{BizType: "httpServerHandle"}).Error("recover err", r)
			}
		}()
		next.ServeHTTP(w, r)
	}
}
