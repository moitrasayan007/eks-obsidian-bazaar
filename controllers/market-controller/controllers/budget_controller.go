package controllers

import (
  "context"

  "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
  "k8s.io/apimachinery/pkg/runtime"
  "k8s.io/apimachinery/pkg/types"
  ctrl "sigs.k8s.io/controller-runtime"
  "sigs.k8s.io/controller-runtime/pkg/client"

  marketv1 "github.com/obsidian-bazaar/market-controller/api/v1"
)

type BudgetReconciler struct {
  client.Client
  Scheme *runtime.Scheme
}

func (r *BudgetReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
  log := ctrl.LoggerFrom(ctx)

  budget := &unstructured.Unstructured{}
  budget.SetGroupVersionKind(marketv1.BudgetGVK)

  if err := r.Get(ctx, types.NamespacedName{Name: req.Name, Namespace: req.Namespace}, budget); err != nil {
    return ctrl.Result{}, client.IgnoreNotFound(err)
  }

  tokens, _, _ := unstructured.NestedInt64(budget.Object, "spec", "tokens")
  if tokens < 0 {
    tokens = 0
  }

  available, found, _ := unstructured.NestedInt64(budget.Object, "status", "availableTokens")
  if !found || available == 0 {
    if err := unstructured.SetNestedField(budget.Object, tokens, "status", "availableTokens"); err != nil {
      return ctrl.Result{}, err
    }
    if err := r.Status().Update(ctx, budget); err != nil {
      log.Error(err, "unable to update budget status")
      return ctrl.Result{}, err
    }
    log.Info("initialized budget tokens", "budget", req.NamespacedName, "tokens", tokens)
  }

  return ctrl.Result{}, nil
}

func (r *BudgetReconciler) SetupWithManager(mgr ctrl.Manager) error {
  u := &unstructured.Unstructured{}
  u.SetGroupVersionKind(marketv1.BudgetGVK)
  return ctrl.NewControllerManagedBy(mgr).
    For(u).
    Complete(r)
}
