package management

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/auth0/go-auth0"
)

// Client is an application or a sso integration.
//
// See: https://auth0.com/docs/get-started/applications
type Client struct {
	// The name of the client.
	Name *string `json:"name,omitempty"`

	// Free text description of the purpose of the Client.
	// Max character length is 140.
	Description *string `json:"description,omitempty"`

	// The ID of the client.
	ClientID *string `json:"client_id,omitempty"`

	// The client secret, it must not be public.
	ClientSecret *string `json:"client_secret,omitempty"`

	// AppType defines the type of client, which determines which settings apply.
	//
	// Standard values: "spa", "native", "non_interactive", "regular_web", "resource_server".
	// Additional possible values: "rms", "box", "cloudbees", "concur", "dropbox",
	// "mscrm", "echosign", "egnyte", "newrelic", "office365", "salesforce",
	// "sentry", "sharepoint", "slack", "springcm", "zendesk", "zoom",
	// "sso_integration", "oag", "express_configuration".
	AppType *string `json:"app_type,omitempty"`

	// The URL of the client logo (recommended size: 150x150).
	LogoURI *string `json:"logo_uri,omitempty"`

	// Whether this client a first party client or not.
	IsFirstParty *bool `json:"is_first_party,omitempty"`

	// Set header `auth0-forwarded-for` as trusted to be used as source
	// of end user ip for brute-force-protection on token endpoint.
	IsTokenEndpointIPHeaderTrusted *bool `json:"is_token_endpoint_ip_header_trusted,omitempty"`

	// Whether this client will conform to strict OIDC specifications.
	OIDCConformant *bool `json:"oidc_conformant,omitempty"`

	// AnonymousSessions configures whether this client can create anonymous sessions.
	AnonymousSessions *ClientAnonymousSessions `json:"anonymous_sessions,omitempty"`

	// OIDCSupport configures which OIDC scopes this client may request.
	//
	// It can only be set on clients with OIDCConformant enabled. As observed against the API:
	//   - When sent, the whole object is replaced on update, so always send the complete
	//     intended state, and IsAllowed is required.
	//   - Reads materialize server defaults, so a non-nil value does not mean it was stored.
	//   - Reads are nil for clients that are not OIDCConformant.
	//   - Sending an explicit null is not supported by this SDK, so a stored value cannot be cleared.
	OIDCSupport *ClientOIDCSupport `json:"oidc_support,omitempty"`

	// The URLs that Auth0 can use to as a callback for the client.
	Callbacks      *[]string `json:"callbacks,omitempty"`
	AllowedOrigins *[]string `json:"allowed_origins,omitempty"`

	// A set of URLs that represents valid web origins for use with web message response mode.
	WebOrigins        *[]string               `json:"web_origins,omitempty"`
	ClientAliases     *[]string               `json:"client_aliases,omitempty"`
	AllowedClients    *[]string               `json:"allowed_clients,omitempty"`
	AllowedLogoutURLs *[]string               `json:"allowed_logout_urls,omitempty"`
	JWTConfiguration  *ClientJWTConfiguration `json:"jwt_configuration,omitempty"`

	// Client signing keys.
	SigningKeys   []map[string]string `json:"signing_keys,omitempty"`
	EncryptionKey *map[string]string  `json:"encryption_key,omitempty"`
	SSO           *bool               `json:"sso,omitempty"`

	// True to disable Single Sign On, false otherwise (default: false).
	SSODisabled *bool `json:"sso_disabled,omitempty"`

	// True if this client can be used to make cross-origin authentication
	// requests, false otherwise (default: false).
	CrossOriginAuth *bool `json:"cross_origin_authentication,omitempty"`

	// List of acceptable Grant Types for this Client.
	GrantTypes *[]string `json:"grant_types,omitempty"`

	// URL for the location in your site where the cross origin verification
	// takes place for the cross-origin auth flow when performing Auth in your
	// own domain instead of Auth0 hosted login page.
	CrossOriginLocation *string `json:"cross_origin_loc,omitempty"`

	// True if the custom login page is to be used, false otherwise. Defaults to true.
	CustomLoginPageOn      *bool         `json:"custom_login_page_on,omitempty"`
	CustomLoginPage        *string       `json:"custom_login_page,omitempty"`
	CustomLoginPagePreview *string       `json:"custom_login_page_preview,omitempty"`
	FormTemplate           *string       `json:"form_template,omitempty"`
	Addons                 *ClientAddons `json:"addons,omitempty"`

	// Defines the requested authentication method for the token endpoint.
	// Possible values are:
	// 	'none' (public client without a client secret),
	// 	'client_secret_post' (client uses HTTP POST parameters) or
	// 	'client_secret_basic' (client uses HTTP Basic)
	TokenEndpointAuthMethod *string `json:"token_endpoint_auth_method,omitempty"`

	// Metadata associated with the client, in the form of an object with string values (max 255 chars).
	// Maximum of 10 metadata properties allowed. Field names (max 255 chars) are alphanumeric and may
	// only include the following special characters: :,-+=_*?"/\()<>@ [Tab] [Space].
	// To remove a key, the value needs to be sent as null.
	ClientMetadata *map[string]interface{} `json:"client_metadata,omitempty"`

	Mobile *ClientMobile `json:"mobile,omitempty"`

	// Initiate login uri, must be https and cannot contain a fragment.
	InitiateLoginURI *string `json:"initiate_login_uri,omitempty"`

	NativeSocialLogin *ClientNativeSocialLogin `json:"native_social_login,omitempty"`
	RefreshToken      *ClientRefreshToken      `json:"refresh_token,omitempty"`

	OrganizationUsage           *string `json:"organization_usage,omitempty"`
	OrganizationRequireBehavior *string `json:"organization_require_behavior,omitempty"`

	ClientAuthenticationMethods *ClientAuthenticationMethods `json:"client_authentication_methods,omitempty"`

	// If `true` then the client will require Pushed Authorization Requests.
	// This feature currently must be enabled for your tenant.
	RequirePushedAuthorizationRequests *bool `json:"require_pushed_authorization_requests,omitempty"`

	// URLs that are valid to call back from Auth0 for OIDC backchannel logout.
	// This feature currently must be enabled for your tenant.
	//
	// Deprecated: use OIDCLogout instead of OIDCBackchannelLogout.
	OIDCBackchannelLogout *OIDCBackchannelLogout `json:"oidc_backchannel_logout,omitempty"`

	// URLs that are valid to call back from Auth0 for OIDC logout.
	OIDCLogout *OIDCLogout `json:"oidc_logout,omitempty"`

	// SignedRequestObject JWT-secured Authorization Requests (JAR) settings for the client.
	SignedRequestObject *ClientSignedRequestObject `json:"signed_request_object,omitempty"`

	// ComplianceLevel Defines the compliance level for this client, which may restrict it's capabilities
	//
	// To unset values (set to null), use a PATCH request like this:
	//
	// PATCH /api/v2/clients/{id}
	//
	// {
	//	 "compliance_level": null
	// }
	//
	// For more details on making custom requests, refer to the Auth0 Go SDK examples:
	// https://github.com/auth0/go-auth0/blob/main/EXAMPLES.md#providing-a-custom-user-struct
	ComplianceLevel *string `json:"compliance_level,omitempty"`

	// RequireProofOfPossession Makes the use of Proof-of-Possession mandatory for this client (default: false).
	RequireProofOfPossession *bool `json:"require_proof_of_possession,omitempty"`

	DefaultOrganization *ClientDefaultOrganization `json:"default_organization,omitempty"`

	TokenExchange *ClientTokenExchange `json:"token_exchange,omitempty"`

	// TokenQuota Token Quota configuration, to configure quotas for token issuance for clients.
	//
	// To unset values (set to null), use a PATCH request like this:
	//
	// PATCH /api/v2/clients/{id}
	//
	// {
	//	 "token_quota": null
	// }
	//
	// For more details on making custom requests, refer to the Auth0 Go SDK examples:
	// https://github.com/auth0/go-auth0/blob/main/EXAMPLES.md#providing-a-custom-user-struct
	TokenQuota *TokenQuota `json:"token_quota,omitempty"`

	// Session Transfer settings for the client - Allows Native to Web SSO
	SessionTransfer *SessionTransfer `json:"session_transfer,omitempty"`

	// ResourceServerIdentifier is the identifier of the resource server that this client is associated with.
	ResourceServerIdentifier *string `json:"resource_server_identifier,omitempty"`

	// SkipNonVerifiableCallbackURIConfirmationPrompt controls whether a confirmation prompt is shown during login flows when the redirect URI uses non-verifiable callback URIs (for example, a custom URI schema such as `myapp://`, or `localhost`).
	//
	// To unset values (set to null), use a PATCH request like this:
	// PATCH /api/v2/clients/{id}
	// {
	//	 "skip_non_verifiable_callback_uri_confirmation_prompt": null
	// }
	//
	// For more details on making custom requests, refer to the Auth0 Go SDK examples:
	// https://github.com/auth0/go-auth0/blob/main/EXAMPLES.md#providing-a-custom-user-struct
	SkipNonVerifiableCallbackURIConfirmationPrompt *bool `json:"skip_non_verifiable_callback_uri_confirmation_prompt,omitempty"`

	// OrganizationDiscoveryMethods is the method for discovering organizations during the `pre_login_prompt`.
	// `email` allows users to find their organization by entering their email address and performing domain matching, while `organization_name`
	// requires users to enter the organization name directly. These methods can be combined.
	// Setting this property requires that OrganizationRequireBehavior is set to `pre_login_prompt`.
	// To unset values (set to null), use a PATCH request like this:
	// PATCH /api/v2/clients/{id}
	// {
	//	 "organization_discovery_methods": null
	// }
	//
	// For more details on making custom requests, refer to the Auth0 Go SDK examples:
	// https://github.com/auth0/go-auth0/blob/main/EXAMPLES.md#providing-a-custom-user-struct
	OrganizationDiscoveryMethods *[]string `json:"organization_discovery_methods,omitempty"`

	// B2BIntegrationConfiguration configures the client as a B2B Integration client
	// (Enterprise Connect). It is set at create time: it cannot be added to, or removed
	// from, an existing client via PATCH, only its contents updated.
	B2BIntegrationConfiguration *B2BIntegrationConfiguration `json:"b2b_integration_configuration,omitempty"`

	// AsyncApprovalNotificationChannels is an array of notification channels for contacting
	// the user when their approval is required.
	//
	// Valid values: "guardian-push", "email".
	//
	// Default value: ["guardian-push"]
	//
	// To unset values (set to null), use a PATCH request like this:
	// PATCH /api/v2/clients/{id}
	// {
	//	 "async_approval_notification_channels": null
	// }
	//
	// For more details on making custom requests, refer to the Auth0 Go SDK examples:
	// https://github.com/auth0/go-auth0/blob/main/EXAMPLES.md#providing-a-custom-user-struct
	AsyncApprovalNotificationChannels *[]string `json:"async_approval_notification_channels,omitempty"`
	// ExpressConfiguration holds the express configuration for the client.
	// Application-specific configuration for use with the OIN Express Configuration feature
	ExpressConfiguration *ExpressConfiguration `json:"express_configuration,omitempty"`

	// MyOrganizationConfiguration holds the configuration for self-service organization
	// features, controlling how organizations are created and managed for this client.
	//
	// To unset values (set to null), use a PATCH request like this:
	// PATCH /api/v2/clients/{id}
	// {
	//	 "my_organization_configuration": null
	// }
	//
	// For more details on making custom requests, refer to the Auth0 Go SDK examples:
	// https://github.com/auth0/go-auth0/blob/main/EXAMPLES.md#providing-a-custom-user-struct
	MyOrganizationConfiguration *MyOrganizationConfiguration `json:"my_organization_configuration,omitempty"`

	// ExternalClientID is the URL of the Client ID Metadata Document.
	// Only present for CIMD-registered clients.
	ExternalClientID *string `json:"external_client_id,omitempty"`

	// AgentID is the identifier of the agent this client is linked to (Early Access).
	// This feature may be unavailable on your tenant.
	//
	// A client can be linked to at most one agent. Sending a different agent ID on update
	// moves the link to that agent. Deleting an agent does not clear this field.
	//
	// To list the clients linked to an agent, pass `management.Parameter("agent_id", id)` to
	// ClientManager.List. This cannot be combined with the `q` parameter.
	//
	// To unset values (set to null), use a PATCH request like this:
	//
	// PATCH /api/v2/clients/{id}
	//
	// {
	//	 "agent_id": null
	// }
	//
	// For more details on making custom requests, refer to the Auth0 Go SDK examples:
	// https://github.com/auth0/go-auth0/blob/main/EXAMPLES.md#providing-a-custom-user-struct
	AgentID *string `json:"agent_id,omitempty"`

	// ExternalMetadataType is the type of external metadata.
	// Value is "cimd" for CIMD-registered clients.
	ExternalMetadataType *string `json:"external_metadata_type,omitempty"`

	// ExternalMetadataCreatedBy indicates who created the external metadata client.
	// Values: "admin" (via Management API), "client" (self-registered), or "unknown".
	ExternalMetadataCreatedBy *string `json:"external_metadata_created_by,omitempty"`

	// ExternalMetadataStatus indicates whether Auth0 can currently resolve the Client ID Metadata
	// Document, from its cache or from the document URL. Values: "available" or "unavailable".
	//
	// This field is read-only and is only present for CIMD-registered clients.
	//
	// This is an Early Access feature and requires it to be enabled for your tenant.
	ExternalMetadataStatus *string `json:"external_metadata_status,omitempty"`

	// JwksURI is the URL for the JSON Web Key Set (JWKS) containing the public keys
	// used for private_key_jwt authentication. Only present for CIMD clients.
	JwksURI *string `json:"jwks_uri,omitempty"`

	// ThirdPartySecurityMode controls the security mode for third-party clients.
	// Immutable after creation. Values: "strict" or "permissive".
	// strict enforces enhanced security controls.
	// permissive preserves pre-existing behavior and is only available to tenants
	// with prior third-party client usage.
	ThirdPartySecurityMode *string `json:"third_party_security_mode,omitempty"`

	// RedirectionPolicy controls whether Auth0 redirects users to the application's
	// callback URL on authentication errors or in email verification flows.
	// Values: "allow_always" or "open_redirect_protection".
	// Only applies when is_first_party is false and third_party_security_mode is strict.
	RedirectionPolicy *string `json:"redirection_policy,omitempty"`

	// FedCMLogin holds the Federated Credential Management login configuration.
	FedCMLogin *FedCMLogin `json:"fedcm_login,omitempty"`

	// GoogleAccountLinking configures Google streamlined account linking for the client.
	GoogleAccountLinking *ClientGoogleAccountLinking `json:"google_account_linking,omitempty"`

	// IdentityAssertionAuthorizationGrant enables the Identity Assertion Authorization Grant (ID-JAG) exchange for the client, used for Cross-App Access.
	IdentityAssertionAuthorizationGrant *IdentityAssertionAuthorizationGrant `json:"identity_assertion_authorization_grant,omitempty"`

	// TokenVaultPrivilegedAccess configures the client as a Token Vault privileged worker,
	// allowing it to request Token Vault tokens on behalf of other users.
	//
	// This is an Early Access feature and requires it to be enabled for your tenant.
	//
	// To unset values (set to null), use a PATCH request like this:
	// PATCH /api/v2/clients/{id}
	// {
	//	 "token_vault_privileged_access": null
	// }
	//
	// For more details on making custom requests, refer to the Auth0 Go SDK examples:
	// https://github.com/auth0/go-auth0/blob/main/EXAMPLES.md#providing-a-custom-user-struct
	TokenVaultPrivilegedAccess *ClientTokenVaultPrivilegedAccess `json:"token_vault_privileged_access,omitempty"`
}

