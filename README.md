# Huram ABI GitHub device authentication

This is a minimal, dependency-free GitHub OAuth device-flow client for the
Huram ABI application. It is intentionally separate from Smoke's `ghxd`
implementation so the Actions bootstrap path remains available while `ghxd` is
diagnosed.

The device flow uses the application's client ID and does not use a client
secret. Refresh responses may rotate both tokens; callers must persist the
returned access and refresh tokens together.

Commands:

```text
huram-device-auth device  <client-id>
huram-device-auth refresh <client-id> <refresh-token>
```

The device command displays the authorization URL/code on stderr, polls internally in Go, and writes the final JSON response to stdout. OAuth errors include GitHub's error
classification and description. No repository, organization, or business data
is embedded in this module.
