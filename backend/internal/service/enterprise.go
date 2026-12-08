package service

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrEnterpriseUnavailable = infraerrors.Forbidden("ENTERPRISE_UNAVAILABLE", "Enterprise billing is unavailable")
	ErrEnterpriseAccess      = infraerrors.Forbidden("ENTERPRISE_ACCESS_DENIED", "Enterprise access is not available")
	ErrEnterpriseAccount     = infraerrors.Forbidden("ENTERPRISE_ACCOUNT_REQUIRED", "An administrator must enable enterprise account access")
	ErrEnterpriseMembership  = infraerrors.Conflict("ENTERPRISE_MEMBERSHIP_EXISTS", "Account already belongs to an enterprise")
	ErrEnterpriseInvite      = infraerrors.BadRequest("ENTERPRISE_INVALID_INVITE", "Invitation is invalid, expired, or intended for a different account")
	ErrEnterpriseInvitee     = infraerrors.NotFound("ENTERPRISE_INVITEE_NOT_FOUND", "No active account matches this email")
	ErrEnterpriseInput       = infraerrors.BadRequest("ENTERPRISE_INVALID_INPUT", "Invalid enterprise settings")
)

type EnterpriseInfo struct {
	ID          int64    `json:"id"`
	OwnerUserID int64    `json:"owner_user_id"`
	Name        string   `json:"name"`
	IsOwner     bool     `json:"is_owner"`
	Status      string   `json:"status"`
	Balance     *float64 `json:"balance,omitempty"`
}

type EnterpriseMember struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

type EnterpriseGroup struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
	Enabled  bool   `json:"enabled"`
	Eligible bool   `json:"eligible"`
}

