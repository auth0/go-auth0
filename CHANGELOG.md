# Change Log

## [v3.15.0](https://github.com/auth0/go-auth0/tree/v3.15.0) (2026-12-16)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.14.0...v3.15.0)

**Breaking Changes**
- Removed the `VerifiableCredentials` client from `management.Management`, together with its request and response types (`CreateVerifiableCredentialTemplateRequestContent`, `UpdateVerifiableCredentialTemplateRequestContent`, `ListVerifiableCredentialTemplatesRequestParameters`, `VerifiableCredentialTemplateResponse`, the `MdlPresentation*` types and the related response contents), as the verifiable credentials templates endpoints are no longer available in the Management API [\#967](https://github.com/auth0/go-auth0/pull/967) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add `IDTokenEncryptedResponseAlg`, `IDTokenEncryptedResponseEncs`, `RequireIDTokenEncryptedResponse`, `UserinfoEncryptedResponseAlg`, `UserinfoEncryptedResponseEncs`, `RequireUserinfoEncryptedResponse`, `UserinfoSignedResponseAlgs`, and `RequireUserinfoSignedResponse` to `ConnectionPropertiesOptions` and `UpdateConnectionOptions`, with the matching enum types [\#967](https://github.com/auth0/go-auth0/pull/967) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OrganizationTemplates.Delete`. The call is idempotent, and the default template and templates assigned to an organization cannot be deleted [\#967](https://github.com/auth0/go-auth0/pull/967) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add typed enums for the flow action types (`FlowActionType` and the per-action types such as `FlowActionStripeAction`), the form node, widget, block, field, and component category types, `FormFieldPaymentConfigChargeTypeEnum`, and `FlowsVaultConnectionAppIDEnum` [\#967](https://github.com/auth0/go-auth0/pull/967) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `FlowActionMailjetSendEmailParamsSender`, `FlowActionMailjetSendEmailParamsRecipient`, `FlowActionMailjetSendEmailParamsCc`, and `FlowActionMailjetSendEmailParamsType` [\#967](https://github.com/auth0/go-auth0/pull/967) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.14.0](https://github.com/auth0/go-auth0/tree/v3.14.0) (2026-12-09)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.13.0...v3.14.0)

**Breaking Changes**
- `AssociateOrganizationClientGrantResponseContent` declared an `ID` (`id`) field that the API never returned. It is replaced by `GrantID` (`grant_id`), and `GetID` and `SetID` are replaced by `GetGrantID` and `SetGrantID` [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- `DisplayName` on the branding theme create, get, get default, and update response types is now optional, so the field changed from `string` to `*string` and `SetDisplayName` now takes a `*string` [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- `Branding.Phone.Templates.Reset` now takes a typed `*management.ResetPhoneTemplateRequestContent` (`ResetPhoneTemplateRequestContent` was previously an alias of `any`, so callers passing other values will no longer compile), and sends a JSON `Content-Type` header [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add `MetricStreams` for managing metric streams with `List`, `Create`, `Get`, `Update`, and `Delete`, with CloudWatch, Datadog, and OTLP destinations [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OrganizationTemplates` with `List`, `Create`, `Get`, `Update`, and `ListOrganizations`, and `Organizations.OrganizationTemplate` with `Get`, `AssignOrganizationTemplate`, and `UnassignOrganizationTemplate` [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `WorkloadIdentityIssuers` for managing workload identity issuers with `List`, `Create`, `Get`, `Update`, and `Delete`, and a `WorkloadIdentityIssuerID` filter on `ListClientsRequestParameters` [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `WorkloadFederation` (`IssuerID` and claim and pattern `Rules`) to `ClientAuthenticationMethod` and `ClientCreateAuthenticationMethod` [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add new `OauthScope` constants for organization templates and workload identity issuers [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `DomainAliasesConfig` to connection profiles and their create, get, and update responses [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `TotalIsCapped` to `ListRolesOffsetPaginatedResponseContent`. When true, `Total` is a lower bound [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `SubjectType` and `AllowAllScopes` to `OrganizationClientGrant` and `AssociateOrganizationClientGrantResponseContent` [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `CreatedAt` and `UpdatedAt` to the phone template responses [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `OrganizationDeletionBehaviorEnum` and `ConnectionDeletionBehaviorEnum` request fields [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `IsAppEntitlementActive` to the organization event stream objects [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `organization.client.added`, `organization.client.removed`, `organization.client.updated`, `role.created`, `role.updated`, `role.deleted`, `user.role.assigned`, and `user.role.deleted` event stream events, including the test event types [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `PageComponentAuth0MyOrganizationSSOProviderManagement` portal page component [\#945](https://github.com/auth0/go-auth0/pull/945) ([fern-api[bot]](https://github.com/apps/fern-api))

**Changed**
- Migrated ID token validation from `jwx` v2 to `jwx` v3, as v2 is no longer maintained. No `jwx` type is part of the exported API, but the errors returned by `OAuth.Login*` and `Passwordless.Login*` for an invalid ID token now have different types and texts (for example an expired token is now an `errors.ParseError` wrapping an `errors.ValidationError`, and messages start with `jwt.Parse: failed to parse token`), so code that matches them with `errors.Is` against `jwx` v2 symbols or by message text must be updated [\#960](https://github.com/auth0/go-auth0/pull/960) ([frederikprijck](https://github.com/frederikprijck))
- ID token validation is now stricter in a few corner cases: a token with `"exp": 0` is rejected as expired, a JWKS response that is a single JWK instead of a key set is rejected when creating the client, and a key with an invalid `x5c` certificate is skipped [\#960](https://github.com/auth0/go-auth0/pull/960) ([frederikprijck](https://github.com/frederikprijck))

**Fixed**
- fix: skip JWKS keys that cannot be parsed when creating the ID token validator, so that a key set containing a key of an unsupported type no longer prevents `authentication.New` from succeeding [\#957](https://github.com/auth0/go-auth0/pull/957) ([frederikprijck](https://github.com/frederikprijck))
- fix: build the default `Auth0-Client` information per client instead of sharing one package-level value, which could cause `concurrent map writes` panics and leak client information between clients created concurrently [\#949](https://github.com/auth0/go-auth0/pull/949) ([jwefers](https://github.com/jwefers))

## [v3.13.0](https://github.com/auth0/go-auth0/tree/v3.13.0) (2026-11-23)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.12.0...v3.13.0)

**Breaking Changes**
- Removed the `GenaiTrial` trial flag from `TenantSettingsFlags`, including its getter and setter [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add `GoogleAccountLinking` (`GoogleAccountLinkingConfiguration`) to the client search, create, get, update, and rotate secret responses, and `GoogleAccountLinkingConfigurationCreate` and `GoogleAccountLinkingConfigurationOrNull` to the client create and update requests [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OktaOinListingURL` to `ExpressConfiguration` and `ExpressConfigurationOrNull` [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ClientCredentialAlgorithmEnumEs256` (`"ES256"`) and `ClientCredentialAlgorithmEnumPs384` (`"PS384"`) as valid `ClientCredentialAlgorithmEnum` values [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ClientID` and `AllowedAudiences` to the connection options types [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `MatchType` (`PasswordDictionaryMatchTypeEnum`) to `ConnectionPasswordOptionsDictionary` [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `KeyUse` (`ConnectionKeyUseEnum`) to `PostConnectionKeysRequestContent` and `RotateConnectionKeysRequestContent`, so encryption keys can be provisioned and rotated for OIDC and Okta connections [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `UniversalLogoutConfig` (`SelfServiceProfileSSOTicketUniversalLogoutConfig`) to `CreateSelfServiceProfileSSOTicketRequestContent` [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `LogStreamFilterGroupNameEnumAgentGatewayAuthenticationFail`, `LogStreamFilterGroupNameEnumAgentGatewayOperationFail`, and `LogStreamFilterGroupNameEnumAgentGatewayOperationSuccess` as valid `LogStreamFilterGroupNameEnum` values [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ResourceServerTypeEnumModelContextProtocolServer` (`"model_context_protocol_server"`) as a valid `ResourceServerTypeEnum` value [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `IncludeUserProfileSizeHeaderEnum` [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))

**Changed**
- `CreateEmailProviderRequestContent.Credentials` is now optional and omitted from the request when unset [\#941](https://github.com/auth0/go-auth0/pull/941) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.12.0](https://github.com/auth0/go-auth0/tree/v3.12.0) (2026-11-12)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.11.0...v3.12.0)

**Added**
- feat: add `SignupBehavior` (`ConnectionSignupBehaviorEnum`) to `ConnectionPasskeyAuthenticationMethod` [\#931](https://github.com/auth0/go-auth0/pull/931) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ScreenGroupNameEnumPendingConsent` (`"pending-consent"`) as a valid `ScreenGroupNameEnum` value [\#931](https://github.com/auth0/go-auth0/pull/931) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.11.0](https://github.com/auth0/go-auth0/tree/v3.11.0) (2026-11-04)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.10.0...v3.11.0)

**Added**
- feat: add `Users.ListConsentSigningKeys`, `Users.GetConsentSigningKey`, and `Users.DeleteConsentSigningKey`, along with the `ConsentSigningKey` type [\#911](https://github.com/auth0/go-auth0/pull/911) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OidcSupport` (`ClientOidcSupport`) to the client types, and to the client search, create, get, update, and rotate secret responses [\#911](https://github.com/auth0/go-auth0/pull/911) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OtpSettings` (`ConnectionOtpSettings`, `ConnectionOtpChannelSettings`) to the connection options types [\#911](https://github.com/auth0/go-auth0/pull/911) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `CrossAppAccessRequestingApp` to the SAML connection types [\#911](https://github.com/auth0/go-auth0/pull/911) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Type` (`ResourceServerTypeEnum`) to the resource server requests and responses, including `ResourceServerTypeEnumUniversalCommerceProtocolServer` [\#911](https://github.com/auth0/go-auth0/pull/911) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add a `Status` filter to `ListSegmentsRequestParameters` [\#911](https://github.com/auth0/go-auth0/pull/911) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `Portals` service with `List`, `Create`, `Get`, `Update`, and `Delete`, along with the portal page, navigation, sidebar, and custom code types [\#913](https://github.com/auth0/go-auth0/pull/913) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OidcSupport` (`ClientProfileClientConfigurationOidcSupport`) to `ClientProfileClientConfiguration` [\#913](https://github.com/auth0/go-auth0/pull/913) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `AgentID` to the client types, and an `AgentID` filter to `ListClientsRequestParameters` [\#913](https://github.com/auth0/go-auth0/pull/913) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `AgentSubjectClaims` to the resource server types [\#913](https://github.com/auth0/go-auth0/pull/913) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.10.0](https://github.com/auth0/go-auth0/tree/v3.10.0) (2026-10-19)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.9.0...v3.10.0)

**Breaking Changes**
- Removed the CAPTCHA policies API (`AttackProtection.CaptchaPolicies`) and its related types, as it is not part of the supported API surface. This covers the `List`, `Create`, `Get`, `Update`, and `Delete` methods, the `AttackProtectionCaptchaPolicy*` and `CaptchaPolicyAction*` types, `CaptchaActiveProviderEnum`, and the create and update request types [\#901](https://github.com/auth0/go-auth0/pull/901) ([fern-api[bot]](https://github.com/apps/fern-api))
- `attackprotection.ErrorCodes` no longer maps `409` to `ConflictError`, as it was only used by these endpoints [\#901](https://github.com/auth0/go-auth0/pull/901) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add a `Transaction` field to `EventStreamCloudEventContext`, with the new `EventStreamCloudEventContextTransaction` type (`acr_values`, `locale`, `login_hint`, `prompt`, `protocol`, `redirect_uri`, `requested_scopes`, `response_mode`, `response_type`, `state`, `ui_locales`) and its getters and setter [\#901](https://github.com/auth0/go-auth0/pull/901) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `EventStreamCloudEventContextTransactionProtocolEnum`, `EventStreamCloudEventContextTransactionResponseModeEnum`, and `EventStreamCloudEventContextTransactionResponseTypeItemEnum` enums [\#901](https://github.com/auth0/go-auth0/pull/901) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `GuardianFactorNameEnumPasskey` (`"passkey"`) as a valid Guardian factor name [\#901](https://github.com/auth0/go-auth0/pull/901) ([fern-api[bot]](https://github.com/apps/fern-api))

**Fixed**
- fix: mark `allocation_strategy` as required on `CreateExperimentRequestContent`, matching the API. `AllocationStrategy` is now a plain `AllocationStrategyEnum` instead of a pointer, and `SetAllocationStrategy` takes the value [\#901](https://github.com/auth0/go-auth0/pull/901) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.9.0](https://github.com/auth0/go-auth0/tree/v3.9.0) (2026-10-14)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.8.0...v3.9.0)

**Added**
- feat: add `ClientProfiles` for managing client profiles with `List`, `Create`, `Get`, `Update`, and `Delete`, along with the `ClientProfile`, `ClientProfileApplyPolicy`, and `ClientProfileClientConfiguration` types [\#898](https://github.com/auth0/go-auth0/pull/898) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `AttackProtection.CaptchaPolicies` for managing captcha policies with `List`, `Create`, `Get`, `Update`, and `Delete`, along with the `CaptchaPolicyAction` types and `CaptchaActiveProviderEnum` [\#898](https://github.com/auth0/go-auth0/pull/898) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ClientGrants.Search` with the `SearchClientGrantsRequestParameters`, `SearchClientGrantsResponseContent`, and `ClientGrantSortFieldEnum` types [\#898](https://github.com/auth0/go-auth0/pull/898) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Clients.PreviewCimdMetadata` for previewing a Client ID Metadata Document, along with `ExternalMetadataStatus` on client responses and `ClientIDMetadataDocumentDynamicRegistrationSupported` on the tenant settings request and response types [\#898](https://github.com/auth0/go-auth0/pull/898) ([fern-api[bot]](https://github.com/apps/fern-api))

**Fixed**
- fix: redact `Proxy-Authorization` headers in debug dumps, which were previously logged in plain text [\#896](https://github.com/auth0/go-auth0/pull/896) ([developerkunal](https://github.com/developerkunal))

## [v3.8.0](https://github.com/auth0/go-auth0/tree/v3.8.0) (2026-10-09)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.7.0...v3.8.0)

**Breaking Changes**
- Removed `Experimentation.Experiments.UpdateStatus` and `Experimentation.FeatureFlags.UpdateStatus`, along with the `UpdateExperimentStatusRequestContent`, `UpdateExperimentStatusResponseContent`, `UpdateFeatureFlagStatusRequestContent`, and `UpdateFeatureFlagStatusResponseContent` types. The status is now set through the update request using the `Status` field on `Experiments.Update` and `FeatureFlags.Update` [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))
- Removed `SearchOrganization.Metadata` along with its getter and setter [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))
- `A0Stream` on all `EventStreamCloudEvent<Event>CloudEvent` types is now optional, so the field changed from `string` to `*string` and `SetA0Stream` now takes a `*string` [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))
- `DisplayName` on `ConnectionResponseCommon` and the `ConnectionResponseContent<Strategy>` types is now required, so the field changed from `*string` to `string` and `SetDisplayName` now takes a `string`. No endpoint returns these types, so client calls are not affected [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add `Clients.Search` for searching clients with SCIM or Lucene filter syntax, along with the `SearchClientsRequestParameters` (`Q`, `Parser`, `Fields`, `IncludeFields`, `Take`, `From`, `Sort`), `SearchClientsResponseContent`, `ClientSearchResponse`, and `ClientSortFieldEnum` (`name`, `updated_at`) types [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add passwordless OTP on database connections to the Authentication API with `Passwordless.ChallengeWithEmail`, `Passwordless.ChallengeWithPhoneNumber`, and `Passwordless.LoginWithOTPChallenge`, along with the `ChallengeWithEmailRequest`, `ChallengeWithPhoneNumberRequest`, `ChallengeResponse`, and `LoginWithOTPChallengeRequest` types. `authentication.Error` also gains the `ValidationErrors` and `MFARequirements` fields with nil safe getters, along with the `authentication.ValidationError`, `authentication.MFARequirements`, and `authentication.MFAFactor` types [\#884](https://github.com/auth0/go-auth0/pull/884) ([developerkunal](https://github.com/developerkunal))
- feat: add `option.WithTenantDomain` and `core.RequestOptions.TenantDomain`, which set the default base URL to `https://<tenantDomain>/api/v2` when passed to `client.NewWithOptions` without a custom base URL [\#889](https://github.com/auth0/go-auth0/pull/889) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OidcSupport` (`ClientOidcSupportPatch`) to `UpdateClientRequestContent`, `EnforceAnonSessionTransferNetworkBinding` (`ClientAnonymousSessionTransferNetworkBindingEnum`: `asn`, `ip`, `none`) to the client request and response types, and `DpopStrictRefreshTokenBinding` to the tenant settings types [\#889](https://github.com/auth0/go-auth0/pull/889) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `GetBody()` to typed API errors [\#889](https://github.com/auth0/go-auth0/pull/889) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: support Auth0-managed System Roles on `Roles.List` by passing `auth0` as `OwnerID`, and add the `RoleOwnerIDFilter` and `RoleOwnerID` string aliases for `OwnerID` on the list parameters and role response types, along with the `SystemRoleOwnerID` type (`SystemRoleOwnerIDAuth0`) [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `FormSubmissionMode` (`BruteForceProtectionFormSubmissionModeEnum`: `auto`, `manual`) to the brute force protection settings request and response types [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `GoogleWorkspace` provisioning (`ConnectionProfileProvisioningGoogleWorkspace` with `SyncUsers`) to `ConnectionProfileProvisioning` and `ConnectionProfileStrategyOverridesProvisioning`, along with `EnabledFeaturesEnumDirectorySync` [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Status` (`SegmentStatusEnum`: `active`, `archived`) to experimentation segments [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OrganizationMemberAccessLevel` (`none`, `readonly`, `limited`, `full`) to the organization connection added and updated event stream objects [\#893](https://github.com/auth0/go-auth0/pull/893) ([fern-api[bot]](https://github.com/apps/fern-api))

**Changed**
- Responses with `Content-Encoding: gzip` that the HTTP client did not decompress are now decompressed before decoding, and the wait between retries now stops when the context is cancelled [\#889](https://github.com/auth0/go-auth0/pull/889) ([fern-api[bot]](https://github.com/apps/fern-api))

**Fixed**
- fix: preserve all `SegmentMatchExpression` variants (`contains`, `starts_with`, `ends_with`, and `exists`) on a JSON round trip. Previously every variant other than `contains` was dropped and serialized as `{"contains":null}`, which the API rejects with a 400 [\#889](https://github.com/auth0/go-auth0/pull/889) ([fern-api[bot]](https://github.com/apps/fern-api))
- fix: honor `option.WithoutRetries()` when it is passed to the client constructor, and skip the retry wait after the final attempt [\#889](https://github.com/auth0/go-auth0/pull/889) ([fern-api[bot]](https://github.com/apps/fern-api))
- fix: reject non-compact JWS serialization when validating ID tokens [\#885](https://github.com/auth0/go-auth0/pull/885) ([developerkunal](https://github.com/developerkunal))

## [v3.7.0](https://github.com/auth0/go-auth0/tree/v3.7.0) (2026-09-30)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.6.0...v3.7.0)

**Breaking Changes**
- Removed the `Organizations.OrganizationTemplate` client (`Get`, `AssignOrganizationTemplate`, and `UnassignOrganizationTemplate`), a beta feature that was exposed before it was ready for the stable release [\#881](https://github.com/auth0/go-auth0/pull/881) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add the `Experimentation` client for A/B testing, with `Experiments` (`List`, `Create`, `Get`, `Update`, `Delete`, `AdvanceRamp`, `UpdateStatus`, `Validate`), `FeatureFlags` (`List`, `Create`, `Get`, `Update`, `Delete`, `UpdateStatus`), `FeatureFlags.Variations` (`List`, `Create`, `Get`, `Update`, `Delete`), and `Segments` (`List`, `Create`, `Get`, `Update`, `Delete`) [\#881](https://github.com/auth0/go-auth0/pull/881) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `RequireConsentNonRepudiation` to `ResourceServers.Create` and `ResourceServers.Update` (and the resource-server response types) for non-repudiation of consents [\#881](https://github.com/auth0/go-auth0/pull/881) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Thumbprints` and `ThumbprintsSha384` connection options (with the `ConnectionThumbprints` and `ConnectionThumbprintsSha384` types) for validating SAML signatures over WS-Federation [\#881](https://github.com/auth0/go-auth0/pull/881) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OidcSupport` (the `ClientOidcSupportPost` type with `IsAllowed`, `AllowAllScopes`, and `AllowedScopes`) to `Clients.Create`, along with the `my-account` value on `AsyncApprovalNotificationsChannelsEnum` [\#881](https://github.com/auth0/go-auth0/pull/881) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.6.0](https://github.com/auth0/go-auth0/tree/v3.6.0) (2026-09-16)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.5.0...v3.6.0)

**Added**
- feat: add resource server access token configuration via a new `AccessToken` field on `ResourceServers.Create`, `ResourceServers.Update`, and `Tenants.Settings.Update`, along with the `ResourceServerAccessToken`, `ResourceServerAccessTokenClaimsMapping`, `ResourceServerAccessTokenCustomClaimsMapping`, and `ResourceServerAccessTokenCustomClaimsMappingRule` types [\#868](https://github.com/auth0/go-auth0/pull/868) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OrganizationMemberAccessLevel` on `Organizations.Connections.Create` and `Organizations.Connections.Update`, along with the `OrganizationMemberAccessLevelEnum` (`none`, `readonly`, `limited`, `full`) and `OrganizationMemberAccessLevelEnumWithNull` types [\#868](https://github.com/auth0/go-auth0/pull/868) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `EnforcePermissionCeiling` and `EnforceSelfAssignmentRestriction` fields to the client My Organization patch, post, and response configuration types [\#868](https://github.com/auth0/go-auth0/pull/868) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.5.0](https://github.com/auth0/go-auth0/tree/v3.5.0) (2026-09-11)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.4.0...v3.5.0)

**Breaking Changes**
- Removed the top-level `OrganizationTemplates` client (`List`, `Create`, `Get`, `Update`, and `ListOrganizations`), a Limited EA feature that was exposed before it was ready; it will return once it reaches general EA [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))
- Removed and renamed beta `-mcp` values on `ConnectionStrategyEnum` and `ConnectionIdentityProviderEnum`: dropped the `-mcp` suffix on `asana`, `atlassian`, `gitlab`, and `slack`; removed `docusign`, `figma`, `gusto`, `heroku`, `intercom`, `pagerduty`, `supabase`, `vercel`, and `xero`; `notion`, `cloudflare`, `hubspot`, `linear`, and `sentry` still use the `-mcp` suffix [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add `Organizations.Search` for the checkpoint-paginated `/organizations/search` endpoint, along with the `SearchOrganization`, `SearchOrganizationsPaginatedResponseContent`, and `OrganizationSortFieldEnum` types [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ResourceServers.Search`, along with the `SearchResourceServersResponseContent`, `ResourceServerSearchResponse`, `ResourceServerSortFieldEnum`, and `ResourceServerSubjectTypeAuthorization` types (including the anonymous-user and client policy enums) [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add top-level `Guardian.Get` and `Guardian.Set` for Guardian settings, along with the `GetGuardianSettingsResponseContent` and `SetGuardianSettingsResponseContent` types [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Guardian.Factors.Email.Get` and `Guardian.Factors.Email.Set` for the email MFA factor, along with the `GetEmailFactorSettingsResponseContent` and `SetEmailFactorSettingsResponseContent` types [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Guardian.Factors.Phone.Get` and `Guardian.Factors.Phone.Set` for overall phone factor settings [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Experimentation.Experiments.AdvanceRamp`, along with the `AdvanceRampResponseContent` type [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `AnonymousSessions` type (with `CreateAnonymousSessions` and `UpdateAnonymousSessions`) to client configuration [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `GatewayTimeoutError` type and map HTTP `504` responses to it [\#866](https://github.com/auth0/go-auth0/pull/866) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.4.0](https://github.com/auth0/go-auth0/tree/v3.4.0) (2026-09-02)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.3.0...v3.4.0)

**Breaking Changes**
- Renamed `EventStreamCloudEventContextTenant.TenantID` (`json:"tenant_id"`) to `ID` (`json:"id"`), replacing the `GetTenantID`/`SetTenantID` accessors with `GetID`/`SetID`, to match the API contract [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- Removed the `ClientAppTypeEnumB2BIntegration` (`b2b_integration`) `app_type` value, which was released in beta by mistake; B2B integration is now configured through the new `b2b_integration_configuration` client field [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add `OrganizationTemplates` client with `List` (checkpoint-paginated, sorted by `id`), `Create`, `Get`, `Update`, and `ListOrganizations`, plus the `Organizations.OrganizationTemplate` client with `Get`, `AssignOrganizationTemplate`, and `UnassignOrganizationTemplate`, along with the `OrganizationTemplate` and `OrganizationTemplateAssignedOrganization` types (role visibility policy and override, allowed strategies, use-for-organization-discovery, and `organization_deletion_behavior`/`connection_deletion_behavior` options) and the `create:organization_templates`, `read:organization_templates`, and `update:organization_templates` OAuth scopes [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `HTTPMessageSignature` field to `NetworkACLMatch` so a tenant network ACL rule can match on an HTTP Message Signature, along with the `NetworkAclHttpMessageSignature`, `NetworkAclHttpMessageSignatureKey`, and `NetworkAclHttpMessageSignatureKeys` types [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Keys.NetworkACLs.Delete` to delete a network ACL key, along with the `OauthScopeDeleteNetworkACLKeys` (`delete:network_acl_keys`) scope [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `B2BIntegrationConfiguration` type (carrying `sso_profiles` and an `integration_type` enum) via a `B2BIntegrationConfiguration` field on the client create, update, get, and rotate-secret payloads [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add SCIM provisioning to connection profiles via the `Provisioning` field, with the `ConnectionProfileProvisioning`, `ConnectionProfileProvisioningSCIM`, `ConnectionProfileProvisioningSCIMTokens`, `ConnectionProfileProvisioningSCIMTokenScopes`, `ConnectionProfileProvisioningSCIMTokenScopeEnum`, `ConnectionProfileProvisioningSCIMTokenDefaultExpiry`, and `ConnectionProfileProvisioningSCIMTokenMaxAllowedExpiry` types [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add Pushed Authorization Request support to OIDC and Okta connection options via the `EnablePushedAuthorizationRequests`, `PushedAuthorizationRequestEndpoint`, and `RequirePushedAuthorizationRequests` fields [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `DiscoveryURL` and `OidcMetadata` to SAML connection options, and `CrossAppAccessResourceApp` (the `CrossAppAccessResourceApp` type) to SAML connection create, update, and response content [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `ServerKey` field to `FormWidgetGMapsAddressConfig` [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `LocalResourceDiscovery` flag to `TenantSettingsFlags` [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `ActionTriggerTypeEnumPostCredentialValidation` (`post-credential-validation`) action trigger type [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add the `UnprocessableEntityError` type and map HTTP `422` responses to it [\#856](https://github.com/auth0/go-auth0/pull/856) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v3.3.0](https://github.com/auth0/go-auth0/tree/v3.3.0) (2026-08-19)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.2.0...v3.3.0)

**Added**
- feat: add `Keys.NetworkACLs.List` and `Keys.NetworkACLs.Get` to read the keys used to verify HTTP Message Signatures on Network ACL rules, along with the `NetworkACLKey` and `GetAllKeysNetworkACLsResponseContent` types and the `OauthScopeReadNetworkACLKeys` (`read:network_acl_keys`) scope [\#846](https://github.com/auth0/go-auth0/pull/846) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `MatchAll` field (`NetworkACLRuleMatchAllEnum`) to `NetworkACLRule` so a rule can match all traffic unconditionally; it is mutually exclusive with `Match` and `NotMatch` [\#846](https://github.com/auth0/go-auth0/pull/846) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add connection profile cross-app access support via the `CrossAppAccessResourceApp` field on `CreateConnectionProfileRequestContent`, `UpdateConnectionProfileRequestContent`, `ConnectionProfile`, and the connection profile create, get, and update response types, plus the `ConnectionProfileCrossAppAccessResourceApp` and `ConnectionProfileCrossAppAccessResourceAppStatus` types with their `enabled` and `disabled` enum values [\#846](https://github.com/auth0/go-auth0/pull/846) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add client My Organization third-party client access via the `ThirdPartyClientAccess` field on `ClientMyOrganizationPostConfiguration`, `ClientMyOrganizationPatchConfiguration`, and `ClientMyOrganizationResponseConfiguration`, plus the `ClientMyOrganizationThirdPartyClientAccessConfiguration` type with its `allow` and `block` default value and allowed values enums [\#846](https://github.com/auth0/go-auth0/pull/846) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `UseOauthSpecScope` field (`ConnectionUseOauthSpecScope`) to `ConnectionPropertiesOptions`, `UpdateConnectionOptions`, `ConnectionOptionsOidc`, `ConnectionOptionsCommonOidc`, and `ConnectionOptionsOkta` to send space-delimited scopes per the OAuth 2.0 spec instead of comma-delimited when calling the identity provider's authorization endpoint [\#846](https://github.com/auth0/go-auth0/pull/846) ([fern-api[bot]](https://github.com/apps/fern-api))

**Changed**
- Flows endpoints now return `*management.NotFoundError` for 404 responses instead of a generic API error [\#846](https://github.com/auth0/go-auth0/pull/846) ([fern-api[bot]](https://github.com/apps/fern-api))
- docs: correct the client field list on `Clients.Create`, `Clients.Update`, and in `reference.md` to reference `custom_login_page_on` instead of `custom_login_page_off`, and clarify on `Connections.Update` that any unspecified option falls back to its default even when that differs from the existing value [\#846](https://github.com/auth0/go-auth0/pull/846) ([fern-api[bot]](https://github.com/apps/fern-api))

**Fixed**
- fix: send the `Auth0-Client` and `User-Agent` headers when a custom HTTP client is passed to `client.New`. The client given through `option.WithHTTPClient` is now wrapped instead of replacing the one the SDK configures, so its transport, timeout, and proxy settings are kept alongside the SDK headers, and the client itself is left unmodified [\#852](https://github.com/auth0/go-auth0/pull/852) ([developerkunal](https://github.com/developerkunal))

## [v3.2.0](https://github.com/auth0/go-auth0/tree/v3.2.0) (2026-08-05)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.1.0...v3.2.0)

**Added**
- feat: add `Agents` client with `List` (cursor-paginated), `Create`, `Read`, `Delete`, and `Update` methods [\#842](https://github.com/auth0/go-auth0/pull/842) ([developerkunal](https://github.com/developerkunal))
- feat: add `Organizations.Clients` client with `List` (checkpoint-paginated), `Create`, `Delete`, `Get`, and `Update` methods for managing organization-client associations, and expose `IsAppEntitlementActive` and `Client` on organization responses [\#842](https://github.com/auth0/go-auth0/pull/842) ([developerkunal](https://github.com/developerkunal))
- feat: add `Organizations.Roles.Groups` client with `List` to retrieve the groups assigned to a role within an organization [\#842](https://github.com/auth0/go-auth0/pull/842) ([developerkunal](https://github.com/developerkunal))
- feat: add `Keys.NetworkACLs` client with `Create` for keys used to verify HTTP Message Signatures on Network ACL rules [\#842](https://github.com/auth0/go-auth0/pull/842) ([developerkunal](https://github.com/developerkunal))
- feat: add `Connections.DirectoryProvisioning.AddSynchronizedGroupSelections` and `Connections.DirectoryProvisioning.DeleteSynchronizedGroupSelections` methods [\#842](https://github.com/auth0/go-auth0/pull/842) ([developerkunal](https://github.com/developerkunal))
- feat: add `Type` (`RoleTypeEnum`) and `OwnerID` fields to role responses and requests for organization-level roles [\#842](https://github.com/auth0/go-auth0/pull/842) ([developerkunal](https://github.com/developerkunal))

**Fixed**
- fix: `EventStreams.Deliveries.List` now decodes the `deliveries` list and `next` cursor from the response object and returns a `*core.Page[...]`, so pagination works and the `next` cursor is surfaced. Previously it decoded the response directly into a slice, which did not match the endpoint's payload [\#842](https://github.com/auth0/go-auth0/pull/842) ([developerkunal](https://github.com/developerkunal))
- fix: apply default query parameters when a paginated `List` receives a nil request, so defaults such as `include_totals` are sent instead of being dropped [\#843](https://github.com/auth0/go-auth0/pull/843) ([developerkunal](https://github.com/developerkunal))

## [v3.1.0](https://github.com/auth0/go-auth0/tree/v3.1.0) (2026-07-22)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v3.0.0...v3.1.0)

**Added**
- feat: add connection cross-app access resource app support via the `CrossAppAccessResourceApp` field (with `CreateCrossAppAccessResourceApp`, `UpdateCrossAppAccessResourceApp`, and `ConnectionCrossAppAccessResourceApp` types and status enums) on the connection create and update requests [\#834](https://github.com/auth0/go-auth0/pull/834) ([developerkunal](https://github.com/developerkunal))
- feat: add client identity assertion authorization grant support via the `IdentityAssertionAuthorizationGrant` field (`CreateIdentityAssertionAuthorizationGrant`, `UpdateIdentityAssertionAuthorizationGrant` types) on the client requests [\#834](https://github.com/auth0/go-auth0/pull/834) ([developerkunal](https://github.com/developerkunal))
- feat: add self-service profile `ThirdPartyClientAccessConfig` type and `ThirdPartyClientAccessConfig` field on the SSO ticket request [\#834](https://github.com/auth0/go-auth0/pull/834) ([developerkunal](https://github.com/developerkunal))
- feat: add branding theme `Identifiers` field and the `BrandingThemeIdentifiers` type with login display, phone display formatting, and phone display masking enums [\#834](https://github.com/auth0/go-auth0/pull/834) ([developerkunal](https://github.com/developerkunal))
- feat: add session `Actor` field with the `SessionActorMetadata` type and the `SessionActorClaimValue` union (`SessionActorClaimValueVisitor`) [\#834](https://github.com/auth0/go-auth0/pull/834) ([developerkunal](https://github.com/developerkunal))
- feat: add `SuspiciousIPThrottlingPreCustomTokenExchangeStage` to the suspicious IP throttling attack protection stages [\#834](https://github.com/auth0/go-auth0/pull/834) ([developerkunal](https://github.com/developerkunal))

## [v3.0.0](https://github.com/auth0/go-auth0/tree/v3.0.0) (2026-07-15)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.14.0...v3.0.0)

**⚠️ BREAKING CHANGES**

This is the v3.0.0 major release. The module path changes from `github.com/auth0/go-auth0/v2` to `github.com/auth0/go-auth0/v3`, which every application must update. Please review the [Migration Guide](./MIGRATION_GUIDE.md) for detailed upgrade instructions.

**Breaking Changes**
- **BREAKING**: Module path changed from `github.com/auth0/go-auth0/v2` to `github.com/auth0/go-auth0/v3`. Update your `go get` command and all imports.
- Removed the `Users.FederatedConnectionsTokensets` sub-client (its `List` and `Delete` methods) and the `FederatedConnectionTokenSet` type [\#823](https://github.com/auth0/go-auth0/pull/823) ([fern-api[bot]](https://github.com/apps/fern-api))
- Removed the `ConnectionFederatedConnectionsAccessTokens` type and the `FederatedConnectionsAccessTokens` field from `ConnectionPropertiesOptions`, `UpdateConnectionOptions`, `ConnectionOptionsAzureAd`, and `ConnectionOptionsCommonOidc` [\#823](https://github.com/auth0/go-auth0/pull/823) ([fern-api[bot]](https://github.com/apps/fern-api))
- Removed the `asn` value from `ClientSessionTransferDelegationDeviceBindingEnum`; the only supported value is now `ip` [\#823](https://github.com/auth0/go-auth0/pull/823) ([fern-api[bot]](https://github.com/apps/fern-api))
- Changed `ListRolesOffsetPaginatedResponseContent` `Start`, `Limit`, and `Total` fields from `*float64` to `float64` (JSON tags drop `omitempty`), so the setter signatures change accordingly [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- Replaced the shared `ConnectionAttributeIdentifier` type with per-attribute `EmailAttributeIdentifier`, `PhoneAttributeIdentifier`, and `UsernameAttributeIdentifier` types, changing the `Identifier` field type and `GetIdentifier`/`SetIdentifier` signatures on `EmailAttribute`, `PhoneAttribute`, and `UsernameAttribute` [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- Replaced `PhoneProviderProtectionBackoffStrategyEnumNone` (`"none"`) with `PhoneProviderProtectionBackoffStrategyEnumDefault` (`"default"`) [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add organization role members endpoint (`Organizations.Roles.Members.List`) with cursor pagination and the `RoleMember`, `ListOrganizationRoleMembersResponseContent`, and `ListOrganizationRoleMembersRequestParameters` types [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add organization third-party client access via the `ThirdPartyClientAccess` field (`OrganizationThirdPartyClientAccessEnum`) on organization request and response types [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `OrganizationID` field to `UserGrant` [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add token vault privileged access `Grants` field and the `TokenVaultPrivilegedAccessGrant` type on `ClientTokenVaultPrivilegedAccessWithCredentialID` and `ClientTokenVaultPrivilegedAccessWithPublicKey` [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add connection OIDC discovery via `DiscoveryURL` and `OidcMetadata` fields (and the `ConnectionsOidcMetadata` type) on `ConnectionPropertiesOptions` and `UpdateConnectionOptions` [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `DefaultMethodPhoneNumberIdentifierEnum` (`password`, `phone_otp`) for the phone attribute identifier default method [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add connection event stream events (`connection.created`, `connection.deleted`, `connection.updated`) to the event stream enums with their CloudEvent type enums [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Auth0Managed` field to `NetworkACLMatch` (available in both `match` and `not_match`) [\#822](https://github.com/auth0/go-auth0/pull/822) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `confirmation` value to `PartialGroupsEnum` [\#822](https://github.com/auth0/go-auth0/pull/822) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `NotFoundErrorBody` and `TooManyRequestsErrorBody` types and their error-code definitions [\#814](https://github.com/auth0/go-auth0/pull/814) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.14.0](https://github.com/auth0/go-auth0/tree/v2.14.0) (2026-06-24)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.13.0...v2.14.0)

**Breaking Changes**
- Changed user date fields (`CreatedAt`, `UpdatedAt`, `LastLogin`, `LastPasswordReset`, `MultifactorLastModified`) on `CreateUserResponseContent`, `GetUserResponseContent`, `UpdateUserResponseContent`, and `UserResponseSchema` from `*UserDateSchema` to `*time.Time`, and removed the `UserDateSchema` type and `UserDateSchemaVisitor` interface [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))
- Changed identity `UserID` fields on `UserIdentitySchema` and `DeleteUserIdentityResponseContentItem` to the string-or-integer `UserID` union (from `*string`/`string`) [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))
- Changed `UpdateClientRequestContent` `NativeSocialLogin` to `*NativeSocialLoginPatch` and `FedcmLogin` to `*FedCmLoginPatch` [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add phone provider protection API (`Management.AttackProtection.PhoneProviderProtection`) with `Get` and `Patch` methods and the `PhoneProviderProtectionBackoffStrategyEnum` [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add native social login configuration types (`NativeSocialLoginPatch`, `NativeSocialLoginApplePatch`, `NativeSocialLoginFacebookPatch`, `NativeSocialLoginGooglePatch`) and FedCM login configuration types (`FedCmLoginPatch`, `FedCmLoginGooglePatch`) [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add token vault privileged access types (`ClientTokenVaultPrivilegedAccessWithCredentialID`, `ClientTokenVaultPrivilegedAccessWithPublicKey`, `TokenVaultPrivilegedAccessIPAllowlistEntry`) [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `CrossAppAccessRequestingApp` field and type to `CreateConnectionResponseContent` and `GetConnectionResponseContent` [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `PhoneVerified`, `Multifactor`, `MultifactorLastModified`, `LastIP`, `LastLogin`, and `LastPasswordReset` fields to user response types [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `auth_email_by_code` value to `EmailTemplateNameEnum` [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))

**Fixed**
- fix: map HTTP `409` responses on self-service profiles to `ConflictError` [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))
- fix: preserve the raw JSON payload on `EventStreamSubscribeEventsResponseContent` so unknown union members round-trip through marshal/unmarshal and validation [\#801](https://github.com/auth0/go-auth0/pull/801) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.13.0](https://github.com/auth0/go-auth0/tree/v2.13.0) (2026-06-10)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.12.0...v2.13.0)

**Breaking Changes**
- Removed branding `identifiers` configuration: the `Identifiers` field on `GetBrandingResponseContent`, `UpdateBrandingResponseContent`, and `UpdateBrandingRequestContent`, along with the `BrandingIdentifiers`, `UpdateBrandingIdentifiers`, `BrandingPhoneDisplay`, `UpdateBrandingPhoneDisplay` types and the `BrandingLoginDisplayEnum`, `BrandingPhoneMaskingEnum`, `BrandingPhoneFormattingEnum` (and their `UpdateBranding` counterparts) enums [\#788](https://github.com/auth0/go-auth0/pull/788) ([fern-api[bot]](https://github.com/apps/fern-api))
- Changed `SetID` signature on phone template types (`PhoneTemplate`, `CreatePhoneTemplateResponseContent`, `GetPhoneTemplateResponseContent`, `UpdatePhoneTemplateResponseContent`, `ResetPhoneTemplateResponseContent`) from `SetID(id string)` to `SetID(id *string)` [\#788](https://github.com/auth0/go-auth0/pull/788) ([fern-api[bot]](https://github.com/apps/fern-api))

**Added**
- feat: add tenant security headers configuration (`TenantSettings.SecurityHeaders`) with Content Security Policy (`ContentSecurityPolicyConfig`, `CspPolicy`, `CspDirectives`, `CspReportTo`, reporting endpoints) and XSS protection (`XSSProtectionConfig`) support [\#788](https://github.com/auth0/go-auth0/pull/788) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add minute-based session lifetime fields (`SessionLifetimeInMinutes`, `IdleSessionLifetimeInMinutes`, `EphemeralSessionLifetimeInMinutes`, `IdleEphemeralSessionLifetimeInMinutes`) to `UpdateTenantSettingsRequestContent` [\#788](https://github.com/auth0/go-auth0/pull/788) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `id_token_session_expiry_supported` field to connection types [\#788](https://github.com/auth0/go-auth0/pull/788) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `invitation_landing_client_id` field to client my-organization configuration types [\#788](https://github.com/auth0/go-auth0/pull/788) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.12.0](https://github.com/auth0/go-auth0/tree/v2.12.0) (2026-05-28)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.11.0...v2.12.0)

**Added**
- feat: add tenant `country_codes` setting for phone identifier filtering with `allow`/`deny` modes [\#785](https://github.com/auth0/go-auth0/pull/785) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Stream.LastRetryMs()` accessor exposing the most recent SSE `retry:` interval [\#785](https://github.com/auth0/go-auth0/pull/785) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add organization groups API (`Management.Organizations.Groups`) for listing groups assigned to an organization [\#784](https://github.com/auth0/go-auth0/pull/784) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add organization group roles API (`Management.Organizations.Groups.Roles`) for assigning, listing, and unassigning roles on a group [\#784](https://github.com/auth0/go-auth0/pull/784) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add organization member effective roles API (`Management.Organizations.Members.EffectiveRoles`) with group source drill-down [\#784](https://github.com/auth0/go-auth0/pull/784) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add user effective roles API (`Management.Users.EffectiveRoles`) with group source drill-down [\#784](https://github.com/auth0/go-auth0/pull/784) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add user effective permissions API (`Management.Users.EffectivePermissions`) with role source drill-down [\#784](https://github.com/auth0/go-auth0/pull/784) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add tenant role groups API (`Management.Roles.Groups`) for assigning, listing, and unassigning groups on a role [\#784](https://github.com/auth0/go-auth0/pull/784) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add groups roles API (`Management.Groups.Roles`) for assigning, listing, and unassigning roles on a group [\#783](https://github.com/auth0/go-auth0/pull/783) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add rate limit policies API (`Management.RateLimitPolicies`) with full CRUD support [\#783](https://github.com/auth0/go-auth0/pull/783) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: stream endpoints (`Management.Events.Subscribe`) now auto-reconnect by default on mid-stream disconnects, preserving `Last-Event-ID` and honoring server-sent `retry:` directives, with a 5-attempt budget and a 30s backoff ceiling [\#783](https://github.com/auth0/go-auth0/pull/783) ([developerkunal](https://github.com/developerkunal))
- feat: add `option.WithMaxStreamReconnectAttempts` to tune the reconnect budget and `option.WithoutStreamReconnection` to opt out of auto-reconnect [\#783](https://github.com/auth0/go-auth0/pull/783) ([developerkunal](https://github.com/developerkunal))
- feat: add `option.WithoutRetries` to disable HTTP-level retries on a request [\#783](https://github.com/auth0/go-auth0/pull/783) ([developerkunal](https://github.com/developerkunal))
- feat: add `MultifactorLastModified` field on `User` response types [\#783](https://github.com/auth0/go-auth0/pull/783) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `FedCmLogin` and `FedCmLoginGoogle` types [\#783](https://github.com/auth0/go-auth0/pull/783) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.11.0](https://github.com/auth0/go-auth0/tree/v2.11.0) (2026-05-14)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.10.0...v2.11.0)

**Added**
- feat: add passkey-related fields (`aaguid`, `credential_device_type`, `credential_backed_up`, `identity_user_id`, `user_agent`, `user_handle`, `transports`) to user authentication method types [\#770](https://github.com/auth0/go-auth0/pull/770) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `CredentialDeviceTypeEnum` with `single_device` and `multi_device` values [\#770](https://github.com/auth0/go-auth0/pull/770) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `allow_online_access_with_ephemeral_sessions` field to resource server types [\#770](https://github.com/auth0/go-auth0/pull/770) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `audience` field to `RevokeRefreshTokensRequestContent` for audience-scoped revocation [\#770](https://github.com/auth0/go-auth0/pull/770) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `LoginWithCustomTokenExchange` method for Custom Token Exchange (RFC 8693) [\#766](https://github.com/auth0/go-auth0/pull/766) ([JohnRoesler](https://github.com/JohnRoesler))

**Fixed**
- fix: preserve request body in debug output for POST, PATCH, and PUT methods [\#751](https://github.com/auth0/go-auth0/pull/751) ([bkiran6398](https://github.com/bkiran6398))

## [v2.10.0](https://github.com/auth0/go-auth0/tree/v2.10.0) (2026-04-29)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.9.0...v2.10.0)

**Added**
- feat: add SSE Events API with `Subscribe()` method for consuming events via Server-Sent Events [\#761](https://github.com/auth0/go-auth0/pull/761) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add streaming infrastructure in `core/stream.go` with SSE spec-compliant parsing and event discriminator injection [\#761](https://github.com/auth0/go-auth0/pull/761) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `GoneError` (HTTP 410) error type for expired stream cursors [\#761](https://github.com/auth0/go-auth0/pull/761) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `WithMaxStreamBufSize` request option for configuring streaming buffer size [\#761](https://github.com/auth0/go-auth0/pull/761) ([developerkunal](https://github.com/developerkunal))
- feat: add `Revoke()` method for bulk refresh token revocation [\#761](https://github.com/auth0/go-auth0/pull/761) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `BrandingIdentifiers` with login display, OTP autocomplete, and phone display settings [\#761](https://github.com/auth0/go-auth0/pull/761) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ConnectionAssertionDecryptionSettings` for SAML assertion decryption [\#761](https://github.com/auth0/go-auth0/pull/761) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `TokenEndpointJwtcaAudFormat` field to OIDC connection options [\#761](https://github.com/auth0/go-auth0/pull/761) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `Strategy` query parameter for filtering connections by strategy [\#761](https://github.com/auth0/go-auth0/pull/761) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.9.0](https://github.com/auth0/go-auth0/tree/v2.9.0) (2026-04-22)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.8.0...v2.9.0)

**Added**
- feat: add `default_for` field to client grant response types (`ClientGrantDefaultForEnum`) [\#755](https://github.com/auth0/go-auth0/pull/755) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `my_organization_configuration`, `third_party_security_mode`, and `redirection_policy` client fields [\#755](https://github.com/auth0/go-auth0/pull/755) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ClientSessionTransferDelegationConfiguration` with `allow_delegated_access` and `enforce_device_binding` fields [\#755](https://github.com/auth0/go-auth0/pull/755) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `dpop_signing_alg` field to OIDC and Okta connection options (`ConnectionDpopSigningAlgEnum`) [\#755](https://github.com/auth0/go-auth0/pull/755) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `organization_id` field to `ConnectedAccount` [\#755](https://github.com/auth0/go-auth0/pull/755) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `ListSynchronizedGroups` and `Set` operations for directory provisioning [\#755](https://github.com/auth0/go-auth0/pull/755) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add `TenantSettingsDynamicClientRegistrationSecurityMode` enum [\#755](https://github.com/auth0/go-auth0/pull/755) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.8.0](https://github.com/auth0/go-auth0/tree/v2.8.0) (2026-04-09)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.7.0...v2.8.0)

**Added**
- feat: SDK regeneration with typed error codes and org connections client [\#746](https://github.com/auth0/go-auth0/pull/746) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add CIMD client registration, refresh token listing, and group deletion [\#741](https://github.com/auth0/go-auth0/pull/741) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add custom domain defaults, credential kid, and connection configuration [\#732](https://github.com/auth0/go-auth0/pull/732) ([fern-api[bot]](https://github.com/apps/fern-api))

**Changed**
- refactor: replace interface{} with any and use millisecond time formatting [\#733](https://github.com/auth0/go-auth0/pull/733) ([fern-api[bot]](https://github.com/apps/fern-api))

**Fixed**
- fix: prevent double-slash in base URL when domain has trailing slash [\#745](https://github.com/auth0/go-auth0/pull/745) ([developerkunal](https://github.com/developerkunal))
- fix: serialize client assertion aud claim as string instead of array [\#727](https://github.com/auth0/go-auth0/pull/727) ([developerkunal](https://github.com/developerkunal))

**Security**
- chore(deps): bump codecov/codecov-action from 5.5.2 to 6.0.0 [\#736](https://github.com/auth0/go-auth0/pull/736) ([dependabot[bot]](https://github.com/apps/dependabot))
- chore: add SCA scan workflow [\#729](https://github.com/auth0/go-auth0/pull/729) ([developerkunal](https://github.com/developerkunal))

## [v2.7.0](https://github.com/auth0/go-auth0/tree/v2.7.0) (2026-03-11)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.6.0...v2.7.0)

**Added**
- feat: improve DateTime parsing with multi-format support [\#723](https://github.com/auth0/go-auth0/pull/723) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add Auth0Managed network ACL field, additional signing algorithms, and SCIM group provisioning scopes [\#717](https://github.com/auth0/go-auth0/pull/717) ([fern-api[bot]](https://github.com/apps/fern-api))

**Fixed**
- fix: remove redundant WithContext call in HTTP request builder [\#724](https://github.com/auth0/go-auth0/pull/724) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.6.0](https://github.com/auth0/go-auth0/tree/v2.6.0) (2026-02-25)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.5.0...v2.6.0)

**Added**
- feat: add connection keys provisioning, SCIM config list, DPoP signing, and on-behalf-of token exchange support [\#706](https://github.com/auth0/go-auth0/pull/706) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: add WithTokenSource option for custom token management [\#705](https://github.com/auth0/go-auth0/pull/705) ([developerkunal](https://github.com/developerkunal))

**Fixed**
- fix: clone http.DefaultClient in authentication.New to avoid mutating global state [\#704](https://github.com/auth0/go-auth0/pull/704) ([developerkunal](https://github.com/developerkunal))

## [v2.5.0](https://github.com/auth0/go-auth0/tree/v2.5.0) (2026-02-11)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.4.0...v2.5.0)

**Changed**
- feat!: Consolidate types to root package with consistent naming [\#692](https://github.com/auth0/go-auth0/pull/692) ([fern-api[bot]](https://github.com/apps/fern-api))

**Fixed**
- chore: Add MarshalJSON/UnmarshalJSON to all request content types for correct explicit-field serialization [\#696](https://github.com/auth0/go-auth0/pull/696) ([fern-api[bot]](https://github.com/apps/fern-api))
- chore: Add pagination for Action Module Versions, enhance social connection options, and fix session signal serialization [\#695](https://github.com/auth0/go-auth0/pull/695) ([fern-api[bot]](https://github.com/apps/fern-api))
- chore: Improve WireMock test infrastructure and add package-level error codes [\#693](https://github.com/auth0/go-auth0/pull/693) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.4.0](https://github.com/auth0/go-auth0/tree/v2.4.0) (2026-01-27)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.3.0...v2.4.0)

**Added**
- feat: Add HTTP Basic Auth vault connections and phone consolidated experience support [\#687](https://github.com/auth0/go-auth0/pull/687) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: Add Actions Modules API and Custom Domains Enhancements [\#684](https://github.com/auth0/go-auth0/pull/684) ([fern-api[bot]](https://github.com/apps/fern-api))
- Add Client Grants retrieval, Custom Domains Passkey support, Flows SMS/Call actions, and Directory Provisioning list endpoint [\#682](https://github.com/auth0/go-auth0/pull/682) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: Add Groups API, Enhanced Client Authentication, and Connection Authentication Methods [\#679](https://github.com/auth0/go-auth0/pull/679) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: Add Refresh Token Update API, Organization Discovery Domain GetByName, and Refresh Token Metadata Support [\#669](https://github.com/auth0/go-auth0/pull/669) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.3.0](https://github.com/auth0/go-auth0/tree/v2.3.0) (2025-12-11)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.2.0...v2.3.0)

**Added**
- feat!: Add Multi-Resource Refresh Token Policies, Guardian MFA Update Methods, and Organization Discovery Enhancements [\#667](https://github.com/auth0/go-auth0/pull/667) ([fern-api[bot]](https://github.com/apps/fern-api))
- feat: Add Directory Provisioning API, Token Exchange configuration, and Custom Domains enhancements [\#663](https://github.com/auth0/go-auth0/pull/663) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.2.0](https://github.com/auth0/go-auth0/tree/v2.2.0) (2025-11-19)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.1.0...v2.2.0)

**Added**
- SDK Update: Connection Profiles, Express Configuration, and API Enhancements [\#653](https://github.com/auth0/go-auth0/pull/653) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.1.0](https://github.com/auth0/go-auth0/tree/v2.1.0) (2025-11-04)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.0.2...v2.1.0)

**Added**
- feat: Add Bot Detection, CAPTCHA, Organization Discovery Domains, and other Management API updates [\#645](https://github.com/auth0/go-auth0/pull/645) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.0.2](https://github.com/auth0/go-auth0/tree/v2.0.2) (2025-10-29)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.0.1...v2.0.2)

**Fixed**
- fix: correct OAuth token URL construction for all credential options [\#641](https://github.com/auth0/go-auth0/pull/641) ([developerkunal](https://github.com/developerkunal))

## [v2.0.1](https://github.com/auth0/go-auth0/tree/v2.0.1) (2025-10-13)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.0.0...v2.0.1)

**Added**
- feat: Set default User-Agent and fix request option merging [\#625](https://github.com/auth0/go-auth0/pull/625) ([developerkunal](https://github.com/developerkunal))

**Fixed**
- fix: ensure consistent pagination defaults across management API client methods [\#629](https://github.com/auth0/go-auth0/pull/629) ([fern-api[bot]](https://github.com/apps/fern-api))

## [v2.0.0](https://github.com/auth0/go-auth0/tree/v2.0.0) (2025-10-09)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v2.0.0-beta.0...v2.0.0)

**⚠️ BREAKING CHANGES - Major Rewrite**

This is the stable v2.0.0 release of the Auth0 Go SDK - a complete rewrite with significant breaking changes from v1.x. Please review the [Migration Guide](./MIGRATION_GUIDE.md) for detailed upgrade instructions.

**Added**

- **New OpenAPI-generated SDK**: Complete rewrite generated from Auth0's OpenAPI specifications
- **Hierarchical package structure**: Organized management APIs into logical subpackages
- **Strongly typed interfaces**: Specific request/response types replace generic interfaces
- **Enhanced type safety**: Enums and constants replace string literals
- **Improved error handling**: Structured error types with better error messages
- **Better IntelliSense support**: Improved code completion and documentation

**Changed**

- **BREAKING**: Module name changed from `github.com/auth0/go-auth0` to `github.com/auth0/go-auth0/v2`
- **BREAKING**: Client initialization changed from `management.New()` to `client.New()` with new option pattern
- **BREAKING**: Manager structure changed from flat (`mgmt.User`) to hierarchical (`mgmt.Users`)
- **BREAKING**: All methods now require specific request objects instead of generic structs
- **BREAKING**: Method signatures updated to return specific response types
- **BREAKING**: Package organization changed from flat structure to organized subpackages
- **BREAKING**: Configuration pattern changed to use `option.RequestOption` types

**Migration Required**

<details>
<summary>Click to see migration examples</summary>

**Before (v1):**

```go
import "github.com/auth0/go-auth0/management"

mgmt, err := management.New(domain,
    management.WithClientCredentials(ctx, clientID, clientSecret))

client := &management.Client{
    Name: auth0.String("My App"),
    AppType: auth0.String("spa"),
}
err := mgmt.Client.Create(ctx, client)
```

**After (v2):**

```go
import (
    "github.com/auth0/go-auth0/v2/management"
    "github.com/auth0/go-auth0/v2/management/client"
    "github.com/auth0/go-auth0/v2/option"
)

mgmt, err := client.New("your-domain.auth0.com",
    option.WithClientCredentials(ctx, clientID, clientSecret))

request := &management.CreateClientRequestContent{
    Name: "My App",
    AppType: &management.ClientAppTypeEnumSpa,
}
response, err := mgmt.Clients.Create(ctx, request)
```

**Key Migration Steps:**

- Update imports to `github.com/auth0/go-auth0/v2`
- Change `mgmt.User` → `mgmt.Users`, `mgmt.Client` → `mgmt.Clients`
- Replace generic structs with specific request objects
- Use typed enums instead of string literals
- Handle specific response types

</details>

**Note**: The `authentication` package is NOT affected by these changes. Authentication APIs remain the same between V1 and V2.

## [v1.29.0](https://github.com/auth0/go-auth0/tree/v1.29.0) (2025-09-29)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.28.0...v1.29.0)

**Added**
- feat(user): add `UserConnectedAccountList` type and `ListConnectedAccounts` method [\#611](https://github.com/auth0/go-auth0/pull/611) ([developerkunal](https://github.com/developerkunal))
- feat: self-service SSO user attribute profile updates [\#610](https://github.com/auth0/go-auth0/pull/610) ([ewanharris](https://github.com/ewanharris))
- feat: add SkipNonVerifiableCallbackURIConfirmationPrompt to Tenant and Client for custom URI schemes [\#609](https://github.com/auth0/go-auth0/pull/609) ([developerkunal](https://github.com/developerkunal))
- fix: Added `unique` attribute to schema for ConnectionOptionsEmailAttribute [\#607](https://github.com/auth0/go-auth0/pull/607) ([duedares-rvj](https://github.com/duedares-rvj))
- feat(oidc): add `oidc_metadata` field to connection options and update tests [\#606](https://github.com/auth0/go-auth0/pull/606) ([developerkunal](https://github.com/developerkunal))

## [v1.28.0](https://github.com/auth0/go-auth0/tree/v1.28.0) (2025-09-09)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.27.0...v1.28.0)

**Added**
- feat: Events - Support for Test, Delivery, Redelivery and Stats [\#580](https://github.com/auth0/go-auth0/pull/580) ([duedares-rvj](https://github.com/duedares-rvj))
- feat: add Token Vault support, `ResourceServerIdentifier` to Client, and `ClientID` to ResourceServer [\#593](https://github.com/auth0/go-auth0/pull/593) ([developerkunal](https://github.com/developerkunal))

## [v2.0.0-beta.0](https://github.com/auth0/go-auth0/tree/v2.0.0-beta.0) (2025-09-08)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.27.0...v2.0.0-beta.0)

**⚠️ BREAKING CHANGES - Major Rewrite**

This is a complete rewrite of the Auth0 Go SDK with significant breaking changes. Please review the [Migration Guide](./MIGRATION_GUIDE.md) for detailed upgrade instructions.

**Added**

- **New OpenAPI-generated SDK**: Complete rewrite generated from Auth0's OpenAPI specifications
- **Hierarchical package structure**: Organized management APIs into logical subpackages
- **Strongly typed interfaces**: Specific request/response types replace generic interfaces
- **Enhanced type safety**: Enums and constants replace string literals
- **Improved error handling**: Structured error types with better error messages
- **Better IntelliSense support**: Improved code completion and documentation

**Changed**

- **BREAKING**: Module name changed from `github.com/auth0/go-auth0` to `github.com/auth0/go-auth0/v2`
- **BREAKING**: Client initialization changed from `management.New()` to `client.New()` with new option pattern
- **BREAKING**: Manager structure changed from flat (`mgmt.User`) to hierarchical (`mgmt.Users`)
- **BREAKING**: All methods now require specific request objects instead of generic structs
- **BREAKING**: Method signatures updated to return specific response types
- **BREAKING**: Package organization changed from flat structure to organized subpackages
- **BREAKING**: Configuration pattern changed to use `option.RequestOption` types

**Migration Required**

<details>
<summary>Click to see migration examples</summary>

**Before (v1):**

```go
import "github.com/auth0/go-auth0/management"

mgmt, err := management.New(domain,
    management.WithClientCredentials(ctx, clientID, clientSecret))

client := &management.Client{
    Name: auth0.String("My App"),
    AppType: auth0.String("spa"),
}
err := mgmt.Client.Create(ctx, client)
```

**After (v2):**

```go
import (
    "github.com/auth0/go-auth0/v2/management"
    "github.com/auth0/go-auth0/v2/management/client"
    "github.com/auth0/go-auth0/v2/option"
)

mgmt, err := client.New("your-domain.auth0.com",
    option.WithClientCredentials(ctx, clientID, clientSecret))

request := &management.CreateClientRequestContent{
    Name: "My App",
    AppType: &management.ClientAppTypeEnumSpa,
}
response, err := mgmt.Clients.Create(ctx, request)
```

**Key Migration Steps:**

- Update imports to `github.com/auth0/go-auth0/v2`
- Change `mgmt.User` → `mgmt.Users`, `mgmt.Client` → `mgmt.Clients`
- Replace generic structs with specific request objects
- Use typed enums instead of string literals
- Handle specific response types

</details>

**Note**: The `authentication` package is NOT affected by these changes. Authentication APIs remain the same between V1 and V2.

**Note**: This is a beta release. Minor API adjustments may occur before the final v2.0.0 release.

## [v1.27.0](https://github.com/auth0/go-auth0/tree/v1.27.0) (2025-08-29)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.26.0...v1.27.0)

**Added**
- feat: add `SubjectType` and `AuthorizationDetailsTypes` to ClientGrant & implement `SubjectTypeAuthorization` for ResourceServer [\#586](https://github.com/auth0/go-auth0/pull/586) ([developerkunal](https://github.com/developerkunal))
- chore(email): expand EmailTemplate options with new templates [\#590](https://github.com/auth0/go-auth0/pull/590) ([developerkunal](https://github.com/developerkunal))

**Fixed**
- fix: skip nil RequestOptions to prevent nil pointer dereferences on `option.apply(r)` [\#591](https://github.com/auth0/go-auth0/pull/591) ([esotuvaka](https://github.com/esotuvaka))

## [v1.26.0](https://github.com/auth0/go-auth0/tree/v1.26.0) (2025-08-11)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.25.0...v1.26.0)

**Added**
- feat: Add attribute `startFrom`  to Log Streams [\#584](https://github.com/auth0/go-auth0/pull/584) ([duedares-rvj](https://github.com/duedares-rvj))
- feat: add missing mgmt api fields to guardian enrollment ticket structure [\#587](https://github.com/auth0/go-auth0/pull/587) ([JohnRoesler](https://github.com/JohnRoesler))
- feat(risk-assessment): add `RiskAssessmentManager` for managing risk assessment settings and new device settings [\#582](https://github.com/auth0/go-auth0/pull/582) ([developerkunal](https://github.com/developerkunal))
- feat: support online refresh token and cascade revocation in ClientManager’s N2W session transfer [\#576](https://github.com/auth0/go-auth0/pull/576) ([nelsonmaia](https://github.com/nelsonmaia))

**Fixed**
- fix(mfa): deprecate OOBChannels and add OOBChannel in authenticator responses; improve test validation [\#583](https://github.com/auth0/go-auth0/pull/583) ([developerkunal](https://github.com/developerkunal))

## [v1.25.0](https://github.com/auth0/go-auth0/tree/v1.25.0) (2025-07-15)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.24.0...v1.25.0)

**Added**
- Add support for `domain metadata` in `CustomDomain` struct, implement `ListWithPagination` method, and update Management options with `WithCustomDomainHeader` [\#551](https://github.com/auth0/go-auth0/pull/551) ([developerkunal](https://github.com/developerkunal))
- feat(logstreams): Add PIIConfig to LogStream struct for PII masking support [\#575](https://github.com/auth0/go-auth0/pull/575) ([developerkunal](https://github.com/developerkunal))

## [v1.24.0](https://github.com/auth0/go-auth0/tree/v1.24.0) (2025-06-30)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.23.0...v1.24.0)

**Added**
- feat(prompt): add Filters and UsePageTemplate support to PromptRendering [\#573](https://github.com/auth0/go-auth0/pull/573) ([developerkunal](https://github.com/developerkunal))

## [v1.23.0](https://github.com/auth0/go-auth0/tree/v1.23.0) (2025-06-19)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.22.2...v1.23.0)

**Added**
- docs: update comment to reflect DPoP support in `ResourceServerManager` [\#571](https://github.com/auth0/go-auth0/pull/571) ([developerkunal](https://github.com/developerkunal))
- Add support for `ReadEnabledConnections` in ClientsManager [\#569](https://github.com/auth0/go-auth0/pull/569) ([developerkunal](https://github.com/developerkunal))
- Add Patch method and corresponding tests for Network ACL [\#568](https://github.com/auth0/go-auth0/pull/568) ([developerkunal](https://github.com/developerkunal))
- Add `ReadKeys` and `RotateKeys` methods and extend `ConnectionOptions` with `TokenEndpointAuthMethod` and `TokenEndpointAuthSigningAlg` in `ConnectionManager` [\#559](https://github.com/auth0/go-auth0/pull/559) ([developerkunal](https://github.com/developerkunal))

## [v1.22.2](https://github.com/auth0/go-auth0/tree/v1.22.2) (2025-06-09)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.22.1...v1.22.2)

**Fixed**
- Revert `DELETE` body restriction and fix `CleanForPatch` nil checks in Update methods [\#565](https://github.com/auth0/go-auth0/pull/565) ([developerkunal](https://github.com/developerkunal))

## [v1.22.1](https://github.com/auth0/go-auth0/tree/v1.22.1) (2025-06-03)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.22.0...v1.22.1)

**Fixed**
- Fix: Set Content-Type header to application/json for non-empty request bodies [\#562](https://github.com/auth0/go-auth0/pull/562) ([developerkunal](https://github.com/developerkunal))

## [v1.22.0](https://github.com/auth0/go-auth0/tree/v1.22.0) (2025-05-30)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.21.0...v1.22.0)

**Added**
- Add Support for Limiting M2M Usage via `Tenant-Wide` Defaults and `Client/Organization` Overrides [\#537](https://github.com/auth0/go-auth0/pull/537) ([developerkunal](https://github.com/developerkunal))

**Fixed**
- Fix: Prevent sending `{}` as body in requests for methods that don’t allow or expect a payload [\#546](https://github.com/auth0/go-auth0/pull/546) ([jeffmay](https://github.com/jeffmay))

## [v1.21.0](https://github.com/auth0/go-auth0/tree/v1.21.0) (2025-05-20)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.20.0...v1.21.0)

**⚠️ BREAKING CHANGES**
- Fix: Correct `CustomHeaders` type and JSON tag in `ConnectionOptionsOAuth2` within `ConnectionManager` [\#554](https://github.com/auth0/go-auth0/pull/554) ([developerkunal](https://github.com/developerkunal))

**Added**
- Add support for `FlexibleMappings` SAML2 mappings in SAML2ClientAddon and enhance serialization tests [\#555](https://github.com/auth0/go-auth0/pull/555) ([developerkunal](https://github.com/developerkunal))
- Add `ReadEnabledClients` and `UpdateEnabledClients` methods; deprecate `EnabledClients` field in `Connection` struct of `ConnectionManager` [\#556](https://github.com/auth0/go-auth0/pull/556) ([ErwinSteffens](https://github.com/ErwinSteffens))
- Add Support for `ListRendering` method and associated tests for `PromptManager` [\#552](https://github.com/auth0/go-auth0/pull/552) ([developerkunal](https://github.com/developerkunal))
- Add `AllowRefreshToken` support to `SessionTransfer`  in `ClientManager` [\#557](https://github.com/auth0/go-auth0/pull/557) ([nelsonmaia](https://github.com/nelsonmaia))

## [v1.20.0](https://github.com/auth0/go-auth0/tree/v1.20.0) (2025-05-05)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.19.0...v1.20.0)

**Added**
- Add support for setting per-attempt-timeout [\#539](https://github.com/auth0/go-auth0/pull/539) ([pete-woods](https://github.com/pete-woods))
- Add 'mgmt_api_read' log type to enhance log categorization in `LogManager` [\#545](https://github.com/auth0/go-auth0/pull/545) ([developerkunal](https://github.com/developerkunal))
- Adding support for Native to Web SSO - Session Transfer [\#536](https://github.com/auth0/go-auth0/pull/536) ([nelsonmaia](https://github.com/nelsonmaia))
- Add support to set RealmFallback to Connection Options [\#541](https://github.com/auth0/go-auth0/pull/541) ([duedares-rvj](https://github.com/duedares-rvj))
- Add Support Multi-Resource Refresh Token `Policies` in `ClientRefreshToken` within `Client Manager` [\#532](https://github.com/auth0/go-auth0/pull/532) ([developerkunal](https://github.com/developerkunal))
- Add Private Key JWT support for client credentials in Management API [\#528](https://github.com/auth0/go-auth0/pull/528) ([ErwinSteffens](https://github.com/ErwinSteffens))

## [v1.19.0](https://github.com/auth0/go-auth0/tree/v1.19.0) (2025-03-28)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.18.0...v1.19.0)

**⚠️ BREAKING CHANGES**
- Breaking Change: Migrate `custom_headers` from `map[string]string` to `*[]map[string]string` in `ConnectionOptionsOAuth2` [\#534](https://github.com/auth0/go-auth0/pull/534) ([developerkunal](https://github.com/developerkunal))

**Added**
- Add Support For Tenant ACL Endpoints to `NetworkACLManager` [\#504](https://github.com/auth0/go-auth0/pull/504) ([developerkunal](https://github.com/developerkunal))
- Add Extended Support for `DomainAliasesConfig` and `ConnectionConfig` Enhancements in `SelfServiceProfileTicket` in `SelfServiceProfileManager` [\#509](https://github.com/auth0/go-auth0/pull/509) ([developerkunal](https://github.com/developerkunal))
- Add Support for Breached Password Detection `(PreChangePassword)` Stage in `AttackProtectionManager` [\#499](https://github.com/auth0/go-auth0/pull/499) ([developerkunal](https://github.com/developerkunal))
- Add support for `GetUserLogs` method to fetch user log events in `UserManager` [\#529](https://github.com/auth0/go-auth0/pull/529) ([developerkunal](https://github.com/developerkunal))

## [v1.18.0](https://github.com/auth0/go-auth0/tree/v1.18.0) (2025-03-11)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.17.0...v1.18.0)

**Added**
- Add tenant OIDC logout configuration [\#517](https://github.com/auth0/go-auth0/pull/517) ([ErwinSteffens](https://github.com/ErwinSteffens))
- Add `custom_headers` Attribute to `ConnectionOptionsOAuth2` in `ConnectionManager` [\#522](https://github.com/auth0/go-auth0/pull/522) ([developerkunal](https://github.com/developerkunal))
- Add Support for `FCMv1 Server Credentials` in `MultiFactorPush` Sub-Manager of `GuardianManager` [\#512](https://github.com/auth0/go-auth0/pull/512) ([chrisnellis](https://github.com/chrisnellis))

**Changed**
- Bump Go version to 1.23 and upgrade golang.org/x/oauth2 to v0.28.0 [\#518](https://github.com/auth0/go-auth0/pull/518) ([developerkunal](https://github.com/developerkunal))
- refactor: use a single client assertion audience [\#513](https://github.com/auth0/go-auth0/pull/513) ([panva](https://github.com/panva))

**Fixed**
- [GH-501] Fix Retry Mechanism to Handle Burst Limit Due to Clock Skew Issue [\#523](https://github.com/auth0/go-auth0/pull/523) ([developerkunal](https://github.com/developerkunal))

## [v1.17.0](https://github.com/auth0/go-auth0/tree/v1.17.0) (2025-02-14)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.16.0...v1.17.0)

**Added**
- Add Support For Extensibility as Custom Provider in `BrandingManager` [\#495](https://github.com/auth0/go-auth0/pull/495) ([developerkunal](https://github.com/developerkunal))
- Add Support for `form-content` Insertion Point For Prompt Partials in `PromptManager` [\#503](https://github.com/auth0/go-auth0/pull/503) ([developerkunal](https://github.com/developerkunal))

## [v1.16.0](https://github.com/auth0/go-auth0/tree/v1.16.0) (2025-02-06)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.15.0...v1.16.0)

**Added**
- Add Support For Event Streams with `EventStreamManager` [\#496](https://github.com/auth0/go-auth0/pull/496) ([duedares-rvj](https://github.com/duedares-rvj))
- Add Support For Global Token Revocation To SAML Connections in `ConnectionManager` [\#491](https://github.com/auth0/go-auth0/pull/491) ([developerkunal](https://github.com/developerkunal))
- Add Support For `Sign in With Google For Native Apps` in `ClientManager` [\#493](https://github.com/auth0/go-auth0/pull/493) ([developerkunal](https://github.com/developerkunal))
- Add support for setting `captcha_widget_theme` in `BrandingTheme` Struct in `BrandingThemeManager` [\#492](https://github.com/auth0/go-auth0/pull/492) ([duedares-rvj](https://github.com/duedares-rvj))

## [v1.15.0](https://github.com/auth0/go-auth0/tree/v1.15.0) (2025-01-29)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.14.0...v1.15.0)

**Added**
- Add Support for Token Exchange Profile with `TokenExchangeProfileManager` [\#478](https://github.com/auth0/go-auth0/pull/478) ([developerkunal](https://github.com/developerkunal))
- Add Support for Refresh Tokens and Sessions Endpoints [\#484](https://github.com/auth0/go-auth0/pull/484) ([developerkunal](https://github.com/developerkunal))

## [v1.14.0](https://github.com/auth0/go-auth0/tree/v1.14.0) (2025-01-08)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.13.1...v1.14.0)

**Added**
- Add Support for User sessions Endpoints in `UserManager` [\#482](https://github.com/auth0/go-auth0/pull/482) ([developerkunal](https://github.com/developerkunal))
- Support for CIBA  [\#473](https://github.com/auth0/go-auth0/pull/473) ([duedares-rvj](https://github.com/duedares-rvj))
- Add Support for `VerificationMethod` Attribute for Email-based Auth0 ConnectionOptions [\#481](https://github.com/auth0/go-auth0/pull/481) ([developerkunal](https://github.com/developerkunal))

## [v1.13.1](https://github.com/auth0/go-auth0/tree/v1.13.1) (2024-12-20)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.13.0...v1.13.1)

**Fixed**
- PATCH: Fix logic to handle the PATCH payload for `renderingMode` as standard [\#476](https://github.com/auth0/go-auth0/pull/476) ([ramya18101](https://github.com/ramya18101))

## [v1.13.0](https://github.com/auth0/go-auth0/tree/v1.13.0) (2024-12-06)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.12.0...v1.13.0)

**Added**
- Add support for ACUL Endpoints in `PromptManager` [\#458](https://github.com/auth0/go-auth0/pull/458) ([developerkunal](https://github.com/developerkunal))

## [v1.12.0](https://github.com/auth0/go-auth0/tree/v1.12.0) (2024-11-28)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.11.2...v1.12.0)

**Added**
- Add isPriority parameter to Log Streams [\#467](https://github.com/auth0/go-auth0/pull/467) ([duedares-rvj](https://github.com/duedares-rvj))
- SSO v2 updates [\#457](https://github.com/auth0/go-auth0/pull/457) ([duedares-rvj](https://github.com/duedares-rvj))
- Add `DeviceCredentialsManager` to manage device credentials [\#369](https://github.com/auth0/go-auth0/pull/369) ([Zarux](https://github.com/Zarux))

## [v1.11.2](https://github.com/auth0/go-auth0/tree/v1.11.2) (2024-10-14)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.11.1...v1.11.2)

**Fixed**
- PATCH: Rename `user_id_attribute` to `userid_attribute` in Azure Connection Options [\#454](https://github.com/auth0/go-auth0/pull/454) ([duedares-rvj](https://github.com/duedares-rvj))

## [v1.11.1](https://github.com/auth0/go-auth0/tree/v1.11.1) (2024-10-07)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.11.0...v1.11.1)

**Added**
- Add missing support for `Custom` email provider in EmailProviderManager [\#452](https://github.com/auth0/go-auth0/pull/452) ([duedares-rvj](https://github.com/duedares-rvj))

## [v1.11.0](https://github.com/auth0/go-auth0/tree/v1.11.0) (2024-09-27)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.10.0...v1.11.0)

**Added**
- Add support for `Form`, `Flow`, and `Flow Vault Connection` Managers [\#444](https://github.com/auth0/go-auth0/pull/444) ([kushalshit27](https://github.com/kushalshit27))
- Add support for MFA Authentication Endpoints: Add, List, and Delete Authenticators [\#447](https://github.com/auth0/go-auth0/pull/447) ([developerkunal](https://github.com/developerkunal))
- Add `user_id_attribute` support to AzureAD connection options in Connection Manager [\#445](https://github.com/auth0/go-auth0/pull/445) ([acwest](https://github.com/acwest))
- Add `strategy_version` support to required connections in Connection Manager [\#443](https://github.com/auth0/go-auth0/pull/443) ([acwest](https://github.com/acwest))

## [v1.10.0](https://github.com/auth0/go-auth0/tree/v1.10.0) (2024-09-03)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.9.0...v1.10.0)

**Added**
- Add support for new Prompts and Screens for Prompt Partial [\#437](https://github.com/auth0/go-auth0/pull/437) ([developerkunal](https://github.com/developerkunal))
- Add Organizations for Client Credentials [\#432](https://github.com/auth0/go-auth0/pull/432) ([duedares-rvj](https://github.com/duedares-rvj))
- Add Support for Control Your Own Key (CYOK) and Bring Your Own Key (BYOK) Features with New `EncryptionKeyManager` [\#435](https://github.com/auth0/go-auth0/pull/435) ([developerkunal](https://github.com/developerkunal))

> **Note**
> The methods `ReadPartials`, `CreatePartials`, and `UpdatePartials` are deprecated. Please use `GetPartials` and `SetPartials` instead for managing Prompt Partials.

## [v1.9.0](https://github.com/auth0/go-auth0/tree/v1.9.0) (2024-08-16)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.8.0...v1.9.0)

**Added**
- Add Support for Self Service Profiles [\#431](https://github.com/auth0/go-auth0/pull/431) ([duedares-rvj](https://github.com/duedares-rvj))
- Add Support for HRI Features [\#429](https://github.com/auth0/go-auth0/pull/429) ([developerkunal](https://github.com/developerkunal))
- Add Support for Flexible Identifiers on ConnectionOptions & `phone_number` to SignupRequest Struct [\#421](https://github.com/auth0/go-auth0/pull/421) ([developerkunal](https://github.com/developerkunal))

## [v1.8.0](https://github.com/auth0/go-auth0/tree/v1.8.0) (2024-07-09)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.7.0...v1.8.0)

**Added**
- Add support for managing a connection's SCIM (System for Cross-domain Identity Management) configuration [\#419](https://github.com/auth0/go-auth0/pull/419) ([developerkunal](https://github.com/developerkunal))

## [v1.7.0](https://github.com/auth0/go-auth0/tree/v1.7.0) (2024-06-14)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.6.0...v1.7.0)

**Added**
- Add is_signup_enabled field to OrganizationConnection [\#413](https://github.com/auth0/go-auth0/pull/413) ([developerkunal](https://github.com/developerkunal))

## [v1.6.0](https://github.com/auth0/go-auth0/tree/v1.6.0) (2024-05-09)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.5.0...v1.6.0)

**Added**
- [GH-380] - Add User Refresh Token Management Functionality to SDK [\#404](https://github.com/auth0/go-auth0/pull/404) ([developerkunal](https://github.com/developerkunal))
- [GH-366] - Add support for enabled_connections field in CreateOrganizationConnections [\#394](https://github.com/auth0/go-auth0/pull/394) ([developerkunal](https://github.com/developerkunal))

**Fixed**
- [GH-372] Fix unmarshaling issue with Wordpress strategy connections [\#398](https://github.com/auth0/go-auth0/pull/398) ([developerkunal](https://github.com/developerkunal))
- [GH-336] - Fix Unmarshal JSON error as string [\#393](https://github.com/auth0/go-auth0/pull/393) ([developerkunal](https://github.com/developerkunal))

## [v1.5.0](https://github.com/auth0/go-auth0/tree/v1.5.0) (2024-04-23)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.4.1...v1.5.0)

**Added**
- Send extra parameters with client credentials request [\#354](https://github.com/auth0/go-auth0/pull/354) ([weirdian2k3](https://github.com/weirdian2k3))
- Add support for `oidc_logout` parameters [\#384](https://github.com/auth0/go-auth0/pull/384) ([developerkunal](https://github.com/developerkunal))
- Add `show_as_button` field to Organization Enabled Connection [\#386](https://github.com/auth0/go-auth0/pull/386) ([developerkunal](https://github.com/developerkunal))

**Fixed**
- Fix sending unnecessary `null` body in requests [\#387](https://github.com/auth0/go-auth0/pull/387) ([developerkunal](https://github.com/developerkunal))

## [v1.4.1](https://github.com/auth0/go-auth0/tree/v1.4.1) (2024-02-28)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.4.0...v1.4.1)

**Added**
- feat: Add Prompt Partials Support [\#341](https://github.com/auth0/go-auth0/pull/341) ([m3talsmith](https://github.com/m3talsmith)) [#360](https://github.com/auth0/go-auth0/pull/360) ([sergiught](https://github.com/sergiught))

## [v1.4.0](https://github.com/auth0/go-auth0/tree/v1.4.0) (2023-12-14)
[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.3.1...v1.4.0)

**Added**
- [SDK-4478] Support organization id when resetting a password [\#333](https://github.com/auth0/go-auth0/pull/333) ([ewanharris](https://github.com/ewanharris))
- Implement MFA authentication APIs [\#331](https://github.com/auth0/go-auth0/pull/331) ([ewanharris](https://github.com/ewanharris))
- Export an Authentication Error to allow type assertions [\#330](https://github.com/auth0/go-auth0/pull/330) ([ewanharris](https://github.com/ewanharris))
- [SDK-4738] Add support for performing Pushed Authorization Requests [\#327](https://github.com/auth0/go-auth0/pull/327) ([ewanharris](https://github.com/ewanharris))

**Removed**
- [DXEX-3404] chore: revert actions log sessions [\#325](https://github.com/auth0/go-auth0/pull/325) ([johneke-auth0](https://github.com/johneke-auth0))

<a name="v1.3.1"></a>

## [v1.3.1](https://github.com/auth0/go-auth0/tree/v1.3.1) (2023-11-28)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.3.0..v1.3.1)

### Changed

- Allow `Scopes` in `ClientGrant` to be sent as an empty array ([#318](https://github.com/auth0/go-auth0/pull/318))

<a name="v1.3.0"></a>

## [v1.3.0](https://github.com/auth0/go-auth0/tree/v1.3.0) (2023-11-10)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.2.0..v1.3.0)

### Added

- Add `DisableSelfServiceChangePassword` to `ConnectionOptionsAD` ([#308](https://github.com/auth0/go-auth0/pull/308))
- Add support for using Organizations with Client Grants ([#309](https://github.com/auth0/go-auth0/pull/309))

<a name="v1.2.0"></a>

## [v1.2.0](https://github.com/auth0/go-auth0/tree/v1.2.0) (2023-10-25)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.1.0..v1.2.0)

### Added

- Add `Roles` field to the `OrganizationMember` struct ([#293](https://github.com/auth0/go-auth0/pull/293))
- Add `CustomizeMFAInPostLoginAction` tenant setting ([#294](https://github.com/auth0/go-auth0/pull/294))
- Add Passkey data to `AuthenticationMethod` and `ConnectionOptions` ([#296](https://github.com/auth0/go-auth0/pull/296))
- Add a `Sort` RequestOption helper to sort fields ([#298](https://github.com/auth0/go-auth0/pull/298))

<a name="v1.1.0"></a>

## [v1.1.0](https://github.com/auth0/go-auth0/tree/v1.1.0) (2023-09-14)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.0.2..v1.1.0)

### Added

- Add `ConnectionSettings` and `AttributeMap` to `ConnectionOptionsOIDC` and `ConnectionOptionsOkta` ([#277](https://github.com/auth0/go-auth0/pull/277))
- Add properties to `ConnectionOptionsGoogleApps` ([#278](https://github.com/auth0/go-auth0/pull/278))
- Add `Scopes` and `SetScopes` for `ConnectionOptionsPingFederate` and `ConnectionOptionsSAML` ([#274](https://github.com/auth0/go-auth0/pull/274))
- Add support for `allow_organization_name_in_authentication_api` tenant setting ([#280](https://github.com/auth0/go-auth0/pull/280)/[#281](https://github.com/auth0/go-auth0/pull/281))

### Changed

- Bump Go version to 1.20 ([#279](https://github.com/auth0/go-auth0/pull/279))

### Fixed

- Allow sending null values for `From` and `MessagingServiceSID` in `ConnectionOptionsSMS` ([#275](https://github.com/auth0/go-auth0/pull/275))

<a name="v1.0.2"></a>

## [v1.0.2](https://github.com/auth0/go-auth0/tree/v1.0.2) (2023-08-30)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.0.1..v1.0.2)

### Added

- Add line connection strategy ([#271](https://github.com/auth0/go-auth0/pull/271))

### Fixed

- Add missing scope tags to connection options ([#269](https://github.com/auth0/go-auth0/pull/269))
- Fix incorrect json tag for `PreviousThumbprints` on `ConnectionOptionsADFS` ([#270](https://github.com/auth0/go-auth0/pull/270))

<a name="v1.0.1"></a>

## [v1.0.1](https://github.com/auth0/go-auth0/tree/v1.0.1) (2023-08-22)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v1.0.0..v1.0.1)

### Added

- Support Client Assertion authentication on Authentication Client ([#260](https://github.com/auth0/go-auth0/pull/260))
- Add more known properties onto `ad`, `adfs`, `pingfederate`, `saml`, and `waad` connection options ([#263](https://github.com/auth0/go-auth0/pull/263))

<a name="v1.0.0"></a>

## [v1.0.0](https://github.com/auth0/go-auth0/tree/v1.0.0) (2023-07-27)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.17.2..v1.0.0)

### Added

- Generate safe getters for `map[string]interface{}` types ([#205](https://github.com/auth0/go-auth0/pull/205))
- Expose configuration of retry strategy ([#216](https://github.com/auth0/go-auth0/pull/216))
- Authentication client ([#222](https://github.com/auth0/go-auth0/pull/222), [#227](https://github.com/auth0/go-auth0/pull/227), [#226](https://github.com/auth0/go-auth0/pull/226), [#229](https://github.com/auth0/go-auth0/pull/229), [#232](https://github.com/auth0/go-auth0/pull/232))
- Validate `org_name` claim in ID token ([#246](https://github.com/auth0/go-auth0/pull/246))
- Support `azure_cs` and `ms365` email providers ([#247](https://github.com/auth0/go-auth0/pull/247))
- Support `OIDCLogoutPrompt` setting on tenant ([#249](https://github.com/auth0/go-auth0/pull/249))
- Support `DecryptionKey` on SAML Connection Options ([#251](https://github.com/auth0/go-auth0/pull/251))

### Breaking Changes

- Improve typing of Client Addons ([#208](https://github.com/auth0/go-auth0/pull/208), [#228](https://github.com/auth0/go-auth0/pull/228))
- Accept a `context.Context` as the first argument for all methods ([#212](https://github.com/auth0/go-auth0/pull/212))
- Refactor Management struct to avoid chaining issue ([#214](https://github.com/auth0/go-auth0/pull/214))
- Removed deprecated `EmailManager` ([#218](https://github.com/auth0/go-auth0/pull/218))
- Removed `ResourceServer.Stream` ([#224](https://github.com/auth0/go-auth0/pull/224))
- Removed `DigitalOcean`, `Discord`, `Figma`, `Imgur`, `Slack`, `Spotify`, `Twitch`, and `Vimeo` connection strategies ([#245](https://github.com/auth0/go-auth0/pull/245))

Please review the [migration guide](./MIGRATION_GUIDE.md) to understand the changes required to update your application.

<a name="v1.0.0-beta.0"></a>

## [v1.0.0-beta.0](https://github.com/auth0/go-auth0/tree/v1.0.0-beta.0) (2023-06-26)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.17.2..v1.0.0-beta.0)

### Added

- Generate safe getters for `map[string]interface{}` types ([#205](https://github.com/auth0/go-auth0/pull/205))
- Expose configuration of retry strategy ([#216](https://github.com/auth0/go-auth0/pull/216))
- Add Authentication Client ([#222](https://github.com/auth0/go-auth0/pull/222), [#227](https://github.com/auth0/go-auth0/pull/227), [#226](https://github.com/auth0/go-auth0/pull/226), [#229](https://github.com/auth0/go-auth0/pull/229), [#232](https://github.com/auth0/go-auth0/pull/232))

### Breaking Changes

- Improve typing of Client Addons ([#208](https://github.com/auth0/go-auth0/pull/208), [#228](https://github.com/auth0/go-auth0/pull/228))
- Accept a `context.Context` as the first argument for all methods ([#212](https://github.com/auth0/go-auth0/pull/212))
- Refactor Management struct to avoid chaining issue ([#214](https://github.com/auth0/go-auth0/pull/214))
- Remove deprecated `EmailManager` ([#218](https://github.com/auth0/go-auth0/pull/218))
- Remove `ResourceServer.Stream` ([#224](https://github.com/auth0/go-auth0/pull/224))

Please review the [migration guide](./MIGRATION_GUIDE.md) to understand the changes required to update your application.

<a name="v0.17.2"></a>

## [v0.17.2](https://github.com/auth0/go-auth0/tree/v0.17.2) (2023-05-22)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.17.1...v0.17.2)

### Added

- Added support for updating the `Expiry` of a `Credential` ([#206](https://github.com/auth0/go-auth0/pull/206))/([#209](https://github.com/auth0/go-auth0/pull/209))

### Fixed

- Correct the `ForwardReqInfo` property on `ConnectionOptionsSMS` ([#207](https://github.com/auth0/go-auth0/pull/207))

<a name="v0.17.1"></a>

## [v0.17.1](https://github.com/auth0/go-auth0/tree/v0.17.1) (2023-05-15)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.17.0...v0.17.1)

### Added

- Added support for configuring `RequirePushedAuthorizationRequests` on Clients and Tenants ([#201](https://github.com/auth0/go-auth0/pull/201))
- Added support for settings the `OIDCBackchannelLogout` configuration for a Client ([#202](https://github.com/auth0/go-auth0/pull/202))

> **Note**
> At the time of release, both of these features require enablement for a tenant

<a name="v0.17.0"></a>

## [v0.17.0](https://github.com/auth0/go-auth0/tree/v0.17.0) (2023-04-19)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.16.0...v0.17.0)

### Added

- Added support for managing `APNS` and `FCM` provider configurations ([#184](https://github.com/auth0/go-auth0/pull/184))
- Added support for the `MFAShowFactorListOnEnrollment` tenant flag ([#187](https://github.com/auth0/go-auth0/pull/187))
- Added support for setting `OrganizationID` on a `Ticket` ([#195](https://github.com/auth0/go-auth0/pull/195))
- Added support for managing Client Credentials ([#196](https://github.com/auth0/go-auth0/pull/196))
- Added support for setting `Identity` and `OrganizationID` on `VerifyEmail` calls ([#197](https://github.com/auth0/go-auth0/pull/197))

### Fixed

- Fixed handling of `Log` entries where `Scope` is returned as an array of strings ([#194](https://github.com/auth0/go-auth0/pull/194))

<a name="v0.16.0"></a>

## [v0.16.0](https://github.com/auth0/go-auth0/tree/v0.16.0) (2023-03-15)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.15.1...v0.16.0)

### Added

- Introduce sending client information with requests ([#164](https://github.com/auth0/go-auth0/pull/164))
- Added support for `Ping Federate` connection ([#175](https://github.com/auth0/go-auth0/pull/175))
- Added support for Factor Management endpoints ([#176](https://github.com/auth0/go-auth0/pull/176))
- Added support for setting `disable_self_service_change_password` on database connections ([#178](https://github.com/auth0/go-auth0/pull/178))

### Fixed

- Fixed issue when decoding `ConnectionOptionsGoogleOAuth2` with `allowed_audiences` set as an empty string ([#174](https://github.com/auth0/go-auth0/pull/174))
- Fixed support for checkpoint pagination ([#179](https://github.com/auth0/go-auth0/pull/179))


<a name="v0.15.1"></a>

## [v0.15.1](https://github.com/auth0/go-auth0/tree/v0.15.1) (2023-01-30)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.15.0...v0.15.1)

### Added

- Added `EnableScriptContext` to `ConnectionOptions` ([#158](https://github.com/auth0/go-auth0/pull/158))
- Added `TrustEmailVerified`, `SignInEndpoint`, `Thumbprints`, `FedMetadataXML` to `ConnectionOptionsADFS` ([#161](https://github.com/auth0/go-auth0/pull/161))

### Fixed

- Fixed the `Connection.UnmarshalJSON()` for `ConnectionStrategyADFS`  ([#160](https://github.com/auth0/go-auth0/pull/160))

### Changed

- Changed the `CrossOriginAuth`'s json tag `cross_origin_auth` to `cross_origin_authentication` ([#159](https://github.com/auth0/go-auth0/pull/159))


<a name="v0.15.0"></a>

## [v0.15.0](https://github.com/auth0/go-auth0/tree/v0.15.0) (2023-01-26)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.14.0...v0.15.0)

### Added

- Added support for segment log stream type ([#151](https://github.com/auth0/go-auth0/pull/151))
- Added `Stage` field to `BreachedPasswordDetection` ([#148](https://github.com/auth0/go-auth0/pull/148))
- Added `LogoURL` field to `ConnectionOptionsOkta` ([#153](https://github.com/auth0/go-auth0/pull/153))


<a name="v0.14.0"></a>

## [v0.14.0](https://github.com/auth0/go-auth0/tree/v0.14.0) (2022-12-19)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.13.1...v0.14.0)

### Added

- Added ability to retrieve job errors ([#141](https://github.com/auth0/go-auth0/pull/141))
- Added summary to jobs ([#140](https://github.com/auth0/go-auth0/pull/140))

### Fixed

- Fixed import users job ([#139](https://github.com/auth0/go-auth0/pull/139))


<a name="v0.13.1"></a>

## [v0.13.1](https://github.com/auth0/go-auth0/tree/v0.13.1) (2022-12-14)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.13.0...v0.13.1)

### Added

- Added `Provider()` and `UpdateProvider()` to MFA Push ([#136](https://github.com/auth0/go-auth0/pull/136))
- Added Mixpanel `LogStream` ([#133](https://github.com/auth0/go-auth0/pull/133))


<a name="v0.13.0"></a>

## [v0.13.0](https://github.com/auth0/go-auth0/tree/v0.13.0) (2022-11-07)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.12.0...v0.13.0)

### Added

- Added support for creating action log sessions ([#127](https://github.com/auth0/go-auth0/pull/127))
- Added new email provider manager ([#129](https://github.com/auth0/go-auth0/pull/129))
- Added support for Okta connection ([#130](https://github.com/auth0/go-auth0/pull/130))

### Deprecated

- Deprecated email manager ([#129](https://github.com/auth0/go-auth0/pull/129))


<a name="v0.12.0"></a>

## [v0.12.0](https://github.com/auth0/go-auth0/tree/v0.12.0) (2022-10-18)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.11.0...v0.12.0)

### Added

- Added `omitempty` json tag to `IdentityAPI` on `ConnectionOptionsAzureAD` ([#119](https://github.com/auth0/go-auth0/pull/119))
- Added ability to retrieve the default `BrandingTheme` ([#122](https://github.com/auth0/go-auth0/pull/122))
- Added missing fields to `Log` ([#115](https://github.com/auth0/go-auth0/pull/115))
- Added `LastPasswordReset` to `User` ([#125](https://github.com/auth0/go-auth0/pull/125))

### ⚠️Breaking Changes

- Changed `ClientMetadata` to `*map[string]interface{}` in `Client` ([#120](https://github.com/auth0/go-auth0/pull/120))
- Changed `BrandingTheme` fields from `int` to `float64` to increase precision ([#121](https://github.com/auth0/go-auth0/pull/121))


<a name="v0.11.0"></a>

## [v0.11.0](https://github.com/auth0/go-auth0/tree/v0.11.0) (2022-10-07)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.10.1...v0.11.0)

### ⚠️ Notice of Breaking Changes

Please note that this version introduces many minor breaking changes. The intention with this release was to capture as many breaking changes into a single release to minimize future disruption.

These changes were introduced for three primary reasons: 
- Decoupling from [Auth0 Terraform Provider](https://github.com/auth0/terraform-provider-auth0) implementation
- More precise typing of struct properties for better DX
- Enabling Auth0 Terraform provider to explicitly set empty values (see: [related Github issue](https://github.com/auth0/terraform-provider-auth0/issues/14))

Review the complete list below before upgrading.

### Changed

- `Action` struct fields
  - `SupportedTriggers` to `[]ActionTrigger` type
  - `Dependencies` to ` *[]ActionDependency` type
  - `Secrets` to `*[]ActionSecret` type
- `Client` struct fields
  - `Callbacks` to `*[]string` type
  - `AllowedOrigins` to `*[]string` type
  - `WebOrigins` to `*[]string` type
  - `ClientAliases` to `*[]string` type
  - `AllowedClients` to `*[]string` type
  - `AllowedLogoutURLs` to `*[]string` type
  - `EncryptionKey` to `*map[string]string` type
  - `GrantTypes` to `*[]string` type
  - `ClientMetadata` to `*map[string]string` type
  - `Mobile` to dedicated `*ClientMobile` type
  - `Scopes` to `*map[string]string` type
- `ClientNativeSocialLogin` struct
  - `Apple` to dedicated `*ClientNativeSocialLoginSupportEnabled` type
  - `Facebook` to dedicated `*ClientNativeSocialLoginSupportEnabled` type
- `ClientGrant` struct field
  - `Scope` to `[]string` type
- `Connection` struct fields
  - `EnabledClients` to `*[]string` type
  - `Realms` to `*[]string` type
  - `Metadata` to `*map[string]string` type
- `ConnectionOptions` struct fields
 - `CustomScripts` to `*map[string]string` type
 - `Configuration` to `*map[string]string` type
- `ConnectionOptionsGoogleOAuth2` struct field
  - `AllowedAudiences` to `*[]string` type
- `ConnectionOptionsOIDC` struct field
  - `DomainAliases` to `*[]string` type
- `ConnectionOptionsOAuth2` struct field
  - `Scripts` to `*map[string]string` type
- `ConnectionOptionsAD` struct fields
  - `DomainAliases` to `*[]string` type
  - `IPs` to `*[]string` type
  - `IPs` added `omitempty` JSON struct tag
- `ConnectionOptionsAzureAD` struct field
  - `DomainAliases` to `*[]string` type
- `ConnectionOptionsADFS` struct field
  - `DomainAliases` to `*[]string` type
- `ConnectionOptionsSAML` struct field
  - `DomainAliases` to `*[]string` type
- `ConnectionOptionsGoogleApps` struct field
  - `DomainAliases` to `*[]string` type
- `Hook` struct field
  - `Dependencies` to `*map[string]string` type
- `LogStream` struct field
  - `Filters` to `*[]map[string]string` type
- `LogStreamSinkHTTP` struct field
  - `CustomHeaders` to `*[]map[string]string` type
- `Organization` struct field
  - `Metadata` to `*map[string]string` type
- `OrganizationBranding` struct field
  - `Colors` to `*map[string]string` type
- `ResourceServer` struct fields
  - `Scopes` to `*[]ResourceServerScope` type
  - `Options` to `*map[string]string` type
- `Tenant` struct fields
  - `AllowedLogoutURLs` to `*[]string` type
  - `SandboxVersionAvailable` to `*[]string` type
  - `EnabledLocales` to `*[]string` type

<a name="v0.10.1"></a>

## [v0.10.1](https://github.com/auth0/go-auth0/tree/v0.10.1) (2022-08-30)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.10.0...v0.10.1)

### Changed

- Enhance reliability of how we make requests and parse errors ([#108](https://github.com/auth0/go-auth0/pull/108)

<a name="v0.10.0"></a>

## [v0.10.0](https://github.com/auth0/go-auth0/tree/v0.10.0) (2022-08-23)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.9.3...v0.10.0)

### Added

- Added support for branding themes ([#103](https://github.com/auth0/go-auth0/pull/103), [#104](https://github.com/auth0/go-auth0/pull/104))
- Added ability to pass a custom audience when using client credentials ([#106](https://github.com/auth0/go-auth0/pull/106))

<a name="v0.9.3"></a>

## [v0.9.3](https://github.com/auth0/go-auth0/tree/v0.9.3) (2022-07-26)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.9.2...v0.9.3)

### Added

- Added support for checkpoint based pagination ([#97](https://github.com/auth0/go-auth0/pull/97))
- Added Multifactor field to User struct ([#97](https://github.com/auth0/go-auth0/pull/97))
- Added ClientID field to User struct ([#97](https://github.com/auth0/go-auth0/pull/97))

<a name="v0.9.2"></a>

## [v0.9.2](https://github.com/auth0/go-auth0/tree/v0.9.2) (2022-07-18)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.9.1...v0.9.2)

### Changed

- **[Breaking]** Change Metadata to `*map[string]interface{}` in Organization ([#95](https://github.com/auth0/go-auth0/pull/95))
- **[Breaking]** Change Metadata fields to `*map[string]interface{}` in User ([#96s](https://github.com/auth0/go-auth0/pull/95))

<a name="v0.9.1"></a>

## [v0.9.1](https://github.com/auth0/go-auth0/tree/v0.9.1) (2022-07-15)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.9.0...v0.9.1)

### Added

- Added more connection strategies that default to OAuth2 ([#93](https://github.com/auth0/go-auth0/pull/93))

<a name="v0.9.0"></a>

## [v0.9.0](https://github.com/auth0/go-auth0/tree/v0.9.0) (2022-07-12)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.8.0...v0.9.0)

### Added

- Added `session_cookie` tenant property ([#88](https://github.com/auth0/go-auth0/pull/88))
- Added `upstream_params` connection property ([#89](https://github.com/auth0/go-auth0/pull/89))
- Added `include_email_in_redirect` email template property ([#90](https://github.com/auth0/go-auth0/pull/90))

<a name="v0.8.0"></a>

## [v0.8.0](https://github.com/auth0/go-auth0/tree/v0.8.0) (2022-07-06)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.7.0...v0.8.0)

### Added

- Added `DisableSignOut` field to SAMLP connection options ([#78](https://github.com/auth0/go-auth0/pull/78))
- Added several missing tenant flags ([#80](https://github.com/auth0/go-auth0/pull/80))
- Added `PKCEEnabled` field to Oauth2 connection options ([#82](https://github.com/auth0/go-auth0/pull/82))
- Added `Read()` and `Update()` to WebAuthn Roaming Settings ([#83](https://github.com/auth0/go-auth0/pull/83))
- Added `Read()` and `Update()` to WebAuthn Platform Settings ([#83](https://github.com/auth0/go-auth0/pull/83))
- Added `Read()` and `Update()` to Duo Settings ([#84](https://github.com/auth0/go-auth0/pull/84))
- Added `Read()` and `Update()` to Push CustomApp Settings ([#85](https://github.com/auth0/go-auth0/pull/85))
- Added `Enable()` Recovery Code MFA ([#86](https://github.com/auth0/go-auth0/pull/86))

<a name="v0.7.0"></a>

## [v0.7.0](https://github.com/auth0/go-auth0/tree/v0.7.0) (2022-06-22)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.6.4...v0.7.0)

### Added

- Added `icon_url` to OAuth2 connection options ([#74](https://github.com/auth0/go-auth0/pull/74))

### Changed

- **[Breaking]** Changed `AuthParams` to an `interface{}` in Email and SMS connection options ([#75](https://github.com/auth0/go-auth0/pull/75))

<a name="v0.6.4"></a>

## [v0.6.4](https://github.com/auth0/go-auth0/tree/v0.6.4) (2022-06-08)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.6.3...v0.6.4)

### Added

- Added support for webauthn_platform_first_factor_prompt flag in the prompt ([#59](https://github.com/auth0/go-auth0/pull/59))

### Changed

- Bumped Go version to 1.18 ([#71](https://github.com/auth0/go-auth0/pull/71))
- Ensured that all the tests can be run in any order
- Ensured that all the tests clean up the test tenant afterwards of any created resources
- Enabled http recordings with go-vcr to be used within tests for more reliable testing

<a name="v0.6.3"></a>

## [v0.6.3](https://github.com/auth0/go-auth0/tree/v0.6.3) (2022-04-13)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.6.2...v0.6.3)

### Fixed

- Fixed uri path escaping for param IDs that have a forward slash in them ([#40](https://github.com/auth0/go-auth0/pull/40))

<a name="v0.6.2"></a>

## [v0.6.2](https://github.com/auth0/go-auth0/tree/v0.6.2) (2022-04-07)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.6.1...v0.6.2)

### Added

- Added a method to `Unlink` a `User`'s identity ([#35](https://github.com/auth0/go-auth0/pull/35))
- Added fields required to support self-managed certificates ([#37](https://github.com/auth0/go-auth0/pull/37))
- Added `profileData` key to `UserIdentity` ([#33](https://github.com/auth0/go-auth0/pull/33))
- [DXCDT-104] Added `Filters` to `LogStream` ([#38](https://github.com/auth0/go-auth0/pull/38))

<a name="v0.6.1"></a>

## [v0.6.1](https://github.com/auth0/go-auth0/tree/v0.6.1) (2022-03-03)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.6.0...v0.6.1)

### Added

- Added `ShowAsButton` option on `Connection` ([#29](https://github.com/auth0/go-auth0/pull/29))

### Fixed

- Fixed json tags on AllowList for Attack Protection structs ([#30](https://github.com/auth0/go-auth0/pull/30))

<a name="v0.6.0"></a>

## [v0.6.0](https://github.com/auth0/go-auth0/tree/v0.6.0) (2022-02-22)

[Full Changelog](https://github.com/auth0/go-auth0/compare/v0.5.0...v0.6.0)

### Added

- [DXCDT-44] Add attack protection endpoints ([#27](https://github.com/auth0/go-auth0/pull/27))
- Added missing field `ClientID` to `Ticket` ([#25](https://github.com/auth0/go-auth0/pull/25/))
- Clarify intended usage of roles in app metadata vs RBAC ([#24](https://github.com/auth0/go-auth0/pull/24))

<a name="v0.5.0"></a>

## [v0.5.0](https://github.com/auth0/go-auth0/tree/v0.5.0) (2022-02-14)

This project is a continuation of [go-auth0/auth0](https://github.com/go-auth0/auth0).
To view previous release notes please check [CHANGELOG.md](https://github.com/go-auth0/auth0/blob/master/CHANGELOG.md).

**Breaking Changes**

- Renamed `client.ClientCredentials` to `client.OAuth2ClientCredentials`
- Renamed `ActionVersionError.Url` to `ActionVersionError.URL`
- Renamed `ActionBindingReferenceById` to `ActionBindingReferenceByID`
- Renamed `ConnectionOptionsSMS.GatewayUrl` to `ConnectionOptionsSMS.GatewayURL`
- Renamed `Connection.ProvisioningTicketUrl` to `Connection.ProvisioningTicketURL`
- Removed deprecated `ActionManager.ListTriggers()`
- Removed deprecated `ActionManager.ReadVersion()`
- Removed deprecated `ActionManager.ListVersions()`
- Removed deprecated `ActionManager.ListBindings()`
- Removed deprecated `ActionManager.ReadExecution()`
- Removed deprecated `ClientRefreshToken.Type`
- Removed deprecated `WithFields()`
- Removed deprecated `WithoutFields()`
- Removed deprecated `TenantFlags.ChangePasswordFlowV1`
