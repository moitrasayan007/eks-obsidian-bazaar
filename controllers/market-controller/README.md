# Market Controller

Minimal controller-runtime based controller for `Budget` and `Bid` CRDs.

## Behavior
- Initializes `status.availableTokens` from `spec.tokens`.
- Accepts bids that are within available tokens and `spec.maxBid`.
- Writes allocations to a shared `market-allocations` ConfigMap.

## Development
```bash
cd controllers/market-controller
go run ./main.go
```
