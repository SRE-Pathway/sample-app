# sample-app

A tiny page showing `version=<build> client=<CLIENT> env=<ENVIRONMENT>`. Built by `.github/workflows/build.yml`:

| Push to | Image tag |
|---|---|
| `dev` | `dev-<run>-<sha>` |
| `main` | contents of `VERSION` (must be new) |

Used by [kargo-gitops-lab](https://github.com/SRE-Pathway/kargo-gitops-lab).
