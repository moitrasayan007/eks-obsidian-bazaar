package v1

import "k8s.io/apimachinery/pkg/runtime/schema"

const (
  Group   = "market.obsidianbazaar.io"
  Version = "v1alpha1"
)

var (
  BudgetGVK = schema.GroupVersionKind{Group: Group, Version: Version, Kind: "Budget"}
  BidGVK    = schema.GroupVersionKind{Group: Group, Version: Version, Kind: "Bid"}
)
