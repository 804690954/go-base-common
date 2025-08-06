package hmac

import (
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
)

//
// HmacMd5
//  @Description:
//  @param code
//  @param secret
//  @return string
//
func HmacMd5(code, secret string) string {
	h := hmac.New(md5.New, []byte(secret))
	h.Write([]byte(code))
	return hex.EncodeToString(h.Sum(nil))
}
