package config

func AllowedOriginDNS() []string {
	return []string{
		"http://budgeting.test",
		"http://admin.budgeting.test",
		"https://budgeting.smartcodex.my.id",
		"http://202.10.47.104",
		"http://127.0.0.1:3000",
		"http://localhost:3000",
	}
}
