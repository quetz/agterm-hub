---
worth: later
where: app/setup/setup.go:Remove
added: 2026-12-31
---
# setup remove plans again after the user said yes

`agterm-hub setup remove` shows the plan of `Removal`, asks, and then calls `Remove`, which makes a new plan and carries
that one out. When Claude Code does not answer for one account at only one of the two moments, the removal does more or
less than what was shown.

A fix would hand the plan that was shown to `Apply`, as setup itself does.
