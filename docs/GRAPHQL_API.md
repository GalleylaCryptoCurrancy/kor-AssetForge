# GraphQL API

The GraphQL endpoint is `POST /graphql`. In development, `GET /graphql` serves a small playground. The production POST endpoint remains available; the interactive playground is disabled.

Example:

```graphql
query {
  assets(first: 10) {
    edges { node { id name symbol status } cursor }
    pageInfo { hasNextPage endCursor }
  }
}
```

Mutations are available for assets and marketplace listings:

```graphql
mutation {
  createAsset(input: {name:"Art", symbol:"ART", assetType:"art", totalSupply:100}) {
    id name symbol
  }
}
```

GraphQL and REST share GORM models and services. Mutations update the same database state and asset event log. Protected operations must use the existing JWT authentication mechanism. GraphQL returns standard `data` and `errors` response fields.
