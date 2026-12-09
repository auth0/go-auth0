# Reference
## Actions
<details><summary><code>client.Actions.List() -> *management.ListActionsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all actions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListActionsRequestParameters{
    TriggerID: management.ActionTriggerTypeEnumPostLogin.Ptr(),
    ActionName: management.String(
        "actionName",
    ),
    Deployed: management.Bool(
        true,
    ),
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    Installed: management.Bool(
        true,
    ),
}
client.Actions.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**triggerID:** `*management.ActionTriggerTypeEnum` — An actions extensibility point.
    
</dd>
</dl>

<dl>
<dd>

**actionName:** `*string` — The name of the action to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**deployed:** `*bool` — Optional filter to only retrieve actions that are deployed.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Use this field to request a specific page of the list results.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — The maximum number of results to be returned by the server in single response. 20 by default
    
</dd>
</dl>

<dl>
<dd>

**installed:** `*bool` — Optional. When true, return only installed actions. When false, return only custom actions. Returns all actions by default.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Create(request) -> *management.CreateActionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create an action. Once an action is created, it must be deployed, and then bound to a trigger before it will be executed as part of a flow.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateActionRequestContent{
    Name: "name",
    SupportedTriggers: []*management.ActionTrigger{
        &management.ActionTrigger{
            ID: management.ActionTriggerTypeEnumPostLogin,
        },
    },
}
client.Actions.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — The name of an action.
    
</dd>
</dl>

<dl>
<dd>

**supportedTriggers:** `[]*management.ActionTrigger` — The list of triggers that this action supports. At this time, an action can only target a single trigger at a time.
    
</dd>
</dl>

<dl>
<dd>

**code:** `*string` — The source code of the action.
    
</dd>
</dl>

<dl>
<dd>

**dependencies:** `[]*management.ActionVersionDependency` — The list of third party npm modules, and their versions, that this action depends on.
    
</dd>
</dl>

<dl>
<dd>

**runtime:** `*string` — The Node runtime. For example: `node22`, defaults to `node22`
    
</dd>
</dl>

<dl>
<dd>

**secrets:** `[]*management.ActionSecretRequest` — The list of secrets that are included in an action or a version of an action.
    
</dd>
</dl>

<dl>
<dd>

**modules:** `[]*management.ActionModuleReference` — The list of action modules and their versions used by this action.
    
</dd>
</dl>

<dl>
<dd>

**deploy:** `*bool` — True if the action should be deployed after creation.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Get(ID) -> *management.GetActionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve an action by its ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the action to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an action and all of its associated versions. An action must be unbound from all triggers before it can be deleted.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteActionRequestParameters{
    Force: management.Bool(
        true,
    ),
}
client.Actions.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the action to delete.
    
</dd>
</dl>

<dl>
<dd>

**force:** `*bool` — Force action deletion detaching bindings
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Update(ID, request) -> *management.UpdateActionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update an existing action. If this action is currently bound to a trigger, updating it will **not** affect any user flows until the action is deployed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateActionRequestContent{}
client.Actions.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the action to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The name of an action.
    
</dd>
</dl>

<dl>
<dd>

**supportedTriggers:** `[]*management.ActionTrigger` — The list of triggers that this action supports. At this time, an action can only target a single trigger at a time.
    
</dd>
</dl>

<dl>
<dd>

**code:** `*string` — The source code of the action.
    
</dd>
</dl>

<dl>
<dd>

**dependencies:** `[]*management.ActionVersionDependency` — The list of third party npm modules, and their versions, that this action depends on.
    
</dd>
</dl>

<dl>
<dd>

**runtime:** `*string` — The Node runtime. For example: `node22`, defaults to `node22`
    
</dd>
</dl>

<dl>
<dd>

**secrets:** `[]*management.ActionSecretRequest` — The list of secrets that are included in an action or a version of an action.
    
</dd>
</dl>

<dl>
<dd>

**modules:** `[]*management.ActionModuleReference` — The list of action modules and their versions used by this action.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Deploy(ID) -> *management.DeployActionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deploy an action. Deploying an action will create a new immutable version of the action. If the action is currently bound to a trigger, then the system will begin executing the newly deployed version of the action immediately. Otherwise, the action will only be executed as a part of a flow once it is bound to that flow.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Deploy(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of an action.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Test(ID, request) -> *management.TestActionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Test an action. After updating an action, it can be tested prior to being deployed to ensure it behaves as expected.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.TestActionRequestContent{
    Payload: map[string]any{
        "key": "value",
    },
}
client.Actions.Test(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the action to test.
    
</dd>
</dl>

<dl>
<dd>

**payload:** `management.TestActionPayload` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Agents
<details><summary><code>client.Agents.List() -> *management.ListAgentsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get agents
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListAgentsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Agents.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.Create(request) -> *management.AgentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create an agent
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateAgentRequestContent{
    Name: "name",
}
client.Agents.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — The agent name. Cannot contain <, >, or null bytes.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — Optional client ID to associate with the agent
    
</dd>
</dl>

<dl>
<dd>

**externalAgentID:** `*string` — Optional external identifier for the agent. Immutable after creation. Must be unique within the tenant.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `*management.AgentMetadata` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.Read(ID) -> *management.AgentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get an agent
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Agents.Read(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The agent ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete an agent
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Agents.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The agent ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.Update(ID, request) -> *management.AgentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update an agent
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.PatchAgentRequestParameters{}
client.Agents.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The agent ID
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The agent name. Cannot contain <, >, or null bytes.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` — Arbitrary key-value metadata for the agent. Pass null to clear all metadata.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Branding
<details><summary><code>client.Branding.Get() -> *management.GetBrandingResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve branding settings.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Update(request) -> *management.UpdateBrandingResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update branding settings.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateBrandingRequestContent{}
client.Branding.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**colors:** `*management.UpdateBrandingColors` 
    
</dd>
</dl>

<dl>
<dd>

**faviconURL:** `*string` — URL for the favicon. Must use HTTPS.
    
</dd>
</dl>

<dl>
<dd>

**logoURL:** `*string` — URL for the logo. Must use HTTPS.
    
</dd>
</dl>

<dl>
<dd>

**font:** `*management.UpdateBrandingFont` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ClientGrants
<details><summary><code>client.ClientGrants.List() -> *management.ListClientGrantPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of [client grants](https://auth0.com/docs/get-started/applications/application-access-to-apis-client-grants), including the scopes associated with the application/API pair.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListClientGrantsRequestParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Audience: management.String(
        "audience",
    ),
    ClientID: management.String(
        "client_id",
    ),
    AllowAnyOrganization: management.Bool(
        true,
    ),
    SubjectType: management.ClientGrantSubjectTypeEnumClient.Ptr(),
    DefaultFor: management.ClientGrantDefaultForEnumThirdPartyClients.Ptr(),
}
client.ClientGrants.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**audience:** `*string` — Optional filter on audience.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — Optional filter on client_id.
    
</dd>
</dl>

<dl>
<dd>

**allowAnyOrganization:** `*management.ClientGrantAllowAnyOrganizationEnum` — Optional filter on allow_any_organization.
    
</dd>
</dl>

<dl>
<dd>

**subjectType:** `*management.ClientGrantSubjectTypeEnum` — The type of application access the client grant allows.
    
</dd>
</dl>

<dl>
<dd>

**defaultFor:** `*management.ClientGrantDefaultForEnum` — Applies this client grant as the default for all clients in the specified group. The only accepted value is <a href="https://auth0.com/docs/get-started/applications/application-access-to-apis-client-grants#default-permissions-for-third-party-applications">`third_party_clients`</a>, which applies the grant to all third-party clients. Per-client grants for the same audience take precedence. Mutually exclusive with `client_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientGrants.Create(request) -> *management.CreateClientGrantResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a client grant for a machine-to-machine login flow. To learn more, read [Client Credential Flow](https://www.auth0.com/docs/get-started/authentication-and-authorization-flow/client-credentials-flow).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateClientGrantRequestContent{
    Audience: "audience",
}
client.ClientGrants.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `*string` — ID of the client.
    
</dd>
</dl>

<dl>
<dd>

**audience:** `string` — The audience (API identifier) of this client grant
    
</dd>
</dl>

<dl>
<dd>

**defaultFor:** `*management.ClientGrantDefaultForEnum` 
    
</dd>
</dl>

<dl>
<dd>

**organizationUsage:** `*management.ClientGrantOrganizationUsageEnum` 
    
</dd>
</dl>

<dl>
<dd>

**allowAnyOrganization:** `*bool` — If enabled, any organization can be used with this grant. If disabled (default), the grant must be explicitly assigned to the desired organizations.
    
</dd>
</dl>

<dl>
<dd>

**scope:** `[]string` — Scopes allowed for this client grant.
    
</dd>
</dl>

<dl>
<dd>

**subjectType:** `*management.ClientGrantSubjectTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**authorizationDetailsTypes:** `[]string` — Types of authorization_details allowed for this client grant.
    
</dd>
</dl>

<dl>
<dd>

**allowAllScopes:** `*bool` — If enabled, all scopes configured on the resource server are allowed for this grant.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientGrants.Search() -> *management.SearchClientGrantsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Search client grants using SCIM or Lucene filter syntax with low-latency, eventually consistent results. Use the parser parameter to specify "scim" or "lucene" syntax (default: "lucene"). This endpoint provides an alternative to the standard GET /client-grants endpoint with better performance for complex queries.
Results may not reflect recent updates immediately.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SearchClientGrantsRequestParameters{
    Q: management.String(
        "q",
    ),
    Parser: management.SearchParserEnumSCIM.Ptr(),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Take: management.Int(
        1,
    ),
    From: management.String(
        "from",
    ),
    Sort: management.ClientGrantSortFieldEnumAudience.Ptr(),
}
client.ClientGrants.Search(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` — Filter expression in SCIM or Lucene syntax (depending on parser parameter). SCIM examples: `audience eq "https://api.example.com"`, `client_id eq "cli_abc"`, `subject_type eq "client"`, `allow_any_organization eq true`, `default_for eq "third_party_clients"`, `audience co "example" and organization_id eq "org_123"`. SCIM operators: eq, ne, sw, ew, co, pr, gt, ge, lt, le, and, or. <br /><br /><b>Supported Fields</b>:<ul><li><i>audience</i> - Filter by audience (eq, ne, sw, co, ew, pr)</li><li><i>client_id</i> - Filter by client ID (eq, ne, sw, pr)</li><li><i>subject_type</i> - Filter by subject type (eq, ne, sw, pr)</li><li><i>allow_any_organization</i> - Filter by allow_any_organization (eq, ne, pr)</li><li><i>organization_id</i> - Filter by organization ID (eq, ne, sw, pr)</li><li><i>updated_at</i> - Filter by last update date (eq, ne, gt, ge, lt, le, pr)</li><li><i>default_for</i> - Filter by default grant group (eq, ne, sw, pr)</li></ul>Maximum 5 filter operations per query. Results are eventually consistent and may not reflect recent updates.
    
</dd>
</dl>

<dl>
<dd>

**parser:** `*management.SearchParserEnum` — Query parser to use for the filter expression. Use "scim" for SCIM filter syntax or "lucene" for Lucene query syntax (default).
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude in the response. Works with the include_fields parameter to control projection mode.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Controls field projection mode. Set to true to include only fields specified in the fields parameter. Set to false to exclude fields specified in the fields parameter. Defaults to true if not specified.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Maximum number of results to return per page (1-100). Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Cursor for the next page of results. Use the value from the next field in the previous response.
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*management.ClientGrantSortFieldEnum` — Field name to sort results by in ascending order. Defaults to insertion order (oldest first) if not provided.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientGrants.Get(ID) -> *management.GetClientGrantResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a single [client grant](https://auth0.com/docs/get-started/applications/application-access-to-apis-client-grants), including the
scopes associated with the application/API pair.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ClientGrants.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the client grant to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientGrants.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete the [Client Credential Flow](https://www.auth0.com/docs/get-started/authentication-and-authorization-flow/client-credentials-flow) from your machine-to-machine application.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ClientGrants.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the client grant to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientGrants.Update(ID, request) -> *management.UpdateClientGrantResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a client grant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateClientGrantRequestContent{}
client.ClientGrants.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the client grant to update.
    
</dd>
</dl>

<dl>
<dd>

**scope:** `[]string` — Scopes allowed for this client grant.
    
</dd>
</dl>

<dl>
<dd>

**organizationUsage:** `*management.ClientGrantOrganizationNullableUsageEnum` 
    
</dd>
</dl>

<dl>
<dd>

**allowAnyOrganization:** `*bool` — Controls allowing any organization to be used with this grant
    
</dd>
</dl>

<dl>
<dd>

**authorizationDetailsTypes:** `[]string` — Types of authorization_details allowed for this client grant.
    
</dd>
</dl>

<dl>
<dd>

**allowAllScopes:** `*bool` — If enabled, all scopes configured on the resource server are allowed for this grant.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ClientProfiles
<details><summary><code>client.ClientProfiles.List() -> *management.ListClientProfilesPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a paginated list of client profiles for the tenant. Uses checkpoint pagination: pass the <code>next</code> cursor from a previous response as the <code>from</code> query parameter to retrieve the following page.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListClientProfilesRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.ClientProfiles.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientProfiles.Create(request) -> *management.ClientProfile</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a client profile. At most one profile is allowed per tenant in this release; attempting to create a second returns <code>409 Conflict</code>. The profile governs Dynamic CIMD clients matched by its <code>apply_policy</code> at runtime.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateClientProfileRequestContent{
    Name: "name",
    ClientConfiguration: &management.ClientProfileClientConfiguration{},
    ApplyPolicy: &management.ClientProfileApplyPolicy{
        ExternalMetadataType: management.ClientProfileApplyPolicyExternalMetadataTypeEnumCimd,
        ExternalMetadataCreatedBy: management.ClientProfileApplyPolicyExternalMetadataCreatedByEnumClient,
    },
}
client.ClientProfiles.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `management.ClientProfileName` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*management.ClientProfileDescription` 
    
</dd>
</dl>

<dl>
<dd>

**clientConfiguration:** `*management.ClientProfileClientConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**applyPolicy:** `*management.ClientProfileApplyPolicy` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientProfiles.Get(ID) -> *management.ClientProfile</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a single client profile by its identifier. Returns <code>404</code> if no profile with the given ID exists for the tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ClientProfiles.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `management.ClientProfileID` — ID of the client profile.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientProfiles.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a client profile. Idempotent: returns <code>204 No Content</code> whether or not a profile with the given ID existed. Deleting the profile removes fleet governance for matched clients immediately.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ClientProfiles.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `management.ClientProfileID` — ID of the client profile.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ClientProfiles.Update(ID, request) -> *management.ClientProfile</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a client profile. Supports partial updates at the top level (JSON Merge Patch); omitted top-level fields remain unchanged. Nested objects such as <code>client_configuration</code> must be supplied in full.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateClientProfileRequestContent{}
client.ClientProfiles.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `management.ClientProfileID` — ID of the client profile.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*management.ClientProfileName` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*management.ClientProfileDescription` 
    
</dd>
</dl>

<dl>
<dd>

**clientConfiguration:** `*management.ClientProfileClientConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**applyPolicy:** `*management.ClientProfileApplyPolicy` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Clients
<details><summary><code>client.Clients.List() -> *management.ListClientsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve clients (applications and SSO integrations) matching provided filters. A list of fields to include or exclude may also be specified.
For more information, read [Applications in Auth0](https://www.auth0.com/docs/get-started/applications) and [Single Sign-On](https://www.auth0.com/docs/authenticate/single-sign-on).

- The following can be retrieved with any scope:
    `client_id`, `app_type`, `name`, and `description`.
- The following properties can only be retrieved with the `read:clients` or
    `read:client_keys` scope:
    `callbacks`, `oidc_logout`, `allowed_origins`,
    `web_origins`, `tenant`, `global`, `config_route`,
    `callback_url_template`, `jwt_configuration`,
    `jwt_configuration.lifetime_in_seconds`, `jwt_configuration.secret_encoded`,
    `jwt_configuration.scopes`, `jwt_configuration.alg`, `api_type`,
    `logo_uri`, `allowed_clients`, `owners`, `custom_login_page`,
    `custom_login_page_on`, `sso`, `addons`, `form_template`,
    `custom_login_page_codeview`, `resource_servers`, `client_metadata`,
    `mobile`, `mobile.android`, `mobile.ios`, `allowed_logout_urls`,
    `token_endpoint_auth_method`, `is_first_party`, `oidc_conformant`,
    `is_token_endpoint_ip_header_trusted`, `initiate_login_uri`, `grant_types`,
    `refresh_token`, `refresh_token.rotation_type`, `refresh_token.expiration_type`,
    `refresh_token.leeway`, `refresh_token.token_lifetime`, `refresh_token.policies`, `organization_usage`,
    `organization_require_behavior`.
- The following properties can only be retrieved with the
    `read:client_keys` or `read:client_credentials` scope:
    `encryption_key`, `encryption_key.pub`, `encryption_key.cert`,
    `client_secret`, `client_authentication_methods` and `signing_key`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListClientsRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    IsGlobal: management.Bool(
        true,
    ),
    IsFirstParty: management.Bool(
        true,
    ),
    AppType: management.String(
        "app_type",
    ),
    ExternalClientID: management.String(
        "external_client_id",
    ),
    AgentID: management.String(
        "agent_id",
    ),
    WorkloadIdentityIssuerID: management.String(
        "workload_identity_issuer_id",
    ),
    Q: management.String(
        "q",
    ),
}
client.Clients.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Default value is 50, maximum value is 100
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**isGlobal:** `*bool` — Optional filter on the global client parameter.
    
</dd>
</dl>

<dl>
<dd>

**isFirstParty:** `*bool` — Optional filter on whether or not a client is a first-party client.
    
</dd>
</dl>

<dl>
<dd>

**appType:** `*string` — Optional filter by a comma-separated list of application types.
    
</dd>
</dl>

<dl>
<dd>

**externalClientID:** `*string` — Optional filter by the <a href="https://drafts.oauth.net/draft-ietf-oauth-client-id-metadata-document/draft-ietf-oauth-client-id-metadata-document.html">Client ID Metadata Document</a> URI for CIMD-registered clients.
    
</dd>
</dl>

<dl>
<dd>

**agentID:** `*string` — Optional filter by the agent associated with the client.<br /><b>Additional Restrictions</b>:<br /><ul><li>Cannot be used in combination with other filters</li><li>Only <i>fields</i>, <i>include_fields</i>, <i>page</i>, <i>per_page</i>, and <i>include_totals</i> are supported alongside it</li><li>Checkpoint pagination (<i>from</i>, <i>take</i>) is not supported</li></ul>
    
</dd>
</dl>

<dl>
<dd>

**workloadIdentityIssuerID:** `*string` — Optional filter by the workload identity issuer associated with the client.
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Advanced Query in <a href="https://lucene.apache.org/core/2_9_4/queryparsersyntax.html">Lucene</a> syntax.<br /><b>Permitted Queries</b>:<br /><ul><li><i>client_grant.organization_id:{organization_id}</i></li><li><i>client_grant.allow_any_organization:true</i></li></ul><b>Additional Restrictions</b>:<br /><ul><li>Cannot be used in combination with other filters</li><li>Requires use of the <i>from</i> and <i>take</i> paging parameters (checkpoint paginatinon)</li><li>Reduced rate limits apply. See <a href="https://auth0.com/docs/troubleshoot/customer-support/operational-policies/rate-limit-policy/rate-limit-configurations/enterprise-public">Rate Limit Configurations</a></li></ul><i><b>Note</b>: Recent updates may not be immediately reflected in query results</i>
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Create(request) -> *management.CreateClientResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new client (application or SSO integration). For more information, read [Create Applications](https://www.auth0.com/docs/get-started/auth0-overview/create-applications)
[API Endpoints for Single Sign-On](https://www.auth0.com/docs/authenticate/single-sign-on/api-endpoints-for-single-sign-on).

Notes: 
- We recommend leaving the `client_secret` parameter unspecified to allow the generation of a safe secret.
- The `client_authentication_methods` and `token_endpoint_auth_method` properties are mutually exclusive. Use 
`client_authentication_methods` to configure the client with Private Key JWT authentication method. Otherwise, use `token_endpoint_auth_method`
to configure the client with client secret (basic or post) or with no authentication method (none).
- When using `client_authentication_methods` to configure the client with Private Key JWT authentication method, specify fully defined credentials. 
These credentials will be automatically enabled for Private Key JWT authentication on the client. 
- To configure `client_authentication_methods`, the `create:client_credentials` scope is required.
- To configure `client_authentication_methods`, the property `jwt_configuration.alg` must be set to RS256.

SSO Integrations created via this endpoint will accept login requests and share user profile information.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateClientRequestContent{
    Name: "name",
}
client.Clients.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — Name of this client (min length: 1 character, does not allow `<` or `>`).
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — Free text description of this client (max length: 140 characters).
    
</dd>
</dl>

<dl>
<dd>

**logoURI:** `*string` — URL of the logo to display for this client. Recommended size is 150x150 pixels.
    
</dd>
</dl>

<dl>
<dd>

**callbacks:** `[]string` — Comma-separated list of URLs whitelisted for Auth0 to use as a callback to the client after authentication.
    
</dd>
</dl>

<dl>
<dd>

**oidcLogout:** `*management.ClientOidcBackchannelLogoutSettings` 
    
</dd>
</dl>

<dl>
<dd>

**oidcBackchannelLogout:** `*management.ClientOidcBackchannelLogoutSettings` — Configuration for OIDC backchannel logout (deprecated, in favor of oidc_logout)
    
</dd>
</dl>

<dl>
<dd>

**sessionTransfer:** `*management.ClientSessionTransferConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**allowedOrigins:** `[]string` — Comma-separated list of URLs allowed to make requests from JavaScript to Auth0 API (typically used with CORS). By default, all your callback URLs will be allowed. This field allows you to enter other origins if necessary. You can also use wildcards at the subdomain level (e.g., https://*.contoso.com). Query strings and hash information are not taken into account when validating these URLs.
    
</dd>
</dl>

<dl>
<dd>

**webOrigins:** `[]string` — Comma-separated list of allowed origins for use with <a href='https://auth0.com/docs/cross-origin-authentication'>Cross-Origin Authentication</a>, <a href='https://auth0.com/docs/flows/concepts/device-auth'>Device Flow</a>, and <a href='https://auth0.com/docs/protocols/oauth2#how-response-mode-works'>web message response mode</a>.
    
</dd>
</dl>

<dl>
<dd>

**clientAliases:** `[]string` — List of audiences/realms for SAML protocol. Used by the wsfed addon.
    
</dd>
</dl>

<dl>
<dd>

**allowedClients:** `[]string` — List of allow clients and API ids that are allowed to make delegation requests. Empty means all all your clients are allowed.
    
</dd>
</dl>

<dl>
<dd>

**allowedLogoutURLs:** `[]string` — Comma-separated list of URLs that are valid to redirect to after logout from Auth0. Wildcards are allowed for subdomains.
    
</dd>
</dl>

<dl>
<dd>

**grantTypes:** `[]string` — List of grant types supported for this application. Can include `authorization_code`, `implicit`, `refresh_token`, `client_credentials`, `password`, `http://auth0.com/oauth/grant-type/password-realm`, `http://auth0.com/oauth/grant-type/mfa-oob`, `http://auth0.com/oauth/grant-type/mfa-otp`, `http://auth0.com/oauth/grant-type/mfa-recovery-code`, `urn:openid:params:grant-type:ciba`, `urn:ietf:params:oauth:grant-type:device_code`, and `urn:auth0:params:oauth:grant-type:token-exchange:federated-connection-access-token`.
    
</dd>
</dl>

<dl>
<dd>

**tokenEndpointAuthMethod:** `*management.ClientTokenEndpointAuthMethodEnum` 
    
</dd>
</dl>

<dl>
<dd>

**isTokenEndpointIPHeaderTrusted:** `*bool` — If true, trust that the IP specified in the `auth0-forwarded-for` header is the end-user's IP for brute-force-protection on token endpoint.
    
</dd>
</dl>

<dl>
<dd>

**appType:** `*management.ClientAppTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**isFirstParty:** `*bool` — Whether this client a first party client or not
    
</dd>
</dl>

<dl>
<dd>

**oidcConformant:** `*bool` — Whether this client conforms to <a href='https://auth0.com/docs/api-auth/tutorials/adoption'>strict OIDC specifications</a> (true) or uses legacy features (false).
    
</dd>
</dl>

<dl>
<dd>

**jwtConfiguration:** `*management.ClientJwtConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**encryptionKey:** `*management.ClientEncryptionKey` 
    
</dd>
</dl>

<dl>
<dd>

**sso:** `*bool` — Applies only to SSO clients and determines whether Auth0 will handle Single Sign On (true) or whether the Identity Provider will (false).
    
</dd>
</dl>

<dl>
<dd>

**crossOriginAuthentication:** `*bool` — Whether this client can be used to make cross-origin authentication requests (true) or it is not allowed to make such requests (false).
    
</dd>
</dl>

<dl>
<dd>

**crossOriginLoc:** `*string` — URL of the location in your site where the cross origin verification takes place for the cross-origin auth flow when performing Auth in your own domain instead of Auth0 hosted login page.
    
</dd>
</dl>

<dl>
<dd>

**ssoDisabled:** `*bool` — <code>true</code> to disable Single Sign On, <code>false</code> otherwise (default: <code>false</code>)
    
</dd>
</dl>

<dl>
<dd>

**customLoginPageOn:** `*bool` — <code>true</code> if the custom login page is to be used, <code>false</code> otherwise. Defaults to <code>true</code>
    
</dd>
</dl>

<dl>
<dd>

**customLoginPage:** `*string` — The content (HTML, CSS, JS) of the custom login page.
    
</dd>
</dl>

<dl>
<dd>

**customLoginPagePreview:** `*string` — The content (HTML, CSS, JS) of the custom login page. (Used on Previews)
    
</dd>
</dl>

<dl>
<dd>

**formTemplate:** `*string` — HTML form template to be used for WS-Federation.
    
</dd>
</dl>

<dl>
<dd>

**addons:** `*management.ClientAddons` 
    
</dd>
</dl>

<dl>
<dd>

**clientMetadata:** `*management.ClientMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**mobile:** `*management.ClientMobile` 
    
</dd>
</dl>

<dl>
<dd>

**initiateLoginURI:** `*string` — Initiate login uri, must be https
    
</dd>
</dl>

<dl>
<dd>

**nativeSocialLogin:** `*management.NativeSocialLogin` 
    
</dd>
</dl>

<dl>
<dd>

**fedcmLogin:** `*management.FedCmLogin` 
    
</dd>
</dl>

<dl>
<dd>

**refreshToken:** `*management.ClientRefreshTokenConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**defaultOrganization:** `*management.ClientDefaultOrganization` 
    
</dd>
</dl>

<dl>
<dd>

**organizationUsage:** `*management.ClientOrganizationUsageEnum` 
    
</dd>
</dl>

<dl>
<dd>

**organizationRequireBehavior:** `*management.ClientOrganizationRequireBehaviorEnum` 
    
</dd>
</dl>

<dl>
<dd>

**organizationDiscoveryMethods:** `[]management.ClientOrganizationDiscoveryEnum` — Defines the available methods for organization discovery during the `pre_login_prompt`. Users can discover their organization either by `email`, `organization_name` or both.
    
</dd>
</dl>

<dl>
<dd>

**clientAuthenticationMethods:** `*management.ClientCreateAuthenticationMethod` 
    
</dd>
</dl>

<dl>
<dd>

**requirePushedAuthorizationRequests:** `*bool` — Makes the use of Pushed Authorization Requests mandatory for this client
    
</dd>
</dl>

<dl>
<dd>

**requireProofOfPossession:** `*bool` — Makes the use of Proof-of-Possession mandatory for this client
    
</dd>
</dl>

<dl>
<dd>

**signedRequestObject:** `*management.ClientSignedRequestObjectWithPublicKey` 
    
</dd>
</dl>

<dl>
<dd>

**tokenVaultPrivilegedAccess:** `*management.ClientTokenVaultPrivilegedAccessWithPublicKey` 
    
</dd>
</dl>

<dl>
<dd>

**complianceLevel:** `*management.ClientComplianceLevelEnum` 
    
</dd>
</dl>

<dl>
<dd>

**skipNonVerifiableCallbackURIConfirmationPrompt:** `*bool` 

Controls whether a confirmation prompt is shown during login flows when the redirect URI uses non-verifiable callback URIs (for example, a custom URI schema such as `myapp://`, or `localhost`).
If set to true, a confirmation prompt will not be shown. We recommend that this is set to false for improved protection from malicious apps.
See https://auth0.com/docs/secure/security-guidance/measures-against-app-impersonation for more information.
    
</dd>
</dl>

<dl>
<dd>

**tokenExchange:** `*management.ClientTokenExchangeConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**parRequestExpiry:** `*int` — Specifies how long, in seconds, a Pushed Authorization Request URI remains valid
    
</dd>
</dl>

<dl>
<dd>

**tokenQuota:** `*management.CreateTokenQuota` 
    
</dd>
</dl>

<dl>
<dd>

**resourceServerIdentifier:** `*string` — The identifier of the resource server that this client is linked to.
    
</dd>
</dl>

<dl>
<dd>

**identityAssertionAuthorizationGrant:** `*management.CreateIdentityAssertionAuthorizationGrant` 
    
</dd>
</dl>

<dl>
<dd>

**anonymousSessions:** `*management.CreateAnonymousSessions` 
    
</dd>
</dl>

<dl>
<dd>

**enforceAnonSessionTransferNetworkBinding:** `*management.ClientAnonymousSessionTransferNetworkBindingEnum` 
    
</dd>
</dl>

<dl>
<dd>

**thirdPartySecurityMode:** `*management.ClientThirdPartySecurityModeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**redirectionPolicy:** `*management.ClientRedirectionPolicyEnum` 
    
</dd>
</dl>

<dl>
<dd>

**expressConfiguration:** `*management.ExpressConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**b2BIntegrationConfiguration:** `*management.B2BIntegrationConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**myOrganizationConfiguration:** `*management.ClientMyOrganizationPostConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**googleAccountLinking:** `*management.GoogleAccountLinkingConfigurationCreate` 
    
</dd>
</dl>

<dl>
<dd>

**asyncApprovalNotificationChannels:** `*management.ClientAsyncApprovalNotificationsChannelsAPIPostConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**agentID:** `*string` — ID of the agent to associate with this client.
    
</dd>
</dl>

<dl>
<dd>

**oidcSupport:** `*management.ClientOidcSupportPost` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.PreviewCimdMetadata(request) -> *management.PreviewCimdMetadataResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>


      Fetches and validates a Client ID Metadata Document without creating a client.
      Returns the raw metadata and how it would be mapped to Auth0 client fields.
      This endpoint is useful for testing metadata URIs before creating CIMD clients.
    
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.PreviewCimdMetadataRequestContent{
    ExternalClientID: "external_client_id",
}
client.Clients.PreviewCimdMetadata(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**externalClientID:** `string` — URL to the Client ID Metadata Document
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.RegisterCimdClient(request) -> *management.RegisterCimdClientResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Idempotent registration for Client ID Metadata Document (CIMD) clients.
Uses external_client_id as the unique identifier for upsert operations.

**Create:** Returns 201 when a new client is created (requires `create:clients` scope).
**Update:** Returns 200 when an existing client is updated (requires `update:clients` scope).

This endpoint automatically:
- Fetches and validates the metadata document
- Maps CIMD fields to Auth0 client configuration
- Creates/rotates credentials from the JWKS
- Enforces CIMD security policies (HTTPS-only, no shared secrets)
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.RegisterCimdClientRequestContent{
    ExternalClientID: "external_client_id",
}
client.Clients.RegisterCimdClient(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**externalClientID:** `string` — URL to the Client ID Metadata Document. Acts as the unique identifier for upsert operations.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Search() -> *management.SearchClientsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Search clients using SCIM or Lucene filter syntax with low-latency, eventually consistent results.
Use the parser parameter to specify "scim" or "lucene" syntax (default: "lucene").
This endpoint provides an alternative to the standard GET /clients endpoint with better performance
for complex queries. Results may not reflect recent updates immediately.

- This endpoint only supports `read:clients` and `read:client_summary` scopes. The `read:client_keys` and `read:client_credentials` scopes are not supported.
- The following fields are never returned by this endpoint:
  - `client_secret`
  - `encryption_key`
  - `signing_keys`
  - `owners`
  - `addons`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SearchClientsRequestParameters{
    Q: management.String(
        "q",
    ),
    Parser: management.SearchParserEnumSCIM.Ptr(),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Take: management.Int(
        1,
    ),
    From: management.String(
        "from",
    ),
    Sort: management.ClientSortFieldEnumName.Ptr(),
}
client.Clients.Search(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` — Filter expression in SCIM or Lucene syntax (depending on parser parameter). SCIM examples: `name eq "Auth0"`, `name sw "auth" and app_type eq "spa"`. SCIM operators: eq, ne, sw, ew, co, pr, gt, ge, lt, le, and, or. <br /><br /><b>Supported Fields</b>:<br /><ul><li><i>client_id</i> - Auth0 client ID (case-sensitive, exact match)</li><li><i>external_client_id</i> - URL of the Client ID Metadata Document (CIMD); case-sensitive, exact match</li><li><i>name</i> - Client name (supports contains, starts-with, ends-with operators; sortable)</li><li><i>app_type</i> - Application type (e.g. "spa", "native", "non_interactive")</li><li><i>is_first_party</i> - Whether the client is first-party (boolean)</li><li><i>updated_at</i> - Last update timestamp (supports date range operators; sortable)</li><li><i>metadata.{key}</i> - Filter by client metadata key-value pairs (max 2-level key depth, values indexed up to 64 characters)</li><li><i>client_grant.organization_id</i> - Filter by associated organization ID</li><li><i>client_grant.allow_any_organization</i> - Filter by allow any organization setting</li></ul>Maximum 5 filter operations per query. Results are eventually consistent and may not reflect recent updates.
    
</dd>
</dl>

<dl>
<dd>

**parser:** `*management.SearchParserEnum` — Query parser to use for the filter expression. Use "scim" for SCIM filter syntax or "lucene" for Lucene query syntax (default).
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude in the response. Works with the include_fields parameter to control projection mode. Maximum 50 fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Controls field projection mode. Set to true to include only fields specified in the fields parameter. Set to false to exclude fields specified in the fields parameter. Defaults to true if not specified.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Maximum number of results to return per page (1-100). Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Cursor for the next page of results. Use the value from the next field in the previous response.
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*management.ClientSortFieldEnum` — Field name to sort results by in ascending order. Defaults to insertion order (oldest first) if not provided.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Get(ID) -> *management.GetClientResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve client details by ID. Clients are SSO connections or Applications linked with your Auth0 tenant. A list of fields to include or exclude may also be specified. 
For more information, read [Applications in Auth0](https://www.auth0.com/docs/get-started/applications) and [Single Sign-On](https://www.auth0.com/docs/authenticate/single-sign-on).

- The following properties can be retrieved with any of the scopes:
    `client_id`, `app_type`, `name`, and `description`.
- The following properties can only be retrieved with the `read:clients` or
    `read:client_keys` scopes:
    `callbacks`, `oidc_logout`, `allowed_origins`,
    `web_origins`, `tenant`, `global`, `config_route`,
    `callback_url_template`, `jwt_configuration`,
    `jwt_configuration.lifetime_in_seconds`, `jwt_configuration.secret_encoded`,
    `jwt_configuration.scopes`, `jwt_configuration.alg`, `api_type`,
    `logo_uri`, `allowed_clients`, `owners`, `custom_login_page`,
    `custom_login_page_on`, `sso`, `addons`, `form_template`,
    `custom_login_page_codeview`, `resource_servers`, `client_metadata`,
    `mobile`, `mobile.android`, `mobile.ios`, `allowed_logout_urls`,
    `token_endpoint_auth_method`, `is_first_party`, `oidc_conformant`,
    `is_token_endpoint_ip_header_trusted`, `initiate_login_uri`, `grant_types`,
    `refresh_token`, `refresh_token.rotation_type`, `refresh_token.expiration_type`,
    `refresh_token.leeway`, `refresh_token.token_lifetime`, `refresh_token.policies`, `organization_usage`,
    `organization_require_behavior`.
- The following properties can only be retrieved with the `read:client_keys` or `read:client_credentials` scopes:
    `encryption_key`, `encryption_key.pub`, `encryption_key.cert`,
    `client_secret`, `client_authentication_methods` and `signing_key`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetClientRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Clients.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the client to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a client and related configuration (rules, connections, etc).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Clients.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the client to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Update(ID, request) -> *management.UpdateClientResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a client's settings. For more information, read [Applications in Auth0](https://www.auth0.com/docs/get-started/applications) and [Single Sign-On](https://www.auth0.com/docs/authenticate/single-sign-on).

Notes:
- The `client_secret` and `signing_key` attributes can only be updated with the `update:client_keys` scope.
- The `client_authentication_methods` and `token_endpoint_auth_method` properties are mutually exclusive. Use `client_authentication_methods` to configure the client with Private Key JWT authentication method. Otherwise, use `token_endpoint_auth_method` to configure the client with client secret (basic or post) or with no authentication method (none).
- When using `client_authentication_methods` to configure the client with Private Key JWT authentication method, only specify the credential IDs that were generated when creating the credentials on the client.
- To configure `client_authentication_methods`, the `update:client_credentials` scope is required.
- To configure `client_authentication_methods`, the property `jwt_configuration.alg` must be set to RS256.
- To change a client's `is_first_party` property to `false`, the `organization_usage` and `organization_require_behavior` properties must be unset.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateClientRequestContent{}
client.Clients.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the client to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The name of the client. Must contain at least one character. Does not allow '<' or '>'.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — Free text description of the purpose of the Client. (Max character length: <code>140</code>)
    
</dd>
</dl>

<dl>
<dd>

**clientSecret:** `*string` — The secret used to sign tokens for the client
    
</dd>
</dl>

<dl>
<dd>

**logoURI:** `*string` — The URL of the client logo (recommended size: 150x150)
    
</dd>
</dl>

<dl>
<dd>

**callbacks:** `[]string` — A set of URLs that are valid to call back from Auth0 when authenticating users
    
</dd>
</dl>

<dl>
<dd>

**oidcLogout:** `*management.ClientOidcBackchannelLogoutSettings` 
    
</dd>
</dl>

<dl>
<dd>

**oidcBackchannelLogout:** `*management.ClientOidcBackchannelLogoutSettings` — Configuration for OIDC backchannel logout (deprecated, in favor of oidc_logout)
    
</dd>
</dl>

<dl>
<dd>

**sessionTransfer:** `*management.ClientSessionTransferConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**allowedOrigins:** `[]string` — A set of URLs that represents valid origins for CORS
    
</dd>
</dl>

<dl>
<dd>

**webOrigins:** `[]string` — A set of URLs that represents valid web origins for use with web message response mode
    
</dd>
</dl>

<dl>
<dd>

**grantTypes:** `[]string` — A set of grant types that the client is authorized to use. Can include `authorization_code`, `implicit`, `refresh_token`, `client_credentials`, `password`, `http://auth0.com/oauth/grant-type/password-realm`, `http://auth0.com/oauth/grant-type/mfa-oob`, `http://auth0.com/oauth/grant-type/mfa-otp`, `http://auth0.com/oauth/grant-type/mfa-recovery-code`, `urn:openid:params:grant-type:ciba`, `urn:ietf:params:oauth:grant-type:device_code`, and `urn:auth0:params:oauth:grant-type:token-exchange:federated-connection-access-token`.
    
</dd>
</dl>

<dl>
<dd>

**clientAliases:** `[]string` — List of audiences for SAML protocol
    
</dd>
</dl>

<dl>
<dd>

**allowedClients:** `[]string` — Ids of clients that will be allowed to perform delegation requests. Clients that will be allowed to make delegation request. By default, all your clients will be allowed. This field allows you to specify specific clients
    
</dd>
</dl>

<dl>
<dd>

**allowedLogoutURLs:** `[]string` — URLs that are valid to redirect to after logout from Auth0
    
</dd>
</dl>

<dl>
<dd>

**jwtConfiguration:** `*management.ClientJwtConfiguration` — An object that holds settings related to how JWTs are created
    
</dd>
</dl>

<dl>
<dd>

**encryptionKey:** `*management.ClientEncryptionKey` — The client's encryption key
    
</dd>
</dl>

<dl>
<dd>

**sso:** `*bool` — <code>true</code> to use Auth0 instead of the IdP to do Single Sign On, <code>false</code> otherwise (default: <code>false</code>)
    
</dd>
</dl>

<dl>
<dd>

**crossOriginAuthentication:** `*bool` — <code>true</code> if this client can be used to make cross-origin authentication requests, <code>false</code> otherwise if cross origin is disabled
    
</dd>
</dl>

<dl>
<dd>

**crossOriginLoc:** `*string` — URL for the location in your site where the cross origin verification takes place for the cross-origin auth flow when performing Auth in your own domain instead of Auth0 hosted login page.
    
</dd>
</dl>

<dl>
<dd>

**ssoDisabled:** `*bool` — <code>true</code> to disable Single Sign On, <code>false</code> otherwise (default: <code>false</code>)
    
</dd>
</dl>

<dl>
<dd>

**customLoginPageOn:** `*bool` — <code>true</code> if the custom login page is to be used, <code>false</code> otherwise.
    
</dd>
</dl>

<dl>
<dd>

**tokenEndpointAuthMethod:** `*management.ClientTokenEndpointAuthMethodOrNullEnum` 
    
</dd>
</dl>

<dl>
<dd>

**isTokenEndpointIPHeaderTrusted:** `*bool` — If true, trust that the IP specified in the `auth0-forwarded-for` header is the end-user's IP for brute-force-protection on token endpoint.
    
</dd>
</dl>

<dl>
<dd>

**appType:** `*management.ClientAppTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**isFirstParty:** `*bool` — Whether this client a first party client or not
    
</dd>
</dl>

<dl>
<dd>

**oidcConformant:** `*bool` — Whether this client will conform to strict OIDC specifications
    
</dd>
</dl>

<dl>
<dd>

**customLoginPage:** `*string` — The content (HTML, CSS, JS) of the custom login page
    
</dd>
</dl>

<dl>
<dd>

**customLoginPagePreview:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**tokenQuota:** `*management.UpdateTokenQuota` 
    
</dd>
</dl>

<dl>
<dd>

**identityAssertionAuthorizationGrant:** `*management.UpdateIdentityAssertionAuthorizationGrant` 
    
</dd>
</dl>

<dl>
<dd>

**anonymousSessions:** `*management.UpdateAnonymousSessions` 
    
</dd>
</dl>

<dl>
<dd>

**enforceAnonSessionTransferNetworkBinding:** `*management.ClientAnonymousSessionTransferNetworkBindingEnum` 
    
</dd>
</dl>

<dl>
<dd>

**formTemplate:** `*string` — Form template for WS-Federation protocol
    
</dd>
</dl>

<dl>
<dd>

**addons:** `*management.ClientAddons` 
    
</dd>
</dl>

<dl>
<dd>

**clientMetadata:** `*management.ClientMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**mobile:** `*management.ClientMobile` — Configuration related to native mobile apps
    
</dd>
</dl>

<dl>
<dd>

**initiateLoginURI:** `*string` — Initiate login uri, must be https
    
</dd>
</dl>

<dl>
<dd>

**nativeSocialLogin:** `*management.NativeSocialLoginPatch` 
    
</dd>
</dl>

<dl>
<dd>

**fedcmLogin:** `*management.FedCmLoginPatch` 
    
</dd>
</dl>

<dl>
<dd>

**refreshToken:** `*management.ClientRefreshTokenConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**defaultOrganization:** `*management.ClientDefaultOrganization` 
    
</dd>
</dl>

<dl>
<dd>

**organizationUsage:** `*management.ClientOrganizationUsagePatchEnum` 
    
</dd>
</dl>

<dl>
<dd>

**organizationRequireBehavior:** `*management.ClientOrganizationRequireBehaviorPatchEnum` 
    
</dd>
</dl>

<dl>
<dd>

**organizationDiscoveryMethods:** `[]management.ClientOrganizationDiscoveryEnum` — Defines the available methods for organization discovery during the `pre_login_prompt`. Users can discover their organization either by `email`, `organization_name` or both.
    
</dd>
</dl>

<dl>
<dd>

**clientAuthenticationMethods:** `*management.ClientAuthenticationMethod` 
    
</dd>
</dl>

<dl>
<dd>

**requirePushedAuthorizationRequests:** `*bool` — Makes the use of Pushed Authorization Requests mandatory for this client
    
</dd>
</dl>

<dl>
<dd>

**requireProofOfPossession:** `*bool` — Makes the use of Proof-of-Possession mandatory for this client
    
</dd>
</dl>

<dl>
<dd>

**signedRequestObject:** `*management.ClientSignedRequestObjectWithCredentialID` 
    
</dd>
</dl>

<dl>
<dd>

**tokenVaultPrivilegedAccess:** `*management.ClientTokenVaultPrivilegedAccessWithCredentialID` 
    
</dd>
</dl>

<dl>
<dd>

**complianceLevel:** `*management.ClientComplianceLevelEnum` 
    
</dd>
</dl>

<dl>
<dd>

**skipNonVerifiableCallbackURIConfirmationPrompt:** `*bool` 

Controls whether a confirmation prompt is shown during login flows when the redirect URI uses non-verifiable callback URIs (for example, a custom URI schema such as `myapp://`, or `localhost`).
If set to true, a confirmation prompt will not be shown. We recommend that this is set to false for improved protection from malicious apps.
See https://auth0.com/docs/secure/security-guidance/measures-against-app-impersonation for more information.
    
</dd>
</dl>

<dl>
<dd>

**tokenExchange:** `*management.ClientTokenExchangeConfigurationOrNull` 
    
</dd>
</dl>

<dl>
<dd>

**parRequestExpiry:** `*int` — Specifies how long, in seconds, a Pushed Authorization Request URI remains valid
    
</dd>
</dl>

<dl>
<dd>

**expressConfiguration:** `*management.ExpressConfigurationOrNull` 
    
</dd>
</dl>

<dl>
<dd>

**b2BIntegrationConfiguration:** `*management.B2BIntegrationConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**myOrganizationConfiguration:** `*management.ClientMyOrganizationPatchConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**googleAccountLinking:** `*management.GoogleAccountLinkingConfigurationOrNull` 
    
</dd>
</dl>

<dl>
<dd>

**asyncApprovalNotificationChannels:** `*management.ClientAsyncApprovalNotificationsChannelsAPIPatchConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**thirdPartySecurityMode:** `*management.ClientThirdPartySecurityModeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**redirectionPolicy:** `*management.ClientRedirectionPolicyEnum` 
    
</dd>
</dl>

<dl>
<dd>

**agentID:** `*string` — ID of the agent to associate with this client, or null to remove the association.
    
</dd>
</dl>

<dl>
<dd>

**oidcSupport:** `*management.ClientOidcSupportPatch` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.RotateSecret(ID) -> *management.RotateClientSecretResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Rotate a client secret.

This endpoint cannot be used with clients configured with Private Key JWT authentication method (client_authentication_methods configured with private_key_jwt). The generated secret is NOT base64 encoded.

For more information, read [Rotate Client Secrets](https://www.auth0.com/docs/get-started/applications/rotate-client-secret).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Clients.RotateSecret(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the client that will rotate secrets.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ConnectionProfiles
<details><summary><code>client.ConnectionProfiles.List() -> *management.ListConnectionProfilesPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of Connection Profiles. This endpoint supports Checkpoint pagination.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListConnectionProfileRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.ConnectionProfiles.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 5.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ConnectionProfiles.Create(request) -> *management.CreateConnectionProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a Connection Profile.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateConnectionProfileRequestContent{
    Name: "name",
}
client.ConnectionProfiles.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `management.ConnectionProfileName` 
    
</dd>
</dl>

<dl>
<dd>

**organization:** `*management.ConnectionProfileOrganization` 
    
</dd>
</dl>

<dl>
<dd>

**connectionNamePrefixTemplate:** `*management.ConnectionNamePrefixTemplate` 
    
</dd>
</dl>

<dl>
<dd>

**enabledFeatures:** `*management.ConnectionProfileEnabledFeatures` 
    
</dd>
</dl>

<dl>
<dd>

**connectionConfig:** `*management.ConnectionProfileConfig` 
    
</dd>
</dl>

<dl>
<dd>

**strategyOverrides:** `*management.ConnectionProfileStrategyOverrides` 
    
</dd>
</dl>

<dl>
<dd>

**provisioning:** `*management.ConnectionProfileProvisioning` 
    
</dd>
</dl>

<dl>
<dd>

**domainAliasesConfig:** `*management.ConnectionProfileDomainAliasesConfig` 
    
</dd>
</dl>

<dl>
<dd>

**crossAppAccessResourceApp:** `*management.ConnectionProfileCrossAppAccessResourceApp` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ConnectionProfiles.ListTemplates() -> *management.ListConnectionProfileTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of Connection Profile Templates.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ConnectionProfiles.ListTemplates(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ConnectionProfiles.GetTemplate(ID) -> *management.GetConnectionProfileTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a Connection Profile Template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ConnectionProfiles.GetTemplate(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the connection-profile-template to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ConnectionProfiles.Get(ID) -> *management.GetConnectionProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single Connection Profile specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ConnectionProfiles.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the connection-profile to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ConnectionProfiles.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a single Connection Profile specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ConnectionProfiles.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the connection-profile to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ConnectionProfiles.Update(ID, request) -> *management.UpdateConnectionProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the details of a specific Connection Profile.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateConnectionProfileRequestContent{}
client.ConnectionProfiles.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the connection profile to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*management.ConnectionProfileName` 
    
</dd>
</dl>

<dl>
<dd>

**organization:** `*management.ConnectionProfileOrganization` 
    
</dd>
</dl>

<dl>
<dd>

**connectionNamePrefixTemplate:** `*management.ConnectionNamePrefixTemplate` 
    
</dd>
</dl>

<dl>
<dd>

**enabledFeatures:** `*management.ConnectionProfileEnabledFeatures` 
    
</dd>
</dl>

<dl>
<dd>

**connectionConfig:** `*management.ConnectionProfileConfig` 
    
</dd>
</dl>

<dl>
<dd>

**strategyOverrides:** `*management.ConnectionProfileStrategyOverrides` 
    
</dd>
</dl>

<dl>
<dd>

**provisioning:** `*management.ConnectionProfileProvisioning` 
    
</dd>
</dl>

<dl>
<dd>

**domainAliasesConfig:** `*management.ConnectionProfileDomainAliasesConfig` 
    
</dd>
</dl>

<dl>
<dd>

**crossAppAccessResourceApp:** `*management.ConnectionProfileCrossAppAccessResourceApp` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Connections
<details><summary><code>client.Connections.List() -> *management.ListConnectionsCheckpointPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves detailed list of all [connections](https://auth0.com/docs/authenticate/identity-providers) that match the specified strategy. If no strategy is provided, all connections within your tenant are retrieved. This action can accept a list of fields to include or exclude from the resulting list of connections. 

This endpoint supports two types of pagination:

- Offset pagination
- Checkpoint pagination

Checkpoint pagination must be used if you need to retrieve more than 1000 connections.

**Checkpoint Pagination**

To search by checkpoint, use the following parameters:

- `from`: Optional id from which to start selection.
- `take`: The total amount of entries to retrieve when using the from parameter. Defaults to 50.

**Note**: The first time you call this endpoint using checkpoint pagination, omit the `from` parameter. If there are more results, a `next` value is included in the response. You can use this for subsequent API calls. When `next` is no longer included in the response, no pages are remaining.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListConnectionsQueryParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Strategy: []*management.ConnectionStrategyEnum{
        management.ConnectionStrategyEnumAd.Ptr(),
    },
    Name: management.String(
        "name",
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Connections.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**includeTotals:** `*bool` — true if a query summary must be included in the result, false otherwise. Not returned when using checkpoint pagination. Default <code>false</code>.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**strategy:** `*management.ConnectionStrategyEnum` — Provide strategies to only retrieve connections with such strategies
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Provide the name of the connection to retrieve
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — A comma separated list of fields to include or exclude (depending on include_fields) from the result, empty to retrieve all fields
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — <code>true</code> if the fields specified are to be included in the result, <code>false</code> otherwise (defaults to <code>true</code>)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.Create(request) -> *management.CreateConnectionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new connection according to the JSON object received in `body`.

**Note:** If a connection with the same name was recently deleted and had a large number of associated users, the deletion may still be processing. Creating a new connection with that name before the deletion completes may fail or produce unexpected results.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateConnectionRequestContent{
    Name: "name",
    Strategy: management.ConnectionIdentityProviderEnumAd,
}
client.Connections.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — The name of the connection. Must start and end with an alphanumeric character and can only contain alphanumeric characters and '-'. Max length 128
    
</dd>
</dl>

<dl>
<dd>

**displayName:** `*string` — Connection name used in the new universal login experience
    
</dd>
</dl>

<dl>
<dd>

**strategy:** `management.ConnectionIdentityProviderEnum` 
    
</dd>
</dl>

<dl>
<dd>

**options:** `*management.ConnectionPropertiesOptions` 
    
</dd>
</dl>

<dl>
<dd>

**enabledClients:** `[]string` — Use of this property is NOT RECOMMENDED. Use the PATCH /v2/connections/{id}/clients endpoint to enable the connection for a set of clients.
    
</dd>
</dl>

<dl>
<dd>

**isDomainConnection:** `*bool` — <code>true</code> promotes to a domain-level connection so that third-party applications can use it. <code>false</code> does not promote the connection, so only first-party applications with the connection enabled can use it. (Defaults to <code>false</code>.)
    
</dd>
</dl>

<dl>
<dd>

**showAsButton:** `*bool` — Enables showing a button for the connection in the login page (new experience only). If false, it will be usable only by HRD. (Defaults to <code>false</code>.)
    
</dd>
</dl>

<dl>
<dd>

**realms:** `[]string` — Defines the realms for which the connection will be used (ie: email domains). If the array is empty or the property is not specified, the connection name will be added as realm.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `*management.ConnectionsMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**authentication:** `*management.ConnectionAuthenticationPurpose` 
    
</dd>
</dl>

<dl>
<dd>

**connectedAccounts:** `*management.ConnectionConnectedAccountsPurpose` 
    
</dd>
</dl>

<dl>
<dd>

**crossAppAccessRequestingApp:** `*management.CrossAppAccessRequestingApp` 
    
</dd>
</dl>

<dl>
<dd>

**crossAppAccessResourceApp:** `*management.CreateCrossAppAccessResourceApp` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.Get(ID) -> *management.GetConnectionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details for a specified [connection](https://auth0.com/docs/authenticate/identity-providers) along with options that can be used for identity provider configuration.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetConnectionRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Connections.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to retrieve
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — A comma separated list of fields to include or exclude (depending on include_fields) from the result, empty to retrieve all fields
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — <code>true</code> if the fields specified are to be included in the result, <code>false</code> otherwise (defaults to <code>true</code>)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes a specific [connection](https://auth0.com/docs/authenticate/identity-providers) from your tenant. This action cannot be undone. Once removed, users can no longer use this connection to authenticate.

**Note:** If your connection has a large amount of users associated with it, please be aware that this operation can be long running after the response is returned and may impact concurrent [create connection](https://auth0.com/docs/api/management/v2/connections/post-connections) requests, if they use an identical connection name.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to delete
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.Update(ID, request) -> *management.UpdateConnectionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update details for a specific [connection](https://auth0.com/docs/authenticate/identity-providers), including option properties for identity provider configuration.

**Note**: If you use the `options` parameter, the entire `options` object is overridden. To avoid partial data or other issues, ensure all parameters are present when using this option. If any options are unspecified, the default will be used, even if it differs from the existing value.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateConnectionRequestContent{}
client.Connections.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to update
    
</dd>
</dl>

<dl>
<dd>

**displayName:** `*string` — The connection name used in the new universal login experience. If display_name is not included in the request, the field will be overwritten with the name value.
    
</dd>
</dl>

<dl>
<dd>

**options:** `*management.UpdateConnectionOptions` 
    
</dd>
</dl>

<dl>
<dd>

**enabledClients:** `[]string` — DEPRECATED property. Use the PATCH /v2/connections/{id}/clients endpoint to enable or disable the connection for any clients.
    
</dd>
</dl>

<dl>
<dd>

**isDomainConnection:** `*bool` — <code>true</code> promotes to a domain-level connection so that third-party applications can use it. <code>false</code> does not promote the connection, so only first-party applications with the connection enabled can use it. (Defaults to <code>false</code>.)
    
</dd>
</dl>

<dl>
<dd>

**showAsButton:** `*bool` — Enables showing a button for the connection in the login page (new experience only). If false, it will be usable only by HRD. (Defaults to <code>false</code>.)
    
</dd>
</dl>

<dl>
<dd>

**realms:** `[]string` — Defines the realms for which the connection will be used (ie: email domains). If the array is empty or the property is not specified, the connection name will be added as realm.
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `*management.ConnectionsMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**authentication:** `*management.ConnectionAuthenticationPurpose` 
    
</dd>
</dl>

<dl>
<dd>

**connectedAccounts:** `*management.ConnectionConnectedAccountsPurpose` 
    
</dd>
</dl>

<dl>
<dd>

**crossAppAccessRequestingApp:** `*management.CrossAppAccessRequestingApp` 
    
</dd>
</dl>

<dl>
<dd>

**crossAppAccessResourceApp:** `*management.UpdateCrossAppAccessResourceApp` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.CheckStatus(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the status of an ad/ldap connection referenced by its `ID`. `200 OK` http status code response is returned  when the connection is online, otherwise a `404` status code is returned along with an error message
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.CheckStatus(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the connection to check
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## CustomDomains
<details><summary><code>client.CustomDomains.List() -> management.ListCustomDomainsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details on [custom domains](https://auth0.com/docs/custom-domains).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListCustomDomainsRequestParameters{
    Q: management.String(
        "q",
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Sort: management.String(
        "sort",
    ),
}
client.CustomDomains.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` — Query in <a href ="https://lucene.apache.org/core/2_9_4/queryparsersyntax.html">Lucene query string syntax</a>.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Field to sort by. Only <code>domain:1</code> (ascending order by domain) is supported at this time.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CustomDomains.Create(request) -> *management.CreateCustomDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new custom domain.

Note: The custom domain will need to be verified before it will accept
requests.

Optional attributes that can be updated:

- custom_client_ip_header
- tls_policy

TLS Policies:

- recommended - for modern usage this includes TLS 1.2 only
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateCustomDomainRequestContent{
    Domain: "domain",
    Type: management.CustomDomainProvisioningTypeEnumAuth0ManagedCerts,
}
client.CustomDomains.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**domain:** `string` — Domain name.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `management.CustomDomainProvisioningTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**verificationMethod:** `*management.CustomDomainVerificationMethodEnum` 
    
</dd>
</dl>

<dl>
<dd>

**tlsPolicy:** `*management.CustomDomainTLSPolicyEnum` 
    
</dd>
</dl>

<dl>
<dd>

**customClientIPHeader:** `*management.CustomDomainCustomClientIPHeader` 
    
</dd>
</dl>

<dl>
<dd>

**domainMetadata:** `*management.DomainMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**relyingPartyIdentifier:** `*string` — Relying Party ID (rpId) to be used for Passkeys on this custom domain. If not provided, the full domain will be used.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CustomDomains.GetDefault() -> *management.GetDefaultDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the tenant's default domain.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.CustomDomains.GetDefault(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CustomDomains.SetDefault(request) -> *management.UpdateDefaultDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Set the default custom domain for the tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetDefaultCustomDomainRequestContent{
    Domain: "domain",
}
client.CustomDomains.SetDefault(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**domain:** `string` — The domain to set as the default custom domain. Must be a verified custom domain or the canonical domain.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CustomDomains.Get(ID) -> *management.GetCustomDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a custom domain configuration and status.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.CustomDomains.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the custom domain to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CustomDomains.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a custom domain and stop serving requests for it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.CustomDomains.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the custom domain to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CustomDomains.Update(ID, request) -> *management.UpdateCustomDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a custom domain.

These are the attributes that can be updated:

- custom_client_ip_header
- tls_policy

**Updating CUSTOM_CLIENT_IP_HEADER for a custom domain**

To update the `custom_client_ip_header` for a domain, the body to
send should be:

```json
{ "custom_client_ip_header": "cf-connecting-ip" }
```

**Updating TLS_POLICY for a custom domain**

To update the `tls_policy` for a domain, the body to send should be:

```json
{ "tls_policy": "recommended" }
```

TLS Policies:

- recommended - for modern usage this includes TLS 1.2 only

Some considerations:

- The TLS ciphers and protocols available in each TLS policy follow industry recommendations, and may be updated occasionally.
- The `compatible` TLS policy is no longer supported.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateCustomDomainRequestContent{}
client.CustomDomains.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the custom domain to update
    
</dd>
</dl>

<dl>
<dd>

**tlsPolicy:** `*management.CustomDomainTLSPolicyEnum` — recommended includes TLS 1.2
    
</dd>
</dl>

<dl>
<dd>

**customClientIPHeader:** `*management.CustomDomainCustomClientIPHeader` 
    
</dd>
</dl>

<dl>
<dd>

**domainMetadata:** `*management.DomainMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**relyingPartyIdentifier:** `*string` — Relying Party ID (rpId) to be used for Passkeys on this custom domain. Set to null to remove the rpId and fall back to using the full domain.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CustomDomains.Test(ID) -> *management.TestCustomDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Run the test process on a custom domain.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.CustomDomains.Test(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the custom domain to test.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CustomDomains.Verify(ID) -> *management.VerifyCustomDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Run the verification process on a custom domain.

Note: Check the `status` field to see its verification status. Once verification is complete, it may take up to 10 minutes before the custom domain can start accepting requests.

For `self_managed_certs`, when the custom domain is verified for the first time, the response will also include the `cname_api_key` which you will need to configure your proxy. This key must be kept secret, and is used to validate the proxy requests.

[Learn more](https://auth0.com/docs/custom-domains#step-2-verify-ownership) about verifying custom domains that use Auth0 Managed certificates.
[Learn more](https://auth0.com/docs/custom-domains/self-managed-certificates#step-2-verify-ownership) about verifying custom domains that use Self Managed certificates.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.CustomDomains.Verify(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the custom domain to verify.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## DeviceCredentials
<details><summary><code>client.DeviceCredentials.List() -> *management.ListDeviceCredentialsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve device credential information (`public_key`, `refresh_token`, or `rotating_refresh_token`) associated with a specific user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListDeviceCredentialsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    UserID: management.String(
        "user_id",
    ),
    ClientID: management.String(
        "client_id",
    ),
    Type: management.DeviceCredentialTypeEnumPublicKey.Ptr(),
}
client.DeviceCredentials.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.  There is a maximum of 1000 results allowed from this endpoint.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — user_id of the devices to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — client_id of the devices to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*management.DeviceCredentialTypeEnum` — Type of credentials to retrieve. Must be `public_key`, `refresh_token` or `rotating_refresh_token`. If none is provided a combined list of `refresh_tokens` and `public_keys` will be returned (and no `rotating_refresh_token`), in this case `page`, `per_page` and `include_totals` will be ignored.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.DeviceCredentials.CreatePublicKey(request) -> *management.CreatePublicKeyDeviceCredentialResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a device credential public key to manage refresh token rotation for a given `user_id`. Device Credentials APIs are designed for ad-hoc administrative use only and paging is by default enabled for GET requests.

When refresh token rotation is enabled, the endpoint becomes consistent. For more information, read [Signing Keys](https://auth0.com/docs/get-started/tenant-settings/signing-keys).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreatePublicKeyDeviceCredentialRequestContent{
    DeviceName: "device_name",
    Type: management.DeviceCredentialPublicKeyTypeEnumPublicKey,
    Value: "value",
    DeviceID: "device_id",
}
client.DeviceCredentials.CreatePublicKey(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**deviceName:** `string` — Name for this device easily recognized by owner.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `management.DeviceCredentialPublicKeyTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**value:** `string` — Base64 encoded string containing the credential.
    
</dd>
</dl>

<dl>
<dd>

**deviceID:** `string` — Unique identifier for the device. Recommend using <a href="http://developer.android.com/reference/android/provider/Settings.Secure.html#ANDROID_ID">Android_ID</a> on Android and <a href="https://developer.apple.com/library/ios/documentation/UIKit/Reference/UIDevice_Class/index.html#//apple_ref/occ/instp/UIDevice/identifierForVendor">identifierForVendor</a>.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — client_id of the client (application) this credential is for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.DeviceCredentials.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently delete a device credential (such as a refresh token or public key) with the given ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.DeviceCredentials.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the credential to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## EmailTemplates
<details><summary><code>client.EmailTemplates.Create(request) -> *management.CreateEmailTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create an email template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateEmailTemplateRequestContent{
    Template: management.EmailTemplateNameEnumVerifyEmail,
}
client.EmailTemplates.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**template:** `management.EmailTemplateNameEnum` 
    
</dd>
</dl>

<dl>
<dd>

**body:** `*string` — Body of the email template.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Senders `from` email address.
    
</dd>
</dl>

<dl>
<dd>

**resultURL:** `*string` — URL to redirect the user to after a successful action.
    
</dd>
</dl>

<dl>
<dd>

**subject:** `*string` — Subject line of the email.
    
</dd>
</dl>

<dl>
<dd>

**syntax:** `*string` — Syntax of the template body.
    
</dd>
</dl>

<dl>
<dd>

**urlLifetimeInSeconds:** `*float64` — Lifetime in seconds that the link within the email will be valid for.
    
</dd>
</dl>

<dl>
<dd>

**includeEmailInRedirect:** `*bool` — Whether the `reset_email` and `verify_email` templates should include the user's email address as the `email` parameter in the returnUrl (true) or whether no email address should be included in the redirect (false). Defaults to true.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether the template is enabled (true) or disabled (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailTemplates.Get(TemplateName) -> *management.GetEmailTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve an email template by pre-defined name. These names are `verify_email`, `verify_email_by_code`, `auth_email_by_code`, `reset_email`, `reset_email_by_code`, `welcome_email`, `blocked_account`, `stolen_credentials`, `enrollment_email`, `mfa_oob_code`, `user_invitation`, and `async_approval`. The names `change_password`, and `password_reset` are also supported for legacy scenarios.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.EmailTemplates.Get(
    context.TODO(),
    management.EmailTemplateNameEnumVerifyEmail.Ptr(),
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**templateName:** `*management.EmailTemplateNameEnum` — Template name. Can be `verify_email`, `verify_email_by_code`, `auth_email_by_code`, `reset_email`, `reset_email_by_code`, `welcome_email`, `blocked_account`, `stolen_credentials`, `enrollment_email`, `mfa_oob_code`, `user_invitation`, `async_approval`, `change_password` (legacy), or `password_reset` (legacy).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailTemplates.Set(TemplateName, request) -> *management.SetEmailTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update an email template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetEmailTemplateRequestContent{
    Template: management.EmailTemplateNameEnumVerifyEmail,
}
client.EmailTemplates.Set(
    context.TODO(),
    management.EmailTemplateNameEnumVerifyEmail.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**templateName:** `*management.EmailTemplateNameEnum` — Template name. Can be `verify_email`, `verify_email_by_code`, `auth_email_by_code`, `reset_email`, `reset_email_by_code`, `welcome_email`, `blocked_account`, `stolen_credentials`, `enrollment_email`, `mfa_oob_code`, `user_invitation`, `async_approval`, `change_password` (legacy), or `password_reset` (legacy).
    
</dd>
</dl>

<dl>
<dd>

**template:** `management.EmailTemplateNameEnum` 
    
</dd>
</dl>

<dl>
<dd>

**body:** `*string` — Body of the email template.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Senders `from` email address.
    
</dd>
</dl>

<dl>
<dd>

**resultURL:** `*string` — URL to redirect the user to after a successful action.
    
</dd>
</dl>

<dl>
<dd>

**subject:** `*string` — Subject line of the email.
    
</dd>
</dl>

<dl>
<dd>

**syntax:** `*string` — Syntax of the template body.
    
</dd>
</dl>

<dl>
<dd>

**urlLifetimeInSeconds:** `*float64` — Lifetime in seconds that the link within the email will be valid for.
    
</dd>
</dl>

<dl>
<dd>

**includeEmailInRedirect:** `*bool` — Whether the `reset_email` and `verify_email` templates should include the user's email address as the `email` parameter in the returnUrl (true) or whether no email address should be included in the redirect (false). Defaults to true.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether the template is enabled (true) or disabled (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EmailTemplates.Update(TemplateName, request) -> *management.UpdateEmailTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify an email template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateEmailTemplateRequestContent{}
client.EmailTemplates.Update(
    context.TODO(),
    management.EmailTemplateNameEnumVerifyEmail.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**templateName:** `*management.EmailTemplateNameEnum` — Template name. Can be `verify_email`, `verify_email_by_code`, `auth_email_by_code`, `reset_email`, `reset_email_by_code`, `welcome_email`, `blocked_account`, `stolen_credentials`, `enrollment_email`, `mfa_oob_code`, `user_invitation`, `async_approval`, `change_password` (legacy), or `password_reset` (legacy).
    
</dd>
</dl>

<dl>
<dd>

**template:** `*management.EmailTemplateNameEnum` 
    
</dd>
</dl>

<dl>
<dd>

**body:** `*string` — Body of the email template.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Senders `from` email address.
    
</dd>
</dl>

<dl>
<dd>

**resultURL:** `*string` — URL to redirect the user to after a successful action.
    
</dd>
</dl>

<dl>
<dd>

**subject:** `*string` — Subject line of the email.
    
</dd>
</dl>

<dl>
<dd>

**syntax:** `*string` — Syntax of the template body.
    
</dd>
</dl>

<dl>
<dd>

**urlLifetimeInSeconds:** `*float64` — Lifetime in seconds that the link within the email will be valid for.
    
</dd>
</dl>

<dl>
<dd>

**includeEmailInRedirect:** `*bool` — Whether the `reset_email` and `verify_email` templates should include the user's email address as the `email` parameter in the returnUrl (true) or whether no email address should be included in the redirect (false). Defaults to true.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether the template is enabled (true) or disabled (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## EventStreams
<details><summary><code>client.EventStreams.List() -> *management.ListEventStreamsResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListEventStreamsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.EventStreams.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EventStreams.Create(request) -> *management.CreateEventStreamResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.EventStreamsCreateRequest{
    CreateEventStreamWebHookRequestContent: &management.CreateEventStreamWebHookRequestContent{
        Destination: &management.EventStreamWebhookDestination{
            Type: management.EventStreamWebhookDestinationTypeEnumWebhook,
            Configuration: &management.EventStreamWebhookConfiguration{
                WebhookEndpoint: "webhook_endpoint",
                WebhookAuthorization: &management.EventStreamWebhookAuthorizationResponse{
                    EventStreamWebhookBasicAuth: &management.EventStreamWebhookBasicAuth{
                        Method: management.EventStreamWebhookBasicAuthMethodEnumBasic,
                        Username: "username",
                    },
                },
            },
        },
    },
}
client.EventStreams.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*management.EventStreamsCreateRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EventStreams.Get(ID) -> *management.GetEventStreamResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.EventStreams.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the event stream.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EventStreams.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.EventStreams.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the event stream.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EventStreams.Update(ID, request) -> *management.UpdateEventStreamResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateEventStreamRequestContent{}
client.EventStreams.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the event stream.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Name of the event stream.
    
</dd>
</dl>

<dl>
<dd>

**subscriptions:** `[]*management.EventStreamSubscription` — List of event types subscribed to in this stream.
    
</dd>
</dl>

<dl>
<dd>

**destination:** `*management.EventStreamDestinationPatch` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.EventStreamStatusEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EventStreams.Test(ID, request) -> *management.CreateEventStreamTestEventResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateEventStreamTestEventRequestContent{
    EventType: management.EventStreamTestEventTypeEnumConnectionCreated,
}
client.EventStreams.Test(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the event stream.
    
</dd>
</dl>

<dl>
<dd>

**eventType:** `management.EventStreamTestEventTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**data:** `*management.TestEventDataContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Events
<details><summary><code>client.Events.Subscribe() -> management.EventStreamSubscribeEventsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Subscribe to events via Server-Sent Events (SSE)
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SubscribeEventsRequestParameters{
    From: management.String(
        "from",
    ),
    FromTimestamp: management.String(
        "from_timestamp",
    ),
    EventType: []*management.EventStreamSubscribeEventsEventTypeEnum{
        management.EventStreamSubscribeEventsEventTypeEnumConnectionCreated.Ptr(),
    },
}
client.Events.Subscribe(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Opaque token representing position in the stream. If not provided, stream will start from the latest events.
    
</dd>
</dl>

<dl>
<dd>

**fromTimestamp:** `*string` — RFC-3339 timestamp indicating where to start streaming events from. This should only be used on the initial query when a cursor may not be available. Subsequent requests should use the cursor (from) as it will be more accurate.
    
</dd>
</dl>

<dl>
<dd>

**eventType:** `*management.EventStreamSubscribeEventsEventTypeEnum` — Event type(s) to listen for. Specify multiple times for multiple types (e.g., ?event_type=user.created&event_type=user.updated). If not provided, all event types will be streamed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Flows
<details><summary><code>client.Flows.List() -> *management.ListFlowsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListFlowsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Hydrate: []*management.ListFlowsRequestParametersHydrateEnum{
        management.ListFlowsRequestParametersHydrateEnumFormCount.Ptr(),
    },
    Synchronous: management.Bool(
        true,
    ),
}
client.Flows.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**hydrate:** `*management.ListFlowsRequestParametersHydrateEnum` — hydration param
    
</dd>
</dl>

<dl>
<dd>

**synchronous:** `*bool` — flag to filter by sync/async flows
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Create(request) -> *management.CreateFlowResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateFlowRequestContent{
    Name: "name",
}
client.Flows.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**actions:** `[]*management.FlowAction` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Get(ID) -> *management.GetFlowResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetFlowRequestParameters{
    Hydrate: []*management.GetFlowRequestParametersHydrateEnum{
        management.GetFlowRequestParametersHydrateEnumFormCount.Ptr(),
    },
}
client.Flows.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Flow identifier
    
</dd>
</dl>

<dl>
<dd>

**hydrate:** `*management.GetFlowRequestParametersHydrateEnum` — hydration param
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Flows.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Flow id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Update(ID, request) -> *management.UpdateFlowResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateFlowRequestContent{}
client.Flows.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Flow identifier
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**actions:** `[]*management.FlowAction` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Forms
<details><summary><code>client.Forms.List() -> *management.ListFormsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListFormsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Hydrate: []*management.FormsRequestParametersHydrateEnum{
        management.FormsRequestParametersHydrateEnumFlowCount.Ptr(),
    },
}
client.Forms.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**hydrate:** `*management.FormsRequestParametersHydrateEnum` — Query parameter to hydrate the response with additional data
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Forms.Create(request) -> *management.CreateFormResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateFormRequestContent{
    Name: "name",
}
client.Forms.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**messages:** `*management.FormMessages` 
    
</dd>
</dl>

<dl>
<dd>

**languages:** `*management.FormLanguages` 
    
</dd>
</dl>

<dl>
<dd>

**translations:** `*management.FormTranslations` 
    
</dd>
</dl>

<dl>
<dd>

**nodes:** `*management.FormNodeList` 
    
</dd>
</dl>

<dl>
<dd>

**start:** `*management.FormStartNode` 
    
</dd>
</dl>

<dl>
<dd>

**ending:** `*management.FormEndingNode` 
    
</dd>
</dl>

<dl>
<dd>

**style:** `*management.FormStyle` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Forms.Get(ID) -> *management.GetFormResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetFormRequestParameters{
    Hydrate: []*management.FormsRequestParametersHydrateEnum{
        management.FormsRequestParametersHydrateEnumFlowCount.Ptr(),
    },
}
client.Forms.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the form to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**hydrate:** `*management.FormsRequestParametersHydrateEnum` — Query parameter to hydrate the response with additional data
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Forms.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Forms.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the form to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Forms.Update(ID, request) -> *management.UpdateFormResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateFormRequestContent{}
client.Forms.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the form to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**messages:** `*management.FormMessagesNullable` 
    
</dd>
</dl>

<dl>
<dd>

**languages:** `*management.FormLanguagesNullable` 
    
</dd>
</dl>

<dl>
<dd>

**translations:** `*management.FormTranslationsNullable` 
    
</dd>
</dl>

<dl>
<dd>

**nodes:** `*management.FormNodeListNullable` 
    
</dd>
</dl>

<dl>
<dd>

**start:** `*management.FormStartNodeNullable` 
    
</dd>
</dl>

<dl>
<dd>

**ending:** `*management.FormEndingNodeNullable` 
    
</dd>
</dl>

<dl>
<dd>

**style:** `*management.FormStyleNullable` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## UserGrants
<details><summary><code>client.UserGrants.List() -> *management.ListUserGrantsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the [grants](https://auth0.com/docs/api-auth/which-oauth-flow-to-use) associated with your account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserGrantsRequestParameters{
    PerPage: management.Int(
        1,
    ),
    Page: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    UserID: management.String(
        "user_id",
    ),
    ClientID: management.String(
        "client_id",
    ),
    Audience: management.String(
        "audience",
    ),
}
client.UserGrants.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — user_id of the grants to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — client_id of the grants to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**audience:** `*string` — audience of the grants to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserGrants.DeleteByUserID() -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a grant associated with your account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteUserGrantByUserIDRequestParameters{
    UserID: "user_id",
}
client.UserGrants.DeleteByUserID(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — user_id of the grant to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserGrants.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a grant associated with your account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.UserGrants.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the grant to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Groups
<details><summary><code>client.Groups.List() -> *management.ListGroupsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List all groups in your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListGroupsRequestParameters{
    ConnectionID: management.String(
        "connection_id",
    ),
    Name: management.String(
        "name",
    ),
    ExternalID: management.String(
        "external_id",
    ),
    Search: management.String(
        "search",
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Groups.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**connectionID:** `*string` — Filter groups by connection ID.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Filter groups by name.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Filter groups by external ID.
    
</dd>
</dl>

<dl>
<dd>

**search:** `*string` — Search for groups by name or external ID.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — A comma separated list of fields to include or exclude (depending on include_fields) from the result, empty to retrieve all fields
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default). The returned total reflects at most 1,000 results.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Groups.Get(ID) -> *management.GetGroupResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a group by its ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Groups.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the group (service-generated).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Groups.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a group by its ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Groups.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the group (service-generated).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian
<details><summary><code>client.Guardian.Get() -> *management.GetGuardianSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

TODO: Link this endpoint to relevant documentation when available.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Set(request) -> *management.SetGuardianSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a tenant's guardian settings such as Remember Me 
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianSettingsRequestContent{
    DisplayRememberMeCheckbox: true,
    RememberMeDefaultValue: true,
    MfaSessionInactivityTimeout: 1,
    MfaSessionOverallTimeout: 1,
}
client.Guardian.Set(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**displayRememberMeCheckbox:** `bool` — Determines whether to display the "Remember Me" checkbox on the MFA prompt in Universal Login.
    
</dd>
</dl>

<dl>
<dd>

**rememberMeDefaultValue:** `bool` — Determines the default state of the "Remember Me" checkbox on the MFA prompt in Universal Login.
    
</dd>
</dl>

<dl>
<dd>

**mfaSessionInactivityTimeout:** `int` — Duration of inactivity after which the user will be prompted for MFA. Represented as seconds. Minimum duration is 1 hour, maximum is 30 days, and cannot exceed the overall timeout.
    
</dd>
</dl>

<dl>
<dd>

**mfaSessionOverallTimeout:** `int` — Maximum duration after which the user will be prompted for MFA regardless of activity. Represented as seconds. Minimum duration is 1 hour, maximum is 90 days.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Hooks
<details><summary><code>client.Hooks.List() -> *management.ListHooksOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all [hooks](https://auth0.com/docs/hooks). Accepts a list of fields to include or exclude in the result.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListHooksRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Enabled: management.Bool(
        true,
    ),
    Fields: management.String(
        "fields",
    ),
    TriggerID: management.HookTriggerIDEnumCredentialsExchange.Ptr(),
}
client.Hooks.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Optional filter on whether a hook is enabled (true) or disabled (false).
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**triggerID:** `*management.HookTriggerIDEnum` — Retrieves hooks that match the trigger
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Hooks.Create(request) -> *management.CreateHookResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new hook.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateHookRequestContent{
    Name: "name",
    Script: "script",
    TriggerID: management.HookTriggerIDEnumCredentialsExchange,
}
client.Hooks.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — Name of this hook.
    
</dd>
</dl>

<dl>
<dd>

**script:** `string` — Code to be executed when this hook runs.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether this hook will be executed (true) or ignored (false).
    
</dd>
</dl>

<dl>
<dd>

**dependencies:** `*management.HookDependencies` 
    
</dd>
</dl>

<dl>
<dd>

**triggerID:** `management.HookTriggerIDEnum` — Execution stage of this rule. Can be `credentials-exchange`, `pre-user-registration`, `post-user-registration`, `post-change-password`, or `send-phone-message`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Hooks.Get(ID) -> *management.GetHookResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve [a hook](https://auth0.com/docs/hooks) by its ID. Accepts a list of fields to include in the result.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetHookRequestParameters{
    Fields: management.String(
        "fields",
    ),
}
client.Hooks.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the hook to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Hooks.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a hook.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Hooks.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the hook to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Hooks.Update(ID, request) -> *management.UpdateHookResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update an existing hook.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateHookRequestContent{}
client.Hooks.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the hook to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Name of this hook.
    
</dd>
</dl>

<dl>
<dd>

**script:** `*string` — Code to be executed when this hook runs.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether this hook will be executed (true) or ignored (false).
    
</dd>
</dl>

<dl>
<dd>

**dependencies:** `*management.HookDependencies` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Jobs
<details><summary><code>client.Jobs.Get(ID) -> *management.GetJobResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a job. Useful to check its status.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Jobs.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the job.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## LogStreams
<details><summary><code>client.LogStreams.List() -> []*management.LogStreamResponseSchema</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details on [log streams](https://auth0.com/docs/logs/streams).

**Sample Response**

```json
[{
  "id": "string",
  "name": "string",
  "type": "eventbridge",
  "status": "active|paused|suspended",
  "sink": {
    "awsAccountId": "string",
    "awsRegion": "string",
    "awsPartnerEventSource": "string"
  }
}, {
  "id": "string",
  "name": "string",
  "type": "http",
  "status": "active|paused|suspended",
  "sink": {
    "httpContentFormat": "JSONLINES|JSONARRAY",
    "httpContentType": "string",
    "httpEndpoint": "string",
    "httpAuthorization": "string"
  }
},
{
  "id": "string",
  "name": "string",
  "type": "eventgrid",
  "status": "active|paused|suspended",
  "sink": {
    "azureSubscriptionId": "string",
    "azureResourceGroup": "string",
    "azureRegion": "string",
    "azurePartnerTopic": "string"
  }
},
{
  "id": "string",
  "name": "string",
  "type": "splunk",
  "status": "active|paused|suspended",
  "sink": {
    "splunkDomain": "string",
    "splunkToken": "string",
    "splunkPort": "string",
    "splunkSecure": "boolean"
  }
},
{
  "id": "string",
  "name": "string",
  "type": "sumo",
  "status": "active|paused|suspended",
  "sink": {
    "sumoSourceAddress": "string"
  }
},
{
  "id": "string",
  "name": "string",
  "type": "datadog",
  "status": "active|paused|suspended",
  "sink": {
    "datadogRegion": "string",
    "datadogApiKey": "string"
  }
}]
```
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.LogStreams.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.LogStreams.Create(request) -> *management.CreateLogStreamResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a log stream.

**Log Stream Types**

The `type` of log stream being created determines the properties required in the `sink` payload.

**HTTP Stream**

For an `http` Stream, the `sink` properties are listed in the payload below.

**Request:**
```json
{
  "name": "string",
  "type": "http",
  "sink": {
    "httpEndpoint": "string",
    "httpContentType": "string",
    "httpContentFormat": "JSONLINES|JSONARRAY",
    "httpAuthorization": "string"
  }
}
```

**Response:**
```json
{
  "id": "string",
  "name": "string",
  "type": "http",
  "status": "active",
  "sink": {
    "httpEndpoint": "string",
    "httpContentType": "string",
    "httpContentFormat": "JSONLINES|JSONARRAY",
    "httpAuthorization": "string"
  }
}
```

**Amazon EventBridge Stream**

For an `eventbridge` Stream, the `sink` properties are listed in the payload below.

**Request:**
```json
{
  "name": "string",
  "type": "eventbridge",
  "sink": {
    "awsRegion": "string",
    "awsAccountId": "string"
  }
}
```

The response will include an additional field `awsPartnerEventSource` in the `sink`:

**Response:**
```json
{
  "id": "string",
  "name": "string",
  "type": "eventbridge",
  "status": "active",
  "sink": {
    "awsAccountId": "string",
    "awsRegion": "string",
    "awsPartnerEventSource": "string"
  }
}
```

**Azure Event Grid Stream**

For an `Azure Event Grid` Stream, the `sink` properties are listed in the payload below.

**Request:**
```json
{
  "name": "string",
  "type": "eventgrid",
  "sink": {
    "azureSubscriptionId": "string",
    "azureResourceGroup": "string",
    "azureRegion": "string"
  }
}
```

**Response:**
```json
{
  "id": "string",
  "name": "string",
  "type": "http",
  "status": "active",
  "sink": {
    "azureSubscriptionId": "string",
    "azureResourceGroup": "string",
    "azureRegion": "string",
    "azurePartnerTopic": "string"
  }
}
```

**Datadog Stream**

For a `Datadog` Stream, the `sink` properties are listed in the payload below.

**Request:**
```json
{
  "name": "string",
  "type": "datadog",
  "sink": {
    "datadogRegion": "string",
    "datadogApiKey": "string"
  }
}
```

**Response:**
```json
{
  "id": "string",
  "name": "string",
  "type": "datadog",
  "status": "active",
  "sink": {
    "datadogRegion": "string",
    "datadogApiKey": "string"
  }
}
```

**Splunk Stream**

For a `Splunk` Stream, the `sink` properties are listed in the payload below.

**Request:**
```json
{
  "name": "string",
  "type": "splunk",
  "sink": {
    "splunkDomain": "string",
    "splunkToken": "string",
    "splunkPort": "string",
    "splunkSecure": "boolean"
  }
}
```

**Response:**
```json
{
  "id": "string",
  "name": "string",
  "type": "splunk",
  "status": "active",
  "sink": {
    "splunkDomain": "string",
    "splunkToken": "string",
    "splunkPort": "string",
    "splunkSecure": "boolean"
  }
}
```

**Sumo Logic Stream**

For a `Sumo Logic` Stream, the `sink` properties are listed in the payload below.

**Request:**
```json
{
  "name": "string",
  "type": "sumo",
  "sink": {
    "sumoSourceAddress": "string"
  }
}
```

**Response:**
```json
{
  "id": "string",
  "name": "string",
  "type": "sumo",
  "status": "active",
  "sink": {
    "sumoSourceAddress": "string"
  }
}
```
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateLogStreamRequestContent{
    CreateLogStreamHTTPRequestBody: &management.CreateLogStreamHTTPRequestBody{
        Type: management.LogStreamHTTPEnumHTTP,
        Sink: &management.LogStreamHTTPSink{
            HTTPEndpoint: "httpEndpoint",
        },
    },
}
client.LogStreams.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*management.CreateLogStreamRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.LogStreams.Get(ID) -> *management.GetLogStreamResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a log stream configuration and status.

**Sample responses**

**Amazon EventBridge Log Stream**

```json
{
  "id": "string",
  "name": "string",
  "type": "eventbridge",
  "status": "active|paused|suspended",
  "sink": {
    "awsAccountId": "string",
    "awsRegion": "string",
    "awsPartnerEventSource": "string"
  }
}
```

**HTTP Log Stream**

```json
{
  "id": "string",
  "name": "string",
  "type": "http",
  "status": "active|paused|suspended",
  "sink": {
    "httpContentFormat": "JSONLINES|JSONARRAY",
    "httpContentType": "string",
    "httpEndpoint": "string",
    "httpAuthorization": "string"
  }
}
```

**Datadog Log Stream**

```json
{
  "id": "string",
  "name": "string",
  "type": "datadog",
  "status": "active|paused|suspended",
  "sink": {
    "datadogRegion": "string",
    "datadogApiKey": "string"
  }
}
```

**Mixpanel**

**Request:**

```json
{
  "name": "string",
  "type": "mixpanel",
  "sink": {
    "mixpanelRegion": "string",
    "mixpanelProjectId": "string",
    "mixpanelServiceAccountUsername": "string",
    "mixpanelServiceAccountPassword": "string"
  }
}
```

**Response:**

```json
{
  "id": "string",
  "name": "string",
  "type": "mixpanel",
  "status": "active",
  "sink": {
    "mixpanelRegion": "string",
    "mixpanelProjectId": "string",
    "mixpanelServiceAccountUsername": "string",
    "mixpanelServiceAccountPassword": "string"
  }
}
```

**Segment**

**Request:**

```json
{
  "name": "string",
  "type": "segment",
  "sink": {
    "segmentWriteKey": "string"
  }
}
```

**Response:**

```json
{
  "id": "string",
  "name": "string",
  "type": "segment",
  "status": "active",
  "sink": {
    "segmentWriteKey": "string"
  }
}
```

**Splunk Log Stream**

```json
{
  "id": "string",
  "name": "string",
  "type": "splunk",
  "status": "active|paused|suspended",
  "sink": {
    "splunkDomain": "string",
    "splunkToken": "string",
    "splunkPort": "string",
    "splunkSecure": "boolean"
  }
}
```

**Sumo Logic Log Stream**

```json
{
  "id": "string",
  "name": "string",
  "type": "sumo",
  "status": "active|paused|suspended",
  "sink": {
    "sumoSourceAddress": "string"
  }
}
```

**Status**

The `status` of a log stream maybe any of the following:

1. `active` - Stream is currently enabled.
2. `paused` - Stream is currently user disabled and will not attempt log delivery.
3. `suspended` - Stream is currently disabled because of errors and will not attempt log delivery.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.LogStreams.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the log stream to get
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.LogStreams.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a log stream.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.LogStreams.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the log stream to delete
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.LogStreams.Update(ID, request) -> *management.UpdateLogStreamResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a log stream.

**Examples of how to use the PATCH endpoint.**

The following fields may be updated in a PATCH operation:

- name
- status
- sink

Note: For log streams of type `eventbridge` and `eventgrid`, updating the `sink` is not permitted.

**Update the status of a log stream**

```json
{
  "status": "active|paused"
}
```

**Update the name of a log stream**

```json
{
  "name": "string"
}
```

**Update the sink properties of a stream of type `http`**

```json
{
  "sink": {
    "httpEndpoint": "string",
    "httpContentType": "string",
    "httpContentFormat": "JSONARRAY|JSONLINES",
    "httpAuthorization": "string"
  }
}
```

**Update the sink properties of a stream of type `datadog`**

```json
{
  "sink": {
    "datadogRegion": "string",
    "datadogApiKey": "string"
  }
}
```

**Update the sink properties of a stream of type `splunk`**

```json
{
  "sink": {
    "splunkDomain": "string",
    "splunkToken": "string",
    "splunkPort": "string",
    "splunkSecure": "boolean"
  }
}
```

**Update the sink properties of a stream of type `sumo`**

```json
{
  "sink": {
    "sumoSourceAddress": "string"
  }
}
```
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateLogStreamRequestContent{}
client.LogStreams.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the log stream to get
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — log stream name
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.LogStreamStatusEnum` 
    
</dd>
</dl>

<dl>
<dd>

**isPriority:** `*bool` — True for priority log streams, false for non-priority
    
</dd>
</dl>

<dl>
<dd>

**filters:** `[]*management.LogStreamFilter` — Only logs events matching these filters will be delivered by the stream. If omitted or empty, all events will be delivered.
    
</dd>
</dl>

<dl>
<dd>

**piiConfig:** `*management.LogStreamPiiConfig` 
    
</dd>
</dl>

<dl>
<dd>

**sink:** `*management.LogStreamSinkPatch` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Logs
<details><summary><code>client.Logs.List() -> *management.ListLogOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve log entries that match the specified search criteria (or all log entries if no criteria specified).

Set custom search criteria using the `q` parameter, or search from a specific log ID (_"search from checkpoint"_).

For more information on all possible event types, their respective acronyms, and descriptions, see [Log Event Type Codes](https://auth0.com/docs/logs/log-event-type-codes).

**To set custom search criteria, use the following parameters:**

- **q:** Search Criteria using [Query String Syntax](https://auth0.com/docs/logs/log-search-query-syntax)
- **page:** Page index of the results to return. First page is 0.
- **per_page:** Number of results per page.
- **sort:** Field to use for sorting appended with `:1` for ascending and `:-1` for descending. e.g. `date:-1`
- **fields:** Comma-separated list of fields to include or exclude (depending on include_fields) from the result, empty to retrieve all fields.
- **include_fields:** Whether specified fields are to be included (true) or excluded (false).
- **include_totals:** Return results inside an object that contains the total result count (true) or as a direct array of results (false, default). **Deprecated:** this field is deprecated and should be removed from use. See [Search Engine V3 Breaking Changes](https://auth0.com/docs/product-lifecycle/deprecations-and-migrations/migrate-to-tenant-log-search-v3#pagination)

For more information on the list of fields that can be used in `fields` and `sort`, see [Searchable Fields](https://auth0.com/docs/logs/log-search-query-syntax#searchable-fields).

Auth0 [limits the number of logs](https://auth0.com/docs/logs/retrieve-log-events-using-mgmt-api#limitations) you can return by search criteria to 100 logs per request. Furthermore, you may paginate only through 1,000 search results. If you exceed this threshold, please redefine your search or use the [get logs by checkpoint method](https://auth0.com/docs/logs/retrieve-log-events-using-mgmt-api#retrieve-logs-by-checkpoint).

**To search from a checkpoint log ID, use the following parameters:**

- **from:** Log Event ID from which to start retrieving logs. You can limit the number of logs returned using the `take` parameter. If you use `from` at the same time as `q`, `from` takes precedence and `q` is ignored.
- **take:** Number of entries to retrieve when using the `from` parameter.

**Important:** When fetching logs from a checkpoint log ID, any parameter other than `from` and `take` will be ignored, and date ordering is not guaranteed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListLogsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    Sort: management.String(
        "sort",
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Search: management.String(
        "search",
    ),
}
client.Logs.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` —  Number of results per page. Paging is disabled if parameter not sent. Default: <code>50</code>. Max value: <code>100</code>
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Field to use for sorting appended with <code>:1</code>  for ascending and <code>:-1</code> for descending. e.g. <code>date:-1</code>
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for <code>include_fields</code>) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (<code>true</code>) or excluded (<code>false</code>)
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results as an array when false (default). Return results inside an object that also contains a total result count when true.
    
</dd>
</dl>

<dl>
<dd>

**search:** `*string` 

Retrieves logs that match the specified search criteria. This parameter can be combined with all the others in the /api/logs endpoint but is specified separately for clarity.
If no fields are provided a case insensitive 'starts with' search is performed on all of the following fields: client_name, connection, user_name. Otherwise, you can specify multiple fields and specify the search using the %field%:%search%, for example: application:node user:"John@contoso.com".
Values specified without quotes are matched using a case insensitive 'starts with' search. If quotes are used a case insensitve exact search is used. If multiple fields are used, the AND operator is used to join the clauses.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Logs.Get(ID) -> *management.GetLogResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve an individual log event.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Logs.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — log_id of the log to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## MetricStreams
<details><summary><code>client.MetricStreams.List() -> *management.ListMetricStreamsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of metric streams available in your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListMetricStreamsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.MetricStreams.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.MetricStreams.Create(request) -> *management.CreateMetricStreamResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new metric stream. The request body must contain the properties of the metric stream to be created.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateMetricStreamRequestContent{
    CreateMetricStreamDatadogRequestContent: &management.CreateMetricStreamDatadogRequestContent{
        Name: "name",
        Subscriptions: []*management.MetricTypes{
            &management.MetricTypes{
                MetricType: management.MetricStreamMetricTypeEnumAuth0APIRequestCount,
            },
        },
        Destination: &management.DatadogMetricStreamDestination{
            Type: management.DatadogDestinationTypeEnumDatadog,
            Configuration: &management.DatadogMetricStreamConfiguration{
                Site: "site",
                APIKey: "api_key",
            },
        },
    },
}
client.MetricStreams.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*management.CreateMetricStreamRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.MetricStreams.Get(ID) -> *management.GetMetricStreamResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single metric stream specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.MetricStreams.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the metric stream.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.MetricStreams.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a metric stream specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.MetricStreams.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the metric stream.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.MetricStreams.Update(ID, request) -> *management.UpdateMetricStreamResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a metric stream specified by ID. The request body must contain the updated properties of the metric stream.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateMetricStreamRequestContent{}
client.MetricStreams.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the metric stream.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Name of the metric stream.
    
</dd>
</dl>

<dl>
<dd>

**subscriptions:** `[]*management.MetricTypes` — List of metric types subscribed to in this stream.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.MetricStreamStatusEnum` 
    
</dd>
</dl>

<dl>
<dd>

**destination:** `*management.MetricStreamDestinationPatch` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## NetworkACLs
<details><summary><code>client.NetworkACLs.List() -> *management.ListNetworkACLsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get all access control list entries for your client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListNetworkACLsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.NetworkACLs.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Use this field to request a specific page of the list results.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — The amount of results per page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.NetworkACLs.Create(request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new access control list for your client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateNetworkACLRequestContent{
    Description: "description",
    Active: true,
    Rule: &management.NetworkACLRule{
        Action: &management.NetworkACLAction{},
        Scope: management.NetworkACLRuleScopeEnumManagement,
    },
}
client.NetworkACLs.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**description:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**active:** `bool` — Indicates whether or not this access control list is actively being used
    
</dd>
</dl>

<dl>
<dd>

**priority:** `*float64` — Indicates the order in which the ACL will be evaluated relative to other ACL rules.
    
</dd>
</dl>

<dl>
<dd>

**rule:** `*management.NetworkACLRule` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.NetworkACLs.Get(ID) -> *management.GetNetworkACLsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get a specific access control list entry for your client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.NetworkACLs.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the access control list to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.NetworkACLs.Set(ID, request) -> *management.SetNetworkACLsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update existing access control list for your client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetNetworkACLRequestContent{
    Description: "description",
    Active: true,
    Rule: &management.NetworkACLRule{
        Action: &management.NetworkACLAction{},
        Scope: management.NetworkACLRuleScopeEnumManagement,
    },
}
client.NetworkACLs.Set(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the ACL to update.
    
</dd>
</dl>

<dl>
<dd>

**description:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**active:** `bool` — Indicates whether or not this access control list is actively being used
    
</dd>
</dl>

<dl>
<dd>

**priority:** `*float64` — Indicates the order in which the ACL will be evaluated relative to other ACL rules.
    
</dd>
</dl>

<dl>
<dd>

**rule:** `*management.NetworkACLRule` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.NetworkACLs.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete existing access control list for your client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.NetworkACLs.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the ACL to delete
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.NetworkACLs.Update(ID, request) -> *management.UpdateNetworkACLResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update existing access control list for your client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateNetworkACLRequestContent{}
client.NetworkACLs.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the ACL to update.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**active:** `*bool` — Indicates whether or not this access control list is actively being used
    
</dd>
</dl>

<dl>
<dd>

**priority:** `*float64` — Indicates the order in which the ACL will be evaluated relative to other ACL rules.
    
</dd>
</dl>

<dl>
<dd>

**rule:** `*management.NetworkACLRule` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## OrganizationTemplates
<details><summary><code>client.OrganizationTemplates.List() -> *management.ListOrganizationTemplatesPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of Organization Templates. This endpoint supports Checkpoint pagination. Results are returned in a stable order, sorted by their identifier (`id`) in ascending order.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationTemplatesRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.OrganizationTemplates.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 5. Values greater than 10 are capped at 10.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.OrganizationTemplates.Create(request) -> *management.OrganizationTemplate</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create an Organization Template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateOrganizationTemplateRequestContent{
    Name: "name",
    OrganizationDeletionBehavior: management.OrganizationDeletionBehaviorEnumAllow,
    EnforcePermissionCeiling: true,
    EnforceSelfAssignmentRestriction: true,
}
client.OrganizationTemplates.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — The name of the organization template.
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` — Whether this is the default template applied to new organizations.
    
</dd>
</dl>

<dl>
<dd>

**organizationDeletionBehavior:** `management.OrganizationDeletionBehaviorEnum` 
    
</dd>
</dl>

<dl>
<dd>

**connectionDeletionBehavior:** `*management.ConnectionDeletionBehaviorEnum` 
    
</dd>
</dl>

<dl>
<dd>

**enforcePermissionCeiling:** `bool` — Whether to enforce permission ceiling for organizations using this template.
    
</dd>
</dl>

<dl>
<dd>

**enforceSelfAssignmentRestriction:** `bool` — Whether to enforce self-assignment restrictions for organizations using this template.
    
</dd>
</dl>

<dl>
<dd>

**connectionProfileID:** `*string` — The connection profile to apply to new connections.
    
</dd>
</dl>

<dl>
<dd>

**userAttributeProfileID:** `*string` — The user attribute profile to apply to organizations.
    
</dd>
</dl>

<dl>
<dd>

**allowedStrategies:** `[]management.OrganizationTemplateAllowedStrategyEnum` — List of allowed connection strategies for this template.
    
</dd>
</dl>

<dl>
<dd>

**invitationLandingClientID:** `*string` — The client ID for the invitation landing page.
    
</dd>
</dl>

<dl>
<dd>

**adminRolesAssignment:** `[]string` — Default admin roles to assign to organization creators.
    
</dd>
</dl>

<dl>
<dd>

**useForOrganizationDiscovery:** `*management.OrganizationTemplateUseForOrganizationDiscovery` 
    
</dd>
</dl>

<dl>
<dd>

**thirdPartyClientAccess:** `*management.OrganizationTemplateThirdPartyClientAccess` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.OrganizationTemplates.Get(ID) -> *management.OrganizationTemplate</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single Organization Template specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.OrganizationTemplates.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization Template identifier.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.OrganizationTemplates.Update(ID, request) -> *management.OrganizationTemplate</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the details of a specific Organization Template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateOrganizationTemplateRequestContent{}
client.OrganizationTemplates.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization Template identifier.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The name of the organization template.
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` — Whether this is the default template applied to new organizations.
    
</dd>
</dl>

<dl>
<dd>

**organizationDeletionBehavior:** `*management.OrganizationDeletionBehaviorEnum` 
    
</dd>
</dl>

<dl>
<dd>

**connectionDeletionBehavior:** `*management.ConnectionDeletionBehaviorEnum` 
    
</dd>
</dl>

<dl>
<dd>

**enforcePermissionCeiling:** `*bool` — Whether to enforce permission ceiling for organizations using this template.
    
</dd>
</dl>

<dl>
<dd>

**enforceSelfAssignmentRestriction:** `*bool` — Whether to enforce self-assignment restrictions for organizations using this template.
    
</dd>
</dl>

<dl>
<dd>

**connectionProfileID:** `*string` — The connection profile to apply to new connections.
    
</dd>
</dl>

<dl>
<dd>

**userAttributeProfileID:** `*string` — The user attribute profile to apply to organizations.
    
</dd>
</dl>

<dl>
<dd>

**allowedStrategies:** `[]management.OrganizationTemplateAllowedStrategyEnum` — List of allowed connection strategies for this template.
    
</dd>
</dl>

<dl>
<dd>

**invitationLandingClientID:** `*string` — The client ID for the invitation landing page.
    
</dd>
</dl>

<dl>
<dd>

**adminRolesAssignment:** `[]string` — Default admin roles to assign to organization creators.
    
</dd>
</dl>

<dl>
<dd>

**useForOrganizationDiscovery:** `*management.OrganizationTemplateUseForOrganizationDiscovery` 
    
</dd>
</dl>

<dl>
<dd>

**thirdPartyClientAccess:** `*management.OrganizationTemplateThirdPartyClientAccess` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.OrganizationTemplates.ListOrganizations(ID) -> *management.ListTemplateOrganizationsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of organizations assigned to an Organization Template. This endpoint supports Checkpoint pagination. Results are returned in a stable order, sorted by their identifier (`id`) in ascending order.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListTemplateOrganizationsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.OrganizationTemplates.ListOrganizations(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the organization template.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 5. Values greater than 10 are capped at 10.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations
<details><summary><code>client.Organizations.List() -> *management.ListOrganizationsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve detailed list of all Organizations available in your tenant. For more information, see Auth0 Organizations.

This endpoint supports two types of pagination:

- Offset pagination
- Checkpoint pagination

Checkpoint pagination must be used if you need to retrieve more than 1000 organizations.

**Checkpoint Pagination**

To search by checkpoint, use the following parameters:

- `from`: Optional id from which to start selection.
- `take`: The total number of entries to retrieve when using the `from` parameter. Defaults to 50.

**Note**: The first time you call this endpoint using checkpoint pagination, omit the `from` parameter. If there are more results, a `next` value is included in the response. You can use this for subsequent API calls. When `next` is no longer included in the response, no pages are remaining.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationsRequestParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Sort: management.String(
        "sort",
    ),
    IncludeClientAssociationFor: management.String(
        "include_client_association_for",
    ),
}
client.Organizations.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Field to sort by. Use <code>field:order</code> where order is <code>1</code> for ascending and <code>-1</code> for descending. e.g. <code>created_at:1</code>. We currently support sorting by the following fields: <code>name</code>, <code>display_name</code> and <code>created_at</code>.
    
</dd>
</dl>

<dl>
<dd>

**includeClientAssociationFor:** `*string` — Client ID. When set, each returned organization that has an association with this client gains a <code>client</code> object describing it; organizations without one omit the field.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Create(request) -> *management.CreateOrganizationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new Organization within your tenant.  To learn more about Organization settings, behavior, and configuration options, review [Create Your First Organization](https://auth0.com/docs/manage-users/organizations/create-first-organization).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateOrganizationRequestContent{
    Name: "name",
}
client.Organizations.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — The name of this organization.
    
</dd>
</dl>

<dl>
<dd>

**displayName:** `*string` — Friendly name of this organization.
    
</dd>
</dl>

<dl>
<dd>

**branding:** `*management.OrganizationBranding` 
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `*management.OrganizationMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**enabledConnections:** `[]*management.ConnectionForOrganization` — Connections that will be enabled for this organization. See POST enabled_connections endpoint for the object format. (Max of 10 connections allowed)
    
</dd>
</dl>

<dl>
<dd>

**tokenQuota:** `*management.CreateTokenQuota` 
    
</dd>
</dl>

<dl>
<dd>

**thirdPartyClientAccess:** `*management.OrganizationThirdPartyClientAccessEnum` 
    
</dd>
</dl>

<dl>
<dd>

**isAppEntitlementActive:** `*bool` — Whether app entitlement is active for this organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.GetByName(Name) -> *management.GetOrganizationByNameResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single Organization specified by name.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.GetByName(
    context.TODO(),
    "name",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — name of the organization to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Search() -> *management.SearchOrganizationsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of organizations matching a search criteria. It is possible to:

- Specify a search criteria for organizations
- Search via `name`
- Search via `display_name`
- Substring matching (`contains` and `ends-with`) requires at least 3 characters
- Use wildcards

The `q` query parameter can be used to get organizations that match the specified criteria on `name` OR `display_name`.

This endpoint supports SCIM or Lucene filter syntax with low-latency, cursor-based pagination. Use the `parser` parameter to specify "scim" or "lucene" syntax (default: "lucene").

Results are eventually consistent and may not reflect recent updates immediately.

**Sortable fields:** `name`, `display_name`, `created_at` (ascending only). Defaults to insertion order (oldest first).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SearchOrganizationsRequestParameters{
    Q: management.String(
        "q",
    ),
    Parser: management.SearchParserEnumSCIM.Ptr(),
    Take: management.Int(
        1,
    ),
    From: management.String(
        "from",
    ),
    Sort: management.OrganizationSortFieldEnumName.Ptr(),
}
client.Organizations.Search(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` — Filter expression in SCIM or Lucene syntax (depending on parser parameter, default: Lucene). Lucene examples: `name:acme*`, `display_name:*auth*`. SCIM examples: `name eq "Auth0"`, `display_name sw "auth" and created_at gt "2024-01-01"`. SCIM operators: eq, ne, sw, ew, co, pr, gt, ge, lt, le, and, or. <br /><br /><b>Supported Fields</b>:<ul><li><i>id</i> - Organization ID (case-sensitive, exact match)</li><li><i>name</i> - Organization name (supports contains, starts-with, ends-with operators; sortable)</li><li><i>display_name</i> - Organization display name (supports contains, starts-with, ends-with operators; sortable)</li><li><i>created_at</i> - Creation timestamp (supports date range operators; sortable)</li><li><i>metadata.{key}</i> - Filter by organization metadata key-value pairs</li></ul>Maximum 5 filter operations per query. Results are eventually consistent and may not reflect recent updates.
    
</dd>
</dl>

<dl>
<dd>

**parser:** `*management.SearchParserEnum` — Query parser to use for the filter expression. Use "scim" for SCIM filter syntax or "lucene" for Lucene query syntax (default).
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Maximum number of results to return per page (1-100). Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Cursor for the next page of results. Use the value from the next field in the previous response.
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*management.OrganizationSortFieldEnum` — Field name to sort results by in ascending order only. Defaults to insertion order (oldest first) if not provided.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Get(ID) -> *management.GetOrganizationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single Organization specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove an Organization from your tenant.  This action cannot be undone. 

**Note**: Members are automatically disassociated from an Organization when it is deleted. However, this action does **not** delete these users from your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Update(ID, request) -> *management.UpdateOrganizationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the details of a specific [Organization](https://auth0.com/docs/manage-users/organizations/configure-organizations/create-organizations), such as name and display name, branding options, and metadata.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateOrganizationRequestContent{}
client.Organizations.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization to update.
    
</dd>
</dl>

<dl>
<dd>

**displayName:** `*string` — Friendly name of this organization.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The name of this organization.
    
</dd>
</dl>

<dl>
<dd>

**branding:** `*management.OrganizationBranding` 
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `*management.OrganizationMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**tokenQuota:** `*management.UpdateTokenQuota` 
    
</dd>
</dl>

<dl>
<dd>

**thirdPartyClientAccess:** `*management.OrganizationThirdPartyClientAccessEnum` 
    
</dd>
</dl>

<dl>
<dd>

**isAppEntitlementActive:** `*bool` — Whether app entitlement is active for this organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Portals
<details><summary><code>client.Portals.List() -> *management.ListPortalsResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Portals.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Portals.Create(request) -> *management.Portal</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreatePortalRequestContent{
    Slug: "slug",
    Name: "name",
    Client: &management.PortalClientSecretPostRequest{
        TokenEndpointAuthMethod: management.PortalClientSecretPostRequestTokenEndpointAuthMethodClientSecretPost,
        ClientID: "client_id",
        ClientSecret: "client_secret",
    },
}
client.Portals.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**slug:** `management.PortalSlug` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `management.PortalName` 
    
</dd>
</dl>

<dl>
<dd>

**client:** `*management.PortalClientSecretPostRequest` 
    
</dd>
</dl>

<dl>
<dd>

**navigation:** `*management.PortalNavigation` 
    
</dd>
</dl>

<dl>
<dd>

**pages:** `*management.PortalPagesByType` 
    
</dd>
</dl>

<dl>
<dd>

**customCode:** `*management.PortalCustomCode` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Portals.Get(ID) -> *management.Portal</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Portals.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `management.PortalID` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Portals.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Portals.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `management.PortalID` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Portals.Update(ID, request) -> *management.Portal</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdatePortalRequestContent{}
client.Portals.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `management.PortalID` 
    
</dd>
</dl>

<dl>
<dd>

**slug:** `*management.PortalSlug` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*management.PortalName` 
    
</dd>
</dl>

<dl>
<dd>

**client:** `*management.PortalClientSecretPostRequest` 
    
</dd>
</dl>

<dl>
<dd>

**navigation:** `*management.PortalNavigationNullable` 
    
</dd>
</dl>

<dl>
<dd>

**pages:** `*management.PortalPagesByTypeNullable` 
    
</dd>
</dl>

<dl>
<dd>

**customCode:** `*management.PortalCustomCodeNullable` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Prompts
<details><summary><code>client.Prompts.GetSettings() -> *management.GetSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the Universal Login configuration of your tenant. This includes the <a href="https://auth0.com/docs/authenticate/login/auth0-universal-login/identifier-first">Identifier First Authentication</a> and <a href="https://auth0.com/docs/secure/multi-factor-authentication/fido-authentication-with-webauthn/configure-webauthn-device-biometrics-for-mfa">WebAuthn with Device Biometrics for MFA</a> features.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Prompts.GetSettings(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Prompts.UpdateSettings(request) -> *management.UpdateSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the Universal Login configuration of your tenant. This includes the <a href="https://auth0.com/docs/authenticate/login/auth0-universal-login/identifier-first">Identifier First Authentication</a> and <a href="https://auth0.com/docs/secure/multi-factor-authentication/fido-authentication-with-webauthn/configure-webauthn-device-biometrics-for-mfa">WebAuthn with Device Biometrics for MFA</a> features.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateSettingsRequestContent{}
client.Prompts.UpdateSettings(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**universalLoginExperience:** `*management.UniversalLoginExperienceEnum` 
    
</dd>
</dl>

<dl>
<dd>

**identifierFirst:** `*bool` — Whether identifier first is enabled or not
    
</dd>
</dl>

<dl>
<dd>

**webauthnPlatformFirstFactor:** `*bool` — Use WebAuthn with Device Biometrics as the first authentication factor
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## RateLimitPolicies
<details><summary><code>client.RateLimitPolicies.List() -> *management.ListRateLimitPoliciesPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListRateLimitPoliciesRequestParameters{
    Resource: management.RateLimitPolicyResourceEnumOauthAuthenticationAPI.Ptr(),
    Consumer: management.RateLimitPolicyConsumerEnumClient.Ptr(),
    ConsumerSelector: management.String(
        "consumer_selector",
    ),
    Take: management.Int(
        1,
    ),
    From: management.String(
        "from",
    ),
}
client.RateLimitPolicies.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**resource:** `*management.RateLimitPolicyResourceEnum` — The API protected by the Rate Limit Policy.
    
</dd>
</dl>

<dl>
<dd>

**consumer:** `*management.RateLimitPolicyConsumerEnum` — The consumer to which the rate limit policy applies.
    
</dd>
</dl>

<dl>
<dd>

**consumerSelector:** `*string` — Identifier or category within the consumer to which the policy applies. Supported values: `client_id:<client_id>` to target a specific client by ID, `client_id:<cimd_uri>` to target a CIMD client by URI, `cimd_clients` to target all CIMD clients, `third_party_clients` to target all third-party clients, or `default` to apply the policy to any consumer identifier not otherwise explicitly targeted.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Cursor for pagination.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RateLimitPolicies.Create(request) -> *management.CreateRateLimitPolicyResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateRateLimitPolicyRequestContent{
    Resource: management.RateLimitPolicyResourceEnumOauthAuthenticationAPI,
    Consumer: management.RateLimitPolicyConsumerEnumClient,
    ConsumerSelector: "consumer_selector",
    Configuration: &management.RateLimitPolicyConfiguration{
        RateLimitPolicyConfigurationZero: &management.RateLimitPolicyConfigurationZero{
            Action: management.RateLimitPolicyConfigurationZeroActionAllow,
        },
    },
}
client.RateLimitPolicies.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**resource:** `management.RateLimitPolicyResourceEnum` 
    
</dd>
</dl>

<dl>
<dd>

**consumer:** `management.RateLimitPolicyConsumerEnum` 
    
</dd>
</dl>

<dl>
<dd>

**consumerSelector:** `string` — Identifier or category within the consumer to which the policy applies. Supported values: `client_id:<client_id>` to target a specific client by ID, `client_id:<cimd_uri>` to target a CIMD client by URI, `cimd_clients` to target all CIMD clients, `third_party_clients` to target all third-party clients, or `default` to apply the policy to any consumer identifier not otherwise explicitly targeted.
    
</dd>
</dl>

<dl>
<dd>

**configuration:** `*management.RateLimitPolicyConfiguration` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RateLimitPolicies.Get(ID) -> *management.GetRateLimitPolicyResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.RateLimitPolicies.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the Rate Limit Policy.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RateLimitPolicies.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.RateLimitPolicies.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the Rate Limit Policy.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RateLimitPolicies.Update(ID, request) -> *management.UpdateRateLimitPolicyResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.PatchRateLimitPolicyRequestContent{
    Configuration: &management.PatchRateLimitPolicyConfigurationRequestContent{
        PatchRateLimitPolicyConfigurationRequestContentZero: &management.PatchRateLimitPolicyConfigurationRequestContentZero{
            Action: management.PatchRateLimitPolicyConfigurationRequestContentZeroActionAllow,
        },
    },
}
client.RateLimitPolicies.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the Rate Limit Policy.
    
</dd>
</dl>

<dl>
<dd>

**configuration:** `*management.PatchRateLimitPolicyConfigurationRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## RefreshTokens
<details><summary><code>client.RefreshTokens.List() -> *management.GetRefreshTokensPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a paginated list of refresh tokens for a specific user, with optional filtering by client ID. Results are sorted by credential_id ascending.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetRefreshTokensRequestParameters{
    UserID: "user_id",
    ClientID: management.String(
        "client_id",
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.RefreshTokens.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — ID of the user whose refresh tokens to retrieve. Required.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — Filter results by client ID. Only valid when user_id is provided.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — An opaque cursor from which to start the selection (exclusive). Expires after 24 hours. Obtained from the next property of a previous response.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RefreshTokens.Revoke(request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revoke refresh tokens in bulk by ID list, user, user+client, or user+client+audience.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.RevokeRefreshTokensRequestContent{}
client.RefreshTokens.Revoke(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `[]string` — Array of refresh token IDs to revoke. Limited to 100 at a time.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — Revoke all refresh tokens for this user.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — Revoke refresh tokens for this client. Must be paired with `user_id`; optionally narrowed further with `audience`.
    
</dd>
</dl>

<dl>
<dd>

**audience:** `*string` — Resource server identifier (audience) to scope the revocation. Must be used with both `user_id` and `client_id`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RefreshTokens.Get(ID) -> *management.GetRefreshTokenResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve refresh token information.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.RefreshTokens.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID refresh token to retrieve
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RefreshTokens.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a refresh token by its ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.RefreshTokens.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the refresh token to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RefreshTokens.Update(ID, request) -> *management.UpdateRefreshTokenResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a refresh token by its ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateRefreshTokenRequestContent{}
client.RefreshTokens.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the refresh token to update.
    
</dd>
</dl>

<dl>
<dd>

**refreshTokenMetadata:** `*management.RefreshTokenMetadata` — Metadata associated with the refresh token. Pass null or {} to remove all metadata.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ResourceServers
<details><summary><code>client.ResourceServers.List() -> *management.ListResourceServerOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of all APIs associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListResourceServerRequestParameters{
    Identifiers: []*string{
        management.String(
            "identifiers",
        ),
    },
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.ResourceServers.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**identifiers:** `*string` — An optional filter on the resource server identifier. Must be URL encoded and may be specified multiple times (max 10).<br /><b>e.g.</b> <i>../resource-servers?identifiers=id1&identifiers=id2</i>
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResourceServers.Create(request) -> *management.CreateResourceServerResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new API associated with your tenant. Note that all new APIs must be registered with Auth0. For more information, read <a href="https://www.auth0.com/docs/get-started/apis"> APIs</a>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateResourceServerRequestContent{
    Identifier: "identifier",
}
client.ResourceServers.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `*string` — Friendly name for this resource server. Can not contain `<` or `>` characters.
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique identifier for the API used as the audience parameter on authorization calls. Can not be changed once set.
    
</dd>
</dl>

<dl>
<dd>

**scopes:** `[]*management.ResourceServerScope` — List of permissions (scopes) that this API uses.
    
</dd>
</dl>

<dl>
<dd>

**signingAlg:** `*management.SigningAlgorithmEnum` 
    
</dd>
</dl>

<dl>
<dd>

**signingSecret:** `*string` — Secret used to sign tokens when using symmetric algorithms (HS256).
    
</dd>
</dl>

<dl>
<dd>

**allowOfflineAccess:** `*bool` — Whether refresh tokens can be issued for this API (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**allowOnlineAccess:** `*bool` — Whether Online Refresh Tokens can be issued for this API (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**allowOnlineAccessWithEphemeralSessions:** `*bool` — Whether Online Refresh Tokens can be issued even when sessions are configured as ephemeral (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**tokenLifetime:** `*int` — Expiration value (in seconds) for access tokens issued for this API from the token endpoint.
    
</dd>
</dl>

<dl>
<dd>

**tokenLifetimeForAnonymousAccessTokens:** `*int` — Expiration value (in seconds) for anonymous-session access tokens issued for this API.
    
</dd>
</dl>

<dl>
<dd>

**tokenDialect:** `*management.ResourceServerTokenDialectSchemaEnum` 
    
</dd>
</dl>

<dl>
<dd>

**skipConsentForVerifiableFirstPartyClients:** `*bool` — Whether to skip user consent for applications flagged as first party (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**enforcePolicies:** `*bool` — Whether to enforce authorization policies (true) or to ignore them (false).
    
</dd>
</dl>

<dl>
<dd>

**accessToken:** `*management.ResourceServerAccessToken` 
    
</dd>
</dl>

<dl>
<dd>

**tokenEncryption:** `*management.ResourceServerTokenEncryption` 
    
</dd>
</dl>

<dl>
<dd>

**consentPolicy:** `*management.ResourceServerConsentPolicyEnum` 
    
</dd>
</dl>

<dl>
<dd>

**requireConsentNonRepudiation:** `*bool` — When true, the resource server requires every consent approval to be digitally signed, so the approver cannot later deny a consent they granted. When false, consent decisions do not need a signature. Defaults to false. A configured value is still returned even after the related entitlement is disabled.
    
</dd>
</dl>

<dl>
<dd>

**authorizationDetails:** `[]any` 
    
</dd>
</dl>

<dl>
<dd>

**proofOfPossession:** `*management.ResourceServerProofOfPossession` 
    
</dd>
</dl>

<dl>
<dd>

**subjectTypeAuthorization:** `*management.ResourceServerSubjectTypeAuthorization` 
    
</dd>
</dl>

<dl>
<dd>

**authorizationPolicy:** `*management.ResourceServerAuthorizationPolicy` 
    
</dd>
</dl>

<dl>
<dd>

**agentSubjectClaims:** `*management.ResourceServerAgentSubjectClaimsSchemaEnum` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*management.ResourceServerTypeEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResourceServers.Search() -> *management.SearchResourceServersResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Search resource servers using SCIM or Lucene filter syntax with low-latency, eventually consistent results. Use the parser parameter to specify "scim" or "lucene" syntax (default: "lucene"). This endpoint provides an alternative to the standard GET /resource-servers endpoint with better performance for complex queries.
Results may not reflect recent updates immediately.

The `signing_secret` field is not supported by this endpoint.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SearchResourceServersRequestParameters{
    Q: management.String(
        "q",
    ),
    Parser: management.SearchParserEnumSCIM.Ptr(),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Take: management.Int(
        1,
    ),
    From: management.String(
        "from",
    ),
    Sort: management.ResourceServerSortFieldEnumIdentifier.Ptr(),
}
client.ResourceServers.Search(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` — Filter expression in SCIM or Lucene syntax (depending on parser parameter). SCIM examples: `name eq "My API"`, `identifier sw "https://"`. SCIM operators: eq, ne, sw, ew, co, pr, gt, ge, lt, le, and, or. <br /><br /><b>Supported Fields</b>:<ul><li><i>id</i> - Filter by resource server ID</li><li><i>identifier</i> - Filter by resource server identifier</li><li><i>name</i> - Filter by resource server name</li><li><i>updated_at</i> - Filter by last update date</li></ul>Maximum 5 filter operations per query. Results are eventually consistent and may not reflect recent updates.
    
</dd>
</dl>

<dl>
<dd>

**parser:** `*management.SearchParserEnum` — Query parser to use for the filter expression. Use "scim" for SCIM filter syntax or "lucene" for Lucene query syntax (default).
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude in the response. Works with the include_fields parameter to control projection mode.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Controls field projection mode. Set to true to include only fields specified in the fields parameter. Set to false to exclude fields specified in the fields parameter. Defaults to true if not specified.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Maximum number of results to return per page (1-100). Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Cursor for the next page of results. Use the value from the next field in the previous response.
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*management.ResourceServerSortFieldEnum` — Field name to sort results by in ascending order only. Defaults to insertion order (oldest first) if not provided.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResourceServers.Get(ID) -> *management.GetResourceServerResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve <a href="https://auth0.com/docs/apis">API</a> details with the given ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetResourceServerRequestParameters{
    IncludeFields: management.Bool(
        true,
    ),
}
client.ResourceServers.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID or audience of the resource server to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResourceServers.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete an existing API by ID. For more information, read <a href="https://www.auth0.com/docs/get-started/apis/api-settings">API Settings</a>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ResourceServers.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID or the audience of the resource server to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ResourceServers.Update(ID, request) -> *management.UpdateResourceServerResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Change an existing API setting by resource server ID. For more information, read <a href="https://www.auth0.com/docs/get-started/apis/api-settings">API Settings</a>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateResourceServerRequestContent{}
client.ResourceServers.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID or audience of the resource server to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Friendly name for this resource server. Can not contain `<` or `>` characters.
    
</dd>
</dl>

<dl>
<dd>

**scopes:** `[]*management.ResourceServerScope` — List of permissions (scopes) that this API uses.
    
</dd>
</dl>

<dl>
<dd>

**signingAlg:** `*management.SigningAlgorithmEnum` 
    
</dd>
</dl>

<dl>
<dd>

**signingSecret:** `*string` — Secret used to sign tokens when using symmetric algorithms (HS256).
    
</dd>
</dl>

<dl>
<dd>

**skipConsentForVerifiableFirstPartyClients:** `*bool` — Whether to skip user consent for applications flagged as first party (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**allowOfflineAccess:** `*bool` — Whether refresh tokens can be issued for this API (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**allowOnlineAccess:** `*bool` — Whether Online Refresh Tokens can be issued for this API (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**allowOnlineAccessWithEphemeralSessions:** `*bool` — Whether Online Refresh Tokens can be issued even when sessions are configured as ephemeral (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**tokenLifetime:** `*int` — Expiration value (in seconds) for access tokens issued for this API from the token endpoint.
    
</dd>
</dl>

<dl>
<dd>

**tokenLifetimeForAnonymousAccessTokens:** `*int` — Expiration value (in seconds) for anonymous-session access tokens issued for this API.
    
</dd>
</dl>

<dl>
<dd>

**tokenDialect:** `*management.ResourceServerTokenDialectSchemaEnum` 
    
</dd>
</dl>

<dl>
<dd>

**enforcePolicies:** `*bool` — Whether authorization policies are enforced (true) or not enforced (false).
    
</dd>
</dl>

<dl>
<dd>

**accessToken:** `*management.ResourceServerAccessToken` 
    
</dd>
</dl>

<dl>
<dd>

**tokenEncryption:** `*management.ResourceServerTokenEncryption` 
    
</dd>
</dl>

<dl>
<dd>

**consentPolicy:** `*management.ResourceServerConsentPolicyEnum` 
    
</dd>
</dl>

<dl>
<dd>

**requireConsentNonRepudiation:** `*bool` — When true, the resource server requires every consent approval to be digitally signed, so the approver cannot later deny a consent they granted. When false, consent decisions do not need a signature. Defaults to false. A configured value is still returned even after the related entitlement is disabled.
    
</dd>
</dl>

<dl>
<dd>

**authorizationDetails:** `[]any` 
    
</dd>
</dl>

<dl>
<dd>

**proofOfPossession:** `*management.ResourceServerProofOfPossession` 
    
</dd>
</dl>

<dl>
<dd>

**subjectTypeAuthorization:** `*management.ResourceServerSubjectTypeAuthorization` 
    
</dd>
</dl>

<dl>
<dd>

**authorizationPolicy:** `*management.ResourceServerAuthorizationPolicy` 
    
</dd>
</dl>

<dl>
<dd>

**agentSubjectClaims:** `*management.ResourceServerAgentSubjectClaimsSchemaEnum` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*management.ResourceServerTypeEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Roles
<details><summary><code>client.Roles.List() -> *management.ListRolesOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of roles. Includes roles created in your tenant and, when `owner_id=auth0` is supplied, Auth0-managed System Roles.

**Note**: The returned list does not include standard roles available for tenant members, such as Admin or Support Access.

**Note**: When `include_totals=true`, the response may include a `total_is_capped` boolean. When `true`, `total` is a lower bound and the actual number of roles may be greater.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListRolesRequestParameters{
    PerPage: management.Int(
        1,
    ),
    Page: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    NameFilter: management.String(
        "name_filter",
    ),
    Type: management.RoleTypeEnumTenant.Ptr(),
    OwnerID: management.String(
        "owner_id",
    ),
}
client.Roles.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**nameFilter:** `*string` — Optional filter on name (case-insensitive).
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*management.RoleTypeEnum` — Optional filter on the type of the role
    
</dd>
</dl>

<dl>
<dd>

**ownerID:** `*management.RoleOwnerIDFilter` — Filter organization-level roles by owner ID. Use an organization ID to filter that organization's roles, or "auth0" to retrieve Auth0-managed System Roles. Required when type is "organization".
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Create(request) -> *management.CreateRoleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a user role for [Role-Based Access Control](https://auth0.com/docs/manage-users/access-control/rbac).

**Note**: New roles are not associated with any permissions by default. To assign existing permissions to your role, review Associate Permissions with a Role. To create new permissions, review Add API Permissions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateRoleRequestContent{
    Name: "name",
}
client.Roles.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — Name of the role.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — Description of the role.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*management.RoleTypeEnum` — The type of the role. Defaults to tenant.
    
</dd>
</dl>

<dl>
<dd>

**ownerID:** `*string` — The ID of the organization that owns this role. Required when type is "organization".
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Get(ID) -> *management.GetRoleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a specific [user role](https://auth0.com/docs/manage-users/access-control/rbac) specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Roles.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the role to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a specific [user role](https://auth0.com/docs/manage-users/access-control/rbac) from your tenant. Once deleted, it is removed from any user who was previously assigned that role. This action cannot be undone.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Roles.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the role to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Update(ID, request) -> *management.UpdateRoleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify the details of a specific [user role](https://auth0.com/docs/manage-users/access-control/rbac) specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateRoleRequestContent{}
client.Roles.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the role to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Name of this role.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — Description of this role.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Rules
<details><summary><code>client.Rules.List() -> *management.ListRulesOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a filtered list of [rules](https://auth0.com/docs/rules). Accepts a list of fields to include or exclude.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListRulesRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Enabled: management.Bool(
        true,
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Rules.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Optional filter on whether a rule is enabled (true) or disabled (false).
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Rules.Create(request) -> *management.CreateRuleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a [new rule](https://auth0.com/docs/rules#create-a-new-rule-using-the-management-api).

Note: Changing a rule's stage of execution from the default `login_success` can change the rule's function signature to have user omitted.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateRuleRequestContent{
    Name: "name",
    Script: "script",
}
client.Rules.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — Name of this rule.
    
</dd>
</dl>

<dl>
<dd>

**script:** `string` — Code to be executed when this rule runs.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*float64` — Order that this rule should execute in relative to other rules. Lower-valued rules execute first.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether the rule is enabled (true), or disabled (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Rules.Get(ID) -> *management.GetRuleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve [rule](https://auth0.com/docs/rules) details. Accepts a list of fields to include or exclude in the result.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetRuleRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Rules.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the rule to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Rules.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a rule.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Rules.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the rule to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Rules.Update(ID, request) -> *management.UpdateRuleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update an existing rule.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateRuleRequestContent{}
client.Rules.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the rule to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**script:** `*string` — Code to be executed when this rule runs.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Name of this rule.
    
</dd>
</dl>

<dl>
<dd>

**order:** `*float64` — Order that this rule should execute in relative to other rules. Lower-valued rules execute first.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether the rule is enabled (true), or disabled (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## RulesConfigs
<details><summary><code>client.RulesConfigs.List() -> []*management.RulesConfig</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve rules config variable keys.

    Note: For security, config variable values cannot be retrieved outside rule execution.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.RulesConfigs.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RulesConfigs.Set(Key, request) -> *management.SetRulesConfigResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sets a rules config variable.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetRulesConfigRequestContent{
    Value: "value",
}
client.RulesConfigs.Set(
    context.TODO(),
    "key",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**key:** `string` — Key of the rules config variable to set (max length: 127 characters).
    
</dd>
</dl>

<dl>
<dd>

**value:** `string` — Value for a rules config variable.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RulesConfigs.Delete(Key) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a rules config variable identified by its key.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.RulesConfigs.Delete(
    context.TODO(),
    "key",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**key:** `string` — Key of the rules config variable to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## SelfServiceProfiles
<details><summary><code>client.SelfServiceProfiles.List() -> *management.ListSelfServiceProfilesPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves self-service profiles.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListSelfServiceProfilesRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.SelfServiceProfiles.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SelfServiceProfiles.Create(request) -> *management.CreateSelfServiceProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a self-service profile.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateSelfServiceProfileRequestContent{
    Name: "name",
}
client.SelfServiceProfiles.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — The name of the self-service Profile.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — The description of the self-service Profile.
    
</dd>
</dl>

<dl>
<dd>

**branding:** `*management.SelfServiceProfileBrandingProperties` 
    
</dd>
</dl>

<dl>
<dd>

**allowedStrategies:** `[]management.SelfServiceProfileAllowedStrategyEnum` — List of IdP strategies that will be shown to users during the Self-Service Enterprise Configuration flow. Possible values: [`oidc`, `samlp`, `waad`, `google-apps`, `adfs`, `okta`, `auth0-samlp`, `okta-samlp`, `keycloak-samlp`, `pingfederate`]
    
</dd>
</dl>

<dl>
<dd>

**userAttributes:** `[]*management.SelfServiceProfileUserAttribute` — List of attributes to be mapped that will be shown to the user during the Self-Service Enterprise Configuration flow.
    
</dd>
</dl>

<dl>
<dd>

**userAttributeProfileID:** `*string` — ID of the user-attribute-profile to associate with this self-service profile.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SelfServiceProfiles.Get(ID) -> *management.GetSelfServiceProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a self-service profile by Id.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.SelfServiceProfiles.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the self-service profile to retrieve
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SelfServiceProfiles.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a self-service profile by Id.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.SelfServiceProfiles.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the self-service profile to delete
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SelfServiceProfiles.Update(ID, request) -> *management.UpdateSelfServiceProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a self-service profile.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateSelfServiceProfileRequestContent{}
client.SelfServiceProfiles.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the self-service profile to update
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The name of the self-service Profile.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*management.SelfServiceProfileDescription` 
    
</dd>
</dl>

<dl>
<dd>

**branding:** `*management.SelfServiceProfileBranding` 
    
</dd>
</dl>

<dl>
<dd>

**allowedStrategies:** `[]management.SelfServiceProfileAllowedStrategyEnum` — List of IdP strategies that will be shown to users during the Self-Service Enterprise Configuration flow. Possible values: [`oidc`, `samlp`, `waad`, `google-apps`, `adfs`, `okta`, `auth0-samlp`, `okta-samlp`, `keycloak-samlp`, `pingfederate`]
    
</dd>
</dl>

<dl>
<dd>

**userAttributes:** `*management.SelfServiceProfileUserAttributes` 
    
</dd>
</dl>

<dl>
<dd>

**userAttributeProfileID:** `*string` — ID of the user-attribute-profile to associate with this self-service profile.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Sessions
<details><summary><code>client.Sessions.Get(ID) -> *management.GetSessionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve session information.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Sessions.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of session to retrieve
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sessions.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a session by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Sessions.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the session to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sessions.Update(ID, request) -> *management.UpdateSessionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update session information.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateSessionRequestContent{}
client.Sessions.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the session to update.
    
</dd>
</dl>

<dl>
<dd>

**sessionMetadata:** `*management.SessionMetadata` — Metadata associated with the session. Pass null or {} to remove all session_metadata.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sessions.Revoke(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revokes a session by ID and all associated refresh tokens.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Sessions.Revoke(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the session to revoke.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Stats
<details><summary><code>client.Stats.GetActiveUsersCount() -> management.GetActiveUsersCountStatsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the number of active users that logged in during the last 30 days.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Stats.GetActiveUsersCount(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Stats.GetDaily() -> []*management.DailyStats</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the number of logins, signups and breached-password detections (subscription required) that occurred each day within a specified date range.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetDailyStatsRequestParameters{
    From: management.String(
        "from",
    ),
    To: management.String(
        "to",
    ),
}
client.Stats.GetDaily(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional first day of the date range (inclusive) in YYYYMMDD format.
    
</dd>
</dl>

<dl>
<dd>

**to:** `*string` — Optional last day of the date range (inclusive) in YYYYMMDD format.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## SupplementalSignals
<details><summary><code>client.SupplementalSignals.Get() -> *management.GetSupplementalSignalsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get the supplemental signals configuration for a tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.SupplementalSignals.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SupplementalSignals.Patch(request) -> *management.PatchSupplementalSignalsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the supplemental signals configuration for a tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateSupplementalSignalsRequestContent{
    AkamaiEnabled: true,
}
client.SupplementalSignals.Patch(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**akamaiEnabled:** `bool` — Indicates if incoming Akamai Headers should be processed
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Tickets
<details><summary><code>client.Tickets.VerifyEmail(request) -> *management.VerifyEmailTicketResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create an email verification ticket for a given user. An email verification ticket is a generated URL that the user can consume to verify their email address.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.VerifyEmailTicketRequestContent{
    UserID: "user_id",
}
client.Tickets.VerifyEmail(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**resultURL:** `*string` — URL the user will be redirected to in the classic Universal Login experience once the ticket is used. Cannot be specified when using client_id or organization_id.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — user_id of for whom the ticket should be created.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — ID of the client (application). If provided for tenants using the New Universal Login experience, the email template and UI displays application details, and the user is prompted to redirect to the application's <a target='' href='https://auth0.com/docs/authenticate/login/auth0-universal-login/configure-default-login-routes#completing-the-password-reset-flow'>default login route</a> after the ticket is used. client_id is required to use the <a target='' href='https://auth0.com/docs/customize/actions/flows-and-triggers/post-change-password-flow'>Password Reset Post Challenge</a> trigger.
    
</dd>
</dl>

<dl>
<dd>

**organizationID:** `*string` — (Optional) Organization ID – the ID of the Organization. If provided, organization parameters will be made available to the email template and organization branding will be applied to the prompt. In addition, the redirect link in the prompt will include organization_id and organization_name query string parameters.
    
</dd>
</dl>

<dl>
<dd>

**ttlSec:** `*int` — Number of seconds for which the ticket is valid before expiration. If unspecified or set to 0, this value defaults to 432000 seconds (5 days).
    
</dd>
</dl>

<dl>
<dd>

**includeEmailInRedirect:** `*bool` — Whether to include the email address as part of the returnUrl in the reset_email (true), or not (false).
    
</dd>
</dl>

<dl>
<dd>

**identity:** `*management.Identity` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tickets.ChangePassword(request) -> *management.ChangePasswordTicketResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a password change ticket for a given user. A password change ticket is a generated URL that the user can consume to start a reset password flow.

Note: This endpoint does not verify the given user’s identity. If you call this endpoint within your application, you must design your application to verify the user’s identity.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ChangePasswordTicketRequestContent{}
client.Tickets.ChangePassword(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**resultURL:** `*string` — URL the user will be redirected to in the classic Universal Login experience once the ticket is used. Cannot be specified when using organization_id. May be specified together with client_id when the tenant has a custom password reset page enabled and a password-reset-post-challenge Action bound.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — user_id of for whom the ticket should be created.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — ID of the client (application). If provided for tenants using the New Universal Login experience, the email template and UI displays application details, and the user is prompted to redirect to the application's <a target='' href='https://auth0.com/docs/authenticate/login/auth0-universal-login/configure-default-login-routes#completing-the-password-reset-flow'>default login route</a> after the ticket is used. client_id is required to use the <a target='' href='https://auth0.com/docs/customize/actions/flows-and-triggers/post-change-password-flow'>Password Reset Post Challenge</a> trigger.
    
</dd>
</dl>

<dl>
<dd>

**organizationID:** `*string` — (Optional) Organization ID – the ID of the Organization. If provided, organization parameters will be made available to the email template and organization branding will be applied to the prompt. In addition, the redirect link in the prompt will include organization_id and organization_name query string parameters.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `*string` — ID of the connection. If provided, allows the user to be specified using email instead of user_id. If you set this value, you must also send the email parameter. You cannot send user_id when specifying a connection_id.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — Email address of the user for whom the tickets should be created. Requires the connection_id parameter. Cannot be specified when using user_id.
    
</dd>
</dl>

<dl>
<dd>

**ttlSec:** `*int` — Number of seconds for which the ticket is valid before expiration. If unspecified or set to 0, this value defaults to 432000 seconds (5 days).
    
</dd>
</dl>

<dl>
<dd>

**markEmailAsVerified:** `*bool` — Whether to set the email_verified attribute to true (true) or whether it should not be updated (false).
    
</dd>
</dl>

<dl>
<dd>

**includeEmailInRedirect:** `*bool` — Whether to include the email address as part of the returnUrl in the reset_email (true), or not (false).
    
</dd>
</dl>

<dl>
<dd>

**identity:** `*management.ChangePasswordTicketIdentity` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## TokenExchangeProfiles
<details><summary><code>client.TokenExchangeProfiles.List() -> *management.ListTokenExchangeProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of all Token Exchange Profiles available in your tenant.

By using this feature, you agree to the applicable Free Trial terms in [Okta’s Master Subscription Agreement](https://www.okta.com/legal/). It is your responsibility to securely validate the user’s subject_token. See [User Guide](https://auth0.com/docs/authenticate/custom-token-exchange) for more details.

This endpoint supports Checkpoint pagination. To search by checkpoint, use the following parameters:

- `from`: Optional id from which to start selection.
- `take`: The total amount of entries to retrieve when using the from parameter. Defaults to 50.

**Note**: The first time you call this endpoint using checkpoint pagination, omit the `from` parameter. If there are more results, a `next` value is included in the response. You can use this for subsequent API calls. When `next` is no longer included in the response, no pages are remaining.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.TokenExchangeProfilesListRequest{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.TokenExchangeProfiles.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.TokenExchangeProfiles.Create(request) -> *management.CreateTokenExchangeProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new Token Exchange Profile within your tenant.

By using this feature, you agree to the applicable Free Trial terms in [Okta’s Master Subscription Agreement](https://www.okta.com/legal/). It is your responsibility to securely validate the user’s subject_token. See [User Guide](https://auth0.com/docs/authenticate/custom-token-exchange) for more details.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateTokenExchangeProfileRequestContent{
    Name: "name",
    SubjectTokenType: "subject_token_type",
    ActionID: "action_id",
    Type: management.TokenExchangeProfileTypeEnumCustomAuthentication,
}
client.TokenExchangeProfiles.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — Friendly name of this profile.
    
</dd>
</dl>

<dl>
<dd>

**subjectTokenType:** `string` — Subject token type for this profile. When receiving a token exchange request on the Authentication API, the corresponding token exchange profile with a matching subject_token_type will be executed. This must be a URI.
    
</dd>
</dl>

<dl>
<dd>

**actionID:** `string` — The ID of the Custom Token Exchange action to execute for this profile, in order to validate the subject_token. The action must use the custom-token-exchange trigger.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `management.TokenExchangeProfileTypeEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.TokenExchangeProfiles.Get(ID) -> *management.GetTokenExchangeProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single Token Exchange Profile specified by ID.

By using this feature, you agree to the applicable Free Trial terms in [Okta’s Master Subscription Agreement](https://www.okta.com/legal/). It is your responsibility to securely validate the user’s subject_token. See [User Guide](https://auth0.com/docs/authenticate/custom-token-exchange) for more details.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.TokenExchangeProfiles.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the Token Exchange Profile to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.TokenExchangeProfiles.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a Token Exchange Profile within your tenant.

By using this feature, you agree to the applicable Free Trial terms in [Okta's Master Subscription Agreement](https://www.okta.com/legal/). It is your responsibility to securely validate the user's subject_token. See [User Guide](https://auth0.com/docs/authenticate/custom-token-exchange) for more details.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.TokenExchangeProfiles.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the Token Exchange Profile to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.TokenExchangeProfiles.Update(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a Token Exchange Profile within your tenant.

By using this feature, you agree to the applicable Free Trial terms in [Okta's Master Subscription Agreement](https://www.okta.com/legal/). It is your responsibility to securely validate the user's subject_token. See [User Guide](https://auth0.com/docs/authenticate/custom-token-exchange) for more details.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateTokenExchangeProfileRequestContent{}
client.TokenExchangeProfiles.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the Token Exchange Profile to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Friendly name of this profile.
    
</dd>
</dl>

<dl>
<dd>

**subjectTokenType:** `*string` — Subject token type for this profile. When receiving a token exchange request on the Authentication API, the corresponding token exchange profile with a matching subject_token_type will be executed. This must be a URI.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## UserAttributeProfiles
<details><summary><code>client.UserAttributeProfiles.List() -> *management.ListUserAttributeProfilesPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of User Attribute Profiles. This endpoint supports Checkpoint pagination.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserAttributeProfileRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.UserAttributeProfiles.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 5.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserAttributeProfiles.Create(request) -> *management.CreateUserAttributeProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a User Attribute Profile.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateUserAttributeProfileRequestContent{
    Name: "name",
    UserAttributes: map[string]*management.UserAttributeProfileUserAttributeAdditionalProperties{
        "key": &management.UserAttributeProfileUserAttributeAdditionalProperties{
            Description: "description",
            Label: "label",
            ProfileRequired: true,
            Auth0Mapping: "auth0_mapping",
        },
    },
}
client.UserAttributeProfiles.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `management.UserAttributeProfileName` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*management.UserAttributeProfileUserID` 
    
</dd>
</dl>

<dl>
<dd>

**userAttributes:** `management.UserAttributeProfileUserAttributes` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserAttributeProfiles.ListTemplates() -> *management.ListUserAttributeProfileTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of User Attribute Profile Templates.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.UserAttributeProfiles.ListTemplates(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserAttributeProfiles.GetTemplate(ID) -> *management.GetUserAttributeProfileTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a User Attribute Profile Template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.UserAttributeProfiles.GetTemplate(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user-attribute-profile-template to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserAttributeProfiles.Get(ID) -> *management.GetUserAttributeProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single User Attribute Profile specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.UserAttributeProfiles.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user-attribute-profile to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserAttributeProfiles.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a single User Attribute Profile specified by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.UserAttributeProfiles.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user-attribute-profile to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserAttributeProfiles.Update(ID, request) -> *management.UpdateUserAttributeProfileResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the details of a specific User attribute profile, such as name, user_id and user_attributes.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateUserAttributeProfileRequestContent{}
client.UserAttributeProfiles.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user attribute profile to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*management.UserAttributeProfileName` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*management.UserAttributeProfilePatchUserID` 
    
</dd>
</dl>

<dl>
<dd>

**userAttributes:** `*management.UserAttributeProfileUserAttributes` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## UserBlocks
<details><summary><code>client.UserBlocks.ListByIdentifier() -> *management.ListUserBlocksByIdentifierResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of all [Brute-force Protection](https://auth0.com/docs/secure/attack-protection/brute-force-protection) blocks for a user with the given identifier (username, phone number, or email).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserBlocksByIdentifierRequestParameters{
    Identifier: "identifier",
    ConsiderBruteForceEnablement: management.Bool(
        true,
    ),
}
client.UserBlocks.ListByIdentifier(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**identifier:** `string` — Should be any of a username, phone number, or email.
    
</dd>
</dl>

<dl>
<dd>

**considerBruteForceEnablement:** `*bool` 


          If true, returns only blocks that are currently enforced (e.g. subject to protection status, IP allowlist, etc.).
          If false or omitted, returns all blocks regardless of enforcement state.
        
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserBlocks.DeleteByIdentifier() -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove all [Brute-force Protection](https://auth0.com/docs/secure/attack-protection/brute-force-protection) blocks for the user with the given identifier (username, phone number, or email).

Note: This endpoint does not unblock users that were [blocked by a tenant administrator](https://auth0.com/docs/user-profile#block-and-unblock-a-user).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteUserBlocksByIdentifierRequestParameters{
    Identifier: "identifier",
}
client.UserBlocks.DeleteByIdentifier(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**identifier:** `string` — Should be any of a username, phone number, or email.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserBlocks.List(ID) -> *management.ListUserBlocksResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of all [Brute-force Protection](https://auth0.com/docs/secure/attack-protection/brute-force-protection) blocks for the user with the given ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserBlocksRequestParameters{
    ConsiderBruteForceEnablement: management.Bool(
        true,
    ),
}
client.UserBlocks.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — user_id of the user blocks to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**considerBruteForceEnablement:** `*bool` 


          If true, returns only blocks that are currently enforced (e.g. subject to protection status, IP allowlist, etc.).
          If false or omitted, returns all blocks regardless of enforcement state.
        
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.UserBlocks.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove all [Brute-force Protection](https://auth0.com/docs/secure/attack-protection/brute-force-protection) blocks for the user with the given ID.

Note: This endpoint does not unblock users that were [blocked by a tenant administrator](https://auth0.com/docs/user-profile#block-and-unblock-a-user).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.UserBlocks.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The user_id of the user to update.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users
<details><summary><code>client.Users.List() -> *management.ListUsersOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

This endpoint retrieves details of users. It's best suited to interactive, best-effort search and lookups where slightly stale results are acceptable. With it, you can:

- Specify search criteria for users
- Sort the users to be returned
- Select the fields to be returned
- Specify the number of users to retrieve per page and the page index

This endpoint is **not suited for use in critical paths**. It is eventually consistent and runs under a short (~2 second) query time limit, so results can be stale and heavy queries can return a 503.

- Do not use this endpoint for authentication, account linking, or logic inside login-flow Actions. Instead, [look users up directly by ID or email](https://auth0.com/docs/manage-users/user-search/get-users-by-id-or-email#management-api) to get their current state.
- Do not use this endpoint to keep an external system in sync with user data. Instead, subscribe to [Event Streams](https://auth0.com/docs/customize/events/sync-data-across-systems) to receive every change as it happens.
- Do not use this endpoint to enumerate or export your entire user base. Instead, run a [bulk user export](https://auth0.com/docs/manage-users/user-migration/bulk-user-exports) to retrieve the full set.

Use the `q` query parameter to match users with [query string syntax](https://auth0.com/docs/manage-users/user-search/user-search-query-syntax). For full instructions and guidance, see [How to List and Search Users](https://auth0.com/docs/manage-users/user-search/list-and-search-users).

For efficient queries, prefer indexed top-level fields and exact matches. Certain kinds of queries can be slow and may time out, such as filtering on freeform or multi-value fields (like user-defined attributes in `app_metadata` or `user_metadata`) or using leading wildcards.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUsersRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Sort: management.String(
        "sort",
    ),
    Connection: management.String(
        "connection",
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Q: management.String(
        "q",
    ),
    SearchEngine: management.SearchEngineVersionsEnumV1.Ptr(),
    PrimaryOrder: management.Bool(
        true,
    ),
}
client.Users.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Field to sort by. Use <code>field:order</code> where order is <code>1</code> for ascending and <code>-1</code> for descending. e.g. <code>created_at:1</code>
    
</dd>
</dl>

<dl>
<dd>

**connection:** `*string` — Connection filter. Only applies when using <code>search_engine=v1</code>. To filter by connection with <code>search_engine=v2|v3</code>, use <code>q=identities.connection:"connection_name"</code>
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Query in <a target='_new' href ='https://lucene.apache.org/core/2_9_4/queryparsersyntax.html'>Lucene query string syntax</a>. Some query types cannot be used on metadata fields, for details see <a href='https://auth0.com/docs/users/search/v3/query-syntax#searchable-fields'>Searchable Fields</a>.
    
</dd>
</dl>

<dl>
<dd>

**searchEngine:** `*management.SearchEngineVersionsEnum` — The version of the search engine
    
</dd>
</dl>

<dl>
<dd>

**primaryOrder:** `*bool` — If true (default), results are returned in a deterministic order. If false, results may be returned in a non-deterministic order, which can enhance performance for complex queries targeting a small number of users. Set to false only when consistent ordering and pagination is not required.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Create(request) -> *management.CreateUserResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new user for a given [database](https://auth0.com/docs/connections/database) or [passwordless](https://auth0.com/docs/connections/passwordless) connection.

Note: `connection` is required but other parameters such as `email` and `password` are dependent upon the type of connection.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateUserRequestContent{
    Connection: "connection",
}
client.Users.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**email:** `*string` — The user's email.
    
</dd>
</dl>

<dl>
<dd>

**phoneNumber:** `*string` — The user's phone number (following the E.164 recommendation).
    
</dd>
</dl>

<dl>
<dd>

**userMetadata:** `*management.UserMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**blocked:** `*bool` — Whether this user was blocked by an administrator (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**emailVerified:** `*bool` — Whether this email address is verified (true) or unverified (false). User will receive a verification email after creation if `email_verified` is false or not specified
    
</dd>
</dl>

<dl>
<dd>

**phoneVerified:** `*bool` — Whether this phone number has been verified (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**appMetadata:** `*management.AppMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**givenName:** `*string` — The user's given name(s).
    
</dd>
</dl>

<dl>
<dd>

**familyName:** `*string` — The user's family name(s).
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The user's full name.
    
</dd>
</dl>

<dl>
<dd>

**nickname:** `*string` — The user's nickname.
    
</dd>
</dl>

<dl>
<dd>

**picture:** `*string` — A URI pointing to the user's picture.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The external user's id provided by the identity provider.
    
</dd>
</dl>

<dl>
<dd>

**connection:** `string` — Name of the connection this user should be created in.
    
</dd>
</dl>

<dl>
<dd>

**password:** `*string` — Initial password for this user. Only valid for auth0 connection strategy.
    
</dd>
</dl>

<dl>
<dd>

**verifyEmail:** `*bool` — Whether the user will receive a verification email after creation (true) or no email (false). Overrides behavior of `email_verified` parameter.
    
</dd>
</dl>

<dl>
<dd>

**username:** `*string` — The user's username. Only valid if the connection requires a username.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.ListUsersByEmail() -> []*management.UserResponseSchema</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Find users by email. If Auth0 is the identity provider (idP), the email address associated with a user is saved in lower case, regardless of how you initially provided it. 

For example, if you register a user as JohnSmith@example.com, Auth0 saves the user's email as johnsmith@example.com. 

Therefore, when using this endpoint, make sure that you are searching for users via email addresses using the correct case.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUsersByEmailRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Email: "email",
}
client.Users.ListUsersByEmail(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false). Defaults to true.
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` — Email address to search for (case-sensitive).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Get(ID) -> *management.GetUserResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve user details. A list of fields to include or exclude may also be specified. For more information, see [Retrieve Users with the Get Users Endpoint](https://auth0.com/docs/manage-users/user-search/retrieve-users-with-get-users-endpoint).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetUserRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Users.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a user by user ID. This action cannot be undone. For Auth0 Dashboard instructions, see [Delete Users](https://auth0.com/docs/manage-users/user-accounts/delete-users).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Update(ID, request) -> *management.UpdateUserResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a user.

These are the attributes that can be updated at the root level:

- app_metadata
- blocked
- email
- email_verified
- family_name
- given_name
- name
- nickname
- password
- phone_number
- phone_verified
- picture
- username
- user_metadata
- verify_email

Some considerations:

- The properties of the new object will replace the old ones.
- The metadata fields are an exception to this rule (`user_metadata` and `app_metadata`). These properties are merged instead of being replaced but be careful, the merge only occurs on the first level.
- If you are updating `email`, `email_verified`, `phone_number`, `phone_verified`, `username` or `password` of a secondary identity, you need to specify the `connection` property too.
- If you are updating `email` or `phone_number` you can specify, optionally, the `client_id` property.
- Updating `email_verified` is not supported for enterprise and passwordless sms connections.
- Updating the `blocked` to `false` does not affect the user's blocked state from an excessive amount of incorrectly provided credentials. Use the "Unblock a user" endpoint from the "User Blocks" API to change the user's state.
- Supported attributes can be unset by supplying `null` as the value.

**Updating a field (non-metadata property)**

To mark the email address of a user as verified, the body to send should be:

```json
{ "email_verified": true }
```

**Updating a user metadata root property**

Let's assume that our test user has the following `user_metadata`:

```json
{ "user_metadata" : { "profileCode": 1479 } }
```

To add the field `addresses` the body to send should be:

```json
{ "user_metadata" : { "addresses": {"work_address": "100 Industrial Way"} }}
```

The modified object ends up with the following `user_metadata` property:

```json
{
  "user_metadata": {
    "profileCode": 1479,
    "addresses": { "work_address": "100 Industrial Way" }
  }
}
```

**Updating an inner user metadata property**

If there's existing user metadata to which we want to add  `"home_address": "742 Evergreen Terrace"` (using the `addresses` property) we should send the whole `addresses` object. Since this is a first-level object, the object will be merged in, but its own properties will not be. The body to send should be:

```json
{
  "user_metadata": {
    "addresses": {
      "work_address": "100 Industrial Way",
      "home_address": "742 Evergreen Terrace"
    }
  }
}
```

The modified object ends up with the following `user_metadata` property:

```json
{
  "user_metadata": {
    "profileCode": 1479,
    "addresses": {
      "work_address": "100 Industrial Way",
      "home_address": "742 Evergreen Terrace"
    }
  }
}
```
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateUserRequestContent{}
client.Users.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to update.
    
</dd>
</dl>

<dl>
<dd>

**blocked:** `*bool` — Whether this user was blocked by an administrator (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**emailVerified:** `*bool` — Whether this email address is verified (true) or unverified (false). If set to false the user will not receive a verification email unless `verify_email` is set to true.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — Email address of this user.
    
</dd>
</dl>

<dl>
<dd>

**phoneNumber:** `*string` — The user's phone number (following the E.164 recommendation).
    
</dd>
</dl>

<dl>
<dd>

**phoneVerified:** `*bool` — Whether this phone number has been verified (true) or not (false).
    
</dd>
</dl>

<dl>
<dd>

**userMetadata:** `*management.UserMetadata` — User metadata to which this user has read/write access.
    
</dd>
</dl>

<dl>
<dd>

**appMetadata:** `*management.AppMetadata` — User metadata to which this user has read-only access.
    
</dd>
</dl>

<dl>
<dd>

**givenName:** `*string` — Given name/first name/forename of this user.
    
</dd>
</dl>

<dl>
<dd>

**familyName:** `*string` — Family name/last name/surname of this user.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Name of this user.
    
</dd>
</dl>

<dl>
<dd>

**nickname:** `*string` — Preferred nickname or alias of this user.
    
</dd>
</dl>

<dl>
<dd>

**picture:** `*string` — URL to picture, photo, or avatar of this user.
    
</dd>
</dl>

<dl>
<dd>

**verifyEmail:** `*bool` — Whether this user will receive a verification email after creation (true) or no email (false). Overrides behavior of `email_verified` parameter.
    
</dd>
</dl>

<dl>
<dd>

**verifyPhoneNumber:** `*bool` — Whether this user will receive a text after changing the phone number (true) or no text (false). Only valid when changing phone number for SMS connections.
    
</dd>
</dl>

<dl>
<dd>

**password:** `*string` — New password for this user. Only valid for database connections.
    
</dd>
</dl>

<dl>
<dd>

**connection:** `*string` — Name of the connection to target for this user update.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — Auth0 client ID. Only valid when updating email address.
    
</dd>
</dl>

<dl>
<dd>

**username:** `*string` — The user's username. Only valid if the connection requires a username.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.ListConsentSigningKeys(ID) -> *management.ListUserConsentSigningKeysResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all consent signing keys registered for a user. Returns an empty `keys` array when the user has no keys registered.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.ListConsentSigningKeys(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.GetConsentSigningKey(ID, Kid) -> *management.ConsentSigningKey</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a single consent signing key for a user by its key identifier (kid). Returns 404 if the key does not exist.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.GetConsentSigningKey(
    context.TODO(),
    "id",
    "kid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user.
    
</dd>
</dl>

<dl>
<dd>

**kid:** `string` — The key identifier of the consent signing key.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.DeleteConsentSigningKey(ID, Kid) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove a single consent signing key for a user by its key identifier (kid). The operation is idempotent and returns 204 whether or not the key existed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.DeleteConsentSigningKey(
    context.TODO(),
    "id",
    "kid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user.
    
</dd>
</dl>

<dl>
<dd>

**kid:** `string` — The key identifier of the consent signing key.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.RegenerateRecoveryCode(ID) -> *management.RegenerateUsersRecoveryCodeResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove an existing multi-factor authentication (MFA) [recovery code](https://auth0.com/docs/secure/multi-factor-authentication/reset-user-mfa) and generate a new one. If a user cannot access the original device or account used for MFA enrollment, they can use a recovery code to authenticate.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.RegenerateRecoveryCode(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to regenerate a multi-factor authentication recovery code for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.RevokeAccess(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revokes selected resources related to a user (sessions, refresh tokens, ...).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.RevokeUserAccessRequestContent{}
client.Users.RevokeAccess(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user.
    
</dd>
</dl>

<dl>
<dd>

**sessionID:** `*string` — ID of the session to revoke.
    
</dd>
</dl>

<dl>
<dd>

**preserveRefreshTokens:** `*bool` — Whether to preserve the refresh tokens associated with the session.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## WorkloadIdentityIssuers
<details><summary><code>client.WorkloadIdentityIssuers.List() -> *management.ListWorkloadIdentityIssuersPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List the tenant's workload identity issuers, newest first by <code>created_at</code>. Uses checkpoint pagination: pass the <code>next</code> cursor from a previous response as the <code>from</code> query parameter to retrieve the following page.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListWorkloadIdentityIssuersRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.WorkloadIdentityIssuers.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50; values that are not a positive integer fall back to 50 and values above 100 are capped at 100.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WorkloadIdentityIssuers.Create(request) -> *management.WorkloadIdentityIssuer</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a workload identity issuer for the tenant. A tenant may hold at most 10 issuers, and the <code>issuer</code> URL is unique per tenant, so a duplicate returns <code>409 Conflict</code>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateWorkloadIdentityIssuerRequestContent{
    Issuer: "issuer",
    JwksURI: "jwks_uri",
}
client.WorkloadIdentityIssuers.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**displayName:** `*management.WorkloadIdentityIssuerDisplayName` 
    
</dd>
</dl>

<dl>
<dd>

**issuer:** `management.WorkloadIdentityIssuerURL` 
    
</dd>
</dl>

<dl>
<dd>

**jwksURI:** `management.WorkloadIdentityIssuerJwksURI` 
    
</dd>
</dl>

<dl>
<dd>

**mappings:** `*management.WorkloadIdentityIssuerRequestMappings` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WorkloadIdentityIssuers.Get(IssuerID) -> *management.WorkloadIdentityIssuer</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a single workload identity issuer by its identifier. Returns <code>404</code> if no issuer with the given ID exists for the tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.WorkloadIdentityIssuers.Get(
    context.TODO(),
    "issuer_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**issuerID:** `management.WorkloadIdentityIssuerID` — ID of the workload identity issuer.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WorkloadIdentityIssuers.Delete(IssuerID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a workload identity issuer. Idempotent: returns <code>204 No Content</code> whether or not an issuer with the given ID existed. Deleting an issuer that a client is still associated with returns <code>409 Conflict</code>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.WorkloadIdentityIssuers.Delete(
    context.TODO(),
    "issuer_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**issuerID:** `management.WorkloadIdentityIssuerID` — ID of the workload identity issuer.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.WorkloadIdentityIssuers.Update(IssuerID, request) -> *management.WorkloadIdentityIssuer</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a workload identity issuer. Omitted top-level fields remain unchanged, and a supplied <code>mappings</code> replaces the stored array. <code>issuer</code> and <code>jwks_uri</code> cannot be cleared.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateWorkloadIdentityIssuerRequestContent{}
client.WorkloadIdentityIssuers.Update(
    context.TODO(),
    "issuer_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**issuerID:** `management.WorkloadIdentityIssuerID` — ID of the workload identity issuer.
    
</dd>
</dl>

<dl>
<dd>

**displayName:** `*management.WorkloadIdentityIssuerDisplayNameNullable` 
    
</dd>
</dl>

<dl>
<dd>

**issuer:** `*management.WorkloadIdentityIssuerURL` 
    
</dd>
</dl>

<dl>
<dd>

**jwksURI:** `*management.WorkloadIdentityIssuerJwksURI` 
    
</dd>
</dl>

<dl>
<dd>

**mappings:** `*management.WorkloadIdentityIssuerRequestMappingsNullable` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Actions Versions
<details><summary><code>client.Actions.Versions.List(ActionID) -> *management.ListActionVersionsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all of an action's versions. An action version is created whenever an action is deployed. An action version is immutable, once created.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListActionVersionsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
}
client.Actions.Versions.List(
    context.TODO(),
    "actionId",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**actionID:** `string` — The ID of the action.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Use this field to request a specific page of the list results.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — This field specify the maximum number of results to be returned by the server. 20 by default
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Versions.Get(ActionID, ID) -> *management.GetActionVersionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a specific version of an action. An action version is created whenever an action is deployed. An action version is immutable, once created.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Versions.Get(
    context.TODO(),
    "actionId",
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**actionID:** `string` — The ID of the action.
    
</dd>
</dl>

<dl>
<dd>

**id:** `string` — The ID of the action version.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Versions.Deploy(ActionID, ID, request) -> *management.DeployActionVersionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Performs the equivalent of a roll-back of an action to an earlier, specified version. Creates a new, deployed action version that is identical to the specified version. If this action is currently bound to a trigger, the system will begin executing the newly-created version immediately.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeployActionVersionRequestContent{}
client.Actions.Versions.Deploy(
    context.TODO(),
    "actionId",
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**actionID:** `string` — The ID of an action.
    
</dd>
</dl>

<dl>
<dd>

**id:** `string` — The ID of an action version.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*management.DeployActionVersionRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Actions Executions
<details><summary><code>client.Actions.Executions.Get(ID) -> *management.GetActionExecutionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve information about a specific execution of a trigger. Relevant execution IDs will be included in tenant logs generated as part of that authentication flow. Executions will only be stored for 10 days after their creation.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Executions.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the execution to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Actions Modules
<details><summary><code>client.Actions.Modules.List() -> *management.GetActionModulesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a paginated list of all Actions Modules with optional filtering and totals.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetActionModulesRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
}
client.Actions.Modules.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Paging is disabled if parameter not sent.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Modules.Create(request) -> *management.CreateActionModuleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new Actions Module for reusable code across actions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateActionModuleRequestContent{
    Name: "name",
    Code: "code",
}
client.Actions.Modules.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — The name of the action module.
    
</dd>
</dl>

<dl>
<dd>

**code:** `string` — The source code of the action module.
    
</dd>
</dl>

<dl>
<dd>

**secrets:** `[]*management.ActionModuleSecretRequest` — The secrets to associate with the action module.
    
</dd>
</dl>

<dl>
<dd>

**dependencies:** `[]*management.ActionModuleDependencyRequest` — The npm dependencies of the action module.
    
</dd>
</dl>

<dl>
<dd>

**apiVersion:** `*string` — The API version of the module.
    
</dd>
</dl>

<dl>
<dd>

**publish:** `*bool` — Whether to publish the module immediately after creation.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Modules.Get(ID) -> *management.GetActionModuleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of a specific Actions Module by its unique identifier.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Modules.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the action module to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Modules.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently delete an Actions Module. This will fail if the module is still in use by any actions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Modules.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the Actions Module to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Modules.Update(ID, request) -> *management.UpdateActionModuleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update properties of an existing Actions Module, such as code, dependencies, or secrets.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateActionModuleRequestContent{}
client.Actions.Modules.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the action module to update.
    
</dd>
</dl>

<dl>
<dd>

**code:** `*string` — The source code of the action module.
    
</dd>
</dl>

<dl>
<dd>

**secrets:** `[]*management.ActionModuleSecretRequest` — The secrets to associate with the action module.
    
</dd>
</dl>

<dl>
<dd>

**dependencies:** `[]*management.ActionModuleDependencyRequest` — The npm dependencies of the action module.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Modules.ListActions(ID) -> *management.GetActionModuleActionsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists all actions that are using a specific Actions Module, showing which deployed action versions reference this Actions Module.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetActionModuleActionsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
}
client.Actions.Modules.ListActions(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique ID of the module.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Modules.Rollback(ID, request) -> *management.RollbackActionModuleResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Rolls back an Actions Module's draft to a previously created version. This action copies the code, dependencies, and secrets from the specified version into the current draft.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.RollbackActionModuleRequestParameters{
    ModuleVersionID: "module_version_id",
}
client.Actions.Modules.Rollback(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique ID of the module to roll back.
    
</dd>
</dl>

<dl>
<dd>

**moduleVersionID:** `string` — The unique ID of the module version to roll back to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Actions Triggers
<details><summary><code>client.Actions.Triggers.List() -> *management.ListActionTriggersResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the set of triggers currently available within actions. A trigger is an extensibility point to which actions can be bound.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Triggers.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Actions Modules Versions
<details><summary><code>client.Actions.Modules.Versions.List(ID) -> *management.GetActionModuleVersionsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List all published versions of a specific Actions Module.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetActionModuleVersionsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
}
client.Actions.Modules.Versions.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique ID of the module.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Use this field to request a specific page of the list results.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — The maximum number of results to be returned by the server in a single response. 20 by default.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Modules.Versions.Create(ID) -> *management.CreateActionModuleVersionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new immutable version of an Actions Module from the current draft version. This publishes the draft as a new version that can be referenced by actions, while maintaining the existing draft for continued development.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Modules.Versions.Create(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the action module to create a version for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Modules.Versions.Get(ID, VersionID) -> *management.GetActionModuleVersionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the details of a specific, immutable version of an Actions Module.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Actions.Modules.Versions.Get(
    context.TODO(),
    "id",
    "versionId",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The unique ID of the module.
    
</dd>
</dl>

<dl>
<dd>

**versionID:** `string` — The unique ID of the module version to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Actions Triggers Bindings
<details><summary><code>client.Actions.Triggers.Bindings.List(TriggerID) -> *management.ListActionBindingsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the actions that are bound to a trigger. Once an action is created and deployed, it must be attached (i.e. bound) to a trigger so that it will be executed as part of a flow. The list of actions returned reflects the order in which they will be executed during the appropriate flow.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListActionTriggerBindingsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
}
client.Actions.Triggers.Bindings.List(
    context.TODO(),
    management.ActionTriggerTypeEnumPostLogin.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**triggerID:** `*management.ActionTriggerTypeEnum` — An actions extensibility point.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Use this field to request a specific page of the list results.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — The maximum number of results to be returned in a single request. 20 by default
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Actions.Triggers.Bindings.UpdateMany(TriggerID, request) -> *management.UpdateActionBindingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the actions that are bound (i.e. attached) to a trigger. Once an action is created and deployed, it must be attached (i.e. bound) to a trigger so that it will be executed as part of a flow. The order in which the actions are provided will determine the order in which they are executed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateActionBindingsRequestContent{}
client.Actions.Triggers.Bindings.UpdateMany(
    context.TODO(),
    management.ActionTriggerTypeEnumPostLogin.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**triggerID:** `*management.ActionTriggerTypeEnum` — An actions extensibility point.
    
</dd>
</dl>

<dl>
<dd>

**bindings:** `[]*management.ActionBindingWithRef` — The actions that will be bound to this trigger. The order in which they are included will be the order in which they are executed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Anomaly Blocks
<details><summary><code>client.Anomaly.Blocks.CheckIP(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Check if the given IP address is blocked via the <a href="https://auth0.com/docs/configure/attack-protection/suspicious-ip-throttling">Suspicious IP Throttling</a> due to multiple suspicious attempts.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Anomaly.Blocks.CheckIP(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `management.AnomalyIPFormat` — IP address to check.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Anomaly.Blocks.UnblockIP(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove a block imposed by <a href="https://auth0.com/docs/configure/attack-protection/suspicious-ip-throttling">Suspicious IP Throttling</a> for the given IP address.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Anomaly.Blocks.UnblockIP(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `management.AnomalyIPFormat` — IP address to unblock.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AttackProtection BotDetection
<details><summary><code>client.AttackProtection.BotDetection.Get() -> *management.GetBotDetectionSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get the Bot Detection configuration of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.AttackProtection.BotDetection.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AttackProtection.BotDetection.Update(request) -> *management.UpdateBotDetectionSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the Bot Detection configuration of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateBotDetectionSettingsRequestContent{}
client.AttackProtection.BotDetection.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**botDetectionLevel:** `*management.BotDetectionLevelEnum` 
    
</dd>
</dl>

<dl>
<dd>

**challengePasswordPolicy:** `*management.BotDetectionChallengePolicyPasswordFlowEnum` 
    
</dd>
</dl>

<dl>
<dd>

**challengePasswordlessPolicy:** `*management.BotDetectionChallengePolicyPasswordlessFlowEnum` 
    
</dd>
</dl>

<dl>
<dd>

**challengePasswordResetPolicy:** `*management.BotDetectionChallengePolicyPasswordResetFlowEnum` 
    
</dd>
</dl>

<dl>
<dd>

**allowlist:** `*management.BotDetectionAllowlist` 
    
</dd>
</dl>

<dl>
<dd>

**monitoringModeEnabled:** `*management.BotDetectionMonitoringModeEnabled` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AttackProtection BreachedPasswordDetection
<details><summary><code>client.AttackProtection.BreachedPasswordDetection.Get() -> *management.GetBreachedPasswordDetectionSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the Breached Password Detection configuration of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.AttackProtection.BreachedPasswordDetection.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AttackProtection.BreachedPasswordDetection.Update(request) -> *management.UpdateBreachedPasswordDetectionSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update details of the Breached Password Detection configuration of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateBreachedPasswordDetectionSettingsRequestContent{}
client.AttackProtection.BreachedPasswordDetection.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**enabled:** `*bool` — Whether or not breached password detection is active.
    
</dd>
</dl>

<dl>
<dd>

**shields:** `[]management.BreachedPasswordDetectionShieldsEnum` 

Action to take when a breached password is detected during a login.
      Possible values: <code>block</code>, <code>user_notification</code>, <code>admin_notification</code>.
    
</dd>
</dl>

<dl>
<dd>

**adminNotificationFrequency:** `[]management.BreachedPasswordDetectionAdminNotificationFrequencyEnum` 

When "admin_notification" is enabled, determines how often email notifications are sent.
        Possible values: <code>immediately</code>, <code>daily</code>, <code>weekly</code>, <code>monthly</code>.
    
</dd>
</dl>

<dl>
<dd>

**method:** `*management.BreachedPasswordDetectionMethodEnum` 
    
</dd>
</dl>

<dl>
<dd>

**stage:** `*management.BreachedPasswordDetectionStage` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AttackProtection BruteForceProtection
<details><summary><code>client.AttackProtection.BruteForceProtection.Get() -> *management.GetBruteForceSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the Brute-force Protection configuration of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.AttackProtection.BruteForceProtection.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AttackProtection.BruteForceProtection.Update(request) -> *management.UpdateBruteForceSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the Brute-force Protection configuration of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateBruteForceSettingsRequestContent{}
client.AttackProtection.BruteForceProtection.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**enabled:** `*bool` — Whether or not brute force attack protections are active.
    
</dd>
</dl>

<dl>
<dd>

**shields:** `[]management.BruteForceProtectionShieldsEnum` 

Action to take when a brute force protection threshold is violated.
        Possible values: <code>block</code>, <code>user_notification</code>.
    
</dd>
</dl>

<dl>
<dd>

**allowlist:** `[]string` — List of trusted IP addresses that will not have attack protection enforced against them.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*management.BruteForceProtectionModeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**formSubmissionMode:** `*management.BruteForceProtectionFormSubmissionModeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**maxAttempts:** `*int` — Maximum number of unsuccessful attempts.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AttackProtection Captcha
<details><summary><code>client.AttackProtection.Captcha.Get() -> *management.GetAttackProtectionCaptchaResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get the CAPTCHA configuration for your client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.AttackProtection.Captcha.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AttackProtection.Captcha.Update(request) -> *management.UpdateAttackProtectionCaptchaResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update existing CAPTCHA configuration for your client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateAttackProtectionCaptchaRequestContent{}
client.AttackProtection.Captcha.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**activeProviderID:** `*management.AttackProtectionCaptchaProviderID` 
    
</dd>
</dl>

<dl>
<dd>

**arkose:** `*management.AttackProtectionUpdateCaptchaArkose` 
    
</dd>
</dl>

<dl>
<dd>

**authChallenge:** `*management.AttackProtectionCaptchaAuthChallengeRequest` 
    
</dd>
</dl>

<dl>
<dd>

**hcaptcha:** `*management.AttackProtectionUpdateCaptchaHcaptcha` 
    
</dd>
</dl>

<dl>
<dd>

**friendlyCaptcha:** `*management.AttackProtectionUpdateCaptchaFriendlyCaptcha` 
    
</dd>
</dl>

<dl>
<dd>

**recaptchaEnterprise:** `*management.AttackProtectionUpdateCaptchaRecaptchaEnterprise` 
    
</dd>
</dl>

<dl>
<dd>

**recaptchaV2:** `*management.AttackProtectionUpdateCaptchaRecaptchaV2` 
    
</dd>
</dl>

<dl>
<dd>

**simpleCaptcha:** `*management.AttackProtectionCaptchaSimpleCaptchaResponseContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AttackProtection PhoneProviderProtection
<details><summary><code>client.AttackProtection.PhoneProviderProtection.Get() -> *management.GetPhoneProviderProtectionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get the phone provider protection configuration for a tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.AttackProtection.PhoneProviderProtection.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AttackProtection.PhoneProviderProtection.Patch(request) -> *management.PatchPhoneProviderProtectionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the phone provider protection configuration for a tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.PatchPhoneProviderProtectionRequestContent{
    Type: management.PhoneProviderProtectionBackoffStrategyEnumExponential,
}
client.AttackProtection.PhoneProviderProtection.Patch(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**type_:** `management.PhoneProviderProtectionBackoffStrategyEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## AttackProtection SuspiciousIPThrottling
<details><summary><code>client.AttackProtection.SuspiciousIPThrottling.Get() -> *management.GetSuspiciousIPThrottlingSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the Suspicious IP Throttling configuration of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.AttackProtection.SuspiciousIPThrottling.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.AttackProtection.SuspiciousIPThrottling.Update(request) -> *management.UpdateSuspiciousIPThrottlingSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the details of the Suspicious IP Throttling configuration of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateSuspiciousIPThrottlingSettingsRequestContent{}
client.AttackProtection.SuspiciousIPThrottling.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**enabled:** `*bool` — Whether or not suspicious IP throttling attack protections are active.
    
</dd>
</dl>

<dl>
<dd>

**shields:** `[]management.SuspiciousIPThrottlingShieldsEnum` 

Action to take when a suspicious IP throttling threshold is violated.
          Possible values: <code>block</code>, <code>admin_notification</code>.
    
</dd>
</dl>

<dl>
<dd>

**allowlist:** `*management.SuspiciousIPThrottlingAllowlist` 
    
</dd>
</dl>

<dl>
<dd>

**stage:** `*management.SuspiciousIPThrottlingStage` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Branding Templates
<details><summary><code>client.Branding.Templates.GetUniversalLogin() -> *management.GetUniversalLoginTemplateResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Templates.GetUniversalLogin(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Templates.UpdateUniversalLogin(request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the Universal Login branding template.

When `content-type` header is set to `application/json`:

```json
{
  "template": "<!DOCTYPE html>{% assign resolved_dir = dir | default: \"auto\" %}<html lang=\"{{locale}}\" dir=\"{{resolved_dir}}\"><head>{%- auth0:head -%}</head><body class=\"_widget-auto-layout\">{%- auth0:widget -%}</body></html>"
}
```

When `content-type` header is set to `text/html`:

```html
<!DOCTYPE html>
{% assign resolved_dir = dir | default: "auto" %}
<html lang="{{locale}}" dir="{{resolved_dir}}">
  <head>
    {%- auth0:head -%}
  </head>
  <body class="_widget-auto-layout">
    {%- auth0:widget -%}
  </body>
</html>
```
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateUniversalLoginTemplateRequestContent{
    String: "string",
}
client.Branding.Templates.UpdateUniversalLogin(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*management.UpdateUniversalLoginTemplateRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Templates.DeleteUniversalLogin() -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Templates.DeleteUniversalLogin(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Branding Themes
<details><summary><code>client.Branding.Themes.Create(request) -> *management.CreateBrandingThemeResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create branding theme.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateBrandingThemeRequestContent{
    Borders: &management.BrandingThemeBorders{
        ButtonBorderRadius: 1.1,
        ButtonBorderWeight: 1.1,
        ButtonsStyle: management.BrandingThemeBordersButtonsStyleEnumPill,
        InputBorderRadius: 1.1,
        InputBorderWeight: 1.1,
        InputsStyle: management.BrandingThemeBordersInputsStyleEnumPill,
        ShowWidgetShadow: true,
        WidgetBorderWeight: 1.1,
        WidgetCornerRadius: 1.1,
    },
    Colors: &management.BrandingThemeColors{
        BodyText: "body_text",
        Error: "error",
        Header: "header",
        Icons: "icons",
        InputBackground: "input_background",
        InputBorder: "input_border",
        InputFilledText: "input_filled_text",
        InputLabelsPlaceholders: "input_labels_placeholders",
        LinksFocusedComponents: "links_focused_components",
        PrimaryButton: "primary_button",
        PrimaryButtonLabel: "primary_button_label",
        SecondaryButtonBorder: "secondary_button_border",
        SecondaryButtonLabel: "secondary_button_label",
        Success: "success",
        WidgetBackground: "widget_background",
        WidgetBorder: "widget_border",
    },
    Fonts: &management.BrandingThemeFonts{
        BodyText: &management.BrandingThemeFontBodyText{
            Bold: true,
            Size: 1.1,
        },
        ButtonsText: &management.BrandingThemeFontButtonsText{
            Bold: true,
            Size: 1.1,
        },
        FontURL: "font_url",
        InputLabels: &management.BrandingThemeFontInputLabels{
            Bold: true,
            Size: 1.1,
        },
        Links: &management.BrandingThemeFontLinks{
            Bold: true,
            Size: 1.1,
        },
        LinksStyle: management.BrandingThemeFontLinksStyleEnumNormal,
        ReferenceTextSize: 1.1,
        Subtitle: &management.BrandingThemeFontSubtitle{
            Bold: true,
            Size: 1.1,
        },
        Title: &management.BrandingThemeFontTitle{
            Bold: true,
            Size: 1.1,
        },
    },
    PageBackground: &management.BrandingThemePageBackground{
        BackgroundColor: "background_color",
        BackgroundImageURL: "background_image_url",
        PageLayout: management.BrandingThemePageBackgroundPageLayoutEnumCenter,
    },
    Widget: &management.BrandingThemeWidget{
        HeaderTextAlignment: management.BrandingThemeWidgetHeaderTextAlignmentEnumCenter,
        LogoHeight: 1.1,
        LogoPosition: management.BrandingThemeWidgetLogoPositionEnumCenter,
        LogoURL: "logo_url",
        SocialButtonsLayout: management.BrandingThemeWidgetSocialButtonsLayoutEnumBottom,
    },
}
client.Branding.Themes.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**borders:** `*management.BrandingThemeBorders` 
    
</dd>
</dl>

<dl>
<dd>

**colors:** `*management.BrandingThemeColors` 
    
</dd>
</dl>

<dl>
<dd>

**displayName:** `*string` — Display Name
    
</dd>
</dl>

<dl>
<dd>

**fonts:** `*management.BrandingThemeFonts` 
    
</dd>
</dl>

<dl>
<dd>

**identifiers:** `*management.BrandingThemeIdentifiers` 
    
</dd>
</dl>

<dl>
<dd>

**pageBackground:** `*management.BrandingThemePageBackground` 
    
</dd>
</dl>

<dl>
<dd>

**widget:** `*management.BrandingThemeWidget` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Themes.GetDefault() -> *management.GetBrandingDefaultThemeResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve default branding theme.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Themes.GetDefault(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Themes.Get(ThemeID) -> *management.GetBrandingThemeResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve branding theme.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Themes.Get(
    context.TODO(),
    "themeId",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**themeID:** `string` — The ID of the theme
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Themes.Delete(ThemeID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete branding theme.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Themes.Delete(
    context.TODO(),
    "themeId",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**themeID:** `string` — The ID of the theme
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Themes.Update(ThemeID, request) -> *management.UpdateBrandingThemeResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update branding theme.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateBrandingThemeRequestContent{
    Borders: &management.BrandingThemeBorders{
        ButtonBorderRadius: 1.1,
        ButtonBorderWeight: 1.1,
        ButtonsStyle: management.BrandingThemeBordersButtonsStyleEnumPill,
        InputBorderRadius: 1.1,
        InputBorderWeight: 1.1,
        InputsStyle: management.BrandingThemeBordersInputsStyleEnumPill,
        ShowWidgetShadow: true,
        WidgetBorderWeight: 1.1,
        WidgetCornerRadius: 1.1,
    },
    Colors: &management.BrandingThemeColors{
        BodyText: "body_text",
        Error: "error",
        Header: "header",
        Icons: "icons",
        InputBackground: "input_background",
        InputBorder: "input_border",
        InputFilledText: "input_filled_text",
        InputLabelsPlaceholders: "input_labels_placeholders",
        LinksFocusedComponents: "links_focused_components",
        PrimaryButton: "primary_button",
        PrimaryButtonLabel: "primary_button_label",
        SecondaryButtonBorder: "secondary_button_border",
        SecondaryButtonLabel: "secondary_button_label",
        Success: "success",
        WidgetBackground: "widget_background",
        WidgetBorder: "widget_border",
    },
    Fonts: &management.BrandingThemeFonts{
        BodyText: &management.BrandingThemeFontBodyText{
            Bold: true,
            Size: 1.1,
        },
        ButtonsText: &management.BrandingThemeFontButtonsText{
            Bold: true,
            Size: 1.1,
        },
        FontURL: "font_url",
        InputLabels: &management.BrandingThemeFontInputLabels{
            Bold: true,
            Size: 1.1,
        },
        Links: &management.BrandingThemeFontLinks{
            Bold: true,
            Size: 1.1,
        },
        LinksStyle: management.BrandingThemeFontLinksStyleEnumNormal,
        ReferenceTextSize: 1.1,
        Subtitle: &management.BrandingThemeFontSubtitle{
            Bold: true,
            Size: 1.1,
        },
        Title: &management.BrandingThemeFontTitle{
            Bold: true,
            Size: 1.1,
        },
    },
    PageBackground: &management.BrandingThemePageBackground{
        BackgroundColor: "background_color",
        BackgroundImageURL: "background_image_url",
        PageLayout: management.BrandingThemePageBackgroundPageLayoutEnumCenter,
    },
    Widget: &management.BrandingThemeWidget{
        HeaderTextAlignment: management.BrandingThemeWidgetHeaderTextAlignmentEnumCenter,
        LogoHeight: 1.1,
        LogoPosition: management.BrandingThemeWidgetLogoPositionEnumCenter,
        LogoURL: "logo_url",
        SocialButtonsLayout: management.BrandingThemeWidgetSocialButtonsLayoutEnumBottom,
    },
}
client.Branding.Themes.Update(
    context.TODO(),
    "themeId",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**themeID:** `string` — The ID of the theme
    
</dd>
</dl>

<dl>
<dd>

**borders:** `*management.BrandingThemeBorders` 
    
</dd>
</dl>

<dl>
<dd>

**colors:** `*management.BrandingThemeColors` 
    
</dd>
</dl>

<dl>
<dd>

**displayName:** `*string` — Display Name
    
</dd>
</dl>

<dl>
<dd>

**fonts:** `*management.BrandingThemeFonts` 
    
</dd>
</dl>

<dl>
<dd>

**identifiers:** `*management.BrandingThemeIdentifiers` 
    
</dd>
</dl>

<dl>
<dd>

**pageBackground:** `*management.BrandingThemePageBackground` 
    
</dd>
</dl>

<dl>
<dd>

**widget:** `*management.BrandingThemeWidget` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Branding Phone Providers
<details><summary><code>client.Branding.Phone.Providers.List() -> *management.ListBrandingPhoneProvidersResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of [phone providers](https://auth0.com/docs/customize/phone-messages/configure-phone-messaging-providers) details set for a Tenant. A list of fields to include or exclude may also be specified.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListBrandingPhoneProvidersRequestParameters{
    Disabled: management.Bool(
        true,
    ),
}
client.Branding.Phone.Providers.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**disabled:** `*bool` — Whether the provider is enabled (false) or disabled (true).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Providers.Create(request) -> *management.CreateBrandingPhoneProviderResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a [phone provider](https://auth0.com/docs/customize/phone-messages/configure-phone-messaging-providers).
The `credentials` object requires different properties depending on the phone provider (which is specified using the `name` property).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateBrandingPhoneProviderRequestContent{
    Name: management.PhoneProviderNameEnumTwilio,
    Credentials: &management.PhoneProviderCredentials{
        TwilioProviderCredentials: &management.TwilioProviderCredentials{
            AuthToken: "auth_token",
        },
    },
}
client.Branding.Phone.Providers.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `management.PhoneProviderNameEnum` 
    
</dd>
</dl>

<dl>
<dd>

**disabled:** `*bool` — Whether the provider is enabled (false) or disabled (true).
    
</dd>
</dl>

<dl>
<dd>

**configuration:** `*management.PhoneProviderConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**credentials:** `*management.PhoneProviderCredentials` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Providers.Get(ID) -> *management.GetBrandingPhoneProviderResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve [phone provider](https://auth0.com/docs/customize/phone-messages/configure-phone-messaging-providers) details. A list of fields to include or exclude may also be specified.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Phone.Providers.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Providers.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete the configured phone provider.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Phone.Providers.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Providers.Update(ID, request) -> *management.UpdateBrandingPhoneProviderResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a [phone provider](https://auth0.com/docs/customize/phone-messages/configure-phone-messaging-providers).
The `credentials` object requires different properties depending on the phone provider (which is specified using the `name` property).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateBrandingPhoneProviderRequestContent{}
client.Branding.Phone.Providers.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*management.PhoneProviderNameEnum` 
    
</dd>
</dl>

<dl>
<dd>

**disabled:** `*bool` — Whether the provider is enabled (false) or disabled (true).
    
</dd>
</dl>

<dl>
<dd>

**credentials:** `*management.PhoneProviderCredentials` 
    
</dd>
</dl>

<dl>
<dd>

**configuration:** `*management.PhoneProviderConfiguration` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Providers.Test(ID, request) -> *management.CreatePhoneProviderSendTestResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreatePhoneProviderSendTestRequestContent{
    To: "to",
}
client.Branding.Phone.Providers.Test(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**to:** `string` — The recipient phone number to receive a given notification.
    
</dd>
</dl>

<dl>
<dd>

**deliveryMethod:** `*management.PhoneProviderDeliveryMethodEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Branding Phone Templates
<details><summary><code>client.Branding.Phone.Templates.List() -> *management.ListPhoneTemplatesResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListPhoneTemplatesRequestParameters{
    Disabled: management.Bool(
        true,
    ),
}
client.Branding.Phone.Templates.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**disabled:** `*bool` — Whether the template is enabled (false) or disabled (true).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Templates.Create(request) -> *management.CreatePhoneTemplateResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreatePhoneTemplateRequestContent{}
client.Branding.Phone.Templates.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**type_:** `*management.PhoneTemplateNotificationTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**disabled:** `*bool` — Whether the template is enabled (false) or disabled (true).
    
</dd>
</dl>

<dl>
<dd>

**content:** `*management.PhoneTemplateContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Templates.Get(ID) -> *management.GetPhoneTemplateResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Phone.Templates.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Templates.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Branding.Phone.Templates.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Templates.Update(ID, request) -> *management.UpdatePhoneTemplateResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdatePhoneTemplateRequestContent{}
client.Branding.Phone.Templates.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**content:** `*management.PartialPhoneTemplateContent` 
    
</dd>
</dl>

<dl>
<dd>

**disabled:** `*bool` — Whether the template is enabled (false) or disabled (true).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Templates.Reset(ID, request) -> *management.ResetPhoneTemplateResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ResetPhoneTemplateRequestContent{}
client.Branding.Phone.Templates.Reset(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Branding.Phone.Templates.Test(ID, request) -> *management.CreatePhoneTemplateTestNotificationResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreatePhoneTemplateTestNotificationRequestContent{
    To: "to",
}
client.Branding.Phone.Templates.Test(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**to:** `string` — Destination of the testing phone notification
    
</dd>
</dl>

<dl>
<dd>

**deliveryMethod:** `*management.PhoneProviderDeliveryMethodEnum` — Medium to use to send the notification
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ClientGrants Organizations
<details><summary><code>client.ClientGrants.Organizations.List(ID) -> *management.ListClientGrantOrganizationsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListClientGrantOrganizationsRequestParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.ClientGrants.Organizations.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the client grant
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Clients Credentials
<details><summary><code>client.Clients.Credentials.List(ClientID) -> []*management.ClientCredential</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get the details of a client credential.

**Important**: To enable credentials to be used for a client authentication method, set the `client_authentication_methods` property on the client. To enable credentials to be used for JWT-Secured Authorization requests set the `signed_request_object` property on the client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Clients.Credentials.List(
    context.TODO(),
    "client_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` — ID of the client.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Credentials.Create(ClientID, request) -> *management.PostClientCredentialResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a client credential associated to your application. Credentials can be used to configure Private Key JWT and mTLS authentication methods, as well as for JWT-secured Authorization requests.

**Public Key**

Public Key credentials can be used to set up Private Key JWT client authentication and JWT-secured Authorization requests.

Sample: 

```json
{
  "credential_type": "public_key",
  "name": "string",
  "pem": "string",
  "alg": "RS256",
  "parse_expiry_from_cert": false,
  "expires_at": "2022-12-31T23:59:59Z"
}
```

**Certificate (CA-signed & self-signed)**

Certificate credentials can be used to set up mTLS client authentication. CA-signed certificates can be configured either with a signed certificate or with just the certificate Subject DN.

CA-signed Certificate Sample (pem): 

```json
{
  "credential_type": "x509_cert",
  "name": "string",
  "pem": "string"
}
```

CA-signed Certificate Sample (subject_dn): 

```json
{
  "credential_type": "cert_subject_dn",
  "name": "string",
  "subject_dn": "string"
}
```

Self-signed Certificate Sample: 

```json
{
  "credential_type": "cert_subject_dn",
  "name": "string",
  "pem": "string"
}
```

The credential will be created but not yet enabled for use until you set the corresponding properties in the client:

- To enable the credential for Private Key JWT or mTLS authentication methods, set the `client_authentication_methods` property on the client. For more information, read [Configure Private Key JWT Authentication](https://auth0.com/docs/get-started/applications/configure-private-key-jwt) and [Configure mTLS Authentication](https://auth0.com/docs/get-started/applications/configure-mtls)
- To enable the credential for JWT-secured Authorization requests, set the `signed_request_object`property on the client. For more information, read [Configure JWT-secured Authorization Requests (JAR)](https://auth0.com/docs/get-started/applications/configure-jar)
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.PostClientCredentialRequestContent{
    CredentialType: management.ClientCredentialTypeEnumPublicKey,
}
client.Clients.Credentials.Create(
    context.TODO(),
    "client_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` — ID of the client.
    
</dd>
</dl>

<dl>
<dd>

**credentialType:** `management.ClientCredentialTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Friendly name for a credential.
    
</dd>
</dl>

<dl>
<dd>

**subjectDn:** `*string` — Subject Distinguished Name. Mutually exclusive with `pem` property. Applies to `cert_subject_dn` credential type.
    
</dd>
</dl>

<dl>
<dd>

**pem:** `*string` — PEM-formatted public key (SPKI and PKCS1) or X509 certificate. Must be JSON escaped.
    
</dd>
</dl>

<dl>
<dd>

**alg:** `*management.PublicKeyCredentialAlgorithmEnum` 
    
</dd>
</dl>

<dl>
<dd>

**parseExpiryFromCert:** `*bool` — Parse expiry from x509 certificate. If true, attempts to parse the expiry date from the provided PEM. Applies to `public_key` credential type.
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — The ISO 8601 formatted date representing the expiration of the credential. If not specified (not recommended), the credential never expires. Applies to `public_key` credential type.
    
</dd>
</dl>

<dl>
<dd>

**kid:** `*string` — Optional kid (Key ID), used to uniquely identify the credential. If not specified, a kid value will be auto-generated. The kid header parameter in JWTs sent by your client should match this value. Valid format is [0-9a-zA-Z-_]{10,64}
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Credentials.Get(ClientID, CredentialID) -> *management.GetClientCredentialResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get the details of a client credential.

**Important**: To enable credentials to be used for a client authentication method, set the `client_authentication_methods` property on the client. To enable credentials to be used for JWT-Secured Authorization requests set the `signed_request_object` property on the client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Clients.Credentials.Get(
    context.TODO(),
    "client_id",
    "credential_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` — ID of the client.
    
</dd>
</dl>

<dl>
<dd>

**credentialID:** `string` — ID of the credential.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Credentials.Delete(ClientID, CredentialID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a client credential you previously created. May be enabled or disabled. For more information, read <a href="https://www.auth0.com/docs/get-started/authentication-and-authorization-flow/client-credentials-flow">Client Credential Flow</a>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Clients.Credentials.Delete(
    context.TODO(),
    "client_id",
    "credential_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` — ID of the client.
    
</dd>
</dl>

<dl>
<dd>

**credentialID:** `string` — ID of the credential to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Clients.Credentials.Update(ClientID, CredentialID, request) -> *management.PatchClientCredentialResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Change a client credential you previously created. May be enabled or disabled. For more information, read <a href="https://www.auth0.com/docs/get-started/authentication-and-authorization-flow/client-credentials-flow">Client Credential Flow</a>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.PatchClientCredentialRequestContent{}
client.Clients.Credentials.Update(
    context.TODO(),
    "client_id",
    "credential_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` — ID of the client.
    
</dd>
</dl>

<dl>
<dd>

**credentialID:** `string` — ID of the credential.
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — The ISO 8601 formatted date representing the expiration of the credential.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Clients Connections
<details><summary><code>client.Clients.Connections.Get(ID) -> *management.ListClientConnectionsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all connections that are enabled for the specified [Application](https://www.auth0.com/docs/get-started/applications), using checkpoint pagination. A list of fields to include or exclude for each connection may also be specified.

- This endpoint requires the `read:connections` scope and any one of `read:clients` or `read:client_summary`.
- **Note**: The first time you call this endpoint, omit the `from` parameter. If there are more results, a `next` value is included in the response. You can use this for subsequent API calls. When `next` is no longer included in the response, no further results are remaining.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ConnectionsGetRequest{
    Strategy: []*management.ConnectionStrategyEnum{
        management.ConnectionStrategyEnumAd.Ptr(),
    },
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Clients.Connections.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the client for which to retrieve enabled connections.
    
</dd>
</dl>

<dl>
<dd>

**strategy:** `*management.ConnectionStrategyEnum` — Provide strategies to only retrieve connections with such strategies
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — A comma separated list of fields to include or exclude (depending on include_fields) from the result, empty to retrieve all fields
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — <code>true</code> if the fields specified are to be included in the result, <code>false</code> otherwise (defaults to <code>true</code>)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Connections DirectoryProvisioning
<details><summary><code>client.Connections.DirectoryProvisioning.List() -> *management.ListDirectoryProvisioningsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of directory provisioning configurations of a tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListDirectoryProvisioningsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Connections.DirectoryProvisioning.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.Get(ID) -> *management.GetDirectoryProvisioningResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the directory provisioning configuration of a connection.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.DirectoryProvisioning.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to retrieve its directory provisioning configuration
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.Create(ID, request) -> *management.CreateDirectoryProvisioningResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a directory provisioning configuration for a connection.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateDirectoryProvisioningRequestContent{}
client.Connections.DirectoryProvisioning.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to create its directory provisioning configuration
    
</dd>
</dl>

<dl>
<dd>

**request:** `*management.CreateDirectoryProvisioningRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete the directory provisioning configuration of a connection.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.DirectoryProvisioning.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to delete its directory provisioning configuration
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.Update(ID, request) -> *management.UpdateDirectoryProvisioningResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the directory provisioning configuration of a connection.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateDirectoryProvisioningRequestContent{}
client.Connections.DirectoryProvisioning.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to create its directory provisioning configuration
    
</dd>
</dl>

<dl>
<dd>

**request:** `*management.UpdateDirectoryProvisioningRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.GetDefaultMapping(ID) -> *management.GetDirectoryProvisioningDefaultMappingResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the directory provisioning default attribute mapping of a connection.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.DirectoryProvisioning.GetDefaultMapping(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to retrieve its directory provisioning configuration
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.ListSynchronizedGroups(ID) -> *management.ListSynchronizedGroupsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the configured synchronized groups for a connection directory provisioning configuration.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListSynchronizedGroupsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Q: management.String(
        "q",
    ),
}
client.Connections.DirectoryProvisioning.ListSynchronizedGroups(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to list synchronized groups for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Query in <a target='_new' href ='https://lucene.apache.org/core/2_9_4/queryparsersyntax.html'>Lucene query string syntax</a>. Only prefix search on "name" or "email" fields are allowed, with a single wildcard suffix. Operators, modifiers, and groupings are not allowed. Terms are treated as case-insensitive. Example query: "name:engineering*".
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.AddSynchronizedGroupSelections(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Add synchronized group selections to a directory provisioning configuration.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AddSynchronizedGroupsRequestContent{
    Groups: []*management.SynchronizedGroupPayload{
        &management.SynchronizedGroupPayload{
            ID: "id",
        },
    },
}
client.Connections.DirectoryProvisioning.AddSynchronizedGroupSelections(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to add synchronized groups to
    
</dd>
</dl>

<dl>
<dd>

**groups:** `[]*management.SynchronizedGroupPayload` — Array of Google Workspace Directory group objects to synchronize.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.Set(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create or replace the selected groups for a connection directory provisioning configuration.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ReplaceSynchronizedGroupsRequestContent{
    Groups: []*management.SynchronizedGroupPayload{
        &management.SynchronizedGroupPayload{
            ID: "id",
        },
    },
}
client.Connections.DirectoryProvisioning.Set(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to create or replace synchronized groups for
    
</dd>
</dl>

<dl>
<dd>

**groups:** `[]*management.SynchronizedGroupPayload` — Array of Google Workspace Directory group objects to synchronize.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.DirectoryProvisioning.DeleteSynchronizedGroupSelections(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete synchronized group selections for a directory provisioning configuration
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteSynchronizedGroupsRequestContent{
    Groups: []*management.SynchronizedGroupSelectionID{
        &management.SynchronizedGroupSelectionID{
            ID: "id",
        },
    },
}
client.Connections.DirectoryProvisioning.DeleteSynchronizedGroupSelections(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to delete synchronized group selections for
    
</dd>
</dl>

<dl>
<dd>

**groups:** `[]*management.SynchronizedGroupSelectionID` — Array of groups to remove from the selection set.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Connections SCIMConfiguration
<details><summary><code>client.Connections.SCIMConfiguration.List() -> *management.ListSCIMConfigurationsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a list of SCIM configurations of a tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListSCIMConfigurationsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Connections.SCIMConfiguration.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.SCIMConfiguration.Get(ID) -> *management.GetSCIMConfigurationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a scim configuration by its `connectionId`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.SCIMConfiguration.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to retrieve its SCIM configuration
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.SCIMConfiguration.Create(ID, request) -> *management.CreateSCIMConfigurationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a scim configuration for a connection.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateSCIMConfigurationRequestContent{}
client.Connections.SCIMConfiguration.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to create its SCIM configuration
    
</dd>
</dl>

<dl>
<dd>

**request:** `*management.CreateSCIMConfigurationRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.SCIMConfiguration.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a scim configuration by its `connectionId`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.SCIMConfiguration.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to delete its SCIM configuration
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.SCIMConfiguration.Update(ID, request) -> *management.UpdateSCIMConfigurationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a scim configuration by its `connectionId`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateSCIMConfigurationRequestContent{
    UserIDAttribute: "user_id_attribute",
    Mapping: []*management.SCIMMappingItem{
        &management.SCIMMappingItem{},
    },
}
client.Connections.SCIMConfiguration.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to update its SCIM configuration
    
</dd>
</dl>

<dl>
<dd>

**userIDAttribute:** `string` — User ID attribute for generating unique user ids
    
</dd>
</dl>

<dl>
<dd>

**mapping:** `[]*management.SCIMMappingItem` — The mapping between auth0 and SCIM
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.SCIMConfiguration.GetDefaultMapping(ID) -> *management.GetSCIMConfigurationDefaultMappingResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a scim configuration's default mapping by its `connectionId`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.SCIMConfiguration.GetDefaultMapping(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to retrieve its default SCIM mapping
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Connections Clients
<details><summary><code>client.Connections.Clients.Get(ID) -> *management.GetConnectionEnabledClientsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all clients that have the specified [connection](https://auth0.com/docs/authenticate/identity-providers) enabled.

**Note**: The first time you call this endpoint, omit the `from` parameter. If there are more results, a `next` value is included in the response. You can use this for subsequent API calls. When `next` is no longer included in the response, no further results are remaining.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetConnectionEnabledClientsRequestParameters{
    Take: management.Int(
        1,
    ),
    From: management.String(
        "from",
    ),
}
client.Connections.Clients.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection for which enabled clients are to be retrieved
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.Clients.Update(ID, request) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := []*management.UpdateEnabledClientConnectionsRequestContentItem{
    &management.UpdateEnabledClientConnectionsRequestContentItem{
        ClientID: "client_id",
        Status: true,
    },
}
client.Connections.Clients.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to modify
    
</dd>
</dl>

<dl>
<dd>

**request:** `management.UpdateEnabledClientConnectionsRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Connections Keys
<details><summary><code>client.Connections.Keys.Get(ID) -> []*management.ConnectionKey</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Gets the connection keys for the Okta, OIDC, or SAML (samlp) connection strategy. The response includes both signing keys and encryption keys, told apart by `key_use`. Encryption keys apply only to OIDC and Okta connections.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.Keys.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the connection
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.Keys.Create(ID, request) -> management.PostConnectionsKeysResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Provision initial connection keys for Okta, OIDC, or SAML (samlp) connection strategies. This endpoint allows you to create keys before configuring the connection to use Private Key JWT authentication or encrypted ID tokens, enabling zero-downtime transitions.

Set `key_use` to `signing` (default) to provision signing keys, optionally choosing `signing_alg`, or to `encryption` to provision encryption keys, optionally choosing `encryption_alg`. `signing_alg` and `encryption_alg` each apply only to their own key use. Encryption keys and encrypted ID tokens apply only to OIDC and Okta connections. The response lists all of the connection's keys.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.PostConnectionKeysRequestContent{}
client.Connections.Keys.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the connection
    
</dd>
</dl>

<dl>
<dd>

**request:** `*management.PostConnectionKeysRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.Keys.Rotate(ID, request) -> *management.RotateConnectionsKeysResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Rotates the connection keys for the Okta, OIDC, or SAML (samlp) connection strategies.

Set `key_use` to `signing` (default) to rotate the signing key, optionally choosing `signing_alg`, or to `encryption` to rotate the encryption key, optionally choosing `encryption_alg`. Rotating signing keys requires the connection to be configured to use JWT Client Authentication. Rotating encryption keys requires the connection to be configured to use encrypted ID tokens (`id_token_encrypted_response_alg` set), which applies only to OIDC and Okta connections. When `encryption_alg` is omitted, the new encryption key uses `id_token_encrypted_response_alg`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.RotateConnectionKeysRequestContent{}
client.Connections.Keys.Rotate(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the connection
    
</dd>
</dl>

<dl>
<dd>

**request:** `*management.RotateConnectionKeysRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Connections Users
<details><summary><code>client.Connections.Users.DeleteByEmail(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a specified connection user by its email (you cannot delete all users from specific connection). Currently, only Database Connections are supported.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteConnectionUsersByEmailQueryParameters{
    Email: "email",
}
client.Connections.Users.DeleteByEmail(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection (currently only database connections are supported)
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` — The email of the user to delete
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Connections DirectoryProvisioning Synchronizations
<details><summary><code>client.Connections.DirectoryProvisioning.Synchronizations.Create(ID) -> *management.CreateDirectorySynchronizationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Request an on-demand synchronization of the directory.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.DirectoryProvisioning.Synchronizations.Create(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to trigger synchronization for
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Connections SCIMConfiguration Tokens
<details><summary><code>client.Connections.SCIMConfiguration.Tokens.Get(ID) -> management.GetSCIMTokensResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves all scim tokens by its connection `id`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.SCIMConfiguration.Tokens.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to retrieve its SCIM configuration
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.SCIMConfiguration.Tokens.Create(ID, request) -> *management.CreateSCIMTokenResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a scim token for a scim client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateSCIMTokenRequestContent{}
client.Connections.SCIMConfiguration.Tokens.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the connection to create its SCIM token
    
</dd>
</dl>

<dl>
<dd>

**scopes:** `[]string` — The scopes of the scim token
    
</dd>
</dl>

<dl>
<dd>

**tokenLifetime:** `*int` — Lifetime of the token in seconds. Must be greater than 900
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Connections.SCIMConfiguration.Tokens.Delete(ID, TokenID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a scim token by its connection `id` and `tokenId`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Connections.SCIMConfiguration.Tokens.Delete(
    context.TODO(),
    "id",
    "tokenId",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The connection id that owns the SCIM token to delete
    
</dd>
</dl>

<dl>
<dd>

**tokenID:** `string` — The id of the scim token to delete
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Emails Provider
<details><summary><code>client.Emails.Provider.Get() -> *management.GetEmailProviderResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the [email provider configuration](https://auth0.com/docs/customize/email/smtp-email-providers) in your tenant. A list of fields to include or exclude may also be specified.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetEmailProviderRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Emails.Provider.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (dependent upon include_fields) from the result. Leave empty to retrieve `name` and `enabled`. Additional fields available include `credentials`, `default_from_address`, and `settings`.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Emails.Provider.Create(request) -> *management.CreateEmailProviderResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create an [email provider](https://auth0.com/docs/email/providers). The `credentials` object
requires different properties depending on the email provider (which is specified using the `name` property):

- `mandrill` requires `api_key`
- `sendgrid` requires `api_key`
- `sparkpost` requires `api_key`. Optionally, set `region` to `eu` to use
    the SparkPost service hosted in Western Europe; set to `null` to use the SparkPost service hosted in
    North America. `eu` or `null` are the only valid values for `region`.
- `mailgun` requires `api_key` and `domain`. Optionally, set `region` to
    `eu` to use the Mailgun service hosted in Europe; set to `null` otherwise. `eu` or
    `null` are the only valid values for `region`.
- `ses` requires `accessKeyId`, `secretAccessKey`, and `region`
- `smtp` requires `smtp_host`, `smtp_port`, `smtp_user`, and
    `smtp_pass`

Depending on the type of provider it is possible to specify `settings` object with different configuration
options, which will be used when sending an email:

- `smtp` provider, `settings` may contain `headers` object.
    - When using AWS SES SMTP host, you may provide a name of configuration set in
      `X-SES-Configuration-Set` header. Value must be a string.
    - When using Sparkpost host, you may provide value for
      `X-MSYS_API` header. Value must be an object.
- For `ses` provider, `settings` may contain `message` object, where you can provide
  a name of configuration set in `configuration_set_name` property. Value must be a string.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateEmailProviderRequestContent{
    Name: management.EmailProviderNameEnumMailgun,
}
client.Emails.Provider.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `management.EmailProviderNameEnum` 
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether the provider is enabled (true) or disabled (false).
    
</dd>
</dl>

<dl>
<dd>

**defaultFromAddress:** `*string` — Email address to use as "from" when no other address specified.
    
</dd>
</dl>

<dl>
<dd>

**credentials:** `*management.EmailProviderCredentialsSchema` 
    
</dd>
</dl>

<dl>
<dd>

**settings:** `*management.EmailSpecificProviderSettingsWithAdditionalProperties` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Emails.Provider.Delete() -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete the email provider.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Emails.Provider.Delete(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Emails.Provider.Update(request) -> *management.UpdateEmailProviderResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update an [email provider](https://auth0.com/docs/email/providers). The `credentials` object
requires different properties depending on the email provider (which is specified using the `name` property):

- `mandrill` requires `api_key`
- `sendgrid` requires `api_key`
- `sparkpost` requires `api_key`. Optionally, set `region` to `eu` to use
    the SparkPost service hosted in Western Europe; set to `null` to use the SparkPost service hosted in
    North America. `eu` or `null` are the only valid values for `region`.
- `mailgun` requires `api_key` and `domain`. Optionally, set `region` to
    `eu` to use the Mailgun service hosted in Europe; set to `null` otherwise. `eu` or
    `null` are the only valid values for `region`.
- `ses` requires `accessKeyId`, `secretAccessKey`, and `region`
- `smtp` requires `smtp_host`, `smtp_port`, `smtp_user`, and
    `smtp_pass`

Depending on the type of provider it is possible to specify `settings` object with different configuration
options, which will be used when sending an email:

- `smtp` provider, `settings` may contain `headers` object.
    - When using AWS SES SMTP host, you may provide a name of configuration set in
      `X-SES-Configuration-Set` header. Value must be a string.
    - When using Sparkpost host, you may provide value for
      `X-MSYS_API` header. Value must be an object.

  For `ses` provider, `settings` may contain `message` object, where you can provide
  a name of configuration set in `configuration_set_name` property. Value must be a string.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateEmailProviderRequestContent{}
client.Emails.Provider.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `*management.EmailProviderNameEnum` 
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `*bool` — Whether the provider is enabled (true) or disabled (false).
    
</dd>
</dl>

<dl>
<dd>

**defaultFromAddress:** `*string` — Email address to use as "from" when no other address specified.
    
</dd>
</dl>

<dl>
<dd>

**credentials:** `*management.EmailProviderCredentialsSchema` 
    
</dd>
</dl>

<dl>
<dd>

**settings:** `*management.EmailSpecificProviderSettingsWithAdditionalProperties` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## EventStreams Deliveries
<details><summary><code>client.EventStreams.Deliveries.List(ID) -> *management.ListEventStreamDeliveriesResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListEventStreamDeliveriesRequestParameters{
    Statuses: management.String(
        "statuses",
    ),
    EventTypes: management.String(
        "event_types",
    ),
    DateFrom: management.String(
        "date_from",
    ),
    DateTo: management.String(
        "date_to",
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.EventStreams.Deliveries.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the event stream.
    
</dd>
</dl>

<dl>
<dd>

**statuses:** `*string` — Comma-separated list of statuses by which to filter
    
</dd>
</dl>

<dl>
<dd>

**eventTypes:** `*string` — Comma-separated list of event types by which to filter
    
</dd>
</dl>

<dl>
<dd>

**dateFrom:** `*string` — An RFC-3339 date-time for redelivery start, inclusive. Does not allow sub-second precision.
    
</dd>
</dl>

<dl>
<dd>

**dateTo:** `*string` — An RFC-3339 date-time for redelivery end, exclusive. Does not allow sub-second precision.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EventStreams.Deliveries.GetHistory(ID, EventID) -> *management.GetEventStreamDeliveryHistoryResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.EventStreams.Deliveries.GetHistory(
    context.TODO(),
    "id",
    "event_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the event stream.
    
</dd>
</dl>

<dl>
<dd>

**eventID:** `string` — Unique identifier for the event
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## EventStreams Redeliveries
<details><summary><code>client.EventStreams.Redeliveries.Create(ID, request) -> *management.CreateEventStreamRedeliveryResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateEventStreamRedeliveryRequestContent{}
client.EventStreams.Redeliveries.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the event stream.
    
</dd>
</dl>

<dl>
<dd>

**dateFrom:** `*time.Time` — An RFC-3339 date-time for redelivery start, inclusive. Does not allow sub-second precision.
    
</dd>
</dl>

<dl>
<dd>

**dateTo:** `*time.Time` — An RFC-3339 date-time for redelivery end, exclusive. Does not allow sub-second precision.
    
</dd>
</dl>

<dl>
<dd>

**statuses:** `[]management.EventStreamDeliveryStatusEnum` — Filter by status
    
</dd>
</dl>

<dl>
<dd>

**eventTypes:** `[]management.EventStreamEventTypeEnum` — Filter by event type
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.EventStreams.Redeliveries.CreateByID(ID, EventID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.EventStreams.Redeliveries.CreateByID(
    context.TODO(),
    "id",
    "event_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the event stream.
    
</dd>
</dl>

<dl>
<dd>

**eventID:** `string` — Unique identifier for the event
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Experimentation Experiments
<details><summary><code>client.Experimentation.Experiments.List() -> *management.ListExperimentsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a paginated list of experiments for the tenant, with optional filters.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListExperimentsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Status: management.ExperimentStatusEnumDraft.Ptr(),
    AuthenticationFlow: management.String(
        "authentication_flow",
    ),
    FeatureFlagID: management.String(
        "feature_flag_id",
    ),
}
client.Experimentation.Experiments.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of experiments to return per page. Defaults to 25, maximum 50.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.ExperimentStatusEnum` — Filter by status. Exact match.
    
</dd>
</dl>

<dl>
<dd>

**authenticationFlow:** `*string` — Filter by authentication flow. Exact match.
    
</dd>
</dl>

<dl>
<dd>

**featureFlagID:** `*string` — Filter by feature flag ID. Exact match.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Experiments.Create(request) -> *management.CreateExperimentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new experiment for A/B testing.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateExperimentRequestContent{
    Name: "name",
    FeatureFlagID: "feature_flag_id",
    AuthenticationFlow: management.AuthenticationFlowEnumAuthentication,
    AllocationStrategy: management.AllocationStrategyEnumPercentage,
}
client.Experimentation.Experiments.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — A human-readable name for the experiment
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A description of the experiment
    
</dd>
</dl>

<dl>
<dd>

**featureFlagID:** `string` — The ID of the feature flag this experiment is based on
    
</dd>
</dl>

<dl>
<dd>

**authenticationFlow:** `management.AuthenticationFlowEnum` 
    
</dd>
</dl>

<dl>
<dd>

**defaultConfig:** `*management.DefaultConfigEnum` — Applies only to Auth0-managed flags. Controls where non-overridden config keys resolve from: 'tenant' inherits the tenant's live config so the experiment overlays only its changes, 'flag' uses the flag's frozen defaults for a complete config. Optional; defaults to 'tenant' when omitted. Rejected for customer-defined flags.
    
</dd>
</dl>

<dl>
<dd>

**allocationStrategy:** `management.AllocationStrategyEnum` — The traffic allocation strategy for this experiment
    
</dd>
</dl>

<dl>
<dd>

**allocations:** `[]*management.AllocationRequestItem` — Traffic allocations mapping variations to weights or segments
    
</dd>
</dl>

<dl>
<dd>

**levels:** `[]int` — Ramp experiment levels configuration. A strictly-increasing sequence of exposure percentages, each an integer in [0, 100].
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Experiments.Get(ID) -> *management.GetExperimentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a single experiment with its allocations by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.Experiments.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the experiment to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Experiments.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently delete an experiment and its allocations by ID. Active experiments cannot be deleted; pause or complete first. Idempotent: returns 204 even if the experiment does not exist.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.Experiments.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the experiment to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Experiments.Update(ID, request) -> *management.UpdateExperimentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Partially update an experiment by ID. Only provided fields are updated. Providing allocations replaces the entire allocations set.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateExperimentRequestParameters{}
client.Experimentation.Experiments.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the experiment to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A human-readable name for the experiment
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A description of the experiment
    
</dd>
</dl>

<dl>
<dd>

**authenticationFlow:** `*management.AuthenticationFlowEnum` — Specifies the target authentication flow for this experiment. This field can only be modified on draft experiments. Must be one of: authentication, mfa_enrollment, mfa_challenge, password_reset, passkey_enrollment, or all. Note that the all value targets every flow at once, but requires that this is the only active experiment.
    
</dd>
</dl>

<dl>
<dd>

**allocations:** `[]*management.AllocationRequestItem` — Replaces all traffic allocations. Cannot be modified while the experiment is active.
    
</dd>
</dl>

<dl>
<dd>

**defaultConfig:** `*management.DefaultConfigEnum` — Applies only to Auth0-managed flags. Controls where non-overridden config keys resolve from: 'tenant' inherits the tenant's live config, 'flag' uses the flag's frozen defaults. Can only be modified on draft experiments. Rejected for customer-defined flags.
    
</dd>
</dl>

<dl>
<dd>

**levels:** `[]int` — Ramp experiment levels configuration. A strictly-increasing sequence of exposure percentages, each an integer in [0, 100]. Can only be modified on draft experiments.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.ExperimentTransitionStatusEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Experiments.AdvanceRamp(ID, request) -> *management.AdvanceRampResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Increments the current ramp index to the requested target level. Up-only: the target must be the immediate next level in the schedule. Idempotent: calling with the current level returns success without writing anything.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AdvanceRampRequestContent{
    TargetLevel: 1,
}
client.Experimentation.Experiments.AdvanceRamp(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the experiment to advance.
    
</dd>
</dl>

<dl>
<dd>

**targetLevel:** `int` — The target percentage level from the experiment schedule. Must be the immediate next level.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Experiments.Validate(ID) -> *management.ValidateExperimentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Checks whether an experiment is ready to be activated. Returns is_valid boolean and an errors array describing any blockers. Read-only; no state is modified.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.Experiments.Validate(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the experiment to validate.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Experimentation FeatureFlags
<details><summary><code>client.Experimentation.FeatureFlags.List() -> *management.ListFeatureFlagsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a paginated list of feature flags for the tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListFeatureFlagsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Type: management.FeatureFlagTypeEnumAuth0.Ptr(),
    Status: management.FeatureFlagStatusEnumDraft.Ptr(),
}
client.Experimentation.FeatureFlags.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of feature flags to return per page. Defaults to 25, maximum 50.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*management.FeatureFlagTypeEnum` — Filter by type. Exact match.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.FeatureFlagStatusEnum` — Filter by status. Exact match.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.FeatureFlags.Create(request) -> *management.CreateFeatureFlagResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new feature flag with parameters for use in experiments.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateFeatureFlagRequestContent{
    Name: "name",
    Parameters: map[string]*management.FeatureFlagConfigParam{},
}
client.Experimentation.FeatureFlags.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — A human-readable name for the feature flag
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A description of what this feature flag controls
    
</dd>
</dl>

<dl>
<dd>

**parameters:** `management.CreateFeatureFlagParameters` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.FeatureFlags.Get(ID) -> *management.GetFeatureFlagResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a single feature flag by its ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.FeatureFlags.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the feature flag to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.FeatureFlags.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a feature flag by ID. Idempotent: returns 204 even if flag does not exist.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.FeatureFlags.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the feature flag to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.FeatureFlags.Update(ID, request) -> *management.UpdateFeatureFlagResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Partially update a feature flag by ID. Only provided fields are updated.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateFeatureFlagRequestContent{}
client.Experimentation.FeatureFlags.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the feature flag to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A human-readable name for the feature flag
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A description of what this feature flag controls
    
</dd>
</dl>

<dl>
<dd>

**parameters:** `*management.UpdateFeatureFlagParameters` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.FeatureFlagStatusEnum` — Target lifecycle status (draft → active, draft → archived, active → archived). Activating a flag requires at least 2 variations. When combined with field edits, the edits and the transition are applied together; if the transition is rejected, no edits are applied.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Experimentation Segments
<details><summary><code>client.Experimentation.Segments.List() -> *management.ListSegmentsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a paginated list of segments for the tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListSegmentsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Type: management.SegmentTypeFilterEnumAuth0.Ptr(),
    Status: management.SegmentStatusEnumActive.Ptr(),
}
client.Experimentation.Segments.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of segments to return per page. Defaults to 25, maximum 50.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*management.SegmentTypeFilterEnum` — Filter by type. Exact match.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.SegmentStatusEnum` — Filter by status. Exact match.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Segments.Create(request) -> *management.CreateSegmentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new segment with rule-based membership criteria for use in experiments.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateSegmentRequestContent{
    Name: "name",
    Rules: []*management.SegmentRule{
        &management.SegmentRule{},
    },
}
client.Experimentation.Segments.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — A human-readable name for the segment
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A description of the segment
    
</dd>
</dl>

<dl>
<dd>

**rules:** `[]*management.SegmentRule` — An ordered list of rules. A segment matches if any rule matches. Each rule is limited to 4KB and the whole segment to 10KB (serialized).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Segments.Get(ID) -> *management.GetSegmentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a single segment by its ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.Segments.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the segment to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Segments.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a segment by ID. Idempotent: returns 204 even if segment does not exist.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.Segments.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the segment to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.Segments.Update(ID, request) -> *management.UpdateSegmentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Partially update a segment by ID. Only provided fields are updated. Sending rules replaces the entire rules array.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateSegmentRequestContent{}
client.Experimentation.Segments.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the segment to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A human-readable name for the segment
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A description of the segment
    
</dd>
</dl>

<dl>
<dd>

**rules:** `[]*management.SegmentRule` — Replaces the entire rules array. Each rule is limited to 4KB and the whole segment to 10KB (serialized).
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.SegmentStatusEnum` — Target lifecycle status. Archiving removes the segment from the active pool and is terminal (an archived segment cannot return to active). When combined with field edits, the edits apply first and the transition follows.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Experimentation FeatureFlags Variations
<details><summary><code>client.Experimentation.FeatureFlags.Variations.List(ID) -> *management.ListVariationsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all variations defined for a specific feature flag.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.FeatureFlags.Variations.List(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the parent feature flag.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.FeatureFlags.Variations.Create(ID, request) -> *management.CreateVariationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new variation with parameter overrides for a specific feature flag.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateVariationRequestContent{
    Name: "name",
    Overrides: map[string]any{
        "key": "value",
    },
}
client.Experimentation.FeatureFlags.Variations.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the parent feature flag.
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` — A human-readable name for the variation
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A description of what this variation controls
    
</dd>
</dl>

<dl>
<dd>

**overrides:** `management.VariationOverridesMap` — Configuration overrides for this variation; keys must exist in the parent flag parameters. Empty {} is the baseline (control) variation that overrides nothing.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.FeatureFlags.Variations.Get(ID, Vid) -> *management.GetVariationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a single variation by its ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.FeatureFlags.Variations.Get(
    context.TODO(),
    "id",
    "vid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the parent feature flag.
    
</dd>
</dl>

<dl>
<dd>

**vid:** `string` — The ID of the variation to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.FeatureFlags.Variations.Delete(ID, Vid) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a variation by ID. Returns 204 if the variation does not exist. Returns 404 if the parent feature flag does not exist.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Experimentation.FeatureFlags.Variations.Delete(
    context.TODO(),
    "id",
    "vid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the parent feature flag.
    
</dd>
</dl>

<dl>
<dd>

**vid:** `string` — The ID of the variation to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Experimentation.FeatureFlags.Variations.Update(ID, Vid, request) -> *management.UpdateVariationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Partially update a variation by ID. Only provided fields are updated.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateVariationRequestContent{}
client.Experimentation.FeatureFlags.Variations.Update(
    context.TODO(),
    "id",
    "vid",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the parent feature flag.
    
</dd>
</dl>

<dl>
<dd>

**vid:** `string` — The ID of the variation to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A human-readable name for the variation
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — A description of what this variation controls
    
</dd>
</dl>

<dl>
<dd>

**overrides:** `*management.UpdateVariationOverridesMap` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Flows Executions
<details><summary><code>client.Flows.Executions.List(FlowID) -> *management.ListFlowExecutionsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListFlowExecutionsRequestParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Flows.Executions.List(
    context.TODO(),
    "flow_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**flowID:** `string` — Flow id
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Executions.Get(FlowID, ExecutionID) -> *management.GetFlowExecutionResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetFlowExecutionRequestParameters{
    Hydrate: []*management.GetFlowExecutionRequestParametersHydrateEnum{
        management.GetFlowExecutionRequestParametersHydrateEnumDebug.Ptr(),
    },
}
client.Flows.Executions.Get(
    context.TODO(),
    "flow_id",
    "execution_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**flowID:** `string` — Flow id
    
</dd>
</dl>

<dl>
<dd>

**executionID:** `string` — Flow execution id
    
</dd>
</dl>

<dl>
<dd>

**hydrate:** `*management.GetFlowExecutionRequestParametersHydrateEnum` — Hydration param
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Executions.Delete(FlowID, ExecutionID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Flows.Executions.Delete(
    context.TODO(),
    "flow_id",
    "execution_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**flowID:** `string` — Flows id
    
</dd>
</dl>

<dl>
<dd>

**executionID:** `string` — Flow execution identifier
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Flows Vault Connections
<details><summary><code>client.Flows.Vault.Connections.List() -> *management.ListFlowsVaultConnectionsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListFlowsVaultConnectionsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Flows.Vault.Connections.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Vault.Connections.Create(request) -> *management.CreateFlowsVaultConnectionResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateFlowsVaultConnectionRequestContent{
    CreateFlowsVaultConnectionActivecampaign: &management.CreateFlowsVaultConnectionActivecampaign{
        CreateFlowsVaultConnectionActivecampaignAPIKey: &management.CreateFlowsVaultConnectionActivecampaignAPIKey{
            Name: "name",
            AppID: management.FlowsVaultConnectionAppIDActivecampaignEnumActivecampaign,
            Setup: &management.FlowsVaultConnectioSetupAPIKeyWithBaseURL{
                Type: management.FlowsVaultConnectioSetupTypeAPIKeyEnumAPIKey,
                APIKey: "api_key",
                BaseURL: "base_url",
            },
        },
    },
}
client.Flows.Vault.Connections.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*management.CreateFlowsVaultConnectionRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Vault.Connections.Get(ID) -> *management.GetFlowsVaultConnectionResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Flows.Vault.Connections.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Flows Vault connection ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Vault.Connections.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Flows.Vault.Connections.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Vault connection id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Flows.Vault.Connections.Update(ID, request) -> *management.UpdateFlowsVaultConnectionResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateFlowsVaultConnectionRequestContent{}
client.Flows.Vault.Connections.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Flows Vault connection ID
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Flows Vault Connection name.
    
</dd>
</dl>

<dl>
<dd>

**setup:** `*management.UpdateFlowsVaultConnectionSetup` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Groups Members
<details><summary><code>client.Groups.Members.Get(ID) -> *management.GetGroupMembersResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List all users that are a member of this group.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetGroupMembersRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Groups.Members.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the group (service-generated).
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — A comma separated list of fields to include or exclude (depending on include_fields) from the result, empty to retrieve all fields
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Groups Roles
<details><summary><code>client.Groups.Roles.List(ID) -> *management.ListGroupRolesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the [roles](https://auth0.com/docs/manage-users/access-control/rbac) assigned to a group.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListGroupRolesRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Groups.Roles.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the group (service-generated).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Groups.Roles.Create(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assign one or more [roles](https://auth0.com/docs/manage-users/access-control/rbac) to a specified group.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateGroupRolesRequestParameters{
    Roles: []string{
        "roles",
    },
}
client.Groups.Roles.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the group (service-generated).
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — Array of role IDs to assign to the group.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Groups.Roles.Delete(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unassign one or more [roles](https://auth0.com/docs/manage-users/access-control/rbac) from a specified group.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteGroupRolesRequestContent{
    Roles: []string{
        "roles",
    },
}
client.Groups.Roles.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the group (service-generated).
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — Array of role IDs to remove from the group.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian Enrollments
<details><summary><code>client.Guardian.Enrollments.CreateTicket(request) -> *management.CreateGuardianEnrollmentTicketResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a [multi-factor authentication (MFA) enrollment ticket](https://auth0.com/docs/secure/multi-factor-authentication/auth0-guardian/create-custom-enrollment-tickets), and optionally send an email with the created ticket to a given user. Enrollment tickets can specify which factor users must enroll with or allow existing MFA users to enroll in additional factors.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateGuardianEnrollmentTicketRequestContent{
    UserID: "user_id",
}
client.Guardian.Enrollments.CreateTicket(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — user_id for the enrollment ticket
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — alternate email to which the enrollment email will be sent. Optional - by default, the email will be sent to the user's default address
    
</dd>
</dl>

<dl>
<dd>

**sendMail:** `*bool` — Send an email to the user to start the enrollment
    
</dd>
</dl>

<dl>
<dd>

**emailLocale:** `*string` — Optional. Specify the locale of the enrollment email. Used with send_email.
    
</dd>
</dl>

<dl>
<dd>

**factor:** `*management.GuardianEnrollmentFactorEnum` 
    
</dd>
</dl>

<dl>
<dd>

**allowMultipleEnrollments:** `*bool` — Optional. Allows a user who has previously enrolled in MFA to enroll with additional factors.<br />Note: Parameter can only be used with Universal Login; it cannot be used with Classic Login or custom MFA pages.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Enrollments.Get(ID) -> *management.GetGuardianEnrollmentResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details, such as status and type, for a specific multi-factor authentication enrollment registered to a user account.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Enrollments.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the enrollment to be retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Enrollments.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove a specific multi-factor authentication (MFA) enrollment from a user's account. This allows the user to re-enroll with MFA. For more information, review [Reset User Multi-Factor Authentication and Recovery Codes](https://auth0.com/docs/secure/multi-factor-authentication/reset-user-mfa).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Enrollments.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the enrollment to be deleted.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian Factors
<details><summary><code>client.Guardian.Factors.List() -> []*management.GuardianFactor</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of all <a href="https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors">multi-factor authentication factors</a> associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Set(Name, request) -> *management.SetGuardianFactorResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the status (i.e., enabled or disabled) of a specific multi-factor authentication factor.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorRequestContent{
    Enabled: true,
}
client.Guardian.Factors.Set(
    context.TODO(),
    management.GuardianFactorNameEnumPushNotification.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `*management.GuardianFactorNameEnum` — Factor name. Can be `sms`, `push-notification`, `email`, `duo`, `otp`, `webauthn-roaming`, `webauthn-platform`, `recovery-code`, or `passkey`.
    
</dd>
</dl>

<dl>
<dd>

**enabled:** `bool` — Whether this factor is enabled (true) or disabled (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian Policies
<details><summary><code>client.Guardian.Policies.List() -> management.ListGuardianPoliciesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the [multi-factor authentication (MFA) policies](https://auth0.com/docs/secure/multi-factor-authentication/enable-mfa) configured for your tenant.

The following policies are supported:

- `all-applications` policy prompts with MFA for all logins.
- `confidence-score` policy prompts with MFA only for low confidence logins.

**Note**: The `confidence-score` policy is part of the [Adaptive MFA feature](https://auth0.com/docs/secure/multi-factor-authentication/adaptive-mfa). Adaptive MFA requires an add-on for the Enterprise plan; review [Auth0 Pricing](https://auth0.com/pricing) for more details.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Policies.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Policies.Set(request) -> management.SetGuardianPoliciesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Set [multi-factor authentication (MFA) policies](https://auth0.com/docs/secure/multi-factor-authentication/enable-mfa) for your tenant.

The following policies are supported:

- `all-applications` policy prompts with MFA for all logins.
- `confidence-score` policy prompts with MFA only for low confidence logins.

**Note**: The `confidence-score` policy is part of the [Adaptive MFA feature](https://auth0.com/docs/secure/multi-factor-authentication/adaptive-mfa). Adaptive MFA requires an add-on for the Enterprise plan; review [Auth0 Pricing](https://auth0.com/pricing) for more details.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := []management.MfaPolicyEnum{
    management.MfaPolicyEnumAllApplications,
}
client.Guardian.Policies.Set(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `management.SetGuardianPoliciesRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian Factors Email
<details><summary><code>client.Guardian.Factors.Email.Get() -> *management.GetEmailFactorSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

TODO: Link this endpoint to relevant documentation when available.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Email.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Email.Set(request) -> *management.SetEmailFactorSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

TODO: Link this endpoint to relevant documentation when available.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetEmailFactorSettingsRequestContent{
    OtpLength: 1,
    OtpExpirationTime: 1,
}
client.Guardian.Factors.Email.Set(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**otpLength:** `int` — The length of the OTP code.
    
</dd>
</dl>

<dl>
<dd>

**otpExpirationTime:** `int` — The OTP expiration time in seconds.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian Factors Phone
<details><summary><code>client.Guardian.Factors.Phone.GetMessageTypes() -> *management.GetGuardianFactorPhoneMessageTypesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve list of <a href="https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors/configure-sms-voice-notifications-mfa">phone-type MFA factors</a> (i.e., sms and voice) that are enabled for your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Phone.GetMessageTypes(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.SetMessageTypes(request) -> *management.SetGuardianFactorPhoneMessageTypesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Replace the list of <a href="https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors/configure-sms-voice-notifications-mfa">phone-type MFA factors</a> (i.e., sms and voice) that are enabled for your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorPhoneMessageTypesRequestContent{
    MessageTypes: []management.GuardianFactorPhoneFactorMessageTypeEnum{
        management.GuardianFactorPhoneFactorMessageTypeEnumSms,
    },
}
client.Guardian.Factors.Phone.SetMessageTypes(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**messageTypes:** `[]management.GuardianFactorPhoneFactorMessageTypeEnum` — The list of phone factors to enable on the tenant. Can include `sms` and `voice`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.GetTwilioProvider() -> *management.GetGuardianFactorsProviderPhoneTwilioResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve configuration details for a Twilio phone provider that has been set up in your tenant. To learn more, review <a href="https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors/configure-sms-voice-notifications-mfa">Configure SMS and Voice Notifications for MFA</a>. 
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Phone.GetTwilioProvider(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.SetTwilioProvider(request) -> *management.SetGuardianFactorsProviderPhoneTwilioResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the configuration of a Twilio phone provider that has been set up in your tenant. To learn more, review <a href="https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors/configure-sms-voice-notifications-mfa">Configure SMS and Voice Notifications for MFA</a>. 
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderPhoneTwilioRequestContent{}
client.Guardian.Factors.Phone.SetTwilioProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — From number
    
</dd>
</dl>

<dl>
<dd>

**messagingServiceSid:** `*string` — Copilot SID
    
</dd>
</dl>

<dl>
<dd>

**authToken:** `*string` — Twilio Authentication token
    
</dd>
</dl>

<dl>
<dd>

**sid:** `*string` — Twilio SID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.GetSelectedProvider() -> *management.GetGuardianFactorsProviderPhoneResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the multi-factor authentication phone provider configured for your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Phone.GetSelectedProvider(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.SetProvider(request) -> *management.SetGuardianFactorsProviderPhoneResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderPhoneRequestContent{
    Provider: management.GuardianFactorsProviderSmsProviderEnumAuth0,
}
client.Guardian.Factors.Phone.SetProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**provider:** `management.GuardianFactorsProviderSmsProviderEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.Get() -> *management.GetPhoneFactorSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

TODO: Link this endpoint to relevant documentation when available.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Phone.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.Set(request) -> *management.SetPhoneFactorSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

TODO: Link this endpoint to relevant documentation when available.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetPhoneFactorSettingsRequestContent{
    OtpLength: 1,
    OtpExpirationTime: 1,
}
client.Guardian.Factors.Phone.Set(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**otpLength:** `int` — The length of the OTP code.
    
</dd>
</dl>

<dl>
<dd>

**otpExpirationTime:** `int` — The OTP expiration time in seconds.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.GetTemplates() -> *management.GetGuardianFactorPhoneTemplatesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the multi-factor authentication enrollment and verification templates for phone-type factors available in your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Phone.GetTemplates(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Phone.SetTemplates(request) -> *management.SetGuardianFactorPhoneTemplatesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Customize the messages sent to complete phone enrollment and verification (subscription required).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorPhoneTemplatesRequestContent{
    EnrollmentMessage: "enrollment_message",
    VerificationMessage: "verification_message",
}
client.Guardian.Factors.Phone.SetTemplates(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**enrollmentMessage:** `string` — Message sent to the user when they are invited to enroll with a phone number.
    
</dd>
</dl>

<dl>
<dd>

**verificationMessage:** `string` — Message sent to the user when they are prompted to verify their account.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian Factors PushNotification
<details><summary><code>client.Guardian.Factors.PushNotification.GetApnsProvider() -> *management.GetGuardianFactorsProviderApnsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve configuration details for the multi-factor authentication APNS provider associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.PushNotification.GetApnsProvider(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.SetApnsProvider(request) -> *management.SetGuardianFactorsProviderPushNotificationApnsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Overwrite all configuration details of the multi-factor authentication APNS provider associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderPushNotificationApnsRequestContent{}
client.Guardian.Factors.PushNotification.SetApnsProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**sandbox:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**bundleID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**p12:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.UpdateApnsProvider(request) -> *management.UpdateGuardianFactorsProviderPushNotificationApnsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify configuration details of the multi-factor authentication APNS provider associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateGuardianFactorsProviderPushNotificationApnsRequestContent{}
client.Guardian.Factors.PushNotification.UpdateApnsProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**sandbox:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**bundleID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**p12:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.SetFcmProvider(request) -> management.SetGuardianFactorsProviderPushNotificationFcmResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Overwrite all configuration details of the multi-factor authentication FCM provider associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderPushNotificationFcmRequestContent{}
client.Guardian.Factors.PushNotification.SetFcmProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**serverKey:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.UpdateFcmProvider(request) -> management.UpdateGuardianFactorsProviderPushNotificationFcmResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify configuration details of the multi-factor authentication FCM provider associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateGuardianFactorsProviderPushNotificationFcmRequestContent{}
client.Guardian.Factors.PushNotification.UpdateFcmProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**serverKey:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.SetFcmv1Provider(request) -> management.SetGuardianFactorsProviderPushNotificationFcmv1ResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Overwrite all configuration details of the multi-factor authentication FCMV1 provider associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderPushNotificationFcmv1RequestContent{}
client.Guardian.Factors.PushNotification.SetFcmv1Provider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**serverCredentials:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.UpdateFcmv1Provider(request) -> management.UpdateGuardianFactorsProviderPushNotificationFcmv1ResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify configuration details of the multi-factor authentication FCMV1 provider associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateGuardianFactorsProviderPushNotificationFcmv1RequestContent{}
client.Guardian.Factors.PushNotification.UpdateFcmv1Provider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**serverCredentials:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.GetSnsProvider() -> *management.GetGuardianFactorsProviderSnsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve configuration details for an AWS SNS push notification provider that has been enabled for MFA. To learn more, review [Configure Push Notifications for MFA](https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors/configure-push-notifications-for-mfa).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.PushNotification.GetSnsProvider(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.SetSnsProvider(request) -> *management.SetGuardianFactorsProviderPushNotificationSnsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Configure the [AWS SNS push notification provider configuration](https://auth0.com/docs/multifactor-authentication/developer/sns-configuration) (subscription required).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderPushNotificationSnsRequestContent{}
client.Guardian.Factors.PushNotification.SetSnsProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**awsAccessKeyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**awsSecretAccessKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**awsRegion:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**snsApnsPlatformApplicationArn:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**snsGcmPlatformApplicationArn:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.UpdateSnsProvider(request) -> *management.UpdateGuardianFactorsProviderPushNotificationSnsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Configure the [AWS SNS push notification provider configuration](https://auth0.com/docs/multifactor-authentication/developer/sns-configuration) (subscription required).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateGuardianFactorsProviderPushNotificationSnsRequestContent{}
client.Guardian.Factors.PushNotification.UpdateSnsProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**awsAccessKeyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**awsSecretAccessKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**awsRegion:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**snsApnsPlatformApplicationArn:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**snsGcmPlatformApplicationArn:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.GetSelectedProvider() -> *management.GetGuardianFactorsProviderPushNotificationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify the push notification provider configured for your tenant. For more information, review <a href="https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors/configure-push-notifications-for-mfa">Configure Push Notifications for MFA</a>. 
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.PushNotification.GetSelectedProvider(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.PushNotification.SetProvider(request) -> *management.SetGuardianFactorsProviderPushNotificationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify the push notification provider configured for your tenant. For more information, review <a href="https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors/configure-push-notifications-for-mfa">Configure Push Notifications for MFA</a>. 
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderPushNotificationRequestContent{
    Provider: management.GuardianFactorsProviderPushNotificationProviderDataEnumGuardian,
}
client.Guardian.Factors.PushNotification.SetProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**provider:** `management.GuardianFactorsProviderPushNotificationProviderDataEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian Factors Sms
<details><summary><code>client.Guardian.Factors.Sms.GetTwilioProvider() -> *management.GetGuardianFactorsProviderSmsTwilioResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the <a href="https://auth0.com/docs/multifactor-authentication/twilio-configuration">Twilio SMS provider configuration</a> (subscription required).

    A new endpoint is available to retrieve the Twilio configuration related to phone factors (<a href='https://auth0.com/docs/api/management/v2/#!/Guardian/get_twilio'>phone Twilio configuration</a>). It has the same payload as this one. Please use it instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Sms.GetTwilioProvider(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Sms.SetTwilioProvider(request) -> *management.SetGuardianFactorsProviderSmsTwilioResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

This endpoint has been deprecated. To complete this action, use the <a href="https://auth0.com/docs/api/management/v2/guardian/put-twilio">Update Twilio phone configuration</a> endpoint.

    <b>Previous functionality</b>: Update the Twilio SMS provider configuration.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderSmsTwilioRequestContent{}
client.Guardian.Factors.Sms.SetTwilioProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — From number
    
</dd>
</dl>

<dl>
<dd>

**messagingServiceSid:** `*string` — Copilot SID
    
</dd>
</dl>

<dl>
<dd>

**authToken:** `*string` — Twilio Authentication token
    
</dd>
</dl>

<dl>
<dd>

**sid:** `*string` — Twilio SID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Sms.GetSelectedProvider() -> *management.GetGuardianFactorsProviderSmsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

This endpoint has been deprecated. To complete this action, use the <a href="https://auth0.com/docs/api/management/v2/guardian/get-phone-providers">Retrieve phone configuration</a> endpoint instead.

    <b>Previous functionality</b>: Retrieve details for the multi-factor authentication SMS provider configured for your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Sms.GetSelectedProvider(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Sms.SetProvider(request) -> *management.SetGuardianFactorsProviderSmsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

This endpoint has been deprecated. To complete this action, use the <a href="https://auth0.com/docs/api/management/v2/guardian/put-phone-providers">Update phone configuration</a> endpoint instead.

    <b>Previous functionality</b>: Update the multi-factor authentication SMS provider configuration in your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorsProviderSmsRequestContent{
    Provider: management.GuardianFactorsProviderSmsProviderEnumAuth0,
}
client.Guardian.Factors.Sms.SetProvider(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**provider:** `management.GuardianFactorsProviderSmsProviderEnum` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Sms.GetTemplates() -> *management.GetGuardianFactorSmsTemplatesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

This endpoint has been deprecated. To complete this action, use the <a href="https://auth0.com/docs/api/management/v2/guardian/get-factor-phone-templates">Retrieve enrollment and verification phone templates</a> endpoint instead.

    <b>Previous function</b>: Retrieve details of SMS enrollment and verification templates configured for your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Sms.GetTemplates(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Sms.SetTemplates(request) -> *management.SetGuardianFactorSmsTemplatesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

This endpoint has been deprecated. To complete this action, use the <a href="https://auth0.com/docs/api/management/v2/guardian/put-factor-phone-templates">Update enrollment and verification phone templates</a> endpoint instead.

    <b>Previous functionality</b>: Customize the messages sent to complete SMS enrollment and verification.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorSmsTemplatesRequestContent{
    EnrollmentMessage: "enrollment_message",
    VerificationMessage: "verification_message",
}
client.Guardian.Factors.Sms.SetTemplates(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**enrollmentMessage:** `string` — Message sent to the user when they are invited to enroll with a phone number.
    
</dd>
</dl>

<dl>
<dd>

**verificationMessage:** `string` — Message sent to the user when they are prompted to verify their account.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Guardian Factors Duo Settings
<details><summary><code>client.Guardian.Factors.Duo.Settings.Get() -> *management.GetGuardianFactorDuoSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the DUO account and factor configuration.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Guardian.Factors.Duo.Settings.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Duo.Settings.Set(request) -> *management.SetGuardianFactorDuoSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Set the DUO account configuration and other properties specific to this factor.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetGuardianFactorDuoSettingsRequestContent{}
client.Guardian.Factors.Duo.Settings.Set(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ikey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**skey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**host:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Guardian.Factors.Duo.Settings.Update(request) -> *management.UpdateGuardianFactorDuoSettingsResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateGuardianFactorDuoSettingsRequestContent{}
client.Guardian.Factors.Duo.Settings.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ikey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**skey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**host:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Hooks Secrets
<details><summary><code>client.Hooks.Secrets.Get(ID) -> management.GetHookSecretResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a hook's secrets by the ID of the hook.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Hooks.Secrets.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the hook to retrieve secrets from.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Hooks.Secrets.Create(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Add one or more secrets to an existing hook. Accepts an object of key-value pairs, where the key is the name of the secret. A hook can have a maximum of 20 secrets.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := map[string]string{
    "key": "value",
}
client.Hooks.Secrets.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the hook to retrieve
    
</dd>
</dl>

<dl>
<dd>

**request:** `management.CreateHookSecretRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Hooks.Secrets.Delete(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete one or more existing secrets for a given hook. Accepts an array of secret names to delete.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := []string{
    "string",
}
client.Hooks.Secrets.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the hook whose secrets to delete.
    
</dd>
</dl>

<dl>
<dd>

**request:** `management.DeleteHookSecretRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Hooks.Secrets.Update(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update one or more existing secrets for an existing hook. Accepts an object of key-value pairs, where the key is the name of the existing secret.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := map[string]string{
    "key": "value",
}
client.Hooks.Secrets.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the hook whose secrets to update.
    
</dd>
</dl>

<dl>
<dd>

**request:** `management.UpdateHookSecretRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Jobs UsersExports
<details><summary><code>client.Jobs.UsersExports.Create(request) -> *management.CreateExportUsersResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Export all users to a file via a long-running job.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateExportUsersRequestContent{}
client.Jobs.UsersExports.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**connectionID:** `*string` — connection_id of the connection from which users will be exported.
    
</dd>
</dl>

<dl>
<dd>

**format:** `*management.JobFileFormatEnum` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Limit the number of records.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `[]*management.CreateExportUsersFields` — List of fields to be included in the CSV. Defaults to a predefined set of fields.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Jobs UsersImports
<details><summary><code>client.Jobs.UsersImports.Create(request) -> *management.CreateImportUsersResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Import users from a <a href="https://auth0.com/docs/users/references/bulk-import-database-schema-examples">formatted file</a> into a connection via a long-running job. When importing users, with or without upsert, the `email_verified` is set to `false` when the email address is added or updated. Users must verify their email address. To avoid this behavior, set `email_verified` to `true` in the imported data.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateImportUsersRequestContent{
    Users: strings.NewReader(
        "",
    ),
    ConnectionID: "connection_id",
}
client.Jobs.UsersImports.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Jobs VerificationEmail
<details><summary><code>client.Jobs.VerificationEmail.Create(request) -> *management.CreateVerificationEmailResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Send an email to the specified user that asks them to click a link to [verify their email address](https://auth0.com/docs/email/custom#verification-email).

Note: You must have the `Status` toggle enabled for the verification email template for the email to be sent.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateVerificationEmailRequestContent{
    UserID: "user_id",
}
client.Jobs.VerificationEmail.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — user_id of the user to send the verification email to.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — client_id of the client (application). If no value provided, the global Client ID will be used.
    
</dd>
</dl>

<dl>
<dd>

**identity:** `*management.Identity` 
    
</dd>
</dl>

<dl>
<dd>

**organizationID:** `*string` — (Optional) Organization ID – the ID of the Organization. If provided, organization parameters will be made available to the email template and organization branding will be applied to the prompt. In addition, the redirect link in the prompt will include organization_id and organization_name query string parameters.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Jobs Errors
<details><summary><code>client.Jobs.Errors.Get(ID) -> *jobs.ErrorsGetResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve error details of a failed job.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Jobs.Errors.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the job.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Keys CustomSigning
<details><summary><code>client.Keys.CustomSigning.Get() -> *management.GetCustomSigningKeysResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get entire jwks representation of custom signing keys.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.CustomSigning.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.CustomSigning.Set(request) -> *management.SetCustomSigningKeysResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create or replace entire jwks representation of custom signing keys.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.SetCustomSigningKeysRequestContent{
    Keys: []*management.CustomSigningKeyJwk{
        &management.CustomSigningKeyJwk{
            Kty: management.CustomSigningKeyTypeEnumEc,
        },
    },
}
client.Keys.CustomSigning.Set(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**keys:** `[]*management.CustomSigningKeyJwk` — An array of custom public signing keys.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.CustomSigning.Delete() -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete entire jwks representation of custom signing keys.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.CustomSigning.Delete(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Keys Encryption
<details><summary><code>client.Keys.Encryption.List() -> *management.ListEncryptionKeyOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of all the encryption keys associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListEncryptionKeysRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Keys.Encryption.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Default value is 50, maximum value is 100.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Encryption.Create(request) -> *management.CreateEncryptionKeyResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create the new, pre-activated encryption key, without the key material.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateEncryptionKeyRequestContent{
    Type: management.CreateEncryptionKeyTypeCustomerProvidedRootKey,
}
client.Keys.Encryption.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**type_:** `management.CreateEncryptionKeyType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Encryption.Rekey() -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Perform rekeying operation on the key hierarchy.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.Encryption.Rekey(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Encryption.Get(Kid) -> *management.GetEncryptionKeyResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the encryption key with the given ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.Encryption.Get(
    context.TODO(),
    "kid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**kid:** `string` — Encryption key ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Encryption.Import(Kid, request) -> *management.ImportEncryptionKeyResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Import wrapped key material and activate encryption key.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ImportEncryptionKeyRequestContent{
    WrappedKey: "wrapped_key",
}
client.Keys.Encryption.Import(
    context.TODO(),
    "kid",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**kid:** `string` — Encryption key ID
    
</dd>
</dl>

<dl>
<dd>

**wrappedKey:** `string` — Base64 encoded ciphertext of key material wrapped by public wrapping key.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Encryption.Delete(Kid) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete the custom provided encryption key with the given ID and move back to using native encryption key.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.Encryption.Delete(
    context.TODO(),
    "kid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**kid:** `string` — Encryption key ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Encryption.CreatePublicWrappingKey(Kid) -> *management.CreateEncryptionKeyPublicWrappingResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create the public wrapping key to wrap your own encryption key material.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.Encryption.CreatePublicWrappingKey(
    context.TODO(),
    "kid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**kid:** `string` — Encryption key ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Keys NetworkACLs
<details><summary><code>client.Keys.NetworkACLs.List() -> *management.GetAllKeysNetworkACLsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all keys used to verify HTTP Message Signatures on Network ACL rules, ordered by creation time descending.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.NetworkACLs.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.NetworkACLs.Create(request) -> *management.CreateKeysNetworkACLsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new key used to verify HTTP Message Signatures on Network ACL rules.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateKeysNetworkACLsRequestContent{
    Name: "name",
    Alg: management.NetworkACLKeyAlgorithmEnumHmacSha256,
    Value: "value",
}
client.Keys.NetworkACLs.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — Customer-supplied label with no cryptographic meaning. Must be unique across all Network ACL keys for the tenant.
    
</dd>
</dl>

<dl>
<dd>

**alg:** `management.NetworkACLKeyAlgorithmEnum` 
    
</dd>
</dl>

<dl>
<dd>

**value:** `string` — Base64-encoded raw key material. Constraints on the decoded value depend on the algorithm specified. Currently only HMAC-SHA256 is supported.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.NetworkACLs.Get(ID) -> *management.NetworkACLKey</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a specific key used to verify HTTP Message Signatures on Network ACL rules.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.NetworkACLs.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the Network ACL Key to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.NetworkACLs.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a key used to verify HTTP Message Signatures on Network ACL rules
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.NetworkACLs.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the Network ACL Key to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Keys Signing
<details><summary><code>client.Keys.Signing.List() -> []*management.SigningKeys</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of all the application signing keys associated with your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.Signing.List(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Signing.Rotate() -> *management.RotateSigningKeysResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Rotate the application signing key of your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.Signing.Rotate(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Signing.Get(Kid) -> *management.GetSigningKeysResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details of the application signing key with the given ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.Signing.Get(
    context.TODO(),
    "kid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**kid:** `string` — Key id of the key to retrieve
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Keys.Signing.Revoke(Kid) -> *management.RevokedSigningKeysResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revoke the application signing key with the given ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Keys.Signing.Revoke(
    context.TODO(),
    "kid",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**kid:** `string` — Key id of the key to revoke
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations ClientGrants
<details><summary><code>client.Organizations.ClientGrants.List(ID) -> *management.ListOrganizationClientGrantsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationClientGrantsRequestParameters{
    Audience: management.String(
        "audience",
    ),
    ClientID: management.String(
        "client_id",
    ),
    GrantIDs: []*string{
        management.String(
            "grant_ids",
        ),
    },
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Organizations.ClientGrants.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**audience:** `*string` — Optional filter on audience of the client grant.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — Optional filter on client_id of the client grant.
    
</dd>
</dl>

<dl>
<dd>

**grantIDs:** `*string` — Optional filter on the ID of the client grant. Must be URL encoded and may be specified multiple times (max 10).<br /><b>e.g.</b> <i>../client-grants?grant_ids=id1&grant_ids=id2</i>
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.ClientGrants.Create(ID, request) -> *management.AssociateOrganizationClientGrantResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AssociateOrganizationClientGrantRequestContent{
    GrantID: "grant_id",
}
client.Organizations.ClientGrants.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**grantID:** `string` — A Client Grant ID to add to the organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.ClientGrants.Delete(ID, GrantID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.ClientGrants.Delete(
    context.TODO(),
    "id",
    "grant_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**grantID:** `string` — The Client Grant ID to remove from the organization
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Clients
<details><summary><code>client.Organizations.Clients.List(ID) -> *management.ListOrganizationClientsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List all clients associated with an organization, using checkpoint pagination.
<ul>
  <li>
    <b>Note</b>: The first time you call this endpoint, omit the <code>from</code> parameter. If there are more results, a <code>next</code> value is included in the response. You can use this for subsequent API calls. When <code>next</code> is no longer included in the response, no further results are remaining.
  </li>
</ul>
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationClientsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Organizations.Clients.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50. Values greater than the maximum of 100 are capped at 100.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Clients.Create(ID, request) -> management.CreateOrganizationClientsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Associate one or more clients with an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateOrganizationClientsRequestContent{
    Clients: []*management.CreateOrganizationClientRequestItem{
        &management.CreateOrganizationClientRequestItem{
            ClientID: "client_id",
            UseForMemberAccess: true,
        },
    },
}
client.Organizations.Clients.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**clients:** `[]*management.CreateOrganizationClientRequestItem` — List of clients to associate with the organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Clients.Delete(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove one or more client associations from an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteOrganizationClientsRequestContent{
    Clients: []string{
        "clients",
    },
}
client.Organizations.Clients.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**clients:** `[]string` — List of client IDs to disassociate from the organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Clients.Get(ID, ClientID) -> *management.GetOrganizationClientResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get a specific client association for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.Clients.Get(
    context.TODO(),
    "id",
    "client_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `string` — ID of the client association to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Clients.Update(ID, ClientID, request) -> *management.UpdateOrganizationClientResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update an organization client association.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateOrganizationClientRequestContent{}
client.Organizations.Clients.Update(
    context.TODO(),
    "id",
    "client_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `string` — ID of the client association to update.
    
</dd>
</dl>

<dl>
<dd>

**useForMemberAccess:** `*bool` — Whether this client is used for member access to the organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Connections
<details><summary><code>client.Organizations.Connections.List(ID) -> *management.ListOrganizationAllConnectionsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationAllConnectionsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    IsEnabled: management.Bool(
        true,
    ),
}
client.Organizations.Connections.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**isEnabled:** `*bool` — Filter connections by enabled status.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Connections.Create(ID, request) -> *management.CreateOrganizationAllConnectionResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateOrganizationAllConnectionRequestParameters{
    ConnectionID: "connection_id",
}
client.Organizations.Connections.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**organizationConnectionName:** `*string` — Name of the connection in the scope of this organization.
    
</dd>
</dl>

<dl>
<dd>

**assignMembershipOnLogin:** `*bool` — When true, all users that log in with this connection will be automatically granted membership in the organization. When false, users must be granted membership in the organization before logging in with this connection.
    
</dd>
</dl>

<dl>
<dd>

**showAsButton:** `*bool` — Determines whether a connection should be displayed on this organization’s login prompt. Only applicable for enterprise connections. Default: true.
    
</dd>
</dl>

<dl>
<dd>

**isSignupEnabled:** `*bool` — Determines whether organization signup should be enabled for this organization connection. Only applicable for database connections. Default: false.
    
</dd>
</dl>

<dl>
<dd>

**organizationAccessLevel:** `*management.OrganizationAccessLevelEnum` 
    
</dd>
</dl>

<dl>
<dd>

**organizationMemberAccessLevel:** `*management.OrganizationMemberAccessLevelEnum` 
    
</dd>
</dl>

<dl>
<dd>

**isEnabled:** `*bool` — Whether the connection is enabled for the organization.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `string` — Connection identifier.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Connections.Get(ID, ConnectionID) -> *management.GetOrganizationAllConnectionResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.Connections.Get(
    context.TODO(),
    "id",
    "connection_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `string` — Connection identifier.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Connections.Delete(ID, ConnectionID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.Connections.Delete(
    context.TODO(),
    "id",
    "connection_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `string` — Connection identifier.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Connections.Update(ID, ConnectionID, request) -> *management.UpdateOrganizationAllConnectionResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateOrganizationConnectionRequestParameters{}
client.Organizations.Connections.Update(
    context.TODO(),
    "id",
    "connection_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `string` — Connection identifier.
    
</dd>
</dl>

<dl>
<dd>

**organizationConnectionName:** `*string` — Name of the connection in the scope of this organization.
    
</dd>
</dl>

<dl>
<dd>

**assignMembershipOnLogin:** `*bool` — When true, all users that log in with this connection will be automatically granted membership in the organization. When false, users must be granted membership in the organization before logging in with this connection.
    
</dd>
</dl>

<dl>
<dd>

**showAsButton:** `*bool` — Determines whether a connection should be displayed on this organization’s login prompt. Only applicable for enterprise connections. Default: true.
    
</dd>
</dl>

<dl>
<dd>

**isSignupEnabled:** `*bool` — Determines whether organization signup should be enabled for this organization connection. Only applicable for database connections. Default: false.
    
</dd>
</dl>

<dl>
<dd>

**organizationAccessLevel:** `*management.OrganizationAccessLevelEnumWithNull` 
    
</dd>
</dl>

<dl>
<dd>

**organizationMemberAccessLevel:** `*management.OrganizationMemberAccessLevelEnumWithNull` 
    
</dd>
</dl>

<dl>
<dd>

**isEnabled:** `*bool` — Whether the connection is enabled for the organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations DiscoveryDomains
<details><summary><code>client.Organizations.DiscoveryDomains.List(ID) -> *management.ListOrganizationDiscoveryDomainsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve list of all organization discovery domains associated with the specified organization.
This endpoint is subject to eventual consistency; newly created, updated, or deleted discovery domains may not immediately appear in the response.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationDiscoveryDomainsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Organizations.DiscoveryDomains.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.DiscoveryDomains.Create(ID, request) -> *management.CreateOrganizationDiscoveryDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a new discovery domain for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateOrganizationDiscoveryDomainRequestContent{
    Domain: "domain",
}
client.Organizations.DiscoveryDomains.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**domain:** `string` — The domain name to associate with the organization e.g. acme.com.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.OrganizationDiscoveryDomainStatus` 
    
</dd>
</dl>

<dl>
<dd>

**useForOrganizationDiscovery:** `*bool` — Indicates whether this domain should be used for organization discovery.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.DiscoveryDomains.GetByName(ID, DiscoveryDomain) -> *management.GetOrganizationDiscoveryDomainByNameResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single organization discovery domain specified by domain name.
This endpoint is subject to eventual consistency; newly created, updated, or deleted discovery domains may not immediately appear in the response.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.DiscoveryDomains.GetByName(
    context.TODO(),
    "id",
    "discovery_domain",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**discoveryDomain:** `string` — Domain name of the discovery domain.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.DiscoveryDomains.Get(ID, DiscoveryDomainID) -> *management.GetOrganizationDiscoveryDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a single organization discovery domain specified by ID.
This endpoint is subject to eventual consistency; newly created, updated, or deleted discovery domains may not immediately appear in the response.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.DiscoveryDomains.Get(
    context.TODO(),
    "id",
    "discovery_domain_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**discoveryDomainID:** `string` — ID of the discovery domain.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.DiscoveryDomains.Delete(ID, DiscoveryDomainID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove a discovery domain from an organization. This action cannot be undone.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.DiscoveryDomains.Delete(
    context.TODO(),
    "id",
    "discovery_domain_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**discoveryDomainID:** `string` — ID of the discovery domain.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.DiscoveryDomains.Update(ID, DiscoveryDomainID, request) -> *management.UpdateOrganizationDiscoveryDomainResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update the verification status and/or use_for_organization_discovery for an organization discovery domain. The `status` field must be either `pending` or `verified`. The `use_for_organization_discovery` field can be `true` or `false` (default: `true`).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateOrganizationDiscoveryDomainRequestContent{}
client.Organizations.DiscoveryDomains.Update(
    context.TODO(),
    "id",
    "discovery_domain_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**discoveryDomainID:** `string` — ID of the discovery domain to update.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*management.OrganizationDiscoveryDomainStatus` 
    
</dd>
</dl>

<dl>
<dd>

**useForOrganizationDiscovery:** `*bool` — Indicates whether this domain should be used for organization discovery.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations EnabledConnections
<details><summary><code>client.Organizations.EnabledConnections.List(ID) -> *management.ListOrganizationConnectionsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a specific connection currently enabled for an Organization. Information returned includes details such as connection ID, name, strategy, and whether the connection automatically grants membership upon login.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationConnectionsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Organizations.EnabledConnections.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.EnabledConnections.Add(ID, request) -> *management.AddOrganizationConnectionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Enable a specific connection for a given Organization. To enable a connection, it must already exist within your tenant; connections cannot be created through this action.

[Connections](https://auth0.com/docs/authenticate/identity-providers) represent the relationship between Auth0 and a source of users. Available types of connections include database, enterprise, and social.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AddOrganizationConnectionRequestContent{
    ConnectionID: "connection_id",
}
client.Organizations.EnabledConnections.Add(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `string` — Single connection ID to add to the organization.
    
</dd>
</dl>

<dl>
<dd>

**assignMembershipOnLogin:** `*bool` — When true, all users that log in with this connection will be automatically granted membership in the organization. When false, users must be granted membership in the organization before logging in with this connection.
    
</dd>
</dl>

<dl>
<dd>

**isSignupEnabled:** `*bool` — Determines whether organization signup should be enabled for this organization connection. Only applicable for database connections. Default: false.
    
</dd>
</dl>

<dl>
<dd>

**showAsButton:** `*bool` — Determines whether a connection should be displayed on this organization’s login prompt. Only applicable for enterprise connections. Default: true.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.EnabledConnections.Get(ID, ConnectionID) -> *management.GetOrganizationConnectionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details about a specific connection currently enabled for an Organization. Information returned includes details such as connection ID, name, strategy, and whether the connection automatically grants membership upon login.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.EnabledConnections.Get(
    context.TODO(),
    "id",
    "connectionId",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `string` — Connection identifier.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.EnabledConnections.Delete(ID, ConnectionID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Disable a specific connection for an Organization. Once disabled, Organization members can no longer use that connection to authenticate. 

**Note**: This action does not remove the connection from your tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.EnabledConnections.Delete(
    context.TODO(),
    "id",
    "connectionId",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `string` — Connection identifier.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.EnabledConnections.Update(ID, ConnectionID, request) -> *management.UpdateOrganizationConnectionResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify the details of a specific connection currently enabled for an Organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateOrganizationConnectionRequestContent{}
client.Organizations.EnabledConnections.Update(
    context.TODO(),
    "id",
    "connectionId",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `string` — Connection identifier.
    
</dd>
</dl>

<dl>
<dd>

**assignMembershipOnLogin:** `*bool` — When true, all users that log in with this connection will be automatically granted membership in the organization. When false, users must be granted membership in the organization before logging in with this connection.
    
</dd>
</dl>

<dl>
<dd>

**isSignupEnabled:** `*bool` — Determines whether organization signup should be enabled for this organization connection. Only applicable for database connections. Default: false.
    
</dd>
</dl>

<dl>
<dd>

**showAsButton:** `*bool` — Determines whether a connection should be displayed on this organization’s login prompt. Only applicable for enterprise connections. Default: true.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Invitations
<details><summary><code>client.Organizations.Invitations.List(ID) -> *management.ListOrganizationInvitationsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve a detailed list of invitations sent to users for a specific Organization. The list includes details such as inviter and invitee information, invitation URLs, and dates of creation and expiration. To learn more about Organization invitations, review [Invite Organization Members](https://auth0.com/docs/manage-users/organizations/configure-organizations/invite-members).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationInvitationsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Sort: management.String(
        "sort",
    ),
}
client.Organizations.Invitations.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — When true, return results inside an object that also contains the start and limit.  When false (default), a direct array of results is returned.  We do not yet support returning the total invitations count.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false). Defaults to true.
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Field to sort by. Use field:order where order is 1 for ascending and -1 for descending Defaults to created_at:-1.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Invitations.Create(ID, request) -> *management.CreateOrganizationInvitationResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a user invitation for a specific Organization. Upon creation, the listed user receives an email inviting them to join the Organization. To learn more about Organization invitations, review [Invite Organization Members](https://auth0.com/docs/manage-users/organizations/configure-organizations/invite-members).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateOrganizationInvitationRequestContent{
    Inviter: &management.OrganizationInvitationInviter{
        Name: "name",
    },
    Invitee: &management.OrganizationInvitationInvitee{
        Email: "email",
    },
    ClientID: "client_id",
}
client.Organizations.Invitations.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**inviter:** `*management.OrganizationInvitationInviter` 
    
</dd>
</dl>

<dl>
<dd>

**invitee:** `*management.OrganizationInvitationInvitee` 
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `string` — Auth0 client ID. Used to resolve the application's login initiation endpoint.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `*string` — The id of the connection to force invitee to authenticate with.
    
</dd>
</dl>

<dl>
<dd>

**appMetadata:** `*management.AppMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**userMetadata:** `*management.UserMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**ttlSec:** `*int` — Number of seconds for which the invitation is valid before expiration. If unspecified or set to 0, this value defaults to 604800 seconds (7 days). Max value: 2592000 seconds (30 days).
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — List of roles IDs to associated with the user.
    
</dd>
</dl>

<dl>
<dd>

**sendInvitationEmail:** `*bool` — Whether the user will receive an invitation email (true) or no email (false), true by default
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Invitations.Get(ID, InvitationID) -> *management.GetOrganizationInvitationResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetOrganizationInvitationRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Organizations.Invitations.Get(
    context.TODO(),
    "id",
    "invitation_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**invitationID:** `string` — The id of the user invitation.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false). Defaults to true.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Invitations.Delete(ID, InvitationID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.Invitations.Delete(
    context.TODO(),
    "id",
    "invitation_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**invitationID:** `string` — The id of the user invitation.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Members
<details><summary><code>client.Organizations.Members.List(ID) -> *management.ListOrganizationMembersPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List organization members.
This endpoint is subject to eventual consistency. New users may not be immediately included in the response and deleted users may not be immediately removed from it.

- Use the `fields` parameter to optionally define the specific member details retrieved. If `fields` is left blank, all fields (except roles) are returned.
- Member roles are not sent by default. Use `fields=roles` to retrieve the roles assigned to each listed member. To use this parameter, you must include the `read:organization_member_roles` scope in the token. Only directly assigned roles are returned. To also include group-based role assignments, use `GET /api/v2/organizations/{id}/members/{user_id}/effective-roles`.

This endpoint supports two types of pagination:

- Offset pagination
- Checkpoint pagination

Checkpoint pagination must be used if you need to retrieve more than 1000 organization members.

**Checkpoint Pagination**

To search by checkpoint, use the following parameters: - from: Optional id from which to start selection. - take: The total amount of entries to retrieve when using the from parameter. Defaults to 50. Note: The first time you call this endpoint using Checkpoint Pagination, you should omit the `from` parameter. If there are more results, a `next` value will be included in the response. You can use this for subsequent API calls. When `next` is no longer included in the response, this indicates there are no more pages remaining.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationMembersRequestParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Organizations.Members.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Members.Create(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Set one or more existing users as members of a specific [Organization](https://auth0.com/docs/manage-users/organizations).

To add a user to an Organization through this action, the user must already exist in your tenant. If a user does not yet exist, you can [invite them to create an account](https://auth0.com/docs/manage-users/organizations/configure-organizations/invite-members), manually create them through the Auth0 Dashboard, or use the Management API.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateOrganizationMemberRequestContent{
    Members: []string{
        "members",
    },
}
client.Organizations.Members.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**members:** `[]string` — List of user IDs to add to the organization as members.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Members.Delete(ID, request) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteOrganizationMembersRequestContent{
    Members: []string{
        "members",
    },
}
client.Organizations.Members.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**members:** `[]string` — List of user IDs to remove from the organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations OrganizationTemplate
<details><summary><code>client.Organizations.OrganizationTemplate.Get(ID) -> *management.OrganizationTemplate</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the organization template assigned to a specific organization. Returns the template object if one is explicitly assigned, or a 404 if no template is assigned.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.OrganizationTemplate.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.OrganizationTemplate.AssignOrganizationTemplate(ID, TemplateID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assign an Organization Template to an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.OrganizationTemplate.AssignOrganizationTemplate(
    context.TODO(),
    "id",
    "template_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` — The ID of the organization template to assign.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.OrganizationTemplate.UnassignOrganizationTemplate(ID, TemplateID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove an Organization Template assignment from an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Organizations.OrganizationTemplate.UnassignOrganizationTemplate(
    context.TODO(),
    "id",
    "template_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` — The ID of the organization template to unassign.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Groups
<details><summary><code>client.Organizations.Groups.List(OrganizationID) -> *management.ListOrganizationGroupsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the groups that are assigned to the specified organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationGroupsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Organizations.Groups.List(
    context.TODO(),
    "organization_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**organizationID:** `string` — ID of the organization
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Groups Roles
<details><summary><code>client.Organizations.Groups.Roles.List(OrganizationID, GroupID) -> *management.ListOrganizationGroupRolesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the roles assigned to the specified group in the context of an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationGroupRolesRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Organizations.Groups.Roles.List(
    context.TODO(),
    "organization_id",
    "group_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**organizationID:** `string` — ID of the organization
    
</dd>
</dl>

<dl>
<dd>

**groupID:** `string` — ID of the group
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Groups.Roles.Create(OrganizationID, GroupID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assign one or more roles to a specified group in the context of an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateOrganizationGroupRolesRequestContent{
    Roles: []string{
        "roles",
    },
}
client.Organizations.Groups.Roles.Create(
    context.TODO(),
    "organization_id",
    "group_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**organizationID:** `string` — ID of the organization
    
</dd>
</dl>

<dl>
<dd>

**groupID:** `string` — ID of the group
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — Array of role IDs to assign to organization group.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Groups.Roles.Delete(OrganizationID, GroupID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unassign one or more roles from a specified group in the context of an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteOrganizationGroupRolesRequestContent{
    Roles: []string{
        "roles",
    },
}
client.Organizations.Groups.Roles.Delete(
    context.TODO(),
    "organization_id",
    "group_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**organizationID:** `string` — ID of the organization
    
</dd>
</dl>

<dl>
<dd>

**groupID:** `string` — ID of the group
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — Array of role IDs to delete from organization group.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Members EffectiveRoles
<details><summary><code>client.Organizations.Members.EffectiveRoles.List(ID, UserID) -> *management.ListOrganizationMemberEffectiveRolesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the roles assigned to an organization member directly or through group membership.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationMemberEffectiveRolesRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Organizations.Members.EffectiveRoles.List(
    context.TODO(),
    "id",
    "user_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — ID of the user to list effective roles for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Members Roles
<details><summary><code>client.Organizations.Members.Roles.List(ID, UserID) -> *management.ListOrganizationMemberRolesOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve detailed list of roles assigned to a given user within the context of a specific Organization. 

Users can be members of multiple Organizations with unique roles assigned for each membership. This action only returns the roles associated with the specified Organization; any roles assigned to the user within other Organizations are not included.

**Note**: Returns only direct role assignments for this member. To also include group-based role assignments, use `GET /api/v2/organizations/{id}/members/{user_id}/effective-roles`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationMemberRolesRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Organizations.Members.Roles.List(
    context.TODO(),
    "id",
    "user_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — ID of the user to associate roles with.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Members.Roles.Assign(ID, UserID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assign one or more [roles](https://auth0.com/docs/manage-users/access-control/rbac) to a user to determine their access for a specific Organization.

Users can be members of multiple Organizations with unique roles assigned for each membership. This action assigns roles to a user only for the specified Organization. Roles cannot be assigned to a user across multiple Organizations in the same call.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AssignOrganizationMemberRolesRequestContent{
    Roles: []string{
        "roles",
    },
}
client.Organizations.Members.Roles.Assign(
    context.TODO(),
    "id",
    "user_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — ID of the user to associate roles with.
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — List of roles IDs to associated with the user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Organizations.Members.Roles.Delete(ID, UserID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove one or more Organization-specific [roles](https://auth0.com/docs/manage-users/access-control/rbac) from a given user.

Users can be members of multiple Organizations with unique roles assigned for each membership. This action removes roles from a user in relation to the specified Organization. Roles assigned to the user within a different Organization cannot be managed in the same call.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteOrganizationMemberRolesRequestContent{
    Roles: []string{
        "roles",
    },
}
client.Organizations.Members.Roles.Delete(
    context.TODO(),
    "id",
    "user_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — User ID of the organization member to remove roles from.
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — List of roles IDs associated with the organization member to remove.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Members EffectiveRoles Sources Groups
<details><summary><code>client.Organizations.Members.EffectiveRoles.Sources.Groups.List(ID, UserID) -> *management.ListOrganizationMemberRoleSourceGroupsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the groups which grant the org member a given role.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationMemberRoleSourceGroupsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    RoleID: "role_id",
}
client.Organizations.Members.EffectiveRoles.Sources.Groups.List(
    context.TODO(),
    "id",
    "user_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Organization identifier.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — ID of the user to list role source groups for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**roleID:** `string` — The role ID to get group sources for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Roles Members
<details><summary><code>client.Organizations.Roles.Members.List(ID, RoleID) -> *management.ListOrganizationRoleMembersResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List the organization members assigned a specific role within the context of an organization.
<ul>
  <li>
    <b>Note</b>: Returns only members with direct role assignments. For groups assigned to this role within the organization, use <code>GET /api/v2/organizations/{organization_id}/roles/{role_id}/groups</code>.
  </li>
</ul>
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationRoleMembersRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Organizations.Roles.Members.List(
    context.TODO(),
    "id",
    "role_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**roleID:** `string` — ID of the role to retrieve the assigned members for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50. Values above the maximum permitted size are capped.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false). Defaults to true.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Organizations Roles Groups
<details><summary><code>client.Organizations.Roles.Groups.List(OrganizationID, RoleID) -> *management.ListOrganizationRoleGroupsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the list of groups assigned to a role in the context of an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListOrganizationRoleGroupsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Organizations.Roles.Groups.List(
    context.TODO(),
    "organization_id",
    "role_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**organizationID:** `string` — ID of the organization.
    
</dd>
</dl>

<dl>
<dd>

**roleID:** `string` — ID of the role.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Prompts Rendering
<details><summary><code>client.Prompts.Rendering.List() -> *management.ListAculsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get render setting configurations for all screens.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListAculsRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    Prompt: management.String(
        "prompt",
    ),
    Screen: management.String(
        "screen",
    ),
    RenderingMode: management.AculRenderingModeEnumAdvanced.Ptr(),
}
client.Prompts.Rendering.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (default: true) or excluded (false).
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Maximum value is 100, default value is 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total configuration count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**prompt:** `*string` — Name of the prompt to filter by
    
</dd>
</dl>

<dl>
<dd>

**screen:** `*string` — Name of the screen to filter by
    
</dd>
</dl>

<dl>
<dd>

**renderingMode:** `*management.AculRenderingModeEnum` — Rendering mode to filter by
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Prompts.Rendering.BulkUpdate(request) -> *management.BulkUpdateAculResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Learn more about [configuring render settings](https://auth0.com/docs/customize/login-pages/advanced-customizations/getting-started/configure-acul-screens) for advanced customization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.BulkUpdateAculRequestContent{
    Configs: []*management.AculConfigsItem{
        &management.AculConfigsItem{
            Prompt: management.PromptGroupNameEnumLogin,
            Screen: management.ScreenGroupNameEnumLogin,
        },
    },
}
client.Prompts.Rendering.BulkUpdate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**configs:** `management.AculConfigs` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Prompts.Rendering.Get(Prompt, Screen) -> *management.GetAculResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get render settings for a screen.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Prompts.Rendering.Get(
    context.TODO(),
    management.PromptGroupNameEnumLogin.Ptr(),
    management.ScreenGroupNameEnumLogin.Ptr(),
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**prompt:** `*management.PromptGroupNameEnum` — Name of the prompt
    
</dd>
</dl>

<dl>
<dd>

**screen:** `*management.ScreenGroupNameEnum` — Name of the screen
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Prompts.Rendering.Update(Prompt, Screen, request) -> *management.UpdateAculResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Learn more about [configuring render settings](https://auth0.com/docs/customize/login-pages/advanced-customizations/getting-started/configure-acul-screens) for advanced customization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateAculRequestContent{}
client.Prompts.Rendering.Update(
    context.TODO(),
    management.PromptGroupNameEnumLogin.Ptr(),
    management.ScreenGroupNameEnumLogin.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**prompt:** `*management.PromptGroupNameEnum` — Name of the prompt
    
</dd>
</dl>

<dl>
<dd>

**screen:** `*management.ScreenGroupNameEnum` — Name of the screen
    
</dd>
</dl>

<dl>
<dd>

**renderingMode:** `*management.AculRenderingModeEnum` — Rendering mode
    
</dd>
</dl>

<dl>
<dd>

**contextConfiguration:** `*management.AculContextConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**defaultHeadTagsDisabled:** `*bool` — Override Universal Login default head tags
    
</dd>
</dl>

<dl>
<dd>

**usePageTemplate:** `*bool` — Use page template with ACUL
    
</dd>
</dl>

<dl>
<dd>

**headTags:** `[]*management.AculHeadTag` — An array of head tags
    
</dd>
</dl>

<dl>
<dd>

**filters:** `*management.AculFilters` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Prompts CustomText
<details><summary><code>client.Prompts.CustomText.Get(Prompt, Language) -> management.GetCustomTextsByLanguageResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve custom text for a specific prompt and language.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Prompts.CustomText.Get(
    context.TODO(),
    management.PromptGroupNameEnumLogin.Ptr(),
    management.PromptLanguageEnumAm.Ptr(),
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**prompt:** `*management.PromptGroupNameEnum` — Name of the prompt.
    
</dd>
</dl>

<dl>
<dd>

**language:** `*management.PromptLanguageEnum` — Language to update.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Prompts.CustomText.Set(Prompt, Language, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Set custom text for a specific prompt. Existing texts will be overwritten.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := map[string]any{
    "key": "value",
}
client.Prompts.CustomText.Set(
    context.TODO(),
    management.PromptGroupNameEnumLogin.Ptr(),
    management.PromptLanguageEnumAm.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**prompt:** `*management.PromptGroupNameEnum` — Name of the prompt.
    
</dd>
</dl>

<dl>
<dd>

**language:** `*management.PromptLanguageEnum` — Language to update.
    
</dd>
</dl>

<dl>
<dd>

**request:** `management.SetsCustomTextsByLanguageRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Prompts Partials
<details><summary><code>client.Prompts.Partials.Get(Prompt) -> management.GetPartialsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get template partials for a prompt
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Prompts.Partials.Get(
    context.TODO(),
    management.PartialGroupsEnumLogin.Ptr(),
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**prompt:** `*management.PartialGroupsEnum` — Name of the prompt.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Prompts.Partials.Set(Prompt, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Set template partials for a prompt
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := map[string]any{
    "key": "value",
}
client.Prompts.Partials.Set(
    context.TODO(),
    management.PartialGroupsEnumLogin.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**prompt:** `*management.PartialGroupsEnum` — Name of the prompt.
    
</dd>
</dl>

<dl>
<dd>

**request:** `management.SetPartialsRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## RiskAssessments Settings
<details><summary><code>client.RiskAssessments.Settings.Get() -> *management.GetRiskAssessmentsSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Gets the tenant settings for risk assessments
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.RiskAssessments.Settings.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RiskAssessments.Settings.Update(request) -> *management.UpdateRiskAssessmentsSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the tenant settings for risk assessments
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateRiskAssessmentsSettingsRequestContent{
    Enabled: true,
}
client.RiskAssessments.Settings.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**enabled:** `bool` — Whether or not risk assessment is enabled.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## RiskAssessments Settings NewDevice
<details><summary><code>client.RiskAssessments.Settings.NewDevice.Get() -> *management.GetRiskAssessmentsSettingsNewDeviceResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Gets the risk assessment settings for the new device assessor
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.RiskAssessments.Settings.NewDevice.Get(
    context.TODO(),
)
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.RiskAssessments.Settings.NewDevice.Update(request) -> *management.UpdateRiskAssessmentsSettingsNewDeviceResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the risk assessment settings for the new device assessor
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateRiskAssessmentsSettingsNewDeviceRequestContent{
    RememberFor: 1,
}
client.RiskAssessments.Settings.NewDevice.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**rememberFor:** `int` — Length of time to remember devices for, in days.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Roles Groups
<details><summary><code>client.Roles.Groups.Get(ID) -> *management.ListRoleGroupsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the groups to which the specified role is assigned.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListRoleGroupsParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Roles.Groups.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the role (service-generated).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Groups.Create(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assign one or more groups to a specified role.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AssignRoleGroupsRequestContent{
    Groups: []string{
        "groups",
    },
}
client.Roles.Groups.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the role (service-generated).
    
</dd>
</dl>

<dl>
<dd>

**groups:** `[]string` — Array of group IDs to assign to the role.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Groups.Delete(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unassign one or more groups from a specified role.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteRoleGroupsRequestContent{
    Groups: []string{
        "groups",
    },
}
client.Roles.Groups.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — Unique identifier for the role (service-generated).
    
</dd>
</dl>

<dl>
<dd>

**groups:** `[]string` — Array of group IDs to remove from the role.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Roles Permissions
<details><summary><code>client.Roles.Permissions.List(ID) -> *management.ListRolePermissionsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve detailed list (name, description, resource server) of permissions granted by a specified user role.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListRolePermissionsRequestParameters{
    PerPage: management.Int(
        1,
    ),
    Page: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Roles.Permissions.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the role to list granted permissions.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Permissions.Add(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Add one or more [permissions](https://auth0.com/docs/manage-users/access-control/configure-core-rbac/manage-permissions) to a specified user role.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AddRolePermissionsRequestContent{
    Permissions: []*management.PermissionRequestPayload{
        &management.PermissionRequestPayload{
            ResourceServerIdentifier: "resource_server_identifier",
            PermissionName: "permission_name",
        },
    },
}
client.Roles.Permissions.Add(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the role to add permissions to.
    
</dd>
</dl>

<dl>
<dd>

**permissions:** `[]*management.PermissionRequestPayload` — array of resource_server_identifier, permission_name pairs.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Permissions.Delete(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove one or more [permissions](https://auth0.com/docs/manage-users/access-control/configure-core-rbac/manage-permissions) from a specified user role.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteRolePermissionsRequestContent{
    Permissions: []*management.PermissionRequestPayload{
        &management.PermissionRequestPayload{
            ResourceServerIdentifier: "resource_server_identifier",
            PermissionName: "permission_name",
        },
    },
}
client.Roles.Permissions.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the role to remove permissions from.
    
</dd>
</dl>

<dl>
<dd>

**permissions:** `[]*management.PermissionRequestPayload` — array of resource_server_identifier, permission_name pairs.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Roles Users
<details><summary><code>client.Roles.Users.List(ID) -> *management.ListRoleUsersPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve list of users associated with a specific role. For Dashboard instructions, review [View Users Assigned to Roles](https://auth0.com/docs/manage-users/access-control/configure-core-rbac/roles/view-users-assigned-to-roles).

**Note**: Returns only users with direct role assignments. For groups assigned to this role, use `GET /api/v2/roles/{id}/groups`.

This endpoint supports two types of pagination:

- Offset pagination
- Checkpoint pagination

Checkpoint pagination must be used if you need to retrieve more than 1000 organization members.

**Checkpoint Pagination**

To search by checkpoint, use the following parameters:

- `from`: Optional id from which to start selection.
- `take`: The total amount of entries to retrieve when using the from parameter. Defaults to 50.

**Note**: The first time you call this endpoint using checkpoint pagination, omit the `from` parameter. If there are more results, a `next` value is included in the response. You can use this for subsequent API calls. When `next` is no longer included in the response, no pages are remaining.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListRoleUsersRequestParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Roles.Users.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the role to retrieve a list of users associated with.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Roles.Users.Assign(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assign one or more users to an existing user role. To learn more, review [Role-Based Access Control](https://auth0.com/docs/manage-users/access-control/rbac).

**Note**: New roles cannot be created through this action.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AssignRoleUsersRequestContent{
    Users: []string{
        "users",
    },
}
client.Roles.Users.Assign(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the role to assign users to.
    
</dd>
</dl>

<dl>
<dd>

**users:** `[]string` — user_id's of the users to assign the role to.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## SelfServiceProfiles CustomText
<details><summary><code>client.SelfServiceProfiles.CustomText.List(ID, Language, Page) -> management.ListSelfServiceProfileCustomTextResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves text customizations for a given self-service profile, language and Self-Service Enterprise Configuration flow page.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.SelfServiceProfiles.CustomText.List(
    context.TODO(),
    "id",
    management.SelfServiceProfileCustomTextLanguageEnumEn.Ptr(),
    management.SelfServiceProfileCustomTextPageEnumGetStarted.Ptr(),
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the self-service profile.
    
</dd>
</dl>

<dl>
<dd>

**language:** `*management.SelfServiceProfileCustomTextLanguageEnum` — The language of the custom text.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*management.SelfServiceProfileCustomTextPageEnum` — The page where the custom text is shown.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SelfServiceProfiles.CustomText.Set(ID, Language, Page, request) -> management.SetSelfServiceProfileCustomTextResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates text customizations for a given self-service profile, language and Self-Service Enterprise Configuration flow page.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := map[string]string{
    "key": "value",
}
client.SelfServiceProfiles.CustomText.Set(
    context.TODO(),
    "id",
    management.SelfServiceProfileCustomTextLanguageEnumEn.Ptr(),
    management.SelfServiceProfileCustomTextPageEnumGetStarted.Ptr(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the self-service profile.
    
</dd>
</dl>

<dl>
<dd>

**language:** `*management.SelfServiceProfileCustomTextLanguageEnum` — The language of the custom text.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*management.SelfServiceProfileCustomTextPageEnum` — The page where the custom text is shown.
    
</dd>
</dl>

<dl>
<dd>

**request:** `management.SetSelfServiceProfileCustomTextRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## SelfServiceProfiles SSOTicket
<details><summary><code>client.SelfServiceProfiles.SSOTicket.Create(ID, request) -> *management.CreateSelfServiceProfileSSOTicketResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an access ticket to initiate the Self-Service Enterprise Configuration flow using a self-service profile.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateSelfServiceProfileSSOTicketRequestContent{}
client.SelfServiceProfiles.SSOTicket.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The id of the self-service profile to retrieve
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `*string` — If provided, this will allow editing of the provided connection during the Self-Service Enterprise Configuration flow
    
</dd>
</dl>

<dl>
<dd>

**connectionConfig:** `*management.SelfServiceProfileSSOTicketConnectionConfig` 
    
</dd>
</dl>

<dl>
<dd>

**enabledClients:** `[]string` — List of client_ids that the connection will be enabled for.
    
</dd>
</dl>

<dl>
<dd>

**enabledOrganizations:** `[]*management.SelfServiceProfileSSOTicketEnabledOrganization` — List of organizations that the connection will be enabled for.
    
</dd>
</dl>

<dl>
<dd>

**ttlSec:** `*int` — Number of seconds for which the ticket is valid before expiration. If unspecified or set to 0, this value defaults to 432000 seconds (5 days).
    
</dd>
</dl>

<dl>
<dd>

**domainAliasesConfig:** `*management.SelfServiceProfileSSOTicketDomainAliasesConfig` 
    
</dd>
</dl>

<dl>
<dd>

**provisioningConfig:** `*management.SelfServiceProfileSSOTicketProvisioningConfig` 
    
</dd>
</dl>

<dl>
<dd>

**useForOrganizationDiscovery:** `*bool` — Indicates whether a verified domain should be used for organization discovery during authentication.
    
</dd>
</dl>

<dl>
<dd>

**thirdPartyClientAccessConfig:** `*management.ThirdPartyClientAccessConfig` 
    
</dd>
</dl>

<dl>
<dd>

**universalLogoutConfig:** `*management.SelfServiceProfileSSOTicketUniversalLogoutConfig` 
    
</dd>
</dl>

<dl>
<dd>

**enabledFeatures:** `*management.SelfServiceProfileSSOTicketEnabledFeatures` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SelfServiceProfiles.SSOTicket.Revoke(ProfileID, ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revokes a Self-Service Enterprise Configuration access ticket and invalidates associated sessions. The ticket will no longer be accepted to initiate a Self-Service Enterprise Configuration session. If any users have already started a session through this ticket, their session will be terminated. Clients should expect a `202 Accepted` response upon successful processing, indicating that the request has been acknowledged and that the revocation is underway but may not be fully completed at the time of response. If the specified ticket does not exist, a `202 Accepted` response is also returned, signaling that no further action is required.
Clients should treat these `202` responses as an acknowledgment that the request has been accepted and is in progress, even if the ticket was not found.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.SelfServiceProfiles.SSOTicket.Revoke(
    context.TODO(),
    "profileId",
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**profileID:** `string` — The id of the self-service profile
    
</dd>
</dl>

<dl>
<dd>

**id:** `string` — The id of the ticket to revoke
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Tenants Settings
<details><summary><code>client.Tenants.Settings.Get() -> *management.GetTenantSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve tenant settings. A list of fields to include or exclude may also be specified.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetTenantSettingsRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
}
client.Tenants.Settings.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**fields:** `*string` — Comma-separated list of fields to include or exclude (based on value provided for include_fields) in the result. Leave empty to retrieve all fields.
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tenants.Settings.Update(request) -> *management.UpdateTenantSettingsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update settings for a tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateTenantSettingsRequestContent{}
client.Tenants.Settings.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**changePassword:** `*management.TenantSettingsPasswordPage` 
    
</dd>
</dl>

<dl>
<dd>

**deviceFlow:** `*management.TenantSettingsDeviceFlow` — Device Flow configuration.
    
</dd>
</dl>

<dl>
<dd>

**guardianMfaPage:** `*management.TenantSettingsGuardianPage` 
    
</dd>
</dl>

<dl>
<dd>

**defaultAudience:** `*string` — Default audience for API Authorization.
    
</dd>
</dl>

<dl>
<dd>

**defaultDirectory:** `*string` — Name of connection used for password grants at the `/token` endpoint. The following connection types are supported: LDAP, AD, Database Connections, Passwordless, Windows Azure Active Directory, ADFS.
    
</dd>
</dl>

<dl>
<dd>

**errorPage:** `*management.TenantSettingsErrorPage` 
    
</dd>
</dl>

<dl>
<dd>

**defaultTokenQuota:** `*management.DefaultTokenQuota` 
    
</dd>
</dl>

<dl>
<dd>

**flags:** `*management.TenantSettingsFlags` 
    
</dd>
</dl>

<dl>
<dd>

**friendlyName:** `*string` — Friendly name for this tenant.
    
</dd>
</dl>

<dl>
<dd>

**pictureURL:** `*string` — URL of logo to be shown for this tenant (recommended size: 150x150)
    
</dd>
</dl>

<dl>
<dd>

**supportEmail:** `*string` — End-user support email.
    
</dd>
</dl>

<dl>
<dd>

**supportURL:** `*string` — End-user support url.
    
</dd>
</dl>

<dl>
<dd>

**allowedLogoutURLs:** `[]string` — URLs that are valid to redirect to after logout from Auth0.
    
</dd>
</dl>

<dl>
<dd>

**sessionLifetime:** `*int` — Number of hours a session will stay valid.
    
</dd>
</dl>

<dl>
<dd>

**sessionLifetimeInMinutes:** `*int` — Number of minutes a session will stay valid. Cannot be specified together with `session_lifetime`.
    
</dd>
</dl>

<dl>
<dd>

**idleSessionLifetime:** `*int` — Number of hours for which a session can be inactive before the user must log in again.
    
</dd>
</dl>

<dl>
<dd>

**idleSessionLifetimeInMinutes:** `*int` — Number of minutes a session can be inactive before the user must log in again. Cannot be specified together with `idle_session_lifetime`.
    
</dd>
</dl>

<dl>
<dd>

**ephemeralSessionLifetime:** `*int` — Number of hours an ephemeral (non-persistent) session will stay valid.
    
</dd>
</dl>

<dl>
<dd>

**idleEphemeralSessionLifetime:** `*int` — Number of hours for which an ephemeral (non-persistent) session can be inactive before the user must log in again.
    
</dd>
</dl>

<dl>
<dd>

**ephemeralSessionLifetimeInMinutes:** `*int` — Number of minutes an ephemeral (non-persistent) session will stay valid. Cannot be specified together with `ephemeral_session_lifetime`.
    
</dd>
</dl>

<dl>
<dd>

**idleEphemeralSessionLifetimeInMinutes:** `*int` — Number of minutes an ephemeral (non-persistent) session can be inactive before the user must log in again. Cannot be specified together with `idle_ephemeral_session_lifetime`.
    
</dd>
</dl>

<dl>
<dd>

**sandboxVersion:** `*string` — Selected sandbox version for the extensibility environment
    
</dd>
</dl>

<dl>
<dd>

**legacySandboxVersion:** `*string` — Selected legacy sandbox version for the extensibility environment
    
</dd>
</dl>

<dl>
<dd>

**defaultRedirectionURI:** `*string` — The default absolute redirection uri, must be https
    
</dd>
</dl>

<dl>
<dd>

**enabledLocales:** `[]management.TenantSettingsSupportedLocalesEnum` — Supported locales for the user interface
    
</dd>
</dl>

<dl>
<dd>

**accessToken:** `*management.ResourceServerAccessToken` 
    
</dd>
</dl>

<dl>
<dd>

**securityHeaders:** `*management.TenantSettingsNullableSecurityHeaders` 
    
</dd>
</dl>

<dl>
<dd>

**sessionCookie:** `*management.SessionCookieSchema` 
    
</dd>
</dl>

<dl>
<dd>

**sessions:** `*management.TenantSettingsSessions` 
    
</dd>
</dl>

<dl>
<dd>

**oidcLogout:** `*management.TenantOidcLogoutSettings` 
    
</dd>
</dl>

<dl>
<dd>

**customizeMfaInPostloginAction:** `*bool` — Whether to enable flexible factors for MFA in the PostLogin action
    
</dd>
</dl>

<dl>
<dd>

**allowOrganizationNameInAuthenticationAPI:** `*bool` — Whether to accept an organization name instead of an ID on auth endpoints
    
</dd>
</dl>

<dl>
<dd>

**acrValuesSupported:** `[]string` — Supported ACR values
    
</dd>
</dl>

<dl>
<dd>

**mtls:** `*management.TenantSettingsMtls` 
    
</dd>
</dl>

<dl>
<dd>

**pushedAuthorizationRequestsSupported:** `*bool` — Enables the use of Pushed Authorization Requests
    
</dd>
</dl>

<dl>
<dd>

**authorizationResponseIssParameterSupported:** `*bool` — Supports iss parameter in authorization responses
    
</dd>
</dl>

<dl>
<dd>

**dpopStrictRefreshTokenBinding:** `*bool` — Enables strict DPoP refresh token binding per RFC 9449: all refresh tokens issued to public clients that present a DPoP proof are bound to the sender's key, and the binding is validated on every subsequent exchange. When disabled, DPoP refresh token binding may still apply for specific audiences for backwards compatibility.
    
</dd>
</dl>

<dl>
<dd>

**skipNonVerifiableCallbackURIConfirmationPrompt:** `*bool` 

Controls whether a confirmation prompt is shown during login flows when the redirect URI uses non-verifiable callback URIs (for example, a custom URI schema such as `myapp://`, or `localhost`).
If set to true, a confirmation prompt will not be shown. We recommend that this is set to false for improved protection from malicious apps.
See https://auth0.com/docs/secure/security-guidance/measures-against-app-impersonation for more information.
    
</dd>
</dl>

<dl>
<dd>

**resourceParameterProfile:** `*management.TenantSettingsResourceParameterProfile` 
    
</dd>
</dl>

<dl>
<dd>

**clientIDMetadataDocumentSupported:** `*bool` — Whether the authorization server supports retrieving client metadata from a client_id URL.
    
</dd>
</dl>

<dl>
<dd>

**clientIDMetadataDocumentDynamicRegistrationSupported:** `*bool` — Whether the authorization server supports registering clients dynamically from a client_id URL. Requires client_id_metadata_document_supported to be enabled.
    
</dd>
</dl>

<dl>
<dd>

**enableAiGuide:** `*bool` — Whether Auth0 Guide (AI-powered assistance) is enabled for this tenant.
    
</dd>
</dl>

<dl>
<dd>

**phoneConsolidatedExperience:** `*bool` — Whether Phone Consolidated Experience is enabled for this tenant.
    
</dd>
</dl>

<dl>
<dd>

**includeSessionMetadataInTenantLogs:** `*bool` — Whether session metadata is included in specific tenant logs (slo, oidc_backchannel_logout_failed, oidc_backchannel_logout_succeeded).
    
</dd>
</dl>

<dl>
<dd>

**dynamicClientRegistrationSecurityMode:** `*management.TenantSettingsDynamicClientRegistrationSecurityMode` 
    
</dd>
</dl>

<dl>
<dd>

**countryCodes:** `*management.TenantSettingsCountryCodes` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users AuthenticationMethods
<details><summary><code>client.Users.AuthenticationMethods.List(ID) -> *management.ListUserAuthenticationMethodsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve detailed list of authentication methods associated with a specified user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserAuthenticationMethodsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Users.AuthenticationMethods.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user in question.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0. Default is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Default is 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.AuthenticationMethods.Create(ID, request) -> *management.CreateUserAuthenticationMethodResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create an authentication method. Authentication methods created via this endpoint will be auto confirmed and should already have verification completed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateUserAuthenticationMethodRequestContent{
    Type: management.CreatedUserAuthenticationMethodTypeEnumPhone,
}
client.Users.AuthenticationMethods.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user to whom the new authentication method will be assigned.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `management.CreatedUserAuthenticationMethodTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A human-readable label to identify the authentication method.
    
</dd>
</dl>

<dl>
<dd>

**totpSecret:** `*string` — Base32 encoded secret for TOTP generation.
    
</dd>
</dl>

<dl>
<dd>

**phoneNumber:** `*string` — Applies to phone authentication methods only. The destination phone number used to send verification codes via text and voice.
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — Applies to email authentication methods only. The email address used to send verification messages.
    
</dd>
</dl>

<dl>
<dd>

**preferredAuthenticationMethod:** `*management.PreferredAuthenticationMethodEnum` 
    
</dd>
</dl>

<dl>
<dd>

**keyID:** `*string` — Applies to webauthn/passkey authentication methods only. The id of the credential.
    
</dd>
</dl>

<dl>
<dd>

**publicKey:** `*string` — Applies to webauthn/passkey authentication methods only. The public key, which is encoded as base64.
    
</dd>
</dl>

<dl>
<dd>

**aaguid:** `*string` — Applies to passkeys only. Authenticator Attestation Globally Unique Identifier
    
</dd>
</dl>

<dl>
<dd>

**relyingPartyIdentifier:** `*string` — Applies to webauthn authentication methods only. The relying party identifier.
    
</dd>
</dl>

<dl>
<dd>

**credentialDeviceType:** `*management.CredentialDeviceTypeEnum` 
    
</dd>
</dl>

<dl>
<dd>

**credentialBackedUp:** `*bool` — Applies to passkeys only. Whether the credential was backed up.
    
</dd>
</dl>

<dl>
<dd>

**identityUserID:** `*string` — Applies to passkeys only. The ID of the user identity linked with the authentication method.
    
</dd>
</dl>

<dl>
<dd>

**userAgent:** `*string` — Applies to passkeys only. The user-agent of the browser used to create the passkey.
    
</dd>
</dl>

<dl>
<dd>

**userHandle:** `*string` — Applies to passkeys only. The user handle of the user identity.
    
</dd>
</dl>

<dl>
<dd>

**transports:** `[]string` — Applies to passkeys only. The transports used by clients to communicate with the authenticator.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.AuthenticationMethods.Set(ID, request) -> []*management.SetUserAuthenticationMethodResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Replace the specified user <a href="https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors"> authentication methods</a> with supplied values.

    <b>Note</b>: Authentication methods supplied through this action do not iterate on existing methods. Instead, any methods passed will overwrite the user&#8217s existing settings.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := []*management.SetUserAuthenticationMethods{
    &management.SetUserAuthenticationMethods{
        Type: management.AuthenticationTypeEnumPhone,
    },
}
client.Users.AuthenticationMethods.Set(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user in question.
    
</dd>
</dl>

<dl>
<dd>

**request:** `management.SetUserAuthenticationMethodsRequestContent` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.AuthenticationMethods.DeleteAll(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove all authentication methods (i.e., enrolled MFA factors) from the specified user account. This action cannot be undone. 
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.AuthenticationMethods.DeleteAll(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user in question.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.AuthenticationMethods.Get(ID, AuthenticationMethodID) -> *management.GetUserAuthenticationMethodResponseContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.AuthenticationMethods.Get(
    context.TODO(),
    "id",
    "authentication_method_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user in question.
    
</dd>
</dl>

<dl>
<dd>

**authenticationMethodID:** `string` — The ID of the authentication methods in question.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.AuthenticationMethods.Delete(ID, AuthenticationMethodID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove the authentication method with the given ID from the specified user. For more information, review <a href="https://auth0.com/docs/secure/multi-factor-authentication/manage-mfa-auth0-apis/manage-authentication-methods-with-management-api">Manage Authentication Methods with Management API</a>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.AuthenticationMethods.Delete(
    context.TODO(),
    "id",
    "authentication_method_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user in question.
    
</dd>
</dl>

<dl>
<dd>

**authenticationMethodID:** `string` — The ID of the authentication method to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.AuthenticationMethods.Update(ID, AuthenticationMethodID, request) -> *management.UpdateUserAuthenticationMethodResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Modify the authentication method with the given ID from the specified user. For more information, review <a href="https://auth0.com/docs/secure/multi-factor-authentication/manage-mfa-auth0-apis/manage-authentication-methods-with-management-api">Manage Authentication Methods with Management API</a>.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateUserAuthenticationMethodRequestContent{}
client.Users.AuthenticationMethods.Update(
    context.TODO(),
    "id",
    "authentication_method_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — The ID of the user in question.
    
</dd>
</dl>

<dl>
<dd>

**authenticationMethodID:** `string` — The ID of the authentication method to update.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — A human-readable label to identify the authentication method.
    
</dd>
</dl>

<dl>
<dd>

**preferredAuthenticationMethod:** `*management.PreferredAuthenticationMethodEnum` — Preferred phone authentication method
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Authenticators
<details><summary><code>client.Users.Authenticators.DeleteAll(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove all authenticators registered to a given user ID, such as OTP, email, phone, and push-notification. This action cannot be undone. For more information, review [Manage Authentication Methods with Management API](https://auth0.com/docs/secure/multi-factor-authentication/manage-mfa-auth0-apis/manage-authentication-methods-with-management-api).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.Authenticators.DeleteAll(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to delete.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users ConnectedAccounts
<details><summary><code>client.Users.ConnectedAccounts.List(ID) -> *management.ListUserConnectedAccountsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all connected accounts associated with the user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetUserConnectedAccountsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Users.ConnectedAccounts.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to list connected accounts for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results to return.  Defaults to 10 with a maximum of 20
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users EffectivePermissions
<details><summary><code>client.Users.EffectivePermissions.List(ID) -> *management.ListUserEffectivePermissionsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the list of effective permissions for a user, taking into account permissions granted directly to the user, as well as those inherited through roles and group memberships.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserEffectivePermissionsRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    ResourceServerIdentifier: "resource_server_identifier",
}
client.Users.EffectivePermissions.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to retrieve the permissions for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**resourceServerIdentifier:** `string` — The identifier of the resource server for which to calculate user permissions.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users EffectiveRoles
<details><summary><code>client.Users.EffectiveRoles.List(ID) -> *management.ListUserEffectiveRolesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve detailed list of effective roles for a user, including roles assigned directly and through group memberships.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserEffectiveRolesRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Users.EffectiveRoles.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to list effective roles for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Enrollments
<details><summary><code>client.Users.Enrollments.Get(ID) -> []*management.UsersEnrollment</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve the first [multi-factor authentication](https://auth0.com/docs/secure/multi-factor-authentication/multi-factor-authentication-factors) enrollment that a specific user has confirmed.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.Enrollments.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to list enrollments for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Groups
<details><summary><code>client.Users.Groups.Get(ID) -> *management.GetUserGroupsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List all groups to which this user belongs.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.GetUserGroupsRequestParameters{
    Fields: management.String(
        "fields",
    ),
    IncludeFields: management.Bool(
        true,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Users.Groups.Get(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to list groups for.
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` — A comma separated list of fields to include or exclude (depending on include_fields) from the result, empty to retrieve all fields
    
</dd>
</dl>

<dl>
<dd>

**includeFields:** `*bool` — Whether specified fields are to be included (true) or excluded (false).
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default). The returned total reflects at most 1,000 results.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Identities
<details><summary><code>client.Users.Identities.Link(ID, request) -> []*management.UserIdentity</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Link two user accounts together forming a primary and secondary relationship. On successful linking, the endpoint returns the new array of the primary account identities.

Note: There are two ways of invoking the endpoint:

- With the authenticated primary account's JWT in the Authorization header, which has the `update:current_user_identities` scope:

  ```http
  POST /api/v2/users/PRIMARY_ACCOUNT_USER_ID/identities
  Authorization: "Bearer PRIMARY_ACCOUNT_JWT"
  {
    "link_with": "SECONDARY_ACCOUNT_JWT"
  }
  ```

  In this case, only the `link_with` param is required in the body, which also contains the JWT obtained upon the secondary account's authentication.

- With a token generated by the API V2 containing the `update:users` scope:

  ```http
  POST /api/v2/users/PRIMARY_ACCOUNT_USER_ID/identities
  Authorization: "Bearer YOUR_API_V2_TOKEN"
  {
    "provider": "SECONDARY_ACCOUNT_PROVIDER",
    "connection_id": "SECONDARY_ACCOUNT_CONNECTION_ID(OPTIONAL)",
    "user_id": "SECONDARY_ACCOUNT_USER_ID"
  }
  ```

  In this case you need to send `provider` and `user_id` in the body. Optionally you can also send the `connection_id` param which is suitable for identifying a particular database connection for the 'auth0' provider.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.LinkUserIdentityRequestContent{}
client.Users.Identities.Link(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the primary user account to link a second user account to.
    
</dd>
</dl>

<dl>
<dd>

**provider:** `*management.UserIdentityProviderEnum` — Identity provider of the secondary user account being linked.
    
</dd>
</dl>

<dl>
<dd>

**connectionID:** `*string` — connection_id of the secondary user account being linked when more than one `auth0` database provider exists.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*management.UserID` — user_id of the secondary user account being linked.
    
</dd>
</dl>

<dl>
<dd>

**linkWith:** `*string` — JWT for the secondary account being linked. If sending this parameter, `provider`, `user_id`, and `connection_id` must not be sent.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Identities.Delete(ID, Provider, UserID) -> management.DeleteUserIdentityResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Unlink a specific secondary account from a target user. This action requires the ID of both the target user and the secondary account. 

Unlinking the secondary account removes it from the identities array of the target user and creates a new standalone profile for the secondary account. To learn more, review [Unlink User Accounts](https://auth0.com/docs/manage-users/user-accounts/user-account-linking/unlink-user-accounts).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.Identities.Delete(
    context.TODO(),
    "id",
    management.UserIdentityProviderEnumAd.Ptr(),
    "user_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the primary user account.
    
</dd>
</dl>

<dl>
<dd>

**provider:** `*management.UserIdentityProviderEnum` — Identity provider name of the secondary linked account (e.g. `google-oauth2`).
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — ID of the secondary linked account (e.g. `123456789081523216417` part after the `|` in `google-oauth2|123456789081523216417`).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Logs
<details><summary><code>client.Users.Logs.List(ID) -> *management.UserListLogOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve log events for a specific user.

Note: For more information on all possible event types, their respective acronyms and descriptions, see <a href="https://auth0.com/docs/logs/log-event-type-codes">Log Event Type Codes</a>.

For more information on the list of fields that can be used in `sort`, see <a href="https://auth0.com/docs/logs/log-search-query-syntax#searchable-fields">Searchable Fields</a>.

Auth0 <a href="https://auth0.com/docs/logs/retrieve-log-events-using-mgmt-api#limitations">limits the number of logs</a> you can return by search criteria to 100 logs per request. Furthermore, you may only paginate through up to 1,000 search results. If you exceed this threshold, please redefine your search.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserLogsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    Sort: management.String(
        "sort",
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Users.Logs.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user of the logs to retrieve
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Paging is disabled if parameter not sent.
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Field to sort by. Use `fieldname:1` for ascending order and `fieldname:-1` for descending.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Multifactor
<details><summary><code>client.Users.Multifactor.InvalidateRememberBrowser(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Invalidate all remembered browsers across all [authentication factors](https://auth0.com/docs/multifactor-authentication) for a user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.Multifactor.InvalidateRememberBrowser(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to invalidate all remembered browsers and authentication factors for.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Multifactor.DeleteProvider(ID, Provider) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove a [multifactor](https://auth0.com/docs/multifactor-authentication) authentication configuration from a user's account. This forces the user to manually reconfigure the multi-factor provider.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.Multifactor.DeleteProvider(
    context.TODO(),
    "id",
    management.UserMultifactorProviderEnumDuo.Ptr(),
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to remove a multifactor configuration from.
    
</dd>
</dl>

<dl>
<dd>

**provider:** `*management.UserMultifactorProviderEnum` — The multi-factor provider. Supported values 'duo' or 'google-authenticator'
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Organizations
<details><summary><code>client.Users.Organizations.List(ID) -> *management.ListUserOrganizationsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve list of the specified user's current Organization memberships. User must be specified by user ID. For more information, review [Auth0 Organizations](https://auth0.com/docs/manage-users/organizations).

This endpoint supports two types of pagination:

- Offset pagination
- Checkpoint pagination

Checkpoint pagination must be used if you need to retrieve more than 1000 organizations.

**Checkpoint Pagination**

To search by checkpoint, use the following parameters:

- `from`: Optional id from which to start selection.
- `take`: The total number of entries to retrieve when using the `from` parameter. Defaults to 50.

**Note**: The first time you call this endpoint using checkpoint pagination, omit the `from` parameter. If there are more results, a `next` value is included in the response. You can use this for subsequent API calls. When `next` is no longer included in the response, no pages are remaining.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserOrganizationsRequestParameters{
    Page: management.Int(
        1,
    ),
    PerPage: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Users.Organizations.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to retrieve the organizations for.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Permissions
<details><summary><code>client.Users.Permissions.List(ID) -> *management.ListUserPermissionsOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve all permissions associated with the user.

**Note**: Returns only permissions from direct assignments and directly assigned roles. For permissions a user has via group-based role assignments, use `GET /api/v2/users/{id}/effective-permissions`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserPermissionsRequestParameters{
    PerPage: management.Int(
        1,
    ),
    Page: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Users.Permissions.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to retrieve the permissions for.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Permissions.Create(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assign permissions to a user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateUserPermissionsRequestContent{
    Permissions: []*management.PermissionRequestPayload{
        &management.PermissionRequestPayload{
            ResourceServerIdentifier: "resource_server_identifier",
            PermissionName: "permission_name",
        },
    },
}
client.Users.Permissions.Create(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to assign permissions to.
    
</dd>
</dl>

<dl>
<dd>

**permissions:** `[]*management.PermissionRequestPayload` — List of permissions to add to this user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Permissions.Delete(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove permissions from a user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteUserPermissionsRequestContent{
    Permissions: []*management.PermissionRequestPayload{
        &management.PermissionRequestPayload{
            ResourceServerIdentifier: "resource_server_identifier",
            PermissionName: "permission_name",
        },
    },
}
client.Users.Permissions.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to remove permissions from.
    
</dd>
</dl>

<dl>
<dd>

**permissions:** `[]*management.PermissionRequestPayload` — List of permissions to remove from this user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users RiskAssessments
<details><summary><code>client.Users.RiskAssessments.Clear(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Clear risk assessment assessors for a specific user
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ClearAssessorsRequestContent{
    Connection: "connection",
    Assessors: []management.AssessorsTypeEnum{
        management.AssessorsTypeEnumNewDevice,
    },
}
client.Users.RiskAssessments.Clear(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to clear assessors for.
    
</dd>
</dl>

<dl>
<dd>

**connection:** `string` — The name of the connection containing the user whose assessors should be cleared.
    
</dd>
</dl>

<dl>
<dd>

**assessors:** `[]management.AssessorsTypeEnum` — List of assessors to clear.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Roles
<details><summary><code>client.Users.Roles.List(ID) -> *management.ListUserRolesOffsetPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve detailed list of all user roles currently assigned to a user.

**Note**: This action retrieves all roles assigned to a user in the context of your whole tenant. To retrieve Organization-specific roles, use the following endpoint: [Get user roles assigned to an Organization member](https://auth0.com/docs/api/management/v2/organizations/get-organization-member-roles).

**Note**: Returns only direct role assignments. To also include group-based role assignments, use `GET /api/v2/users/{id}/effective-roles`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserRolesRequestParameters{
    PerPage: management.Int(
        1,
    ),
    Page: management.Int(
        1,
    ),
    IncludeTotals: management.Bool(
        true,
    ),
}
client.Users.Roles.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to list roles for.
    
</dd>
</dl>

<dl>
<dd>

**perPage:** `*int` — Number of results per page.
    
</dd>
</dl>

<dl>
<dd>

**page:** `*int` — Page index of the results to return. First page is 0.
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Roles.Assign(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Assign one or more existing user roles to a user. For more information, review [Role-Based Access Control](https://auth0.com/docs/manage-users/access-control/rbac).

**Note**: New roles cannot be created through this action. Additionally, this action is used to assign roles to a user in the context of your whole tenant. To assign roles in the context of a specific Organization, use the following endpoint: [Assign user roles to an Organization member](https://auth0.com/docs/api/management/v2/organizations/post-organization-member-roles).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.AssignUserRolesRequestContent{
    Roles: []string{
        "roles",
    },
}
client.Users.Roles.Assign(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to associate roles with.
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — List of roles IDs to associated with the user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Roles.Delete(ID, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Remove one or more specified user roles assigned to a user.

**Note**: This action removes a role from a user in the context of your whole tenant. If you want to unassign a role from a user in the context of a specific Organization, use the following endpoint: [Delete user roles from an Organization member](https://auth0.com/docs/api/management/v2/organizations/delete-organization-member-roles).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.DeleteUserRolesRequestContent{
    Roles: []string{
        "roles",
    },
}
client.Users.Roles.Delete(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to remove roles from.
    
</dd>
</dl>

<dl>
<dd>

**roles:** `[]string` — List of roles IDs to remove from the user.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users RefreshToken
<details><summary><code>client.Users.RefreshToken.List(UserID) -> *management.ListRefreshTokensPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details for a user's refresh tokens.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListRefreshTokensRequestParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Users.RefreshToken.List(
    context.TODO(),
    "user_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — ID of the user to get refresh tokens for
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — An optional cursor from which to start the selection (exclusive).
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.RefreshToken.Delete(UserID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete all refresh tokens for a user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.RefreshToken.Delete(
    context.TODO(),
    "user_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — ID of the user to get remove refresh tokens for
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users Sessions
<details><summary><code>client.Users.Sessions.List(UserID) -> *management.ListUserSessionsPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieve details for a user's sessions.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserSessionsRequestParameters{
    IncludeTotals: management.Bool(
        true,
    ),
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Users.Sessions.List(
    context.TODO(),
    "user_id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — ID of the user to get sessions for
    
</dd>
</dl>

<dl>
<dd>

**includeTotals:** `*bool` — Return results inside an object that contains the total result count (true) or as a direct array of results (false, default).
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — An optional cursor from which to start the selection (exclusive).
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Sessions.Delete(UserID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete all sessions for a user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Users.Sessions.Delete(
    context.TODO(),
    "user_id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — ID of the user to get sessions for
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users EffectivePermissions Sources Roles
<details><summary><code>client.Users.EffectivePermissions.Sources.Roles.List(ID) -> *management.ListUserEffectivePermissionRoleSourcesResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the roles which grant the user a given permission, including roles assigned directly to the user and those inherited through group memberships.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserEffectivePermissionRoleSourceRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
    ResourceServerIdentifier: "resource_server_identifier",
    PermissionName: "permission_name",
}
client.Users.EffectivePermissions.Sources.Roles.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to retrieve the permissions for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>

<dl>
<dd>

**resourceServerIdentifier:** `string` — The identifier of the resource server for which to calculate user permissions.
    
</dd>
</dl>

<dl>
<dd>

**permissionName:** `string` — Name of this permission
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users EffectiveRoles Sources Groups
<details><summary><code>client.Users.EffectiveRoles.Sources.Groups.List(ID) -> *management.ListUserRoleSourceGroupsResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the groups that grant a user a specific role.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListUserRoleSourceGroupsRequestParameters{
    RoleID: "role_id",
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.Users.EffectiveRoles.Sources.Groups.List(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the user to list role source groups for.
    
</dd>
</dl>

<dl>
<dd>

**roleID:** `string` — ID of the role to get source groups for.
    
</dd>
</dl>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## VerifiableCredentials Verification Templates
<details><summary><code>client.VerifiableCredentials.Verification.Templates.List() -> *management.ListVerifiableCredentialTemplatesPaginatedResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List verifiable credential templates.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.ListVerifiableCredentialTemplatesRequestParameters{
    From: management.String(
        "from",
    ),
    Take: management.Int(
        1,
    ),
}
client.VerifiableCredentials.Verification.Templates.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**from:** `*string` — Optional Id from which to start selection.
    
</dd>
</dl>

<dl>
<dd>

**take:** `*int` — Number of results per page. Defaults to 50.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.VerifiableCredentials.Verification.Templates.Create(request) -> *management.CreateVerifiableCredentialTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a verifiable credential template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.CreateVerifiableCredentialTemplateRequestContent{
    Name: "name",
    Type: "type",
    Dialect: "dialect",
    Presentation: &management.MdlPresentationRequest{
        OrgIso1801351MDl: &management.MdlPresentationRequestProperties{
            OrgIso1801351: &management.MdlPresentationProperties{},
        },
    },
    WellKnownTrustedIssuers: "well_known_trusted_issuers",
}
client.VerifiableCredentials.Verification.Templates.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**dialect:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**presentation:** `*management.MdlPresentationRequest` 
    
</dd>
</dl>

<dl>
<dd>

**customCertificateAuthority:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**wellKnownTrustedIssuers:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.VerifiableCredentials.Verification.Templates.Get(ID) -> *management.GetVerifiableCredentialTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get a verifiable credential template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.VerifiableCredentials.Verification.Templates.Get(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the template to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.VerifiableCredentials.Verification.Templates.Delete(ID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a verifiable credential template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.VerifiableCredentials.Verification.Templates.Delete(
    context.TODO(),
    "id",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the template to retrieve.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.VerifiableCredentials.Verification.Templates.Update(ID, request) -> *management.UpdateVerifiableCredentialTemplateResponseContent</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Update a verifiable credential template.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &management.UpdateVerifiableCredentialTemplateRequestContent{}
client.VerifiableCredentials.Verification.Templates.Update(
    context.TODO(),
    "id",
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**id:** `string` — ID of the template to retrieve.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**dialect:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**presentation:** `*management.MdlPresentationRequest` 
    
</dd>
</dl>

<dl>
<dd>

**wellKnownTrustedIssuers:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**version:** `*float64` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

