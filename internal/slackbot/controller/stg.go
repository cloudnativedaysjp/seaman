package controller

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
	"github.com/slack-go/slack/socketmode"
	"golang.org/x/exp/slog"
	"golang.org/x/xerrors"

	"github.com/cloudnativedaysjp/seaman/internal/infra/githubactions"
	infra_slack "github.com/cloudnativedaysjp/seaman/internal/infra/slack"
	"github.com/cloudnativedaysjp/seaman/internal/slackbot/api"
	"github.com/cloudnativedaysjp/seaman/internal/slackbot/view"
	"github.com/cloudnativedaysjp/seaman/pkg/utils"
)

// StgTarget は stg の縮退・復帰を行うワークフローの場所
type StgTarget struct {
	Org             string
	Repo            string
	Workflow        string
	Ref             string
	SleepFile       string
	AllowedChannels []string
}

func (t StgTarget) runsUrl() string {
	return fmt.Sprintf("https://github.com/%s/%s/actions/workflows/%s", t.Org, t.Repo, t.Workflow)
}

// StgController は stg の縮退（sleep）と復帰（wake）を受け付ける。
// 実処理は dreamkast-infra の stg-sleep.yml が行い、ここではそれを workflow_dispatch で起動するだけ。
type StgController struct {
	slackFactory infra_slack.SlackClientFactory
	actions      githubactions.Client
	target       StgTarget
	log          *slog.Logger
}

func NewStgController(
	logger *slog.Logger,
	slackFactory infra_slack.SlackClientFactory,
	actions githubactions.Client,
	target StgTarget,
) *StgController {
	return &StgController{slackFactory, actions, target, logger}
}

func (c *StgController) allowed(channelId string) bool {
	return len(c.target.AllowedChannels) == 0 || slices.Contains(c.target.AllowedChannels, channelId)
}

func (c *StgController) ConfirmSleep(ctx context.Context, ev *slackevents.AppMentionEvent, client *socketmode.Client) error {
	return c.confirm(ctx, ev, client, api.CallbackValueStg_Sleep)
}

func (c *StgController) ConfirmWake(ctx context.Context, ev *slackevents.AppMentionEvent, client *socketmode.Client) error {
	return c.confirm(ctx, ev, client, api.CallbackValueStg_Wake)
}

func (c *StgController) confirm(ctx context.Context, ev *slackevents.AppMentionEvent, client *socketmode.Client, action string) error {
	channelId := ev.Channel
	messageTs := ev.TimeStamp
	sc, err := c.slackFactory.New(client.Client)
	if err != nil {
		return xerrors.Errorf("failed to initialize Slack client: %w", err)
	}
	if !c.allowed(channelId) {
		_ = sc.PostMessage(ctx, channelId, view.StgNotAllowedChannel(messageTs))
		return nil
	}
	if err := sc.PostMessage(ctx, channelId, view.StgConfirmation(action)); err != nil {
		_ = sc.PostMessage(ctx, channelId, view.SomethingIsWrong(messageTs))
		return xerrors.Errorf("failed to post message: %w", err)
	}
	return nil
}

func (c *StgController) Dispatch(ctx context.Context, interaction slack.InteractionCallback, client *socketmode.Client) error {
	channelId := interaction.Container.ChannelID
	messageTs := interaction.Container.MessageTs
	sc, err := c.slackFactory.New(client.Client)
	if err != nil {
		return xerrors.Errorf("failed to initialize Slack client: %w", err)
	}
	if !c.allowed(channelId) {
		_ = sc.UpdateMessage(ctx, channelId, messageTs, view.StgNotAllowedChannel(messageTs))
		return nil
	}

	action := utils.GetCallbackValueOnButton(interaction)
	if action != api.CallbackValueStg_Sleep && action != api.CallbackValueStg_Wake {
		_ = sc.UpdateMessage(ctx, channelId, messageTs, view.SomethingIsWrong(messageTs))
		return xerrors.Errorf("unexpected callback value: %s", action)
	}
	requestedBy := interaction.User.Name
	if requestedBy == "" {
		requestedBy = interaction.User.ID
	}
	if err := c.actions.DispatchWorkflow(ctx, c.target.Org, c.target.Repo, c.target.Workflow, c.target.Ref,
		map[string]string{"action": action, "requested_by": requestedBy},
	); err != nil {
		_ = sc.UpdateMessage(ctx, channelId, messageTs, view.SomethingIsWrong(messageTs))
		return xerrors.Errorf("failed to dispatch workflow: %w", err)
	}
	if err := sc.UpdateMessage(ctx, channelId, messageTs,
		view.StgDispatched(action, interaction.User.ID, c.target.runsUrl()),
	); err != nil {
		return xerrors.Errorf("failed to update message: %w", err)
	}
	return nil
}

func (c *StgController) ShowStatus(ctx context.Context, ev *slackevents.AppMentionEvent, client *socketmode.Client) error {
	channelId := ev.Channel
	messageTs := ev.TimeStamp
	sc, err := c.slackFactory.New(client.Client)
	if err != nil {
		return xerrors.Errorf("failed to initialize Slack client: %w", err)
	}
	content, err := c.actions.GetFileContent(ctx, c.target.Org, c.target.Repo, c.target.SleepFile, c.target.Ref)
	if err != nil {
		_ = sc.PostMessage(ctx, channelId, view.SomethingIsWrong(messageTs))
		return xerrors.Errorf("failed to get %s: %w", c.target.SleepFile, err)
	}
	sleeping := strings.TrimSpace(content) == "true"
	if err := sc.PostMessage(ctx, channelId, view.StgStatus(sleeping, c.target.runsUrl())); err != nil {
		_ = sc.PostMessage(ctx, channelId, view.SomethingIsWrong(messageTs))
		return xerrors.Errorf("failed to post message: %w", err)
	}
	return nil
}
