# Ember - an opinionated Git branch manager

## Quick Reference

| Command | Description |
| ---     | ---         |
| `ember branch` | Show all branches |
| `ember branch <name>` | Create a new branch as a child of the current branch |
| `ember issue NN [description]` | Create a new branch refering to a GitHub/Jira/etc issue number |
| `ember cascade` | Rebase all children of this branch. |
| `ember update` | Pull from origin, and cascade changes to all branches |
| `ember tidy` | Remove empty branches from the tree |
| `ember diff` | Diff between local and remote versions of this branch |
| `ember lint [path]` | Apply linters to all changes in this branch |
