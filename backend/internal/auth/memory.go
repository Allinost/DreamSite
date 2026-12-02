package auth

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type memoryUser struct {
	User
	PasswordHash string
}

type memorySite struct {
	Site
	OwnerID string
}

type memorySession struct {
	UserID    string
	ExpiresAt time.Time
}

type memoryAuthToken struct {
	UserID    string
	ExpiresAt time.Time
}

type memoryInvitation struct {
	Invitation
	TokenHash string
	Accepted  bool
}

type MemoryStore struct {
	mu           sync.RWMutex
	users        map[string]*memoryUser
	usersByEmail map[string]*memoryUser
	sessions     map[string]memorySession
	tokens       map[string]memoryAuthToken
	oauthUsers   map[string]string
	invitations  map[string]memoryInvitation
	sites        map[string]*memorySite
	members      map[string]map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:        make(map[string]*memoryUser),
		usersByEmail: make(map[string]*memoryUser),
		sessions:     make(map[string]memorySession),
		tokens:       make(map[string]memoryAuthToken),
		oauthUsers:   make(map[string]string),
		invitations:  make(map[string]memoryInvitation),
		sites:        make(map[string]*memorySite),
		members:      make(map[string]map[string]string),
	}
}

func (s *MemoryStore) CreateUser(ctx context.Context, email string, passwordHash string, displayName string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.usersByEmail[email]; exists {
		return User{}, fmt.Errorf("email already registered")
	}

	id, err := randomToken(16)

	if err != nil {
		return User{}, err
	}

	user := &memoryUser{
		User: User{
			ID:          id,
			Email:       email,
			DisplayName: displayName,
			CreatedAt:   time.Now().UTC(),
		},
		PasswordHash: passwordHash,
	}

	s.users[id] = user
	s.usersByEmail[email] = user

	return user.User, nil
}

func (s *MemoryStore) FindUserByEmail(ctx context.Context, email string) (User, string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, found := s.usersByEmail[email]

	if !found {
		return User{}, "", false, nil
	}

	return user.User, user.PasswordHash, true, nil
}

func (s *MemoryStore) FindUserByID(ctx context.Context, id string) (User, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, found := s.users[id]

	if !found {
		return User{}, false, nil
	}

	return user.User, true, nil
}

func (s *MemoryStore) CreateSession(ctx context.Context, userID string, hash string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[hash] = memorySession{UserID: userID, ExpiresAt: expiresAt}

	return nil
}

func (s *MemoryStore) FindSession(ctx context.Context, hash string) (User, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, found := s.sessions[hash]

	if !found || session.ExpiresAt.Before(time.Now().UTC()) {
		return User{}, false, nil
	}

	user, found := s.users[session.UserID]

	if !found {
		return User{}, false, nil
	}

	return user.User, true, nil
}

func (s *MemoryStore) DeleteSession(ctx context.Context, hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, hash)

	return nil
}

func (s *MemoryStore) ListSites(ctx context.Context, userID string) ([]Site, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Site, 0)
	slugs := make([]string, 0)

	for slug, members := range s.members {
		if _, ok := members[userID]; ok {
			slugs = append(slugs, slug)
		}
	}

	for _, slug := range slugs {
		site, found := s.sites[slug]

		if !found {
			continue
		}

		value := site.Site
		value.Role = s.members[slug][userID]
		result = append(result, value)
	}

	return result, nil
}

func (s *MemoryStore) CreateSite(ctx context.Context, userID string, slug string, name string) (Site, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.sites[slug]; exists {
		return Site{}, fmt.Errorf("site slug already exists")
	}

	id, err := randomToken(16)

	if err != nil {
		return Site{}, err
	}

	site := &memorySite{
		Site: Site{
			ID:        id,
			Slug:      slug,
			Name:      name,
			Role:      "owner",
			CreatedAt: time.Now().UTC(),
		},
		OwnerID: userID,
	}

	s.sites[slug] = site
	s.members[slug] = map[string]string{userID: "owner"}

	return site.Site, nil
}

func (s *MemoryStore) SiteRole(ctx context.Context, userID string, slug string) (string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	members, found := s.members[slug]

	if !found {
		return "", false, nil
	}

	role, ok := members[userID]

	return role, ok, nil
}

func (s *MemoryStore) SetEmailVerified(ctx context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, found := s.users[userID]

	if found {
		user.EmailVerified = true
	}

	return nil
}

func (s *MemoryStore) UpdatePassword(ctx context.Context, userID string, passwordHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, found := s.users[userID]

	if found {
		user.PasswordHash = passwordHash
	}

	return nil
}

