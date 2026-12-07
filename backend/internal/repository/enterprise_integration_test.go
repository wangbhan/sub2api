//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestEnterpriseSharedBalanceMembershipAndLedger(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	repo := newAPIKeyRepositoryWithSQL(client, integrationDB)
	billing := NewUsageBillingRepository(client, integrationDB)
	createUser := func(balance float64) *service.User {
		return mustCreateUser(t, client, &service.User{Email: uuid.NewString() + "@example.com", PasswordHash: "hash", Balance: balance})
	}
	owner, first, second := createUser(100), createUser(10), createUser(20)
	group := mustCreateGroup(t, client, &service.Group{Name: uuid.NewString(), Platform: service.PlatformOpenAI})
	subscription := mustCreateGroup(t, client, &service.Group{
		Name: uuid.NewString(), Platform: service.PlatformOpenAI, SubscriptionType: service.SubscriptionTypeSubscription,
	})
	require.NoError(t, repo.CreateEnterprise(ctx, owner.ID, "Enterprise"))
	require.ErrorIs(t, repo.SetEnterpriseGroup(ctx, owner.ID, subscription.ID, true), service.ErrEnterpriseAccess)
	require.NoError(t, repo.SetEnterpriseGroup(ctx, owner.ID, group.ID, true))
	invite := func(member *service.User) {
		hash := uuid.NewString()
		require.NoError(t, repo.CreateEnterpriseInvite(ctx, owner.ID, member.Email, hash, time.Now().Add(time.Hour)))
		require.ErrorIs(t, repo.AcceptEnterpriseInvite(ctx, owner.ID, hash), service.ErrEnterpriseInvite)
		require.NoError(t, repo.AcceptEnterpriseInvite(ctx, member.ID, hash))
		require.ErrorIs(t, repo.AcceptEnterpriseInvite(ctx, member.ID, hash), service.ErrEnterpriseInvite)
	}
	invite(first)
	invite(second)
	require.ErrorIs(t, repo.CreateEnterprise(ctx, first.ID, "Other"), service.ErrEnterpriseMembership)
	require.ErrorIs(t, repo.SetEnterpriseGroup(ctx, first.ID, group.ID, false), service.ErrEnterpriseAccess)

	createKey := func(member *service.User) *service.APIKey {
		key := &service.APIKey{
			Key: "sk-ent.v1." + uuid.NewString(), Name: "enterprise", GroupID: &group.ID,
			UserID: member.ID, Status: service.StatusActive, Group: group,
		}
		require.NoError(t, repo.Create(ctx, key))
		payer, err := repo.ResolveEnterprisePayer(ctx, key)
		require.NoError(t, err)
		require.Equal(t, owner.ID, payer.ID)
		return key
	}
	firstKey, secondKey := createKey(first), createKey(second)
	command := func(key *service.APIKey, cost float64) *service.UsageBillingCommand {
		return &service.UsageBillingCommand{
			RequestID: uuid.NewString(), APIKeyID: key.ID, UserID: key.UserID,
			PayerUserID: owner.ID, EnterpriseID: key.EnterpriseID, BalanceCost: cost, Model: "test-model",
		}
	}
	firstCommand, secondCommand := command(firstKey, 8), command(secondKey, 12)
	results := make(chan error, 2)
	for _, current := range []*service.UsageBillingCommand{firstCommand, secondCommand} {
		go func() {
			_, err := billing.Apply(ctx, current)
			results <- err
		}()
	}
	require.NoError(t, <-results)
	require.NoError(t, <-results)
	duplicate, err := billing.Apply(ctx, firstCommand)
	require.NoError(t, err)
	require.False(t, duplicate.Applied)

	ownerView, err := repo.GetEnterpriseDashboard(ctx, owner.ID, 0)
	require.NoError(t, err)
	require.Len(t, ownerView.Totals, 2)
	require.Len(t, ownerView.Charges, 2)
	require.NotNil(t, ownerView.Enterprise.Balance)
	require.InDelta(t, 80, *ownerView.Enterprise.Balance, 0.000001)
	firstView, err := repo.GetEnterpriseDashboard(ctx, first.ID, 0)
	require.NoError(t, err)
	require.Nil(t, firstView.Enterprise.Balance)
	require.Empty(t, firstView.Members)
	require.Len(t, firstView.Charges, 1)
	require.Equal(t, first.ID, firstView.Charges[0].UserID)
	uncharged, err := client.User.Get(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, 10.0, uncharged.Balance)
	var firstMembership int64
	for _, row := range ownerView.Members {
		if row.UserID == first.ID {
			firstMembership = row.ID
		}
	}
	require.NotZero(t, firstMembership)
	require.ErrorIs(t, repo.SetEnterpriseMemberStatus(ctx, second.ID, firstMembership, "disabled"), service.ErrEnterpriseAccess)
	require.NoError(t, repo.SetEnterpriseMemberStatus(ctx, owner.ID, firstMembership, "disabled"))
	_, err = repo.ResolveEnterprisePayer(ctx, firstKey)
	require.ErrorIs(t, err, service.ErrEnterpriseAccess)
	_, err = billing.Apply(ctx, command(firstKey, 1))
	require.NoError(t, err)
	require.NoError(t, repo.SetEnterpriseMemberStatus(ctx, owner.ID, firstMembership, "removed"))
	invite(first)
	_, err = repo.ResolveEnterprisePayer(ctx, firstKey)
	require.ErrorIs(t, err, service.ErrEnterpriseAccess)

	t.Run("dashboard reads one billing snapshot", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		const newCharges = 20
		writeDone := make(chan error, 1)
		go func() {
			for range newCharges {
				if _, err := billing.Apply(ctx, command(secondKey, 1)); err != nil {
					writeDone <- err
					return
				}
			}
			writeDone <- nil
		}()

		for {
			select {
			case err := <-writeDone:
				require.NoError(t, err)
			default:
			}
			dashboard, err := repo.GetEnterpriseDashboard(ctx, owner.ID, 0)
			require.NoError(t, err)
			var ledgerCost, totalsCost float64
			for _, charge := range dashboard.Charges {
				ledgerCost += charge.Cost
			}
			for _, total := range dashboard.Totals {
				totalsCost += total.Cost
			}
			require.NotNil(t, dashboard.Enterprise.Balance)
			require.Equal(t, 100-ledgerCost, *dashboard.Enterprise.Balance)
			require.Equal(t, ledgerCost, totalsCost)
			if len(dashboard.Charges) == 3+newCharges {
				return
			}
		}
	})
}
