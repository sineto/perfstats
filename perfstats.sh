#!/usr/bin/bash

banner() {
  local text="${1^^}"
  local char="${4:-=}"
  local width=50 # Adjust this to your preferred width

  local border=$(printf '%*s' "$width" '' | tr ' ' "$char")
  local text_length=${#text}
  local padding=$(((width - text_length - 8) / 2))
  local left_pad=$(printf '%*s' "$padding" '')
  local right_pad=$(printf '%*s' $((width - text_length - 8 - padding)) '')

  echo "$border"
  echo "$char$char$char$char$left_pad$text$right_pad$char$char$char$char"
  echo "$border"
}

uptime

banner "cpu"
echo CPU Cores: $(cat /proc/cpuinfo | grep -m 1 'cpu core' | cut -d : -f2)
echo Usage: $(top -bn1 | grep '%Cpu(s):' | awk '{print 100 - $8"%"}')

echo

banner "memory"
echo $(free -h | awk 'NR==2 {
  # Get numeric values, ignoring the last character (the unit)
  used_val=substr($3, 1, length($3)-1)
  free_val=substr($3, 1, length($4)-1)
  total_val=substr($2, 1, length($2)-1)

  # Get the unit and use it for calculations (T=1024^4, G=1024^3, M=1024^2, K=1024^1, etc.)
  unit_char=substr($2, length($2))
  unit_mult=1
  if (unit_char == "T") { unit_mult=1024*1024*1024 }
  if (unit_char == "G") { unit_mult=1024*1024 }
  if (unit_char == "M") { unit_mult=1024}
  if (unit_char == "K") { unit_mult }

  # Now perform the calculation with the full numbers
  used_percent=(used_val / total_val) * 100
  free_percent=(free_val / total_val) * 100

  # Print the result
  printf "Used: %s (%.2f%%) / Free: %s (%.2f%%)\n", $3, used_percent, $4, free_val
}')
echo $(free -h | awk 'NR==2 {printf "Cache: %s ", $6}')
echo $(free -h | awk 'NR==2 {print "Total: " $2}')

echo

banner "disk"
echo $(df -h --total | awk '/total/ {printf "Used: %s (%.1f%%) / Free: %s (%.1f%%)", $3, ($5), $4, ($4/$2)*100}')
echo $(df -h --total | awk '/total/ {printf "Total: %s", $2}')

echo

banner "top process by cpu"
ps -eo user,pid,pcpu,tty,cmd --sort=-pcpu | head -n 6

echo

banner "top process by memory"
ps -eo user,pid,pmem,tty,cmd --sort=-pmem | head -n 6

echo

banner "more stats"
echo "OS version: $(uname -a)"
echo "Uptime: $(uptime -p)"
echo "Users:>
$(who)"