// ClientTokenVaultPrivilegedAccess configures Token Vault privileged worker access for a client.
//
// All three fields are required on every write, on both POST /clients and
// PATCH /clients/{id}. Omitting any one of them is rejected with a 400, so a
// caller must always send the full intended state rather than only the
// sub-fields that changed.
//
// Writing this object also requires the create:client_token_vault_privileged_access
// or update:client_token_vault_privileged_access scope, alongside the matching
// client_credentials scope.
//
// Each field is a pointer to a slice so that an empty array can be
// distinguished from an omitted key:
//
//   - &[]T{...} → replaces the stored value.
//   - &[]T{}    → sends an empty array. PATCH clears the value, while POST
//     rejects an empty IPAllowlist or Grants.
//   - nil       → omits the key, which is an error (see above).
//
// Removing the whole object requires sending a literal `null` for
// `token_vault_privileged_access`, which a nil pointer on Client cannot express
// because of `omitempty`. Use a custom PATCH request for that, as documented on
// Client.TokenVaultPrivilegedAccess.
type ClientTokenVaultPrivilegedAccess struct {
	// Credentials pins the client credentials the privileged worker may
	// authenticate with. Maximum of 2.
	//
	// The array is the complete attachment set: writing it replaces which
	// credentials are attached, and an empty array detaches all of them.
	// Attaching never creates or deletes a credential record, and a credential
	// cannot be deleted while it is still attached.
	//
	// The accepted shape differs per endpoint. POST /clients takes credential
	// material and creates the credentials inline, where CredentialType and PEM
	// are required, Name, KeyID, Algorithm and ExpiresAt are optional, and ID is
	// rejected. PATCH /clients/{id} takes only references to existing
	// credentials, so ID is the only field accepted there.
	//
	// GET /clients/{id} returns just the ID of each attached credential. Use
	// ClientManager.ListCredentials to read the full metadata.
	Credentials *[]Credential `json:"credentials,omitempty"`

	// IPAllowlist is the list of permitted IPv4 or IPv6 addresses, or CIDR ranges,
	// from which the privileged worker may request tokens. Maximum of 10 entries.
	//
	// Required on every write; POST rejects an empty array.
	IPAllowlist *[]string `json:"ip_allowlist,omitempty"`

	// Grants pins the connections, and the scopes within them, that the privileged
	// worker may request tokens for. Maximum of 5 grants, with a maximum of 20
	// scopes in total across all of them, and no repeated connections.
	//
	// Required on every write; POST rejects an empty array.
	Grants *[]ClientTokenVaultPrivilegedGrant `json:"grants,omitempty"`
}

