#!/bin/sh
input=$(cat)
cwd=$(echo "$input" | jq -r '.cwd')
folder=$(basename "$cwd")

# Git branch and dirty status (skip optional locks to avoid blocking)
branch=$(git -C "$cwd" -c gc.auto=0 symbolic-ref --short HEAD 2>/dev/null)
dirty=""
if [ -n "$branch" ]; then
  if ! git -C "$cwd" -c gc.auto=0 diff --quiet HEAD 2>/dev/null; then
    dirty=" ✗"
  fi
  git_part=" git:(${branch})${dirty}"
else
  git_part=""
fi

# Model name (short family label)
model_id=$(echo "$input" | jq -r '.model.id // empty')
if [ -n "$model_id" ]; then
  case "$model_id" in
    *opus*)   model_label="opus" ;;
    *sonnet*) model_label="sonnet" ;;
    *haiku*)  model_label="haiku" ;;
    *)        model_label=$(echo "$model_id" | sed 's/claude-[0-9-]*//;s/^[-]//;s/[-].*//' | tr '[:upper:]' '[:lower:]') ;;
  esac
  model_part=$(printf " \033[35m[%s]\033[0m" "$model_label")
else
  model_part=""
fi

# Reasoning effort level (when supported by the current model)
effort=$(echo "$input" | jq -r '.effort.level // empty')
if [ -n "$effort" ]; then
  effort_part=$(printf " \033[35m[%s]\033[0m" "$effort")
else
  effort_part=""
fi

# Context window usage
used=$(echo "$input" | jq -r '.context_window.used_percentage // empty')
if [ -n "$used" ]; then
  ctx_part=$(printf " \033[33mctx:%.0f%%\033[0m" "$used")
else
  ctx_part=""
fi

# Rate limits (Claude.ai subscribers)
five_h=$(echo "$input" | jq -r '.rate_limits.five_hour.used_percentage // empty')
week=$(echo "$input" | jq -r '.rate_limits.seven_day.used_percentage // empty')
rate_part=""
if [ -n "$five_h" ]; then
  remaining=$(printf "%.0f" "$(echo "100 - $five_h" | bc)")
  rate_part=$(printf " \033[34m5h:%s%%\033[0m" "$remaining")
fi
if [ -n "$week" ]; then
  remaining=$(printf "%.0f" "$(echo "100 - $week" | bc)")
  rate_part=$(printf "%s \033[34m7d:%s%%\033[0m" "$rate_part" "$remaining")
fi

printf "\033[32m➜\033[0m  \033[36m%s\033[0m%s%s%s%s%s" "$folder" "$git_part" "$model_part" "$effort_part" "$ctx_part" "$rate_part"
