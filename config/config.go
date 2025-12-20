package config

import (
	"fmt"
	"os"
)

// Immich auth flow:
//   Simple API key + URL
//
// Beszel auth flow:
//   User + Password first used to grab short-lived token, then token is
//   refreshed every 5m and used in request. On application start, the user +
//   password is always used to request a token

var (
	ImmichApiKey   string
	ImmichHost     string
	BeszelHost     string
	BeszelUser     string
	BeszelPassword string
)

const (
	ErrorMsgSuffix    = "is empty"
	ImmichHostEnv     = "IMMICH_HOST"
	ImmichApiKeyEnv   = "IMMICH_API_KEY"
	BeszelHostEnv     = "BESZEL_HOST"
	BeszelUserEnv     = "BESZEL_USER"
	BeszelPasswordEnv = "BESZEL_PASSWORD"
)

func Parse() error {
	var ok bool

	ImmichHost, ok = os.LookupEnv(ImmichHostEnv)
	if !ok {
		return fmt.Errorf("%s %s", ImmichHostEnv, ErrorMsgSuffix)
	}

	ImmichApiKey, ok = os.LookupEnv(ImmichApiKeyEnv)
	if !ok {
		return fmt.Errorf("%s %s", ImmichApiKeyEnv, ErrorMsgSuffix)
	}

	BeszelHost, ok = os.LookupEnv(BeszelHostEnv)
	if !ok {
		return fmt.Errorf("%s %s", BeszelHostEnv, ErrorMsgSuffix)
	}

	BeszelUser, ok = os.LookupEnv(BeszelUserEnv)
	if !ok {
		return fmt.Errorf("%s %s", BeszelUserEnv, ErrorMsgSuffix)
	}

	BeszelPassword, ok = os.LookupEnv(BeszelPasswordEnv)
	if !ok {
		return fmt.Errorf("%s %s", BeszelPasswordEnv, ErrorMsgSuffix)
	}

	return nil
}
