# Obsidian Bazaar: EKS + Chaos Market + Provenance Ledger

Obsidian Bazaar is a rare EKS project that runs a decentralized "chaos market" where services bid for resources using tokens minted from SLO health. A market controller settles each auction epoch, chaos taxes are applied for unhealthy services, and all events are written to a tamper-evident ledger (immudb).

## What you get in this repo
- Full architecture and component design in `ARCHITECTURE.md`.
- CRDs and controller skeleton for `Budget` and `Bid` objects.
- GitOps-ready manifests for Argo CD, Gatekeeper, LitmusChaos, KEDA, and observability.
- Sample services (Merchant-A and Merchant-B) to demonstrate the market effect.

## Repository layout
```
./
  ARCHITECTURE.md
  controllers/market-controller/     # Go controller for Budget/Bid CRDs
  deploy/                            # GitOps-ready manifests
    argo/                            # Argo CD project + app
    base/                            # Base manifests (CRDs, controller, etc.)
```

## Quick start (MVP)
Prereqs (install once):
- Gatekeeper
- KEDA
- LitmusChaos

Install operators (examples):
```bash
kubectl apply -f https://raw.githubusercontent.com/open-policy-agent/gatekeeper/v3.14.0/deploy/gatekeeper.yaml
kubectl apply -f https://github.com/kedacore/keda/releases/download/v2.12.1/keda-2.12.1.yaml
kubectl apply -f https://litmuschaos.github.io/litmus/litmus-operator-v3.0.0.yaml
```

More details: see `OPERATOR-INSTALL.md`.

1) Create an EKS cluster with a managed node group.
2) Install Argo CD (or apply `deploy/` manually).
3) Apply base manifests:
   ```bash
   kubectl apply -k deploy/base
   ```
   Or apply each folder:
   ```bash
   kubectl apply -f deploy/base/crds
   kubectl apply -f deploy/base/controller
   kubectl apply -f deploy/base/ledger
   kubectl apply -f deploy/base/observability
   kubectl apply -f deploy/base/policies
   kubectl apply -f deploy/base/keda
   kubectl apply -f deploy/base/chaos
   kubectl apply -f deploy/base/samples
   ```
4) Create sample budgets and bids and watch allocations.
5) Review ledger writes in immudb.

## Build and publish the controller image
```bash
make build
make docker-build IMAGE=ghcr.io/your-org/market-controller:latest
make docker-push IMAGE=ghcr.io/your-org/market-controller:latest
```

Then update `deploy/base/controller/deployment.yaml` with your image.

## Demo scenario
- **Merchant-A** passes SLOs and earns more tokens.
- **Merchant-B** fails SLOs and gets chaos-taxed.

Observe:
- The `market-allocations` ConfigMap updated by the controller.
- Gatekeeper blocking invalid bids.
- Litmus chaos workflows triggered for failures.
- immudb ledger entries for bids and outcomes.

## Notes
- The controller is intentionally minimal and safe to extend.
- Replace the ledger writer with a production-grade immudb client for real use.
- KEDA scalers expect a `market_allocation_tokens` metric; add an exporter if you want live scaling.
