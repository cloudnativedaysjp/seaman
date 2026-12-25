package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConf_StgDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := `
slack:
  botToken: bot
  appToken: app
github:
  username: user
  accessToken: token
githubWebhook:
  bindAddr: ":8080"
  secret: secret
release:
  targets: []
stg:
  enabled: true
  allowedChannels: ["C123"]
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := LoadConf(path)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Stg.Enabled || c.Stg.Repository != "cloudnativedaysjp/dreamkast-infra" ||
		c.Stg.Workflow != "stg-sleep.yml" || c.Stg.Ref != "main" ||
		c.Stg.SleepFile != "ecspresso/stg/sleep.json" ||
		len(c.Stg.AllowedChannels) != 1 || c.Stg.AllowedChannels[0] != "C123" {
		t.Errorf("unexpected stg config: %+v", c.Stg)
	}
}
