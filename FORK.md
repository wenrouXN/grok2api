# Fork notes (wenrouXN/grok2api)

This GitHub fork originally tracked the **Python** tree on `main`.
Our production Go stack uses separate branches:

| Branch | Role |
|--------|------|
| `go-main` | Clean mirror of `chenyme/grok2api` `main` (Go rewrite). Prefer rebasing this onto upstream. |
| `flare` | **Local delta only**: FlareSolverr auto-clearance for Grok Web egress. Built as `grok2api-local:flare`. |
| `main` (origin) | Historical Python fork tip — leave alone unless you intentionally work on Python. |

## Remotes

```bash
git remote -v
# origin   = https://github.com/wenrouXN/grok2api.git
# upstream = https://github.com/chenyme/grok2api.git
```

## Sync upstream Go

```bash
git fetch upstream
git checkout go-main
git rebase upstream/main
git push origin go-main

git checkout flare
git rebase go-main   # expect conflicts only in egress FlareSolverr patch files
# resolve, then:
git push origin flare --force-with-lease
```

## Allowed fork delta (flare)

Keep the surface small for easy sync:

- `backend/internal/infra/egress/flaresolverr.go` (new)
- `backend/internal/infra/egress/manager.go` (refresh hooks)
- `backend/internal/infra/config/config.go` (`flaresolverr` config)
- `backend/internal/app/application.go` (wire NewManagerWithFlare)

Do **not** dump ops docs, compose host paths, credentials, or media-creater skill glue into this fork.
Those live in OpenClaw deploy dir / skills:

- Deploy: `/vol1/1000/config/share/grok2api-go/`
- Image: `grok2api-local:flare`

## Deploy rebuild

```bash
cd /vol1/1000/config/share/grok2api-go
# compose build context: ./src/grok2api (this repo)
docker compose build grok2api && docker compose up -d grok2api
```
