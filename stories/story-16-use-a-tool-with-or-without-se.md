---
kind: story
id: Story 16
title: "use a tool with or without SE"
traces: [Modularity]
---

# Story 16: use a tool with or without SE

**Want**

As a developer, I want to use one of SE's tools on a project that SE does not manage. I also want to use the same tool inside SE. The goal is that a good tool is not locked into SE and I learn it only once.

| You do | SE does |
|---|---|
| The colleague who develops SE gives you the flow cockpit as one file | Nothing; the file is the whole tool: its page, its commands, its help, its agent roles and its setup |
| Open the file in a browser for a side project that SE does not manage | The page asks for a token and the repository, reads the project's issues and shows the queues |
| Run the same file with Node | Prints the tool's commands and their help, from the same file, with nothing to install |
| Set the tool up for Claude | Shows the steps, writes the runner workflow, and names each part that is still missing |
| Give an agent its role | Prints the worker's instructions: the tool's own, then what the project adds |
| Set the project's settings | Lists each setting with its value and where the value comes from |
| In an SE project, add the tool to the dependencies | SE starts the tool with the hub. Its commands appear in the shell, in the session and as the agent's tools, generated from the file |

## Usage

### The colleague who develops SE gives you the flow cockpit as one file
Back from the release (Story 9), the colleague mentions that some of SE's tools run on their own or inside SE. The
flow cockpit, for example, runs the work of any project that keeps its work in GitHub issues, also one that SE does
not manage. They send you `flow.html`. No other file travels with it (F65.a).

### Open the file in a browser for a side project that SE does not manage
```page
flow: open the file, give a token and the repository of the side project
# expect: the queues of the side project's issues; nothing of SE is needed
```

### Run the same file with Node
```shell
node flow.html help
# expect: the tool's commands, each with its help, from the manifest in the file
node flow.html waiting
# expect: the cards that wait for you, the same list as the page
```
Node runs the file as it is: the HTML part is a comment to Node. The script part is a comment to the browser
(F65.c). The tool's help, its commands and its agent tools all come from one manifest in the file (F65.d).

### Set the tool up for Claude
```shell
node flow.html setup claude
# expect: the steps: the API sign-in, the secret in GitHub Actions, the token's rights, the labels
# expect: writes the runner workflow into .github/workflows/, pinned to the file's version
node flow.html setup check
# expect: names each part that is missing, such as the secret ANTHROPIC_API_KEY
```

### Give an agent its role
```shell
node flow.html agent worker
# expect: the worker's instructions: how to claim a card, fill the template and hand it in; then the project's additions
```
The roles belong to the tool, so every project that uses the file gets them. A project adds to a role; a part marked
fixed, such as "only a person blesses", it cannot change (F67.c).

### Set the project's settings
```shell
node flow.html config
# expect: each setting with its value and its source: the file's default, the project's file, or a local value
node flow.html config set references "serves in ch6/i2/trace65.json facets"
# expect: the reference check now takes the project's query; a card that serves an unknown id is refused
```
The tool reads its own section, `components.flow`, of the project's YAML file, or a whole file of its own (F67.a).

### In an SE project, add the tool to the dependencies
```session
add the flow cockpit to this project's dependencies
# expect: se.yaml names the tool with its version and hash; the hub starts it with the others
show me what waits for me
# expect: the agent answers with the flow tool's agent tool; the same command is `se tool flow waiting` in the shell
```
SE has no built-in modules: a tool file is a module like any other, taken in by one wrapper that reads its manifest
(F66).
