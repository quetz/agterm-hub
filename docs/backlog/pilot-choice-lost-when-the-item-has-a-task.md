---
worth: later
where: app/board/items.go:beginOne
added: 2026-12-31
---
# a review can start without the autopilot choice the user made for it

An item can get a task while its menu is open, from another window for example. "Start a review that asks you" then
gives back the task that is there, and `beginOne` reports that as done. The choice is dropped without a word: with
autopilot on for all, the review goes on by itself, though the user asked for the opposite. "Start a review on
autopilot" and the wheel beside Review have the same gap.

A text the user typed is refused in this case with `errHasTask`. A choice that differs from that of the task could be
refused the same way.
