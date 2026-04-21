package service

import (
	"strings"
	"time"

	"tis-euprava/sso-auth/internal/domain"
	"tis-euprava/sso-auth/internal/repository"
)

type SSOService struct {
	tokens   *TokenService
	sessions repository.SessionRepository
}

func NewSSOService(tokens *TokenService, sessions repository.SessionRepository) *SSOService {
	return &SSOService{tokens: tokens, sessions: sessions}
}

func (s *SSOService) ValidateBearer(authHeader string) (map[string]any, error) {
	authHeader = strings.TrimSpace(authHeader)
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, ErrInvalidToken
	}
	raw := strings.TrimPrefix(authHeader, "Bearer ")

	// first parse token to validate signature and extract claims
	claims, err := s.tokens.ParseAccessToken(raw)
	if err != nil {
		return nil, err
	}

	// sid is mandatory so every access token can be revoked by session state.
	sid, ok := claims["sid"].(string)
	if !ok || sid == "" {
		return nil, ErrInvalidToken
	}

	sess, err := s.sessions.FindByID(sid)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if sess.RevokedAt != nil || time.Now().After(sess.ExpiresAt) {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// convenience (optional for future)
func (s *SSOService) RoleFromClaims(claims map[string]any) domain.Role {
	if v, ok := claims["role"].(string); ok {
		return domain.Role(v)
	}
	return ""
}
