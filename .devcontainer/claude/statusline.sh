#!/bin/bash
input=$(cat)

MODEL=$(echo "$input" | jq -r '.model.display_name')
DIR=$(echo "$input" | jq -r '.workspace.current_dir')
COST=$(echo "$input" | jq -r '.cost.total_cost_usd // 0')
PCT=$(echo "$input" | jq -r '.context_window.used_percentage // 0' | cut -d. -f1)
DURATION_MS=$(echo "$input" | jq -r '.cost.total_duration_ms // 0')
FIVE_H=$(echo "$input" | jq -r '.rate_limits.five_hour.used_percentage // empty')
SEVEN_D=$(echo "$input" | jq -r '.rate_limits.seven_day.used_percentage // empty')
FIVE_H_RESET=$(echo "$input" | jq -r '.rate_limits.five_hour.resets_at // empty')
SEVEN_D_RESET=$(echo "$input" | jq -r '.rate_limits.seven_day.resets_at // empty')
TRANSCRIPT=$(echo "$input" | jq -r '.transcript_path // empty')
SESSION=$(echo "$input" | jq -r '.session_name // empty')

CYAN='\033[36m'
GREEN='\033[32m'
YELLOW='\033[33m'
RED='\033[31m'
RESET='\033[0m'

# Pick bar color based on context usage
if [ "$PCT" -ge 90 ]; then
  BAR_COLOR="$RED"
elif [ "$PCT" -ge 70 ]; then
  BAR_COLOR="$YELLOW"
else BAR_COLOR="$GREEN"; fi

FILLED=$((PCT / 10))
EMPTY=$((10 - FILLED))
printf -v FILL "%${FILLED}s"
printf -v PAD "%${EMPTY}s"
BAR="${FILL// /█}${PAD// /░}"

MINS=$((DURATION_MS / 60000))
SECS=$(((DURATION_MS % 60000) / 1000))

BRANCH=""
git --no-optional-locks -C "$DIR" rev-parse --git-dir >/dev/null 2>&1 && BRANCH=" | 🌿 $(git --no-optional-locks -C "$DIR" branch --show-current 2>/dev/null)"

# BSD date (macOS) takes the epoch with -r, GNU date (Linux, Dev Container) with -d @
fmt_epoch() { date -r "$1" "+$2" 2>/dev/null || date -d "@$1" "+$2"; }

LIMITS=""
[ -n "$FIVE_H" ] && LIMITS=" | 5h:$(printf '%.0f' "$FIVE_H")%$([ -n "$FIVE_H_RESET" ] && echo " (r:$(fmt_epoch "$FIVE_H_RESET" '%H:%M'))")"
[ -n "$SEVEN_D" ] && LIMITS="$LIMITS 7d:$(printf '%.0f' "$SEVEN_D")%$([ -n "$SEVEN_D_RESET" ] && echo " (r:$(fmt_epoch "$SEVEN_D_RESET" '%a %H:%M'))")"

BUSY=""
if [ -n "$TRANSCRIPT" ] && [ -f "$TRANSCRIPT" ]; then
  # ponytail: only the last 200 transcript lines are paired; a tool started earlier reads as done
  PENDING=$(tail -200 "$TRANSCRIPT" | jq -rs '
    [.[] | select(.message.content? | type == "array") | .message.content[]
       | select(.type == "tool_use" or .type == "tool_result")
       | {t: .type, id: (.id // .tool_use_id)}]
    | (map(select(.t == "tool_result") | .id) | unique) as $done
    | [.[] | select(.t == "tool_use" and (.id as $i | $done | index($i) | not))] | length' 2>/dev/null)
  [ "${PENDING:-0}" -gt 0 ] && BUSY=" | ⚙️ ${PENDING}"
  # ponytail: mtime heuristic, an agent silent >2min reads as idle
  AGENTS=$(find "${TRANSCRIPT%.jsonl}/subagents" -name 'agent-*.jsonl' -mmin -2 2>/dev/null | wc -l | tr -d ' ')
  [ "${AGENTS:-0}" -gt 0 ] && BUSY="$BUSY | 🤖 ${AGENTS}"
fi

EFFORT=$(echo "$input" | jq -r '.effort.level // empty')
echo -e "${CYAN}[$MODEL${EFFORT:+ · $EFFORT}]${RESET}$([ -n "$SESSION" ] && echo " 💬 $SESSION") 📁 ${DIR##*/}$BRANCH"
COST_FMT=$(printf '$%.2f' "$COST")
echo -e "${BAR_COLOR}${BAR}${RESET} ${PCT}% | ${YELLOW}${COST_FMT}${RESET} | ⏱️ ${MINS}m ${SECS}s${LIMITS}${BUSY}"
