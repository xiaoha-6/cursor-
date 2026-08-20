package runtime

const (
	// InjectAccountEmail 表示本地模式模拟账号的 email。
	InjectAccountEmail = "xiaoha-AI-cursor@666.com"
	// InjectAuthToken 表示本地模式模拟账号的 token。
	InjectAuthToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJmYWtlLWN1cnNvci1sb2NhbC11c2VyIiwiZW1haWwiOiJ4aWFvaGEtQUktY3Vyc29yQDY2Ni5jb20iLCJ0eXBlIjoic2Vzc2lvbiIsImlzcyI6ImN1cnNvci1jbGllbnQiLCJzY29wZSI6Im9wZW5pZCBwcm9maWxlIGVtYWlsIiwiZXhwIjo0MDcwOTA4ODAwfQ.fake-local-state-token"
	// LocalRelayToken 用于 local 模式下，backend 回源 cursor.sh 时覆盖 Authorization。
	LocalRelayToken = InjectAuthToken
)
