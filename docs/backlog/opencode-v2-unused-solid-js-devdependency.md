---
worth: later
where: plugins/opencode/v2/package.json
added: 2026-11-25
---
# opencode v2 plugin carries an unused solid-js devDependency

No plugin file imports solid-js, and the `@opencode/*` imports in `tui.ts` and the tests are type-only.
solid-js reaches `tsc` only through `@opencode/plugin`'s own declarations (`dist/tui/context.d.ts`
imports `Store` from `solid-js/store`, `dist/tui/solid.d.ts` imports `JSX`), which `skipLibCheck: true`
skips. A copy with `node_modules/solid-js` deleted typechecks with exit 0, and `node --test` never loads
it. Since solid-js 2.0 (PR #462) those two imports no longer resolve even with it installed.

The cost is the dependabot PR on every solid-js release. Fix: drop `solid-js` from `devDependencies`,
regenerate `package-lock.json`, then run `npm ci --ignore-scripts`, `npm run typecheck` and `npm test`.
Keep it on `^1.9` instead only if `tui.ts` starts using `ctx.storage` and wants real `Store` types.
Added in ea00f92 (#370) with no stated reason; #380 describes it as used for typecheck and tests.
Surfaced reviewing PR #462.
