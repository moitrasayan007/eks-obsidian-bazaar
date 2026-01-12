# Operator Installation (Gatekeeper, KEDA, LitmusChaos)

These are minimal install steps for the three operators Obsidian Bazaar expects. Use versions that match your cluster policies.

## Gatekeeper (OPA)
```bash
kubectl apply -f https://raw.githubusercontent.com/open-policy-agent/gatekeeper/v3.14.0/deploy/gatekeeper.yaml
kubectl rollout status -n gatekeeper-system deployment/gatekeeper-controller-manager
```

## KEDA
```bash
kubectl apply -f https://github.com/kedacore/keda/releases/download/v2.12.1/keda-2.12.1.yaml
kubectl rollout status -n keda deployment/keda-operator
```

## LitmusChaos
```bash
kubectl apply -f https://litmuschaos.github.io/litmus/litmus-operator-v3.0.0.yaml
kubectl rollout status -n litmus deployment/litmus-operator
```

## Verify
```bash
kubectl get pods -n gatekeeper-system
kubectl get pods -n keda
kubectl get pods -n litmus
```