// ClientTokenVaultPrivilegedGrant pins the scopes of a single connection that a
// Token Vault privileged worker is allowed to request tokens for.
type ClientTokenVaultPrivilegedGrant struct {
	// Connection is the name of the connection the grant applies to. The
	// connection does not need to exist when the grant is configured; it is
	// validated at runtime.
	Connection *string `json:"connection,omitempty"`

	// Scopes the privileged worker may request on the connection.
	// Must be non-empty and must not contain duplicates.
	Scopes *[]string `json:"scopes,omitempty"`
}

// IdentityAssertionAuthorizationGrant enables the Identity Assertion Authorization Grant (ID-JAG) exchange for the client, used for Cross-App Access.
type IdentityAssertionAuthorizationGrant struct {
	// Active controls whether the client can exchange ID-JAGs for access tokens.
	Active *bool `json:"active,omitempty"`
}

// ExpressConfiguration represents the OIN Express Configuration settings for a client.
// This is used for Okta Integration Network (OIN) applications to configure SSO and SCIM provisioning.
type ExpressConfiguration struct {
	// InitiateLoginURITemplate is the URI users should bookmark to log in to this application.
	// Variable substitution is permitted for the following properties: organization_name, organization_id, and connection_name.
	InitiateLoginURITemplate *string `json:"initiate_login_uri_template,omitempty"`
	// UserAttributeProfileID is the ID of the user attribute profile to use for this application.
	UserAttributeProfileID *string `json:"user_attribute_profile_id,omitempty"`
	// ConnectionProfileID is the ID of the connection profile to use for this application.
	ConnectionProfileID *string `json:"connection_profile_id,omitempty"`
	// EnableClient indicates when true, all connections made via express configuration will be enabled for this application.
	EnableClient *bool `json:"enable_client,omitempty"`
	// EnableOrganization When true, all connections made via express configuration will have the associated organization enabled.
	EnableOrganization *bool `json:"enable_organization,omitempty"`
	// LinkedClients is a list of client IDs that are linked to this express configuration (e.g. web or mobile clients).
	LinkedClients *[]LinkedClient `json:"linked_clients,omitempty"`
	// OktaOINClientID is the unique identifier for the Okta OIN Express Configuration Client, which Okta will use for this application.
	OktaOINClientID *string `json:"okta_oin_client_id,omitempty"`
	// AdminLoginDomain is the domain that admins are expected to log in via for authenticating for express configuration.
	AdminLoginDomain *string `json:"admin_login_domain,omitempty"`
	// OktaOINListingURL is the application's listing URL in the Okta Integration Network catalog.
	OktaOINListingURL *string `json:"okta_oin_listing_url,omitempty"`
	// OINSubmissionID is the identifier of the published application in the OKTA OIN.
	OINSubmissionID *string `json:"oin_submission_id,omitempty"`
}

// LinkedClient represents a client that is linked to an Express Configuration client.
// This is typically used to associate web or mobile clients with an OIN Express Configuration.
type LinkedClient struct {
	// ClientID is the ID of the linked client.
	ClientID *string `json:"client_id,omitempty"`
}

// MyOrganizationConfiguration represents the self-service organization configuration
// for a client application. It controls how organizations are created and managed,
// including which connection strategies are allowed and how connection deletion is handled.
type MyOrganizationConfiguration struct {
	// ConnectionProfileID is the ID of the connection profile to use when creating
	// organizations for this client.
	ConnectionProfileID *string `json:"connection_profile_id,omitempty"`

	// UserAttributeProfileID is the ID of the user attribute profile to use when
	// creating organizations for this client.
	UserAttributeProfileID *string `json:"user_attribute_profile_id,omitempty"`

	// AllowedStrategies is the list of connection strategies that are allowed when
	// creating organizations for this client (e.g. "okta", "samlp").
	AllowedStrategies *[]string `json:"allowed_strategies,omitempty"`

	// ConnectionDeletionBehavior controls the behavior when deleting connections
	// associated with organizations for this client.
	// Possible values: "allow", "allow_if_empty".
	ConnectionDeletionBehavior *string `json:"connection_deletion_behavior,omitempty"`

	// InvitationLandingClientID is the client ID used as the invitation landing page
	// when creating invitations through the My Organization API.
	InvitationLandingClientID *string `json:"invitation_landing_client_id,omitempty"`

	// ThirdPartyClientAccess controls whether third-party clients can access organizations
	// created for this client through the My Organization API.
	ThirdPartyClientAccess *MyOrganizationThirdPartyClientAccess `json:"third_party_client_access,omitempty"`

	// EnforcePermissionCeiling limits the permissions that organization admins can assign
	// to members to only those held by the admin themselves.
	EnforcePermissionCeiling *bool `json:"enforce_permission_ceiling,omitempty"`

	// EnforceSelfAssignmentRestriction prevents organization admins from assigning
	// permissions to themselves.
	EnforceSelfAssignmentRestriction *bool `json:"enforce_self_assignment_restriction,omitempty"`
}

// MyOrganizationThirdPartyClientAccess represents the third-party client access policy for
// organizations created through the My Organization API.
type MyOrganizationThirdPartyClientAccess struct {
	// DefaultValue is the default third-party client access value applied to organizations
	// created for this client. Currently the API only accepts "block"; "allow" is rejected
	// with a 400 error.
	DefaultValue *string `json:"default_value,omitempty"`

	// AllowedValues is the list of third-party client access values that can be set on
	// organizations created for this client through the My Organization API.
	// Possible values: "allow", "block". Required whenever ThirdPartyClientAccess is set.
	AllowedValues *[]string `json:"allowed_values,omitempty"`
}

// ClientTokenExchange allows configuration for token exchange.
type ClientTokenExchange struct {
	AllowAnyProfileOfType *[]string `json:"allow_any_profile_of_type,omitempty"`
}

