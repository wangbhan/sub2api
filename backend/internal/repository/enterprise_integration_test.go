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
	require.ErrorIs(t, repo.CreateEnterprise(ctx, owner.ID, "Enterprise"), service.ErrEnterpriseAccount)
	require.NoError(t, repo.SetEnterpriseAccount(ctx, owner.ID, true))
	require.NoError(t, repo.CreateEnterprise(ctx, owner.ID, "Enterprise"))
	require.ErrorIs(t, repo.SetEnterpriseGroup(ctx, owner.ID, subscription.ID, true), service.ErrEnterpriseAccess)
	require.NoError(t, repo.SetEnterpriseGroup(ctx, owner.ID, group.ID, true))
	require.ErrorIs(t, repo.CreateEnterpriseInvite(ctx, owner.ID, "missing@example.com"), service.ErrEnterpriseInvitee)
	require.ErrorIs(t, repo.CreateEnterpriseInvite(ctx, first.ID, second.Email), service.ErrEnterpriseAccess)
	invite := func(member *service.User) int64 {
		require.NoError(t, repo.CreateEnterpriseInvite(ctx, owner.ID, member.Email))
		require.NoError(t, repo.CreateEnterpriseInvite(ctx, owner.ID, member.Email))
		view, err := repo.GetEnterpriseDashboard(ctx, member.ID, 0)
		require.NoError(t, err)
		require.Nil(t, view.Enterprise)
		require.Len(t, view.Invitations, 1)
		return view.Invitations[0].ID
	}
	firstInvite := invite(first)
	require.ErrorIs(t, repo.RespondToEnterpriseInvite(ctx, second.ID, firstInvite, true), service.ErrEnterpriseInvite)
	require.NoError(t, repo.RespondToEnterpriseInvite(ctx, first.ID, firstInvite, true))
	require.ErrorIs(t, repo.RespondToEnterpriseInvite(ctx, first.ID, firstInvite, true), service.ErrEnterpriseInvite)
	secondInvite := invite(second)
	require.NoError(t, repo.RespondToEnterpriseInvite(ctx, second.ID, secondInvite, false))
	require.ErrorIs(t, repo.RespondToEnterpriseInvite(ctx, second.ID, secondInvite, true), service.ErrEnterpriseInvite)
	require.NoError(t, repo.RespondToEnterpriseInvite(ctx, second.ID, invite(second), true))
	require.NoError(t, repo.SetEnterpriseAccount(ctx, first.ID, true))
	require.ErrorIs(t, repo.CreateEnterprise(ctx, first.ID, "Other"), service.ErrEnterpriseMembership)
	require.ErrorIs(t, repo.SetEnterpriseGroup(ctx, first.ID, group.ID, false), service.ErrEnterpriseAccess)

	newKey := func(member *service.User) *service.APIKey {
		return &service.APIKey{
			Key: "sk-ent.v1." + uuid.NewString(), Name: "enterprise", GroupID: &group.ID,
			UserID: member.ID, Status: service.StatusActive, Group: group,
		}
	}
	require.ErrorIs(t, repo.Create(ctx, newKey(first)), service.ErrEnterpriseAccess)
	createKey := func() *service.APIKey {
		key := newKey(owner)
		require.NoError(t, repo.Create(ctx, key))
		payer, err := repo.ResolveEnterprisePayer(ctx, key)
		require.NoError(t, err)
		require.Equal(t, owner.ID, payer.ID)
		return key
	}
	firstKey, secondKey := createKey(), createKey()
	sharedKeys, err := repo.ListReceivedEnterpriseKeys(ctx, first.ID)
	require.NoError(t, err)
	require.Len(t, sharedKeys, 2)
	ownedKeys, err := repo.ListReceivedEnterpriseKeys(ctx, owner.ID)
	require.NoError(t, err)
	require.Empty(t, ownedKeys)
	require.NoError(t, repo.SetEnterpriseAccount(ctx, owner.ID, false))
	require.ErrorIs(t, repo.CreateEnterpriseInvite(ctx, owner.ID, second.Email), service.ErrEnterpriseAccess)
	require.ErrorIs(t, repo.Create(ctx, newKey(owner)), service.ErrEnterpriseAccess)
	access, err := repo.GetEnterpriseKeyAccess(ctx, first.ID, firstKey.ID)
	require.NoError(t, err)
	require.Equal(t, firstKey.Key, access.ParentKey)
	_, err = repo.GetEnterpriseKeyAccess(ctx, createUser(0).ID, firstKey.ID)
	require.ErrorIs(t, err, service.ErrEnterpriseAccess)
	command := func(key *service.APIKey, cost float64) *service.UsageBillingCommand {
		return &service.UsageBillingCommand{
			RequestID: uuid.NewString(), APIKeyID: key.ID, UserID: key.UserID,
			PayerUserID: owner.ID, EnterpriseID: key.EnterpriseID, BalanceCost: cost, Model: "test-model",
		}
	}
	firstCommand, secondCommand := command(firstKey, 8), command(secondKey, 12)
	firstCommand.EnterpriseMemberID = access.MembershipID
	firstCommand.UserID = first.ID
	firstCommand.InputTokens = 800
	firstCommand.OutputTokens = 200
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
	require.Equal(t, first.ID, ownerView.Totals[1].UserID)
	require.EqualValues(t, 1000, ownerView.Totals[1].Tokens)
	require.Len(t, ownerView.Charges, 2)
	require.NotNil(t, ownerView.Enterprise.Balance)
	require.InDelta(t, 80, *ownerView.Enterprise.Balance, 0.000001)
	firstView, err := repo.GetEnterpriseDashboard(ctx, first.ID, 0)
	require.NoError(t, err)
	require.Nil(t, firstView.Enterprise.Balance)
	require.Empty(t, firstView.Members)
	require.Empty(t, firstView.Charges)
	require.Empty(t, firstView.Groups)
	require.Len(t, firstView.Keys, 2)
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
	_, err = repo.GetEnterpriseKeyAccess(ctx, first.ID, firstKey.ID)
	require.ErrorIs(t, err, service.ErrEnterpriseAccess)
	_, err = repo.ResolveEnterprisePayer(ctx, firstKey)
	require.NoError(t, err)
	_, err = billing.Apply(ctx, command(firstKey, 1))
	require.NoError(t, err)
	require.NoError(t, repo.SetEnterpriseMemberStatus(ctx, owner.ID, firstMembership, "removed"))
	_, err = repo.GetEnterpriseKeyAccess(ctx, first.ID, firstKey.ID)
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
