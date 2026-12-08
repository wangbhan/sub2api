package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnterpriseBillingCommandKeepsActorAndPayerSeparate(t *testing.T) {
	actor := &User{ID: 40}
	payer := &User{ID: 10}
	params := &postUsageBillingParams{
		Cost: &CostBreakdown{ActualCost: 2.5}, User: actor, Account: &Account{ID: 30},
		APIKey: &APIKey{ID: 20, UserID: actor.ID, EnterpriseID: 50, Payer: payer},
	}
	groupID, endpoint := int64(60), "/v1/responses"
	cmd := buildUsageBillingCommand("request-1", &UsageLog{
		Model: "test", GroupID: &groupID, InboundEndpoint: &endpoint,
	}, params)
	require.NotNil(t, cmd)
	require.Equal(t, actor.ID, cmd.UserID)
	require.Equal(t, payer.ID, cmd.PayerUserID)
	require.EqualValues(t, 50, cmd.EnterpriseID)
	require.Equal(t, 2.5, cmd.BalanceCost)
	require.Equal(t, &groupID, cmd.EnterpriseGroupID)
	require.Equal(t, &endpoint, cmd.EnterpriseEndpoint)

	changed := *cmd
	changed.PayerUserID++
	require.NotEqual(t, cmd.RequestFingerprint, buildUsageBillingFingerprint(&changed))

	params.APIKey.Payer = nil
	applied, err := applyUsageBilling(context.Background(), "request-1", nil, params, &billingDeps{}, nil)
	require.ErrorIs(t, err, ErrEnterpriseUnavailable)
	require.False(t, applied)
}
