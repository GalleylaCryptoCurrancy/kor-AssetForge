# Deployment rollback

Identify the previous known-good image tag or Helm revision before rollback.

```sh
helm history assetforge --namespace assetforge
helm rollback assetforge <revision> --namespace assetforge --wait
```

For staging:

```sh
helm history assetforge-staging --namespace assetforge-staging
helm rollback assetforge-staging <revision> --namespace assetforge-staging --wait
```

After rollback, verify API health and the frontend, then inspect pod events and
application logs. Database migrations are not automatically reversed; a
rollback must not proceed if the new release requires a backward-incompatible
schema change. Restore application traffic only after health and smoke checks
pass.
