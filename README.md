# filtR

filtR is a simple vibecoded interactive encoding tool to build encoded payloads (and hopefully bypass filters).

# Build and setup

To build this project, first get required dependencies:

```bash
go mod tidy
```

Then compile it:

```bash
cd cmd
go build -o filtR
```

And add it to `/usr/local/bin` (or edit your PATH).

To make this tool even more easy-to-use, you can add a keybind in `~/.bashrc`:

```bash
bind -x '"\C-f": "filtR"'
```

Or if you use zsh, in  `~/.zshrc`:

```bash
bindkey -s '^F' 'filtR\n'
```

# Usage

## Without keybinding

```bash
filtR
```

## With keybinding

Just press CTRL+F
