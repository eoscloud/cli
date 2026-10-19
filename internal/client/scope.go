package client

import (
	"fmt"

	"go.eoscloud.io/go-eoscloud/pkg/auth"
)

// Scope identifies whether the current token is bound to a realm or only to
// an organization.
type Scope string

const (
	ScopeRealm        Scope = "realm"
	ScopeOrganization Scope = "organization"
	ScopeUnknown      Scope = "unknown"
)

// CurrentScope inspects the authenticated token's claims and reports whether
// it is realm-scoped or organization-scoped, along with the relevant ID. A
// token carrying a realm ID is always considered realm-scoped, even if it
// also carries an organization ID. If the client is not initialized or the
// claims cannot be resolved, ScopeUnknown is returned and callers should not
// block on it.
func CurrentScope() (Scope, string) {
	if Instance == nil {
		return ScopeUnknown, ""
	}

	claims, err := Instance.TokenClaims()
	if err != nil {
		return ScopeUnknown, ""
	}

	if claims.RealmID != "" {
		return ScopeRealm, claims.RealmID
	}
	if claims.OrganizationID != "" {
		return ScopeOrganization, claims.OrganizationID
	}
	return ScopeUnknown, ""
}

// CurrentClaims returns the raw realm/organization IDs from the authenticated
// token. Callers that need to scope a request to the current organization or
// realm (e.g. filling in a create request's implied parent ID) should use
// this rather than letting the user pass an arbitrary ID, so that no command
// can act outside the scope of the current login.
func CurrentClaims() (*auth.TokenClaims, error) {
	if Instance == nil {
		return nil, fmt.Errorf("client not initialized")
	}
	return Instance.TokenClaims()
}

// RequireRealmScope returns an error with a hint to switch scope if the
// current token is not realm-scoped. Unknown scope is passed through
// (never blocks on uncertainty).
func RequireRealmScope(commandName string) error {
	scope, id := CurrentScope()
	if scope == ScopeOrganization {
		return fmt.Errorf(
			"%s commands require a realm-scoped token, but the current token is scoped to organization %q.\n"+
				"Switch to a realm with 'eosctl scope switch' (device flow) or use a realm-scoped client credential",
			commandName, id,
		)
	}
	return nil
}
