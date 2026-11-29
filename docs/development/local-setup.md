# Local setup

Runtime layout is in [architecture.md](../architecture.md). This page is how to boot the Talos/Argo loop on a laptop.

## Prerequisites

- [Nix](https://nixos.org/) with [devenv](https://devenv.sh/) for pinned tooling
- A talos-prod cluster brought up by `talos-proxmox` (its platform root installs Argo CD)
- [Doppler](https://doppler.com/) access to project `talos-proxmox` (kubeconfig)
- Cloudflare Zero Trust tunnel for `shop.phuchoang.sbs`

Argo CD runs inside talos-prod and deploys only to that cluster. Fetch its kubeconfig from Doppler. The `talos-proxmox` tenants chart creates the `marketplace` namespace and its `root` Application, so nothing else is applied. Children retry until the platform operators and CRDs are available, so no readiness wait is needed:

```bash
umask 077
doppler secrets get KUBECONFIG --plain --project talos-proxmox --config prod \
  > "$HOME/.kube/talos-prod.yaml"
export KUBECONFIG="$HOME/.kube/talos-prod.yaml"
```

The `prod` cluster is the development server. Children follow the tenant root’s deployment ref and use the image SHA pinned in that release. See [gitops.md](../deployment/gitops.md) for deployment configuration.

## Development shell

```bash
devenv shell
```

Go, protobuf, `kubectl`, `helm`, Doppler, OpenSpec. Shell entry loads tooling and installs the commit hook; code generation, module sync, and formatting run explicitly. Run `devenv tasks run <task>` for `codegen:proto`, `codegen:sqlc`, `codegen:templ`, `codegen:tailwind`, or `go:tidy`. Formatting runs through the commit hook or manually with `treefmt`. Commit the generated files; CI builds the `web` image from them.

## Browser

Cloudflare Tunnel → Istio Gateway (`ecommerce-ingress-istio.marketplace.svc.cluster.local:80`).

| Hostname             | Backend |
| -------------------- | ------- |
| `shop.phuchoang.sbs` | `web`   |

The marketplace chart has no payment gateway integration. Checkout submission returns unavailable without creating an order or reserving stock.

Smoke-check:

```bash
kubectl --kubeconfig="$HOME/.kube/talos-prod.yaml" get applications -n argo-cd
kubectl --kubeconfig="$HOME/.kube/talos-prod.yaml" get gateway,httproute -n marketplace
kubectl --kubeconfig="$HOME/.kube/talos-prod.yaml" get svc -n marketplace -l gateway.networking.k8s.io/gateway-name=ecommerce-ingress
kubectl --kubeconfig="$HOME/.kube/talos-prod.yaml" get pods -n marketplace
```

Optional debug: `kubectl -n marketplace port-forward svc/web 8080:8080`.

## Integration testing

Integration tests use Testcontainers (Docker on the laptop). Full flows: Talos + Argo + GHCR.

## Infrastructure formatting

The existing treefmt/Oxfmt hook formats plain YAML, including chart values and Argo roots. Helm template files remain excluded. Chart validation runs with the other checks in `devenv tasks run repo:lint`.