// B2BIntegrationConfiguration configures a client as a B2B Integration client
// (Enterprise Connect).
type B2BIntegrationConfiguration struct {
	// IntegrationType is the type of B2B integration.
	// Valid values: "custom_auth_server", "third_party", "application".
	IntegrationType *string `json:"integration_type,omitempty"`

	// SSOProfiles is the list of self-service SSO profile ids linked to this client.
	SSOProfiles *[]string `json:"sso_profiles,omitempty"`
}

// ClientDefaultOrganization allows the support for client credentials feature.
type ClientDefaultOrganization struct {
	Flows          *[]string `json:"flows,omitempty"`
	OrganizationID *string   `json:"organization_id,omitempty"`
}

// ClientSignedRequestObject is used to configure JWT-secured Authorization Requests (JAR) settings for our Client.
type ClientSignedRequestObject struct {
	// Indicates whether the JAR requests are mandatory
	Required *bool `json:"required,omitempty"`

	// Credentials used to sign the JAR requests
	Credentials *[]Credential `json:"credentials,omitempty"`
}

// CleanForPatch removes unnecessary fields from the client object before patching.
func (c *Client) CleanForPatch() {
	if c.SignedRequestObject != nil && c.SignedRequestObject.Credentials != nil {
		var credentials []Credential

		for _, cred := range *c.SignedRequestObject.Credentials {
			if cred.ID != nil && *cred.ID != "" {
				credentials = append(credentials, Credential{ID: cred.ID})
			}
		}

		c.SignedRequestObject.Credentials = &credentials
	}

	if c.ClientAuthenticationMethods != nil && c.ClientAuthenticationMethods.TLSClientAuth != nil && c.ClientAuthenticationMethods.TLSClientAuth.Credentials != nil {
		var credentials []Credential

		for _, cred := range *c.ClientAuthenticationMethods.TLSClientAuth.Credentials {
			if cred.ID != nil && *cred.ID != "" {
				credentials = append(credentials, Credential{ID: cred.ID})
			}
		}

		c.ClientAuthenticationMethods.TLSClientAuth.Credentials = &credentials
	}

	if c.ClientAuthenticationMethods != nil && c.ClientAuthenticationMethods.SelfSignedTLSClientAuth != nil && c.ClientAuthenticationMethods.SelfSignedTLSClientAuth.Credentials != nil {
		var credentials []Credential

		for _, cred := range *c.ClientAuthenticationMethods.SelfSignedTLSClientAuth.Credentials {
			if cred.ID != nil && *cred.ID != "" {
				credentials = append(credentials, Credential{ID: cred.ID})
			}
		}

		c.ClientAuthenticationMethods.SelfSignedTLSClientAuth.Credentials = &credentials
	}

	if c.ClientAuthenticationMethods != nil && c.ClientAuthenticationMethods.PrivateKeyJWT != nil && c.ClientAuthenticationMethods.PrivateKeyJWT.Credentials != nil {
		var credentials []Credential

		for _, cred := range *c.ClientAuthenticationMethods.PrivateKeyJWT.Credentials {
			if cred.ID != nil && *cred.ID != "" {
				credentials = append(credentials, Credential{ID: cred.ID})
			}
		}

		c.ClientAuthenticationMethods.PrivateKeyJWT.Credentials = &credentials
	}

	// PATCH /clients/{id} rejects any credential field other than `id`, so reduce
	// a read-back credential list to bare IDs. Entries without an ID are left
	// untouched rather than dropped: dropping them would silently detach the
	// worker's credentials, whereas passing them through surfaces the API error.
	if c.TokenVaultPrivilegedAccess != nil && c.TokenVaultPrivilegedAccess.Credentials != nil {
		credentials := []Credential{}
		reducible := true

		for _, cred := range *c.TokenVaultPrivilegedAccess.Credentials {
			if cred.ID == nil || *cred.ID == "" {
				reducible = false
				break
			}

			credentials = append(credentials, Credential{ID: cred.ID})
		}

		if reducible {
			c.TokenVaultPrivilegedAccess.Credentials = &credentials
		}
	}
}

// ClientJWTConfiguration is used to configure JWT settings for our Client.
type ClientJWTConfiguration struct {
	// The amount of seconds the JWT will be valid (affects exp claim)
	LifetimeInSeconds *int `json:"-"`

	// True if the client secret is base64 encoded, false otherwise. Defaults to
	// true
	SecretEncoded *bool `json:"secret_encoded,omitempty"`

	Scopes *map[string]string `json:"scopes,omitempty"`

	// Algorithm used to sign JWTs. Can be `HS256` or `RS256`. `PS256` available via addon"
	Algorithm *string `json:"alg,omitempty"`
}

// ClientAnonymousSessions configures anonymous session support for a client.
type ClientAnonymousSessions struct {
	// Active indicates whether this client is allowed to create anonymous sessions.
	Active *bool `json:"active,omitempty"`
}

// Optional OIDC scopes that can be listed in ClientOIDCSupport.AllowedScopes.
// The `openid` scope is implied and rejected by the API.
const (
	OIDCScopeProfile = "profile"
	OIDCScopeEmail   = "email"
	OIDCScopeAddress = "address"
	OIDCScopePhone   = "phone"
)

// ClientOIDCSupport configures the OIDC scopes a client is allowed to request.
//
// The API rejects the following combinations: IsAllowed false with scopes,
// AllowedScopes together with AllowAllScopes true, `openid` in AllowedScopes,
// duplicate scopes and unknown keys. An empty AllowedScopes list is valid.
type ClientOIDCSupport struct {
	// IsAllowed indicates whether the client may request optional OIDC scopes.
	// It is required whenever the object is sent.
	IsAllowed *bool `json:"is_allowed,omitempty"`

	// AllowedScopes is the list of optional scopes the client may request, e.g. OIDCScopeProfile.
	AllowedScopes *[]string `json:"allowed_scopes,omitempty"`

	// AllowAllScopes indicates whether the client may request all optional scopes.
	AllowAllScopes *bool `json:"allow_all_scopes,omitempty"`
}

// ClientNativeSocialLogin is used to configure Native Social Login for our Client.
type ClientNativeSocialLogin struct {
	// Native Social Login support for the Apple connection
	Apple *ClientNativeSocialLoginSupportEnabled `json:"apple,omitempty"`

	// Native Google Login support for the Google connection Enable Sign in with Google (Android 4.4+) using Credentials Manager
	Google *ClientNativeSocialLoginSupportEnabled `json:"google,omitempty"`

	// Native Social Login support for the Facebook connection
	Facebook *ClientNativeSocialLoginSupportEnabled `json:"facebook,omitempty"`
}

// ClientNativeSocialLoginSupportEnabled used to indicate if support is enabled or not.
type ClientNativeSocialLoginSupportEnabled struct {
	Enabled *bool `json:"enabled,omitempty"`
}

// ClientMobile is used to configure mobile app settings.
type ClientMobile struct {
	Android *ClientMobileAndroid `json:"android,omitempty"`
	IOS     *ClientMobileIOS     `json:"ios,omitempty"`
}

// ClientMobileAndroid is used to configure Android app settings.
type ClientMobileAndroid struct {
	AppPackageName *string   `json:"app_package_name,omitempty"`
	KeyHashes      *[]string `json:"sha256_cert_fingerprints,omitempty"`
}

// ClientMobileIOS is used to configure iOS app settings.
type ClientMobileIOS struct {
	TeamID *string `json:"team_id,omitempty"`
	AppID  *string `json:"app_bundle_identifier,omitempty"`
}

// ClientRefreshToken is used to configure the Refresh Token settings for our Client.
type ClientRefreshToken struct {
	// Refresh token rotation type. Can be "rotating" or "non-rotating".
	RotationType *string `json:"rotation_type,omitempty"`

	// Refresh token expiration type. Can be "expiring" or "non-expiring".
	ExpirationType *string `json:"expiration_type,omitempty"`

	// Period in seconds where the previous refresh token can be exchanged
	// without triggering breach detection.
	Leeway *int `json:"leeway,omitempty"`

	// Period in seconds for which refresh tokens will remain valid
	TokenLifetime *int `json:"token_lifetime,omitempty"`

	// Whether the refresh tokens should remain valid indefinitely.
	// If false, "TokenLifetime" should be set.
	InfiniteTokenLifetime *bool `json:"infinite_token_lifetime,omitempty"`

	// Whether the inactive refresh tokens should remain valid indefinitely.
	InfiniteIdleTokenLifetime *bool `json:"infinite_idle_token_lifetime,omitempty"`

	// Period in seconds after which inactive refresh tokens will expire.
	IdleTokenLifetime *int `json:"idle_token_lifetime,omitempty"`

	// A collection of policies governing multi-resource refresh token exchange (MRRT), defining how refresh tokens can be used across different resource servers
	Policies *[]ClientRefreshTokenPolicy `json:"policies,omitempty"`
}

