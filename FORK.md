# Fork notes (wenrouXN/grok2api)

Official GitHub fork of `chenyme/grok2api`.

| Branch | Role |
|--------|------|
| `main` | Historical **Python** tip (pre-Go rewrite). Do not use for current deploy. |
| `go-main` | Clean Go baseline from `upstream/main` (workflows omitted — see token note). |
| `flare` | **Production delta**: FlareSolverr auto-clearance for Grok Web egress. |

## Remotes

```bash
git remote -v
# origin   = https://github.com/wenrouXN/grok2api.git   (our GitHub fork)
# upstream = https://github.com/chenyme/grok2api.git
```

## Sync upstream Go

```bash
git fetch upstream
git checkout go-main
git rebase upstream/main
# if workflows reappear and push fails (OAuth lacks `workflow` scope):
#   git rm -r .github/workflows && git commit -m "chore: omit workflows for deploy token"
git push origin go-main

git checkout flare
git rebase go-main
git push origin flare --force-with-lease
```

## Allowed fork delta (flare)

- `backend/internal/infra/egress/flaresolverr.go` (new)
- `backend/internal/infra/egress/manager.go` (refresh hooks)
- `backend/internal/infra/config/config.go` (`flaresolverr` config)
- `backend/internal/app/application.go` (wire NewManagerWithFlare)
- `FORK.md`

Deploy/config host glue stays in `/vol1/1000/config/share/grok2api-go/` (not in git if secrets).

## GitHub token note

Pushing `.github/workflows/*` needs OAuth scope `workflow`. This fork currently omits workflows on `go-main` so the deploy token can push.

## Deploy rebuild

```bash
cd /vol1/1000/config/share/grok2api-go
docker compose build grok2api && docker compose up -d grok2api
```
