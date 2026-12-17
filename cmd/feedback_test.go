package cmd

import "testing"

func TestRedactSecrets(t *testing.T) {
	const apiToken = "configured-token-value " // the space is not sent either
	const jwt = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnbmF0dXJl"
	for _, tt := range []struct{ in, want string }{
		{"sent configured-token-value twice: configured-token-value", "sent [redacted] twice: [redacted]"},
		{"the sign-in gave " + jwt + ".", "the sign-in gave [redacted]."},
		{"eyJhbGciOiJkaXIifQ..aXY.Y2lwaGVy.dGFn failed", "[redacted] failed"},
		{"-H 'Authorization: Bearer abc123def456' fails", "-H 'Authorization: Bearer [redacted]' fails"},
		{"authorization: bearer 12|AbCdEfGh fails", "authorization: bearer [redacted] fails"},
		{"eyAiYWxnIjogIkhTMjU2IiB9.eyJzdWIiOiIxIn0.c2ln failed", "[redacted] failed"},
		{"Authorization: Bearer ABCD-efgh_IJKL-mnop fails", "Authorization: Bearer [redacted] fails"},
		{"TOKEN=Bearer abc123def456 fails", "TOKEN=[redacted] [redacted] fails"},
		{"TOKEN=Bearer\n  abc123def456 fails", "TOKEN=[redacted]\n  [redacted] fails"},
		{"TOKEN_TYPE=Bearer fails on Windows", "TOKEN_TYPE=[redacted] fails on Windows"},
		{`token_type=Bearer client_secret="two words" fails`, "token_type=[redacted] [redacted] fails"},
		{"AUTH_TYPE=Bearer\nDATABASE_PASSWORD=\"two words\"", "AUTH_TYPE=Bearer\n[redacted]"},
		{"Authorization: Bearer\n  abc123def456 fails", "Authorization: Bearer\n  [redacted] fails"},
		{"A_TOKEN=x;B_TOKEN=Bearer abc123def456 fails", "A_TOKEN=[redacted] [redacted] fails"},
		{"-d token=x;Authorization:Bearer abc123def456 fails", "-d token=[redacted] [redacted] fails"},
		{"Bearer DB_PASSWORD='two words' fails", "Bearer [redacted] fails"},
		{"Authorization: Bearer ABCD-efgh_IJKL fails", "Authorization: Bearer [redacted] fails"},
		{"DB_PASSWORD=hunter2 is ignored", "DB_PASSWORD=[redacted] is ignored"},
		{"DB_PASSWORD=it's broken", "DB_PASSWORD=[redacted] broken"},
		{`DB_PASSWORD="two \" words" is ignored`, "DB_PASSWORD=[redacted] is ignored"},
		{"DB_PASSWORD='two words' is ignored", "DB_PASSWORD=[redacted] is ignored"},
		{"DB_PASSWORD=\"never closed\nnext line", "DB_PASSWORD=[redacted]\nnext line"},
		{`I set "DB_PASSWORD=hunter2" and then "PORT=1"`, `I set "DB_PASSWORD=[redacted]" and then "PORT=1"`},
		{`API_KEY=x;DB_PASSWORD="two words" is ignored`, "API_KEY=[redacted] is ignored"},
		{`API_KEY=;DB_PASSWORD="two words" is ignored`, "API_KEY=[redacted] is ignored"},
		{`A_TOKEN=x|B_TOKEN="two words" is ignored`, "A_TOKEN=[redacted] is ignored"},
		{`A_TOKEN=x;B_TOKEN="never closed`, "A_TOKEN=[redacted]"},
		{`I set "API_KEY=YWJjZA==" and then "PORT=1"`, `I set "API_KEY=[redacted]" and then "PORT=1"`},
		{`API_KEY="x",DB_PASSWORD='two words' is ignored`, "API_KEY=[redacted] is ignored"},
		{`run -e "DB_PASSWORD=two words" app`, `run -e "DB_PASSWORD=[redacted]" app`},
		{`run -e 'DB_PASSWORD=two words' app`, `run -e 'DB_PASSWORD=[redacted]' app`},
		{"`TOKEN=abc` is printed", "`TOKEN=[redacted]` is printed"},
		{`"DB_PASSWORD="two words"" is printed`, `"DB_PASSWORD=[redacted]" is printed`},
		{`{"username":"u1","password":"two \" words","port":1}`, `{"username":"u1","password":"[redacted]","port":1}`},
		{`api_token = "abc123" in main.tf`, `api_token = "[redacted]" in main.tf`},
		{"--password=hunter2 client.secret=x API-KEY=y apikey=z", "--password=[redacted] client.secret=[redacted] API-KEY=[redacted] apikey=[redacted]"},
	} {
		if got := redactSecrets(tt.in, apiToken); got != tt.want {
			t.Errorf("redactSecrets(%q)\n got %q\nwant %q", tt.in, got, tt.want)
		}
	}

	for _, in := range []string{
		"my token expired",
		"invalid token: Unauthenticated",
		"--password should be optional",
		"bearer authentication is undocumented",
		"Is Bearer case-insensitive?",
		"a bearer misconfiguration is confusing",
		"-H 'Authorization: Bearer $HOSTINGER_API_TOKEN' works",
		"it checks token==null and password === ''",
		"DB_PASSWORD= is empty",
		`the "DB_PASSWORD=" prefix is shown twice`,
		"it prints 'token=' but nothing after it, the docs say otherwise",
		"`TOKEN=` is printed",
		`invalid token: "Unauthenticated"`,
		`token == "x" and password != "y"`,
		`{"token": null, "errors": {"password": ["The password field is required."]}}`,
		"Authorization: Bearer\nContent-Type: application/json",
		"KeyJson.parse.value is undefined",
		"PORT=3000 is ignored",
	} {
		if got := redactSecrets(in, apiToken); got != in {
			t.Errorf("redactSecrets(%q) = %q, want it unchanged", in, got)
		}
		if got := redactSecrets(in, ""); got != in {
			t.Errorf("redactSecrets(%q) without an API token = %q, want it unchanged", in, got)
		}
	}
}
