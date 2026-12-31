---
worth: yes
where: app/setup/setup.go:Done
added: 2026-12-31
---
# a setup broken off in the terminal counts as done

`Done` goes by the config folders in `setup.json`, and setup writes that file first, so that a removal knows what to take
back. When `agterm-hub setup` is broken off after that step, or the plugin fails to install, the folders are noted and
the plugin is not there. `store.MarkSetup`, which guards against this, is set only by the setup on the page.

The page then skips setup and starts a supervisor without hooks, so nothing reaches it. `doctor` does see the missing
plugin. Found by reading the code, not tried.

A fix would keep apart in `setup.json` what setup may have touched and what it finished, with a test for a setup that
stops after its first step. The setup in the terminal cannot set the mark, since only the server writes the record.