type EnterpriseCharge struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Model     string    `json:"model"`
	Cost      float64   `json:"cost_usd"`
	Tokens    *int64    `json:"tokens"`
	Demo      bool      `json:"demo,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type EnterpriseUsageTotal struct {
	UserID   int64   `json:"user_id"`
	Requests int64   `json:"requests"`
	Cost     float64 `json:"cost_usd"`
	Tokens   int64   `json:"tokens"`
	Demo     bool    `json:"demo,omitempty"`
}

type EnterpriseUsageFilter struct {
	UserIDs  []int64
	Start    *time.Time
	End      *time.Time
	Timezone *time.Location
	Limit    int
	Offset   int
}

type EnterpriseUsageMetrics struct {
	Requests             int64   `json:"requests"`
	Cost                 float64 `json:"cost_usd"`
	Tokens               int64   `json:"tokens"`
	UnknownTokenRequests int64   `json:"unknown_token_requests"`
}

type EnterpriseMemberUsage struct {
	EnterpriseUsageMetrics
	UserID int64 `json:"user_id"`
	Demo   bool  `json:"demo,omitempty"`
}

type EnterpriseUsagePage struct {
	Name         string                  `json:"name"`
	Members      []EnterpriseMember      `json:"members"`
	Totals       []EnterpriseMemberUsage `json:"totals"`
	Actual       EnterpriseUsageMetrics  `json:"actual"`
	Demo         EnterpriseUsageMetrics  `json:"demo"`
	ActualCharts EnterpriseUsageCharts   `json:"actual_charts"`
	DemoCharts   EnterpriseUsageCharts   `json:"demo_charts"`
	Charges      []EnterpriseCharge      `json:"charges"`
	Total        int64                   `json:"total"`
}

type EnterpriseUsageChartPoint struct {
	Label    string  `json:"label"`
	GroupID  int64   `json:"group_id,omitempty"`
	Requests int64   `json:"requests"`
	Tokens   int64   `json:"total_tokens"`
	Cost     float64 `json:"actual_cost"`
}

type EnterpriseUsageCharts struct {
	Models    []EnterpriseUsageChartPoint `json:"models"`
	Groups    []EnterpriseUsageChartPoint `json:"groups"`
	Endpoints []EnterpriseUsageChartPoint `json:"endpoints"`
	Trend     []EnterpriseUsageChartPoint `json:"trend"`
}

type EnterpriseInvitation struct {
	ID             int64     `json:"id"`
	EnterpriseName string    `json:"enterprise_name"`
	ExpiresAt      time.Time `json:"expires_at"`
}

type EnterpriseSharedKey struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	GroupName    string `json:"group_name"`
	MembershipID int64  `json:"-"`
}

type EnterpriseKeyAccess struct {
	ParentKey    string
	EnterpriseID int64
	OwnerUserID  int64
	MembershipID int64
}

type EnterpriseDashboard struct {
	EnterpriseAccount bool                   `json:"enterprise_account"`
	Enterprise        *EnterpriseInfo        `json:"enterprise"`
	Members           []EnterpriseMember     `json:"members"`
	Groups            []EnterpriseGroup      `json:"groups"`
	Totals            []EnterpriseUsageTotal `json:"totals"`
	Charges           []EnterpriseCharge     `json:"charges"`
	Invitations       []EnterpriseInvitation `json:"invitations"`
	Keys              []EnterpriseSharedKey  `json:"keys"`
}

type EnterpriseRepository interface {
	GetEnterpriseAccount(context.Context, int64) (bool, error)
	SetEnterpriseAccount(context.Context, int64, bool) error
	CreateEnterprise(context.Context, int64, string) error
	GetEnterpriseDashboard(context.Context, int64, int64) (*EnterpriseDashboard, error)
	GetEnterpriseUsage(context.Context, int64, EnterpriseUsageFilter) (*EnterpriseUsagePage, error)
	CreateEnterpriseInvite(context.Context, int64, string) error
	RespondToEnterpriseInvite(context.Context, int64, int64, bool) error
	GetEnterpriseKeyAccess(context.Context, int64, int64) (EnterpriseKeyAccess, error)
	ListReceivedEnterpriseKeys(context.Context, int64) ([]EnterpriseSharedKey, error)
	SetEnterpriseMemberStatus(context.Context, int64, int64, string) error
	SetEnterpriseGroup(context.Context, int64, int64, bool) error
	ResolveEnterprisePayer(context.Context, *APIKey) (*User, error)
}

func (s *APIKeyService) GetEnterpriseAccount(ctx context.Context, userID int64) (bool, error) {
	repo, err := s.enterpriseRepository()
	if err != nil {
		return false, err
	}
	return repo.GetEnterpriseAccount(ctx, userID)
}

func (s *APIKeyService) SetEnterpriseAccount(ctx context.Context, userID int64, enabled bool) error {
	repo, err := s.enterpriseRepository()
	if err != nil {
		return err
	}
	return repo.SetEnterpriseAccount(ctx, userID, enabled)
}

func (s *APIKeyService) ListReceivedEnterpriseKeys(ctx context.Context, userID int64) ([]EnterpriseSharedKey, error) {
	// The personal keys page is also available in simple mode.
	repo, err := s.enterpriseRepository()
	if err != nil {
		return []EnterpriseSharedKey{}, nil
	}
	return repo.ListReceivedEnterpriseKeys(ctx, userID)
}

func (s *APIKeyService) enterpriseRepository() (EnterpriseRepository, error) {
	repo, ok := s.apiKeyRepo.(EnterpriseRepository)
	if !ok || s.cfg == nil || s.cfg.RunMode == config.RunModeSimple {
		return nil, ErrEnterpriseUnavailable
	}
	return repo, nil
}

func (s *APIKeyService) CreateEnterprise(ctx context.Context, userID int64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return ErrEnterpriseInput
	}
	repo, err := s.enterpriseRepository()
	if err != nil {
		return err
	}
	return repo.CreateEnterprise(ctx, userID, name)
}

func (s *APIKeyService) EnterpriseDashboard(ctx context.Context, userID, before int64) (*EnterpriseDashboard, error) {
	repo, err := s.enterpriseRepository()
	if err != nil {
		return nil, err
	}
	return repo.GetEnterpriseDashboard(ctx, userID, before)
}

func (s *APIKeyService) EnterpriseUsage(ctx context.Context, userID int64, filter EnterpriseUsageFilter) (*EnterpriseUsagePage, error) {
	repo, err := s.enterpriseRepository()
	if err != nil {
		return nil, err
	}
	return repo.GetEnterpriseUsage(ctx, userID, filter)
}

func (s *APIKeyService) CreateEnterpriseInvite(ctx context.Context, userID int64, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 255 {
		return ErrEnterpriseInput
	}
	repo, err := s.enterpriseRepository()
	if err != nil {
		return err
	}
	return repo.CreateEnterpriseInvite(ctx, userID, email)
}

func (s *APIKeyService) RespondToEnterpriseInvite(ctx context.Context, userID, invitationID int64, accept bool) error {
	repo, err := s.enterpriseRepository()
	if err != nil {
		return err
	}
	return repo.RespondToEnterpriseInvite(ctx, userID, invitationID, accept)
}

func (s *APIKeyService) GetEnterpriseKeySecret(ctx context.Context, userID, keyID int64) (string, error) {
	repo, err := s.enterpriseRepository()
	if err != nil {
		return "", err
	}
	access, err := repo.GetEnterpriseKeyAccess(ctx, userID, keyID)
	if err != nil {
		return "", err
	}
	if access.OwnerUserID == userID {
		return access.ParentKey, nil
	}
	if s.cfg.JWT.Secret == "" {
		return "", ErrEnterpriseUnavailable
	}
	return (enterpriseMemberIdentity{keyID: keyID, userID: userID, membershipID: access.MembershipID}).credential(s.cfg.JWT.Secret), nil
}

func (s *APIKeyService) SetEnterpriseMemberStatus(ctx context.Context, userID, memberID int64, status string) error {
	if status != StatusActive && status != "disabled" && status != "removed" {
		return ErrEnterpriseInput
	}
	repo, err := s.enterpriseRepository()
	if err != nil {
		return err
	}
	return repo.SetEnterpriseMemberStatus(ctx, userID, memberID, status)
}

func (s *APIKeyService) SetEnterpriseGroup(ctx context.Context, userID, groupID int64, enabled bool) error {
	repo, err := s.enterpriseRepository()
	if err != nil {
		return err
	}
	return repo.SetEnterpriseGroup(ctx, userID, groupID, enabled)
}

func (s *APIKeyService) resolveKeyPayer(ctx context.Context, key *APIKey) (*APIKey, error) {
	if !key.IsEnterpriseKey() {
		return key, nil
	}
	repo, err := s.enterpriseRepository()
	if err != nil {
		return nil, err
	}
	key.Payer, err = repo.ResolveEnterprisePayer(ctx, key)
	if err != nil {
		return nil, err
	}
	return key, nil
}
