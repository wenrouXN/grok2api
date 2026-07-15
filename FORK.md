# Fork notes (wenrouXN/grok2api-go)

Production Go mirror. GitHub only allows **one** fork of `chenyme/grok2api` per account;
that slot is already used by the historical **Python** fork `wenrouXN/grok2api` (`legacy` remote).

| Branch | Role |
|--------|------|
| `go-main` | Clean baseline of `chenyme/grok2api` `main` (Go rewrite), minus `.github/workflows` (see token note). |
| `flare` | **Local delta only**: FlareSolverr auto-clearance for Grok Web egress. Built as `grok2api-local:flare`. |

## Remotes

```bash
git remote -v
# origin   = https://github.com/wenrouXN/grok2api-go.git   (this Go mirror)
# upstream = https://github.com/chenyme/grok2api.git       (official)
# legacy   = https://github.com/wenrouXN/grok2api.git      (Python-era GitHub fork)
```

## Sync upstream Go

```bash
git fetch upstream
git checkout go-main
git rebase upstream/main
# if workflows reappear and push fails on workflow scope, drop them again:
#   git rm -r .github/workflows && git commit -m "chore: omit workflows for deploy token"
git push origin go-main

git checkout flare
git rebase go-main   # expect conflicts only in egress FlareSolverr patch files
git push origin flare --force-with-lease
```

## Allowed fork delta (flare)

Keep the surface small for easy sync:

- `backend/internal/infra/egress/flaresolverr.go` (new)
- `backend/internal/infra/egress/manager.go` (refresh hooks)
- `backend/internal/infra/config/config.go` (`flaresolverr` config)
- `backend/internal/app/application.go` (wire NewManagerWithFlare)
- `FORK.md` (this file)

Do **not** dump ops docs, compose host paths, credentials, or OpenClaw skill glue into this repo.
Those live under deploy dir:

- Deploy: `/vol1/1000/config/share/grok2api-go/`
- Image: `grok2api-local:flare`

## GitHub token note

Pushing upstream `.github/workflows/*` requires OAuth scope `workflow`.
This mirror currently **omits** workflows on `go-main` so the current deploy token can push.
Restore from `upstream/main` when a workflow-scoped token is available.

## Deploy rebuild

```bash
cd /vol1/1000/config/share/grok2api-go
# compose build context: ./src/grok2api (this repo)
docker compose build grok2api && docker compose up -d grok2api
```
