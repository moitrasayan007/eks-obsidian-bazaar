# Obsidian Bazaar Architecture

## Overview
Obsidian Bazaar is an economy-driven control plane on EKS. Services "bid" for resources based on SLO health, then receive allocations for a fixed auction epoch. Failures trigger chaos taxes, and all market events are written to a tamper-evident ledger (immudb).

## High-Level Diagram (text)
```
                 +--------------------------+
                 |        Argo CD           |
                 |  GitOps auction state    |
                 +------------+-------------+
                              |
                              v
+-------------+    +----------+-----------+    +------------------+
| Prometheus  |--->| Token Minter CronJob |--->| Budget CRDs      |
| Alertmanager|    +----------+-----------+    +------------------+
+------+------+               |                         |
       |                      v                         |
       |              +-------+-------+                 |
       |              | Market Controller|<-------------+
       |              +-------+-------+                 |
       |                      |                         |
       v                      v                         v
+-------------+        +--------------+           +-------------+
| LitmusChaos |<-------|  Bid CRDs    |---------->| KEDA        |
| (chaos tax) |        +--------------+           | (scaling)   |
+------+------+                                  +------+------+ 
       |                                                |
       v                                                v
+-------------+                                  +-------------+
| immudb      |<----------- Ledger Writer -------| Services    |
| ledger      |                                  | Merchants   |
+-------------+                                  +-------------+
```

## Components
- **Market Controller**: Reconciles `Bid` and `Budget` CRDs, decides winners for each epoch, and writes allocations.
- **Token Minter**: CronJob that converts SLO health into tokens on `Budget` CRDs.
- **KEDA**: Scales services based on allocation/auction results.
- **LitmusChaos**: Applies chaos experiments as penalties when SLOs are violated.
- **OPA Gatekeeper**: Blocks bids that violate market policy (e.g., bid too high while degraded).
- **immudb Ledger**: Tamper-evident log of bids, wins, and chaos events.
- **OpenTelemetry Collector**: Captures telemetry for auctions and chaos.

## Data Flows
1) **SLO Health -> Tokens**
   - Prometheus SLOs are read by the Token Minter.
   - Token Minter updates `Budget` CRDs with available tokens.

2) **Bids -> Allocations**
   - Services submit `Bid` CRDs with desired resources.
   - Market Controller validates budgets and writes allocations to a shared ConfigMap.

3) **Chaos Taxation**
   - If SLOs fail, LitmusChaos is triggered.
   - Chaos outcomes reduce future token minting and are recorded to the ledger.

4) **Provenance Logging**
   - The ledger writer appends each auction result and chaos event to immudb.

## Security & Policy
- **OPA Gatekeeper** enforces constraints such as max bid per service and bid refusal when error budget is below a threshold.
- **IRSA** is used for minimal AWS permissions.
- **Namespace isolation** for services participating in the market.

## Failure Modes & Recovery
- **Token Minter failure**: budgets remain unchanged; auctions use last known state.
- **Controller failure**: auctions pause; bids remain pending.
- **immudb failure**: ledger write retries; auction proceeds but logs are cached.

## Architecture Choices
- **immudb** replaces blockchain for tamper-evident logs without chain overhead.
- **KEDA** decouples scaling from auction logic.
- **LitmusChaos** makes chaos a first-class part of market economics.