func (s *MemoryStore) CreateAuthToken(ctx context.Context, userID string, kind string, hash string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tokens[kind+":"+hash] = memoryAuthToken{UserID: userID, ExpiresAt: expiresAt}

	return nil
}

func (s *MemoryStore) ConsumeAuthToken(ctx context.Context, kind string, hash string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := kind + ":" + hash
	token, found := s.tokens[key]

	if !found || token.ExpiresAt.Before(time.Now().UTC()) {
		delete(s.tokens, key)
		return "", false, nil
	}

	delete(s.tokens, key)

	return token.UserID, true, nil
}

func (s *MemoryStore) FindUserByOAuth(ctx context.Context, provider string, accountID string) (User, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, found := s.oauthUsers[provider+":"+accountID]

	if !found {
		return User{}, false, nil
	}

	user, found := s.users[userID]

	if !found {
		return User{}, false, nil
	}

	return user.User, true, nil
}

func (s *MemoryStore) LinkOAuthAccount(ctx context.Context, userID string, provider string, accountID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.oauthUsers[provider+":"+accountID] = userID

	return nil
}

func (s *MemoryStore) ListMembers(ctx context.Context, siteSlug string) ([]Member, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	members := s.members[siteSlug]
	result := make([]Member, 0, len(members))

	for userID, role := range members {
		user, found := s.users[userID]

		if !found {
			continue
		}

		result = append(result, Member{
			UserID:      user.ID,
			Email:       user.Email,
			DisplayName: user.DisplayName,
			Role:        role,
			CreatedAt:   user.CreatedAt,
		})
	}

	return result, nil
}

func (s *MemoryStore) AddMember(ctx context.Context, siteSlug string, userID string, role string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.members[siteSlug] == nil {
		s.members[siteSlug] = make(map[string]string)
	}

	s.members[siteSlug][userID] = role

	return nil
}

func (s *MemoryStore) UpdateMemberRole(ctx context.Context, siteSlug string, userID string, role string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.members[siteSlug] == nil {
		return fmt.Errorf("site not found")
	}

	s.members[siteSlug][userID] = role

	return nil
}

func (s *MemoryStore) RemoveMember(ctx context.Context, siteSlug string, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if members := s.members[siteSlug]; members != nil {
		delete(members, userID)
	}

	return nil
}

func (s *MemoryStore) CreateInvitation(
	ctx context.Context,
	siteSlug string,
	email string,
	role string,
	tokenHash string,
	expiresAt time.Time,
	invitedBy string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	site, found := s.sites[siteSlug]

	if !found {
		return fmt.Errorf("site not found")
	}

	s.invitations[tokenHash] = memoryInvitation{
		Invitation: Invitation{
			ID:        tokenHash,
			SiteSlug:  siteSlug,
			SiteName:  site.Name,
			Email:     email,
			Role:      role,
			ExpiresAt: expiresAt,
			CreatedAt: time.Now().UTC(),
		},
		TokenHash: tokenHash,
	}

	return nil
}

func (s *MemoryStore) ListInvitations(ctx context.Context, siteSlug string) ([]Invitation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Invitation, 0)

	for _, invitation := range s.invitations {
		if invitation.SiteSlug == siteSlug && !invitation.Accepted {
			result = append(result, invitation.Invitation)
		}
	}

	return result, nil
}

func (s *MemoryStore) FindInvitation(ctx context.Context, tokenHash string) (Invitation, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	invitation, found := s.invitations[tokenHash]

	if !found || invitation.Accepted || invitation.ExpiresAt.Before(time.Now().UTC()) {
		return Invitation{}, false, nil
	}

	return invitation.Invitation, true, nil
}

func (s *MemoryStore) AcceptInvitation(ctx context.Context, tokenHash string, userID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	invitation, found := s.invitations[tokenHash]

	if !found || invitation.Accepted || invitation.ExpiresAt.Before(time.Now().UTC()) {
		return "", fmt.Errorf("邀请链接无效或已过期")
	}

	user, found := s.users[userID]

	if !found {
		return "", fmt.Errorf("用户不存在")
	}

	if !strings.EqualFold(user.Email, invitation.Email) {
		return "", fmt.Errorf("请使用被邀请的邮箱登录")
	}

	if s.members[invitation.SiteSlug] == nil {
		s.members[invitation.SiteSlug] = make(map[string]string)
	}

	s.members[invitation.SiteSlug][userID] = invitation.Role
	invitation.Accepted = true
	s.invitations[tokenHash] = invitation

	return invitation.SiteSlug, nil
}
