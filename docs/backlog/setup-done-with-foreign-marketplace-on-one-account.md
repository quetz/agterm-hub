---
worth: later
where: app/hub/setup.go:planned
added: 2026-12-31
---
# setup on the page finishes although one of two accounts has no plugin

With two Claude accounts, one of them can have a plugin marketplace of somebody else that is also named `agterm-hub`.
Setup leaves that account alone. The page lists it among what was left, not among what is missing, and `Done` is content
with the one account that got the plugin. When the other one is the account of the supervisor, that starts without hooks.

With one account setup refuses to finish, as it should. It takes a foreign marketplace of the same name, so it is rare.
Found by reading the code, not tried.

A fix would show such an account as a missing step and have `Done` look at each account of the settings.
