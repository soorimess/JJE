package service

import (
	"crypto/tls"
	"fmt"
	"strings"

	"github.com/go-ldap/ldap/v3"
	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/soorimess/JJE/pkg/logger"
)

type LDAPUser struct {
	Email string
	Name  string
}

type LDAPClient struct {
	cfg pkgcfg.LDAPConfig
}

func NewLDAPClient(cfg pkgcfg.LDAPConfig) *LDAPClient {
	return &LDAPClient{cfg: cfg}
}

func (c *LDAPClient) Enabled() bool {
	return c.cfg.Enabled
}

// domainFromBaseDN extracts a DNS domain from a base DN.
// e.g. "DC=example,DC=COM" → "example.COM"
func domainFromBaseDN(baseDN string) string {
	var parts []string
	for _, component := range strings.Split(baseDN, ",") {
		component = strings.TrimSpace(component)
		upper := strings.ToUpper(component)
		if strings.HasPrefix(upper, "DC=") {
			parts = append(parts, component[3:])
		}
	}
	return strings.Join(parts, ".")
}

func (c *LDAPClient) dial() (*ldap.Conn, error) {
	conn, err := ldap.DialURL(c.cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("ldap connect: %w", err)
	}
	if c.cfg.UseTLS {
		if err := conn.StartTLS(&tls.Config{InsecureSkipVerify: false}); err != nil {
			conn.Close()
			return nil, fmt.Errorf("ldap starttls: %w", err)
		}
	}
	return conn, nil
}

// Authenticate verifies the user's credentials against LDAP/AD.
// It supports two modes:
//   - Service-account mode: if BindDN looks like a user DN (contains CN=), bind
//     with the service account first, search for the user, then re-bind as the user.
//   - Direct-bind mode (Active Directory): bind directly as username@domain,
//     then search for attributes.
func (c *LDAPClient) Authenticate(username, password string) (*LDAPUser, error) {
	conn, err := c.dial()
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	// Strip @domain if the user typed a full email as the username
	bareUser := username
	if idx := strings.Index(bareUser, "@"); idx > 0 {
		bareUser = bareUser[:idx]
	}

	hasServiceAccount := c.cfg.BindDN != "" &&
		strings.Contains(strings.ToUpper(c.cfg.BindDN), "CN=")

	if hasServiceAccount {
		return c.serviceAccountFlow(conn, bareUser, password)
	}
	return c.directBindFlow(conn, bareUser, password)
}

// directBindFlow binds as the user using AD UPN format (user@domain), then searches.
func (c *LDAPClient) directBindFlow(conn *ldap.Conn, username, password string) (*LDAPUser, error) {
	domain := domainFromBaseDN(c.cfg.BaseDN)
	upn := username + "@" + domain

	logger.Log.Debugw("ldap direct bind", "upn", upn)

	if err := conn.Bind(upn, password); err != nil {
		return nil, fmt.Errorf("ldap bind as %s: %w", upn, err)
	}

	return c.searchUser(conn, username)
}

// serviceAccountFlow binds with a dedicated service account, searches, then re-binds as the user.
func (c *LDAPClient) serviceAccountFlow(conn *ldap.Conn, username, password string) (*LDAPUser, error) {
	if err := conn.Bind(c.cfg.BindDN, c.cfg.BindPassword); err != nil {
		return nil, fmt.Errorf("ldap service bind: %w", err)
	}

	user, err := c.searchUser(conn, username)
	if err != nil {
		return nil, err
	}

	// Re-bind as the found user to verify their password
	filter := fmt.Sprintf(c.cfg.UserFilter, ldap.EscapeFilter(username))
	result, _ := conn.Search(&ldap.SearchRequest{
		BaseDN:     c.cfg.BaseDN,
		Scope:      ldap.ScopeWholeSubtree,
		Filter:     filter,
		Attributes: []string{"dn"},
	})
	if len(result.Entries) == 0 {
		return nil, fmt.Errorf("ldap user not found: %s", username)
	}

	if err := conn.Bind(result.Entries[0].DN, password); err != nil {
		return nil, fmt.Errorf("ldap auth failed for %s: %w", username, err)
	}

	return user, nil
}

func (c *LDAPClient) searchUser(conn *ldap.Conn, username string) (*LDAPUser, error) {
	filter := fmt.Sprintf(c.cfg.UserFilter, ldap.EscapeFilter(username))
	attrs := []string{"dn", c.cfg.EmailAttr, c.cfg.NameAttr}

	result, err := conn.Search(&ldap.SearchRequest{
		BaseDN:       c.cfg.BaseDN,
		Scope:        ldap.ScopeWholeSubtree,
		DerefAliases: ldap.NeverDerefAliases,
		Filter:       filter,
		Attributes:   attrs,
	})
	if err != nil {
		return nil, fmt.Errorf("ldap search: %w", err)
	}
	if len(result.Entries) == 0 {
		return nil, fmt.Errorf("ldap user not found: %s", username)
	}
	if len(result.Entries) > 1 {
		return nil, fmt.Errorf("ldap ambiguous user: %s matched %d entries", username, len(result.Entries))
	}

	entry := result.Entries[0]
	email := entry.GetAttributeValue(c.cfg.EmailAttr)
	name := entry.GetAttributeValue(c.cfg.NameAttr)

	if email == "" {
		email = username
		if !strings.Contains(email, "@") {
			domain := domainFromBaseDN(c.cfg.BaseDN)
			if domain != "" {
				email = username + "@" + domain
			} else {
				email = username + "@ldap.local"
			}
		}
	}
	if name == "" {
		name = username
	}

	return &LDAPUser{Email: email, Name: name}, nil
}
