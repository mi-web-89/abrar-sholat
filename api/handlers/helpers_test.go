package handlers_test

import appjwt "github.com/mi-web-89/abrar-sholat/pkg/jwt"

func testJWTConfig() appjwt.Config {
	return appjwt.Config{
		SecretKey:       "test-secret-key-at-least-32-bytes-long",
		ExpiresDuration: 60,
	}
}
