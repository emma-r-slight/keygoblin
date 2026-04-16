-- Keygoblin popup. Add to your Neovim config after building the binary.
vim.keymap.set({ "n", "i", "v" }, "<leader>?", function()
  vim.fn.system('tmux display-popup -E -h 60% -w 50% -x C -y C "/Users/emma/Projects/codex/keygoblin/bin/keygoblin"')
end, { desc = "Open Keygoblin" })

