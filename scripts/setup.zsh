# cmdWiz Zsh Integration

# 通用调用函数
_cmdwiz_call() {
    local mode=$1
    local current_buffer="$BUFFER"
    local current_cursor="$CURSOR"

    # 调用 cmdWiz
    # 这里的 ./cmdWiz 是为了开发测试，实际使用请确保在 PATH 中
    local output=$(cmdWiz suggest --debug --buffer "$current_buffer" --cursor "$current_cursor" --mode "$mode")

    if [ -n "$output" ]; then
        BUFFER="$output"
        CURSOR=${#BUFFER}
    fi
    
    zle reset-prompt
}

# 快速模式 Widget
_cmdwiz_suggest_fast() {
    _cmdwiz_call "fast"
}

# 智能模式 Widget
_cmdwiz_suggest_smart() {
    # 可以在这里打印一个 loading 提示，但 ZLE 中操作 UI 比较麻烦
    # 简单的方式是更改光标形状或在 RPROMPT 显示状态，这里暂略
    echo -n " 🤖 Thinking..."
    zle -R
    _cmdwiz_call "smart"
}

zle -N _cmdwiz_suggest_fast
zle -N _cmdwiz_suggest_smart

# 绑定快捷键
bindkey '^K' _cmdwiz_suggest_fast  # Ctrl+K -> Fast
bindkey '^L' _cmdwiz_suggest_smart # Ctrl+L -> Smart

echo "cmdWiz loaded."
echo "  Ctrl+K: Fast Mode (History)"
echo "  Ctrl+L: Smart Mode (AI)"