// ClientRefreshTokenPolicy is used to configure the Refresh Token policies for our Client.
type ClientRefreshTokenPolicy struct {
	// The identifier of the resource server to which the Multi Resource Refresh Token Policy applies
	Audience *string `json:"audience,omitempty"`

	// The resource server permissions granted under the Multi Resource Refresh Token Policy, defining the context in which an access token can be used
	Scope *[]string `json:"scope,omitempty"`
}

// Credential is used to configure Client Credentials.
type Credential struct {
	// The ID of the credential.
	ID *string `json:"id,omitempty"`
	// The name of the credential
	Name *string `json:"name,omitempty"`
	// The key identifier of the credential.
	KeyID *string `json:"kid,omitempty"`
	// The type of credential.
	CredentialType *string `json:"credential_type,omitempty"`
	// PEM-formatted public key or X509 certificate.
	PEM *string `json:"pem,omitempty"`
	// Algorithm which will be used with the credential.
	Algorithm *string `json:"alg,omitempty"`
	// Parse expiry from x509 certificate. If `true`, attempts to parse the expiry date from the provided PEM.
	ParseExpiryFromCert *bool `json:"parse_expiry_from_cert,omitempty"`
	// The time that this credential was created.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// The time that this credential was last updated.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// The time that this credential will expire.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// Subject Distinguished Name. Mutually exclusive with `pem` property.
	SubjectDN *string `json:"subject_dn,omitempty"`
	// The SHA256 thumbprint of the x509_cert certificate.
	ThumbprintSHA256 *string `json:"thumbprint_sha256,omitempty"`
}

// ClientAuthenticationMethods defines client authentication method settings for the client.
type ClientAuthenticationMethods struct {
	PrivateKeyJWT *PrivateKeyJWT `json:"private_key_jwt,omitempty"`

	// TLSClientAuth defines the `tls_client_auth` client authentication method settings for the client.
	// If the property is defined, the client is configured to use CA-based mTLS authentication method
	TLSClientAuth *TLSClientAuth `json:"tls_client_auth,omitempty"`

	// SelfSignedTLSClientAuth defines the `self_signed_tls_client_auth` client authentication method settings for the client.
	// If the property is defined, the client is configured to use mTLS authentication method utilizing self-signed certificate
	SelfSignedTLSClientAuth *SelfSignedTLSClientAuth `json:"self_signed_tls_client_auth,omitempty"`

	// WorkloadFederation defines the `workload_federation` client authentication method settings for the client.
	// If the property is defined, the client is configured to authenticate with a token from a workload identity issuer.
	// It can only be set when the client is created.
	WorkloadFederation *WorkloadFederation `json:"workload_federation,omitempty"`
}

// WorkloadFederation defines the `workload_federation` client authentication method settings for the client.
type WorkloadFederation struct {
	// The ID of the workload identity issuer the client trusts. It must reference an existing issuer in the tenant.
	IssuerID *string `json:"issuer_id,omitempty"`

	// The rules that the claims of a workload token must match.
	Rules *[]WorkloadFederationRule `json:"rules,omitempty"`
}

// WorkloadFederationRule defines a rule that a claim of a workload token must match.
type WorkloadFederationRule struct {
	// The claim to check. It must be a claim that the referenced issuer maps.
	Claim *string `json:"claim,omitempty"`

	// The value the claim must match. It is an exact value or a prefix that ends in `*`.
	Pattern *string `json:"pattern,omitempty"`
}

// TLSClientAuth defines the `tls_client_auth` client authentication method settings for the client.
type TLSClientAuth struct {
	// Fully defined credentials that will be enabled on the client for CA-based mTLS authentication.
	// A list of unique and previously created credential IDs enabled on the client for CA-based mTLS authentication.
	Credentials *[]Credential `json:"credentials,omitempty"`
}

// SelfSignedTLSClientAuth defines the `self_signed_tls_client_auth` client authentication method settings for the client.
type SelfSignedTLSClientAuth struct {
	// Fully defined credentials that will be enabled on the client for mTLS authentication utilizing self-signed certificate.
	// A list of unique and previously created credential IDs enabled on the client for mTLS authentication utilizing self-signed certificate.
	Credentials *[]Credential `json:"credentials,omitempty"`
}

// PrivateKeyJWT defines the `private_key_jwt` client authentication method settings for the client.
type PrivateKeyJWT struct {
	Credentials *[]Credential `json:"credentials,omitempty"`
}

// OIDCBackchannelLogout defines the `oidc_backchannel_logout` settings for the client.
//
// Deprecated: use OIDCLogout instead of OIDCBackchannelLogout.
type OIDCBackchannelLogout struct {
	BackChannelLogoutURLs *[]string `json:"backchannel_logout_urls,omitempty"`
}

// OIDCLogout defines the `oidc_logout` settings for the client.
type OIDCLogout struct {
	BackChannelLogoutURLs            *[]string                         `json:"backchannel_logout_urls,omitempty"`
	BackChannelLogoutInitiators      *BackChannelLogoutInitiators      `json:"backchannel_logout_initiators,omitempty"`
	BackChannelLogoutSessionMetadata *BackChannelLogoutSessionMetadata `json:"backchannel_logout_session_metadata,omitempty"`
}

// BackChannelLogoutSessionMetadata defines the setting for OIDC logout session metadata for a Client.
type BackChannelLogoutSessionMetadata struct {
	Include *bool `json:"include,omitempty"`
}

// BackChannelLogoutInitiators defines the setting for OIDC logout initiators for a Client.
type BackChannelLogoutInitiators struct {
	Mode               *string   `json:"mode,omitempty"`
	SelectedInitiators *[]string `json:"selected_initiators,omitempty"`
}

// SessionTransfer Transfer defines the setting to allow Native to Web SSO session transfer.
type SessionTransfer struct {
	CanCreateSessionTransferToken *bool                      `json:"can_create_session_transfer_token,omitempty"`
	AllowedAuthenticationMethods  *[]string                  `json:"allowed_authentication_methods,omitempty"`
	EnforceDeviceBinding          *string                    `json:"enforce_device_binding,omitempty"`
	AllowRefreshToken             *bool                      `json:"allow_refresh_token,omitempty"`
	EnforceOnlineRefreshTokens    *bool                      `json:"enforce_online_refresh_tokens,omitempty"`
	EnforceCascadeRevocation      *bool                      `json:"enforce_cascade_revocation,omitempty"`
	Delegation                    *SessionTransferDelegation `json:"delegation,omitempty"`
}

// SessionTransferDelegation holds configuration for delegation (impersonation) access using Session Transfer Tokens.
type SessionTransferDelegation struct {
	// AllowDelegatedAccess indicates whether delegation (impersonation) access is allowed using Session Transfer Tokens.
	// Default value is false.
	AllowDelegatedAccess *bool `json:"allow_delegated_access,omitempty"`
	// EnforceDeviceBinding indicates the device binding enforcement for delegation (impersonation) access.
	// If set to 'ip', device binding is enforced by IP. If set to 'asn', device binding is enforced by ASN.
	// Default value is ip.
	EnforceDeviceBinding *string `json:"enforce_device_binding,omitempty"`
}

// FedCMLogin defines the Federated Credential Management login configuration.
type FedCMLogin struct {
	// Google holds the Google FedCM configuration.
	Google *FedCMLoginGoogle `json:"google,omitempty"`
}

// FedCMLoginGoogle defines the Google FedCM configuration.
type FedCMLoginGoogle struct {
	// IsEnabled shows the Google FedCM prompt on New Universal Login when true.
	IsEnabled *bool `json:"is_enabled,omitempty"`
}

