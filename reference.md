# Reference
## byo
<details><summary><code>client.Byo.StartByoInferenceSetup(request) -> *gosdk.ByoSetupResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ByoSetupRequest{
    SourceKind: gosdk.ByoSourceKindDatabricks,
}
client.Byo.StartByoInferenceSetup(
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

**sourceKind:** `*gosdk.ByoSourceKind` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Byo.GetByoInferenceStatus() -> *gosdk.ByoStatusResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Byo.GetByoInferenceStatus(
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

## CloudRoles
<details><summary><code>client.CloudRoles.ListCloudRoles() -> *gosdk.ListPageCloudRoleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListCloudRolesRequest{}
client.CloudRoles.ListCloudRoles(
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

**type_:** `*gosdk.CloudRoleType` — Filter by role type
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CloudRoles.CreateCloudRole(request) -> *gosdk.CloudRoleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CloudRoleCreate{
    Provider: gosdk.CloudProviderAws,
    RoleArn: "role_arn",
}
client.CloudRoles.CreateCloudRole(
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

**provider:** `*gosdk.CloudProvider` 
    
</dd>
</dl>

<dl>
<dd>

**roleArn:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sessionDurationSeconds:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*gosdk.CloudRoleType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CloudRoles.GetCloudRole(RoleID) -> *gosdk.CloudRoleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetCloudRoleRequest{
    RoleID: "role_id",
}
client.CloudRoles.GetCloudRole(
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

**roleID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CloudRoles.DeleteCloudRole(RoleID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteCloudRoleRequest{
    RoleID: "role_id",
}
client.CloudRoles.DeleteCloudRole(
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

**roleID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.CloudRoles.UpdateCloudRole(RoleID, request) -> *gosdk.CloudRoleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CloudRoleUpdate{
    RoleID: "role_id",
}
client.CloudRoles.UpdateCloudRole(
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

**roleID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**isEnabled:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**roleArn:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sessionDurationSeconds:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ComputeEvents
<details><summary><code>client.ComputeEvents.GetComputeEvent(CommandID) -> *gosdk.ComputeEventDetailResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetComputeEventRequest{
    CommandID: "command_id",
}
client.ComputeEvents.GetComputeEvent(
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

**commandID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## ContainerRegistries
<details><summary><code>client.ContainerRegistries.ListContainerRegistries() -> *gosdk.ListPageContainerRegistryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.ContainerRegistries.ListContainerRegistries(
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

<details><summary><code>client.ContainerRegistries.CreateContainerRegistry(request) -> *gosdk.ContainerRegistryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ContainerRegistryCreate{
    CloudRoleID: "cloud_role_id",
    Provider: gosdk.RegistryProviderEcr,
    Region: "region",
    RegistryHost: "registry_host",
}
client.ContainerRegistries.CreateContainerRegistry(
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

**cloudRoleID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**provider:** `*gosdk.RegistryProvider` 
    
</dd>
</dl>

<dl>
<dd>

**region:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**registryHost:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**repositoryPrefixes:** `[]string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ContainerRegistries.GetContainerRegistry(ID) -> *gosdk.ContainerRegistryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetContainerRegistryRequest{
    ID: "id",
}
client.ContainerRegistries.GetContainerRegistry(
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

**id:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ContainerRegistries.DeleteContainerRegistry(ID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteContainerRegistryRequest{
    ID: "id",
}
client.ContainerRegistries.DeleteContainerRegistry(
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

**id:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.ContainerRegistries.UpdateContainerRegistry(ID, request) -> *gosdk.ContainerRegistryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ContainerRegistryUpdate{
    ID: "id",
}
client.ContainerRegistries.UpdateContainerRegistry(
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

**id:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**cloudRoleID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**isEnabled:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**repositoryPrefixes:** `[]string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Credits
<details><summary><code>client.Credits.GetCreditBalance() -> *gosdk.CreditBalance</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Return the tenant's available prepaid credit balance in cents.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Credits.GetCreditBalance(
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

## Environments
<details><summary><code>client.Environments.ListEnvironments() -> *gosdk.ListPageEnvironmentListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListEnvironmentsRequest{}
client.Environments.ListEnvironments(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Environments.CreateEnvironment(request) -> *gosdk.EnvironmentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.EnvironmentCreate{
    Name: "name",
}
client.Environments.CreateEnvironment(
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

**entries:** `[]*gosdk.EnvironmentCreateEntriesItem` 
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Environments.GetEnvironment(EnvironmentRef) -> *gosdk.EnvironmentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetEnvironmentRequest{
    EnvironmentRef: "environment_ref",
}
client.Environments.GetEnvironment(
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

**environmentRef:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Environments.DeleteEnvironment(EnvironmentRef) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteEnvironmentRequest{
    EnvironmentRef: "environment_ref",
}
client.Environments.DeleteEnvironment(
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

**environmentRef:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Environments.UpdateEnvironment(EnvironmentRef, request) -> *gosdk.EnvironmentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.EnvironmentUpdate{
    EnvironmentRef: "environment_ref",
}
client.Environments.UpdateEnvironment(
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

**environmentRef:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**entries:** `[]*gosdk.EnvironmentUpdateEntriesItem` 
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Environments.SetDefaultEnvironment(EnvironmentRef) -> *gosdk.EnvironmentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.SetDefaultEnvironmentRequest{
    EnvironmentRef: "environment_ref",
}
client.Environments.SetDefaultEnvironment(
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

**environmentRef:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Environments.UnsetDefaultEnvironment(EnvironmentRef) -> *gosdk.EnvironmentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UnsetDefaultEnvironmentRequest{
    EnvironmentRef: "environment_ref",
}
client.Environments.UnsetDefaultEnvironment(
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

**environmentRef:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Factories
<details><summary><code>client.Factories.ListFactories() -> *gosdk.ListPageFactoryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Factories.ListFactories(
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

<details><summary><code>client.Factories.CreateFactory(request) -> *gosdk.FactoryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.FactoryCreate{
    Name: "name",
}
client.Factories.CreateFactory(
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

**key:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListTenantFactoryLineRuns() -> *gosdk.ListPageLineRunSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListTenantFactoryLineRunsRequest{}
client.Factories.ListTenantFactoryLineRuns(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lineName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**mine:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**waitingForAnswer:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListTenantFactoryLineRunFacets() -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListTenantFactoryLineRunFacetsRequest{}
client.Factories.ListTenantFactoryLineRunFacets(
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

**fields:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lineName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**mine:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**waitingForAnswer:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListTenantFactoryLines() -> *gosdk.ListPageLineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListTenantFactoryLinesRequest{}
client.Factories.ListTenantFactoryLines(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoriesOverview() -> *gosdk.FactoryOverview</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Factories.GetFactoriesOverview(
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

<details><summary><code>client.Factories.GetFactory(FactoryID) -> *gosdk.FactoryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryRequest{
    FactoryID: "factory_id",
}
client.Factories.GetFactory(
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

**factoryID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.UpdateFactory(FactoryID, request) -> *gosdk.FactoryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.FactoryUpdate{
    FactoryID: "factory_id",
}
client.Factories.UpdateFactory(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**color:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**key:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*gosdk.FactoryStatus` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ActivateFactory(FactoryID) -> *gosdk.FactoryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ActivateFactoryRequest{
    FactoryID: "factory_id",
}
client.Factories.ActivateFactory(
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

**factoryID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryAgentSessions(FactoryID) -> *gosdk.ListPageAgentSessionListItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryAgentSessionsRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryAgentSessions(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**since:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**includeSubagents:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**agentID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryAgentSession(FactoryID, SessionName) -> *gosdk.AgentSessionListItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryAgentSessionRequest{
    FactoryID: "factory_id",
    SessionName: "session_name",
    SandboxID: "sandbox_id",
}
client.Factories.GetFactoryAgentSession(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sessionName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sandboxID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sessionPath:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryAgentSessionEvents(FactoryID, SessionName) -> *gosdk.ListPageAgentSessionEventResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryAgentSessionEventsRequest{
    FactoryID: "factory_id",
    SessionName: "session_name",
    SandboxID: "sandbox_id",
}
client.Factories.GetFactoryAgentSessionEvents(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sessionName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sandboxID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sessionPath:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**includeDescendants:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**since:** `*time.Time` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryAgentTurn(FactoryID, TurnID) -> *gosdk.FactoryAgentTurnResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryAgentTurnRequest{
    FactoryID: "factory_id",
    TurnID: "turn_id",
}
client.Factories.GetFactoryAgentTurn(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**turnID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryAuditReports(FactoryID) -> *gosdk.ListPageAuditSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryAuditReportsRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryAuditReports(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**factory:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryAuditReport(FactoryID, RunID) -> *gosdk.AuditReport</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryAuditReportRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.GetFactoryAuditReport(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**segment:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DownloadFactoryAuditBundle(FactoryID, RunID) -> any</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DownloadFactoryAuditBundleRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.DownloadFactoryAuditBundle(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**segment:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.VerifyFactoryAuditSeal(FactoryID, RunID) -> *gosdk.AuditVerification</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.VerifyFactoryAuditSealRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.VerifyFactoryAuditSeal(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**segment:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryJobRuns(FactoryID) -> *gosdk.ListPageJobRunListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryJobRunsRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryJobRuns(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**jobName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryJobRunFacets(FactoryID) -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryJobRunFacetsRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryJobRunFacets(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**jobName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryJobRunByID(FactoryID, RunID) -> *gosdk.JobRunResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryJobRunByIDRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.GetFactoryJobRunByID(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryResourceJobs(FactoryID) -> *gosdk.ListPageJobListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryResourceJobsRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryResourceJobs(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryJob(FactoryID, Name) -> *gosdk.JobResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryJobRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.GetScopedFactoryJob(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeleteScopedFactoryJob(FactoryID, Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteScopedFactoryJobRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.DeleteScopedFactoryJob(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeployScopedFactoryJob(FactoryID, Name, request) -> *gosdk.JobVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeployScopedFactoryJobRequest{
    FactoryID: "factory_id",
    Name: "name",
    Body: &gosdk.JobDeployRequest{
        Manifest: &gosdk.JobManifestInput{
            Job: &gosdk.JobSection{
                Name: "name",
            },
            Run: &gosdk.RunSectionInput{
                Tasks: []*gosdk.TaskInput{
                    &gosdk.TaskInput{
                        Name: "name",
                        Steps: []*gosdk.TaskStepInput{
                            &gosdk.TaskStepInput{},
                        },
                    },
                },
            },
        },
    },
}
client.Factories.DeployScopedFactoryJob(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.JobDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListScopedFactoryJobRuns(FactoryID, Name) -> *gosdk.ListPageJobRunListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListScopedFactoryJobRunsRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.ListScopedFactoryJobRuns(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.TriggerScopedFactoryJobRun(FactoryID, Name, request) -> *gosdk.JobRunResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.TriggerScopedFactoryJobRunRequest{
    FactoryID: "factory_id",
    Name: "name",
    Body: &gosdk.JobRunCreate{},
}
client.Factories.TriggerScopedFactoryJobRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.JobRunCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryJobRun(FactoryID, Name, RunID) -> *gosdk.JobRunResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryJobRunRequest{
    FactoryID: "factory_id",
    Name: "name",
    RunID: "run_id",
}
client.Factories.GetScopedFactoryJobRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.StopScopedFactoryJobRun(FactoryID, Name, RunID, request) -> *gosdk.JobRunResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.StopScopedFactoryJobRunRequest{
    FactoryID: "factory_id",
    Name: "name",
    RunID: "run_id",
    Body: &gosdk.JobRunStopRequest{},
}
client.Factories.StopScopedFactoryJobRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.JobRunStopRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryJobSchedule(FactoryID, Name) -> *gosdk.JobScheduleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryJobScheduleRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.GetScopedFactoryJobSchedule(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeleteScopedFactoryJobSchedule(FactoryID, Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteScopedFactoryJobScheduleRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.DeleteScopedFactoryJobSchedule(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ValidateScopedFactoryJobManifest(FactoryID, Name, request) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ValidateScopedFactoryJobManifestRequest{
    FactoryID: "factory_id",
    Name: "name",
    Body: &gosdk.JobDeployRequest{
        Manifest: &gosdk.JobManifestInput{
            Job: &gosdk.JobSection{
                Name: "name",
            },
            Run: &gosdk.RunSectionInput{
                Tasks: []*gosdk.TaskInput{
                    &gosdk.TaskInput{
                        Name: "name",
                        Steps: []*gosdk.TaskStepInput{
                            &gosdk.TaskStepInput{},
                        },
                    },
                },
            },
        },
    },
}
client.Factories.ValidateScopedFactoryJobManifest(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.JobDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListScopedFactoryJobVersions(FactoryID, Name) -> *gosdk.ListPageJobVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListScopedFactoryJobVersionsRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.ListScopedFactoryJobVersions(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryJobVersion(FactoryID, Name, VersionID) -> *gosdk.JobVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryJobVersionRequest{
    FactoryID: "factory_id",
    Name: "name",
    VersionID: "version_id",
}
client.Factories.GetScopedFactoryJobVersion(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**versionID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryKnowledge(FactoryID) -> *gosdk.ListPageKnowledgeItemListResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryKnowledgeRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryKnowledge(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**level:** `*gosdk.KnowledgeLevel` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*gosdk.KnowledgeLevel` 
    
</dd>
</dl>

<dl>
<dd>

**tag:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**repository:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*gosdk.ListFactoryKnowledgeRequestSort` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.CreateFactoryKnowledge(FactoryID, request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CreateFactoryKnowledgeRequest{
    FactoryID: "factory_id",
    Body: &gosdk.KnowledgeItemCreate{
        Slug: "slug",
    },
}
client.Factories.CreateFactoryKnowledge(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.KnowledgeItemCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryKnowledgeFacets(FactoryID) -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryKnowledgeFacetsRequest{
    FactoryID: "factory_id",
    Fields: []*string{
        gosdk.String(
            "fields",
        ),
    },
}
client.Factories.ListFactoryKnowledgeFacets(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryKnowledgeTags(FactoryID) -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryKnowledgeTagsRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryKnowledgeTags(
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

**factoryID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.CreateFactoryKnowledgeMedia(FactoryID, request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.BodyCreateFactoryKnowledgeMedia{
    FactoryID: "factory_id",
    File: strings.NewReader(
        "",
    ),
    Item: "item",
}
client.Factories.CreateFactoryKnowledgeMedia(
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

**factoryID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryKnowledge(FactoryID, Identifier) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryKnowledgeRequest{
    FactoryID: "factory_id",
    Identifier: "identifier",
}
client.Factories.GetFactoryKnowledge(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeleteFactoryKnowledge(FactoryID, Identifier) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteFactoryKnowledgeRequest{
    FactoryID: "factory_id",
    Identifier: "identifier",
}
client.Factories.DeleteFactoryKnowledge(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.UpdateFactoryKnowledge(FactoryID, Identifier, request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UpdateFactoryKnowledgeRequest{
    FactoryID: "factory_id",
    Identifier: "identifier",
    Body: &gosdk.KnowledgeItemUpdate{},
}
client.Factories.UpdateFactoryKnowledge(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.KnowledgeItemUpdate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryKnowledgeContent(FactoryID, Identifier) -> any</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryKnowledgeContentRequest{
    FactoryID: "factory_id",
    Identifier: "identifier",
}
client.Factories.GetFactoryKnowledgeContent(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.PutFactoryKnowledgeContent(FactoryID, Identifier, request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.BodyPutFactoryKnowledgeContent{
    FactoryID: "factory_id",
    Identifier: "identifier",
    File: strings.NewReader(
        "",
    ),
}
client.Factories.PutFactoryKnowledgeContent(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.RestoreFactoryKnowledgeVersion(FactoryID, Identifier, request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RestoreFactoryKnowledgeVersionRequest{
    FactoryID: "factory_id",
    Identifier: "identifier",
    Body: &gosdk.KnowledgeRestoreRequest{
        VersionNumber: 1,
    },
}
client.Factories.RestoreFactoryKnowledgeVersion(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.KnowledgeRestoreRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryKnowledgeVersions(FactoryID, Identifier) -> *gosdk.ListPageKnowledgeVersionListResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryKnowledgeVersionsRequest{
    FactoryID: "factory_id",
    Identifier: "identifier",
}
client.Factories.ListFactoryKnowledgeVersions(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*gosdk.ListFactoryKnowledgeVersionsRequestSort` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryKnowledgeVersion(FactoryID, Identifier, VersionNumber) -> *gosdk.KnowledgeVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryKnowledgeVersionRequest{
    FactoryID: "factory_id",
    Identifier: "identifier",
    VersionNumber: 1,
}
client.Factories.GetFactoryKnowledgeVersion(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**versionNumber:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryKnowledgeVersionContent(FactoryID, Identifier, VersionNumber) -> any</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryKnowledgeVersionContentRequest{
    FactoryID: "factory_id",
    Identifier: "identifier",
    VersionNumber: 1,
}
client.Factories.GetFactoryKnowledgeVersionContent(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**versionNumber:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryLineRunsAcrossLines(FactoryID) -> *gosdk.ListPageLineRunSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryLineRunsAcrossLinesRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryLineRunsAcrossLines(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lineName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**mine:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**waitingForAnswer:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryResourceLineRunFacets(FactoryID) -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryResourceLineRunFacetsRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryResourceLineRunFacets(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**fields:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lineName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**mine:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**waitingForAnswer:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryResourceLatestLineRuns(FactoryID) -> *gosdk.ListPageLatestLineRunSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryResourceLatestLineRunsRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryResourceLatestLineRuns(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Sort order. Allowed: -line_created_at, line_created_at
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryLineRun(FactoryID, RunID) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryLineRunRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.GetScopedFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.RenameScopedFactoryLineRun(FactoryID, RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RenameScopedFactoryLineRunRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    Body: &gosdk.LineRunNameUpdate{
        Name: "name",
    },
}
client.Factories.RenameScopedFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunNameUpdate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.AskScopedFactoryLineRun(FactoryID, RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.AskScopedFactoryLineRunRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    Body: &gosdk.LineRunAskRequest{
        Message: "message",
    },
}
client.Factories.AskScopedFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunAskRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryLineRunConversation(FactoryID, RunID) -> *gosdk.LineRunConversation</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryLineRunConversationRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.GetScopedFactoryLineRunConversation(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryLineRunDebug(FactoryID, RunID) -> *gosdk.LineRunDebugResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryLineRunDebugRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.GetScopedFactoryLineRunDebug(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListScopedFactoryLineRunEvents(FactoryID, RunID) -> *gosdk.ListPageLineEventResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListScopedFactoryLineRunEventsRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.ListScopedFactoryLineRunEvents(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**afterSequence:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**eventTypes:** `[]string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.StopScopedFactoryChatReply(FactoryID, RunID) -> *gosdk.LineRunConversation</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.StopScopedFactoryChatReplyRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.StopScopedFactoryChatReply(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetMyFactoryLineRunMembership(FactoryID, RunID) -> *gosdk.CollaboratorMembership</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetMyFactoryLineRunMembershipRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.GetMyFactoryLineRunMembership(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.JoinFactoryLineRun(FactoryID, RunID) -> *gosdk.CollaboratorMembership</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.JoinFactoryLineRunRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.JoinFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.LeaveFactoryLineRun(FactoryID, RunID) -> *gosdk.CollaboratorMembership</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.LeaveFactoryLineRunRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
}
client.Factories.LeaveFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.PostScopedFactoryLineRunMessage(FactoryID, RunID, request) -> *gosdk.LineRunMessageAccepted</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.PostScopedFactoryLineRunMessageRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    Body: &gosdk.LineRunMessageCreate{},
}
client.Factories.PostScopedFactoryLineRunMessage(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunMessageCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.AskScopedFactoryLineRunQuestion(FactoryID, RunID, request) -> *gosdk.QuestionItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.AskScopedFactoryLineRunQuestionRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    Body: &gosdk.LineRunQuestionCreate{
        Questions: []*gosdk.LineChoiceQuestion{
            &gosdk.LineChoiceQuestion{
                ID: "id",
                Kind: gosdk.LineChoiceQuestionKindSingleChoice,
                Options: []*gosdk.QuestionOption{
                    &gosdk.QuestionOption{
                        ID: "id",
                        Label: "label",
                    },
                },
                Prompt: "prompt",
            },
        },
    },
}
client.Factories.AskScopedFactoryLineRunQuestion(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunQuestionCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DismissScopedFactoryLineRunQuestion(FactoryID, RunID, QuestionID) -> *gosdk.QuestionItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DismissScopedFactoryLineRunQuestionRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    QuestionID: "question_id",
}
client.Factories.DismissScopedFactoryLineRunQuestion(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**questionID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.RetryScopedFactoryLineRun(FactoryID, RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RetryScopedFactoryLineRunRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    Body: &gosdk.LineRunRetryRequest{},
}
client.Factories.RetryScopedFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunRetryRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.SteerScopedFactoryLineRun(FactoryID, RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.SteerScopedFactoryLineRunRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    Body: &gosdk.LineRunSteerRequest{},
}
client.Factories.SteerScopedFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunSteerRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.StopScopedFactoryLineRun(FactoryID, RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.StopScopedFactoryLineRunRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    Body: &gosdk.LineRunControlRequest{},
}
client.Factories.StopScopedFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunControlRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.PostScopedFactoryLineRunSurface(FactoryID, RunID, request) -> *gosdk.SurfaceEventResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.PostScopedFactoryLineRunSurfaceRequest{
    FactoryID: "factory_id",
    RunID: "run_id",
    Body: &gosdk.SurfaceOpenRequest{
        Label: "label",
        Sandbox: &gosdk.CanvasSandboxRef{
            Name: "name",
            Region: "region",
        },
        Target: &gosdk.SurfaceOpenRequestTarget{
            Knowledge: &gosdk.KnowledgeSurfaceTarget{
                Slug: "slug",
            },
        },
    },
}
client.Factories.PostScopedFactoryLineRunSurface(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.SurfaceOpenRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListFactoryResourceLines(FactoryID) -> *gosdk.ListPageLineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryResourceLinesRequest{
    FactoryID: "factory_id",
}
client.Factories.ListFactoryResourceLines(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryLine(FactoryID, Name) -> *gosdk.LineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryLineRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.GetScopedFactoryLine(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeleteScopedFactoryLine(FactoryID, Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteScopedFactoryLineRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.DeleteScopedFactoryLine(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.UpdateScopedFactoryLine(FactoryID, Name, request) -> *gosdk.LineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UpdateScopedFactoryLineRequest{
    FactoryID: "factory_id",
    Name: "name",
    Body: &gosdk.LineUpdate{},
}
client.Factories.UpdateScopedFactoryLine(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineUpdate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeployScopedFactoryLine(FactoryID, Name, request) -> *gosdk.LineVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeployScopedFactoryLineRequest{
    FactoryID: "factory_id",
    Name: "name",
    Body: &gosdk.LineDeployRequest{
        Manifest: &gosdk.LineManifestInput{
            Line: &gosdk.LineSection{
                Name: "name",
            },
            Stages: []*gosdk.LineStage{
                &gosdk.LineStage{
                    ID: "id",
                },
            },
        },
    },
}
client.Factories.DeployScopedFactoryLine(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListScopedFactoryLineRuns(FactoryID, Name) -> *gosdk.ListPageLineRunSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListScopedFactoryLineRunsRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.ListScopedFactoryLineRuns(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.TriggerScopedFactoryLineRun(FactoryID, Name, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.TriggerScopedFactoryLineRunRequest{
    FactoryID: "factory_id",
    Name: "name",
    Body: &gosdk.LineRunCreate{},
}
client.Factories.TriggerScopedFactoryLineRun(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetScopedFactoryLineSchedule(FactoryID, Name) -> *gosdk.LineScheduleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetScopedFactoryLineScheduleRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.GetScopedFactoryLineSchedule(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.UpsertScopedFactoryLineSchedule(FactoryID, Name, request) -> *gosdk.LineScheduleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UpsertScopedFactoryLineScheduleRequest{
    FactoryID: "factory_id",
    Name: "name",
    Body: &gosdk.LineScheduleUpdate{
        Cron: "cron",
    },
}
client.Factories.UpsertScopedFactoryLineSchedule(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineScheduleUpdate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeleteScopedFactoryLineSchedule(FactoryID, Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteScopedFactoryLineScheduleRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.DeleteScopedFactoryLineSchedule(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ValidateScopedFactoryLineManifest(FactoryID, Name, request) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ValidateScopedFactoryLineManifestRequest{
    FactoryID: "factory_id",
    Name: "name",
    Body: &gosdk.LineDeployRequest{
        Manifest: &gosdk.LineManifestInput{
            Line: &gosdk.LineSection{
                Name: "name",
            },
            Stages: []*gosdk.LineStage{
                &gosdk.LineStage{
                    ID: "id",
                },
            },
        },
    },
}
client.Factories.ValidateScopedFactoryLineManifest(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.ListScopedFactoryLineVersions(FactoryID, Name) -> *gosdk.ListPageLineVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListScopedFactoryLineVersionsRequest{
    FactoryID: "factory_id",
    Name: "name",
}
client.Factories.ListScopedFactoryLineVersions(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.GetFactoryLineSuggestions(Factory) -> *gosdk.ListPageLineSuggestionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryLineSuggestionsRequest{
    Factory: "factory",
}
client.Factories.GetFactoryLineSuggestions(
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

**factory:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeployFactoryLineSuggestions(Factory, request) -> *gosdk.LineSuggestionBatchResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.LineSuggestionBatchRequest{
    Factory: "factory",
    Lines: []*gosdk.LineSuggestionBatchItem{
        &gosdk.LineSuggestionBatchItem{
            Key: "key",
        },
    },
}
client.Factories.DeployFactoryLineSuggestions(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**lines:** `[]*gosdk.LineSuggestionBatchItem` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.DeployFactoryLineSuggestion(Factory, Key, request) -> *gosdk.LineSuggestionDeployResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeployFactoryLineSuggestionRequest{
    Factory: "factory",
    Key: "key",
    Body: &gosdk.LineSuggestionDeployRequest{},
}
client.Factories.DeployFactoryLineSuggestion(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**key:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineSuggestionDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factories.PreviewFactoryLineSuggestion(Factory, Key, request) -> *gosdk.LineSuggestionPreviewResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.PreviewFactoryLineSuggestionRequest{
    Factory: "factory",
    Key: "key",
    Body: &gosdk.LineSuggestionDeployRequest{},
}
client.Factories.PreviewFactoryLineSuggestion(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**key:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineSuggestionDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Agents
<details><summary><code>client.Agents.ListTenantConversationSummaries() -> *gosdk.ListPageConversationSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListTenantConversationSummariesRequest{}
client.Agents.ListTenantConversationSummaries(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**includeDeleted:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.AcknowledgeAgentChatRead(RunID, request) -> *gosdk.ConversationReadState</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ConversationReadRequest{
    RunID: "run_id",
    Version: 1,
}
client.Agents.AcknowledgeAgentChatRead(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**version:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.GetTenantAgentChatHistory(Factory) -> *gosdk.ListPageAgentChatHistoryItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetTenantAgentChatHistoryRequest{
    Factory: "factory",
}
client.Agents.GetTenantAgentChatHistory(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**includeDeleted:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.StartTenantAgentConversation(Factory, request) -> *gosdk.TenantAgentConversationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.TenantAgentConversationCreate{
    Factory: "factory",
    Harness: gosdk.TenantAgentConversationCreateHarnessCodex,
    Model: "model",
}
client.Agents.StartTenantAgentConversation(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**attachments:** `[]*gosdk.ChatAttachmentReference` 
    
</dd>
</dl>

<dl>
<dd>

**draft:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**effort:** `*gosdk.TenantAgentConversationCreateEffort` 
    
</dd>
</dl>

<dl>
<dd>

**harness:** `*gosdk.TenantAgentConversationCreateHarness` 
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**machine:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**message:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**model:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**modelProvider:** `*gosdk.TenantAgentConversationCreateModelProvider` 
    
</dd>
</dl>

<dl>
<dd>

**viewID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.DeleteTenantAgentChat(Factory, Region, SandboxName, SessionName) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteTenantAgentChatRequest{
    Factory: "factory",
    Region: "region",
    SandboxName: "sandbox_name",
    SessionName: "session_name",
}
client.Agents.DeleteTenantAgentChat(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**region:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sandboxName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sessionName:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.UpdateTenantAgentChat(Factory, Region, SandboxName, SessionName, request) -> *gosdk.AgentChatHistoryItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.AgentChatUpdate{
    Factory: "factory",
    Region: "region",
    SandboxName: "sandbox_name",
    SessionName: "session_name",
}
client.Agents.UpdateTenantAgentChat(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**region:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sandboxName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sessionName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.GetFactoryAgentSuggestions(Factory) -> *gosdk.ListPageAgentSuggestionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryAgentSuggestionsRequest{
    Factory: "factory",
}
client.Agents.GetFactoryAgentSuggestions(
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

**factory:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.ListFactoryAgents(Factory) -> *gosdk.ListPageAnnotatedUnionPromptAgentResponseScriptAgentResponseDecisionAgentResponseFieldInfoAnnotationNoneTypeRequiredTrueDiscriminatorType</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryAgentsRequest{
    Factory: "factory",
}
client.Agents.ListFactoryAgents(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*gosdk.ListFactoryAgentsRequestType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.CreateFactoryAgent(Factory, request) -> *gosdk.CreateFactoryAgentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CreateFactoryAgentRequest{
    Factory: "factory",
    Body: &gosdk.CreateFactoryAgentRequestBody{
        Decision: &gosdk.DecisionAgentCreate{
            Machine: "machine",
            Name: "name",
            Questions: map[string]*gosdk.DecisionAgentCreateQuestionsValue{
                "key": &gosdk.DecisionAgentCreateQuestionsValue{
                    Choice: &gosdk.DecisionChoiceQuestion{
                        Criteria: map[string]string{
                            "key": "value",
                        },
                        Instructions: "instructions",
                    },
                },
            },
        },
    },
}
client.Agents.CreateFactoryAgent(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.CreateFactoryAgentRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.ValidateFactoryAgent(Factory, request) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ValidateFactoryAgentRequest{
    Factory: "factory",
    Body: &gosdk.ValidateFactoryAgentRequestBody{
        Decision: &gosdk.DecisionAgentCreate{
            Machine: "machine",
            Name: "name",
            Questions: map[string]*gosdk.DecisionAgentCreateQuestionsValue{
                "key": &gosdk.DecisionAgentCreateQuestionsValue{
                    Choice: &gosdk.DecisionChoiceQuestion{
                        Criteria: map[string]string{
                            "key": "value",
                        },
                        Instructions: "instructions",
                    },
                },
            },
        },
    },
}
client.Agents.ValidateFactoryAgent(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.ValidateFactoryAgentRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.GetFactoryAgent(Factory, Name) -> *gosdk.GetFactoryAgentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryAgentRequest{
    Factory: "factory",
    Name: "name",
}
client.Agents.GetFactoryAgent(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.DeleteFactoryAgent(Factory, Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteFactoryAgentRequest{
    Factory: "factory",
    Name: "name",
}
client.Agents.DeleteFactoryAgent(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.UpdateFactoryAgent(Factory, Name, request) -> *gosdk.UpdateFactoryAgentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.AgentPatch{
    Factory: "factory",
    Name: "name",
}
client.Agents.UpdateFactoryAgent(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**color:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**commands:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**effort:** `*gosdk.AgentPatchEffort` 
    
</dd>
</dl>

<dl>
<dd>

**harness:** `*gosdk.AgentPatchHarness` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**inputKind:** `*gosdk.AgentPatchInputKind` 
    
</dd>
</dl>

<dl>
<dd>

**knowledge:** `[]*gosdk.KnowledgeBinding` 
    
</dd>
</dl>

<dl>
<dd>

**machine:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**mcp:** `[]*gosdk.AgentMcp` 
    
</dd>
</dl>

<dl>
<dd>

**model:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**modelProvider:** `*gosdk.AgentPatchModelProvider` 
    
</dd>
</dl>

<dl>
<dd>

**params:** `map[string]*gosdk.ParamSchema` 
    
</dd>
</dl>

<dl>
<dd>

**prompt:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**questions:** `map[string]*gosdk.AgentPatchQuestionsValue` 
    
</dd>
</dl>

<dl>
<dd>

**skills:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*gosdk.AgentPatchType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Agents.GetTenantAgentChatInputs(Factory, Name) -> *gosdk.AgentChatInputsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetTenantAgentChatInputsRequest{
    Factory: "factory",
    Name: "name",
}
client.Agents.GetTenantAgentChatInputs(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Changes
<details><summary><code>client.Changes.UpdateFactoryChangePhase(FactoryID, ChangeID, request) -> *gosdk.FactoryChangeState</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ChangePhaseUpdate{
    FactoryID: "factory_id",
    ChangeID: "change_id",
    ExpectedPhase: gosdk.ChangePhaseProposed,
    IdempotencyKey: "idempotency_key",
    Phase: gosdk.ChangePhaseProposed,
}
client.Changes.UpdateFactoryChangePhase(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**changeID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**expectedPhase:** `*gosdk.ChangePhase` 
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**phase:** `*gosdk.ChangePhase` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Events
<details><summary><code>client.Events.EmitFactoryEvent(FactoryID, request) -> *gosdk.IsloCloudEventOutput</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.EventEmitRequest{
    FactoryID: "factory_id",
    Data: map[string]any{
        "key": "value",
    },
    IdempotencyKey: "idempotency_key",
    Type: "type",
}
client.Events.EmitFactoryEvent(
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

**factoryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**data:** `map[string]any` 
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Machines
<details><summary><code>client.Machines.ListFactoryMachines(Factory) -> *gosdk.ListPageMachineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryMachinesRequest{
    Factory: "factory",
}
client.Machines.ListFactoryMachines(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Machines.CreateFactoryMachine(Factory, request) -> *gosdk.MachineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.MachineCreate{
    Factory: "factory",
    Name: "name",
}
client.Machines.CreateFactoryMachine(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**baseSnapshot:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**capabilities:** `[]*gosdk.MachineCreateCapabilitiesItem` 
    
</dd>
</dl>

<dl>
<dd>

**diskGb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**environment:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**gatewayProfile:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**level:** `*gosdk.MachineCreateLevel` 
    
</dd>
</dl>

<dl>
<dd>

**lifecycle:** `*gosdk.LifecyclePolicy` 
    
</dd>
</dl>

<dl>
<dd>

**memoryMb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**platform:** `*gosdk.MachineCreatePlatform` 
    
</dd>
</dl>

<dl>
<dd>

**repos:** `[]*gosdk.MachineRepo` 
    
</dd>
</dl>

<dl>
<dd>

**schedule:** `*gosdk.MachineSchedule` 
    
</dd>
</dl>

<dl>
<dd>

**vcpus:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Machines.GetFactoryMachineActivity(Factory) -> *gosdk.MachineActivity</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryMachineActivityRequest{
    Factory: "factory",
}
client.Machines.GetFactoryMachineActivity(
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

**factory:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Machines.GetFactoryMachine(Factory, Name) -> *gosdk.MachineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryMachineRequest{
    Factory: "factory",
    Name: "name",
}
client.Machines.GetFactoryMachine(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Machines.DeleteFactoryMachine(Factory, Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteFactoryMachineRequest{
    Factory: "factory",
    Name: "name",
}
client.Machines.DeleteFactoryMachine(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Machines.UpdateFactoryMachine(Factory, Name, request) -> *gosdk.MachineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.MachineUpdate{
    Factory: "factory",
    Name: "name",
}
client.Machines.UpdateFactoryMachine(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**baseSnapshot:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**capabilities:** `[]*gosdk.MachineUpdateCapabilitiesItem` 
    
</dd>
</dl>

<dl>
<dd>

**diskGb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**environment:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**gatewayProfile:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**level:** `*gosdk.MachineUpdateLevel` 
    
</dd>
</dl>

<dl>
<dd>

**lifecycle:** `*gosdk.LifecyclePolicy` 
    
</dd>
</dl>

<dl>
<dd>

**memoryMb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**platform:** `*gosdk.MachineUpdatePlatform` 
    
</dd>
</dl>

<dl>
<dd>

**repos:** `[]*gosdk.MachineRepo` 
    
</dd>
</dl>

<dl>
<dd>

**schedule:** `*gosdk.MachineSchedule` 
    
</dd>
</dl>

<dl>
<dd>

**vcpus:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Machines.BuildFactoryMachine(Factory, Name, request) -> *gosdk.MachineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.BuildFactoryMachineRequest{
    Factory: "factory",
    Name: "name",
    Body: &gosdk.MachineBuildRequest{},
}
client.Machines.BuildFactoryMachine(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.MachineBuildRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Machines.ListFactoryMachineBuilds(Factory, Name) -> *gosdk.ListPageMachineBuild</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryMachineBuildsRequest{
    Factory: "factory",
    Name: "name",
}
client.Machines.ListFactoryMachineBuilds(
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

**factory:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## factory
<details><summary><code>client.Factory.ListFactoryLineRuns() -> *gosdk.ListPageLineRunSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryLineRunsRequest{}
client.Factory.ListFactoryLineRuns(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Sort by created_at (default), completed_at, stopped_at, started_at, or asked_at. Prefix with - for descending; missing times fall back to creation time (stopped_at first falls back to completed_at).
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lineName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**mine:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**waitingForAnswer:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.ListFactoryLineRunFacets() -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryLineRunFacetsRequest{
    Fields: []*string{
        gosdk.String(
            "fields",
        ),
    },
}
client.Factory.ListFactoryLineRunFacets(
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

**fields:** `*string` — Facet fields to return (e.g. line_name, status)
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lineName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**mine:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**waitingForAnswer:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.ListFactoryLatestLineRuns() -> *gosdk.ListPageLatestLineRunSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryLatestLineRunsRequest{}
client.Factory.ListFactoryLatestLineRuns(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Sort order. Allowed: -line_created_at, line_created_at
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.GetFactoryLineRun(RunID) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryLineRunRequest{
    RunID: "run_id",
}
client.Factory.GetFactoryLineRun(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.RenameFactoryLineRun(RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RenameFactoryLineRunRequest{
    RunID: "run_id",
    Body: &gosdk.LineRunNameUpdate{
        Name: "name",
    },
}
client.Factory.RenameFactoryLineRun(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunNameUpdate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.AskFactoryLineRun(RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.AskFactoryLineRunRequest{
    RunID: "run_id",
    Body: &gosdk.LineRunAskRequest{
        Message: "message",
    },
}
client.Factory.AskFactoryLineRun(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunAskRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.GetFactoryLineRunConversation(RunID) -> *gosdk.LineRunConversation</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryLineRunConversationRequest{
    RunID: "run_id",
}
client.Factory.GetFactoryLineRunConversation(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.GetFactoryLineRunDebug(RunID) -> *gosdk.LineRunDebugResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Per-stage and per-step diagnostics for one line run, including the last failed stage attempt's first failing step, each step's exit code and output tails, and the sandbox environment each stage ran in.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryLineRunDebugRequest{
    RunID: "run_id",
}
client.Factory.GetFactoryLineRunDebug(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.ListFactoryLineRunEvents(RunID) -> *gosdk.ListPageLineEventResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryLineRunEventsRequest{
    RunID: "run_id",
}
client.Factory.ListFactoryLineRunEvents(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**afterSequence:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**eventTypes:** `[]string` — Restrict the timeline to these event types
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.StopFactoryChatReply(RunID) -> *gosdk.LineRunConversation</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.StopFactoryChatReplyRequest{
    RunID: "run_id",
}
client.Factory.StopFactoryChatReply(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.GetMyTenantLineRunMembership(RunID) -> *gosdk.CollaboratorMembership</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetMyTenantLineRunMembershipRequest{
    RunID: "run_id",
}
client.Factory.GetMyTenantLineRunMembership(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.JoinTenantLineRun(RunID) -> *gosdk.CollaboratorMembership</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.JoinTenantLineRunRequest{
    RunID: "run_id",
}
client.Factory.JoinTenantLineRun(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.LeaveTenantLineRun(RunID) -> *gosdk.CollaboratorMembership</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.LeaveTenantLineRunRequest{
    RunID: "run_id",
}
client.Factory.LeaveTenantLineRun(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.PostFactoryLineRunMessage(RunID, request) -> *gosdk.LineRunMessageAccepted</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.PostFactoryLineRunMessageRequest{
    RunID: "run_id",
    Body: &gosdk.LineRunMessageCreate{},
}
client.Factory.PostFactoryLineRunMessage(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunMessageCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.AskFactoryLineRunQuestion(RunID, request) -> *gosdk.QuestionItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.AskFactoryLineRunQuestionRequest{
    RunID: "run_id",
    Body: &gosdk.LineRunQuestionCreate{
        Questions: []*gosdk.LineChoiceQuestion{
            &gosdk.LineChoiceQuestion{
                ID: "id",
                Kind: gosdk.LineChoiceQuestionKindSingleChoice,
                Options: []*gosdk.QuestionOption{
                    &gosdk.QuestionOption{
                        ID: "id",
                        Label: "label",
                    },
                },
                Prompt: "prompt",
            },
        },
    },
}
client.Factory.AskFactoryLineRunQuestion(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunQuestionCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.DismissFactoryLineRunQuestion(RunID, QuestionID) -> *gosdk.QuestionItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DismissFactoryLineRunQuestionRequest{
    RunID: "run_id",
    QuestionID: "question_id",
}
client.Factory.DismissFactoryLineRunQuestion(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**questionID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.RetryFactoryLineRun(RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RetryFactoryLineRunRequest{
    RunID: "run_id",
    Body: &gosdk.LineRunRetryRequest{},
}
client.Factory.RetryFactoryLineRun(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunRetryRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.SteerFactoryLineRun(RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.SteerFactoryLineRunRequest{
    RunID: "run_id",
    Body: &gosdk.LineRunSteerRequest{},
}
client.Factory.SteerFactoryLineRun(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunSteerRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.StopFactoryLineRun(RunID, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.StopFactoryLineRunRequest{
    RunID: "run_id",
    Body: &gosdk.LineRunControlRequest{},
}
client.Factory.StopFactoryLineRun(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.LineRunControlRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.PostFactoryLineRunSurface(RunID, request) -> *gosdk.SurfaceEventResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.PostFactoryLineRunSurfaceRequest{
    RunID: "run_id",
    Body: &gosdk.SurfaceOpenRequest{
        Label: "label",
        Sandbox: &gosdk.CanvasSandboxRef{
            Name: "name",
            Region: "region",
        },
        Target: &gosdk.SurfaceOpenRequestTarget{
            Knowledge: &gosdk.KnowledgeSurfaceTarget{
                Slug: "slug",
            },
        },
    },
}
client.Factory.PostFactoryLineRunSurface(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.SurfaceOpenRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.ListFactoryLines() -> *gosdk.ListPageLineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryLinesRequest{}
client.Factory.ListFactoryLines(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.GetFactoryLine(Name) -> *gosdk.LineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryLineRequest{
    Name: "name",
}
client.Factory.GetFactoryLine(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.DeleteFactoryLine(Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteFactoryLineRequest{
    Name: "name",
}
client.Factory.DeleteFactoryLine(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.UpdateFactoryLine(Name, request) -> *gosdk.LineResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UpdateFactoryLineRequest{
    Name: "name",
    Body: &gosdk.LineUpdate{},
}
client.Factory.UpdateFactoryLine(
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

**request:** `*gosdk.LineUpdate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.DeployFactoryLine(Name, request) -> *gosdk.LineVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeployFactoryLineRequest{
    Name: "name",
    Body: &gosdk.LineDeployRequest{
        Manifest: &gosdk.LineManifestInput{
            Line: &gosdk.LineSection{
                Name: "name",
            },
            Stages: []*gosdk.LineStage{
                &gosdk.LineStage{
                    ID: "id",
                },
            },
        },
    },
}
client.Factory.DeployFactoryLine(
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

**request:** `*gosdk.LineDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.ListFactoryLineRunsForLine(Name) -> *gosdk.ListPageLineRunSummary</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryLineRunsForLineRequest{
    Name: "name",
}
client.Factory.ListFactoryLineRunsForLine(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.TriggerFactoryLineRun(Name, request) -> *gosdk.LineRunDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.TriggerFactoryLineRunRequest{
    Name: "name",
    Body: &gosdk.LineRunCreate{},
}
client.Factory.TriggerFactoryLineRun(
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

**request:** `*gosdk.LineRunCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.GetFactoryLineSchedule(Name) -> *gosdk.LineScheduleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetFactoryLineScheduleRequest{
    Name: "name",
}
client.Factory.GetFactoryLineSchedule(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.UpsertFactoryLineSchedule(Name, request) -> *gosdk.LineScheduleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UpsertFactoryLineScheduleRequest{
    Name: "name",
    Body: &gosdk.LineScheduleUpdate{
        Cron: "cron",
    },
}
client.Factory.UpsertFactoryLineSchedule(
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

**request:** `*gosdk.LineScheduleUpdate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.DeleteFactoryLineSchedule(Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteFactoryLineScheduleRequest{
    Name: "name",
}
client.Factory.DeleteFactoryLineSchedule(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.ValidateFactoryLineManifest(Name, request) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ValidateFactoryLineManifestRequest{
    Name: "name",
    Body: &gosdk.LineDeployRequest{
        Manifest: &gosdk.LineManifestInput{
            Line: &gosdk.LineSection{
                Name: "name",
            },
            Stages: []*gosdk.LineStage{
                &gosdk.LineStage{
                    ID: "id",
                },
            },
        },
    },
}
client.Factory.ValidateFactoryLineManifest(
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

**request:** `*gosdk.LineDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Factory.ListFactoryLineVersions(Name) -> *gosdk.ListPageLineVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListFactoryLineVersionsRequest{
    Name: "name",
}
client.Factory.ListFactoryLineVersions(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## gateway-profiles
<details><summary><code>client.GatewayProfiles.ListGatewayProfiles() -> *gosdk.ListPageGatewayProfileResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.GatewayProfiles.ListGatewayProfiles(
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

<details><summary><code>client.GatewayProfiles.CreateGatewayProfile(request) -> *gosdk.GatewayProfileResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GatewayProfileCreate{
    Name: "name",
}
client.GatewayProfiles.CreateGatewayProfile(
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

**cloudRole:** `*string` — Cloud role public ID (UUID)
    
</dd>
</dl>

<dl>
<dd>

**defaultAction:** `*gosdk.GatewayAction` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**integrationPolicy:** `*gosdk.GatewayProfileCreateIntegrationPolicy` 
    
</dd>
</dl>

<dl>
<dd>

**internetEnabled:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.GatewayProfiles.GetGatewayProfile(ProfileID) -> *gosdk.GatewayProfileDetailResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get a gateway profile with rules by profile ID or name.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetGatewayProfileRequest{
    ProfileID: "profile_id",
}
client.GatewayProfiles.GetGatewayProfile(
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

**profileID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.GatewayProfiles.DeleteGatewayProfile(ProfileID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteGatewayProfileRequest{
    ProfileID: "profile_id",
}
client.GatewayProfiles.DeleteGatewayProfile(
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

**profileID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.GatewayProfiles.UpdateGatewayProfile(ProfileID, request) -> *gosdk.GatewayProfileResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GatewayProfileUpdate{
    ProfileID: "profile_id",
}
client.GatewayProfiles.UpdateGatewayProfile(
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

**profileID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**cloudRole:** `*string` — Cloud role public ID (UUID), empty string to unset
    
</dd>
</dl>

<dl>
<dd>

**defaultAction:** `*gosdk.GatewayAction` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**integrationPolicy:** `*gosdk.GatewayProfileUpdateIntegrationPolicy` — Omit to leave unchanged; send {"mode": "all"} to allow all integrations
    
</dd>
</dl>

<dl>
<dd>

**internetEnabled:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.GatewayProfiles.CreateGatewayRule(ProfileID, request) -> *gosdk.GatewayRuleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GatewayRuleCreate{
    ProfileID: "profile_id",
    HostPattern: "host_pattern",
}
client.GatewayProfiles.CreateGatewayRule(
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

**profileID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**acknowledgeTLSPassthrough:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**action:** `*gosdk.GatewayAction` 
    
</dd>
</dl>

<dl>
<dd>

**authStrategy:** `*gosdk.AuthStrategySchema` 
    
</dd>
</dl>

<dl>
<dd>

**contentFilter:** `*gosdk.GatewayRuleCreateContentFilter` 
    
</dd>
</dl>

<dl>
<dd>

**hostPattern:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**methods:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**pathPattern:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**priority:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**providerKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**rateLimitRpm:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**tlsMode:** `*gosdk.GatewayRuleCreateTLSMode` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.GatewayProfiles.ReorderGatewayRules(ProfileID, request) -> []*gosdk.GatewayRuleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RuleReorderRequest{
    ProfileID: "profile_id",
    Rules: []*gosdk.RuleReorderItem{
        &gosdk.RuleReorderItem{
            Priority: 1,
            RuleID: "rule_id",
        },
    },
}
client.GatewayProfiles.ReorderGatewayRules(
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

**profileID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**rules:** `[]*gosdk.RuleReorderItem` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.GatewayProfiles.DeleteGatewayRule(ProfileID, RuleID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteGatewayRuleRequest{
    ProfileID: "profile_id",
    RuleID: "rule_id",
}
client.GatewayProfiles.DeleteGatewayRule(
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

**profileID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ruleID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.GatewayProfiles.UpdateGatewayRule(ProfileID, RuleID, request) -> *gosdk.GatewayRuleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GatewayRuleUpdate{
    ProfileID: "profile_id",
    RuleID: "rule_id",
}
client.GatewayProfiles.UpdateGatewayRule(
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

**profileID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ruleID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**acknowledgeTLSPassthrough:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**action:** `*gosdk.GatewayAction` 
    
</dd>
</dl>

<dl>
<dd>

**authStrategy:** `*gosdk.AuthStrategySchema` 
    
</dd>
</dl>

<dl>
<dd>

**contentFilter:** `*gosdk.GatewayRuleUpdateContentFilter` 
    
</dd>
</dl>

<dl>
<dd>

**hostPattern:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**methods:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**pathPattern:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**priority:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**providerKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**rateLimitRpm:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**tlsMode:** `*gosdk.GatewayRuleUpdateTLSMode` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## inference
<details><summary><code>client.Inference.ListInferenceModels() -> *gosdk.InferenceModelsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Inference.ListInferenceModels(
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

## integrations
<details><summary><code>client.Integrations.ListIntegrations() -> *gosdk.ListPageIntegrationStatus</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List the integrations the user/tenant has connected.

Includes preset providers (from the configured providers) and tenant-scoped
custom outbound apps (filtered out of Descope's load_all_applications).
Returns one entry per connected (provider, scope, auth_type) slot, so a
provider with both a personal api_key and a personal oauth token will
appear twice. A workspace grant whose installation was not finalized is
also emitted, with ``connected=false`` and ``requires_reconnection=true``,
so it can be reconnected or disconnected; always check ``connected``.
Other disconnected slots are not emitted; clients that need a list of
available-but-not-connected providers should call
``GET /integrations/providers`` instead.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.ListIntegrations(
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

<details><summary><code>client.Integrations.ConnectAtlassianForge() -> *gosdk.JiraForgeConnectResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.ConnectAtlassianForge(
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

<details><summary><code>client.Integrations.ConfirmAtlassianForgePairCode() -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.ConfirmAtlassianForgePairCode(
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

<details><summary><code>client.Integrations.PreviewAtlassianForgePairCode() -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.PreviewAtlassianForgePairCode(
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

<details><summary><code>client.Integrations.GenerateAtlassianForgePairingCode() -> *gosdk.JiraGeneratedCodeResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.GenerateAtlassianForgePairingCode(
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

<details><summary><code>client.Integrations.ConfirmAtlassianForgePendingPairing(request) -> *gosdk.JiraSiteResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.JiraPendingRequest{
    PairingID: "pairing_id",
}
client.Integrations.ConfirmAtlassianForgePendingPairing(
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

**request:** `*gosdk.JiraPendingRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.PreviewAtlassianForgePendingPairing(request) -> *gosdk.JiraTenantPairPreviewResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.JiraPendingRequest{
    PairingID: "pairing_id",
}
client.Integrations.PreviewAtlassianForgePendingPairing(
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

**request:** `*gosdk.JiraPendingRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.ListAtlassianForgeSites() -> *gosdk.ListPageJiraSiteResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListAtlassianForgeSitesRequest{}
client.Integrations.ListAtlassianForgeSites(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.DisconnectAtlassianForgeSite(PublicID) -> *gosdk.JiraSiteDisconnectResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DisconnectAtlassianForgeSiteRequest{
    PublicID: "public_id",
}
client.Integrations.DisconnectAtlassianForgeSite(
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

**publicID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.ListCustomServices() -> *gosdk.ListPageCustomService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List custom service definitions in the current tenant (catalog view).

Returns every custom Descope app belonging to the tenant regardless of
connection status, so the Add Integration picker can surface them for
any tenant member to connect to. Connection state (per-user/per-workspace
tokens) lives on ``GET /integrations``; this endpoint is purely the
service catalog.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.ListCustomServices(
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

<details><summary><code>client.Integrations.CreateCustomService(request) -> *gosdk.CustomServiceCreateResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a tenant-scoped custom Descope outbound app.

Returns the ``app_id`` so the frontend can immediately kick off the
connect flow (OAuth) or surface the API key form. Presets do not pass
through this endpoint -- their app ids come straight from
``GET /integrations/providers``.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CustomServiceCreateRequest{
    Custom: &gosdk.CustomIntegration{
        Name: "name",
        Slug: "slug",
    },
}
client.Integrations.CreateCustomService(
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

**custom:** `*gosdk.CustomIntegration` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.DisconnectCustomIntegration(Provider) -> map[string]any</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Disconnect a custom integration by its stable provider slug.

The provider is resolved only within the authenticated tenant's custom
service catalog, so callers cannot target another workspace. ``scope`` selects
which side's tokens to revoke (per-user vs tenant-wide);
``delete_app=true`` removes the Descope app entirely (affects every user in
the workspace).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DisconnectCustomIntegrationRequest{
    Provider: "provider",
}
client.Integrations.DisconnectCustomIntegration(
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

**provider:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**scope:** `*gosdk.IntegrationLevel` — Which token to revoke: 'user' (this user's personal) or 'tenant' (workspace)
    
</dd>
</dl>

<dl>
<dd>

**deleteApp:** `*bool` — Also remove the Descope outbound app entirely (affects every user in this workspace)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.ListGitlabProjects() -> *gosdk.ListPageGitLabProject</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List the connected group's projects the Islo bot can push to.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListGitlabProjectsRequest{}
client.Integrations.ListGitlabProjects(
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

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.GetIntegrationManagerTargets() -> []*gosdk.ManagerFactoryTarget</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.GetIntegrationManagerTargets(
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

<details><summary><code>client.Integrations.SetIntegrationManagerTarget(InstallationID, request) -> *gosdk.ManagerFactoryTarget</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ManagerFactoryTargetUpdate{
    InstallationID: "installation_id",
}
client.Integrations.SetIntegrationManagerTarget(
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

**installationID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**factoryID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.ListIntegrationProviders() -> *gosdk.ListPageIntegrationProvider</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Return the integration providers available to connect from Islo, including the supported authentication methods and connection scopes.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.ListIntegrationProviders(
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

<details><summary><code>client.Integrations.ListIntegrationTriggerEvents() -> *gosdk.TriggerEventPage</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListIntegrationTriggerEventsRequest{}
client.Integrations.ListIntegrationTriggerEvents(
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

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*gosdk.ListIntegrationTriggerEventsRequestSort` 
    
</dd>
</dl>

<dl>
<dd>

**provider:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**eventName:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**invocationStatus:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**outcome:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**receivedAt:** `*gosdk.TimestampRange` — received_at range. Operators: gte, gt, lte, lt. Serialized as received_at[gte]=…&received_at[lt]=…
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.GetIntegrationTriggerEvent(EventID) -> *gosdk.TriggerEventDetail</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetIntegrationTriggerEventRequest{
    EventID: "event_id",
}
client.Integrations.GetIntegrationTriggerEvent(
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

**eventID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.ListIntegrationTriggers() -> *gosdk.ListPageTriggerCatalogItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.ListIntegrationTriggers(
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

<details><summary><code>client.Integrations.ListConnectedIntegrationTriggers() -> *gosdk.ListPageTriggerCatalogItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Integrations.ListConnectedIntegrationTriggers(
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

<details><summary><code>client.Integrations.GetIntegrationTrigger(Provider, TriggerName) -> *gosdk.TriggerCatalogItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetIntegrationTriggerRequest{
    Provider: "provider",
    TriggerName: "trigger_name",
}
client.Integrations.GetIntegrationTrigger(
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

**provider:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**triggerName:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.GetIntegrationStatus(Provider) -> *gosdk.IntegrationDetailResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get the detailed status of a specific integration.

Returns both user-level and tenant-level connection status independently.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetIntegrationStatusRequest{
    Provider: "provider",
}
client.Integrations.GetIntegrationStatus(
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

**provider:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrations.DisconnectIntegration(Provider) -> map[string]any</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Disconnect/revoke an integration.

Args:
    provider: Provider name
    level: Which level to disconnect (USER or TENANT)
    auth_type: Optional. Defaults to provider's primary type.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DisconnectIntegrationRequest{
    Provider: "provider",
}
client.Integrations.DisconnectIntegration(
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

**provider:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**level:** `*gosdk.IntegrationLevel` 
    
</dd>
</dl>

<dl>
<dd>

**authType:** `*gosdk.AuthMethod` — oauth or api_key
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## JobRuns
<details><summary><code>client.JobRuns.ListAllJobRuns() -> *gosdk.ListPageJobRunListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListAllJobRunsRequest{}
client.JobRuns.ListAllJobRuns(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` — Sort order. Allowed: -created_at, created_at
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**jobName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.JobRuns.ListJobRunFacets() -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListJobRunFacetsRequest{
    Fields: []*string{
        gosdk.String(
            "fields",
        ),
    },
}
client.JobRuns.ListJobRunFacets(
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

**fields:** `*string` — Facet fields to return (e.g. job_name, status)
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**jobName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdAt:** `*gosdk.TimestampRange` — created_at range. Operators: gte, gt, lte, lt. Serialized as created_at[gte]=…&created_at[lt]=…
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.JobRuns.GetJobRunByID(RunID) -> *gosdk.JobRunResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetJobRunByIDRequest{
    RunID: "run_id",
}
client.JobRuns.GetJobRunByID(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## jobs
<details><summary><code>client.Jobs.ListJobs() -> *gosdk.ListPageJobListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListJobsRequest{}
client.Jobs.ListJobs(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.GetJob(Name) -> *gosdk.JobResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetJobRequest{
    Name: "name",
}
client.Jobs.GetJob(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.DeleteJob(Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteJobRequest{
    Name: "name",
}
client.Jobs.DeleteJob(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.DeployJob(Name, request) -> *gosdk.JobVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeployJobRequest{
    Name: "name",
    Body: &gosdk.JobDeployRequest{
        Manifest: &gosdk.JobManifestInput{
            Job: &gosdk.JobSection{
                Name: "name",
            },
            Run: &gosdk.RunSectionInput{
                Tasks: []*gosdk.TaskInput{
                    &gosdk.TaskInput{
                        Name: "name",
                        Steps: []*gosdk.TaskStepInput{
                            &gosdk.TaskStepInput{},
                        },
                    },
                },
            },
        },
    },
}
client.Jobs.DeployJob(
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

**request:** `*gosdk.JobDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.ListJobRuns(Name) -> *gosdk.ListPageJobRunListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListJobRunsRequest{
    Name: "name",
}
client.Jobs.ListJobRuns(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.TriggerJobRun(Name, request) -> *gosdk.JobRunResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.TriggerJobRunRequest{
    Name: "name",
    Body: &gosdk.JobRunCreate{},
}
client.Jobs.TriggerJobRun(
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

**request:** `*gosdk.JobRunCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.GetJobRun(Name, RunID) -> *gosdk.JobRunResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetJobRunRequest{
    Name: "name",
    RunID: "run_id",
}
client.Jobs.GetJobRun(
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

**runID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.StopJobRun(Name, RunID, request) -> *gosdk.JobRunResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.StopJobRunRequest{
    Name: "name",
    RunID: "run_id",
    Body: &gosdk.JobRunStopRequest{},
}
client.Jobs.StopJobRun(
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

**runID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.JobRunStopRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.GetJobSchedule(Name) -> *gosdk.JobScheduleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetJobScheduleRequest{
    Name: "name",
}
client.Jobs.GetJobSchedule(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.DeleteJobSchedule(Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteJobScheduleRequest{
    Name: "name",
}
client.Jobs.DeleteJobSchedule(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.ValidateJobManifest(Name, request) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ValidateJobManifestRequest{
    Name: "name",
    Body: &gosdk.JobDeployRequest{
        Manifest: &gosdk.JobManifestInput{
            Job: &gosdk.JobSection{
                Name: "name",
            },
            Run: &gosdk.RunSectionInput{
                Tasks: []*gosdk.TaskInput{
                    &gosdk.TaskInput{
                        Name: "name",
                        Steps: []*gosdk.TaskStepInput{
                            &gosdk.TaskStepInput{},
                        },
                    },
                },
            },
        },
    },
}
client.Jobs.ValidateJobManifest(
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

**request:** `*gosdk.JobDeployRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.ListJobVersions(Name) -> *gosdk.ListPageJobVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListJobVersionsRequest{
    Name: "name",
}
client.Jobs.ListJobVersions(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Jobs.GetJobVersion(Name, VersionID) -> *gosdk.JobVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetJobVersionRequest{
    Name: "name",
    VersionID: "version_id",
}
client.Jobs.GetJobVersion(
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

**versionID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## knowledge
<details><summary><code>client.Knowledge.ListKnowledge() -> *gosdk.ListPageKnowledgeItemListResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListKnowledgeRequest{}
client.Knowledge.ListKnowledge(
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

**level:** `*gosdk.KnowledgeLevel` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*gosdk.KnowledgeLevel` 
    
</dd>
</dl>

<dl>
<dd>

**tag:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**repository:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search identifier or body text
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*gosdk.ListKnowledgeRequestSort` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.CreateKnowledge(request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.KnowledgeItemCreate{
    Slug: "slug",
}
client.Knowledge.CreateKnowledge(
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

**request:** `*gosdk.KnowledgeItemCreate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.ListKnowledgeFacets() -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListKnowledgeFacetsRequest{
    Fields: []*string{
        gosdk.String(
            "fields",
        ),
    },
}
client.Knowledge.ListKnowledgeFacets(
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

**fields:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.ListKnowledgeTags() -> *gosdk.FacetsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Knowledge.ListKnowledgeTags(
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

<details><summary><code>client.Knowledge.CreateKnowledgeMedia(request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.BodyCreateKnowledgeMedia{
    File: strings.NewReader(
        "",
    ),
    Item: "item",
}
client.Knowledge.CreateKnowledgeMedia(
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

<details><summary><code>client.Knowledge.GetKnowledge(Identifier) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetKnowledgeRequest{
    Identifier: "identifier",
}
client.Knowledge.GetKnowledge(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.DeleteKnowledge(Identifier) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteKnowledgeRequest{
    Identifier: "identifier",
}
client.Knowledge.DeleteKnowledge(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.UpdateKnowledge(Identifier, request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UpdateKnowledgeRequest{
    Identifier: "identifier",
    Body: &gosdk.KnowledgeItemUpdate{},
}
client.Knowledge.UpdateKnowledge(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.KnowledgeItemUpdate` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.GetKnowledgeContent(Identifier) -> any</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetKnowledgeContentRequest{
    Identifier: "identifier",
}
client.Knowledge.GetKnowledgeContent(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.PutKnowledgeContent(Identifier, request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.BodyPutKnowledgeContent{
    Identifier: "identifier",
    File: strings.NewReader(
        "",
    ),
}
client.Knowledge.PutKnowledgeContent(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.RestoreKnowledgeVersion(Identifier, request) -> *gosdk.KnowledgeItemResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RestoreKnowledgeVersionRequest{
    Identifier: "identifier",
    Body: &gosdk.KnowledgeRestoreRequest{
        VersionNumber: 1,
    },
}
client.Knowledge.RestoreKnowledgeVersion(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.KnowledgeRestoreRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.ListKnowledgeVersions(Identifier) -> *gosdk.ListPageKnowledgeVersionListResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListKnowledgeVersionsRequest{
    Identifier: "identifier",
}
client.Knowledge.ListKnowledgeVersions(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*gosdk.ListKnowledgeVersionsRequestSort` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.GetKnowledgeVersion(Identifier, VersionNumber) -> *gosdk.KnowledgeVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetKnowledgeVersionRequest{
    Identifier: "identifier",
    VersionNumber: 1,
}
client.Knowledge.GetKnowledgeVersion(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**versionNumber:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.GetKnowledgeVersionContent(Identifier, VersionNumber) -> any</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetKnowledgeVersionContentRequest{
    Identifier: "identifier",
    VersionNumber: 1,
}
client.Knowledge.GetKnowledgeVersionContent(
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

**identifier:** `string` — Unique lowercase identifier (letters, digits, hyphens). Set at creation and cannot be changed.
    
</dd>
</dl>

<dl>
<dd>

**versionNumber:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## SandboxTemplates
<details><summary><code>client.SandboxTemplates.ListSandboxTemplates() -> *gosdk.ListPageTemplateListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListSandboxTemplatesRequest{}
client.SandboxTemplates.ListSandboxTemplates(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SandboxTemplates.CreateSandboxTemplate(request) -> *gosdk.TemplateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.TemplateCreate{
    Name: "name",
}
client.SandboxTemplates.CreateSandboxTemplate(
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

**diskGb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**environmentName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**gatewayProfileName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**init:** `*gosdk.TemplateCreateInit` 
    
</dd>
</dl>

<dl>
<dd>

**lifecycle:** `*gosdk.LifecyclePolicy` 
    
</dd>
</dl>

<dl>
<dd>

**manifestSources:** `[]map[string]*gosdk.ManifestSourceValue` 
    
</dd>
</dl>

<dl>
<dd>

**memoryMb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**platform:** `*gosdk.TemplateCreatePlatform` 
    
</dd>
</dl>

<dl>
<dd>

**snapshotName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sources:** `[]*gosdk.ControlPlaneGitSource` 
    
</dd>
</dl>

<dl>
<dd>

**vcpus:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SandboxTemplates.GetSandboxTemplate(Name) -> *gosdk.TemplateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetSandboxTemplateRequest{
    Name: "name",
}
client.SandboxTemplates.GetSandboxTemplate(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SandboxTemplates.DeleteSandboxTemplate(Name) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteSandboxTemplateRequest{
    Name: "name",
}
client.SandboxTemplates.DeleteSandboxTemplate(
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
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SandboxTemplates.UpdateSandboxTemplate(Name, request) -> *gosdk.TemplateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.TemplateUpdate{
    Name: "name",
}
client.SandboxTemplates.UpdateSandboxTemplate(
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

**diskGb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**environmentName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**gatewayProfileName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**init:** `*gosdk.TemplateUpdateInit` 
    
</dd>
</dl>

<dl>
<dd>

**lifecycle:** `*gosdk.LifecyclePolicy` 
    
</dd>
</dl>

<dl>
<dd>

**manifestSources:** `[]map[string]*gosdk.ManifestSourceValue` 
    
</dd>
</dl>

<dl>
<dd>

**memoryMb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**platform:** `*gosdk.TemplateUpdatePlatform` 
    
</dd>
</dl>

<dl>
<dd>

**snapshotName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sources:** `[]*gosdk.ControlPlaneGitSource` 
    
</dd>
</dl>

<dl>
<dd>

**vcpus:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SandboxTemplates.GetSandboxTemplateVersion(Name, VersionNumber) -> *gosdk.TemplateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetSandboxTemplateVersionRequest{
    Name: "name",
    VersionNumber: 1,
}
client.SandboxTemplates.GetSandboxTemplateVersion(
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

**versionNumber:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Subscriptions
<details><summary><code>client.Subscriptions.ListProviderSubscriptions() -> *gosdk.ListPageSubscriptionView</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListProviderSubscriptionsRequest{}
client.Subscriptions.ListProviderSubscriptions(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**include:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Subscriptions.ConnectClaudeSubscription(request) -> *gosdk.SubscriptionView</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ClaudeConnectRequest{
    SetupToken: "setup_token",
}
client.Subscriptions.ConnectClaudeSubscription(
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

**setupToken:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Subscriptions.StartCodexSubscription() -> *gosdk.DeviceCodeView</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Subscriptions.StartCodexSubscription(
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

<details><summary><code>client.Subscriptions.PollCodexSubscription(request) -> *gosdk.CodexPollView</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CodexPollRequest{
    DeviceAuthID: "device_auth_id",
    UserCode: "user_code",
}
client.Subscriptions.PollCodexSubscription(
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

**request:** `*gosdk.CodexPollRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Subscriptions.StartGrokSubscription() -> *gosdk.DeviceCodeView</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Subscriptions.StartGrokSubscription(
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

<details><summary><code>client.Subscriptions.PollGrokSubscription(request) -> *gosdk.CodexPollView</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CodexPollRequest{
    DeviceAuthID: "device_auth_id",
    UserCode: "user_code",
}
client.Subscriptions.PollGrokSubscription(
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

**request:** `*gosdk.CodexPollRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Subscriptions.RemoveProviderSubscription(SubscriptionID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RemoveProviderSubscriptionRequest{
    SubscriptionID: "subscription_id",
}
client.Subscriptions.RemoveProviderSubscription(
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

**subscriptionID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## tenants
<details><summary><code>client.Tenants.ListClaimableIdentities() -> *gosdk.ListPageClaimableIdentity</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListClaimableIdentitiesTenantsIdentitiesClaimableGetRequest{}
client.Tenants.ListClaimableIdentities(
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

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tenants.UnlinkIdentity(IdentityID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UnlinkIdentityTenantsIdentitiesIdentityIDDeleteRequest{
    IdentityID: "identity_id",
}
client.Tenants.UnlinkIdentity(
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

**identityID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tenants.ClaimIdentity(IdentityID) -> *gosdk.IdentityPreview</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ClaimIdentityTenantsIdentitiesIdentityIDClaimPostRequest{
    IdentityID: "identity_id",
}
client.Tenants.ClaimIdentity(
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

**identityID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tenants.PreviewIdentity(IdentityID) -> *gosdk.IdentityPreview</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.PreviewIdentityTenantsIdentitiesIdentityIDPreviewGetRequest{
    IdentityID: "identity_id",
}
client.Tenants.PreviewIdentity(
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

**identityID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tenants.ListMyIdentitySuggestions() -> *gosdk.ListPageIdentitySuggestionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListMyIdentitySuggestionsRequest{}
client.Tenants.ListMyIdentitySuggestions(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tenants.ConfirmMyIdentitySuggestion(SuggestionID) -> *gosdk.IdentitySuggestionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ConfirmMyIdentitySuggestionRequest{
    SuggestionID: "suggestion_id",
}
client.Tenants.ConfirmMyIdentitySuggestion(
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

**suggestionID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tenants.DismissMyIdentitySuggestion(SuggestionID) -> *gosdk.IdentitySuggestionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DismissMyIdentitySuggestionRequest{
    SuggestionID: "suggestion_id",
}
client.Tenants.DismissMyIdentitySuggestion(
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

**suggestionID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tenants.ListTenantComputeRegions() -> *gosdk.ListPageComputeRegionResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Return the compute regions the authenticated tenant may use, including the API and WebSocket base URLs for each region.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Tenants.ListTenantComputeRegions(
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

<details><summary><code>client.Tenants.ListTenantUserIdentifiers(UserID) -> *gosdk.ListPageUserIdentifierResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListTenantUserIdentifiersRequest{
    UserID: "user_id",
}
client.Tenants.ListTenantUserIdentifiers(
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

**userID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Views
<details><summary><code>client.Views.ListViews() -> *gosdk.ListPageViewListItem</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListViewsRequest{}
client.Views.ListViews(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sort:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.CreateView(request) -> *gosdk.ViewResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ViewCreate{
    RequestID: "request_id",
    Slug: "slug",
    Title: "title",
}
client.Views.CreateView(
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

**chatID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**requestID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**slug:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**title:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.ViewContract() -> *gosdk.ViewContract</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Views.ViewContract(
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

<details><summary><code>client.Views.GetView(View) -> *gosdk.ViewResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetViewRequest{
    View: "view",
}
client.Views.GetView(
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

**view:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.DeleteView(View) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteViewRequest{
    View: "view",
}
client.Views.DeleteView(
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

**view:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.EditView(View, request) -> *gosdk.ViewResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ViewEdit{
    View: "view",
    Revision: 1,
}
client.Views.EditView(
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

**view:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**configuration:** `*gosdk.ViewConfiguration` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**revision:** `int` 
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.ApproveView(View, request) -> *gosdk.ViewResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ViewApproval{
    View: "view",
    AcknowledgeCapabilities: true,
    Revision: 1,
}
client.Views.ApproveView(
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

**view:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**acknowledgeCapabilities:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**revision:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.ViewContent(View) -> *gosdk.ViewContent</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ViewContentRequest{
    View: "view",
    PublicationID: "publication_id",
    Revision: 1,
}
client.Views.ViewContent(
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

**view:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**publicationID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**revision:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.PinView(View, request) -> *gosdk.ViewPinResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ViewPinUpdate{
    View: "view",
    Pinned: true,
}
client.Views.PinView(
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

**view:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**pinned:** `bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.PublishView(View, request) -> *gosdk.ViewResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ViewPublication{
    View: "view",
    HTML: "html",
    RequestID: "request_id",
    Revision: 1,
}
client.Views.PublishView(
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

**view:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**bundle:** `*gosdk.ViewBundle` 
    
</dd>
</dl>

<dl>
<dd>

**dataAsOf:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**html:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**requestID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**revision:** `int` — Observed View revision before publication. Success advances the revision atomically; identical retries retain this original revision and request_id.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.RequestViewAPI(View, request) -> *gosdk.RequestViewAPIResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ViewAPIRequest{
    View: "view",
    Method: gosdk.ViewAPIRequestMethodGet,
    Path: "path",
    PublicationID: "publication_id",
    RequestID: "request_id",
    Revision: 1,
}
client.Views.RequestViewAPI(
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

**view:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**body:** `any` 
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**method:** `*gosdk.ViewAPIRequestMethod` 
    
</dd>
</dl>

<dl>
<dd>

**path:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**publicationID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**query:** `map[string]string` 
    
</dd>
</dl>

<dl>
<dd>

**requestID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**revision:** `int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.CancelViewAPI(View, request) -> *gosdk.ViewAPIResult</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CancelViewAPIRequest{
    View: "view",
    Body: &gosdk.ViewAPIConfirm{
        Confirmation: "confirmation",
        Method: gosdk.ViewAPIConfirmMethodGet,
        Path: "path",
        PublicationID: "publication_id",
        RequestID: "request_id",
        Revision: 1,
    },
}
client.Views.CancelViewAPI(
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

**view:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.ViewAPIConfirm` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Views.ConfirmViewAPI(View, request) -> *gosdk.ViewAPIResult</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ConfirmViewAPIRequest{
    View: "view",
    Body: &gosdk.ViewAPIConfirm{
        Confirmation: "confirmation",
        Method: gosdk.ViewAPIConfirmMethodGet,
        Path: "path",
        PublicationID: "publication_id",
        RequestID: "request_id",
        Revision: 1,
    },
}
client.Views.ConfirmViewAPI(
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

**view:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.ViewAPIConfirm` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## sandboxes
<details><summary><code>client.Sandboxes.ListSandboxes() -> *gosdk.PaginatedSandboxResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List sandboxes for the authenticated tenant with optional filters and pagination.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListSandboxesRequest{}
client.Sandboxes.ListSandboxes(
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

**q:** `*string` — Search term for sandbox name, image, creator, or public ID. Takes precedence over `search` when both are provided.
    
</dd>
</dl>

<dl>
<dd>

**search:** `*string` — Search term for sandbox name, image, creator, or public ID. Alias for `q`.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**namePrefix:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**createdBy:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.CreateSandbox(request) -> *gosdk.SandboxResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a sandbox from an image, with optional resource limits and a lifecycle policy. The response identifies the new sandbox and its initial status; use the returned name with the get and exec endpoints to check readiness or run commands. A sandbox may still be starting when this request returns, so check its status before depending on work inside it.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CreateSandboxRequest{
    Image: gosdk.String(
        "ghcr.io/islo-labs/islo-runner:latest",
    ),
    Lifecycle: &gosdk.LifecyclePolicy{
        AutoResume: gosdk.AutoResumePolicyOnActivity.Ptr(),
        DeleteAfter: gosdk.Int64(
            int64(86400),
        ),
        PauseAfterIdle: gosdk.Int64(
            int64(600),
        ),
    },
    Name: gosdk.String(
        "preview-env",
    ),
}
client.Sandboxes.CreateSandbox(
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

**cacheKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**diskGb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**env:** `map[string]*string` 
    
</dd>
</dl>

<dl>
<dd>

**environment:** `*string` — Environment for sandbox env and environment-owned gateway injection.
    
</dd>
</dl>

<dl>
<dd>

**gatewayProfile:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**image:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**init:** `*gosdk.SandboxInit` 
    
</dd>
</dl>

<dl>
<dd>

**internetEnabled:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**lifecycle:** `*gosdk.LifecyclePolicy` 
    
</dd>
</dl>

<dl>
<dd>

**memoryMb:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**requestID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**setupScripts:** `[]*gosdk.SetupScript` 
    
</dd>
</dl>

<dl>
<dd>

**snapshotName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sources:** `[]*gosdk.GitSource` 
    
</dd>
</dl>

<dl>
<dd>

**vcpus:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**workdir:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.GetSandboxByID(ID) -> *gosdk.SandboxResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Return details for a sandbox by public ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetSandboxByIDRequest{
    ID: "id",
}
client.Sandboxes.GetSandboxByID(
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

**id:** `string` — Sandbox public ID (UUID)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.GetSandbox(SandboxName) -> *gosdk.SandboxResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get the current status and configuration of a sandbox by name. Use this endpoint after creation to tell when the sandbox is ready, or to read back its image and lifecycle policy. For example, request `GET /sandboxes/preview-env` to inspect the sandbox created in the create example.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetSandboxRequest{
    SandboxName: "preview-env",
}
client.Sandboxes.GetSandbox(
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

**sandboxName:** `string` — Sandbox name, for example `preview-env`.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.DeleteSandbox(SandboxName) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a sandbox and clean up its running VM, if any.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteSandboxRequest{
    SandboxName: "sandbox_name",
}
client.Sandboxes.DeleteSandbox(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.SandboxCreationEvents(SandboxName) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Server-sent events for live sandbox creation progress.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.SandboxCreationEventsRequest{
    SandboxName: "sandbox_name",
}
client.Sandboxes.SandboxCreationEvents(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.ExecInSandbox(SandboxName, request) -> *gosdk.ExecResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Start a command in an existing sandbox and receive an exec ID. The command runs asynchronously, so the response confirms that execution started rather than returning its output. Use the exec ID with the result endpoint to read stdout, stderr, exit code, and final status.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ExecInSandboxRequest{
    SandboxName: "sandbox_name",
    Body: &gosdk.ExecRequest{
        Command: []string{
            "sh",
            "-lc",
            "pwd",
        },
        Workdir: gosdk.String(
            "/tmp",
        ),
    },
}
client.Sandboxes.ExecInSandbox(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.ExecRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.ExecInSandboxStream(SandboxName, request) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Stream command stdout, stderr, and exit events as Server-Sent Events.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ExecInSandboxStreamRequest{
    SandboxName: "sandbox_name",
    Body: &gosdk.ExecRequest{
        Command: []string{
            "command",
        },
    },
}
client.Sandboxes.ExecInSandboxStream(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**request:** `*gosdk.ExecRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.GetExecResult(SandboxName, ExecID) -> *gosdk.ExecResultResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Return the captured result for a previously started sandbox command.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetExecResultRequest{
    SandboxName: "sandbox_name",
    ExecID: "exec_id",
}
client.Sandboxes.GetExecResult(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**execID:** `string` — Exec ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.DownloadFile(SandboxName) -> string</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Download a file from a sandbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DownloadFileRequest{
    SandboxName: "sandbox_name",
    Path: "path",
}
client.Sandboxes.DownloadFile(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**path:** `string` — File path inside the sandbox
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.UploadFile(SandboxName, request) -> *gosdk.FileUploadStatusResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Upload a file to a path inside a sandbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UploadFileRequest{
    SandboxName: "sandbox_name",
    Path: "path",
    File: strings.NewReader(
        "",
    ),
}
client.Sandboxes.UploadFile(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**path:** `string` — Destination path inside the sandbox
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.DownloadArchive(SandboxName) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Download a sandbox directory as an archive.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DownloadArchiveRequest{
    SandboxName: "sandbox_name",
    Path: "path",
}
client.Sandboxes.DownloadArchive(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**path:** `string` — Directory path to archive inside the sandbox
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.UploadArchive(SandboxName, request) -> *gosdk.FileUploadStatusResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Upload and extract an archive into a sandbox directory.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.UploadArchiveRequest{
    SandboxName: "sandbox_name",
    Path: "path",
    File: strings.NewReader(
        "",
    ),
}
client.Sandboxes.UploadArchive(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**path:** `string` — Destination directory inside the sandbox
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.PauseSandbox(SandboxName) -> *gosdk.SandboxResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pause a running sandbox VM.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.PauseSandboxRequest{
    SandboxName: "sandbox_name",
}
client.Sandboxes.PauseSandbox(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.ResumeSandbox(SandboxName) -> *gosdk.SandboxResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resume a paused sandbox VM.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ResumeSandboxRequest{
    SandboxName: "sandbox_name",
}
client.Sandboxes.ResumeSandbox(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.ListSessions(SandboxName) -> *gosdk.ListSessionsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List persistent shell sessions in a sandbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListSessionsRequest{
    SandboxName: "sandbox_name",
}
client.Sandboxes.ListSessions(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.CreateSession(SandboxName, request) -> *gosdk.CreateSessionResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a persistent shell session in a sandbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CreateSessionRequest{
    SandboxName: "sandbox_name",
    Name: "name",
}
client.Sandboxes.CreateSession(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**command:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**env:** `map[string]*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ttl:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**user:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**workdir:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.KillSession(SandboxName, Session) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Terminate a persistent shell session in a sandbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.KillSessionRequest{
    SandboxName: "sandbox_name",
    Session: "session",
}
client.Sandboxes.KillSession(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**session:** `string` — Session name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Sandboxes.StopSandbox(SandboxName) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Stop the sandbox VM while keeping the sandbox record available.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.StopSandboxRequest{
    SandboxName: "sandbox_name",
}
client.Sandboxes.StopSandbox(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## shares
<details><summary><code>client.Shares.ListShares(SandboxName) -> []*gosdk.ShareResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List active public shares for a sandbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListSharesRequest{
    SandboxName: "sandbox_name",
}
client.Shares.ListShares(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Shares.CreateShare(SandboxName, request) -> *gosdk.ShareResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a temporary public share for a sandbox port.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.CreateShareRequest{
    SandboxName: "sandbox_name",
    Port: 1,
}
client.Shares.CreateShare(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**port:** `int` 
    
</dd>
</dl>

<dl>
<dd>

**ttlSeconds:** `*int64` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Shares.RevokeShare(SandboxName, ShareID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revoke a sandbox port share.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.RevokeShareRequest{
    SandboxName: "sandbox_name",
    ShareID: "share_id",
}
client.Shares.RevokeShare(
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

**sandboxName:** `string` — Sandbox name
    
</dd>
</dl>

<dl>
<dd>

**shareID:** `string` — Share ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## snapshots
<details><summary><code>client.Snapshots.ListSnapshots() -> *gosdk.PaginatedSnapshotResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List all snapshots for the current tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListSnapshotsRequest{}
client.Snapshots.ListSnapshots(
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

**limit:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Snapshots.CreateSnapshot(request) -> *gosdk.SnapshotResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a snapshot from a running sandbox. By default, waits for capture and returns a ready snapshot. Send `Prefer: respond-async` to return immediately with a saving snapshot.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.SnapshotCreate{
    SandboxName: "sandbox_name",
}
client.Snapshots.CreateSnapshot(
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

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sandboxName:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Snapshots.GetSnapshot(Name) -> *gosdk.SnapshotResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get snapshot details by name.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetSnapshotRequest{
    Name: "name",
}
client.Snapshots.GetSnapshot(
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

**name:** `string` — Snapshot name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Snapshots.DeleteSnapshot(Name) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Delete a snapshot by name.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteSnapshotRequest{
    Name: "name",
}
client.Snapshots.DeleteSnapshot(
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

**name:** `string` — Snapshot name
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## webhooks
<details><summary><code>client.Webhooks.ListIncomingWebhooks() -> []*gosdk.IncomingWebhook</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List active incoming webhooks for the tenant.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
client.Webhooks.ListIncomingWebhooks(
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

<details><summary><code>client.Webhooks.CreateIncomingWebhook(request) -> *gosdk.IncomingWebhook</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Create a tenant-scoped incoming webhook receiver. The receiver URL accepts external webhook deliveries and routes them to a resolved sandbox.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.IncomingWebhookCreate{
    Auth: &gosdk.IncomingWebhookAuth{
        IncomingWebhookAuthZero: &gosdk.IncomingWebhookAuthZero{
            AuthType: gosdk.IncomingWebhookAuthZeroAuthTypeNone,
        },
    },
    Idempotency: &gosdk.IdempotencyConfig{
        Header: &gosdk.IdempotencyConfigHeader{
            Name: "name",
        },
    },
    Name: "name",
    Target: &gosdk.IncomingWebhookTarget{
        FixedSandboxName: &gosdk.IncomingWebhookTargetFixedSandboxName{
            SandboxName: "sandbox_name",
        },
    },
}
client.Webhooks.CreateIncomingWebhook(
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

**auth:** `*gosdk.IncomingWebhookAuth` 
    
</dd>
</dl>

<dl>
<dd>

**idempotency:** `*gosdk.IdempotencyConfig` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**rules:** `[]*gosdk.IncomingWebhookRule` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*gosdk.IncomingWebhookStatus` 
    
</dd>
</dl>

<dl>
<dd>

**target:** `*gosdk.IncomingWebhookTarget` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.GetIncomingWebhook(WebhookID) -> *gosdk.IncomingWebhook</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get one incoming webhook by ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetIncomingWebhookRequest{
    WebhookID: "webhook_id",
}
client.Webhooks.GetIncomingWebhook(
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

**webhookID:** `string` — Incoming webhook ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.DeleteIncomingWebhook(WebhookID) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Soft-delete an incoming webhook receiver.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.DeleteIncomingWebhookRequest{
    WebhookID: "webhook_id",
}
client.Webhooks.DeleteIncomingWebhook(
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

**webhookID:** `string` — Incoming webhook ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.UpdateIncomingWebhook(WebhookID, request) -> *gosdk.IncomingWebhook</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Partially update an incoming webhook receiver. Provided top-level fields replace the existing values.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.IncomingWebhookUpdate{
    WebhookID: "webhook_id",
}
client.Webhooks.UpdateIncomingWebhook(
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

**webhookID:** `string` — Incoming webhook ID
    
</dd>
</dl>

<dl>
<dd>

**auth:** `*gosdk.IncomingWebhookAuth` 
    
</dd>
</dl>

<dl>
<dd>

**idempotency:** `*gosdk.IdempotencyConfig` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**rules:** `[]*gosdk.IncomingWebhookRule` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*gosdk.IncomingWebhookStatus` 
    
</dd>
</dl>

<dl>
<dd>

**target:** `*gosdk.IncomingWebhookTarget` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.ListWebhookDeliveries(WebhookID) -> []*gosdk.WebhookDeliverySummary</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

List delivery events for an incoming webhook, with optional status and date filters.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.ListWebhookDeliveriesRequest{
    WebhookID: "webhook_id",
}
client.Webhooks.ListWebhookDeliveries(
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

**webhookID:** `string` — Incoming webhook ID
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*gosdk.IngressEventStatus` 
    
</dd>
</dl>

<dl>
<dd>

**from:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**to:** `*time.Time` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.GetWebhookDelivery(WebhookID, EventID) -> *gosdk.WebhookDeliveryDetail</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Get full detail for a single webhook delivery event, including a truncated body preview and action attempts.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &gosdk.GetWebhookDeliveryRequest{
    WebhookID: "webhook_id",
    EventID: "event_id",
}
client.Webhooks.GetWebhookDelivery(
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

**webhookID:** `string` — Incoming webhook ID
    
</dd>
</dl>

<dl>
<dd>

**eventID:** `string` — Delivery event ID
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

