---
name: github
description: Work with repositories, issues, pull requests and Actions on the user's GitHub account through the GitHub plugin.
---

Use the `github_` tools for repositories, issues, pull requests, users and
Actions, and `github_list_runners` for self-hosted runners. Call whatever full
tool name appears in your current tool list.

## When a repository cannot be read

An account signed in with GitHub reaches only the repositories the user chose for
the app. An empty result, or a repository that seems not to exist, usually means
it has not been chosen yet. Before anything else, tell the user to choose the
repositories on GitHub, using the link on the connected account in the plugin's
page. Try again after they say it is done. Do not conclude that the repository
does not exist, and do not ask for a token.

## Organization runners

A classic personal access token cannot list an organization's self-hosted
runners. If the user wants them, suggest signing in with GitHub instead.

## 中文

仓库、议题、合并请求、用户和 Actions 用 `github_` 开头的工具，自托管执行器用
`github_list_runners`。调用时以当前工具列表显示的全名为准。

用授权登录连接的账号，只能访问用户为应用选中的仓库。结果为空，或仓库像是不存在，
通常是还没选。先提醒用户到 GitHub 上选好仓库（插件页已连接账号处有入口），等对方说
选好了再试。不要据此断定仓库不存在，也不要索要令牌。

经典令牌看不到组织的自托管执行器；用户需要时，建议改用授权登录。
