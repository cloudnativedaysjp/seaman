package config

import (
	"encoding/json"
	"os"

	"github.com/creasty/defaults"
	"github.com/go-playground/validator/v10"
	"sigs.k8s.io/yaml"
)

var validate = validator.New()

func LoadConf(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	data = []byte(os.ExpandEnv(string(data)))
	js, err := yaml.YAMLToJSON(data)
	if err != nil {
		return nil, err
	}
	c := &Config{}
	if err := json.Unmarshal(js, c); err != nil {
		return nil, err
	}
	if err := defaults.Set(c); err != nil {
		return nil, err
	}
	if err := validate.Struct(c); err != nil {
		return nil, err
	}
	return c, nil
}

type Config struct {
	Debug         bool                `json:"debug"`
	StackTrace    bool                `json:"stacktrace"`
	Slack         SlackConfig         `json:"slack" validate:"required"`
	GitHub        GitHubConfig        `json:"github" validate:"required"`
	GitHubWebhook GitHubWebhookConfig `json:"githubWebhook" validate:"required"`
	Release       ReleaseConfig       `json:"release" validate:"required"`
	Emtec         EmtecConfig         `json:"emtec"`
	Stg           StgConfig           `json:"stg"`
}

// for each external service

type SlackConfig struct {
	BotToken string `json:"botToken" validate:"required"`
	AppToken string `json:"appToken" validate:"required"`
}

type GitHubConfig struct {
	Username    string `json:"username" validate:"required"`
	AccessToken string `json:"accessToken" validate:"required"`
}

type GitHubWebhookConfig struct {
	BindAddr string `json:"bindAddr" validate:"required"`
	Secret   string `json:"secret" validate:"required"`
}

// for each subcommand

type ReleaseConfig struct {
	Targets []ReleaseTarget `json:"targets" validate:"required"`
}

type ReleaseTarget struct {
	Url        string `json:"url" validate:"required"`
	BaseBranch string `json:"baseBranch" default:"main"`
}

type EmtecConfig struct {
	EndpointUrl string `json:"endpointUrl"`
}

// StgConfig は stg の縮退（sleep）と復帰（wake）の設定。
// 実処理は dreamkast-infra の stg-sleep.yml が行い、seaman はそれを workflow_dispatch で起動する。
type StgConfig struct {
	Enabled bool `json:"enabled"`
	// ワークフローがあるリポジトリ（org/repo）
	Repository string `json:"repository" default:"cloudnativedaysjp/dreamkast-infra"`
	Workflow   string `json:"workflow" default:"stg-sleep.yml"`
	Ref        string `json:"ref" default:"main"`
	// sleep 中かを表すファイル
	SleepFile string `json:"sleepFile" default:"ecspresso/stg/sleep.json"`
	// コマンドを受け付ける Slack のチャンネル ID。空ならどのチャンネルでも受け付ける
	AllowedChannels []string `json:"allowedChannels"`
}
