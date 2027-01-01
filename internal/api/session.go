package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/disgoorg/disgo/oauth2"
	"gorm.io/gorm"

	"github.com/RoscaeliferBot/roscaelifer-bot/internal/shared/model"
)

const (
	securityName  = "session"
	sessionCookie = "session"
)

type (
	userKey    struct{}
	sessionKey struct{}
)

// authenticate protects every operation that declares Security.
func (s *server) authenticate(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if len(ctx.Operation().Security) == 0 {
			next(ctx)
			return
		}

		cookie, err := huma.ReadCookie(ctx, sessionCookie)
		if err != nil || cookie.Value == "" {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "authentication required")
			return
		}

		var session model.Session
		err = s.db.WithContext(ctx.Context()).
			Joins("User").
			Where("token_hash = ? AND expires_at > ?", hashToken(cookie.Value), time.Now()).
			Take(&session).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "invalid or expired session")
			return
		}
		if err != nil {
			s.logger.Error("load session", slog.Any("error", err))
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "failed to load session")
			return
		}

		ctx = huma.WithValue(ctx, userKey{}, session.User)
		ctx = huma.WithValue(ctx, sessionKey{}, session)
		next(ctx)
	}
}

// currentUser is only valid inside private operations.
func currentUser(ctx context.Context) model.User {
	user, _ := ctx.Value(userKey{}).(model.User)
	return user
}

// currentSession is only valid inside private operations.
func currentSession(ctx context.Context) model.Session {
	session, _ := ctx.Value(sessionKey{}).(model.Session)
	return session
}

// createSession stores a new session and returns the token for the cookie.
func (s *server) createSession(ctx context.Context, userID model.Snowflake, discordSession oauth2.Session) (string, error) {
	token := rand.Text()
	db := s.db.WithContext(ctx)

	// Opportunistic cleanup of this user's old sessions.
	if err := db.Where("user_id = ? AND expires_at <= ?", userID, time.Now()).Delete(&model.Session{}).Error; err != nil {
		return "", err
	}

	var tokenExpiry *time.Time
	if !discordSession.Expiration.IsZero() {
		t := discordSession.Expiration
		tokenExpiry = &t
	}
	err := db.Omit("User").Create(&model.Session{
		TokenHash:             hashToken(token),
		UserID:                userID,
		DiscordAccessToken:    discordSession.AccessToken,
		DiscordRefreshToken:   discordSession.RefreshToken,
		DiscordTokenExpiresAt: tokenExpiry,
		ExpiresAt:             time.Now().Add(s.cfg.SessionTTL),
	}).Error
	return token, err
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// cookie builds a cookie with safe defaults. maxAge < 0 removes it.
func (s *server) cookie(name, value string, maxAge int) http.Cookie {
	return http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies(),
		SameSite: http.SameSiteLaxMode,
	}
}
