#!/bin/bash
# one jq for all fields; \x1f as separator, because read merges empty tab fields
IFS=$'\x1f' read -r MODEL DIR COST PCT DURATION_MS FIVE_H SEVEN_D FIVE_H_RESET SEVEN_D_RESET TRANSCRIPT SESSION EFFORT < <(jq -r '
  def pct: [numbers | round] | .[0];
  def at(f): [numbers | strflocaltime(f)] | .[0];
  [.model.display_name, .workspace.current_dir,
   (.cost.total_cost_usd // 0), ((.context_window.used_percentage // 0) | floor), ((.cost.total_duration_ms // 0) | floor),
   (.rate_limits.five_hour.used_percentage | pct), (.rate_limits.seven_day.used_percentage | pct),
   (.rate_limits.five_hour.resets_at | at("%H:%M")), (.rate_limits.seven_day.resets_at | at("%a %H:%M")),
   .transcript_path, .session_name, .effort.level]
  | map(. // "" | tostring | gsub("[\u0000-\u001f\u007f]"; " ")) | join("\u001f")' 2>/dev/null)
PCT=${PCT:-0} COST=${COST:-0} DURATION_MS=${DURATION_MS:-0}

CYAN=$'\033[36m'
GREEN=$'\033[32m'
YELLOW=$'\033[33m'
RED=$'\033[31m'
RESET=$'\033[0m'

# Pick bar color based on context usage
if [ "$PCT" -ge 90 ]; then
  BAR_COLOR="$RED"
elif [ "$PCT" -ge 70 ]; then
  BAR_COLOR="$YELLOW"
else BAR_COLOR="$GREEN"; fi

FILLED=$((PCT < 0 ? 0 : PCT > 100 ? 10 : PCT / 10))
EMPTY=$((10 - FILLED))
printf -v FILL "%${FILLED}s"
printf -v PAD "%${EMPTY}s"
BAR="${FILL// /█}${PAD// /░}"

MINS=$((DURATION_MS / 60000))
SECS=$(((DURATION_MS % 60000) / 1000))

BRANCH=""
B=$(git --no-optional-locks -C "$DIR" branch --show-current 2>/dev/null) && BRANCH=" | 🌿 $B"

LIMITS="${FIVE_H:+ | 5h:$FIVE_H%${FIVE_H_RESET:+ (r:$FIVE_H_RESET)}}"
[ -n "$SEVEN_D" ] && LIMITS+=" 7d:$SEVEN_D%${SEVEN_D_RESET:+ (r:$SEVEN_D_RESET)}"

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
  AGENTS=$(($(find "${TRANSCRIPT%.jsonl}/subagents" -name 'agent-*.jsonl' -mmin -2 2>/dev/null | wc -l)))
  [ "$AGENTS" -gt 0 ] && BUSY+=" | 🤖 $AGENTS"
fi

printf -v COST_FMT '$%.2f' "$COST"
printf '%s\n' "${CYAN}[$MODEL${EFFORT:+ · $EFFORT}]${RESET}${SESSION:+ 💬 $SESSION} 📁 ${DIR##*/}$BRANCH" \
  "${BAR_COLOR}${BAR}${RESET} ${PCT}% | ${YELLOW}${COST_FMT}${RESET} | ⏱️ ${MINS}m ${SECS}s${LIMITS}${BUSY}"
