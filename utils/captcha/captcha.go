/*
*

	@author Yeoman
	@date:2022/4/12
	@Description
*/
package captcha

import (
	"fmt"
	"github.com/mojocn/base64Captcha"
	"math/rand"
	"time"
)

var store = base64Captcha.DefaultMemStore

// SysCaptchaResponse
// @Description: 图像验证码返回对象
type SysCaptchaResponse struct {
	CaptchaId string `json:"captchaId"`
	PicPath   string `json:"picPath"`
}

// Captcha
// @Description: 图像验证码配置
type CaptchaReq struct {
	KeyLong   int     //验证码个数 6
	ImgWidth  int     //图片宽度 80
	ImgHeight int     //图片高度 240
	maxSkew   float64 //文字斜度0.7
	dotCount  int     //背景园圆圈个数
}

// Captcha
// @Description: 图像验证码
// @param c
// @return resp
// @return err
func ImgCaptcha(c *CaptchaReq) (resp *SysCaptchaResponse, err error) {
	// 生成默认数字的driver
	driver := base64Captcha.NewDriverDigit(c.ImgHeight, c.ImgWidth, c.KeyLong, c.maxSkew, c.dotCount)
	cp := base64Captcha.NewCaptcha(driver, store)
	if id, b64s, err := cp.Generate(); err != nil {
		return nil, err
	} else {
		return &SysCaptchaResponse{
			CaptchaId: id,
			PicPath:   b64s,
		}, nil
	}
}

// NumCaptcha
// @Description: 数字随机码用户发送短信等 6位
// @return string
func NumCaptcha(num string) string {
	//return "888888"
	return fmt.Sprintf("%"+num+"v", rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000000))
}