// ClientGoogleAccountLinking defines the Google account linking configuration.
type ClientGoogleAccountLinking struct {
	// AllowStreamlinedLinking enables Google streamlined account linking for the client.
	AllowStreamlinedLinking *bool `json:"allow_streamlined_linking,omitempty"`
}

// ClientAddons defines the `addons` settings for a Client.
type ClientAddons struct {
	AWS                  *AWSClientAddon                  `json:"aws,omitempty"`
	AzureBlob            *AzureBlobClientAddon            `json:"azure_blob,omitempty"`
	AzureSB              *AzureSBClientAddon              `json:"azure_sb,omitempty"`
	Box                  *BoxClientAddon                  `json:"box,omitempty"`
	CloudBees            *CloudBeesClientAddon            `json:"cloudbees,omitempty"`
	Concur               *ConcurClientAddon               `json:"concur,omitempty"`
	Dropbox              *DropboxClientAddon              `json:"dropbox,omitempty"`
	EchoSign             *EchoSignClientAddon             `json:"echosign,omitempty"`
	Egnyte               *EgnyteClientAddon               `json:"egnyte,omitempty"`
	Firebase             *FirebaseClientAddon             `json:"firebase,omitempty"`
	Layer                *LayerClientAddon                `json:"layer,omitempty"`
	MSCRM                *MSCRMClientAddon                `json:"mscrm,omitempty"`
	NewRelic             *NewRelicClientAddon             `json:"newrelic,omitempty"`
	Office365            *Office365ClientAddon            `json:"office365,omitempty"`
	RMS                  *RMSClientAddon                  `json:"rms,omitempty"`
	Salesforce           *SalesforceClientAddon           `json:"salesforce,omitempty"`
	SalesforceAPI        *SalesforceAPIClientAddon        `json:"salesforce_api,omitempty"`
	SalesforceSandboxAPI *SalesforceSandboxAPIClientAddon `json:"salesforce_sandbox_api,omitempty"`
	// SAML2 Addon configuration. Set this property to indicate that the Addon should be enabled, all settings are optional.
	// The first entry in `Callbacks` should be the URL to post the SAML Token to.
	SAML2          *SAML2ClientAddon          `json:"samlp,omitempty"`
	SAPAPI         *SAPAPIClientAddon         `json:"sap_api,omitempty"`
	SharePoint     *SharePointClientAddon     `json:"sharepoint,omitempty"`
	Sentry         *SentryClientAddon         `json:"sentry,omitempty"`
	Slack          *SlackClientAddon          `json:"slack,omitempty"`
	SpringCM       *SpringCMClientAddon       `json:"springcm,omitempty"`
	SSOIntegration *SSOIntegrationClientAddon `json:"sso_integration,omitempty"`
	WAMS           *WAMSClientAddon           `json:"wams,omitempty"`
	// WS-Fed Addon. Set this property to indicate the Addon should be enabled and then store the
	// configuration in `Callbacks` and `ClientAliases` properties on the Client.
	// The first entry in `Callbacks` should be the URL to post the SAML Token to.
	// ClientAliases should include the Realm which is the identifier sent by the application.
	WSFED   *WSFEDClientAddon   `json:"wsfed,omitempty"`
	Zendesk *ZendeskClientAddon `json:"zendesk,omitempty"`
	Zoom    *ZoomClientAddon    `json:"zoom,omitempty"`
}

// AWSClientAddon defines the `aws` settings for a client.
type AWSClientAddon struct {
	Principal         *string `json:"principal,omitempty"`
	Role              *string `json:"role,omitempty"`
	LifetimeInSeconds *int    `json:"lifetime_in_seconds,omitempty"`
}

// AzureBlobClientAddon defines the `azure_blob` settings for a client.
type AzureBlobClientAddon struct {
	AccountName      *string `json:"accountName,omitempty"`
	StorageAccessKey *string `json:"storageAccessKey,omitempty"`
	ContainerName    *string `json:"containerName,omitempty"`
	BlobName         *string `json:"blobName,omitempty"`
	Expiration       *int    `json:"expiration,omitempty"`
	SignedIdentifier *string `json:"signedIdentifier,omitempty"`
	BlobRead         *bool   `json:"blob_read,omitempty"`
	BlobWrite        *bool   `json:"blob_write,omitempty"`
	BlobDelete       *bool   `json:"blob_delete,omitempty"`
	ContainerRead    *bool   `json:"container_read,omitempty"`
	ContainerWrite   *bool   `json:"container_write,omitempty"`
	ContainerDelete  *bool   `json:"container_delete,omitempty"`
	ContainerList    *bool   `json:"container_list,omitempty"`
}

// AzureSBClientAddon defines the `azure_sb` settings for a client.
type AzureSBClientAddon struct {
	Namespace  *string `json:"namespace,omitempty"`
	SASKeyName *string `json:"sasKeyName,omitempty"`
	SASKey     *string `json:"sasKey,omitempty"`
	EntityPath *string `json:"entityPath,omitempty"`
	Expiration *int    `json:"expiration,omitempty"`
}

// BoxClientAddon defines the `box` settings for a client.
type BoxClientAddon struct {
}

// CloudBeesClientAddon defines the `cloudbees` settings for a client.
type CloudBeesClientAddon struct {
}

// ConcurClientAddon defines the `concur` settings for a client.
type ConcurClientAddon struct {
}

// DropboxClientAddon defines the `dropbox` settings for a client.
type DropboxClientAddon struct {
}

// EchoSignClientAddon defines the `echosign` settings for a client.
type EchoSignClientAddon struct {
	Domain *string `json:"domain,omitempty"`
}

// EgnyteClientAddon defines the `egnyte` settings for a client.
type EgnyteClientAddon struct {
	Domain *string `json:"domain,omitempty"`
}

// FirebaseClientAddon defines the `firebase` settings for a client.
type FirebaseClientAddon struct {
	Secret            *string `json:"secret,omitempty"`
	PrivateKeyID      *string `json:"private_key_id,omitempty"`
	PrivateKey        *string `json:"private_key,omitempty"`
	ClientEmail       *string `json:"client_email,omitempty"`
	LifetimeInSeconds *int    `json:"lifetime_in_seconds,omitempty"`
}

// LayerClientAddon defines the `layer` settings for a client.
type LayerClientAddon struct {
	ProviderID *string `json:"providerId,omitempty"`
	KeyID      *string `json:"keyId,omitempty"`
	PrivateKey *string `json:"privateKey,omitempty"`
	Principal  *string `json:"principal,omitempty"`
	Expiration *int    `json:"expiration,omitempty"`
}

// MSCRMClientAddon defines the `mscrm` settings for a client.
type MSCRMClientAddon struct {
	URL *string `json:"url,omitempty"`
}

// NewRelicClientAddon defines the `newrelic` settings for a client.
type NewRelicClientAddon struct {
	Account *string `json:"account,omitempty"`
}

// Office365ClientAddon defines the `office365` settings for a client.
type Office365ClientAddon struct {
	Domain     *string `json:"domain,omitempty"`
	Connection *string `json:"connection,omitempty"`
}

// RMSClientAddon defines the `rms` settings for a client.
type RMSClientAddon struct {
	URL *string `json:"url,omitempty"`
}

// SalesforceClientAddon defines the `salesforce` settings for a client.
type SalesforceClientAddon struct {
	EntityID *string `json:"entity_id,omitempty"`
}

// SalesforceAPIClientAddon defines the `salesforce_api` settings for a client.
type SalesforceAPIClientAddon struct {
	ClientID            *string `json:"clientid,omitempty"`
	Principal           *string `json:"principal,omitempty"`
	CommunityName       *string `json:"communityName,omitempty"`
	CommunityURLSection *string `json:"community_url_section,omitempty"`
}

// SalesforceSandboxAPIClientAddon defines the `salesforce_sandbox_api` settings for a client.
type SalesforceSandboxAPIClientAddon struct {
	ClientID            *string `json:"clientid,omitempty"`
	Principal           *string `json:"principal,omitempty"`
	CommunityName       *string `json:"communityName,omitempty"`
	CommunityURLSection *string `json:"community_url_section,omitempty"`
}

