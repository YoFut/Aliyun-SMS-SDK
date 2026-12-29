// Package consumer 演示独立模块调用短信 SDK。仅由测试注入合成请求，不提供联网入口。
package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/YoFut/Aliyun-SMS/sms"
)

// 单次发送结果直接用于业务分支，不输出上游消息或请求。
const (
	Accepted      = "accepted"
	Invalid       = "invalid"
	Configuration = "configuration"
	Limited       = "limited"
	Unknown       = "unknown"
)

// SendOne 仅提交一个国内格式的模拟目标。调用者应先持久化请求意图，未知结果不得自动再投。
func SendOne(ctx context.Context, client *sms.Client, phone, code, outID string, log io.Writer) string {
	status := send(ctx, client, phone, code, outID)
	if log != nil {
		_, _ = io.WriteString(log, "sms="+status+"\n")
	}
	return status
}

// send 只使用已固定的演示签名和模板，不允许调用者提交任意模板 JSON。
func send(ctx context.Context, client *sms.Client, phone, code, outID string) string {
	if client == nil || ctx == nil || ctx.Err() != nil || len(phone) != 11 || len(code) != 6 ||
		strings.Trim(phone+code, "0123456789") != "" || strings.TrimSpace(outID) == "" {
		return Invalid
	}
	param, err := json.Marshal(map[string]string{"code": code})
	if err != nil {
		return Invalid
	}
	receipt, err := client.SendSMS(ctx, &sms.SendSMSInput{
		PhoneNumbers: phone, SignName: "演示签名", TemplateCode: "SMS_DEMO", TemplateParam: string(param), OutID: outID,
	})
	switch {
	case err == nil && receipt != nil && receipt.BizID != "":
		return Accepted
	case errors.Is(err, sms.ErrPhoneNumbersInvalid):
		return Invalid
	case errors.Is(err, sms.ErrSignNotFound), errors.Is(err, sms.ErrTemplateNotFound), errors.Is(err, sms.ErrSignatureNotMatch):
		return Configuration
	case errors.Is(err, sms.ErrDailyQuotaExceeded):
		return Limited
	default:
		return Unknown
	}
}
