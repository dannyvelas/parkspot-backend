package config

type TokenConfig struct {
	AccessSecret  string
	RefreshSecret string
	ResetSecret   string
}

func newTokenConfig() TokenConfig {
	return TokenConfig{
		AccessSecret:  readEnvString("TOKEN_ACCESSSECRET", "accessSecret"),
		RefreshSecret: readEnvString("TOKEN_REFRESHSECRET", "refreshSecret"),
		ResetSecret:   readEnvString("TOKEN_RESETSECRET", "resetSecret"),
	}
}
