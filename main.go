#!/bin/bash
# OBJDump - Object file disassembler
# Disassemble binary files

FILE="$2"

usage() {
    cat << 'EOF'
OBJDump - Binary Disassembler
Usage: objdump <option> <file>

Options:
  -d   Disassemble code
  -D   Disassemble all
  -t   Symbol table
  -h   Section headers
  -x   Full header info
  -s   Hex dump

Examples:
  objdump -d /bin/ls | head -50
  objdump -D /bin/ls | grep main
  objdump -t /bin/ls | grep "_start"
EOF
}

[ -z "$FILE" ] && { usage; exit 1; }

command -v objdump &>/dev/null || {
    apt-get install -y binutils 2>/dev/null
}

case "$1" in
    -d) objdump -d "$FILE" | head -100 ;;
    -D) objdump -D "$FILE" | head -200 ;;
    -t) objdump -t "$FILE" ;;
    -h) objdump -h "$FILE" ;;
    -x) objdump -x "$FILE" ;;
    -s) objdump -s "$FILE" ;;
    *)  usage ;;
esac
