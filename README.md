# keygoblin

A tiny terminal goblin that finds your Vim keys.

Say what you want to do in Neovim. `keygoblin` listens, translates the intent into Vim/Neovim keys, shows the answer briefly, then gets out of the way. It is built for learning: common commands resolve locally, advanced or unknown requests can fall back to AI, and the helper tracks the concepts you use over time.

## What It Does

- Opens as a small tmux popup.
- Accepts voice input or typed queries.
- Normalizes common Vim speech mistakes, like `young` -> `yank`.
- Looks up built-in Vim/Neovim commands from a local JSON command library.
- Uses AI fallback when local lookup is not enough and `OPENAI_API_KEY` is set.
- Shows the result for a few seconds, then auto-closes unless pinned.
- Stores the last result so you can ask for `repeat`.

`keygoblin` does not execute editor commands in V1. It only tells you which keys to press.

## Requirements

Required:

- macOS
- Go 1.24 or newer
- tmux

Required for voice mode:

- ffmpeg
- whisper.cpp, specifically the `whisper-cli` command
- Whisper `small.en` model
- Microphone permission for your terminal app

Optional:

- OpenAI API key for AI fallback

Install the runtime tools with Homebrew:

```sh
brew install tmux ffmpeg whisper-cpp
```

Check the installed commands:

```sh
go version
tmux -V
ffmpeg -version
which whisper-cli
```

## Build

```sh
git clone https://github.com/emma-r-slight/keygoblin.git
cd keygoblin
go mod tidy
go build -o bin/keygoblin ./cmd/keygoblin
```

Run directly:

```sh
./bin/keygoblin
```

Run a non-interactive lookup:

```sh
./bin/keygoblin --query "delete this line"
```

Install the binary somewhere tmux can find it:

```sh
mkdir -p ~/.local/bin
go build -o ~/.local/bin/keygoblin ./cmd/keygoblin
```

## Controls

Inside the widget:

- `Space` or `r`: listen using configured voice commands.
- `/` or `t`: type a text query.
- `a`: repeat the last command.
- `p`: pin or unpin the widget.
- `q`, `Esc`, or `Ctrl-c`: close.

Default behavior:

- Unpinned results show for `display_timeout_ms`, then the popup closes.
- Pinned results stay open and return to `Ready` for more questions.

## Config And State

First run creates defaults in:

```text
~/.config/keygoblin/
```

Runtime state is stored in:

```text
~/.local/share/keygoblin/
```

Important files:

```text
~/.config/keygoblin/config.toml
~/.config/keygoblin/nvim_commands.json
~/.config/keygoblin/agent_instructions.md
~/.config/keygoblin/learning_model.json
~/.local/share/keygoblin/user_profile.json
~/.local/share/keygoblin/command_history.jsonl
~/.local/share/keygoblin/last_result.json
```

Current useful config:

```toml
display_timeout_ms = 7000
auto_close_after_result = true
record_command = ""
transcribe_command = ""
ai_enabled = true
openai_model = "gpt-4.1-mini"
openai_base_url = "https://api.openai.com/v1/chat/completions"
```

Voice is disabled until `record_command` and `transcribe_command` are set. `{audio}` is replaced with a temporary WAV file path.

## Voice Setup

Download the `small.en` model:

```sh
mkdir -p ~/.local/share/keygoblin/models
curl -L --fail \
  -o ~/.local/share/keygoblin/models/ggml-small.en.bin \
  https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.en.bin
```

Check that macOS exposes your microphone:

```sh
ffmpeg -f avfoundation -list_devices true -i ""
```

Expected output should include:

```text
AVFoundation audio devices:
[0] MacBook Pro Microphone
```

If the microphone index is not `0`, update `record_command` in `~/.config/keygoblin/config.toml`.

Test recording:

```sh
ffmpeg -y -f avfoundation -i ':0' -t 3 -ar 16000 -ac 1 /tmp/keygoblin-mic-test.wav
```

Test transcription:

