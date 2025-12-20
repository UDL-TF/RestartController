# Restart Controller Helm Chart

A Kubernetes controller that automatically restarts pods based on a cron schedule.

## Prerequisites

- Kubernetes 1.19+
- Helm 3.0+

## Installation

### Install from OCI Registry

```bash
# Install from GitHub Container Registry
helm install restart-controller oci://ghcr.io/udl-tf/charts/restart-controller --version 1.0.0

# Install with custom namespace
helm install restart-controller oci://ghcr.io/udl-tf/charts/restart-controller \
  --version 1.0.0 \
  --namespace restart-controller \
  --create-namespace

# Install with custom values
helm install restart-controller oci://ghcr.io/udl-tf/charts/restart-controller \
  --version 1.0.0 \
  --set controller.podSelector="app=myapp" \
  --set controller.cronExpression="0 3 * * *"
```

### Install from local chart

```bash
# Install with default values
helm install restart-controller ./helm

# Install with custom namespace
helm install restart-controller ./helm --namespace restart-controller --create-namespace

# Install with custom values
helm install restart-controller ./helm \
  --set controller.podSelector="app=myapp" \
  --set controller.cronExpression="0 3 * * *"
```

### Install with custom values file

Create a `custom-values.yaml` file:

```yaml
controller:
  podSelector: 'app=myapp,environment=prod'
  cronExpression: '0 3 * * *' # Daily at 3 AM
  namespace: 'production'

resources:
  limits:
    cpu: 200m
    memory: 256Mi
  requests:
    cpu: 50m
    memory: 128Mi
```

Install with custom values:

```bash
helm install restart-controller ./helm -f custom-values.yaml
```

## Configuration

The following table lists the configurable parameters and their default values.

| Parameter                   | Description                              | Default                             |
| --------------------------- | ---------------------------------------- | ----------------------------------- |
| `replicaCount`              | Number of controller replicas            | `1`                                 |
| `image.repository`          | Container image repository               | `ghcr.io/udl-tf/restart-controller` |
| `image.pullPolicy`          | Image pull policy                        | `IfNotPresent`                      |
| `image.tag`                 | Image tag (defaults to chart appVersion) | `""`                                |
| `controller.podSelector`    | Label selector for pods to restart       | `"restart=tf2"`                     |
| `controller.cronExpression` | Cron schedule for restarts               | `"0 4 * * *"`                       |
| `controller.namespace`      | Namespace to watch (empty = current)     | `""`                                |
| `serviceAccount.create`     | Create service account                   | `true`                              |
| `serviceAccount.name`       | Service account name                     | `""`                                |
| `rbac.create`               | Create RBAC resources                    | `true`                              |
| `resources.limits.cpu`      | CPU limit                                | `100m`                              |
| `resources.limits.memory`   | Memory limit                             | `128Mi`                             |
| `resources.requests.cpu`    | CPU request                              | `10m`                               |
| `resources.requests.memory` | Memory request                           | `64Mi`                              |

## Cron Expression Examples

- `"0 4 * * *"` - Every day at 4:00 AM
- `"0 3 * * 1"` - Every Monday at 3:00 AM
- `"0 */6 * * *"` - Every 6 hours
- `"30 2 * * 0"` - Every Sunday at 2:30 AM
- `"0 0 1 * *"` - First day of every month at midnight

## Pod Selector Examples

- `"restart=tf2"` - Single label
- `"app=myapp,environment=prod"` - Multiple labels

## Upgrading

```bash
# Upgrade with new values
helm upgrade restart-controller ./helm \
  --set controller.cronExpression="0 5 * * *"

# Upgrade with values file
helm upgrade restart-controller ./helm -f custom-values.yaml
```

## Uninstalling

```bash
helm uninstall restart-controller
```

## Testing

To test the chart rendering without installing:

```bash
# Dry run
helm install restart-controller ./helm --dry-run --debug

# Template rendering
helm template restart-controller ./helm

# Template with custom values
helm template restart-controller ./helm -f custom-values.yaml
```

## RBAC Permissions

The controller requires the following permissions in the target namespace:

- `get`, `list`, `watch`, `delete` on `pods`
- `get` on `pods/status`
- `get`, `list`, `patch` on `deployments`, `statefulsets`, `daemonsets`, `replicasets` (apps API group)

These are automatically created when `rbac.create=true`.

## Security

The controller runs with the following security settings:

- Non-root user (UID 65534)
- Read-only root filesystem
- No privilege escalation
- All capabilities dropped
- Seccomp profile: RuntimeDefault

## Support

For issues and questions, please visit: https://github.com/UDL-TF/RestartController
