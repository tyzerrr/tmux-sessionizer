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
tmux-sessionizer runs [tmux](https://github.com/tmux/tmux) and [fzf](https://github.com/junegunn/fzf), so install both first.

### Nix (recommended)
Install it into your profile:
```bash
nix profile install github:tyzerrr/tmux-sessionizer
```
Or try it without installing:
```bash
nix run github:tyzerrr/tmux-sessionizer
```
To use it from your own flake (e.g. home-manager), add it as an input:
```nix
inputs.tmux-sessionizer.url = "github:tyzerrr/tmux-sessionizer";
# then use inputs.tmux-sessionizer.packages.${system}.default
```

### Homebrew (deprecated)
> [!WARNING]
> The Homebrew formula is deprecated and will be disabled on **2026-12-31**. Please migrate to Nix.

```bash
brew install tyzerrr/tap/tmux-sessionizer
```
To migrate, run `brew uninstall tmux-sessionizer` and then install it with Nix as shown above.

### Build from source
```bash
go install github.com/tyzerrr/tmux-sessionizer@master
```
Or clone and build it yourself:
```bash
git clone https://github.com/tyzerrr/tmux-sessionizer.git
cd tmux-sessionizer
go build -o tmux-sessionizer .
```

## Development
The flake provides a devShell with the pinned go, golangci-lint, fzf and tmux.
```bash
nix develop        # or `direnv allow` to load it automatically on cd
./ci.sh            # lint, test and format
```

## Contribution
Any type of contribution is welcome.
