# filtR

filtR is a simple vibecoded interactive encoding tool to build encoded payloads (and hopefully bypass filters).

## Build and setup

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

## Usage

### Without keybinding

```bash
filtR
```

### With keybinding

Just press CTRL+F

# Integrations

## Hyprland & Rofi

To use filtR as a quick menu in Hyprland, add the following to your `hyprland.conf`:

```wayland
# Interactive TUI version (opens in a terminal)
bind = $mainMod CTRL, F, exec, kitty --class filtr-tui -e /usr/local/bin/filtR

# Rofi quick-menu version (modal)
bind = $mainMod SHIFT, F, exec, /home/b3liott/Documents/DevSpace/filtR/scripts/filt>

# Window Rules (to make the TUI version float and center)
windowrulev2 = float, class:(filtr-tui)
windowrulev2 = center, class:(filtr-tui)
windowrulev2 = size 1000 600, class:(filtr-tui)
windowrulev2 = stayfocused, class:(filtr-tui)
```

Ensure you have `rofi` (or `rofi-wayland`), `wl-copy`, and `notify-send` installed for the best experience.

