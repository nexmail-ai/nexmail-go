# Reference
## Brands
<details><summary><code>client.Brands.List() -> *nexmail.BrandList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `brands:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ListBrandsRequest{}
_, err := client.Brands.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**limit:** `*int` — Max 100, default 50
    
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

<details><summary><code>client.Brands.Create(request) -> *nexmail.CreateBrandResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a brand and its profile on the plan named in `plan` (required). When scrapeWebsite is true, AI extraction runs asynchronously against websiteUrl; poll GET /brands/{clientId}/extraction for progress. Subject to your plan's brand limit.

**Required scope:** `brands:write`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.CreateBrand{
    Name: "Acme Supply Co.",
    Plan: nexmail.BrandPlanWhiteGloveTrial,
}
_, err := client.Brands.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**name:** `string` — Brand name
    
</dd>
</dl>

<dl>
<dd>

**plan:** `nexmail.BrandPlan` — What the brand is created on. Required. white_glove_trial: not billed, on a timed Base trial (the whole service, no card, for the organization's trial length; refused for a Shopify-billed organization). white_glove: the Base plan, the managed service, billed on its add-on. figma_only: the Figma plugin add-on. An add-on plan is charged to the payment method on file; with none on file the brand waits on the billing page in the app until one is added.
    
</dd>
</dl>

<dl>
<dd>

**trialBrief:** `*string` — Accepted for older clients and ignored: what the trial works on is set in the brand setup.
    
</dd>
</dl>

<dl>
<dd>

**websiteURL:** `*string` — Brand website. Required if scrapeWebsite is true.
    
</dd>
</dl>

<dl>
<dd>

**scrapeWebsite:** `*bool` — Run AI brand extraction against websiteUrl (colors, fonts, logo, voice, nav links). Runs asynchronously; poll GET /brands/{clientId}/extraction for progress. Defaults to true when websiteUrl is supplied.
    
</dd>
</dl>

<dl>
<dd>

**profile:** `*nexmail.BrandProfileInput` — Brand profile fields to set immediately. Applied after creation, so anything you supply here wins over a concurrent extraction only if extraction has not finished yet -- supply these with scrapeWebsite false for deterministic results.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Brands.Get(ClientID) -> *nexmail.BrandResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `brands:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetBrandsRequest{
    ClientID: "clientId",
}
_, err := client.Brands.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Brands.Update(ClientID, request) -> *nexmail.BrandResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Only the fields you send are changed. writingStyleGuidelines, socialLinks and socialIcons are merged rather than replaced, so a partial update keeps the sub-fields and platforms you did not name.

**Required scope:** `brands:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.UpdateBrandsRequest{
    ClientID: "clientId",
    Body: &nexmail.BrandProfileInput{},
}
_, err := client.Brands.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*nexmail.BrandProfileInput` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Brands.ExtractionStatus(ClientID) -> *nexmail.BrandExtraction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `brands:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ExtractionStatusBrandsRequest{
    ClientID: "clientId",
}
_, err := client.Brands.ExtractionStatus(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Brands.TriggerExtraction(ClientID, request) -> *nexmail.BrandExtraction</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Queues an AI extraction pass against the brand website and returns immediately. Re-running overwrites extracted fields; values you set explicitly may be replaced.

**Required scope:** `brands:write`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.TriggerExtraction{
    ClientID: "clientId",
}
_, err := client.Brands.TriggerExtraction(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**websiteURL:** `*string` — Website to extract from. Defaults to the brand website already on file.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Knowledge
<details><summary><code>client.Knowledge.List(ClientID) -> *nexmail.KnowledgeEntryList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `brands:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ListKnowledgeRequest{
    ClientID: "clientId",
}
_, err := client.Knowledge.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*nexmail.ListKnowledgeRequestStatus` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*nexmail.ListKnowledgeRequestType` 
    
</dd>
</dl>

<dl>
<dd>

**search:** `*string` — Matches the statement text
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Max 200, default 50
    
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

<details><summary><code>client.Knowledge.Create(ClientID, request) -> *nexmail.KnowledgeEntryResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

The entry is active immediately and used on the next design, like one added in the app.

