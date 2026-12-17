# Gno.land Integration

Consumer realms import the guard and call it before privileged actions:

```go
package myrealm

import (
	"std"

	veritygate "gno.land/r/g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc/veritygate"
)

func Withdraw(maxAge uint64) {
	subject := std.Address("g1halr92yfntg9wqkn78yzlh250xhsaynfq2tntc")
	veritygate.Enforce(subject, maxAge) // panics unless the subject is cleared
	std.Emit("Withdraw", "subject", string(subject))
}
```

`Enforce` is fail-closed: an unknown subject, a stale verdict, or a
high-risk/honeypot verdict makes it panic. Use `CheckSubject` when you need
the `(allowed, reason)` pair instead of a panic.
