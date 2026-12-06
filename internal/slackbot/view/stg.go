package view

import (
	"fmt"

	"github.com/slack-go/slack"

	"github.com/cloudnativedaysjp/seaman/internal/slackbot/api"
)

func StgConfirmation(action string) slack.Msg {
	result, _ := stgConfirmation(action)
	return result
}

func stgConfirmation(action string) (slack.Msg, error) {
	var text, actionId string
	switch action {
	case api.CallbackValueStg_Sleep:
		text = "stg を *縮退（sleep）* します。ECS のタスクを 0 にし、RDS を停止します。データは残ります。OK?"
		actionId = api.ActIdStg_SleepOK
	default:
		text = "stg を *復帰（wake）* します。RDS を起動し、ECS のタスクを元に戻します（10 分ほどかかります）。OK?"
		actionId = api.ActIdStg_WakeOK
	}
	return castFromMapToMsg(map[string]any{
		"attachments": []any{
			map[string]any{
				"color": colorLightGray,
				"blocks": []any{
					map[string]any{
						"type": "section",
						"text": map[string]any{
							"type": "mrkdwn",
							"text": text,
						},
					},
					map[string]any{
						"type": "actions",
						"elements": []any{
							map[string]any{
								"type": "button",
								"text": map[string]any{
									"type": "plain_text",
									"text": "OK",
								},
								"action_id": actionId,
								"value":     action,
							},
							map[string]any{
								"type": "button",
								"text": map[string]any{
									"type": "plain_text",
									"text": "Cancel",
								},
								"action_id": api.ActIdCommon_Cancel,
								"style":     "danger",
							},
						},
					},
				},
			},
		},
	})
}

func StgDispatched(action, userId, runsUrl string) slack.Msg {
	result, _ := stgDispatched(action, userId, runsUrl)
	return result
}

func stgDispatched(action, userId, runsUrl string) (slack.Msg, error) {
	return castFromMapToMsg(map[string]any{
		"attachments": []any{
			map[string]any{
				"color": colorDeepSkyBlue,
				"blocks": []any{
					map[string]any{
						"type": "section",
						"text": map[string]any{
							"type": "mrkdwn",
							"text": fmt.Sprintf("<@%s> が stg の *%s* を依頼しました。進み具合は <%s|GitHub Actions> で確認できます。",
								userId, action, runsUrl),
						},
					},
				},
			},
		},
	})
}

func StgStatus(sleeping bool, runsUrl string) slack.Msg {
	result, _ := stgStatus(sleeping, runsUrl)
	return result
}

func stgStatus(sleeping bool, runsUrl string) (slack.Msg, error) {
	state := "稼働中（awake）"
	if sleeping {
		state = "縮退中（sleep）"
	}
	return castFromMapToMsg(map[string]any{
		"blocks": []any{
			map[string]any{
				"type": "section",
				"text": map[string]any{
					"type": "mrkdwn",
					"text": fmt.Sprintf("stg は *%s* です。直近の操作は <%s|GitHub Actions> で確認できます。", state, runsUrl),
				},
			},
		},
	})
}

func StgNotAllowedChannel(messageTs string) slack.Msg {
	return InvalidArguments(messageTs, "このチャンネルでは stg コマンドを使えません")
}