```sh
whisper-cli -ng \
  -m ~/.local/share/keygoblin/models/ggml-small.en.bin \
  -f /tmp/keygoblin-mic-test.wav \
  -nt -np
```

The `-ng` flag disables GPU use. It is currently the safest default on the tested M1 setup.

Then add the working commands to `~/.config/keygoblin/config.toml`:

```toml
record_command = "ffmpeg -y -f avfoundation -i ':0' -t 5 -ar 16000 -ac 1 {audio}"
transcribe_command = "whisper-cli -ng -m ~/.local/share/keygoblin/models/ggml-small.en.bin -f {audio} -nt -np"
```

## Microphone Permissions On macOS

If `ffmpeg` shows no audio devices, grant microphone access to the app that owns your terminal session:

```text
System Settings -> Privacy & Security -> Microphone
```

Enable the relevant app:

- Terminal
- iTerm
- Warp
- VS Code
- Cursor
- the host app running your coding agent, if applicable

If macOS does not prompt, reset microphone permissions:

```sh
tccutil reset Microphone
```

Then quit and reopen the terminal app and rerun:

```sh
ffmpeg -f avfoundation -list_devices true -i ""
```

## AI Fallback

Local command lookup works without an API key.

For AI fallback, set `OPENAI_API_KEY` in the environment. Do not put the API key in `~/.config/keygoblin/config.toml`.

Set it for the current shell:

```sh
export OPENAI_API_KEY="your-api-key-here"
```

Add that export to your shell profile if you want it available every session:

```sh
echo 'export OPENAI_API_KEY="your-api-key-here"' >> ~/.zshrc
source ~/.zshrc
```

Verify the variable is visible:

```sh
echo "$OPENAI_API_KEY"
```

AI fallback also needs this in `~/.config/keygoblin/config.toml`:

```toml
ai_enabled = true
openai_model = "gpt-4.1-mini"
openai_base_url = "https://api.openai.com/v1/chat/completions"
```

When no local command matches and no API key is set, `keygoblin` returns a clear fallback-not-configured message.

## tmux Setup

Your current tmux prefix is `Ctrl-a`.

Add this to `~/.tmux.conf`:

```tmux
bind-key G display-popup -E -h 60% -w 50% -x C -y C "$HOME/.local/bin/keygoblin"
```

Reload tmux:

```sh
tmux source-file ~/.tmux.conf
```

Open the widget:

```text
Ctrl-a then G
```

## Neovim Setup

Optional Neovim keymap:

```lua
vim.keymap.set({ "n", "i", "v" }, "<leader>?", function()
  vim.fn.system('tmux display-popup -E -h 60% -w 50% -x C -y C "$HOME/.local/bin/keygoblin"')
end, { desc = "Open keygoblin" })
```

This still uses tmux for the popup, so the popup takes focus while open.

## Examples

Typed or spoken queries:

```text
delete this line
young this line
paste below
change inside quotes
save file
delete everything
repeat
```

Example outputs:

```text
Normal mode
Delete current line
dd
```

```text
Normal mode
Change inside quotes
ci"
```

For destructive ambiguity:

```text
Delete what: current line, word, selection, to end, or whole file?
```

## Troubleshooting

If voice mode prints backend logs, they are from `whisper-cli`. The transcript should still be the last useful line. If logs leak into the UI, redirect stderr in `transcribe_command`.

If the popup opens but voice fails, test recording and transcription separately with the commands in the Voice Setup section.

If the popup blocks your terminal, that is normal tmux popup behavior. Keep the default auto-close enabled or press `p` only when you want a longer learning session.

If `OpenAI` fallback fails, confirm:

```sh
echo "$OPENAI_API_KEY"
```

and verify `ai_enabled = true` in config.

## Development

Run tests:

```sh
go test ./...
```

Build:

```sh
go build -o bin/keygoblin ./cmd/keygoblin
```

Core packages:

- `internal/resolver`: local command lookup, normalization, AI fallback.
- `internal/ui`: Bubble Tea TUI.
- `internal/transcribe`: external recorder/transcriber hooks.
- `internal/state`: last result, history, and learning profile.