// SAML2ClientAddon defines the `SAML2` settings for a Client.
type SAML2ClientAddon struct {
	// The mappings between the Auth0 user profile and the output attributes on the SAML Assertion.
	// Each "name" represents the property name on the Auth0 user profile.
	// Each "value" is the name (including namespace) for the resulting SAML attribute in the assertion.
	Mappings *map[string]string `json:"-"`
	// The mappings between the Auth0 user profile and the output attributes on the SAML Assertion.
	// Each "name" represents the property name on the Auth0 user profile.
	// and each "value" can be either a string or a list of strings representing one or more SAML attribute names (including namespaces).
	FlexibleMappings map[string]interface{} `json:"mappings,omitempty"`
	// The audience of the SAML Assertion.
	Audience *string `json:"audience,omitempty"`
	// The recipient of the SAML Assertion.
	Recipient *string `json:"recipient,omitempty"`
	// Whether a UPN claim should be created.
	CreateUPNClaim *bool `json:"createUpnClaim,omitempty"`
	// If `PassthroughClaimsWithNoMapping` is true and this is false, for each claim that is not mapped to the common profile Auth0 will add a prefix
	// 	http://schema.auth0.com	. If true it will passthrough the claim as-is.
	MapUnknownClaimsAsIs *bool `json:"mapUnknownClaimsAsIs,omitempty"`
	// If true, for each claim that is not mapped to the common profile, Auth0 will passthrough those in the output assertion.
	// If false, those claims won't be mapped.
	PassthroughClaimsWithNoMapping *bool `json:"passthroughClaimsWithNoMapping,omitempty"`
	// If true, it will add more information in the token like the provider used (google, adfs, ad, etc.) and the access_token if available.
	MapIdentities *bool `json:"mapIdentities,omitempty"`
	// Signature algorithm to sign the SAML Assertion or response.
	SignatureAlgorithm *string `json:"signatureAlgorithm,omitempty"`
	// Digest algorithm to calculate digest of the SAML Assertion or response.
	DigestAlgorithm *string `json:"digestAlgorithm,omitempty"`
	Issuer          *string `json:"issuer,omitempty"`
	// Destination of the SAML Response. If not specified, it will be AssertionConsumerUrlof SAMLRequest or Callback URL if there was no SAMLRequest.
	Destination *string `json:"destination,omitempty"`
	// Expiration of the token.
	LifetimeInSeconds *int `json:"lifetimeInSeconds,omitempty"`
	// Whether the SAML Response should be signed. By default, the SAML Assertion will be signed, but not the SAML Response.
	// If true, SAML Response will be signed instead of SAML Assertion.
	SignResponse         *bool   `json:"signResponse,omitempty"`
	NameIdentifierFormat *string `json:"nameIdentifierFormat,omitempty"`
	// Auth0 will try each of the attributes of this array in order. If one of them has a value, it will use that for the Subject/NameID
	NameIdentifierProbes *[]string `json:"nameIdentifierProbes,omitempty"`
	AuthnContextClassRef *string   `json:"authnContextClassRef,omitempty"`
	// When set to true, the xs:type of the element is inferred. Types are xs:string, xs:boolean, xs:double, and xs:anyType.
	// When set to false all xs:type are xs:anyType
	TypedAttributes *bool `json:"typedAttributes,omitempty"`
	// When set to true, the NameFormat is inferred based on the attribute name.
	// NameFormat values are urn:oasis:names:tc:SAML:2.0:attrname-format:uri, urn:oasis:names:tc:SAML:2.0:attrname-format:basic,
	// and urn:oasis:names:tc:SAML:2.0:attrname-format:unspecified.
	// If set to false, the attribute NameFormat is not set in the assertion.
	IncludeAttributeNameFormat *bool `json:"includeAttributeNameFormat,omitempty"`
	// Indicates the protocol binding used for SAML logout responses.
	// By default Auth0 uses HTTP-POST, but you can switch to HTTP-Redirect by setting to `urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect`.
	Binding *string `json:"binding,omitempty"`
	// Optionally indicates the public key certificate used to validate SAML requests. If set, SAML requests will be required to be signed.
	SigningCert *string `json:"signingCert,omitempty"`
	//  An object that controls SAML logout behavior.
	Logout *SAML2ClientAddonLogout `json:"logout,omitempty"`
}

// UnmarshalJSON allows SAML2ClientAddon to accept both map[string]string and map[string]any
// for the "mappings" field when decoding JSON.
func (s *SAML2ClientAddon) UnmarshalJSON(data []byte) error {
	// Define a temporary struct to extract the mappings field as map[string]any
	type saml2Alias SAML2ClientAddon

	aux := &struct {
		Mappings map[string]any `json:"mappings,omitempty"`
		*saml2Alias
	}{
		saml2Alias: (*saml2Alias)(s),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	s.FlexibleMappings = aux.Mappings

	// If all values in mappings are strings, also populate the legacy Mappings field
	if aux.Mappings != nil && allValuesAreString(aux.Mappings) {
		m := make(map[string]string, len(aux.Mappings))
		for k, v := range aux.Mappings {
			m[k] = v.(string)
		}

		s.Mappings = &m
	} else {
		s.Mappings = nil
	}

	return nil
}

// allValuesAreString returns true if all values in the map are strings.
func allValuesAreString(m map[string]any) bool {
	for _, v := range m {
		if _, ok := v.(string); !ok {
			return false
		}
	}

	return true
}

// MarshalJSON ensures that the "mappings" field is serialized as map[string]any,
// but if only the legacy Mappings field is set, it will convert it for output.
func (s *SAML2ClientAddon) MarshalJSON() ([]byte, error) {
	type saml2Alias SAML2ClientAddon

	aux := &struct {
		Mappings map[string]any `json:"mappings,omitempty"`
		*saml2Alias
	}{
		saml2Alias: (*saml2Alias)(s),
		Mappings:   s.FlexibleMappings,
	}

	// If FlexibleMappings is nil but legacy Mappings is set, convert it for output
	if aux.Mappings == nil && s.Mappings != nil {
		m := make(map[string]any, len(*s.Mappings))
		for k, v := range *s.Mappings {
			m[k] = v
		}

		aux.Mappings = m
	}

	return json.Marshal(aux)
}

// SAML2ClientAddonLogout defines the `logout` settings for the SAML2Addon.
type SAML2ClientAddonLogout struct {
	// The service provider (client application)'s Single Logout Service URL, where Auth0 will send logout requests and responses
	Callback *string `json:"callback,omitempty"`
	// Controls whether Auth0 should notify service providers of session termination
	SLOEnabled *bool `json:"slo_enabled,omitempty"`
}

// SAPAPIClientAddon defines the `sap` settings for a client.
type SAPAPIClientAddon struct {
	ClientID             *string `json:"clientid,omitempty"`
	UsernameAttribute    *string `json:"usernameAttribute,omitempty"`
	TokenEndpointURL     *string `json:"tokenEndpointUrl,omitempty"`
	Scope                *string `json:"scope,omitempty"`
	ServicePassword      *string `json:"servicePassword,omitempty"`
	NameIdentifierFormat *string `json:"nameIdentifierFormat,omitempty"`
}

// SentryClientAddon defines the `sentry` settings for a client.
type SentryClientAddon struct {
	OrgSlug *string `json:"org_slug,omitempty"`
	BaseURL *string `json:"base_url,omitempty"`
}

// SharePointClientAddon defines the `sharepoint` settings for a client.
type SharePointClientAddon struct {
	URL         *string   `json:"url,omitempty"`
	ExternalURL *[]string `json:"external_url,omitempty"`
}

// SlackClientAddon defines the `slack` settings for a client.
type SlackClientAddon struct {
	Team *string `json:"team,omitempty"`
}

// SpringCMClientAddon defines the `springcm` settings for a client.
type SpringCMClientAddon struct {
	ACSURL *string `json:"acsurl,omitempty"`
}

// SSOIntegrationClientAddon defines the `sso_integration` settings for a client.
type SSOIntegrationClientAddon struct {
	Name    *string `json:"name,omitempty"`
	Version *string `json:"version,omitempty"`
}

// WAMSClientAddon defines the `wams` settings for a client.
type WAMSClientAddon struct {
	Masterkey *string `json:"masterkey,omitempty"`
}

// ZendeskClientAddon defines the `zendesk` settings for a client.
type ZendeskClientAddon struct {
	AccountName *string `json:"accountName,omitempty"`
}

// ZoomClientAddon defines the `zoom` settings for a client.
type ZoomClientAddon struct {
	Account *string `json:"account,omitempty"`
}

// WSFEDClientAddon is an empty struct used to indicate that the WS-FED Addon should be enabled.
// Configuration for this Addon is stored in the `Callbacks` and `ClientAliases` properties on the Client.
type WSFEDClientAddon struct {
}

// ClientList is a list of Clients.
type ClientList struct {
	List
	Clients []*Client `json:"clients"`
}

// ClientManager manages Auth0 Client resources.
type ClientManager manager

// Create a new client application.
//
// See: https://auth0.com/docs/api/management/v2#!/Clients/post_clients
func (m *ClientManager) Create(ctx context.Context, c *Client, opts ...RequestOption) (err error) {
	return m.management.Request(ctx, "POST", m.management.URI("clients"), c, opts...)
}

// Read a client by its ID.
//
// See: https://auth0.com/docs/api/management/v2#!/Clients/get_clients_by_id
func (m *ClientManager) Read(ctx context.Context, id string, opts ...RequestOption) (c *Client, err error) {
	err = m.management.Request(ctx, "GET", m.management.URI("clients", id), &c, opts...)
	return
}

// List client applications.
//
// For information on how to paginate using this function see https://pkg.go.dev/github.com/auth0/go-auth0/management#hdr-Page_Based_Pagination
//
// See: https://auth0.com/docs/api/management/v2#!/Clients/get_clients
func (m *ClientManager) List(ctx context.Context, opts ...RequestOption) (c *ClientList, err error) {
	err = m.management.Request(ctx, "GET", m.management.URI("clients"), &c, applyListDefaults(opts))
	return
}

// ListWithCheckpointPagination client applications using checkpoint pagination.
// Checkpoint pagination is only supported with the `q` parameter.
// For information on how to paginate using this function see https://pkg.go.dev/github.com/auth0/go-auth0/management#hdr-Checkpoint_Pagination
//
// See: https://auth0.com/docs/api/management/v2#!/Clients/get_clients
func (m *ClientManager) ListWithCheckpointPagination(ctx context.Context, opts ...RequestOption) (c *ClientList, err error) {
	err = m.management.Request(ctx, "GET", m.management.URI("clients"), &c, applyListCheckpointDefaults(opts))
	return
}

// Update a client.
//
// See: https://auth0.com/docs/api/management/v2#!/Clients/patch_clients_by_id
func (m *ClientManager) Update(ctx context.Context, id string, c *Client, opts ...RequestOption) (err error) {
	if c != nil {
		c.CleanForPatch()
	}

	return m.management.Request(ctx, "PATCH", m.management.URI("clients", id), c, opts...)
}

// RotateSecret rotates a client secret.
//
// See: https://auth0.com/docs/api/management/v2#!/Clients/post_rotate_secret
func (m *ClientManager) RotateSecret(ctx context.Context, id string, opts ...RequestOption) (c *Client, err error) {
	err = m.management.Request(ctx, "POST", m.management.URI("clients", id, "rotate-secret"), &c, opts...)
	return
}

// Delete a client and all its related assets (like rules, connections, etc)
// given its ID.
//
// See: https://auth0.com/docs/api/management/v2#!/Clients/delete_clients_by_id
func (m *ClientManager) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return m.management.Request(ctx, "DELETE", m.management.URI("clients", id), nil, opts...)
}

