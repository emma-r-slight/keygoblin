# Agent Instructions

Use this file when an AI agent is asked to install, repair, or verify `keygoblin` on a user's machine.

## Project Shape

- Language: Go.
- Main package: `./cmd/keygoblin`.
- Expected installed binary: `~/.local/bin/keygoblin`.
- User config directory: `~/.config/keygoblin`.
- Runtime data directory: `~/.local/share/keygoblin`.
- The widget is normally opened as a tmux popup.

`keygoblin --query <task>` is non-interactive and is the safest smoke test.

## Do Not

- Do not overwrite an existing `~/.tmux.conf`.
- Do not remove user config or state unless the user explicitly asks.
- Do not assume voice mode is configured just because the app builds.
- Do not commit local machine paths such as `/Users/<name>/Projects/...` in README, defaults, or snippets.

## Install Or Repair

From the repo root:

```sh
go test ./...
mkdir -p ~/.local/bin
go build -o ~/.local/bin/keygoblin ./cmd/keygoblin
```

Run once to create default config files:

```sh
~/.local/bin/keygoblin --query "delete this line"
```

Expected smoke-test output includes `dd`.

## Required Runtime Tools

On macOS with Homebrew:

```sh
brew install tmux ffmpeg whisper-cpp
```

Verify:

```sh
go version
tmux -V
ffmpeg -version
which whisper-cli
```

Voice mode also needs a Whisper model:

```sh
mkdir -p ~/.local/share/keygoblin/models
curl -L --fail \
  -o ~/.local/share/keygoblin/models/ggml-small.en.bin \
  https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.en.bin
```

## Voice Config

Default config has voice disabled. To enable it, update `~/.config/keygoblin/config.toml`:

```toml
record_command = "ffmpeg -y -f avfoundation -i ':0' -t 5 -ar 16000 -ac 1 {audio}"
transcribe_command = "whisper-cli -ng -m ~/.local/share/keygoblin/models/ggml-small.en.bin -f {audio} -nt -np"
```

If `ffmpeg` cannot see a microphone, tell the user to grant microphone access to the terminal app in:

```text
System Settings -> Privacy & Security -> Microphone
```

Check devices with:

```sh
ffmpeg -f avfoundation -list_devices true -i ""
```

If the microphone index is not `0`, update the `:0` value in `record_command`.

## AI Fallback Config

Local command lookup works without an API key. Advanced fallback needs `OPENAI_API_KEY` in the user's environment.

Do not write API keys into `~/.config/keygoblin/config.toml` or commit them anywhere in the repo.

For the current shell:

```sh
export OPENAI_API_KEY="your-api-key-here"
```

For future zsh sessions:

```sh
echo 'export OPENAI_API_KEY="your-api-key-here"' >> ~/.zshrc
source ~/.zshrc
```

Verify:

```sh
echo "$OPENAI_API_KEY"
```

Ensure `~/.config/keygoblin/config.toml` contains:

```toml
ai_enabled = true
openai_model = "gpt-4.1-mini"
openai_base_url = "https://api.openai.com/v1/chat/completions"
```

## tmux Setup

Add this binding to `~/.tmux.conf` if it is not already present:

```tmux
bind-key G display-popup -E -h 60% -w 50% -x C -y C "$HOME/.local/bin/keygoblin"
```

Reload tmux:

```sh
tmux source-file ~/.tmux.conf
```

Open the widget with:

```text
prefix then G
```

The user's tmux prefix may not be `Ctrl-b`. Check `~/.tmux.conf` before giving exact key instructions.

## Optional Neovim Mapping

If the user wants a Neovim keymap, add this to their Neovim config:

```lua
vim.keymap.set({ "n", "i", "v" }, "<leader>?", function()
  vim.fn.system('tmux display-popup -E -h 60% -w 50% -x C -y C "$HOME/.local/bin/keygoblin"')
end, { desc = "Open Keygoblin" })
```

## Verification Checklist

Run:

```sh
go test ./...
go build -o ~/.local/bin/keygoblin ./cmd/keygoblin
~/.local/bin/keygoblin --query "delete this line"
tmux -V
tmux source-file ~/.tmux.conf
echo "$OPENAI_API_KEY"
```

Confirm:

- `~/.local/bin/keygoblin` exists and runs.
- `~/.config/keygoblin/config.toml` exists.
- `OPENAI_API_KEY` is present if the user wants AI fallback.
- `~/.tmux.conf` contains the popup binding.
- `tmux source-file ~/.tmux.conf` exits successfully.
- The popup can be opened from an interactive tmux client.

If `tmux attach` or popup launch says `not a terminal`, the command is being run outside a real TTY. Use a real terminal or tmux client.

## GitHub Workflow

Before committing:

```sh
go test ./...
go build -o bin/keygoblin ./cmd/keygoblin
git status --short
```

Keep commits focused. Push to `origin/main` only after tests and build pass.
