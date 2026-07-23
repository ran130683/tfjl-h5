# Protocol coverage audit

Audit the Cocos H5 bundle against Go gateway router registration.

```bash
env -u GOROOT GOCACHE=/tmp/tfjl-go-cache /usr/local/go/bin/go run ./cmd/auditprotocols
```

The most important section is:

```text
Missing routers for protocols the frontend actively Send()s
```

Those protocols are the highest-risk source of "button clicked but nothing happens" bugs.

Useful options:

```bash
# Print fewer rows.
env -u GOROOT GOCACHE=/tmp/tfjl-go-cache /usr/local/go/bin/go run ./cmd/auditprotocols -top 30

# CI-style failure when any frontend Send() protocol has no AddRouter.
env -u GOROOT GOCACHE=/tmp/tfjl-go-cache /usr/local/go/bin/go run ./cmd/auditprotocols -fail-on-missing

# Audit a specific bundle.
env -u GOROOT GOCACHE=/tmp/tfjl-go-cache /usr/local/go/bin/go run ./cmd/auditprotocols -js static/assets/main/index.68ff6.js
```

The audit intentionally focuses on protocols used as the first argument to `Send(...)`.
Frontend protocol enums also include many server-push messages, so comparing enum coverage alone
would create too many false positives.
