[![Kubewarden Policy Repository](https://github.com/kubewarden/community/blob/main/badges/kubewarden-policies.svg)](https://github.com/kubewarden/community/blob/main/REPOSITORIES.md#policy-scope)
[![Stable](https://img.shields.io/badge/status-stable-brightgreen?style=for-the-badge)](https://github.com/kubewarden/community/blob/main/REPOSITORIES.md#stable)

Kubewarden policy that rejects Ingress resources containing forbidden annotations.

# Behavior

This policy validates Kubernetes `Ingress` resources.

- If any annotation key on the Ingress is in the `denied_annotations` list, the policy rejects the resource.
- If no annotation matches the denied list, the policy accepts the resource.

# Settings

This policy exposes a single setting:

- `denied_annotations`: `[]string`
  - Default: `[]` (empty — all annotations allowed)
  - A list of annotation keys that are not allowed on Ingress resources.

Example configuration:

```json
{
  "denied_annotations": [
    "nginx.ingress.kubernetes.io/affinity",
    "nginx.ingress.kubernetes.io/session-cookie-name"
  ]
}
```

To allow all annotations (no restrictions):

```json
{
  "denied_annotations": []
}
```

# Example

The following Ingress is **rejected** because it contains the forbidden annotation `nginx.ingress.kubernetes.io/affinity`:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: app
  annotations:
    nginx.ingress.kubernetes.io/affinity: "cookie"
spec:
  rules:
    - host: app.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: app-service
                port:
                  number: 80
```

The following Ingress is **accepted** because it does not contain any forbidden annotations:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: app
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: "/"
spec:
  rules:
    - host: app.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: app-service
                port:
                  number: 80
```