**Required scope:** `brands:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.KnowledgeEntryCreate{
    ClientID: "clientId",
    Type: nexmail.KnowledgeEntryCreateTypeFact,
    Statement: "statement",
}
_, err := client.Knowledge.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `nexmail.KnowledgeEntryCreateType` — What kind of statement this is: fact, rule, preference, claim, audience, value_prop, or dont (something the brand never says or does).
    
</dd>
</dl>

<dl>
<dd>

**statement:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**tags:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**channels:** `[]string` — Channels the entry applies to. ['*'] (the default) means every channel; otherwise e.g. ['email'].
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.Get(ClientID, EntryID) -> *nexmail.KnowledgeEntryResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `brands:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetKnowledgeRequest{
    ClientID: "clientId",
    EntryID: "entryId",
}
_, err := client.Knowledge.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**entryID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.Delete(ClientID, EntryID) -> *nexmail.DeletedKnowledgeEntryResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `brands:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.DeleteKnowledgeRequest{
    ClientID: "clientId",
    EntryID: "entryId",
}
_, err := client.Knowledge.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**entryID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Knowledge.Update(ClientID, EntryID, request) -> *nexmail.KnowledgeEntryResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Only the fields you send are changed. tags and channels replace the existing lists.

**Required scope:** `brands:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.KnowledgeEntryUpdate{
    ClientID: "clientId",
    EntryID: "entryId",
}
_, err := client.Knowledge.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**entryID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*nexmail.KnowledgeEntryUpdateType` — What kind of statement this is: fact, rule, preference, claim, audience, value_prop, or dont (something the brand never says or does).
    
</dd>
</dl>

<dl>
<dd>

**statement:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**tags:** `[]string` — Replaces the tag list.
    
</dd>
</dl>

<dl>
<dd>

**channels:** `[]string` — Replaces the channel list. Channels the entry applies to. ['*'] (the default) means every channel; otherwise e.g. ['email'].
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Products
<details><summary><code>client.Products.List(ClientID) -> *nexmail.ProductList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Without q, returns the catalog newest-first. With q, runs semantic search over the catalog falling back to keyword matching, ranked by relevance.

**Required scope:** `products:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ListProductsRequest{
    ClientID: "clientId",
}
_, err := client.Products.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search query. Omit to list the whole catalog.
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Max 250, default 50
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int` — Ignored when q is present
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Upsert(ClientID, request) -> *nexmail.ProductResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Upserts on externalId. If this brand also has a connected storefront integration, that sync writes the same rows and may overwrite these values on its next run.

**Required scope:** `products:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.UpsertProductsRequest{
    ClientID: "clientId",
    Body: &nexmail.ProductInput{
        ExternalID: "sku-tee-blue",
        Title: "Organic Cotton Tee",
    },
}
_, err := client.Products.Upsert(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*nexmail.ProductInput` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Get(ClientID, ProductID) -> *nexmail.ProductResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `products:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetProductsRequest{
    ClientID: "clientId",
    ProductID: "productId",
}
_, err := client.Products.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**productID:** `string` — nexmail product id, or your externalId
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.Delete(ClientID, ProductID) -> *nexmail.DeletedProductResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Soft-deletes by archiving. A storefront sync that still lists the product will restore it on its next run.

**Required scope:** `products:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.DeleteProductsRequest{
    ClientID: "clientId",
    ProductID: "productId",
}
_, err := client.Products.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**productID:** `string` — nexmail product id, or your externalId
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Products.BulkUpsert(ClientID, request) -> *nexmail.BulkProductUpsertResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Upserts many products in one call, matching on externalId. Items are independent: one bad item is reported in results and does not roll back the others.

**Required scope:** `products:write`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.BulkProductUpsert{
    ClientID: "clientId",
    Products: []*nexmail.ProductInput{
        &nexmail.ProductInput{
            ExternalID: "sku-tee-blue",
            Title: "Organic Cotton Tee",
        },
    },
}
_, err := client.Products.BulkUpsert(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**products:** `[]*nexmail.ProductInput` — Products to upsert. Max 500 per request.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Templates
<details><summary><code>client.Templates.List(ClientID) -> *nexmail.TemplateList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `templates:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ListTemplatesRequest{
    ClientID: "clientId",
}
_, err := client.Templates.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Max 100, default 50
    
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

<details><summary><code>client.Templates.Generate(ClientID, request) -> *nexmail.GenerationStartedResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Opens a production ticket from your brief and returns its id immediately. An alias of POST /v1/public/brands/{clientId}/tickets, which is the same call under the name that describes it: production starts straight away, a NexMail lead reviews the result and publishes it to you, and the ticket.* webhooks announce each move. templateId in the response is always null here, because a commission has no document until one is built and published to you; the ticket reports it as soon as there is one. generationId is kept as a correlation id and now carries the ticket id, so an integration matching webhooks on it still works. Commissioned work is covered by the brand Base or White Glove plan rather than by the monthly email allowance, and a brand may have ten open tickets (queued, in production or in review) at once.

**Required scope:** `templates:write`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GenerateTemplate{
    ClientID: "clientId",
    Prompt: "prompt",
}
_, err := client.Templates.Generate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**prompt:** `string` — Design brief for the email. This is what a designer works from, so specifics earn their place: the offer, the audience, the products, the tone, anything that has to appear and anything that must not. There is no conversation on this endpoint -- a question we cannot answer from the brief and the brand becomes a note on the ticket. At most 20,000 characters including the subject, preview text and product ids, which are added to it; a longer brief is refused with 400 and never cut.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Short label for the commission, as it appears on our queue and in notifications. Omit and one is taken from the opening line of the prompt. It names the work rather than the finished design, which is named as it is built.
    
</dd>
</dl>

<dl>
<dd>

**subject:** `*string` — Subject line you want on the finished email. Carried into the brief as an instruction rather than written onto a draft up front, because nothing exists to write it onto until the work is built.
    
</dd>
</dl>

<dl>
<dd>

**previewText:** `*string` — Inbox preview text you want on the finished email. Same handling as subject.
    
</dd>
</dl>

<dl>
<dd>

**creativeMode:** `*nexmail.GenerateTemplateCreativeMode` — Accepted and ignored. Design ambition and the live-text against screenshot mix are now decided by the producer from the brand's package and the brief, which is more than this request carries, so a mode set here would override a better-informed choice. Ask for what you want in the prompt instead.
    
</dd>
</dl>

<dl>
<dd>

**attachedProductIDs:** `[]string` — Product variant ids to feature as imagery and merge data. These are the variant ids from the products endpoints, not product ids -- a variant is what carries the price and the image the email renders. Ids that do not belong to this brand are rejected.
    
</dd>
</dl>

<dl>
<dd>

**onUnresolved:** `*nexmail.GenerateTemplateOnUnresolved` — Accepted and ignored. It chose between building around an unresolvable reference and ending the turn with a question, and neither happens now: the brief goes to a producer, and anything that cannot be settled from it and the brand package is raised on the ticket rather than ending the work. Watch blocked and blockedReason on the ticket for that. Passing attachedProductIds still avoids the situation entirely.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your own id for this commission, unique per brand. Send it and a retry is safe: a commission with an externalId this brand already has returns that ticket instead of opening another, whatever its state, and the rest of the body is ignored. Look a ticket up by it with GET /v1/public/brands/{clientId}/tickets?externalId=.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Templates.Get(ClientID, TemplateID) -> *nexmail.TemplateResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Includes the compiled HTML when the template has been compiled.

**Required scope:** `templates:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetTemplatesRequest{
    ClientID: "clientId",
    TemplateID: "templateId",
}
_, err := client.Templates.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Templates.Delete(ClientID, TemplateID) -> *nexmail.DeletedTemplateResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes the design from My Emails and from this API. It is archived rather than erased, the same as deleting it in the app. A design whose ticket is still open or scheduled answers 409: cancel the ticket instead, which archives the design with it when it was never exported. A scheduled ticket can be cancelled once its campaign is stopped in your sending platform, which returns the ticket to review on its own; a design kept by that cancel can then be archived here.

**Required scope:** `templates:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.DeleteTemplatesRequest{
    ClientID: "clientId",
    TemplateID: "templateId",
}
_, err := client.Templates.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Templates.RunPreflight(ClientID, TemplateID) -> *nexmail.PreflightResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Validates a template before sending: links, images, unsubscribe, merge tags, accessibility and more.

**Required scope:** `templates:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.RunPreflightTemplatesRequest{
    ClientID: "clientId",
    TemplateID: "templateId",
}
_, err := client.Templates.RunPreflight(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Templates.Edit(ClientID, TemplateID, request) -> *nexmail.GenerationStartedResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Opens a revision round on the commission this template was produced for: the design goes back into production and comes back to you changed. An alias of POST /v1/public/brands/{clientId}/tickets/{ticketId}/revisions, resolved by looking up the ticket behind the template, so it carries that endpoint's rules -- only valid while the ticket is waiting on your review. Rounds are unlimited. A template that was not commissioned through the service has no round to open and answers 400. The prompt is the whole instruction: the other request fields are accepted and ignored, and each says so.

**Required scope:** `templates:write`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.EditTemplate{
    ClientID: "clientId",
    TemplateID: "templateId",
    Prompt: "prompt",
}
_, err := client.Templates.Edit(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**prompt:** `string` — What should change about the design, in plain language. Name the target explicitly ("the hero headline", "the second product block"). This is the whole instruction: it opens a revision round on the commission the design came from, so anything you want changed belongs in this text rather than in the fields below.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Accepted and ignored. A revision round carries one instruction; ask for the rename in the prompt.
    
</dd>
</dl>

<dl>
<dd>

**subject:** `*string` — Accepted and ignored. Ask for the subject you want in the prompt.
    
</dd>
</dl>

<dl>
<dd>

**previewText:** `*string` — Accepted and ignored. Same as subject.
    
</dd>
</dl>

<dl>
<dd>

**attachedProductIDs:** `[]string` — Accepted and ignored, and no longer checked against your catalog -- a value that decides nothing should not be able to fail the request. Name the product you want in the prompt. When the change is large enough to be new work, commission it at POST /v1/public/brands/{clientId}/tickets, where attachedProductIds is read.
    
</dd>
</dl>

<dl>
<dd>

**onUnresolved:** `*nexmail.EditTemplateOnUnresolved` — Accepted and ignored. Same as on generation.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Tickets
<details><summary><code>client.Tickets.List(ClientID) -> *nexmail.TicketList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Every ticket for this brand, newest first, whatever its state. Ordered by creation so an offset walk is stable while work moves underneath it.

**Required scope:** `templates:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ListTicketsRequest{
    ClientID: "clientId",
}
_, err := client.Tickets.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Max 100, default 50
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int` 
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Only the ticket commissioned with this externalId
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tickets.Create(ClientID, request) -> *nexmail.TicketCreatedResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Opens a production ticket from a brief and returns its id immediately. Production starts straight away; a NexMail lead reviews the result and publishes it to you, and the ticket.* webhooks announce each move. Email and section tickets can be commissioned here. Name, subject and preview text are optional: supply them to control them, omit them and they are written for you. Send abTest to have the email go out as an A/B test, which needs an email platform that can run one and a contracted engagement. Commissioned work is covered by the brand Base or White Glove plan rather than by the monthly email allowance, and a brand may have ten open tickets (queued, in production or in review) at once.

**Required scope:** `templates:write`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.CreateTicket{
    ClientID: "clientId",
    Prompt: "prompt",
}
_, err := client.Tickets.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**prompt:** `string` — What to make, in your own words. This is the brief a designer works from, so specifics earn their place: the offer, the audience, the products, the tone, anything that has to appear and anything that must not. There is no conversation on this endpoint -- a question we cannot answer from the brief and the brand becomes a note on the ticket. At most 20,000 characters including the subject, preview text and product ids, which are added to it; a longer brief is refused with 400 and never cut.
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*nexmail.CreateTicketType` — What to produce. `email` is a whole campaign email; `section` is one reusable block for the brand library and needs sectionCategory.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — Short label for the ticket, as it appears on the queue and in notifications. Omit and one is taken from the opening line of the prompt.
    
</dd>
</dl>

<dl>
<dd>

**subject:** `*string` — Subject line you want on the finished email. Carried into the brief as an instruction rather than written onto the design up front, because nothing exists to write it onto until the work is built.
    
</dd>
</dl>

<dl>
<dd>

**previewText:** `*string` — Inbox preview text you want on the finished email. Same handling as subject.
    
</dd>
</dl>

<dl>
<dd>

**attachedProductIDs:** `[]string` — Product variant ids to feature. These are the variant ids from the products endpoints, not product ids -- a variant is what carries the price and the image. Ids that do not belong to this brand are rejected rather than dropped.
    
</dd>
</dl>

<dl>
<dd>

**sectionCategory:** `*nexmail.CreateTicketSectionCategory` — Which section a `section` ticket produces. Required there, ignored on every other type.
    
</dd>
</dl>

<dl>
<dd>

**dueAt:** `*time.Time` — When you need it by, as an ISO 8601 timestamp. Omit and a date is derived from the engagement's working calendar. This is a request, not a guarantee: it sets the internal commitment the queue is ordered by.
    
</dd>
</dl>

<dl>
<dd>

**abTest:** `*nexmail.TicketAbTestRequest` — Run this send as an A/B test. Refused on a brand whose email platform cannot send an A/B campaign, and on a brand whose managed work is free rather than contracted; both come back as 400 with the reason. Only an email ticket can be a test.
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your own id for this commission, unique per brand. Send it and a retry is safe: a commission with an externalId this brand already has returns that ticket instead of opening another, whatever its state, and the rest of the body is ignored. Look a ticket up by it with GET /tickets?externalId=.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tickets.Get(ClientID, TicketID) -> *nexmail.TicketResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

The state of one commission. `templateId` is null until a lead publishes the design, and a non-null value is the signal that GET /templates/{templateId} will answer for it. On an A/B test, `abTest` describes what is being tested and `variants` lists the versions you can fetch, under the same rule.

**Required scope:** `templates:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetTicketsRequest{
    ClientID: "clientId",
    TicketID: "ticketId",
}
_, err := client.Tickets.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ticketID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tickets.Update(ClientID, TicketID, request) -> *nexmail.TicketResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Moves the send date (and optionally the time) of an email that carries one. The same rules as the nexmail calendar apply: a date in the past is refused, and a date inside the production lead time is accepted. For a ticket already `scheduled` in your sending platform, `moveAtPlatform` says whether the campaign there moves too; without it the request answers 409 so you can ask. Moving the campaign is supported for Klaviyo; other platforms answer 409 and the time is changed there by hand. A ticket that has been sent, delivered or cancelled cannot be moved.

**Required scope:** `templates:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.TicketUpdate{
    ClientID: "clientId",
    TicketID: "ticketId",
    SendDate: "2026-11-24",
}
_, err := client.Tickets.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ticketID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sendDate:** `string` — The new send date, `YYYY-MM-DD`, in the brand's time zone.
    
</dd>
</dl>

<dl>
<dd>

**sendTime:** `*string` — Local send time, `HH:mm`. Omitted keeps the current time.
    
</dd>
</dl>

<dl>
<dd>

**confirmRush:** `*bool` — Deprecated and ignored. A date inside the production lead time is always accepted; the field is still read so existing callers do not fail validation.
    
</dd>
</dl>

<dl>
<dd>

**moveAtPlatform:** `*bool` — For a ticket already `scheduled` in your sending platform: `true` moves the campaign there to the new time too, `false` moves only the nexmail date. Omitted on a scheduled ticket, the request answers 409 with reason `WG_PLATFORM_MOVE_DECISION_REQUIRED`. If the platform refuses the new time, everything is left as it was (502, `WG_PLATFORM_MOVE_FAILED`).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tickets.RequestRevision(ClientID, TicketID, request) -> *nexmail.TicketResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Opens a revision round: the design goes back into production and comes back to you changed. Only valid while the ticket is `in_review` -- a ticket in any other state answers 409, because there is nothing you have been shown to revise. Rounds are unlimited. To influence work that is still being built, use direction instead.

**Required scope:** `templates:write`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.TicketRevision{
    ClientID: "clientId",
    TicketID: "ticketId",
    Prompt: "prompt",
}
_, err := client.Tickets.RequestRevision(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ticketID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**prompt:** `string` — What should change about the design you were shown, in plain language. Name the target explicitly ("the hero headline", "the second product block").
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tickets.Steer(ClientID, TicketID, request) -> *nexmail.TicketResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Pushes a note into the live production session and restarts it against the note. This is not a revision round: nothing counts against your allowance, no round opens, and it applies to work still being built rather than to a design you have been shown. Use it to correct or add to the brief while the ticket is `queued` or `in_production`; any other status answers 409, and once the design reaches you, revisions is the endpoint that applies.

**Required scope:** `templates:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.TicketDirection{
    ClientID: "clientId",
    TicketID: "ticketId",
    Note: "note",
}
_, err := client.Tickets.Steer(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ticketID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**note:** `string` — A note for whoever is building this right now. Not a revision round -- see the endpoint description for the difference.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tickets.Approve(ClientID, TicketID) -> *nexmail.TicketResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Says yes to the design you have been shown: open comment threads are closed, the approval is recorded, and the design is released. Where the ticket carries a send date and the brand has auto-scheduling on, releasing it pushes the campaign to your ESP and the ticket becomes `scheduled`. An email commissioned through this API carries no send date, so there is nothing to schedule: approval hands the design over and the ticket becomes `delivered`, which also frees its place under the open-ticket limit. Scheduling it is a separate act on your side. Only valid while the ticket is `in_review`; anything else answers 409.

**Required scope:** `templates:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ApproveTicketsRequest{
    ClientID: "clientId",
    TicketID: "ticketId",
}
_, err := client.Tickets.Approve(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ticketID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Tickets.Cancel(ClientID, TicketID, request) -> *nexmail.TicketResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Cancels a ticket at any point before it is scheduled, sent or delivered, frees its open-ticket slot, and removes it from the calendar. By default the design is also archived out of My Emails when it has never been exported or used elsewhere; pass `archiveTemplate: false` to keep it, or `true` to answer 400 rather than keep it. Cancelling an already cancelled ticket is a no-op. Sent or delivered work answers 400. A `scheduled` ticket answers 400 while its campaign is still scheduled in your sending platform; we never unschedule it there for you. Once you stop the campaign there, the ticket returns to `in_review` on its own and can be cancelled. A design that went to your platform counts as exported, so cancelling keeps it rather than archiving it.

**Required scope:** `templates:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.TicketCancel{
    ClientID: "clientId",
    TicketID: "ticketId",
}
_, err := client.Tickets.Cancel(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**ticketID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**reason:** `*string` — Why it is being called off. Recorded on the ticket for our team.
    
</dd>
</dl>

<dl>
<dd>

**archiveTemplate:** `*bool` — Archive the design out of My Emails. Unset archives it when it has never been exported or used elsewhere and keeps it otherwise; true answers 400 if it cannot be archived; false keeps it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Media
<details><summary><code>client.Media.List(ClientID) -> *nexmail.MediaList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `media:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ListMediaRequest{
    ClientID: "clientId",
}
_, err := client.Media.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**category:** `*string` — e.g. product, lifestyle, logo
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Max 200, default 60
    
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

<details><summary><code>client.Media.Import(ClientID, request) -> *nexmail.MediaResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches the image server-side and stores it in the brand media library. The URL must be publicly reachable.

**Required scope:** `media:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ImportMedia{
    ClientID: "clientId",
    URL: "https://cdn.example.com/hero.jpg",
}
_, err := client.Media.Import(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**url:** `string` — Publicly reachable URL of the image to import. Fetched server-side.
    
</dd>
</dl>

<dl>
<dd>

**title:** `*string` — Display title for the asset
    
</dd>
</dl>

<dl>
<dd>

**category:** `*string` — Library category, e.g. product, lifestyle, logo. Defaults to lifestyle.
    
</dd>
</dl>

<dl>
<dd>

**tags:** `[]string` — Tags to attach
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Esp
<details><summary><code>client.Esp.Integrations(ClientID) -> *nexmail.EspIntegrationsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `esp:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.IntegrationsEspRequest{
    ClientID: "clientId",
}
_, err := client.Esp.Integrations(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Esp.Audiences(ClientID) -> *nexmail.EspAudiencesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `esp:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.AudiencesEspRequest{
    ClientID: "clientId",
}
_, err := client.Esp.Audiences(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**espProvider:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**search:** `*string` — Filter audiences by name. Matches across the whole account, not just one page.
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Maximum audiences to return (default 200, max 500).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Esp.Exports(ClientID) -> *nexmail.EspExportList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Use this to decide whether to update an existing ESP template or create a new one.

**Required scope:** `esp:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ExportsEspRequest{
    ClientID: "clientId",
    TemplateID: []*string{
        nexmail.String(
            "templateId",
        ),
    },
}
_, err := client.Esp.Exports(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `*string` — Repeat the parameter for each template: ?templateId=a&templateId=b
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Esp.ExportTemplate(ClientID, request) -> *nexmail.EspExportResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Compiles the template server-side at request time, so the export always reflects the current version.

**Required scope:** `esp:export`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.EspExportTemplate{
    ClientID: "clientId",
    TemplateID: "templateId",
}
_, err := client.Esp.ExportTemplate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` — nexmail template id to export
    
</dd>
</dl>

<dl>
<dd>

**espProvider:** `*string` — Target provider. Omit to use the first connected ESP.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*nexmail.EspExportTemplateMode` — 'update' patches the previously-exported ESP template in place; 'create_new' creates a fresh one.
    
</dd>
</dl>

<dl>
<dd>

**editorType:** `*nexmail.EspExportTemplateEditorType` — 'code' ships static HTML; 'hybrid' makes live sections drag-and-drop editable where the ESP supports it. Defaults to 'hybrid', which Klaviyo receives as its native drag-and-drop blocks. Downgraded to 'code' only when the template has no editable region.
    
</dd>
</dl>

<dl>
<dd>

**forceExport:** `*bool` — Re-export even if already exported
    
</dd>
</dl>

<dl>
<dd>

**complianceFooter:** `*nexmail.EspExportTemplateComplianceFooter` — When 'auto', a minimal unsubscribe footer is appended if the template has no working unsubscribe link, instead of rejecting the export.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Esp.CreateCampaign(ClientID, request) -> *nexmail.EspCampaignResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Syncs the template into the ESP first, so calling export-template beforehand is unnecessary. Creates a draft unless publishAfterCreate is true, which additionally requires the esp:send scope.

**Required scope:** `esp:export`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.EspCreateCampaign{
    ClientID: "clientId",
    TemplateID: "templateId",
    Subject: "subject",
    FromName: "fromName",
    FromEmail: "fromEmail",
    IncludeAudienceIDs: []string{
        "includeAudienceIds",
    },
    SendTimeOption: nexmail.EspCreateCampaignSendTimeOptionScheduled,
}
_, err := client.Esp.CreateCampaign(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` — nexmail template id to build the campaign from
    
</dd>
</dl>

<dl>
<dd>

**espProvider:** `*string` — Target provider. Omit to use the first connected ESP.
    
</dd>
</dl>

<dl>
<dd>

**subject:** `string` — Subject line
    
</dd>
</dl>

<dl>
<dd>

**previewText:** `*string` — Inbox preview text
    
</dd>
</dl>

<dl>
<dd>

**fromName:** `string` — Sender name shown to recipients
    
</dd>
</dl>

<dl>
<dd>

**fromEmail:** `string` — Sender address; must be verified in the ESP
    
</dd>
</dl>

<dl>
<dd>

**replyTo:** `*string` — Reply-to address, defaults to fromEmail
    
</dd>
</dl>

<dl>
<dd>

**includeAudienceIDs:** `[]string` — Audience ids to send to
    
</dd>
</dl>

<dl>
<dd>

**excludeAudienceIDs:** `[]string` — Audience ids to exclude
    
</dd>
</dl>

<dl>
<dd>

**sendTimeOption:** `nexmail.EspCreateCampaignSendTimeOption` — Rejected when the provider does not advertise the option.
    
</dd>
</dl>

<dl>
<dd>

**scheduledAt:** `*string` — ISO 8601; required for 'scheduled' and 'throttled'
    
</dd>
</dl>

<dl>
<dd>

**throttlePercentage:** `*float64` — Recipients released per hour for 'throttled'
    
</dd>
</dl>

<dl>
<dd>

**campaignName:** `*string` — Campaign name in the ESP, defaults to the subject
    
</dd>
</dl>

<dl>
<dd>

**publishAfterCreate:** `*bool` — Release the campaign. Requires the esp:send scope. With sendTimeOption 'send_now' this delivers to the audience immediately and cannot be undone. Leave false to create a draft.
    
</dd>
</dl>

<dl>
<dd>

**useSmartSending:** `*bool` — Skip recipients emailed within the ESP smart-sending window
    
</dd>
</dl>

<dl>
<dd>

**editorType:** `*nexmail.EspCreateCampaignEditorType` — How the campaign's template opens in the ESP. Defaults to 'hybrid', which Klaviyo receives as its native drag-and-drop blocks. Downgraded to 'code' only when the template has no editable region.
    
</dd>
</dl>

<dl>
<dd>

**complianceFooter:** `*nexmail.EspCreateCampaignComplianceFooter` — When 'auto', appends a minimal unsubscribe footer if the template has none
    
</dd>
</dl>

<dl>
<dd>

**campaignFormat:** `*nexmail.EspCreateCampaignCampaignFormat` — 'omnichannel' creates a multi-channel campaign (Klaviyo omnichannel) the brand can add SMS or push messages to in the ESP. Only for providers whose capabilities.campaign.supportsOmnichannel is true (else 400 OMNICHANNEL_UNSUPPORTED). Always creates a new campaign, left as a draft unless publishAfterCreate is set.
    
</dd>
</dl>

<dl>
<dd>

**audiencePaths:** `[]*nexmail.CampaignAudiencePath` — Omnichannel only, at most 10. Each path is its own audience and gets its own copy of the email; includeAudienceIds may then be empty. When absent, one path is built from includeAudienceIds / excludeAudienceIds. Not combinable with an A/B test (400 OMNICHANNEL_AB_UNSUPPORTED).
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Esp.Senders(ClientID) -> *nexmail.EspSendersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

The brand's default sender first, then its saved senders, most recently used first. Pass one's fromName and fromEmail when creating a campaign; a new sender is saved to the brand when used.

**Required scope:** `esp:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.SendersEspRequest{
    ClientID: "clientId",
}
_, err := client.Esp.Senders(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Esp.OmnichannelDrafts(ClientID) -> *nexmail.EspOmnichannelDraftsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

nexmail-made omnichannel campaigns that are still drafts, newest first, with their email paths.

**Required scope:** `esp:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.OmnichannelDraftsEspRequest{
    ClientID: "clientId",
}
_, err := client.Esp.OmnichannelDrafts(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**espProvider:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Esp.AddOmnichannelPath(ClientID, EspCampaignID, request) -> *nexmail.EspAddOmnichannelPathResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds one email with its own audience to a nexmail-made omnichannel campaign that is still a draft. Never schedules or sends; 409 OMNICHANNEL_NOT_DRAFT once the campaign has left draft.

**Required scope:** `esp:export`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.EspAddOmnichannelPath{
    ClientID: "clientId",
    EspCampaignID: "espCampaignId",
    TemplateID: "templateId",
    IncludeAudienceIDs: []string{
        "includeAudienceIds",
    },
}
_, err := client.Esp.AddOmnichannelPath(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**espCampaignID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**espProvider:** `*string` — ESP provider. If omitted, uses the first connected ESP.
    
</dd>
</dl>

<dl>
<dd>

**templateID:** `string` — nexmail template for this email
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — Path label in the ESP; defaults to the template's name
    
</dd>
</dl>

<dl>
<dd>

**subject:** `*string` — Defaults to the template's subject line
    
</dd>
</dl>

<dl>
<dd>

**previewText:** `*string` — Defaults to the template's preview text
    
</dd>
</dl>

<dl>
<dd>

**includeAudienceIDs:** `[]string` — Audience IDs this email sends to
    
</dd>
</dl>

<dl>
<dd>

**excludeAudienceIDs:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**editorType:** `*nexmail.EspAddOmnichannelPathEditorType` 
    
</dd>
</dl>

<dl>
<dd>

**complianceFooter:** `*nexmail.EspAddOmnichannelPathComplianceFooter` — When 'auto', a minimal live unsubscribe footer is appended if the template has none, instead of rejecting with NO_UNSUBSCRIBE_LINK.
    
</dd>
</dl>

<dl>
<dd>

**mode:** `*nexmail.EspAddOmnichannelPathMode` — How the template sync treats a copy already in the ESP: 'update' (default) edits it in place, 'create_new' adds another.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Webhooks
<details><summary><code>client.Webhooks.List() -> *nexmail.WebhookEndpointList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Signing secrets are never included; rotate one to obtain its value again.

**Required scope:** `webhooks:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Webhooks.List(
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

<details><summary><code>client.Webhooks.Create(request) -> *nexmail.WebhookEndpointWithSecretResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the signing secret once. Store it: it is not retrievable afterwards, only replaceable via secret rotation.

**Required scope:** `webhooks:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.CreateWebhook{
    URL: "https://example.com/hooks/nexmail",
    EnabledEvents: []nexmail.CreateWebhookEnabledEventsItem{
        nexmail.CreateWebhookEnabledEventsItemEmailGenerated,
        nexmail.CreateWebhookEnabledEventsItemBrandExtractionCompleted,
    },
}
_, err := client.Webhooks.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**url:** `string` — Destination URL. Must be https.
    
</dd>
</dl>

<dl>
<dd>

**enabledEvents:** `[]nexmail.CreateWebhookEnabledEventsItem` — Event types to deliver. At least one.
    
</dd>
</dl>

<dl>
<dd>

**clientID:** `*string` — Restrict delivery to a single brand. Omit to receive events for every brand.
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — Free-text label to help you tell endpoints apart
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Get(WebhookID) -> *nexmail.WebhookEndpointResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

**Required scope:** `webhooks:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetWebhooksRequest{
    WebhookID: "webhookId",
}
_, err := client.Webhooks.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Delete(WebhookID) -> *nexmail.DeletedWebhookResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes its delivery history too. Deliveries still in retry are abandoned.

**Required scope:** `webhooks:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.DeleteWebhooksRequest{
    WebhookID: "webhookId",
}
_, err := client.Webhooks.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.Update(WebhookID, request) -> *nexmail.WebhookEndpointResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Only the fields you send are changed. Setting status back to active also clears the failure counter, so a re-enabled endpoint gets a full retry budget.

**Required scope:** `webhooks:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.UpdateWebhook{
    WebhookID: "webhookId",
}
_, err := client.Webhooks.Update(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**url:** `*string` — Destination URL. Must be https.
    
</dd>
</dl>

<dl>
<dd>

**enabledEvents:** `[]nexmail.UpdateWebhookEnabledEventsItem` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` — Free-text label
    
</dd>
</dl>

<dl>
<dd>

**status:** `*nexmail.UpdateWebhookStatus` — Set to active to resume delivery on an auto-disabled endpoint.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.RotateSecret(WebhookID) -> *nexmail.WebhookEndpointWithSecretResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Issues a new secret and returns it once. The previous secret stops verifying immediately, so deploy the new one before rotating if you cannot tolerate rejected deliveries.

**Required scope:** `webhooks:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.RotateSecretWebhooksRequest{
    WebhookID: "webhookId",
}
_, err := client.Webhooks.RotateSecret(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.ListDeliveries(WebhookID) -> *nexmail.WebhookDeliveryList</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Newest first. Use this to diagnose why an endpoint stopped receiving events: it records the response status, the error and the retry schedule for each attempt.

**Required scope:** `webhooks:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ListDeliveriesWebhooksRequest{
    WebhookID: "webhookId",
}
_, err := client.Webhooks.ListDeliveries(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` — Max 100, default 50
    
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

<details><summary><code>client.Webhooks.SendTestDelivery(WebhookID, request) -> *nexmail.SendTestDeliveryResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Queues one delivery to this endpoint immediately, regardless of what it is subscribed to, so you can verify signature checking before wiring up real events. Payload data is synthetic.

**Required scope:** `webhooks:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.SendTestDelivery{
    WebhookID: "webhookId",
}
_, err := client.Webhooks.SendTestDelivery(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**eventType:** `*nexmail.SendTestDeliveryEventType` — Event type to send. Defaults to ping. Sending a real type delivers a payload with placeholder data, so use it to exercise your routing rather than your business logic.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Users
<details><summary><code>client.Users.SaveBatch(ClientID, request) -> *nexmail.UsersBatchResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

For bringing your users over. Each is saved as in PUT /users/{userId}, and one that cannot be does not stop the others: it has an error in the answer.

**Required scope:** `profiles:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.UsersBatchInput{
    ClientID: "clientId",
    Users: []*nexmail.UserBatchItem{
        &nexmail.UserBatchItem{
            UserID: "userId",
        },
    },
}
_, err := client.Users.SaveBatch(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**users:** `[]*nexmail.UserBatchItem` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Get(ClientID, UserID) -> *nexmail.UserResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

The person with this user ID: their address and the phones they are signed in on, with whether a push would show on each. GET /profiles/{profileId} has the rest.

**Required scope:** `profiles:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetUsersRequest{
    ClientID: "clientId",
    UserID: "userId",
}
_, err := client.Users.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — Your own ID for this person
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Save(ClientID, UserID, request) -> *nexmail.SavedUserResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Stores what your server knows about the person with this user ID; a field you leave out is left as it is, and properties merge into the existing ones. A new user ID with an email joins the person who has that address, unless that person already has another user ID. Optional: signing in from your app, and sending with a userId and an email, create the user too. It never changes email consent.

**Required scope:** `profiles:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.UserInput{
    ClientID: "clientId",
    UserID: "userId",
}
_, err := client.Users.Save(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — Your own ID for this person
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` — Where their email goes when you send by userId alone. For someone who is also a customer of your connected store, the address the store has is kept.
    
</dd>
</dl>

<dl>
<dd>

**firstName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lastName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**properties:** `map[string]any` — Custom properties, merged into the profile's existing ones; null removes a key. Values are text, numbers, booleans or lists of text. At most 100 keys per request; a profile holds at most 200 keys and 32 KB. Reserved keys (email, phone, phone_number, first_name, last_name, and $-prefixed keys) are not stored as properties: they are ignored and listed in the response's ignoredKeys. New keys join the brand's property catalog.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Users.Delete(ClientID, UserID) -> *nexmail.PrivacyRequestResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Erases the person, for when they delete their account: as DELETE /profiles/{profileId}, and it cannot be undone. Their phones stop getting pushes, messages still waiting are not sent, and the content of sent ones is deleted. Everyone in the brand with the same email address counts as the same person. Follow it with GET /privacy-requests/{requestId}.

**Required scope:** `profiles:delete`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.DeleteUsersRequest{
    ClientID: "clientId",
    UserID: "userId",
}
_, err := client.Users.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — Your own ID for this person
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Profiles
<details><summary><code>client.Profiles.FindByEmail(ClientID) -> *nexmail.ProfilesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Every profile of the brand with this exact address (case-insensitive), with custom properties, email consent, suppression and list memberships. A brand can hold one person as several profiles (a store, an ESP and nexmail each write their own row); they are returned oldest first, and the list is empty when there is none. Requires the brand to send through nexmail: 403 NATIVE_SENDING_DISABLED when the organization does not, 404 when the brand has no sending domain set up.

**Required scope:** `profiles:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.FindByEmailProfilesRequest{
    ClientID: "clientId",
    Email: "email",
}
_, err := client.Profiles.FindByEmail(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` — Exact address, matched case-insensitively
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Profiles.Upsert(ClientID, request) -> *nexmail.ProfileResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Upserts on externalId when given, else on email (case-insensitive), within the brand. Names are set when given; properties merge into the existing ones. Requires the brand to send through nexmail: 403 NATIVE_SENDING_DISABLED when the organization does not, 404 when the brand has no sending domain set up.

**Required scope:** `profiles:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ProfileInput{
    ClientID: "clientId",
    Email: "email",
}
_, err := client.Profiles.Upsert(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your id for this person. Profiles match on it first, then on email. Unique per brand.
    
</dd>
</dl>

<dl>
<dd>

**firstName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lastName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**properties:** `map[string]any` — Custom properties, merged into the profile's existing ones; null removes a key. Values are text, numbers, booleans or lists of text. At most 100 keys per request; a profile holds at most 200 keys and 32 KB. Reserved keys (email, phone, phone_number, first_name, last_name, and $-prefixed keys) are not stored as properties: they are ignored and listed in the response's ignoredKeys. New keys join the brand's property catalog.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Profiles.Get(ClientID, ProfileID) -> *nexmail.ProfileDetailResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

One profile by its nexmail id: identifiers, names, custom properties, email consent, the suppression that blocks its address (if any) and its memberships of the brand's lists. 404 when the profile is not the brand's.

**Required scope:** `profiles:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetProfilesRequest{
    ClientID: "clientId",
    ProfileID: "profileId",
}
_, err := client.Profiles.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**profileID:** `string` — The profile id nexmail returned
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Profiles.Delete(ClientID, ProfileID) -> *nexmail.PrivacyRequestResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Erases the person this profile belongs to from the brand: the profile and every other profile of the brand with the same address, their identities, list memberships, consent records, flow runs and send history links, at once. Their events are deleted asynchronously, about 15 to 20 minutes later (ClickHouse rows are hidden from every read when that step runs and physically removed at the next merge of their parts); poll GET /privacy-requests/{requestId}. The address is kept only as a one-way hash, as an unsubscribe, so nexmail never mails the person again (from an import, a sync or an old send); a new signup by the person is new consent and lifts it. Daily metric counts keep the person's contribution, with no identifier. Other brands' data is never touched. Irreversible. This erases what nexmail holds: a full erasure also needs the person deleted in the brand's store (Shopify) and in Klaviyo, or their next sync brings the profile back; the tombstone still stops mail if it does. 404 when the profile is not the brand's.

**Required scope:** `profiles:delete`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.DeleteProfilesRequest{
    ClientID: "clientId",
    ProfileID: "profileId",
}
_, err := client.Profiles.Delete(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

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

<details><summary><code>client.Profiles.Unsubscribe(ClientID, ProfileID, request) -> *nexmail.ProfileUnsubscribeResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Brand-wide email unsubscribe, as the unsubscribe link in an email does: the profile leaves every list of the brand (pending signups included), its email consent becomes unsubscribed, its address is suppressed for the brand, and a consent record is written for each change. Only a new subscribe (a signup, or POST /lists/{listId}/subscribe) brings it back. already_unsubscribed means nothing changed. 404 when the profile is not the brand's.

**Required scope:** `lists:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.UnsubscribeProfilesRequest{
    ClientID: "clientId",
    ProfileID: "profileId",
    Body: &nexmail.ProfileConsentChange{},
}
_, err := client.Profiles.Unsubscribe(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**profileID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*nexmail.ProfileConsentChange` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Profiles.Suppress(ClientID, ProfileID, request) -> *nexmail.ProfileSuppressResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Manual suppression: the address is never mailed by the brand again, whatever its list memberships, and a signup does not lift it (only the brand can, in the dashboard). Upgrades an earlier unsubscribe; a complaint, an imported or a manual suppression is left as it is and reported as already_suppressed. Writes a consent record when it changes something. 404 when the profile is not the brand's, 422 when it has no email address.

**Required scope:** `lists:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.SuppressProfilesRequest{
    ClientID: "clientId",
    ProfileID: "profileId",
    Body: &nexmail.ProfileConsentChange{},
}
_, err := client.Profiles.Suppress(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**profileID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*nexmail.ProfileConsentChange` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Profiles.UpdateProperties(ClientID, ProfileID, request) -> *nexmail.ProfilePropertiesResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sets (null removes) custom properties on one profile by its nexmail id (the profileId a create or update returned). Values are checked against the brand's property catalog types, leniently; unknown keys are accepted and added to the catalog. Reserved keys (email, phone, phone_number, first_name, last_name, $-prefixed) are ignored and listed in ignoredKeys. 404 when the profile is not the brand's. 422 when a value does not fit its property's type, a key holds ] or |, or the profile would pass 200 keys or 32 KB.

**Required scope:** `profiles:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ProfilePropertiesInput{
    ClientID: "clientId",
    ProfileID: "profileId",
    Properties: map[string]any{
        "key": "value",
    },
}
_, err := client.Profiles.UpdateProperties(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**profileID:** `string` — The profile id nexmail returned
    
</dd>
</dl>

<dl>
<dd>

**properties:** `map[string]any` — Properties to set (null removes a key), at most 100. A key the brand's property catalog has must fit its type, leniently: "42" is a number, "yes" / "no" a boolean, an ISO 8601 date or an epoch number a date, comma separated text a list; a value that does not fit is refused with 422 (details name each key). An unknown key is accepted and joins the catalog with the type its value suggests. Reserved keys (email, phone, phone_number, first_name, last_name, $-prefixed) are ignored and listed in ignoredKeys; keys holding ] or | are refused with 422.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## PrivacyRequests
<details><summary><code>client.PrivacyRequests.Get(ClientID, RequestID) -> *nexmail.PrivacyRequestResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

processing until the person's events are deleted (about 15 to 20 minutes after the request), then completed. 404 for a request of another brand.

**Required scope:** `profiles:delete`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetPrivacyRequestsRequest{
    ClientID: "clientId",
    RequestID: "requestId",
}
_, err := client.PrivacyRequests.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**requestID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Lists
<details><summary><code>client.Lists.List(ClientID) -> *nexmail.ListsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the brand sends to through nexmail, by name, with their subscribed member counts. Requires the brand to send through nexmail: 403 NATIVE_SENDING_DISABLED when the organization does not, 404 when the brand has no sending domain set up.

**Required scope:** `lists:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.ListListsRequest{
    ClientID: "clientId",
}
_, err := client.Lists.List(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Lists.Create(ClientID, request) -> *nexmail.CreateListResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a list by name, optionally with double opt-in. A new list is open to browser signup forms unless openToForms is false. Names are unique per brand, case-insensitive: a live list with the name comes back as it is, with created false and its settings unchanged (so a retry is safe). 409 when the name belongs to a list that was deleted. Requires the brand to send through nexmail: 403 NATIVE_SENDING_DISABLED when the organization does not, 404 when the brand has no sending domain set up.

**Required scope:** `lists:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.CreateList{
    ClientID: "clientId",
    Name: "name",
}
_, err := client.Lists.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` — Unique per brand, case-insensitive. A live list with this name is returned as it is.
    
</dd>
</dl>

<dl>
<dd>

**doubleOptIn:** `*bool` — Confirm signups by email (double opt-in). Default false. Only applied when the list is created.
    
</dd>
</dl>

<dl>
<dd>

**openToForms:** `*bool` — Let browser signup with the publishable key add people to the list. Default true. Only applied when the list is created.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Lists.Subscribe(ClientID, ListID, request) -> *nexmail.SubscribeResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates or updates the profile like POST /profiles, then subscribes it with a consent record. Single opt-in lists subscribe the person at once. Double opt-in lists (the list's setting in nexmail) record the person as pending and send them a confirmation email; they are subscribed, and the list's flows start, only when they confirm. A repeat call within 24 hours sends no second email, and an unconfirmed signup expires after 7 days. There is no way to skip confirmation over the API: imports with existing consent go through the dashboard. A person who unsubscribed is subscribed again only through this call, which is a new consent and is recorded as one; it also lifts their unsubscribe from the brand. Suppressions for hard bounces, spam complaints and manual or imported suppressions are never lifted: the membership is recorded and suppressed comes back true (on a double opt-in list, no confirmation email is sent). already_subscribed means nothing changed and no consent record was written. Requires the brand to send through nexmail: 403 NATIVE_SENDING_DISABLED when the organization does not, 404 when the brand has no sending domain set up.

**Required scope:** `lists:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.Subscribe{
    ClientID: "clientId",
    ListID: "listId",
    Email: "email",
    Consent: &nexmail.Consent{
        Source: "source",
    },
}
_, err := client.Lists.Subscribe(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**listID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` — Your id for this person
    
</dd>
</dl>

<dl>
<dd>

**firstName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lastName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**consent:** `*nexmail.Consent` — Proof of the consent this subscribe rests on. Required: every subscribe is recorded.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Lists.SubscribeBulk(ClientID, ListID, request) -> *nexmail.BulkSubscribeResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

The single subscribe, for up to 100 people in one call, each with a result of their own in request order. The list's opt-in setting applies to everyone (pending and a confirmation email on a double opt-in list; there is no skip). Idempotent per person: someone already subscribed comes back already_subscribed with nothing written, and a pending person is not emailed again within 24 hours, so a retried call is safe. An address given twice is handled once. A person whose profile cannot be written (properties past the per-profile bounds) comes back failed, and the others are still subscribed. Each person may carry their own consent proof; the call's consent applies to the rest. Requires the brand to send through nexmail: 403 NATIVE_SENDING_DISABLED when the organization does not, 404 when the brand has no sending domain set up.

**Required scope:** `lists:write`  
**Rate limit:** This endpoint is expensive to serve and is metered more tightly than ordinary reads and writes. The budget is shared across every key in your organization. Read the `X-RateLimit-*` response headers for your current allowance.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.BulkSubscribe{
    ClientID: "clientId",
    ListID: "listId",
    Profiles: []*nexmail.BulkSubscribeProfile{
        &nexmail.BulkSubscribeProfile{
            Email: "email",
        },
    },
    Consent: &nexmail.Consent{
        Source: "source",
    },
}
_, err := client.Lists.SubscribeBulk(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**listID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**profiles:** `[]*nexmail.BulkSubscribeProfile` — 1 to 100 people. An address given twice is handled once and reported for each.
    
</dd>
</dl>

<dl>
<dd>

**consent:** `*nexmail.Consent` — Consent proof for everyone in the call who has none of their own
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Lists.Members(ClientID, ListID) -> *nexmail.ListMembersResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Members of the list with their status (subscribed, pending or unsubscribed), oldest first, a page at a time: pass the response's nextCursor as cursor for the next page. Members who join during paging appear on a later page. Requires the brand to send through nexmail: 403 NATIVE_SENDING_DISABLED when the organization does not, 404 when the brand has no sending domain set up.

**Required scope:** `lists:read`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.MembersListsRequest{
    ClientID: "clientId",
    ListID: "listId",
}
_, err := client.Lists.Members(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**listID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*nexmail.MemberStatus` — Only members in this status; default all
    
</dd>
</dl>

<dl>
<dd>

**cursor:** `*string` — nextCursor from the previous page
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Lists.Unsubscribe(ClientID, ListID, request) -> *nexmail.UnsubscribeResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes every profile of the brand with this email (case-insensitive) from the list, with a consent record per change. Other lists and the brand-wide email consent are unchanged. not_subscribed means nothing changed. Requires the brand to send through nexmail: 403 NATIVE_SENDING_DISABLED when the organization does not, 404 when the brand has no sending domain set up.

**Required scope:** `lists:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.Unsubscribe{
    ClientID: "clientId",
    ListID: "listId",
    Email: "email",
}
_, err := client.Lists.Unsubscribe(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**listID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Events
<details><summary><code>client.Events.Create(ClientID, request) -> *nexmail.EventResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates or updates the profile like POST /profiles (userId, email or externalId required), stores the event, and starts every live flow triggered by this metric for that profile if it consents to email marketing. Send a uniqueId to make retries safe: the same uniqueId is stored once and starts flows once. Refused with 422: a metric name nexmail writes itself (email engagement, bounces, subscribes, unsubscribes), or a new name once the brand already sends 200 distinct names. 'Placed Order' and the other commerce metrics are read as orders, product views, carts and checkouts by analytics. Requires the brand to send email or push through nexmail: 403 NATIVE_SENDING_DISABLED when it does neither, 404 when it sends email and has no sending domain set up.

**Required scope:** `events:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.Event{
    ClientID: "clientId",
    Metric: "metric",
    Profile: &nexmail.EventProfile{},
}
_, err := client.Events.Create(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**metric:** `string` — The metric name, e.g. 'Signed Up'. Flows triggered by this metric start for the profile. A brand may send at most 200 distinct names; names nexmail writes itself (email engagement, bounces, subscribes and unsubscribes) are refused.
    
</dd>
</dl>

<dl>
<dd>

**profile:** `*nexmail.EventProfile` — Who did it. Upserted like POST /profiles.
    
</dd>
</dl>

<dl>
<dd>

**properties:** `map[string]any` — Event payload, any JSON object up to 32768 bytes serialized. Stored with the event.
    
</dd>
</dl>

<dl>
<dd>

**value:** `*float64` — Monetary value of the event, if any (stored to 2 decimals)
    
</dd>
</dl>

<dl>
<dd>

**time:** `*time.Time` — When it happened, ISO 8601. Defaults to now. At most 5 minutes in the future and 30 days in the past.
    
</dd>
</dl>

<dl>
<dd>

**uniqueID:** `*string` — Your id for this event. A retry with the same uniqueId is accepted, stored once, and starts no flow a second time. Without it every call is a new event.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## SendingDomains
<details><summary><code>client.SendingDomains.GetSendingDomain(ClientID) -> *nexmail.SendingDomainResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

The domain, sender, verification status and sending state, with the DNS records to add and each record's status as of the last check, and whether a DMARC record covers the domain (its own, inherited from the organizational domain, or missing). sendingDomain is null until one is set up. 403 NATIVE_SENDING_DISABLED when the brand does not send through nexmail; 404 not_found for a brand the key cannot reach.

**Required scope:** `domains:read` or `domains:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetSendingDomainSendingDomainsRequest{
    ClientID: "clientId",
}
_, err := client.SendingDomains.GetSendingDomain(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SendingDomains.SetUpSendingDomain(ClientID, request) -> *nexmail.SendingDomainResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sets up the domain and sender and returns the DNS records to add: one DKIM TXT record, an MX and an SPF TXT record at send.<domain>, and a recommended DMARC TXT record (skip it when the domain or its parent already has one; two DMARC records break both). Idempotent: the same domain again keeps its DKIM key and verification and updates the sender. A different domain replaces the current one and restarts verification. Verification then runs on its own every five minutes for 72 hours; POST /sending-domain/verify checks now. Errors: 400 invalid_request (details.reason invalid_domain or invalid_sender), 409 conflict (details.reason sending_domain_taken when another brand uses the domain, sends_in_progress when changing the domain while sends are queued), 503 service_unavailable (details.reason sending_domain_provider_error). Changes need the domains:write scope and a key minted by a member allowed to manage domains (403 forbidden otherwise). 403 NATIVE_SENDING_DISABLED when the brand does not send through nexmail; 404 not_found for a brand the key cannot reach.

**Required scope:** `domains:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.SetupSendingDomain{
    ClientID: "clientId",
    Domain: "domain",
    FromAddress: "fromAddress",
    FromName: "fromName",
}
_, err := client.SendingDomains.SetUpSendingDomain(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**domain:** `string` — A domain or subdomain the brand controls, e.g. mail.yourbrand.com. A subdomain keeps the root domain's mail untouched
    
</dd>
</dl>

<dl>
<dd>

**fromAddress:** `string` — The From address; must end in @<domain>
    
</dd>
</dl>

<dl>
<dd>

**fromName:** `string` — The From display name
    
</dd>
</dl>

<dl>
<dd>

**replyTo:** `*string` — Reply-To, any domain
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SendingDomains.VerifySendingDomain(ClientID) -> *nexmail.SendingDomainResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Checks every record now and returns each one's status, plus the DMARC lookup. A failed domain starts over with a fresh 72 hours. Checks within 20 seconds of the last one return that result. DMARC never holds verification back. Errors: 404 not_found (details.reason sending_domain_not_found), 503 service_unavailable (details.reason sending_domain_provider_error). Changes need the domains:write scope and a key minted by a member allowed to manage domains (403 forbidden otherwise). 403 NATIVE_SENDING_DISABLED when the brand does not send through nexmail; 404 not_found for a brand the key cannot reach.

**Required scope:** `domains:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.VerifySendingDomainSendingDomainsRequest{
    ClientID: "clientId",
}
_, err := client.SendingDomains.VerifySendingDomain(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SendingDomains.GetClickTrackingDomain(ClientID) -> *nexmail.ClickTrackingStateResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Whether custom click tracking domains are offered (available), the CNAME target, the suggested host (click.<sending domain>), the host links use right now, and the domain with its status, the record to add and what is wrong when it is stuck. A pending domain is checked again when last checked over a minute ago. 403 NATIVE_SENDING_DISABLED when the brand does not send through nexmail; 404 not_found for a brand the key cannot reach.

**Required scope:** `domains:read` or `domains:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetClickTrackingDomainSendingDomainsRequest{
    ClientID: "clientId",
}
_, err := client.SendingDomains.GetClickTrackingDomain(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SendingDomains.SetUpClickTrackingDomain(ClientID, request) -> *nexmail.ClickTrackingDomainResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Needs a verified sending domain. Uses click.<sending domain> unless another subdomain is given; idempotent for the same host. Returns the one CNAME record to add. It must be DNS only (not proxied), and CAA records, if the domain has any, must allow amazon.com. Links switch over only after DNS, the certificate and an HTTPS check pass, within 72 hours. Errors: 400 invalid_request (details.reason invalid_hostname), 404 not_found (details.reason sending_domain_not_found), 409 conflict (details.reason sending_domain_not_verified, click_tracking_domain_exists or click_tracking_domain_taken), 503 service_unavailable (details.reason click_tracking_unavailable where the feature is not offered). Changes need the domains:write scope and a key minted by a member allowed to manage domains (403 forbidden otherwise). 403 NATIVE_SENDING_DISABLED when the brand does not send through nexmail; 404 not_found for a brand the key cannot reach.

**Required scope:** `domains:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.SetupClickTrackingDomain{
    ClientID: "clientId",
}
_, err := client.SendingDomains.SetUpClickTrackingDomain(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**subdomain:** `*string` — Subdomain label under the sending domain (default "click"); a full host under the sending domain is accepted too. "send" is taken by the bounce records
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SendingDomains.RemoveClickTrackingDomain(ClientID) -> *nexmail.ClickTrackingDomainResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Links and opens in new mail go back to the default tracking domain first, then the domain is marked removed. Links in mail already sent keep working. Returns the domain with status removed (or removing while the switch back is retried). Errors: 404 not_found (details.reason click_tracking_domain_not_found), 503 service_unavailable (details.reason click_tracking_unavailable, or click_tracking_reset_failed when the switch back failed; it is retried). Changes need the domains:write scope and a key minted by a member allowed to manage domains (403 forbidden otherwise). 403 NATIVE_SENDING_DISABLED when the brand does not send through nexmail; 404 not_found for a brand the key cannot reach.

**Required scope:** `domains:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.RemoveClickTrackingDomainSendingDomainsRequest{
    ClientID: "clientId",
}
_, err := client.SendingDomains.RemoveClickTrackingDomain(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.SendingDomains.RecheckClickTrackingDomain(ClientID) -> *nexmail.ClickTrackingDomainResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Moves a pending domain along without waiting for the five-minute check. A failed domain starts over with a fresh 72 hours; an active one runs its HTTPS check. Errors: 404 not_found (details.reason click_tracking_domain_not_found), 503 service_unavailable (details.reason click_tracking_unavailable). Changes need the domains:write scope and a key minted by a member allowed to manage domains (403 forbidden otherwise). 403 NATIVE_SENDING_DISABLED when the brand does not send through nexmail; 404 not_found for a brand the key cannot reach.

**Required scope:** `domains:write`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.RecheckClickTrackingDomainSendingDomainsRequest{
    ClientID: "clientId",
}
_, err := client.SendingDomains.RecheckClickTrackingDomain(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## Messages
<details><summary><code>client.Messages.Send(ClientID, request) -> *nexmail.AcceptedSendResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sends a push, an email, or both, to one person or to a list: a receipt, a login code, a new comment. Name people by email, by your own userId, or by both. It is accepted at once and sent within seconds; each person on each channel is a message of its own, to follow with GET /messages/{messageId}, GET /sends/{sendId} or the message.* webhooks. Someone who cannot be reached fails alone: their message comes back failed, with the reason, and the others go out. An address that bounced or complained is not sent to. A marketing unsubscribe does not stop these messages, so do not send marketing here. Send an Idempotency-Key to make retries safe.

**Required scope:** `messages:send`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.SendMessagesRequest{
    ClientID: "clientId",
    Body: &nexmail.SendMessage{
        To: &nexmail.SendMessageTo{
            MessageTo: &nexmail.MessageTo{},
        },
    },
}
_, err := client.Messages.Send(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` — Any string of yours, up to 255 characters, unique to this request. The same key with the same body returns the first answer, with Idempotent-Replayed: true, and sends nothing. With another body it is a 409.
    
</dd>
</dl>

<dl>
<dd>

**request:** `*nexmail.SendMessage` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.SendBatch(ClientID, request) -> *nexmail.AcceptedSendsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

For content that differs per person: up to 100 sends, each as in POST /messages, and up to 1,000 people in all. The answer has one result per send, in your order. A malformed one refuses the whole request, and nothing is sent.

**Required scope:** `messages:send`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.SendMessageBatch{
    ClientID: "clientId",
    Sends: []*nexmail.SendMessage{
        &nexmail.SendMessage{
            To: &nexmail.SendMessageTo{
                MessageTo: &nexmail.MessageTo{},
            },
        },
    },
}
_, err := client.Messages.SendBatch(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` — Any string of yours, up to 255 characters, unique to this request. The same key with the same body returns the first answer, with Idempotent-Replayed: true, and sends nothing. With another body it is a 409.
    
</dd>
</dl>

<dl>
<dd>

**sends:** `[]*nexmail.SendMessage` — Up to 100 sends, and 1,000 people in all of them together
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Estimate(ClientID, request) -> *nexmail.SendEstimateResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Takes the body of POST /messages and answers how many people each channel would reach, and why it would not reach the rest. Nothing is sent or stored.

**Required scope:** `messages:send`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.EstimateMessagesRequest{
    ClientID: "clientId",
    Body: &nexmail.SendMessage{
        To: &nexmail.SendMessageTo{
            MessageTo: &nexmail.MessageTo{},
        },
    },
}
_, err := client.Messages.Estimate(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**request:** `*nexmail.SendMessage` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.Get(ClientID, MessageID) -> *nexmail.MessageResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

How far one message to one person got. Messages are kept for 30 days.

**Required scope:** `messages:send`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetMessagesRequest{
    ClientID: "clientId",
    MessageID: "messageId",
}
_, err := client.Messages.Get(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**messageID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Messages.GetSend(ClientID, SendID) -> *nexmail.SendTotalsResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

How many of one request's messages were sent, opened, failed and so on, per channel, and why they failed. Kept for 30 days.

**Required scope:** `messages:send`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &nexmail.GetSendMessagesRequest{
    ClientID: "clientId",
    SendID: "sendId",
}
_, err := client.Messages.GetSend(
    context.TODO(),
    request,
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**sendID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

