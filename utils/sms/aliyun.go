/**
  @author Yeoman
  @date:2022/4/12
  @Description
*/
package sms

import (
	"fmt"
	"github.com/fastgoo/alisms-go"
)

type Config struct {
	Host            string
	AccessKeyId     string
	AccessKeySecret string
	SignName        string
}

//
//  EnterpriseSettleRemindSmsParam
//  @Description: 【额度提醒】尊敬的用户，您好！您的企业“name”充电钱包结算可用额度为“balance”。为保证您的企业员工和车辆的正常出行充电，建议您尽快为企业钱包进行充值。【快卜云平台】
//
type EnterpriseSettleRemindSmsParam struct {
	Host                      string `json:"host"`
	AccessKeyId               string `json:"accessKeyId"`
	AccessKeySecret           string `json:"accessKeySecret"`
	SignName                  string `json:"signName"`
	Content                   string `json:"content"`                   //发送内容
	EnterpriseRemindMobileTmp string `json:"enterpriseRemindMobileTmp"` //企业结算额度短信提醒模板 SMS_251835792
}

//
//  SendSms
//  @Description: 阿里云短信发送暂时没有记录Mysql日志
//  @param phone 手机号
//  @param code 验证码
//  @param number 模板ID
//  @return error
//
func SendSms(c Config, phone string, code string, number string) error {
	//return nil
	//组装发送的验证码
	code = fmt.Sprintf("{\"code\":\"%s\"}", code)
	//发送
	err := alisms.InitConfig(c.Host, c.AccessKeyId, c.AccessKeySecret, c.SignName).Send(phone, code, number)
	if err != nil {
		//发送失败，获取错误消息
		fmt.Errorf("短信发送失败！" + err.Error())
	}

	return err
}

//
//  XxJobSendSms
//  @Description:
//  @param c
//  @param phone
//  @param content
//  @param number
//  @return error
//
func XxJobSendSms(c *EnterpriseSettleRemindSmsParam, phone string, content, number string) error {
	//发送
	err := alisms.InitConfig(c.Host, c.AccessKeyId, c.AccessKeySecret, c.SignName).Send(phone, content, number)
	if err != nil {
		//发送失败，获取错误消息
		fmt.Errorf("短信发送失败！" + err.Error())
	}

	return err
}
