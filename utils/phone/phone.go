/**
  @author Yeoman
  @date:2022/6/22
  @Description
*/
package phone

import (
	"errors"
	"regexp"
)

const (
	regular = "^1[3456789]{1}\\d{9}$"
)

//
//  VerifyPhone
//  @Description: 校验手机格式
//  @param phone
//  @return err
//
func VerifyPhone(phone string) (err error) {
	reg := regexp.MustCompile(regular)
	result := reg.MatchString(phone)

	if !result {
		return errors.New("VerifyEnterprisePhoneError")
	}

	return nil
}
