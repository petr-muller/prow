---
title: "cherrypicker"
weight: 10
description: >
  
---

Cherrypicker is an external prow plugin that can also run as a standalone bot.
It automates cherry-picking merged PRs into different branches. Cherrypicks are
triggered from either comments or labels in GitHub PRs that need to be cherrypicked.

For comments:

```
/cherrypick release-1.10
```

The above comment will result in opening a new PR against the `release-1.10` branch
once the PR where the comment was made gets merged or is already merged.

To use label, you need to apply labels that contain the name of the branch in the form:

```
cherrypick/XXX
```

where XXX is the name of the branch.

## GitHub authentication

With a personal access token (PAT), cherrypicker automatically creates the bot's
fork, pushes cherry-pick branches to it, and opens PRs against the source
repository. The required token scopes are `read:org` and `repo`. If GitHub
forbids forking, cherrypicker pushes to the source repository.

With GitHub App authentication, cherrypicker pushes directly to the source
repository. Install the App on the source organization with access to that
repository and grant it these permissions.

| Scope | Permission | Access |
| --- | --- | --- |
| Repository | Contents | Read and write |
| Repository | Pull requests | Read and write |
| Repository | Issues | Read and write |
| Repository | Metadata | Read-only |
| Organization | Members | Read-only |

Branches pushed to the source repository use the `prow/cherry-pick-*` namespace
so branch protection rules, branchcleaner, and operators can distinguish
automation branches.
