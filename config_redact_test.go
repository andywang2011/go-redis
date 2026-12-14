package redis

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestConfigStringMasksSecrets(t *testing.T) {
	c := Config{Address: "r:6379", Password: "s3cr3t-pw", SentinelPassword: "sent-pw-5", Key: "KEYPEM-xyz"}
	for _, got := range []string{c.String(), fmt.Sprintf("%v", c), fmt.Sprintf("%+v", c), fmt.Sprintf("%#v", c), fmt.Sprintf("%v", &c)} {
		for _, secret := range []string{"s3cr3t-pw", "sent-pw-5", "KEYPEM-xyz"} {
			if strings.Contains(got, secret) {
				t.Fatalf("secret %q leaked: %s", secret, got)
			}
		}
	}
}

func TestConfigNeverPrintsPasswordInAnyLogFormat(t *testing.T) {
	c := Config{Address: "a:1", Password: "pw-secret", SentinelPassword: "sp-secret", Key: "KEY-PEM", AllowInsecure: true}
	var text, js strings.Builder
	slog.New(slog.NewTextHandler(&text, nil)).Info("c", "config", c)
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	for _, out := range []string{fmt.Sprintf("%v %+v %#v", c, c, c), text.String(), js.String()} {
		for _, s := range []string{"pw-secret", "sp-secret", "KEY-PEM"} {
			if strings.Contains(out, s) {
				t.Fatalf("%q leaked: %s", s, out)
			}
		}
	}
}
