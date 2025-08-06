package wechat

import "github.com/silenceper/wechat/v2"

func Initialize() *wechat.Wechat {
    //初始化微信client
    return wechat.NewWechat()
}
