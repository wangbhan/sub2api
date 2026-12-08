package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"strings"
)

const (
	enterpriseMemberKeyPrefix      = "sk-ent-member.v1."
	enterpriseMemberKeyPayloadSize = 3 * 8
)

type enterpriseMemberIdentity struct {
	keyID        int64
	userID       int64
	membershipID int64
}

func enterpriseMemberSignature(secret string, payload []byte) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(enterpriseMemberKeyPrefix))
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}

func (id enterpriseMemberIdentity) credential(secret string) string {
	var data [enterpriseMemberKeyPayloadSize + sha256.Size]byte
	binary.BigEndian.PutUint64(data[0:8], uint64(id.keyID))
	binary.BigEndian.PutUint64(data[8:16], uint64(id.userID))
	binary.BigEndian.PutUint64(data[16:24], uint64(id.membershipID))
	copy(data[enterpriseMemberKeyPayloadSize:], enterpriseMemberSignature(secret, data[:enterpriseMemberKeyPayloadSize]))
	return enterpriseMemberKeyPrefix + base64.RawURLEncoding.EncodeToString(data[:])
}

func parseEnterpriseMemberKey(secret, key string) (enterpriseMemberIdentity, bool) {
	data, err := base64.RawURLEncoding.Strict().DecodeString(strings.TrimPrefix(key, enterpriseMemberKeyPrefix))
	if secret == "" || err != nil || len(data) != enterpriseMemberKeyPayloadSize+sha256.Size ||
		!hmac.Equal(data[enterpriseMemberKeyPayloadSize:], enterpriseMemberSignature(secret, data[:enterpriseMemberKeyPayloadSize])) {
		return enterpriseMemberIdentity{}, false
	}
	id := enterpriseMemberIdentity{
		keyID:        int64(binary.BigEndian.Uint64(data[0:8])),
		userID:       int64(binary.BigEndian.Uint64(data[8:16])),
		membershipID: int64(binary.BigEndian.Uint64(data[16:24])),
	}
	return id, id.keyID > 0 && id.userID > 0 && id.membershipID > 0
}

func (s *APIKeyService) getEnterpriseMemberKey(ctx context.Context, credential string) (*APIKey, error) {
	repo, err := s.enterpriseRepository()
	if err != nil {
		return nil, err
	}
	id, ok := parseEnterpriseMemberKey(s.cfg.JWT.Secret, credential)
	if !ok {
		return nil, ErrAPIKeyNotFound
	}
	access, err := repo.GetEnterpriseKeyAccess(ctx, id.userID, id.keyID)
	if err != nil {
		return nil, err
	}
	if access.MembershipID != id.membershipID || access.OwnerUserID == id.userID {
		return nil, ErrEnterpriseAccess
	}
	parent, err := s.getStoredAPIKey(ctx, access.ParentKey)
	if err != nil {
		return nil, err
	}
	if parent.ID != id.keyID || parent.EnterpriseID != access.EnterpriseID || parent.Payer == nil {
		return nil, ErrEnterpriseAccess
	}
	member, err := s.userRepo.GetByID(ctx, id.userID)
	if err != nil {
		return nil, err
	}
	if !member.IsActive() {
		return nil, ErrEnterpriseAccess
	}
	key := *parent
	key.Key = credential
	key.User = member
	key.UserID = member.ID
	key.EnterpriseMemberID = id.membershipID
	return &key, nil
}
