package redis

import (
	"fmt"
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
