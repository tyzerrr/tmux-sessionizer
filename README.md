## tmux-sessionizer
tmux-sessionizer manages your tmux-sessions.

Once you hit **tmux-sessionizer**, search directory(project) from fzf, you can start new project with new tmux session!

You can manage tmux sessions on a per-project basis!

For more details, see the demo.

And this project is inspired https://github.com/theprimeagen/tmux-sessionizer.

Thank you, ThePrimeagen.

## Usage
**tmux-sessionizer** provides four commands.
1. **tmux-sessionizer**

```bash
tmux-sessionizer
```
Launches the interactive session manager.

This command reads directories specified in the `.tmux-sessionizer` config file, displays them using fzf, and allows you to select one.
Once selected, tmux-sessionizer will either attach to the existing tmux session for that project or create a new one.

2. **tmux-sessionizer list**
```bash
tmux-sessionizer list
```
Displays the list of existing tmux sessions and when you hit enter attaches the target session.

3. **tmux-sessionizer delete**
```bash
tmux-sessionizer delete
```
Displays the list of existing tmux sessions using fzf and lets you delete them.

Selection is multi-select (`-m`): use `Tab` to mark multiple sessions, then hit enter to delete all of the selected sessions at once.

4. **tmux-sessionizer rename**
```bash
tmux-sessionizer rename
```
Displays the list of existing tmux sessions using fzf and lets you rename the selected one.

After selecting a session, type the new name at the `New session name:` prompt and hit enter.
The new name must not be empty and must not contain `:` or `.`, because tmux uses them as target separators.

The renamed session stays tied to its project, so selecting that project again with `tmux-sessionizer` attaches to the renamed session.

## Demo

https://github.com/user-attachments/assets/be1d2732-38ee-41c7-9393-ecc6c0211048

## Configuration (What You Must Do)
Create a **`.tmux-sessionizer`** config file in your home directory before running the tool.
The file must start with the `default=` prefix:
```text
default=~/personal, ~/projects # comma separated, both absolute/relative are acceptable.
```

Each path listed after `default=` is a **registered root directory**.
tmux-sessionizer lists the **immediate child directories** of those roots and shows them in fzf.
It does not search recursively beyond one level.

To add another root, edit `~/.tmux-sessionizer` and append it to the comma-separated list.

## Installation
You can install with homebrew.
```bash
brew install TlexCypher/tap/tmux-sessionizer
```
Also then, you can build from source.
```bash
go install github.com/TlexCypher/my-tmux-sessionizer@latest
```

## Contribution
Any type of contribution is welcome.
