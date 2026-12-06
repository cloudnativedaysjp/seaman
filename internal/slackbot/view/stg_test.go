package view

import (
	"strings"
	"testing"

	"github.com/slack-go/slack"

	"github.com/cloudnativedaysjp/seaman/internal/slackbot/api"
)

func Test_stgConfirmation(t *testing.T) {
	for _, tt := range []struct {
		action   string
		actionId string
		word     string
	}{
		{api.CallbackValueStg_Sleep, api.ActIdStg_SleepOK, "縮退"},
		{api.CallbackValueStg_Wake, api.ActIdStg_WakeOK, "復帰"},
	} {
		t.Run(tt.action, func(t *testing.T) {
			got, err := stgConfirmation(tt.action)
			if err != nil {
				t.Fatal(err)
			}
			blocks := got.Attachments[0].Blocks.BlockSet
			if len(blocks) != 2 {
				t.Fatalf("len(blocks) = %d", len(blocks))
			}
			b, err := got.Attachments[0].Blocks.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			s := string(b)
			for _, want := range []string{tt.word, `"action_id":"` + tt.actionId + `"`, `"value":"` + tt.action + `"`, api.ActIdCommon_Cancel} {
				if !strings.Contains(s, want) {
					t.Errorf("%q not found in %s", want, s)
				}
			}
		})
	}
}

func Test_stgDispatched(t *testing.T) {
	got, err := stgDispatched("sleep", "U123", "https://github.com/org/repo/actions/workflows/stg-sleep.yml")
	if err != nil {
		t.Fatal(err)
	}
	text := got.Attachments[0].Blocks.BlockSet[0].(*slack.SectionBlock).Text.Text
	for _, want := range []string{"<@U123>", "*sleep*", "<https://github.com/org/repo/actions/workflows/stg-sleep.yml|GitHub Actions>"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q not found in %s", want, text)
		}
	}
}

func Test_stgStatus(t *testing.T) {
	for _, tt := range []struct {
		sleeping bool
		want     string
	}{
		{true, "縮退中"},
		{false, "稼働中"},
	} {
		got, err := stgStatus(tt.sleeping, "https://example.com")
		if err != nil {
			t.Fatal(err)
		}
		text := got.Blocks.BlockSet[0].(*slack.SectionBlock).Text.Text
		if !strings.Contains(text, tt.want) {
			t.Errorf("%q not found in %s", tt.want, text)
		}
	}
}
