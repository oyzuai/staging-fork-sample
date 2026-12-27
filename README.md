# staging-fork-sample

A public sample for trying oyzu's handling of pull requests from forks.
It has two Go modules, `greeter` and `calc`, each a small command with
tests. `oyzu build` builds both, and `oyzu run calc:test` (likewise `lint`,
`format-check`, and the same for `greeter`) checks them.

A pull request from a fork doesn't build on its own. It waits until a
member of the project approves that exact commit. Then it builds on a
hosted, sandboxed machine, without secrets. A new commit waits again.
Pull requests from branches of this repository build right away.

The lock uses the Go plugin 0.1.4. That needs a development build of oyzu
newer than 0.4.0, so released oyzu 0.4.0 can't use this lock.
greeter also says goodbye when asked.
Run greeter with: go run ./greeter NAME
calc takes numbers with a plus or minus sign.
