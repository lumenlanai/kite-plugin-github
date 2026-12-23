# GitHub for Kite

[简体中文](README.zh-CN.md)

Use GitHub's official MCP tools for repositories, issues, pull requests, users, and Actions from Kite. View self-hosted Actions runners for an organization or repository with `list_runners`.

## Connect a GitHub account

In Kite, install the GitHub plugin and connect your account in one of two ways:

- **Sign in with GitHub** (recommended). Then choose on GitHub which repositories
  the app can access. Until you do, it can only see public ones. Self-hosted deployments
  register their own GitHub App first, and Kite shows the steps.
- **Use a token.** Create a personal access token (classic) with the `repo`,
  `workflow` and `read:org` scopes. It can't list an organization's self-hosted
  runners.

The plugin never receives your token: Kite adds it to each request.

Runner queries require permission to view self-hosted runners in the selected organization or repository. Pass `org` for an organization, or pass `owner` and `repo` for a repository. With no target, the tool looks for runners in organizations visible to the token. Pass the returned `next` value as `cursor` to continue a list.

## Icon

Kite displays the first letter of the plugin name. The 1.0.0 package omits a logo because the project's offline release preparation could not verify GitHub's brand terms for third-party integrations.