// CreateCredential creates a client application's client credential.
func (m *ClientManager) CreateCredential(ctx context.Context, clientID string, credential *Credential, opts ...RequestOption) error {
	return m.management.Request(ctx, "POST", m.management.URI("clients", clientID, "credentials"), credential, opts...)
}

// UpdateCredential updates a client application's client credential expiry.
func (m *ClientManager) UpdateCredential(ctx context.Context, clientID, credentialID string, credential *Credential, opts ...RequestOption) error {
	credentialClone := &Credential{ExpiresAt: credential.ExpiresAt} // The API only accepts the expires_at property.

	err := m.management.Request(ctx, "PATCH", m.management.URI("clients", clientID, "credentials", credentialID), credentialClone, opts...)
	if err != nil {
		return err
	}

	credential.ID = credentialClone.ID
	credential.Name = credentialClone.Name
	credential.CredentialType = credentialClone.CredentialType
	credential.KeyID = credentialClone.KeyID
	credential.Algorithm = credentialClone.Algorithm
	credential.CreatedAt = credentialClone.CreatedAt
	credential.UpdatedAt = credentialClone.UpdatedAt
	credential.ExpiresAt = credentialClone.ExpiresAt
	// PEM and ParseExpiryFromCert don't get returned.

	return nil
}

// ListCredentials lists client credentials associated with the client application.
//
// For information on how to paginate using this function see https://pkg.go.dev/github.com/auth0/go-auth0/management#hdr-Page_Based_Pagination
func (m *ClientManager) ListCredentials(ctx context.Context, clientID string, opts ...RequestOption) (c []*Credential, err error) {
	err = m.management.Request(ctx, "GET", m.management.URI("clients", clientID, "credentials"), &c, applyListDefaults(opts))
	return
}

// GetCredential gets a client credentials object.
func (m *ClientManager) GetCredential(ctx context.Context, clientID string, credentialID string, opts ...RequestOption) (c *Credential, err error) {
	err = m.management.Request(ctx, "GET", m.management.URI("clients", clientID, "credentials", credentialID), &c, opts...)
	return
}

// DeleteCredential deletes a client credentials object.
func (m *ClientManager) DeleteCredential(ctx context.Context, clientID string, credentialID string, opts ...RequestOption) error {
	return m.management.Request(ctx, "DELETE", m.management.URI("clients", clientID, "credentials", credentialID), nil, opts...)
}

// ReadEnabledConnections returns a list of enabled connections for a client.
func (m *ClientManager) ReadEnabledConnections(ctx context.Context, clientID string, opts ...RequestOption) (c *ConnectionList, err error) {
	err = m.management.Request(ctx, "GET", m.management.URI("clients", clientID, "connections"), &c, applyListCheckpointDefaults(opts))
	return
}

// UnmarshalJSON implements the json.Unmarshaler interface.
//
// It is required to handle the json field lifetime_in_seconds, which can either
// be an int, or a string in older tenants.
func (jc *ClientJWTConfiguration) UnmarshalJSON(b []byte) error {
	type clientJWTConfiguration ClientJWTConfiguration

	type clientJWTConfigurationWrapper struct {
		*clientJWTConfiguration
		RawLifetimeInSeconds interface{} `json:"lifetime_in_seconds,omitempty"`
	}

	alias := &clientJWTConfigurationWrapper{(*clientJWTConfiguration)(jc), nil}

	err := json.Unmarshal(b, alias)
	if err != nil {
		return err
	}

	unexpectedTypeError := fmt.Errorf("unexpected type for field lifetime_in_seconds")

	if alias.RawLifetimeInSeconds != nil {
		switch rawLifetimeInSeconds := alias.RawLifetimeInSeconds.(type) {
		case float64:
			jc.LifetimeInSeconds = auth0.Int(int(rawLifetimeInSeconds))
		case string:
			value, err := strconv.Atoi(rawLifetimeInSeconds)
			if err != nil {
				return unexpectedTypeError
			}

			jc.LifetimeInSeconds = &value
		default:
			return unexpectedTypeError
		}
	}

	return nil
}

// MarshalJSON implements the json.Marshaler interface.
func (jc *ClientJWTConfiguration) MarshalJSON() ([]byte, error) {
	type clientJWTConfiguration ClientJWTConfiguration

	type clientJWTConfigurationWrapper struct {
		*clientJWTConfiguration
		RawLifetimeInSeconds interface{} `json:"lifetime_in_seconds,omitempty"`
	}

	alias := &clientJWTConfigurationWrapper{(*clientJWTConfiguration)(jc), nil}
	if jc.LifetimeInSeconds != nil {
		alias.RawLifetimeInSeconds = jc.LifetimeInSeconds
	}

	return json.Marshal(alias)
}
