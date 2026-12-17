package sso

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"savvy-go/internal/appconfig"
	"savvy-go/internal/auth"
	repo "savvy-go/internal/db/repo/sso"
	"savvy-go/internal/settings"
	"savvy-go/internal/store"
)

type Error struct {
	Code    string
	Message string
	Status  int
}

func (e *Error) Error() string { return e.Message }

func ssoErr(code, msg string, status int) *Error {
	return &Error{Code: code, Message: msg, Status: status}
}

func AsError(err error) *Error {
	if e, ok := err.(*Error); ok {
		return e
	}
	return nil
}

type IdentityProvider struct {
	ID        int64
	Name      string
	Slug      string
	Protocol  string
	Preset    string
	Enabled   bool
	SortOrder int
	Config    map[string]any
	Secrets   map[string]any
	LoginPolicy
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

// LoginPolicy controls how provider claims become local identities and roles,
// and whether sign-in can create or link a local account.
type LoginPolicy struct {
	ClaimMappings   map[string]any
	RoleMapping     any
	DefaultRole     string
	AllowJIT        bool
	SyncRoleOnLogin bool
	LinkByEmail     bool
}

func (p IdentityProvider) JSON(appURL string) map[string]any {
	base := strings.TrimRight(appURL, "/")
	var created, updated any
	if p.CreatedAt != nil {
		created = p.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
	if p.UpdatedAt != nil {
		updated = p.UpdatedAt.UTC().Format(time.RFC3339Nano)
	}
	cfg := p.Config
	if cfg == nil {
		cfg = map[string]any{}
	}
	return map[string]any{
		"id": p.ID, "name": p.Name, "slug": p.Slug, "protocol": p.Protocol, "preset": p.Preset,
		"enabled": p.Enabled, "sortOrder": p.SortOrder, "config": cfg,
		"claimMappings": p.ClaimMappings, "roleMapping": p.RoleMapping,
		"defaultRole": p.DefaultRole, "allowJit": p.AllowJIT,
		"syncRoleOnLogin": p.SyncRoleOnLogin, "linkByEmail": p.LinkByEmail,
		"hasClientSecret": secretFilled(p.Secrets, "client_secret"),
		"metadataUrl":     base + "/api/auth/sso/" + p.Slug + "/metadata",
		"callbackUrl":     base + "/api/auth/sso/" + p.Slug + "/callback",
		"acsUrl":          base + "/api/auth/sso/" + p.Slug + "/acs",
		"createdAt":       created, "updatedAt": updated,
	}
}

func (p IdentityProvider) PublicJSON() map[string]any {
	return map[string]any{"slug": p.Slug, "name": p.Name, "preset": p.Preset, "protocol": p.Protocol}
}

func secretFilled(secrets map[string]any, key string) bool {
	if secrets == nil {
		return false
	}
	v, ok := secrets[key]
	if !ok || v == nil {
		return false
	}
	s, _ := v.(string)
	return strings.TrimSpace(s) != ""
}

type IdPState struct {
	ProviderID    int64
	Nonce         string
	CodeVerifier  string
	SAMLRequestID string
	RedirectAfter string
}

type NormalizedIdentity struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	Groups        []string
	Raw           map[string]any
}

type Service struct {
	DB       store.DB
	Users    auth.Users
	Settings settings.Store
	// AppURL returns the public URL of the instance, empty when unset.
	Cfg  appconfig.Config
	HTTP *http.Client
}

func (s Service) client() *http.Client {
	if s.HTTP != nil {
		return s.HTTP
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (s Service) repo() repo.Repo { return repo.Repo{DB: s.DB} }

// AnyEnabled reports whether some identity provider is enabled.
func (s Service) AnyEnabled(ctx context.Context) bool {
	n, _ := s.repo().CountEnabled(ctx)
	return n > 0
}

func (s Service) All(ctx context.Context) ([]IdentityProvider, error) {
	return s.list(ctx, repo.Filter{})
}

func (s Service) Enabled(ctx context.Context) ([]IdentityProvider, error) {
	return s.list(ctx, repo.Filter{EnabledOnly: true})
}

func (s Service) ByID(ctx context.Context, id int64) (*IdentityProvider, error) {
	list, err := s.list(ctx, repo.Filter{ID: id})
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

func (s Service) BySlug(ctx context.Context, slug string) (*IdentityProvider, error) {
	list, err := s.list(ctx, repo.Filter{Slug: slug})
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

type IdPWrite struct {
	Name            string
	Slug            string
	Preset          string
	Enabled         *bool
	SortOrder       *int
	Fields          map[string]any
	ClaimMappings   map[string]any
	RoleMapping     any
	DefaultRole     string
	AllowJIT        *bool
	SyncRoleOnLogin *bool
	LinkByEmail     *bool
}

var slugRE = regexp.MustCompile(`^[a-z0-9-]+$`)

func (s Service) Create(ctx context.Context, in IdPWrite) (*IdentityProvider, error) {
	preset, ok := PresetByKey(in.Preset)
	if !ok {
		return nil, ssoErr("unknown_preset", "Unknown Service preset: "+in.Preset, 404)
	}
	if !slugRE.MatchString(in.Slug) {
		return nil, ssoErr("invalid_slug", "The slug format is invalid.", 422)
	}
	if existing, _ := s.BySlug(ctx, in.Slug); existing != nil {
		return nil, ssoErr("slug_taken", "The slug has already been taken.", 422)
	}
	cfg, sec, err := assembleFields(preset, in.Fields, nil)
	if err != nil {
		return nil, err
	}
	claims := in.ClaimMappings
	if claims == nil {
		claims = preset.DefaultClaims
	}
	roles := in.RoleMapping
	if roles == nil {
		roles = []any{}
	}
	cfgJSON, _ := json.Marshal(cfg)
	secJSON, _ := json.Marshal(sec)
	claimJSON, _ := json.Marshal(claims)
	roleJSON, _ := json.Marshal(roles)
	role := in.DefaultRole
	if role == "" {
		role = "read-only"
	}
	id, err := s.repo().Insert(ctx, repo.Save{
		Name: in.Name, Slug: in.Slug, Protocol: preset.Protocol, Preset: preset.Key,
		Enabled: ptrDefault(in.Enabled, false), SortOrder: ptrDefault(in.SortOrder, 0),
		Config: string(cfgJSON), Secrets: string(secJSON),
		LoginPolicy: repo.LoginPolicy{
			ClaimMappings: string(claimJSON), RoleMapping: string(roleJSON),
			DefaultRole: role, AllowJIT: ptrDefault(in.AllowJIT, true),
			SyncRoleOnLogin: ptrDefault(in.SyncRoleOnLogin, false), LinkByEmail: ptrDefault(in.LinkByEmail, true),
		},
	}, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	return s.ByID(ctx, id)
}

// ptrDefault is *p, or def when p is nil.
func ptrDefault[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

func (s Service) Update(ctx context.Context, id int64, in IdPWrite) (*IdentityProvider, error) {
	cur, err := s.ByID(ctx, id)
	if err != nil || cur == nil {
		return cur, err
	}
	preset, ok := PresetByKey(cur.Preset)
	if !ok {
		return nil, ssoErr("unknown_preset", "Unknown Service preset: "+cur.Preset, 404)
	}
	if err := s.patchIdentity(ctx, cur, in); err != nil {
		return nil, err
	}
	patchSettings(cur, in)
	if in.Fields != nil {
		cfg, sec, err := assembleFields(preset, in.Fields, cur)
		if err != nil {
			return nil, err
		}
		cur.Config, cur.Secrets = cfg, sec
	}
	if err := s.repo().Update(ctx, id, saveOf(cur), time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.ByID(ctx, id)
}

// patchIdentity applies the name and slug of in, checking the slug.
func (s Service) patchIdentity(ctx context.Context, cur *IdentityProvider, in IdPWrite) error {
	if in.Name != "" {
		cur.Name = in.Name
	}
	if in.Slug == "" {
		return nil
	}
	if !slugRE.MatchString(in.Slug) {
		return ssoErr("invalid_slug", "The slug format is invalid.", 422)
	}
	if other, _ := s.BySlug(ctx, in.Slug); other != nil && other.ID != cur.ID {
		return ssoErr("slug_taken", "The slug has already been taken.", 422)
	}
	cur.Slug = in.Slug
	return nil
}

// patchSettings applies every setting of in that was sent.
func patchSettings(cur *IdentityProvider, in IdPWrite) {
	if in.Enabled != nil {
		cur.Enabled = *in.Enabled
	}
	if in.SortOrder != nil {
		cur.SortOrder = *in.SortOrder
	}
	if in.DefaultRole != "" {
		cur.DefaultRole = in.DefaultRole
	}
	if in.AllowJIT != nil {
		cur.AllowJIT = *in.AllowJIT
	}
	if in.SyncRoleOnLogin != nil {
		cur.SyncRoleOnLogin = *in.SyncRoleOnLogin
	}
	if in.LinkByEmail != nil {
		cur.LinkByEmail = *in.LinkByEmail
	}
	if in.ClaimMappings != nil {
		cur.ClaimMappings = in.ClaimMappings
	}
	if in.RoleMapping != nil {
		cur.RoleMapping = in.RoleMapping
	}
}

// saveOf is the row to store for p.
func saveOf(p *IdentityProvider) repo.Save {
	cfgJSON, _ := json.Marshal(p.Config)
	secJSON, _ := json.Marshal(p.Secrets)
	claimJSON, _ := json.Marshal(p.ClaimMappings)
	roleJSON, _ := json.Marshal(p.RoleMapping)
	return repo.Save{
		Name: p.Name, Slug: p.Slug, Protocol: p.Protocol, Preset: p.Preset,
		Enabled: p.Enabled, SortOrder: p.SortOrder, Config: string(cfgJSON), Secrets: string(secJSON),
		LoginPolicy: repo.LoginPolicy{
			ClaimMappings: string(claimJSON), RoleMapping: string(roleJSON),
			DefaultRole: p.DefaultRole, AllowJIT: p.AllowJIT, SyncRoleOnLogin: p.SyncRoleOnLogin,
			LinkByEmail: p.LinkByEmail,
		},
	}
}

func (s Service) Delete(ctx context.Context, id int64) error {
	orphans, _ := s.repo().SSOOnlyOrphans(ctx, id)
	if orphans > 0 {
		return fmt.Errorf("Cannot delete: Service-only users would be left without a way to sign in.")
	}
	return s.repo().Delete(ctx, id)
}

func assembleFields(
	preset Preset,
	input map[string]any,
	existing *IdentityProvider,
) (cfg, sec map[string]any, err error) {
	cfg, sec = map[string]any{}, map[string]any{}
	if input == nil {
		input = map[string]any{}
	}
	for _, f := range preset.Fields {
		raw := input[f.Key]
		if f.Key == "scopes" {
			if s, ok := raw.(string); ok {
				parts := strings.Fields(s)
				var out []any
				for _, p := range parts {
					out = append(out, p)
				}
				raw = out
			}
		}
		if f.Secret {
			if filled(raw) {
				sec[f.Key] = raw
			} else if existing != nil && secretFilled(existing.Secrets, f.Key) {
				sec[f.Key] = existing.Secrets[f.Key]
			}
			continue
		}
		cfg[f.Key] = raw
	}
	for _, f := range preset.Fields {
		if !f.Required {
			continue
		}
		ok := false
		if f.Secret {
			ok = secretFilled(sec, f.Key)
		} else {
			ok = filled(cfg[f.Key])
		}
		if !ok {
			return nil, nil, ssoErr("missing_field", "Missing required field: "+f.Label+".", 422)
		}
	}
	return cfg, sec, nil
}

func filled(v any) bool {
	if v == nil {
		return false
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) != ""
	case []any:
		return len(t) > 0
	default:
		return true
	}
}

func (s Service) IssueTicket(ctx context.Context, userID int64, requires2FA bool) (string, error) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	ticket := hex.EncodeToString(b)
	now := time.Now().UTC()
	err := s.repo().InsertTicket(ctx, ticket, userID, requires2FA, now.Add(2*time.Minute), now)
	return ticket, err
}

func (s Service) ConsumeTicket(ctx context.Context, ticket string) (userID int64, requires2FA bool, ok bool) {
	userID, requires2FA, ok, err := s.repo().TakeTicket(ctx, ticket, time.Now().UTC())
	if err != nil || !ok {
		return 0, false, false
	}
	return userID, requires2FA, true
}

func (s Service) SaveState(ctx context.Context, st IdPState) (string, error) {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	state := hex.EncodeToString(b)
	now := time.Now().UTC()
	err := s.repo().InsertState(ctx, state, repo.State(st), now.Add(10*time.Minute), now)
	return state, err
}

func (s Service) AttachSAMLRequestID(ctx context.Context, state, requestID string) error {
	return s.repo().AttachSAMLRequestID(ctx, state, requestID)
}

func (s Service) ConsumeState(ctx context.Context, state string) (*IdPState, error) {
	st, _ := s.repo().TakeState(ctx, state, time.Now().UTC())
	if st == nil {
		return nil, nil
	}
	out := IdPState(*st)
	return &out, nil
}

func (s Service) list(ctx context.Context, f repo.Filter) ([]IdentityProvider, error) {
	rows, err := s.repo().List(ctx, f)
	if err != nil {
		return nil, err
	}
	out := make([]IdentityProvider, len(rows))
	for i, r := range rows {
		out[i] = idpFrom(r)
	}
	return out, nil
}

func idpFrom(row repo.Provider) IdentityProvider {
	p := IdentityProvider{
		ID: row.ID, Name: row.Name, Slug: row.Slug, Protocol: row.Protocol, Preset: row.Preset,
		Enabled: row.Enabled, SortOrder: row.SortOrder,
		LoginPolicy: LoginPolicy{
			DefaultRole: row.DefaultRole, AllowJIT: row.AllowJIT,
			SyncRoleOnLogin: row.SyncRoleOnLogin, LinkByEmail: row.LinkByEmail,
		},
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if row.Config != "" {
		_ = json.Unmarshal([]byte(row.Config), &p.Config)
	}
	if row.Secrets != "" {
		_ = json.Unmarshal([]byte(row.Secrets), &p.Secrets)
	}
	if row.ClaimMappings != "" {
		_ = json.Unmarshal([]byte(row.ClaimMappings), &p.ClaimMappings)
	}
	if row.RoleMapping != "" {
		_ = json.Unmarshal([]byte(row.RoleMapping), &p.RoleMapping)
	}
	return p
}

func cfgString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, _ := m[key].(string)
	return strings.TrimSpace(v)
}

func secretString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, _ := m[key].(string)
	return v
}
