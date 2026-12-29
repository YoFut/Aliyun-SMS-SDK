# M5-S01 独立短信消费者

基线 e8d12fd，Git 标签 v0.2.2，Go 1.26.9。仓库为 YoFut/Aliyun-SMS-SDK，
标签内 go.mod 仍声明 github.com/YoFut/Aliyun-SMS。应用代码必须导入
`github.com/YoFut/Aliyun-SMS/sms`，由最终应用的 go.mod 指定实际下载仓库。
依赖模块的 replace 不会自动传递到主模块。不要另用带 SDK 后缀的包路径再导入一遍。

~~~go
require github.com/YoFut/Aliyun-SMS v0.2.2

replace github.com/YoFut/Aliyun-SMS => github.com/YoFut/Aliyun-SMS-SDK v0.2.2
~~~

此示例锁定远端标签，不依赖相邻源码或本机绝对路径。模块内容校验和
`h1:EoCqm4qzcAI26YCCABsFc6IAGUnKgyEdMV1dR0BYWy0=`，同时核对 go.sum。
正式消费前由维护者确认版本准入，升级时同步复核 require、replace 及校验和。
使用已获仓库读取权限的 Git 环境，无需短信凭据。在本目录的独立 PowerShell 会话执行：

~~~powershell
$env:GOWORK='off'
$env:GOPRIVATE='github.com/YoFut/*'
go mod download
go mod verify
go list -m github.com/YoFut/Aliyun-SMS
go build -mod=readonly ./...
go vet -mod=readonly ./...
go test -mod=readonly -count=1 -v ./...
~~~

根目录 go test ./... 不跨越嵌套模块，须单独执行上述检查。可只复制本目录到空目录再执行。
如 Git 未授权，先解决读取权限，不把令牌写入 go.mod。测试通过 WithClient 注入内存传输，
使用实际 dysmsapi v5.6.0 请求编码，核对单一号码、签名、模板、保留前导零的 JSON 字符串和 OutId。
不调用真实供应商。合成签名与模板不能发布。

## 单次发送与处置

以 send_test.go 的 TestSendOne 为可运行调用示例。服务端生成非敏感的请求标识，先以唯一业务键
持久化待发送意图，再由唯一执行者调用 SendOne。一个目标、六位数字是此示例的输入约束。
不调用自动生成验证码的接口，验证码生成、校验与生命周期仍归身份服务。号码合法性另由业务层确认。

| 判据 | 状态 | 下一步 |
|---|---|---|
| Code=OK 且 BizID 非空 | accepted | 仅表示请求受理，不能当作送达或身份验证成功 |
| 本地输入拒绝或 ErrPhoneNumbersInvalid | invalid | 修正输入；提交前已取消则终止当前请求 |
| ErrSignNotFound、ErrTemplateNotFound、ErrSignatureNotMatch | configuration | 维护者核对模板、签名和使用范围 |
| ErrDailyQuotaExceeded | limited | 包含业务频控，按服务端冷却策略处理 |
| 传输失败、超时、空回执、ErrService、未知业务码 | unknown | 保留未决，禁止自动重发 |

HTTP 成功仍要判定业务码。OutId 用于关联，不能假定供应商去重。进程中断或超时后，应从未决记录
开始按授权核对供应商回执，无法核实则保持未决。不得由队列重新投递直接触发第二次发送。
示例不实现分布式去重、真实回执查询或生产日志采集。适配层仅记录固定结果枚举，不打印 URL、
请求、上游错误文本、凭据、号码或验证码。测试对完整日志做精确相等断言，包含上游消息回显负例。
真实网络、供应商限流周期及送达率未测。
