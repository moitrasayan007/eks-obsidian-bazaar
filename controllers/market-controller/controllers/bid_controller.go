package controllers

import (
  "context"
  "fmt"

  corev1 "k8s.io/api/core/v1"
  apierrors "k8s.io/apimachinery/pkg/api/errors"
  "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
  "k8s.io/apimachinery/pkg/runtime"
  "k8s.io/apimachinery/pkg/types"
  ctrl "sigs.k8s.io/controller-runtime"
  "sigs.k8s.io/controller-runtime/pkg/client"

  marketv1 "github.com/obsidian-bazaar/market-controller/api/v1"
)

type BidReconciler struct {
  client.Client
  Scheme *runtime.Scheme
}

func (r *BidReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
  log := ctrl.LoggerFrom(ctx)

  bid := &unstructured.Unstructured{}
  bid.SetGroupVersionKind(marketv1.BidGVK)

  if err := r.Get(ctx, types.NamespacedName{Name: req.Name, Namespace: req.Namespace}, bid); err != nil {
    return ctrl.Result{}, client.IgnoreNotFound(err)
  }

  serviceName, _, _ := unstructured.NestedString(bid.Object, "spec", "serviceName")
  amount, _, _ := unstructured.NestedInt64(bid.Object, "spec", "amount")

  if serviceName == "" {
    return r.setBidStatus(ctx, bid, false, "missing serviceName")
  }

  if amount <= 0 {
    return r.setBidStatus(ctx, bid, false, "invalid bid amount")
  }

  budget := &unstructured.Unstructured{}
  budget.SetGroupVersionKind(marketv1.BudgetGVK)

  if err := r.Get(ctx, types.NamespacedName{Name: serviceName, Namespace: req.Namespace}, budget); err != nil {
    return r.setBidStatus(ctx, bid, false, "budget not found")
  }

  available, _, _ := unstructured.NestedInt64(budget.Object, "status", "availableTokens")
  maxBid, _, _ := unstructured.NestedInt64(budget.Object, "spec", "maxBid")

  if maxBid > 0 && amount > maxBid {
    return r.setBidStatus(ctx, bid, false, "bid exceeds maxBid")
  }

  if amount > available {
    return r.setBidStatus(ctx, bid, false, "insufficient tokens")
  }

  if err := r.writeAllocation(ctx, req.Namespace, serviceName, amount); err != nil {
    return ctrl.Result{}, err
  }

  remaining := available - amount
  if remaining < 0 {
    remaining = 0
  }

  if err := unstructured.SetNestedField(budget.Object, remaining, "status", "availableTokens"); err != nil {
    return ctrl.Result{}, err
  }
  if err := r.Status().Update(ctx, budget); err != nil {
    log.Error(err, "unable to update budget")
    return ctrl.Result{}, err
  }

  return r.setBidStatus(ctx, bid, true, "accepted")
}

func (r *BidReconciler) writeAllocation(ctx context.Context, namespace, service string, amount int64) error {
  cmName := "market-allocations"
  cm := &corev1.ConfigMap{}
  err := r.Get(ctx, types.NamespacedName{Name: cmName, Namespace: namespace}, cm)
  if err != nil {
    if !apierrors.IsNotFound(err) {
      return err
    }
    cm = &corev1.ConfigMap{}
    cm.Name = cmName
    cm.Namespace = namespace
    cm.Data = map[string]string{}
  }

  if cm.Data == nil {
    cm.Data = map[string]string{}
  }

  cm.Data[service] = fmt.Sprintf("%d", amount)

  if cm.ResourceVersion == "" {
    return r.Create(ctx, cm)
  }
  return r.Update(ctx, cm)
}

func (r *BidReconciler) setBidStatus(ctx context.Context, bid *unstructured.Unstructured, accepted bool, reason string) (ctrl.Result, error) {
  if err := unstructured.SetNestedField(bid.Object, accepted, "status", "accepted"); err != nil {
    return ctrl.Result{}, err
  }
  if err := unstructured.SetNestedField(bid.Object, reason, "status", "reason"); err != nil {
    return ctrl.Result{}, err
  }

  if err := r.Status().Update(ctx, bid); err != nil {
    return ctrl.Result{}, err
  }
  return ctrl.Result{}, nil
}

func (r *BidReconciler) SetupWithManager(mgr ctrl.Manager) error {
  u := &unstructured.Unstructured{}
  u.SetGroupVersionKind(marketv1.BidGVK)
  return ctrl.NewControllerManagedBy(mgr).
    For(u).
    Complete(r)
}
