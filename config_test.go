package jwt_test

import (
	"testing"

	"github.com/rockefeller-noah/jwt"
)

func TestJwtConf_ToOptions(t *testing.T) {
	conf := jwt.JwtConf{
		AccessSecret:  "secret",
		AccessExpire:  3600,
		RefreshExpire: 7200,
	}

	auth, err := jwt.NewJWT(append(conf.ToOptions(), jwt.WithIssuer("backend"))...)
	if err != nil {
		t.Fatal(err)
	}

	token, err := auth.GenerateToken("1")
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("%+v", token)

	payload, err := auth.ParseToken(token.Token)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("%+v", payload)
}
