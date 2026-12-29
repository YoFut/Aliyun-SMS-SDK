// 外部消费者回归。执行 go test -count=1 ./...，传输端口仅在内存里应答。
package consumer

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/YoFut/Aliyun-SMS/sms"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	api "github.com/alibabacloud-go/dysmsapi-20170525/v5/client"
	"github.com/alibabacloud-go/tea/tea"
)

type transport struct {
	t     *testing.T
	code  string
	calls int
}

// Call 拦截真实 SDK 编码的请求，响应包含故意植入的合成敏感信息。
func (f *transport) Call(r *http.Request, _ *http.Transport) (*http.Response, error) {
	f.calls++
	form := r.URL.Query()
	for k, v := range map[string]string{
		"PhoneNumbers": "10000000000", "SignName": "演示签名", "TemplateCode": "SMS_DEMO",
		"TemplateParam": `{"code":"012345"}`, "OutId": "case-1",
	} {
		if len(form[k]) != 1 || form.Get(k) != v {
			f.t.Fatalf("字段不符 %s", k)
		}
	}
	if f.code == "timeout" {
		return nil, context.DeadlineExceeded
	}
	body := `{"Code":"` + f.code + `","Message":"10000000000 012345 fake-secret","BizId":"demo"}`
	if f.code == "empty" {
		body = `{"Code":"OK"}`
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}

// TestSendOne 验证业务拒绝和传输不确定时均不会重投，且仅记录安全状态。
func TestSendOne(t *testing.T) {
	for code, want := range map[string]string{
		"OK": Accepted, "isv.MOBILE_NUMBER_ILLEGAL": Invalid, "isv.SMS_SIGN_ILLEGAL": Configuration,
		"isv.SMS_TEMPLATE_ILLEGAL": Configuration, "isv.SMS_SIGNATURE_SCENE_ILLEGAL": Configuration,
		"isv.BUSINESS_LIMIT_CONTROL": Limited, "timeout": Unknown, "new-code": Unknown, "empty": Unknown, "": Unknown,
	} {
		t.Run("响应_"+code, func(t *testing.T) {
			raw, err := api.NewClient(&openapi.Config{Endpoint: tea.String("sms.invalid"), AccessKeyId: tea.String("fake-id"), AccessKeySecret: tea.String("fake-secret")})
			if err != nil {
				t.Fatal("合成客户端初始化失败")
			}
			fake := &transport{t: t, code: code}
			raw.HttpClient = fake
			client, err := sms.NewClient(sms.WithClient(raw))
			if err != nil {
				t.Fatal("注入失败")
			}
			var log bytes.Buffer
			got := SendOne(context.Background(), client, "10000000000", "012345", "case-1", &log)
			if got != want || fake.calls != 1 || log.String() != "sms="+want+"\n" {
				t.Fatalf("状态、次数或日志不符 %s %d", got, fake.calls)
			}
			if SendOne(context.Background(), client, "10000000000,10000000001", "012345", "case-2", nil) != Invalid || fake.calls != 1 {
				t.Fatal("多目标未拒绝")
			}
		})
	}
}
